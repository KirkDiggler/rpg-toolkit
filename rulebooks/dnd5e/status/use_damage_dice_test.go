// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// UseDamageDiceSuite: the one place a weapon's damage dice are decided
// from what its wielder's statuses answer (rpg-project#2036): a Use's Dice
// replaces the weapon's own; its DiceAtLeast is the higher of the two.
type UseDamageDiceSuite struct {
	suite.Suite
}

func TestUseDamageDiceSuite(t *testing.T) { suite.Run(t, new(UseDamageDiceSuite)) }

// Door: Use.DamageDice.
func (s *UseDamageDiceSuite) TestTheDiceAWeaponRolls() {
	for _, tc := range []struct {
		name string
		use  status.Use
		own  string
		want string
	}{
		{"no die given: the weapon's own", status.Use{Ability: []effects.Value{status.Dex}}, "1d6", "1d6"},
		{"a replacement replaces, smaller or not", status.Use{Dice: "1d8"}, "1d10", "1d8"},
		{"a replacement wins over an at-least die", status.Use{Dice: "1d4", DiceAtLeast: "1d10"}, "1d6", "1d4"},
		{"at least, and higher: the given die", status.Use{DiceAtLeast: "1d6"}, "1d4", "1d6"},
		{"at least, and lower: the weapon's own", status.Use{DiceAtLeast: "1d4"}, "1d8", "1d8"},
		{"at least, and equal: the weapon's own", status.Use{DiceAtLeast: "1d8"}, "1d8", "1d8"},
		{"an unarmed strike's 1d1 takes the die", status.Use{DiceAtLeast: "1d4"}, "1d1", "1d4"},
		{"higher by average, not by size", status.Use{DiceAtLeast: "1d10"}, "2d6", "2d6"},
	} {
		got, err := tc.use.DamageDice(tc.own)
		s.Require().NoError(err, tc.name)
		s.Equal(tc.want, got, tc.name)
	}
}

// Door: Use.DamageDice. Dice it cannot read are refused, never guessed.
func (s *UseDamageDiceSuite) TestDiceItCannotReadAreRefused() {
	_, err := status.Use{DiceAtLeast: "1d4"}.DamageDice("a lot")
	s.Require().Error(err)
	s.Contains(err.Error(), `"a lot"`)

	_, err = status.Use{DiceAtLeast: "d"}.DamageDice("1d4")
	s.Require().Error(err)
	s.Contains(err.Error(), `"d"`)
}

// Door: Fill. DiceAtLeastBy picks DiceAtLeast at the holder's number and
// is cleared once read, as DiceBy picks Dice.
func (s *UseDamageDiceSuite) TestFillStepsTheAtLeastDie() {
	steps := &status.Steps{Number: "monk_level", Dice: map[int]string{1: "1d4", 5: "1d6"}}
	for level, want := range map[int]string{1: "1d4", 4: "1d4", 5: "1d6", 20: "1d6"} {
		filled, err := status.Fill([]status.Do{status.Use{DiceAtLeastBy: steps}}, map[string]int{"monk_level": level})
		s.Require().NoError(err)
		s.Equal([]status.Do{status.Use{DiceAtLeast: want}}, filled, "level %d", level)
	}
	_, err := status.Fill([]status.Do{status.Use{DiceAtLeastBy: steps}}, nil)
	s.EqualError(err, `no number called "monk_level"`)
}

// Door: UseOf. Two statuses giving different at-least dice are the
// player's pick, as two replacements are; the same one folds.
func (s *UseDamageDiceSuite) TestUseOfFoldsOrRefusesAtLeastDice() {
	same, err := status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{DiceAtLeast: "1d6"}},
		{Status: "b", Use: status.Use{DiceAtLeast: "1d6"}},
	})
	s.Require().NoError(err)
	s.Equal(status.Use{DiceAtLeast: "1d6"}, same)

	_, err = status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{DiceAtLeast: "1d6"}},
		{Status: "b", Use: status.Use{DiceAtLeast: "1d8"}},
	})
	s.ErrorIs(err, status.ErrUseConflict)

	_, err = status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{DiceAtLeast: "1d6"}},
		{Status: "b", Use: status.Use{Dice: "1d8"}},
	})
	s.ErrorIs(err, status.ErrUseConflict, "a replacement and an at-least die on one weapon: the player's pick")
}
