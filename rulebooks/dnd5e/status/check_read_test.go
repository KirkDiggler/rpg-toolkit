// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// CheckReadSuite is the ability check as a question ([status.Check],
// rpg-project#1949): the facts it is asked with ([status.CheckFacts]) and
// what held statuses add to it ([status.ReadCheck]), read here the way the
// sheet reads it and the roll's check door will.
type CheckReadSuite struct {
	suite.Suite
	held    []status.Data
	numbers map[string]int
}

func TestCheckReadSuite(t *testing.T) { suite.Run(t, new(CheckReadSuite)) }

func (s *CheckReadSuite) SetupTest() {
	given, err := status.RulebookGame().Give(&status.GiveInput{ID: "jack_of_all_trades"})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	s.held = []status.Data{data}
	s.numbers = map[string]int{"proficiency": 3, status.NumberHalfProficiency: 1}
}

// A check without proficiency gets half the proficiency bonus, named; one
// with it gets nothing.
func (s *CheckReadSuite) TestJackAddsOnlyWithoutProficiency() {
	out, err := status.RulebookCheck(s.held, s.numbers, status.CheckFacts(status.Dex, false))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}}, out)

	out, err = status.RulebookCheck(s.held, s.numbers, status.CheckFacts(status.Dex, true))
	s.Require().NoError(err)
	s.Empty(out, "never stacked with proficiency")
}

// An asker that cannot say whether the check adds the proficiency bonus
// gets no bonus from Jack: on the sheet it is not shown, and at the roll
// the courier refuses the Depends, naming the fact.
func (s *CheckReadSuite) TestAnUnsaidProficiencyFailsClosed() {
	out, err := status.RulebookCheck(s.held, s.numbers, effects.Facts{status.FacetAbility: status.Dex})
	s.Require().NoError(err)
	s.Empty(out, "never a guessed bonus")

	held, err := status.RulebookGame().LoadHeld(s.held)
	s.Require().NoError(err)
	said := held.Ask(effects.Event{Subject: status.Check,
		Facts: effects.Facts{status.FacetAbility: status.Dex}, Numbers: s.numbers})
	s.Require().Len(said, 1)
	s.Equal(effects.Depends, said[0].State, "the roll's courier refuses a Depends (law 9): never a wrong bonus")
}

// Initiative reads the same number: half the proficiency bonus.
func (s *CheckReadSuite) TestJackAddsToInitiative() {
	limits, err := status.RulebookLimits(s.held, s.numbers)
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}}, limits.Initiative)
}

// seenBonus adds 2 to a check only when the holder is seen: the sheet is
// not asked whether she is, so it is no sheet bonus.
var seenBonus = status.Status{
	Name: "seen_bonus", Title: "Seen Bonus", Again: effects.Ignore,
	Effects: []status.Effect{{
		Name: "seen checks", On: []effects.Subject{status.Check},
		When: []effects.When{{status.FacetSeen: {status.Yes}}},
		Do:   []status.Do{status.Bonus{Amount: 2}},
	}},
}

// diceBonus adds 1d4 to every check: a die is rolled, so it is no sheet
// bonus.
var diceBonus = status.Status{
	Name: "dice_bonus", Title: "Dice Bonus", Again: effects.Ignore,
	Effects: []status.Effect{{
		Name: "dice checks", On: []effects.Subject{status.Check},
		Do: []status.Do{status.Bonus{Amount: 1, Dice: "1d4"}},
	}},
}

// A check bonus the sheet cannot show (one gated on a fact the sheet is
// not asked, one with a die) is skipped by itself: Jack, beside them,
// still shows, and the read does not fail.
func (s *CheckReadSuite) TestABonusTheSheetCannotShowIsSkippedByItself() {
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), seenBonus, diceBonus)})
	s.Require().NoError(err)
	held := append([]status.Data(nil), s.held...)
	for _, id := range []string{"seen_bonus", "dice_bonus"} {
		given, err := game.Give(&status.GiveInput{ID: id})
		s.Require().NoError(err)
		data, err := status.ToData(given.Status)
		s.Require().NoError(err)
		held = append(held, data)
	}
	out, err := game.ReadCheck(held, s.numbers, status.CheckFacts(status.Wis, false))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}}, out)
}

// A read that cannot be made at all is an error the caller sees: a held
// status the rulebook does not have.
func (s *CheckReadSuite) TestABrokenReadIsAnError() {
	out, err := status.RulebookCheck(append(s.held, status.Data{ID: "no_such_status"}), s.numbers, status.CheckFacts(status.Wis, false))
	s.Require().ErrorIs(err, status.ErrNotInGame)
	s.Nil(out)
}

// Every creature has half_proficiency: a stat block can hold Jack, whose
// initiative reads it.
func (s *CheckReadSuite) TestAnyoneHasHalfProficiency() {
	for _, st := range status.Rulebook() {
		if st.Name == "jack_of_all_trades" {
			s.NoError(status.AnyoneCanHold(st))
			return
		}
	}
	s.Fail("the rulebook holds Jack of All Trades")
}

// A check bonus reading a number the sheet does not have cannot be read:
// an error, not a skipped bonus.
func (s *CheckReadSuite) TestAMissingNumberIsAnError() {
	broken := status.Status{
		Name: "broken_bonus", Title: "Broken Bonus", Again: effects.Ignore,
		Effects: []status.Effect{{
			Name: "checks", On: []effects.Subject{status.Check},
			Do: []status.Do{status.Bonus{AmountFrom: "no_such_number"}},
		}},
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), broken)})
	s.Require().NoError(err)
	given, err := game.Give(&status.GiveInput{ID: "broken_bonus"})
	s.Require().NoError(err)
	data, err := status.ToData(given.Status)
	s.Require().NoError(err)
	out, err := game.ReadCheck(append(s.held, data), s.numbers, status.CheckFacts(status.Wis, false))
	s.Require().Error(err)
	s.Contains(err.Error(), "no_such_number")
	s.Nil(out)
}
