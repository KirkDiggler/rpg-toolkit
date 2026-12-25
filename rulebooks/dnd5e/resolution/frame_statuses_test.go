// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// castHeldProbe is a statuses door that frames what the cast holds
// ([castHeld]), as every execution frame does, and keeps it.
type castHeldProbe struct {
	held []contributions.MemberHeld
	on   bool
}

func (p *castHeldProbe) doorShape() doorShape { return shapeStatuses }

func (p *castHeldProbe) Start(_ context.Context, cast *Participants) (Step, error) {
	p.on = cast.courier != nil
	held, err := castHeld(cast, cast.IDs())
	if err != nil {
		return nil, err
	}
	p.held = held
	return Done{Outcome: captureOutcome{}}, nil
}

// TestAFrameOnStatusesListsWhatTheCourierHolds: on the statuses path the
// frame lists what the animated armor holds as the courier holds it, one
// row per status at its address with its GivenKey as Given, so both
// immunities are framed and the frame validates.
func (s *WalkTestSuite) TestAFrameOnStatusesListsWhatTheCourierHolds() {
	armor := monsters.NewAnimatedArmor(walkSkeletonID).ToData()
	s.holdNoCondition(nil, armor)
	probe := &castHeldProbe{}
	_, err := Resolve(s.ctx, &Input{
		World: s.walkScene(previewSeen{}).ToData(), Game: s.game,
		Participants: []Participant{{Monster: armor}},
		Machine:      probe,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
			Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
		},
	})
	s.Require().NoError(err)
	s.Require().True(probe.on, "the call is on the statuses path")
	s.Require().Len(probe.held, 1)

	held := probe.held[0].Conditions
	for _, d := range armor.Statuses {
		given, err := status.GivenKey(d.With)
		s.Require().NoError(err)
		s.Contains(held, contributions.HeldCondition{Ref: status.RefOf(d.ID).String(), SourceID: d.Link, Given: given})
	}
	frame := contributions.Frame{Actor: walkSkeletonID, Target: contributions.Unknown[string](),
		Action: contributions.ActionFacts{Roll: contributions.Known(contributions.RollKindAttack)}, Held: probe.held}
	s.Require().NoError(frame.Validate())
}
