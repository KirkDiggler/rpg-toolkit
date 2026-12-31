// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// payer_test.go: one check holds every machine built for one user from a
// description to "the one who uses it pays" (rpg-project#2044): a cast, a
// gift, an effect, and so a thing's activation and a reaction's effect,
// which reach resolution as effects. Each is refused as a bad action in
// preflight, naming the payer, before anything is paid on either sheet.

// TestTheOneWhoUsesADescriptionPaysForIt: each machine a session door
// builds from a description, paid by another, is refused before the door.
// Catches: a machine kind the check misses (a cast refused only at the
// payment, a thing's or a reaction's effect paid by whoever is named).
func TestTheOneWhoUsesADescriptionPaysForIt(t *testing.T) {
	t.Run("a cast", func(t *testing.T) {
		s := setUp(t, new(CastStatusTestSuite))
		d := s.definition(spells.Bless)
		party := s.party(nil)
		party[0] = caster(party[0])
		s.scenes.cost = &Cost{PayerID: heroID, Profile: combatActions.CloneSpendProfile(d.Cost), SpellTurn: "run/1/" + heroID}
		out, err := s.castDefined(d, "bless-1", []string{heroID}, "", dice.NewRoller(), party...)
		require.ErrorIs(t, err, ErrBadAction)
		require.NotErrorIs(t, err, ErrBadCost, "refused in preflight, not at the payment")
		require.Contains(t, err.Error(), heroID)
		require.Nil(t, out)
		require.Equal(t, 4, party[0].Character.Resources[resources.SpellSlotLevel1].Current, "the hero spends no slot")
		require.Equal(t, 4, party[2].Character.Resources[resources.SpellSlotLevel1].Current, "nor the cleric")
	})

	ringSecondWind := func(s *ActivationTestSuite) *combatActions.Definition {
		d, err := features.DescribeFromRef(&features.DescribeFromRefInput{
			Ref: *refs.Features.SecondWind(), Parameters: json.RawMessage(`{"level": 1}`),
			Giver: dnd5eEvents.RollSource{
				Ref: &core.Ref{Module: "example", Type: "items", ID: "second_wind_ring"}, Name: "Second Wind ring", Label: "Ring level", SourceID: "ring-17",
			},
		})
		require.NoError(t, err)
		return d
	}
	for name, priced := range map[string]func(*combatActions.Definition) *combat.SpendProfile{
		"a thing's activation": func(d *combatActions.Definition) *combat.SpendProfile { return d.Cost },
		"a reaction's effect": func(d *combatActions.Definition) *combat.SpendProfile {
			return &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := setUp(t, new(ActivationTestSuite))
			data := s.fighterAt(1, 4, 12)
			d := ringSecondWind(s)
			d.Cost = priced(d)
			machine, err := NewAction(&ActionInput{Definition: *d, AttackerID: activationFighterID, Roller: fixedRoller{face: 6}})
			require.NoError(t, err)
			out, err := s.resolveOnBus(events.NewEventBus(), machine, s.effectWorld(),
				[]Participant{{Character: data}, s.wolfParticipant()}, s.effectCost(d, wolfID))
			require.ErrorIs(t, err, ErrBadAction)
			require.NotErrorIs(t, err, ErrCannotPay, "refused in preflight, not at the payment")
			require.Contains(t, err.Error(), wolfID)
			require.Nil(t, out)
			require.Equal(t, 4, data.HitPoints, "nothing landed")
		})
	}
}
