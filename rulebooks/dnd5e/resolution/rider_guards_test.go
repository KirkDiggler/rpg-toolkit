// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The guards review 6577285556 found unpinned (rpg-project#2072): a rider
// to a receiver with no sheet is asked nothing, and a gift the door
// charged nothing for refuses rather than telling a gift nobody was given.

// guardProbe runs ask inside a resolution, where the cast and its courier
// stand, and keeps what it answers.
type guardProbe struct {
	ask func(ctx context.Context, cast *Participants) error
	err error
}

func (p *guardProbe) Start(ctx context.Context, cast *Participants) (Step, error) {
	p.err = p.ask(ctx, cast)
	return Done{Outcome: captureOutcome{}}, nil
}

// Door: courier.riderNotHeld. A place holds what it is given and is asked
// no sheet question, so a rider no creature without a monk level could hold
// is not refused to it; neither is it to an id with no sheet in the cast.
// Nothing is told on Output.Refused. The fighter beside them is refused.
func (s *StrikeCourierTestSuite) TestARiderToAReceiverWithNoSheetIsAskedNothing() {
	from := sourced{Holder: heroID, Status: "dagger"}
	var place, nobody, fighter bool
	probe := &guardProbe{ask: func(_ context.Context, cast *Participants) error {
		if err := cast.courier.openPlace("pool"); err != nil {
			return err
		}
		var err error
		if place, err = cast.courier.riderNotHeld(from, status.Apply{Status: unholdable, To: "pool"}); err != nil {
			return err
		}
		if nobody, err = cast.courier.riderNotHeld(from, status.Apply{Status: unholdable, To: "nobody"}); err != nil {
			return err
		}
		fighter, err = cast.courier.riderNotHeld(from, status.Apply{Status: unholdable, To: allyID})
		return err
	}}

	out, err := s.run(probe, s.three(nil, nil, nil)...)

	s.Require().NoError(err)
	s.Require().NoError(probe.err)
	s.False(place, "a place is asked nothing")
	s.False(nobody, "nor an id with no sheet")
	s.True(fighter, "the fighter cannot hold it")
	s.Require().Len(out.Refused, 1, "only the fighter's refusal is told")
	s.Equal(allyID, out.Refused[0].Holder)
}

// Door: giftMachine's step. A gift whose door charged nothing (a run with
// no payment, which Input.Validate refuses before it starts) refuses as a
// bad step instead of reporting a gift nobody was given.
func (s *StrikeCourierTestSuite) TestAGiftTheDoorChargedNothingForRefuses() {
	var stepErr error
	probe := &guardProbe{ask: func(ctx context.Context, cast *Participants) error {
		gift := &giftMachine{ref: "action_surge", actorID: heroID, price: &combat.SpendProfile{
			GrantSlots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		}}
		step, err := gift.Start(ctx, cast)
		if err != nil {
			return err
		}
		gather, ok := step.(Gather)
		s.Require().True(ok, "the gift's one step gathers, not %T", step)
		_, stepErr = gather.run(ctx, nil)
		return nil
	}}

	_, err := s.run(probe, s.three(nil, nil, nil)...)

	s.Require().NoError(err)
	s.Require().NoError(probe.err)
	s.Require().ErrorIs(stepErr, ErrBadStep)
	s.ErrorContains(stepErr, "the door charged none")
}
