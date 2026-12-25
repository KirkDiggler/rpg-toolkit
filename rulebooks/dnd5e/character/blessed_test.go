// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

func (s *ConcentrationKeeperSuite) TestBlessOwnersCleanUpOnlyTheirOwnRecipientsAfterReload() {
	var owners []*Character
	var children []dnd5eEvents.ConditionBehavior
	for _, caster := range []string{"cleric-a", "cleric-b"} {
		child, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Blessed(),
			MemberID: "target", SourceID: caster, SourceRef: refs.Spells.Bless(),
		})
		s.Require().NoError(err)
		children = append(children, child)
		hold, err := currentHoldFixture(holdFixtureInput{Member: caster, Source: refs.Spells.Bless(), Name: "Bless", Turns: 10, Skip: true,
			Members: []conditions.LinkedMemberBinding{{Key: "target", Address: child.ConditionAddress(), Mode: conditions.LinkComposed}}})
		s.Require().NoError(err)
		data := s.bardData(hold)
		data.ID = caster
		owner, err := Load(s.ctx, data)
		s.Require().NoError(err)
		owners = append(owners, owner)
	}
	data := s.bardData(children...)
	data.ID = "target"
	target, err := Load(s.ctx, data)
	s.Require().NoError(err)
	target, err = Load(s.ctx, mustToData(s.T(), target))
	s.Require().NoError(err)
	s.bind(append(owners, target)...)
	s.Require().NoError(dnd5eEvents.ConditionRemovedTopic.On(s.bus).Publish(s.ctx, dnd5eEvents.ConditionRemovedEvent{
		MemberID: "cleric-a", ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "application:cleric-a",
		Reason: conditions.ConcentrationEndedRecast,
	}))
	s.Empty(authored(owners[0]))
	s.Require().Len(authored(owners[1]), 1)
	s.Require().Len(authored(target), 1)
	s.Equal([]string{"cleric-b"}, heldSources(target))
}
