// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// firstSwingers is a level-1 fighter, a level-5 fighter (two attacks) and a
// level-1 monk made through the draft (a Martial Arts bonus attack banked
// beside the attack), each made twice, identically, and put on turn 1.
func (s *CharacterAttackTestSuite) firstSwingers() map[string]func() *Character {
	onTurn := func(char *Character) *Character {
		_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
		s.Require().NoError(err)
		return char
	}
	return map[string]func() *Character{
		"fighter 1": func() *Character { return onTurn(s.load(s.martialHero())) },
		"fighter 5": func() *Character {
			data := s.martialHero()
			data.Level = 5
			data.Levels = syntheticLevels(classes.Fighter, 5)
			return onTurn(s.load(data))
		},
		"monk 1": func() *Character {
			char, err := levelOneDraftOf(s.T(), classes.Monk).ToCharacter(s.ctx, "monk", events.NewEventBus())
			s.Require().NoError(err)
			return onTurn(char)
		},
	}
}

// Catches the first swing's price hiding the attack it spends
// (rpg-project#2060, rpg-toolkit#3280's review): the Attack action's first
// swing spends one attack and banks the action's whole grant, so the price
// says the swing spends an attack, as every later swing's does.
func (s *CharacterAttackTestSuite) TestTheFirstSwingSaysItSpendsAnAttack() {
	for name, make := range s.firstSwingers() {
		char := make()
		swing, err := CostOfSwing(char)
		s.Require().NoError(err, name)
		action, err := CostOfAttack(char)
		s.Require().NoError(err, name)

		s.Equal(1, swing.Capacity[combat.CapacityAttack], "%s: the swing spends one attack", name)
		s.Equal(action.Grants, swing.Grants, "%s: and banks all the Attack action banks", name)
		s.Equal(action.Slots, swing.Slots, name)
		spent, err := combatActions.Definition{Cost: swing}.SpentCapacity()
		s.Require().NoError(err, name)
		s.Equal(combat.CapacityAttack, spent, name)
		s.Require().NoError(swing.Validate(), name)

		s.Require().NoError(combat.Pay(char, swing), name)
		later, err := CostOfSwing(char)
		s.Require().NoError(err, name)
		if char.CapacityLeft(combat.CapacityAttack) > 0 {
			s.Equal(map[combat.CapacityType]int{combat.CapacityAttack: 1}, later.Capacity, "%s: a later swing is the strike alone", name)
		}
	}
}

// Catches a first swing that charges the attack twice or banks it twice:
// paid, the sheet is byte for byte what the old netted price left
// (the action's grant less the one attack, written once), so every number
// the swing moves is the same as before.
func (s *CharacterAttackTestSuite) TestTheFirstSwingLeavesTheSheetAsTheNettedPriceDid() {
	for name, make := range s.firstSwingers() {
		char, twin := make(), make()
		swing, err := CostOfSwing(char)
		s.Require().NoError(err, name)
		s.Require().NoError(combat.Pay(char, swing), name)
		s.Require().NoError(combat.Pay(twin, netted(swing)), name)

		got, err := json.Marshal(untimed(mustToData(s.T(), char)))
		s.Require().NoError(err, name)
		want, err := json.Marshal(untimed(mustToData(s.T(), twin)))
		s.Require().NoError(err, name)
		s.JSONEq(string(want), string(got), name)
		s.Equal(string(want), string(got), "%s: byte for byte", name)
	}
}

// untimed is data with its two clock stamps cleared: the twins are made a
// moment apart, and nothing else about them differs.
func untimed(data *Data) *Data {
	data.CreatedAt, data.UpdatedAt = time.Time{}, time.Time{}
	return data
}

// netted is the first swing's price as asOnePayment wrote it before
// rpg-project#2060: each capacity the price spends taken out of what it
// banks, so the price spends none and banks the rest.
func netted(p *combat.SpendProfile) *combat.SpendProfile {
	out := *p
	out.Capacity, out.Grants = nil, nil
	for key, want := range p.Capacity {
		if owed := want - p.Grants[key]; owed > 0 {
			out.Capacity = put(out.Capacity, key, owed)
		}
	}
	for key, banked := range p.Grants {
		if left := banked - p.Capacity[key]; left > 0 {
			out.Grants = put(out.Grants, key, left)
		}
	}
	return &out
}
