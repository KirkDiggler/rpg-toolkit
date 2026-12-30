// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// EveryGivingSuite gives every status the root module's givers give (each
// cast, feature and combat ability), with the exact With each giver builds
// plus only what the courier fills (the giver; the link, for
// concentrating; the other party; the chosen option), through the
// rulebook game. A key the status does not read is refused here, in this
// module, rather than later in the courier.
type EveryGivingSuite struct {
	suite.Suite
}

func TestEveryGivingSuite(t *testing.T) { suite.Run(t, new(EveryGivingSuite)) }

// giving is one status a giver gives: its name for the failure message, the
// giving, and what the courier adds.
type giving struct {
	name   string
	status *actions.StatusGiving
	adds   map[string]any
}

// give gives g from the rulebook game.
func (s *EveryGivingSuite) give(g giving) {
	s.Require().NotNil(g.status, g.name)
	with := map[string]any{status.GiverHole: "giver-1"}
	for name, value := range g.status.With {
		with[name] = value
	}
	for name, value := range g.adds {
		with[name] = value
	}
	_, err := status.RulebookGame().Give(&status.GiveInput{ID: g.status.ID, With: with})
	s.NoError(err, "%s gives %s with %v", g.name, g.status.ID, with)
}

// castGivings is every status a cast of spell gives: each effect's status
// once per option it reads, its on-hit statuses, and concentrating.
func castGivings(spell spells.Spell, profile *actions.CastProfile) []giving {
	var out []giving
	for index, effect := range profile.Effects {
		if effect.Status == nil {
			continue
		}
		name := fmt.Sprintf("%s effect %d", spell, index)
		base := map[string]any{}
		if effect.CounterpartHole != "" {
			base[effect.CounterpartHole] = "other-1"
		}
		if len(effect.WithByOption) == 0 {
			out = append(out, giving{name: name, status: effect.Status, adds: base})
		}
		for option, adds := range effect.WithByOption {
			with := map[string]any{}
			for k, v := range base {
				with[k] = v
			}
			for k, v := range adds {
				with[k] = v
			}
			out = append(out, giving{name: name + " option " + option, status: effect.Status, adds: with})
		}
	}
	if profile.Attack != nil {
		for index := range profile.Attack.OnHitStatuses {
			out = append(out, giving{name: fmt.Sprintf("%s on hit %d", spell, index), status: &profile.Attack.OnHitStatuses[index]})
		}
	}
	if profile.Concentrating != nil {
		out = append(out, giving{name: string(spell) + " concentrating", status: profile.Concentrating,
			adds: map[string]any{status.LinkHole: "cast-1"}})
	}
	return out
}

func (s *EveryGivingSuite) TestEveryCastsStatusesAreGiven() {
	held := []spells.HeldWeapon{{Slot: "main_hand", ItemID: "club-1", WeaponID: weapons.Club, Name: "Club"}}
	for id := range spells.SpellData {
		for _, weapons := range [][]spells.HeldWeapon{held, append(append([]spells.HeldWeapon(nil), held...),
			spells.HeldWeapon{Slot: "off_hand", ItemID: "club-2", WeaponID: weapons.Club, Name: "Club"})} {
			definition := spells.CastDefinition(spells.CastDefinitionInput{
				Spell: id, SpellSaveDC: 13, SpellAttackBonus: 5, SpellcastingAbility: abilities.WIS, HeldWeapons: weapons,
			})
			if definition == nil {
				continue
			}
			for _, g := range castGivings(id, definition.Cast) {
				s.give(g)
			}
		}
	}
}

func (s *EveryGivingSuite) TestEveryFeaturesStatusIsGiven() {
	for _, level := range []int{1, 9, 16, 20} {
		d, err := newRageForTest("rage").Definition(newStubEntityWithRage("barbarian-1", level))
		s.Require().NoError(err)
		s.give(giving{name: fmt.Sprintf("rage at %d", level), status: d.Effect.Status})
	}
	d, err := DescribeFromRef(&DescribeFromRefInput{
		Ref: *refs.Features.Rage(), Parameters: json.RawMessage(`{"damage_bonus": 3}`),
		Giver: dnd5eEvents.RollSource{Ref: refs.Classes.Barbarian(), Name: "Orc", Label: "Orc", SourceID: "orc-1"},
	})
	s.Require().NoError(err)
	s.give(giving{name: "a fixed rage", status: d.Effect.Status})

	for name, giver := range map[string]actions.GivesStatus{
		"reckless attack":    &RecklessAttack{},
		"bardic inspiration": NewBardicInspiration(),
		"dodge":              combatabilities.NewDodge("dodge-1"),
		"disengage":          combatabilities.NewDisengage("disengage-1"),
		"help":               combatabilities.NewHelp("help-1"),
		"hide":               combatabilities.NewHide("hide-1"),
	} {
		s.give(giving{name: name, status: giver.StatusGiven().Status})
	}

	options, err := (&StepOfTheWind{}).Options(walker{speed: 30})
	s.Require().NoError(err)
	for _, option := range options {
		if _, gives := option.Definition.StatusOnUser(); !gives {
			continue // Dash is only its price: it gives no status
		}
		s.give(giving{name: "step of the wind: " + option.Key, status: option.Definition.Effect.Status})
	}
}
