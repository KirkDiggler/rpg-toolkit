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
		{"a replacement is the normal damage the at-least die is held to", status.Use{Dice: "1d4", DiceAtLeast: "1d10"}, "1d6", "1d10"},
		{"a replacement higher than the at-least die stays", status.Use{Dice: "1d8", DiceAtLeast: "1d6"}, "1d4", "1d8"},
		{"a replacement and an at-least die of equal average: the replacement", status.Use{Dice: "2d4", DiceAtLeast: "1d9"}, "1d4", "2d4"},
		{"at least, and higher: the given die", status.Use{DiceAtLeast: "1d6"}, "1d4", "1d6"},
		{"at least, and lower: the weapon's own", status.Use{DiceAtLeast: "1d4"}, "1d8", "1d8"},
		{"at least, and equal: the weapon's own", status.Use{DiceAtLeast: "1d8"}, "1d8", "1d8"},
		{"at least, different dice of equal average: the weapon's own", status.Use{DiceAtLeast: "1d9"}, "2d4", "2d4"},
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

// Door: UseOf. A replacement and an at-least die are two stages of one
// attack, not rivals: both are kept. Two at-least dice fold to the higher
// by average, the first given on a tie (Tavern Brawler's d4 and the
// Unarmed Fighting style's d6 over one unarmed strike). Two different
// replacements stay the player's pick.
func (s *UseDamageDiceSuite) TestUseOfComposesTheTwoStages() {
	martialArts := status.SourcedUse{Status: "martial_arts", Use: status.Use{Ability: []effects.Value{status.Dex}, DiceAtLeast: "1d10"}}
	shillelagh := status.SourcedUse{Status: "shillelagh", Use: status.Use{Dice: "1d8", Magical: true}}
	for _, order := range [][]status.SourcedUse{{martialArts, shillelagh}, {shillelagh, martialArts}} {
		both, err := status.UseOf(order)
		s.Require().NoError(err, "%s first", order[0].Status)
		s.Equal(status.Use{Ability: []effects.Value{status.Dex}, Dice: "1d8", DiceAtLeast: "1d10", Magical: true}, both, "%s first", order[0].Status)
	}

	for _, order := range [][2]string{{"1d4", "1d6"}, {"1d6", "1d4"}} {
		higher, err := status.UseOf([]status.SourcedUse{
			{Status: "tavern_brawler", Use: status.Use{DiceAtLeast: order[0]}},
			{Status: "unarmed_fighting", Use: status.Use{DiceAtLeast: order[1]}},
		})
		s.Require().NoError(err, "%v", order)
		s.Equal(status.Use{DiceAtLeast: "1d6"}, higher, "%v", order)
	}

	tie, err := status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{DiceAtLeast: "2d4"}},
		{Status: "b", Use: status.Use{DiceAtLeast: "1d9"}},
	})
	s.Require().NoError(err)
	s.Equal(status.Use{DiceAtLeast: "2d4"}, tie, "equal averages: the first given")

	same, err := status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{DiceAtLeast: "1d6"}},
		{Status: "b", Use: status.Use{DiceAtLeast: "1d6"}},
	})
	s.Require().NoError(err)
	s.Equal(status.Use{DiceAtLeast: "1d6"}, same)

	_, err = status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{Dice: "1d6"}},
		{Status: "b", Use: status.Use{Dice: "1d8"}},
	})
	s.ErrorIs(err, status.ErrUseConflict, "two replacements: the player's pick, as on main")
}

// Door: UseOf. An at-least die it cannot read is refused, never guessed.
func (s *UseDamageDiceSuite) TestUseOfRefusesAnAtLeastDieItCannotRead() {
	_, err := status.UseOf([]status.SourcedUse{
		{Status: "a", Use: status.Use{DiceAtLeast: "1d6"}},
		{Status: "b", Use: status.Use{DiceAtLeast: "lots"}},
	})
	s.Require().Error(err)
	s.Contains(err.Error(), `"lots"`)
}

// Door: Fill. A missing number is ErrNoNumber, in the same words, so a
// caller can tell a status its holder cannot read from a broken sheet
// (rpg-project#2036 review: resolution's projection refuses that one
// attack).
func (s *UseDamageDiceSuite) TestAMissingNumberIsErrNoNumber() {
	steps := &status.Steps{Number: "monk_level", Dice: map[int]string{1: "1d4"}}
	_, err := status.Fill([]status.Do{status.Use{DiceAtLeastBy: steps}}, nil)
	s.Require().ErrorIs(err, status.ErrNoNumber)
	s.EqualError(err, `no number called "monk_level"`)
}

// Door: ArmorClassOf. A base reading a number the holder lacks is
// ErrNoNumber too.
func (s *UseDamageDiceSuite) TestArmorClassMissingANumberIsErrNoNumber() {
	_, err := status.ArmorClassOf(10, []status.Do{status.Base{Amount: 13, AmountFrom: []string{"dex_mod"}}}, nil)
	s.Require().ErrorIs(err, status.ErrNoNumber)
	s.EqualError(err, `no number called "dex_mod"`)
}
