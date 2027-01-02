// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// sheet_facts_memo_internal_test.go is the per-verb sheet facts memo
// (rpg-toolkit#2493): a member's sheet is read once per verb, and a sheet the
// verb writes — a hold given, or ended — is read afresh at the next ask.

// countingCharacters is a character repository that keeps what is saved and
// counts what is read.
type countingCharacters struct {
	byID  map[string]*character.Data
	reads map[string]int
}

func (c countingCharacters) GetCharacter(_ context.Context, id string) (*character.Data, error) {
	c.reads[id]++
	data, ok := c.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	copied := *data
	return &copied, nil
}

func (c countingCharacters) SaveCharacter(_ context.Context, data *character.Data) error {
	copied := *data
	c.byID[data.ID] = &copied
	return nil
}

// heldWorldFacts is a sheet-facts memo over a world holding the castle's Held:
// one status that takes moving away.
func heldWorldFacts(t *testing.T) *sheetFactsMemo {
	t.Helper()
	world := map[string]json.RawMessage{"held": json.RawMessage(statusesGameCastle["held"])}
	return newSheetFactsMemo(func(context.Context, *SessionData) (*status.Game, error) { return statusGameOf(world) })
}

func TestCannotNoticeMemoDoesNotLendSourceNames(t *testing.T) {
	memo := rulebookFacts()
	stored := encounter.SheetFacts{CannotNotice: []string{"Unnoticing"}}
	fresh := func(encounter.MemberID) (encounter.SheetFacts, error) { return stored, nil }
	first, err := memo.read("guard", fresh)
	require.NoError(t, err)
	first.CannotNotice[0] = "changed by caller"
	stored.CannotNotice[0] = "changed by producer"
	second, err := memo.read("guard", fresh)
	require.NoError(t, err)
	require.Equal(t, []string{"Unnoticing"}, second.CannotNotice)
}

// Catches a memo that reads twice, or one that keeps an answer past a write
// of the sheet it came from: the first ask reads each sheet, the second reads
// none, and after the verb gives alice a hold through the store and ends the
// skeleton's through the record, each next ask reads that one sheet afresh
// and sees it.
func TestASheetIsReadOncePerVerbAndAWrittenSheetIsReadAgain(t *testing.T) {
	alice := dwarfCharacterRecord("alice", 10)
	skeleton, err := instantiate("skel-1", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)
	free := append([]status.Data(nil), skeleton.Statuses...)
	skeleton.Statuses = append(skeleton.Statuses, status.Data{ID: "held"})

	repo := countingCharacters{byID: map[string]*character.Data{"alice": alice}, reads: map[string]int{}}
	data := &SessionData{NPCs: []monster.Data{*skeleton}}
	scope := &writeScope{data: data, standing: standingSeam{
		ctx: context.Background(), sheets: storeOf(repo), data: data,
		kinds: map[string]encounter.MemberKind{"alice": encounter.KindPlayer, "skel-1": encounter.KindMonster},
		memo:  newParticipationMemo(), facts: heldWorldFacts(t),
	}}
	seam := sheetsBeside(scope.standing)
	both := []encounter.MemberID{"alice", "skel-1"}
	ask := func() map[encounter.MemberID]encounter.SheetFacts {
		out, err := seam.Sheets(both)
		require.NoError(t, err)
		return out
	}

	loads := monsterSheetLoads.Load()
	first := ask()
	require.Empty(t, first["alice"].CannotMove)
	require.Equal(t, []string{"Held"}, first["skel-1"].CannotMove)
	require.Equal(t, 1, repo.reads["alice"])
	require.Equal(t, loads+1, monsterSheetLoads.Load())

	ask()
	require.Equal(t, 1, repo.reads["alice"], "a sheet already read this verb is not read again")
	require.Equal(t, loads+1, monsterSheetLoads.Load(), "nor is a monster loaded again")

	// The verb gives alice a hold: her sheet saved through the verb's store.
	held := dwarfCharacterRecord("alice", 10)
	held.Statuses = append(held.Statuses, status.Data{ID: "held"})
	require.NoError(t, sheetStore{repo: repo, scope: scope}.save(context.Background(), held))
	// And ends the skeleton's: its sheet replaced in the record.
	ended := data.NPCs[0]
	ended.Statuses = free
	require.NoError(t, scope.replaceMonsterSheet(&ended))

	after := ask()
	require.Equal(t, []string{"Held"}, after["alice"].CannotMove, "the hold given this verb is seen")
	require.Empty(t, after["skel-1"].CannotMove, "the hold ended this verb is seen")
	require.Equal(t, 2, repo.reads["alice"], "the written sheet is read once more")
}

// Catches a sight range read on every ask, or one kept past a write of the
// sheet it came from (rpg-toolkit#3267 asks every member's range on every
// step a witness may see): the first ask reads each sheet, the second reads
// none, and after the verb blinds alice through the store and ends the
// skeleton's blindness through the record, each next ask reads that one
// sheet afresh and sees it.
func TestASightRangeIsReadOncePerVerbAndAWrittenSheetIsReadAgain(t *testing.T) {
	alice := dwarfCharacterRecord("alice", 10)
	skeleton, err := instantiate("skel-1", "dnd5e:monsters:skeleton", nil, nil)
	require.NoError(t, err)
	free := append([]status.Data(nil), skeleton.Statuses...)
	skeleton.Statuses = append(skeleton.Statuses, status.Data{ID: "blinded"})

	repo := countingCharacters{byID: map[string]*character.Data{"alice": alice}, reads: map[string]int{}}
	data := &SessionData{NPCs: []monster.Data{*skeleton}}
	scope := &writeScope{data: data, standing: standingSeam{
		ctx: context.Background(), sheets: storeOf(repo), data: data,
		kinds: map[string]encounter.MemberKind{"alice": encounter.KindPlayer, "skel-1": encounter.KindMonster},
		memo:  newParticipationMemo(), facts: rulebookFacts(),
	}}
	seam := sheetsBeside(scope.standing)
	both := []encounter.MemberID{"alice", "skel-1"}
	ask := func() map[encounter.MemberID]int {
		out, err := seam.Sight(both)
		require.NoError(t, err)
		return out
	}

	loads := monsterSheetLoads.Load()
	first := ask()
	require.Positive(t, first["alice"], "precondition: alice sees")
	require.Zero(t, first["skel-1"], "precondition: the blinded skeleton sees nothing")
	require.Equal(t, 1, repo.reads["alice"])
	require.Equal(t, loads+1, monsterSheetLoads.Load())

	ask()
	require.Equal(t, 1, repo.reads["alice"], "a range already read this verb is not read again")
	require.Equal(t, loads+1, monsterSheetLoads.Load(), "nor is a monster loaded again")

	blinded := dwarfCharacterRecord("alice", 10)
	blinded.Statuses = append(blinded.Statuses, status.Data{ID: "blinded"})
	require.NoError(t, sheetStore{repo: repo, scope: scope}.save(context.Background(), blinded))
	cured := data.NPCs[0]
	cured.Statuses = free
	require.NoError(t, scope.replaceMonsterSheet(&cured))

	after := ask()
	require.Zero(t, after["alice"], "the blindness given this verb is seen")
	require.Positive(t, after["skel-1"], "the blindness ended this verb is seen")
	require.Equal(t, 2, repo.reads["alice"], "the written sheet is read once more")
}
