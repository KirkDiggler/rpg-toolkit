// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MintStatusesSuite pins session-plan P8 (S4): a monster minted at the seam
// is born holding its statuses (the free reactions every combatant has, and
// its catalog's), given so the game accepts them, saved with the session,
// and a status the game cannot load refuses the mint by name.
type MintStatusesSuite struct {
	suite.Suite
	ctx context.Context
}

func TestMintStatusesSuite(t *testing.T) { suite.Run(t, new(MintStatusesSuite)) }

func (s *MintStatusesSuite) SetupTest() { s.ctx = context.Background() }

// ids is each held status's id, in the order held.
func ids(held []status.Data) []string {
	out := make([]string, len(held))
	for i, d := range held {
		out[i] = d.ID
	}
	return out
}

func (s *MintStatusesSuite) countOf(held []status.Data, id string) int {
	n := 0
	for _, d := range held {
		if d.ID == id {
			n++
		}
	}
	return n
}

// TestAMintedMonsterHoldsTheOpportunityAttack: the free reaction is a status
// on the minted sheet, once.
func (s *MintStatusesSuite) TestAMintedMonsterHoldsTheOpportunityAttack() {
	goblin, err := instantiate("gob-1", refs.Monsters.Goblin().String(), nil, nil)
	s.Require().NoError(err)

	s.Equal(1, s.countOf(goblin.Statuses, refs.Conditions.OpportunityAttack().ID))
}

// TestASpawnedSkeletonHoldsItsTraitsAsStatuses: the catalog's statuses come
// through the mint, its darkvision 60 among them (a sense is a held status), each with what it was given and, from the root, what
// gave it (the stat block, under [status.FromHole]), beside the free
// reaction.
func (s *MintStatusesSuite) TestASpawnedSkeletonHoldsItsTraitsAsStatuses() {
	skeleton, err := instantiate("skel-1", refs.Monsters.Skeleton().String(), nil, nil)
	s.Require().NoError(err)

	from := status.OriginOfRef(refs.Monsters.Skeleton()).String()
	s.Equal([]status.Data{
		{ID: refs.MonsterTraits.Vulnerability().ID, With: map[string]any{"type": "bludgeoning", status.FromHole: from}},
		{ID: refs.MonsterTraits.Immunity().ID, With: map[string]any{"type": "poison", status.FromHole: from}},
		{ID: status.DarkvisionID, With: map[string]any{status.NumberFeet: 60, status.FromHole: from}},
		{ID: refs.Conditions.OpportunityAttack().ID, With: map[string]any{status.FromHole: from}},
	}, skeleton.Statuses)
}

// TestATemplateMonsterHoldsTheOpportunityAttack: a dungeon's own stat block
// is minted through the same door and holds the free reaction too.
func (s *MintStatusesSuite) TestATemplateMonsterHoldsTheOpportunityAttack() {
	guard, err := instantiate("guard-1", "dnd5e:monsters:guard", nil, &castleGuard)
	s.Require().NoError(err)

	s.Equal([]string{refs.Conditions.OpportunityAttack().ID}, ids(guard.Statuses))
}

// TestTheMintedStatusesLoadOnTheSessionsGame: what the mint saved loads on a
// session's game, and its sheet facts read its armor class through them.
func (s *MintStatusesSuite) TestTheMintedStatusesLoadOnTheSessionsGame() {
	skeleton, err := instantiate("skel-1", refs.Monsters.Skeleton().String(), nil, nil)
	s.Require().NoError(err)
	game, err := statusGameOf(nil)
	s.Require().NoError(err)

	held, err := game.LoadHeld(skeleton.Statuses)
	s.Require().NoError(err)
	s.Len(held, len(skeleton.Statuses))

	sheet, err := monster.Load(s.ctx, skeleton)
	s.Require().NoError(err)
	read, err := status.ReadSheet(held, sheet.SheetFacts())
	s.Require().NoError(err)
	s.Equal(13, read.ArmorClass, "the skeleton's written armor class")
}

// TestAStatusTheGameCannotLoadIsRefusedByName: a minted sheet holding a
// status the game does not define refuses as unknown content, naming the
// monster and the status.
func (s *MintStatusesSuite) TestAStatusTheGameCannotLoadIsRefusedByName() {
	err := refuseUnloadableStatuses(refs.Monsters.Skeleton().String(), status.RulebookGame(),
		[]status.Data{{ID: refs.Conditions.OpportunityAttack().ID}, {ID: "marched-to-the-cells"}})

	s.Require().ErrorIs(err, ErrUnknownContent)
	s.Contains(err.Error(), refs.Monsters.Skeleton().String())
	s.Contains(err.Error(), "marched-to-the-cells")
}

// TestALaunchSavesTheMonstersStatuses: with statuses live, a launched
// skeleton is saved with the session holding what it was minted with.
func (s *MintStatusesSuite) TestALaunchSavesTheMonstersStatuses() {
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	mgr, err := NewManager(&Config{StatusesLive: true, Record: DiscardRecord{}, Acts: Told(DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &scriptedDice{rolls: []int{10, 10, 10, 10}}, TurnDriver: Pass{},
		Sessions: sessions, Encounters: encounters,
		Characters: &strikeCharacters{byID: map[string]*character.Data{"alice": strikeFixtureFighter("alice")}},
	})
	s.Require().NoError(err)
	launchScene(s.T(), mgr, scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party:    []sceneSeat{seatAt("alice", 1, 1)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("skel-1", refs.Monsters.Skeleton().String(), 3, 3)},
	})

	data, err := mgr.loadSessionData(s.ctx, "sess")
	s.Require().NoError(err)
	var saved *monster.Data
	for i := range data.NPCs {
		if data.NPCs[i].ID == "skel-1" {
			saved = &data.NPCs[i]
		}
	}
	s.Require().NotNil(saved, "the skeleton is saved with the session")
	s.Equal([]string{
		refs.MonsterTraits.Vulnerability().ID, refs.MonsterTraits.Immunity().ID, status.DarkvisionID,
		refs.Conditions.OpportunityAttack().ID,
	}, ids(saved.Statuses))
}
