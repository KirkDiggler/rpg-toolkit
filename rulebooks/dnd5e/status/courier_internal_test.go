// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// DosSuite holds EncodeDos and DecodeDos to every kind the registry has:
// it fails when a kind is added without a sample here.
type DosSuite struct{ suite.Suite }

func TestDosSuite(t *testing.T) { suite.Run(t, new(DosSuite)) }

// everyDo is one of each kind with every field set.
var everyDo = []Do{
	Mode{Toward: ModeAdvantage},
	Bonus{Amount: 1, Dice: "1d4", AmountFrom: "con_mod", By: &Steps{Number: "level", Amount: map[int]int{1: 2},
		Dice: map[int]string{1: "1d6"}, Count: map[int]int{9: 1}}, AtLeast: new(0), DieFrom: "weapon_die", Count: 1,
		Subtract: true, Type: Radiant, NoCrit: true},
	Resistance{}, Immunity{}, Vulnerability{}, AutoFail{},
	Become{ArmorClass: 13, Weapon: effects.Facts{FacetReach: Melee}, Damage: 4},
	Reroll{Below: 2, Weapon: true},
	Apply{Status: "prone", To: "target", With: map[string]any{"link": "$link"}, Link: "trip#1"},
	End{Status: "blessed", Link: "bless#1", To: "everyone"},
	AskSave{To: "attacker", Ability: Wis, DC: 13, For: "sanctuary", DCFrom: "damage", DCHalf: true, DCPlus: 1},
	AskRoll{To: "holder", Against: 12, For: "grapple"},
	Offer{To: "holder", For: "shield", Costs: effects.Cost{TurnCost: {CostReaction: 1}, "spell slots": {"slots": 1}},
		Says: "Cast shield as a reaction?"},
	MakeAttack{To: "mover"},
	MakeAttack{To: "mover", Reach: Melee, Opportunity: true},
	DealDamage{Amount: 5, AmountFrom: "damage", Type: Cold, To: "attacker"},
	DealDamage{Dice: "2d8", Half: true, Type: Thunder, To: "saver"},
	Stop{},
	Move{Away: "giver", Feet: "10"},
	Show{What: "flames", Screen: ScreenWords, Words: "Hic.", Does: "dnd5e:activities:sway", Drawn: "dnd5e:visuals:flames"},
	Cannot{What: []effects.Value{CanMove, CanUnequip}},
	Base{Amount: 10, AmountFrom: []string{"dex_mod", "con_mod"}},
	Use{Ability: []effects.Value{Dex}, Dice: "1d8", DiceBy: &Steps{Number: "monk_level", Dice: map[int]string{1: "1d4"}}, Magical: true},
	CritRange{From: 19, FromNumber: "crit_from"},
	LeaveAt{HP: 1},
	Heal{Amount: 3, AmountFrom: "con_mod"},
	Pass{Rounds: 5},
	Relocate{To: "cells"},
	Compelled{Word: "flee", By: "$giver"},
	Count{Name: "rage", Rounds: 10, RoundsFrom: "rounds"},
	Obscures{Veil: VeilHeavy},
	SeesThrough{Veil: VeilAny, Feet: 60},
	Grant{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}},
}

func (s *DosSuite) TestEveryKindIsSampled() {
	sampled := map[string]bool{}
	for _, d := range everyDo {
		name, ok := nameOf(d)
		s.Require().True(ok, "%T", d)
		sampled[name] = true
	}
	for _, k := range kinds {
		s.True(sampled[k.name], "no sample of %q", k.name)
	}
}

func (s *DosSuite) TestEveryKindRoundTrips() {
	text, err := EncodeDos(everyDo)
	s.Require().NoError(err)
	back, err := DecodeDos(text)
	s.Require().NoError(err)
	s.Equal(everyDo, back)

	none, err := EncodeDos(nil)
	s.Require().NoError(err)
	back, err = DecodeDos(none)
	s.Require().NoError(err)
	s.Empty(back)
}

func (s *DosSuite) TestRefusals() {
	_, err := EncodeDos([]Do{Mode{}, nil})
	s.EqualError(err, "do 1: <nil> is not a kind")
	_, err = DecodeDos([]byte(`{"kind": "mode"}`))
	s.ErrorContains(err, "decode dos: ")
	_, err = DecodeDos([]byte(`[{"kind": "mode"}, {"kind": "wobble"}]`))
	s.EqualError(err, `do 1: unknown kind "wobble"`)
	_, err = DecodeDos([]byte(`[{"toward": "advantage"}]`))
	s.EqualError(err, "do 0: no kind")
	_, err = DecodeDos([]byte(`[{"kind": "heal", "amonut": 3}]`))
	s.EqualError(err, `do 0 (heal): json: unknown field "amonut"`)
}
