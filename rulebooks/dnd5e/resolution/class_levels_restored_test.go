// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 class_levels_frame_test.go: the inform row and
// the strike agree on a level-3 rogue's sneak attack, both read from the
// rogue's own record. The execution frame spy is the bus's; the strike's
// dice say the same.
func (s *FrameTestSuite) TestInformAndExecutionAgreeOnSneakAttackAtRogueThree() {
	sheet, err := character.Load(s.ctx, s.rogueAtThree())
	s.Require().NoError(err)
	observed, err := s.holdOut().camp().ObservedContext(&encounter.ViewInput{Member: holdOutRogue})
	s.Require().NoError(err)

	informed, err := InformAttack(&InformAttackInput{
		Observed: observed, Actor: sheet, Attack: dagger().Attack, Targets: []string{holdOutScout}, Game: rulebookGame(),
	})
	s.Require().NoError(err)
	var row *status.Row
	for i, r := range informed.StatusRowsByTarget[holdOutScout] {
		if r.Status == "sneak_attack" {
			row = &informed.StatusRowsByTarget[holdOutScout][i]
		}
	}
	s.Require().NotNil(row, "the rogue's Sneak Attack bears on the dagger: %+v", informed.StatusRowsByTarget[holdOutScout])
	s.Equal(generic.Applies, row.State, "reason: %s", row.Why)
	s.Equal("+2d6", row.Does, "one d6 per two rogue levels, rounded up")

	// The roller is strict about the shape of every call: a Sneak Attack that
	// asked for 1d6 (a copied level one) or 3d6 would fail the script.
	roller := &interactionRoller{script: []interactionRoll{
		{count: 1, sides: 20, faces: []int{15}},
		{count: 1, sides: 4, faces: []int{3}},
		{count: 2, sides: 6, faces: []int{4, 5}},
	}}
	camp := s.holdOut()
	out, err := resolveOn(s.ctx, &Input{Game: rulebookGame(),
		World: camp.camp().ToData(),
		Participants: []Participant{
			{Character: s.rogueAtThree()}, {Character: camp.ally()},
			{Monster: camp.raider(holdOutScout)}, {Monster: camp.raider(holdOutChief)},
		},
		Machine: NewStrike(&StrikeInput{AttackerID: holdOutRogue, TargetID: holdOutScout, Definition: dagger(), Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.True(sneakAttackFired(outcome), "components: %+v", outcome.DamageComponents)
	s.Equal(15, outcome.Damage, "1d4=3, Dexterity 3, Sneak Attack 2d6=4+5")
	s.Empty(roller.script)
}
