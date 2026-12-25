// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// twoClawSequence is a multiattack over the suite's own claw: two plain
// swings, neither penalised. Disadvantage is left off on purpose — it is a
// different rule with its own tests, and a pair of d20 faces in the script
// here would only make the save rolls harder to read.
var twoClawSequence = combatActions.Definition{
	Ref:  core.Ref{Module: "dnd5e", Type: "monster_actions", ID: "claw-multiattack"},
	Name: "Multiattack",
	Sequence: &combatActions.SequenceProfile{
		Steps: []combatActions.SequenceStep{
			{Action: *refs.Weapons.Greatsword()},
			{Action: *refs.Weapons.Greatsword()},
		},
	},
}

// multiattack runs the two-claw sequence at the hero on a bus the scene can
// observe — [ConcentrationTestSuite.strike]'s sibling, one profile arm over.
func (s *ConcentrationTestSuite) multiattack(
	hero *character.Data, component combatActions.Definition, roller dice.Roller, bus events.EventBus,
) (*Output, error) {
	fixtures := s.fixtures()

	machine, err := NewAction(&ActionInput{
		Definition: twoClawSequence,
		AttackerID: wolfID,
		TargetID:   heroID,
		Components: []combatActions.Definition{twoClawSequence, component},
		Roller:     roller,
	})
	s.Require().NoError(err)

	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World:        fixtures.world(),
		Participants: []Participant{{Character: hero}, {Monster: fixtures.wolfData()}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Participation: everyoneParticipates{},
			Sight:         everyoneSeesTheWholeMap{},
			Roller:        dice.NewRoller(),
			Equipment:     noHandsAreObserved{},
			Conditions:    noHandsAreObserved{},
			Sheets:        noSheetsAsked{},
			Actors:        Actors,
		},
	}, newSurface(bus))
}

func (s *ConcentrationTestSuite) sequenced(out *Output) SequenceOutcome {
	outcome, ok := out.Outcome.(SequenceOutcome)
	s.Require().True(ok, "a sequence produces a SequenceOutcome")

	return outcome
}
