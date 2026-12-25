// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 frame_test.go. The bus stand-in that granted
// advantage is the helped status on the rogue; the monk's persisted
// Martial Arts is the martial_arts status.

// resolveHelpedCamp runs one strike on the hold-out camp, the rogue
// holding helped beside sneak attack.
func (s *FrameTestSuite) resolveHelpedCamp(strike *StrikeInput) (*Output, error) {
	camp := s.holdOut()
	rogue := camp.rogue()
	rogue.Statuses = append(rogue.Statuses, status.Data{ID: "helped", With: map[string]any{status.GiverHole: holdOutAlly}})
	return resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: camp.camp().ToData(),
		Participants: []Participant{
			{Character: rogue}, {Character: camp.ally()},
			{Monster: camp.raider(holdOutScout)}, {Monster: camp.raider(holdOutChief)},
		},
		Machine: NewStrike(strike),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: strike.Roller, Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))
}

func (s *FrameTestSuite) TestMonkUnarmedHitRollsItsDamageDieOnce() {
	monk := s.monkSheet()
	monk.Conditions = nil
	monk.Statuses = []status.Data{{ID: "martial_arts"}}
	definition := s.unarmedStrike(monk)
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 1, sides: 4, faces: []int{3}},
	}}

	out, err := Resolve(s.ctx, &Input{Game: rulebookGame(),
		World:        actionWorld(s.T(), 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: monk}},
		Machine:      NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: definition, Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	})
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(outcome.Hit, "precondition: the scripted swing lands")
	s.Equal([]string{"Roll(d20)", "RollN(1,d4)"}, roller.calls, "the d20 and the Martial Arts die, each once")
	s.Empty(roller.script)
	s.Equal(3+3, outcome.Damage, "1d4=3 plus Dexterity 3")
}

func (s *FrameTestSuite) TestGrantedAdvantageReachesTheExecutionFrame() {
	roller := &interactionRoller{script: []interactionRoll{
		{count: 2, sides: 20, faces: []int{15, 15}},
		{count: 1, sides: 4, faces: []int{3}},
		{count: 1, sides: 6, faces: []int{5}},
	}}

	out, err := s.resolveHelpedCamp(&StrikeInput{AttackerID: holdOutRogue, TargetID: holdOutChief, Definition: dagger(), Roller: roller})
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(sneakAttackFired(outcome), "components: %+v", outcome.DamageComponents)
	s.Empty(roller.script, "%v", roller.calls)
}

func (s *FrameTestSuite) TestCancelledAdvantageIsKnownFalseInTheExecutionFrame() {
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 1, sides: 4, faces: []int{3}},
	}}

	out, err := s.resolveHelpedCamp(&StrikeInput{
		AttackerID: holdOutRogue, TargetID: holdOutChief, Definition: dagger(), Roller: roller,
		Imposed: []dnd5eEvents.AttackModifierSource{{
			SourceRef: refs.Conditions.Prone(), SourceID: holdOutRogue, Reason: "imposed for the test",
		}},
	})
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Require().True(outcome.Hit, "precondition: the scripted swing lands")
	s.Require().NotNil(outcome.Calculation)
	keep := outcome.Calculation.Components[0].Dice.Keep
	s.Require().NotNil(keep)
	s.NotEmpty(keep.Granted, "precondition: advantage was granted")
	s.False(sneakAttackFired(outcome), "components: %+v", outcome.DamageComponents)
	s.Empty(roller.script, "%v", roller.calls)
}
