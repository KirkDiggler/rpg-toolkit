// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// rowAndSwing is one gap pair: the rogue's rows for definition against
// target, over the scene enc, and the d20 the same swing keeps in enc's
// world with the goblins holding held. The swing's d20s are 15 and 4, so
// a kept 4 is disadvantage and a kept 15 advantage.
func (s *PreviewTestSuite) rowAndSwing(
	enc *encounter.Encounter, sight encounter.Sight, definition combatActions.Definition, target string, held ...status.Data,
) (theirs []status.Row, kept int) {
	observed, err := enc.ObservedContext(&encounter.ViewInput{Member: informRogue})
	s.Require().NoError(err)
	informed, err := InformAttack(&InformAttackInput{
		Observed: observed, Actor: s.rogue(), Attack: definition.Attack, Targets: []string{target}, Game: s.game,
	})
	s.Require().NoError(err)

	goblin := func(id string) Participant {
		data := monsters.NewGoblin(id).ToData()
		if id == target {
			data.Statuses = append(data.Statuses, held...)
		}
		return Participant{Monster: data}
	}
	roller := &actionRoller{pairs: [][]int{{15, 4}}, damage: [][]int{{3}}}
	out, err := resolveOn(s.ctx, &Input{Game: s.game,
		World:        enc.ToData(),
		Participants: []Participant{{Character: s.rogueData()}, goblin(informGoblin1), goblin(informGoblin2)},
		Machine:      NewStrike(&StrikeInput{AttackerID: informRogue, TargetID: target, Definition: definition, Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: sight,
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err)
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok, "%T", out.Outcome)
	return informed.StatusRowsHeldByTarget[target], struck.Roll
}

// appliedDoes is what the rows of name that apply say they do.
func appliedDoes(rows []status.Row, name string) []string {
	var out []string
	for _, row := range previewRowsOf(rows, name) {
		if row.State == generic.Applies {
			out = append(out, row.Does)
		}
	}
	return out
}

// TestAProneTargetBeyondFiveFeetIsDisadvantageOnTheRowAndTheSwing: goblin
// two lies prone well beyond five feet of the rogue, who throws a handaxe
// at it. The row says prone applies as disadvantage, and nothing else; the
// swing keeps the lower die.
func (s *PreviewTestSuite) TestAProneTargetBeyondFiveFeetIsDisadvantageOnTheRowAndTheSwing() {
	seen := previewSeen{informGoblin2: {previewSeenStatus("prone", "")}}
	theirs, kept := s.rowAndSwing(s.scene(everyoneSeesTheWholeMap{}, false, seen), everyoneSeesTheWholeMap{},
		handaxe(), informGoblin2, status.Data{ID: "prone"})
	s.Equal([]string{"disadvantage"}, appliedDoes(theirs, "prone"), "beyond five feet, prone is disadvantage alone")
	s.Equal(4, kept, "the swing keeps the lower die, as the row said")
}

// TestFaerieFireAgreesOnTheRowAndTheSwingSeenOrNot: goblin one is
// outlined by faerie fire.
//   - The rogue sees it: the row says the outline applies as advantage, and
//     the swing keeps the higher die.
//   - The rogue is blind: nothing of the goblin is sighted, so no row
//     claims the outline, and the swing keeps the lower die — the sight
//     rule's disadvantage alone, with no advantage from the outline to
//     cancel it.
func (s *PreviewTestSuite) TestFaerieFireAgreesOnTheRowAndTheSwingSeenOrNot() {
	outlined := s.given("faerie_fire", "faerie-1", nil)
	seen := previewSeen{informGoblin1: {previewSeenStatus("faerie_fire", "faerie-1")}}

	theirs, kept := s.rowAndSwing(s.scene(everyoneSeesTheWholeMap{}, false, seen), everyoneSeesTheWholeMap{},
		dagger(), informGoblin1, outlined)
	s.Equal([]string{"advantage"}, appliedDoes(theirs, "faerie_fire"), "seen, the outline is advantage: %+v", theirs)
	s.Equal(15, kept, "the swing keeps the higher die, as the row said")

	blind := blinded{informRogue: true}
	theirs, kept = s.rowAndSwing(s.scene(blind, false, seen), blind, dagger(), informGoblin1, outlined)
	s.Empty(appliedDoes(theirs, "faerie_fire"), "unseen, no row claims the outline: %+v", theirs)
	s.Equal(4, kept, "the swing keeps the lower die: unseen, and no outline to cancel it")
}
