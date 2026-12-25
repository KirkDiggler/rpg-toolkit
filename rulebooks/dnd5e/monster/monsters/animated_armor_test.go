// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/suite"
)

type AnimatedArmorTestSuite struct {
	suite.Suite
}

func TestAnimatedArmorSuite(t *testing.T) {
	suite.Run(t, new(AnimatedArmorTestSuite))
}

func (s *AnimatedArmorTestSuite) TestNewAnimatedArmor() {
	armor := NewAnimatedArmor("animated-armor-1")

	s.Require().NotNil(armor)
	s.Assert().Equal("animated-armor-1", armor.GetID())
	s.Assert().Equal("Animated Armor", armor.Name())

	// Check stats
	s.Assert().Equal(33, armor.HP())
	s.Assert().Equal(33, armor.MaxHP())
	s.Assert().Equal(18, armor.AC())

	// Check ability scores
	scores := armor.AbilityScores()
	s.Assert().Equal(14, scores[abilities.STR])
	s.Assert().Equal(11, scores[abilities.DEX])
	s.Assert().Equal(13, scores[abilities.CON])
	s.Assert().Equal(1, scores[abilities.INT])
	s.Assert().Equal(3, scores[abilities.WIS])
	s.Assert().Equal(1, scores[abilities.CHA])

	// Check speed
	speed := armor.Speed()
	s.Assert().Equal(25, speed.Walk)

	// The SRD's Multiattack (two slams) first, then the one slam it scripts
	// twice. One component, two steps: a sequence is a script over a
	// repertoire, not a second copy of the attack.
	actions := armor.Actions()
	s.Require().GreaterOrEqual(len(actions), 2)
	s.Assert().Equal(refs.MonsterActions.AnimatedArmorMultiattack(), &actions[0].Ref)
	s.Require().NotNil(actions[0].Sequence)
	s.Assert().Equal([]combatActions.SequenceStep{
		{Action: *refs.MonsterActions.AnimatedArmorSlam()},
		{Action: *refs.MonsterActions.AnimatedArmorSlam()},
	}, actions[0].Sequence.Steps)
	s.Assert().Equal(refs.MonsterActions.AnimatedArmorSlam(), &actions[1].Ref)
}

// TestAnimatedArmorImmunitiesLoadedFromData proves the two immunities (one id held twice) survive the save: loaded back from its data, the
// monster holds the statuses it was made with, each filling intact.
func (s *AnimatedArmorTestSuite) TestAnimatedArmorImmunitiesLoadedFromData() {
	ctx := context.Background()

	made := NewAnimatedArmor("animated-armor-1")
	data := made.ToData()
	s.Require().NotEmpty(data.Statuses)

	loaded, err := monster.LoadFromData(ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	defer func() { _ = loaded.Cleanup(ctx) }()

	s.Equal(data.Statuses, loaded.ToData().Statuses)
}

// TestAnimatedArmorIsMintedBoundAndRead is the armor as a game brings it in:
// minted, loaded on a bus, its conditions bound by the application binder
// (it carries none: both immunities are statuses, one id held twice, so no
// repeated condition address can refuse it), and its statuses read: each
// immunity answers a hit of its type, and blindsight that is blind beyond
// its radius reads 60 feet of sight.
func (s *AnimatedArmorTestSuite) TestAnimatedArmorIsMintedBoundAndRead() {
	ctx := context.Background()
	bus := events.NewEventBus()
	loaded, err := monster.LoadFromData(ctx, NewAnimatedArmor("armor-1").ToData(), bus)
	s.Require().NoError(err)
	defer func() { _ = loaded.Cleanup(ctx) }()

	s.Empty(loaded.GetConditions(), "its traits are statuses, not conditions")
	binding, err := conditions.BindApplications(&conditions.BindApplicationsInput{
		Participants: []conditions.ParticipantConditions{{MemberID: "armor-1", Conditions: loaded.GetConditions()}},
		Bus:          bus,
	})
	s.Require().NoError(err, "the binder admits the armor")
	s.Require().NotNil(binding)

	held, err := status.RulebookGame().LoadHeld(loaded.Statuses())
	s.Require().NoError(err)
	for _, kind := range []effects.Value{status.Poison, status.Psychic} {
		var said []status.Do
		for _, a := range held.Ask(effects.Event{Subject: status.Damaged, Facts: effects.Facts{status.FacetType: kind}}) {
			if a.State == effects.Applies {
				said = append(said, a.Do...)
			}
		}
		s.Equal([]status.Do{status.Immunity{Label: "Immunity", Type: kind}}, said, "immune to %s", kind)
	}

	read, err := status.ReadSheet(held, status.SheetFacts{})
	s.Require().NoError(err)
	s.Equal(60, read.SightFeet(loaded.SightFeet()), "blind beyond its blindsight's 60 feet")
}

// TestAnimatedArmorsFrameValidates: the frame a courier builds of what the
// armor holds, one row per status at its address (the status's ref, no
// source) with what it was given with (status.GivenKey, the encounter's
// Given), validates, and both immunities are listed.
func (s *AnimatedArmorTestSuite) TestAnimatedArmorsFrameValidates() {
	var held []contributions.HeldCondition
	for _, d := range NewAnimatedArmor("armor-1").Statuses() {
		given, err := status.GivenKey(d.With)
		s.Require().NoError(err)
		held = append(held, contributions.HeldCondition{Ref: status.RefOf(d.ID).String(), Given: given})
	}
	frame := contributions.Frame{Actor: "goblin", Action: contributions.ActionFacts{Roll: contributions.Known(contributions.RollKindAttack)},
		Held: []contributions.MemberHeld{{Member: "armor-1", Conditions: held}}}
	s.Require().NoError(frame.Validate())
	immune := 0
	for _, h := range held {
		if h.Ref == status.RefOf("immunity").String() {
			immune++
		}
	}
	s.Equal(2, immune, "both immunities are held")
}
