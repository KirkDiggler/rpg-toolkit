// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_lends_internal_test.go: a table's skill and save rolls are lent the
// verb's encounter (SkillRollInput.Live, SaveRollInput.Live, rpg-toolkit
// #3329), so a bystander's status that reads whether the roller is its ally
// is answered. THE ENEMY CASE IS REACHABLE HERE: a table seat may be a guard
// (a monster), where every other worldless door's roller is a player.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// grudge takes 1d4 off any roll by someone who is not its holder's ally,
// reading nothing else.
func grudge() map[string]json.RawMessage {
	return map[string]json.RawMessage{"grudge": json.RawMessage(`{"title":"Grudge","again":"replace","effects":[
		{"on":["other_rolled"],"when":[{"roller_ally":["no"]}],"do":[{"kind":"bonus","dice":"1d4","subtract":true}]}]}`)}
}

// grudgeTable is checkerScene with bob holding a grudge and the run's other
// sheets handed in beside each roller, as the verbs' checker hands them.
func grudgeTable(t *testing.T) (*tableChecker, *scriptedDice) {
	t.Helper()
	WithRuleShapesForTest(t, grudge())
	sessions := &strikeSessions{byID: map[string]*SessionData{}}
	encounters := &strikeEncounters{byID: map[string]*encounter.EncounterData{}}
	bob := strikeFixtureFighter("bob")
	characters := &strikeCharacters{byID: map[string]*character.Data{"alice": strikeFixtureFighter("alice"), "bob": bob}}
	dice := &scriptedDice{rolls: []int{10, 12, 4}}
	mgr, err := newTestManager(&Config{Record: DiscardRecord{}, Acts: Told(&stabilizationStream{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: dice, TurnDriver: Pass{}, Sessions: sessions, Encounters: encounters, Characters: characters,
	})
	require.NoError(t, err)
	launchScene(t, mgr, scene{
		Field:    encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party:    []sceneSeat{seatAt("alice", 1, 0), seatAt("bob", 1, 3)},
		Monsters: []dungeonspec.MonsterPlacement{monsterAt("ogre", refs.Monsters.Goblin().String(), 5, 3)},
	})
	lookAgainLiveInternal(t, mgr, characters, sessions, "sess")
	characters.byID["bob"].Statuses = append(characters.byID["bob"].Statuses, status.Data{ID: "grudge"})
	scope, err := mgr.openForChangeBy(context.Background(), "table_move", "sess", "alice")
	require.NoError(t, err)
	dice.rolls, dice.next = nil, 0
	return mgr.newTableChecker(scope, mgr.sheetsFor(scope), &pendingSheets{}, &diceSeam{roller: dice}), dice
}

// TestAGuardsTableRollsAreGrudgedAndAnAllysAreNot: the ogre's skill roll and
// save each lose bob's 1d4 (the rules know it is no ally of his); alice's
// lose nothing (they know she is). Lent nothing, whether the roller is his
// ally is unknown and the grudge takes nothing off the ogre either.
func TestAGuardsTableRollsAreGrudgedAndAnAllysAreNot(t *testing.T) {
	ctx := context.Background()
	roll := func(member string, save bool) (total, dice int) {
		checker, d := grudgeTable(t)
		d.rolls = []int{14, 3}
		if save {
			score, err := checker.RollSave(ctx, &saveAsk{Member: member, Ability: "dex"})
			require.NoError(t, err)
			return score.Total, d.next
		}
		score, err := checker.RollSkill(ctx, &skillAsk{Member: member, Skill: "perception"})
		require.NoError(t, err)
		return score.Total, d.next
	}
	plain := func(member string, save bool) int {
		checker, d := grudgeTable(t)
		checker.others = nil // no bystander in the cast: the roll as it is
		d.rolls = []int{14}
		if save {
			score, err := checker.RollSave(ctx, &saveAsk{Member: member, Ability: "dex"})
			require.NoError(t, err)
			return score.Total
		}
		score, err := checker.RollSkill(ctx, &skillAsk{Member: member, Skill: "perception"})
		require.NoError(t, err)
		return score.Total
	}
	for _, save := range []bool{false, true} {
		total, drawn := roll("ogre", save)
		require.Equal(t, 2, drawn, "save=%v: the d20 and the grudge's 1d4", save)
		require.Equal(t, plain("ogre", save)-3, total, "save=%v: the ogre's roll loses bob's 3", save)

		total, drawn = roll("alice", save)
		require.Equal(t, 1, drawn, "save=%v: an ally's roll draws no grudge die", save)
		require.Equal(t, plain("alice", save), total, "save=%v: alice's roll loses nothing", save)
	}
}

// TestANilEncounterIsLentAsNoWorld: no encounter is lent as no world, never
// a typed nil inside the interface.
func TestANilEncounterIsLentAsNoWorld(t *testing.T) {
	require.True(t, liveWorld(nil) == nil, "a nil encounter lends nothing")
	enc := &encounter.Encounter{}
	require.True(t, liveWorld(enc) != nil)
}
