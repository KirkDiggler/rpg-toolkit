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
	s.Equal(status.CheckRead{Bonuses: []status.Sourced{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1}}}, out)

	out, err = status.RulebookCheck(s.held, s.numbers, status.CheckFacts(status.Dex, true))
	s.Require().NoError(err)
	s.Empty(out.Bonuses, "never stacked with proficiency")
	s.Empty(out.Left, "and nothing left to the roll: Jack does not apply")
}

// An asker that cannot say whether the check adds the proficiency bonus
// gets no bonus from Jack: on the sheet it is not shown, and at the roll
// the courier refuses the Depends, naming the fact.
func (s *CheckReadSuite) TestAnUnsaidProficiencyFailsClosed() {
	out, err := status.RulebookCheck(s.held, s.numbers, effects.Facts{status.FacetAbility: status.Dex})
	s.Require().NoError(err)
	s.Empty(out.Bonuses, "never a guessed bonus")
	s.Equal([]status.LeftToRoll{{Status: "jack_of_all_trades", Title: "Jack of All Trades", Does: "+1",
		Why: "Depends on whether the check adds the proficiency bonus"}}, out.Left, "named as the roll's")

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

// seenPenalty takes 3 from a check only when the holder is seen: the sheet
// is not asked whether she is, so only the roll can say it.
var seenPenalty = status.Status{
	Name: "seen_penalty", Title: "Seen Penalty", Again: effects.Ignore,
	Effects: []status.Effect{{
		Name: "seen checks", On: []effects.Subject{status.Check},
		When: []effects.When{{status.FacetSeen: {status.Yes}}},
		Do:   []status.Do{status.Bonus{Amount: 3, Subtract: true}},
	}},
}

// diceBonus adds 2 and 1d4 to every check: the roll adds the 2 as a flat
// line and rolls the 1d4.
var diceBonus = status.Status{
	Name: "dice_bonus", Title: "Dice Bonus", Again: effects.Ignore,
	Effects: []status.Effect{{
		Name: "dice checks", On: []effects.Subject{status.Check},
		Do: []status.Do{status.Bonus{Amount: 2, Dice: "1d4"}},
	}},
}

// typedBonus adds a fire-typed 1 to every check: a test is not damage, so
// the roll adds it as it adds an untyped 1.
var typedBonus = status.Status{
	Name: "typed_bonus", Title: "Typed Bonus", Again: effects.Ignore,
	Effects: []status.Effect{{
		Name: "typed checks", On: []effects.Subject{status.Check},
		Do: []status.Do{status.Bonus{Amount: 1, Type: "fire"}},
	}},
}

// twoEffects adds 5 to a Strength check and 1 to every check: one status,
// one row.
var twoEffects = status.Status{
	Name: "two_effects", Title: "Two Effects", Again: effects.Ignore,
	Effects: []status.Effect{
		{Name: "strong", On: []effects.Subject{status.Check}, When: []effects.When{{status.FacetAbility: {status.Str}}},
			Do: []status.Do{status.Bonus{Amount: 5}}},
		{Name: "all", On: []effects.Subject{status.Check}, Do: []status.Do{status.Bonus{Amount: 1}}},
	},
}

// holding is s.held with each of ids given in a game of the rulebook and
// extra, and that game.
func (s *CheckReadSuite) holding(extra []status.Status, ids ...string) (*status.Game, []status.Data) {
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), extra...)})
	s.Require().NoError(err)
	held := append([]status.Data(nil), s.held...)
	for _, id := range ids {
		given, err := game.Give(&status.GiveInput{ID: id})
		s.Require().NoError(err)
		data, err := status.ToData(given.Status)
		s.Require().NoError(err)
		held = append(held, data)
	}
	return game, held
}

// The sheet shows what the roll adds as a flat line, and names what only
// the roll can say: a penalty gated on a fact the sheet is not asked (the
// roll gives 3 less when she is seen) and a bonus's die. The flat 2 beside
// the die is shown, as the roll adds it, and a typed bonus adds as an
// untyped one, as the roll adds it. Nothing fails.
func (s *CheckReadSuite) TestTheSheetSaysWhatItLeftToTheRoll() {
	game, held := s.holding([]status.Status{seenPenalty, diceBonus, typedBonus}, "seen_penalty", "dice_bonus", "typed_bonus")
	out, err := game.ReadCheck(held, s.numbers, status.CheckFacts(status.Wis, false))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{
		{Status: "jack_of_all_trades", Title: "Jack of All Trades", Amount: 1},
		{Status: "dice_bonus", Title: "Dice Bonus", Amount: 2},
		{Status: "typed_bonus", Title: "Typed Bonus", Amount: 1},
	}, out.Bonuses)
	s.Equal([]status.LeftToRoll{
		{Status: "seen_penalty", Title: "Seen Penalty", Does: "-3", Why: "Depends on whether you can see it"},
		{Status: "dice_bonus", Title: "Dice Bonus", Does: "+1d4", Why: status.WhyRolled},
	}, out.Left)
}

// Two effects of one status that both apply are one row: Strength +5 and
// every check +1 are Two Effects +6 on a Strength check, +1 on a Wisdom one.
func (s *CheckReadSuite) TestOneStatusIsOneRow() {
	game, held := s.holding([]status.Status{twoEffects}, "two_effects")
	out, err := game.ReadCheck(held, s.numbers, status.CheckFacts(status.Str, true))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "two_effects", Title: "Two Effects", Amount: 6}}, out.Bonuses)
	out, err = game.ReadCheck(held, s.numbers, status.CheckFacts(status.Wis, true))
	s.Require().NoError(err)
	s.Equal([]status.Sourced{{Status: "two_effects", Title: "Two Effects", Amount: 1}}, out.Bonuses)
}

// A status no player is told of answers no question at all, so no check
// row can name it: its text is refused before it is held.
func (s *CheckReadSuite) TestAQuietStatusIsNeverNamed() {
	_, err := status.Decode("hidden_penalty", []byte(`{"told":"never","again":"ignore","effects":[`+
		`{"on":["check"],"when":[{"seen":["yes"]}],"do":[{"kind":"bonus","amount":3,"subtract":true}]}]}`))
	s.Require().Error(err)
	s.Contains(err.Error(), `a status told "never" answers nothing`)
}

// A read that cannot be made at all is an error the caller sees: a held
// status the rulebook does not have.
func (s *CheckReadSuite) TestABrokenReadIsAnError() {
	out, err := status.RulebookCheck(append(s.held, status.Data{ID: "no_such_status"}), s.numbers, status.CheckFacts(status.Wis, false))
	s.Require().ErrorIs(err, status.ErrNotInGame)
	s.Zero(out)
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
	s.Zero(out)
}
