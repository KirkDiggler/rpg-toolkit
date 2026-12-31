// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// payer_test.go: one check holds every machine that charges to "the one
// who acts pays" (rpg-project#2044, extended by rpg-project#2039): a cast, a
// gift, an effect (and so a thing's activation and a reaction's effect), an
// activation, a strike and a sequence. Each, paid by another, is refused as
// a bad action in preflight, naming both, before anything is paid on either
// sheet; a machine that names no one who acts is not priced at this door
// yet, and a payment sent to one is refused.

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

// TestTheOneWhoActsPaysForEveryMachineThatCharges: the payer check holds
// every machine that charges (rpg-project#2039), not only those built from
// a description. An activation (Dodge) and a strike, each paid by another,
// are refused in preflight, naming both, with nothing paid on either sheet;
// a machine that names no one who acts (a boundary) is not priced at this
// door yet, and a payment sent to it is refused.
// Catches: a machine kind the check misses, which would charge whoever a
// caller named while the actor acts free.
func TestTheOneWhoActsPaysForEveryMachineThatCharges(t *testing.T) {
	oneAction := func(payer string) *Cost {
		return &Cost{PayerID: payer, Profile: &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
			Turn: &Turn{Number: 1, Speed: 30}}
	}
	fighting := func(p Participant) Participant {
		p.Character.ActionEconomy = &character.ActionEconomyData{
			TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
		}
		return p
	}

	for name, build := range map[string]func() (Machine, string){
		"an activation": func() (Machine, string) {
			m, err := NewActivation(&ActivationInput{MemberID: heroID, Ability: refs.CombatAbilities.Dodge(),
				Roller: dice.NewRoller(), ApplicationID: "dodge-1"})
			require.NoError(t, err)
			return m, allyID
		},
		"a strike": func() (Machine, string) {
			return NewStrike(&StrikeInput{AttackerID: heroID, TargetID: allyID, Definition: dagger(),
				Chooser: takeEveryOffer{}, Roller: &facesRoller{faces: []int{15, 3}}}), courierClericID
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := setUp(t, new(ActivateStatusTestSuite))
			machine, payer := build()
			cast := []Participant{fighting(Participant{Character: s.fixtures.barbarian(2)}),
				fighting(s.scenes.member(allyID)), fighting(s.scenes.member(courierClericID))}
			out, err := s.resolve(machine, dice.NewRoller(), oneAction(payer), cast...)
			require.ErrorIs(t, err, ErrBadAction)
			require.Contains(t, err.Error(), `"`+heroID+`" acts, "`+payer+`" was named to pay`)
			require.Nil(t, out)
			for _, p := range cast {
				require.Equal(t, 1, p.Character.ActionEconomy.ActionsRemaining, "%s paid nothing", p.ID())
			}
		})
	}

	t.Run("a machine with no one who acts", func(t *testing.T) {
		s := setUp(t, new(ActivateStatusTestSuite))
		machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, allyID)}})
		require.NoError(t, err)
		hero := fighting(Participant{Character: s.fixtures.barbarian(2)})
		out, err := s.resolve(machine, dice.NewRoller(), oneAction(heroID), hero, s.scenes.member(allyID))
		require.ErrorIs(t, err, ErrBadAction)
		require.Contains(t, err.Error(), "names no one who acts and is not priced at this door yet")
		require.Nil(t, out)
		require.Equal(t, 1, hero.Character.ActionEconomy.ActionsRemaining, "nothing is charged")
	})
}

// TestAMultiattackIsPaidByTheOneWhoMakesIt: a sequence (a monster's
// multiattack, built by NewAction) is paid by its attacker; another named
// to pay is refused in preflight.
func TestAMultiattackIsPaidByTheOneWhoMakesIt(t *testing.T) {
	machine, err := NewAction(&ActionInput{
		Definition: twoClaws(), AttackerID: wolfID, TargetID: heroID,
		Components: []combatActions.Definition{validMeleeDefinition()}, Roller: dice.NewRoller(),
	})
	require.NoError(t, err)
	out, err := Resolve(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: monsters.NewWolf(wolfID).ToData()}, {Character: actionHero()}},
		Machine:      machine,
		Cost:         &Cost{PayerID: heroID, Profile: &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: dice.NewRoller(), Actors: Actors,
		},
	})
	require.ErrorIs(t, err, ErrBadAction)
	require.Contains(t, err.Error(), `"`+wolfID+`" acts, "`+heroID+`" was named to pay`)
	require.Nil(t, out)
}
