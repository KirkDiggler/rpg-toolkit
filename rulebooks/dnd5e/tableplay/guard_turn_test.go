// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// GuardTurnSuite is part 3 of rpg-project#1562, second half (tableplay): a way
// may turn a die under the guard's cup, and (ruling 18, "Yes they should look
// identical") nobody learns it who did not beat it. Played on Lady's Favor
// (low wins; the face 3 scores 0, so the worst die is the highest score),
// guards of the mess hall, the scripted checker of the watch tests.
type GuardTurnSuite struct{ suite.Suite }

func TestGuardTurnSuite(t *testing.T) { suite.Run(t, new(GuardTurnSuite)) }

var (
	// turningWay turns, keeps as careful does; honestWay is the same way that does not.
	turningWay = map[tableplay.Way]tableplay.WayDef{
		"sly":    {Keep: tableplay.WayCareful, Turn: tableplay.TurnWorst},
		"honest": {Keep: tableplay.WayCareful},
		"eyes":   {Keep: tableplay.WayCareful, Turn: tableplay.TurnWorst, Watch: &tableplay.WatchDef{Always: true}},
	}
)

func (s *GuardTurnSuite) settings(mut func(*tableplay.Settings)) tableplay.Settings {
	g := &GuardWatchSuite{}
	g.SetT(s.T())

	return g.settings(turningWay, func(x *tableplay.Settings) {
		if mut != nil {
			mut(x)
		}
	})
}

func (s *GuardTurnSuite) checker() *fakeChecker {
	c := newChecker(s.T())
	c.totals["guard-a|sleight-of-hand"] = []int{12, 12, 12}
	c.totals["guard-a|perception"] = []int{9}
	c.totals["guard-b|perception"] = []int{9}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}

	return c
}

// deal plays the hand's guards: guard-a rolls first in the script given, then
// guard-b rolls all threes. per says which way guard-a plays.
func (s *GuardTurnSuite) deal(settings tableplay.Settings, way tableplay.Way, c *fakeChecker, aRolls []rollCall, players ...string) (*tableplay.DealOutput, error) {
	calls := append(append([]rollCall{}, aRolls...), rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil})
	data := newTable(s.T(), settings, players...)
	wallets := map[string]int{}
	for _, p := range players {
		wallets[p] = 1000
	}
	w := &GuardWatchSuite{}
	w.SetT(s.T())

	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: wallets, Roller: newRoller(s.T(), calls...),
		Decider: w.decider(map[string]tableplay.Way{"guard-a": way}), Checker: c,
	})
}

// A first roll with one bad die (the 6 scores worst): turned to the 3, the guard
// keeps [3 3 2 3] and rolls the last die.
func turnedRoll() []rollCall {
	return []rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {1, 6, []int{3}, nil}}
}

// the same hand for a guard who never turns, rolling the faces the other ends with.
func honestRoll() []rollCall {
	return []rollCall{{5, 6, []int{3, 3, 5, 2, 3}, nil}, {1, 6, []int{3}, nil}}
}

func stepsOf(steps []tableplay.Step, kind tableplay.StepKind) []tableplay.Step {
	var out []tableplay.Step
	for _, st := range steps {
		if st.Kind == kind {
			out = append(out, st)
		}
	}

	return out
}

func (s *GuardTurnSuite) TestAGuardTurnsTheWorstDieUnderHisCupAndShowsTheTurnedFace() {
	c := s.checker()
	out, err := s.deal(s.settings(nil), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)

	turned := stepsOf(out.Steps, tableplay.StepTurned)
	s.Require().Len(turned, 1)
	s.Equal("guard-a", turned[0].Seat)
	s.Equal(5, turned[0].Die, "the fifth die, the 6")
	s.Equal(6, turned[0].From)
	s.Equal(3, turned[0].To)
	s.Equal([]string{"guard-a"}, turned[0].Told, "told to him alone, like his rolled step")
	s.Equal(1, countSkill(c, "guard-a", "sleight-of-hand"), "his Sleight of Hand went through the Checker")

	rolled := stepsOf(out.Steps, tableplay.StepRolled)[0]
	cupped := stepsOf(out.Steps, tableplay.StepCupped)[0]
	shown := stepsOf(out.Steps, tableplay.StepShown)[0]
	s.Equal([]int{3, 3, 5, 2, 6}, rolled.Faces, "rolled: the record has what he rolled")
	s.Empty(cupped.Faces, "cupped: the table is told nothing of the faces, turned or not")
	s.Equal([]int{3, 3, 5, 2, 3}, shown.Faces, "shown: the faces as they are after the turn")
	s.Equal([]int{3, 3, 2, 3}, stepsOf(out.Steps, tableplay.StepKept)[0].Faces, "and he keeps from the turned faces")
}

func countSkill(c *fakeChecker, member, skill string) int {
	n := 0
	for _, a := range c.asks {
		if a.Member == member && a.Skill == skill {
			n++
		}
	}

	return n
}

// THE RULING: for every seat that did not beat the cheat, a hand with a turning
// guard and the same hand with an honest guard showing the same final faces are
// byte-identical, in every told step and in every view.
func (s *GuardTurnSuite) TestAGuardWhoTurnsAndOneWhoDoesNotLookTheSameToTheTable() {
	players := []string{"ana", "bo"}
	turning := s.checker()
	with, err := s.deal(s.settings(nil), "sly", turning, turnedRoll(), players...)
	s.Require().NoError(err)
	s.Positive(countSkill(turning, "guard-a", "sleight-of-hand"), "positive first: he did turn")

	honest := s.checker()
	without, err := s.deal(s.settings(nil), "honest", honest, honestRoll(), players...)
	s.Require().NoError(err)
	s.Zero(countSkill(honest, "guard-a", "sleight-of-hand"))

	for _, m := range []string{"ana", "bo", "guard-b"} {
		told := story(with.Steps, m)
		s.Equal(kindsOf(story(without.Steps, m)), kindsOf(told), "%s: the same kinds, count and order", m)
		s.Equal(marshal(s.T(), story(without.Steps, m)), marshal(s.T(), told), "%s: byte-identical steps, views included", m)
		s.Nil(stepOf(told, tableplay.StepTurned), m)
		s.Nil(stepOf(told, tableplay.StepSpotted), m)
		s.Nil(stepOf(told, tableplay.StepCompared), m)
	}
	for _, viewer := range []string{"", "ana", "bo"} {
		var a, b tableplay.View
		if viewer == "" {
			a, err = tableplay.ViewOf(with.Data)
			s.Require().NoError(err)
			b, err = tableplay.ViewOf(without.Data)
		} else {
			a, err = tableplay.ViewFor(with.Data, viewer)
			s.Require().NoError(err)
			b, err = tableplay.ViewFor(without.Data, viewer)
		}
		s.Require().NoError(err)
		s.Equal(marshal(s.T(), b), marshal(s.T(), a), "viewer %q: the same view of the table", viewer)
	}
}

func (s *GuardTurnSuite) TestAPlayerWhoBeatsAGuardsCheatIsToldWhichGuard() {
	c := s.checker()
	c.passive["bo"] = 13 // beats the cheat total of 12
	out, err := s.deal(s.settings(nil), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)

	spotted := stepOf(story(out.Steps, "bo"), tableplay.StepSpotted)
	s.Require().NotNil(spotted, "the player who beat it is told")
	s.Equal("guard-a", spotted.Seat, "naming the guard")
	s.Equal("bo", spotted.Spotter)
	s.Equal([]string{"bo"}, spotted.Told)
	s.Nil(stepOf(story(out.Steps, "ana"), tableplay.StepSpotted), "ana did not beat it, so she is told nothing")
	s.Nil(stepOf(story(out.Steps, "guard-b"), tableplay.StepSpotted))
	s.Nil(stepOf(story(out.Steps, "guard-a"), tableplay.StepSpotted), "and he is never told who caught him")

	// it comes between cupped and shown, inside the same move.
	kinds := kindsOf(out.Steps)
	cupped := indexOfKind(kinds, tableplay.StepCupped)
	shown := indexOfKind(kinds, tableplay.StepShown)
	spottedAt := indexOfKind(kinds, tableplay.StepSpotted)
	s.Less(cupped, spottedAt)
	s.Less(spottedAt, shown)
}

func indexOfKind(kinds []tableplay.StepKind, kind tableplay.StepKind) int {
	for i, k := range kinds {
		if k == kind {
			return i
		}
	}

	return -1
}

func (s *GuardTurnSuite) TestAGuardWhoBeatsAGuardsCheatIsRecordedNotTold() {
	c := s.checker()
	c.passive["guard-b"] = 13
	out, err := s.deal(s.settings(nil), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)

	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Require().NotNil(compared)
	s.Equal([]string{"guard-b"}, compared.Beaten, "recorded")
	s.True(compared.RecordOnly)
	s.Nil(stepOf(out.Steps, tableplay.StepSpotted), "no player beat it, and a guard is never sent spotted")
	for _, m := range []string{"ana", "bo", "guard-a", "guard-b"} {
		s.Nil(stepOf(story(out.Steps, m), tableplay.StepSpotted), m)
		s.Nil(stepOf(story(out.Steps, m), tableplay.StepCompared), m)
	}
}

func (s *GuardTurnSuite) TestTheNoteFollowsCaughtTopicForAGuardTurner() {
	c := s.checker()
	c.passive["bo"] = 13
	c.passive["guard-b"] = 13
	out, err := s.deal(s.settings(caughtTopic("cheated")), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Require().NotNil(compared.Note)
	s.Equal("cheated", compared.Note.Topic)
	s.Equal("guard-a", compared.Note.Subject, "the guard who turned")
	s.Equal([]string{"guard-b", "bo"}, compared.Note.Holders, "every seat that beat it, guards included, in table order")
	s.NotContains(marshal(s.T(), compared), "cheated")

	c = s.checker()
	quiet, err := s.deal(s.settings(nil), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)
	s.Nil(stepOf(quiet.Steps, tableplay.StepCompared).Note, "no caughtTopic: no note")
}

// The cheat's limit per hand binds a guard as it binds a player: with a limit of
// one, his second roll's bad die is left alone; with none, he turns again.
func (s *GuardTurnSuite) TestAGuardTurnsNoMoreOftenThanTheCheatAllows() {
	twoBad := []rollCall{{5, 6, []int{3, 3, 5, 2, 6}, nil}, {1, 6, []int{6}, nil}}
	limit := func(n int) func(*tableplay.Settings) {
		return func(x *tableplay.Settings) { x.Game.Cheats[0].UsesPerHand = n }
	}
	c := s.checker()
	c.totals["guard-a|sleight-of-hand"] = []int{12, 12}
	_, err := s.deal(s.settings(limit(0)), "sly", c, twoBad, "ana", "bo")
	s.Require().NoError(err)
	s.Equal(2, countSkill(c, "guard-a", "sleight-of-hand"), "positive first: with no limit he turns the bad die of both rolls")

	c = s.checker()
	out, err := s.deal(s.settings(limit(1)), "sly", c, twoBad, "ana", "bo")
	s.Require().NoError(err)
	s.Equal(1, countSkill(c, "guard-a", "sleight-of-hand"), "with a limit of one, once")
	s.Len(stepsOf(out.Steps, tableplay.StepTurned), 1)
	s.Equal([]int{6}, stepsOf(out.Steps, tableplay.StepShown)[1].Faces, "the second roll shows as rolled")
}

// A table that does not list the cheat does not allow it, for a guard as for a
// player: his way turns nothing. A game that defines no turn cheat at all is
// refused at settings.
func (s *GuardTurnSuite) TestATableThatForbidsTheCheatNeverLetsAGuardTurn() {
	c := s.checker()
	out, err := s.deal(s.settings(nil), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)
	s.Require().Len(stepsOf(out.Steps, tableplay.StepTurned), 1, "positive first: with the cheat allowed he turns")

	c = s.checker()
	out, err = s.deal(s.settings(func(x *tableplay.Settings) { x.Cheats = nil }), "sly", c, honestRoll(), "ana", "bo")
	s.Require().NoError(err)
	s.Empty(stepsOf(out.Steps, tableplay.StepTurned))
	s.Zero(countSkill(c, "guard-a", "sleight-of-hand"))

	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(func(x *tableplay.Settings) {
		x.Cheats, x.Game.Cheats = nil, nil
	})})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
	s.Contains(err.Error(), `turns a die, and game "ladys-favor" defines no cheat of kind "turn" to turn with`)
}

// The readings: the worst die is the highest score (low game), ties go to the
// lower index; a roll with nothing to improve turns nothing, rolls nothing and
// leaves no trace.
func (s *GuardTurnSuite) TestTheWorstDieAndNothingToImprove() {
	c := s.checker()
	out, err := s.deal(s.settings(nil), "sly", c,
		[]rollCall{{5, 6, []int{6, 3, 6, 3, 3}, nil}, {1, 6, []int{3}, nil}}, "ana", "bo")
	s.Require().NoError(err)
	turned := stepsOf(out.Steps, tableplay.StepTurned)
	s.Require().Len(turned, 1)
	s.Equal(1, turned[0].Die, "two dice tie for the worst: the lower index")

	c = s.checker()
	best, err := s.deal(s.settings(nil), "sly", c, []rollCall{{5, 6, []int{3, 3, 3, 3, 3}, nil}}, "ana", "bo")
	s.Require().NoError(err)
	s.Empty(stepsOf(best.Steps, tableplay.StepTurned), "nothing to improve: no turn")
	s.Zero(countSkill(c, "guard-a", "sleight-of-hand"), "no roll")
	s.Nil(stepOf(best.Steps, tableplay.StepCompared), "no trace")
	honest := s.checker()
	same, err := s.deal(s.settings(nil), "honest", honest, []rollCall{{5, 6, []int{3, 3, 3, 3, 3}, nil}}, "ana", "bo")
	s.Require().NoError(err)
	s.Equal(kindsOf(same.Steps), kindsOf(best.Steps), "a turning way with nothing to turn leaves the same steps as an honest one")
}

// A guard who watches and turns: his cheat is rolled at disadvantage and his
// standing watch score re-made, as a player's.
func (s *GuardTurnSuite) TestAWatchingGuardWhoAlsoTurns() {
	c := s.checker()
	c.passive["bo"] = 13
	out, err := s.deal(s.settings(nil), "eyes", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)
	s.NotNil(stepOf(out.Steps, tableplay.StepWatched), "he watched first")
	var cheat tableplay.SkillAsk
	for _, a := range c.asks {
		if a.Member == "guard-a" && a.Skill == "sleight-of-hand" {
			cheat = a
		}
	}
	s.Len(cheat.Imposed, 1, "watching and cheating at once: disadvantage")
	s.Len(c.worsens, 1, "his standing watch re-made once")
	s.Equal(4, out.Data.Watch["guard-a"].Total, "9 less the checker's 5")
	s.NotNil(stepOf(story(out.Steps, "bo"), tableplay.StepSpotted))
}

func (s *GuardTurnSuite) TestAGameWithATurningWayNeedsAChecker() {
	settings := s.settings(nil)
	settings.Game.Ways = map[tableplay.Way]tableplay.WayDef{"sly": turningWay["sly"]}
	data := newTable(s.T(), settings, "ana")
	before := marshal(s.T(), data)
	w := &GuardWatchSuite{}
	w.SetT(s.T())
	r := &countingRoller{}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: r,
		Decider: w.decider(map[string]tableplay.Way{"guard-a": "sly"}),
	})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Nil(out)
	s.Contains(err.Error(), "which turns, and no Checker was given")
	s.Zero(r.calls)
	s.Equal(before, marshal(s.T(), data))
}

func (s *GuardTurnSuite) TestEachTurnRefusalSaysItsReason() {
	settings := s.settings(nil)
	settings.Game.Ways = map[tableplay.Way]tableplay.WayDef{"x": {Keep: tableplay.WayCareful, Turn: "best"}}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	s.Require().ErrorIs(err, tableplay.ErrBadSettings)
	s.Contains(err.Error(), `way "x" turns "best", which is not a way to turn: they are worst`)
}

func (s *GuardTurnSuite) TestTheTurnFieldIsOmittedWhenEmptyAndRoundTrips() {
	plain, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(func(x *tableplay.Settings) {
		x.Game.Ways = map[tableplay.Way]tableplay.WayDef{"x": {Keep: tableplay.WayCareful}}
	})})
	s.Require().NoError(err)
	s.NotContains(marshal(s.T(), plain.Data), `"turn":"`, "a way that does not turn writes no turn key")
	turning, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(nil)})
	s.Require().NoError(err)
	s.True(strings.Contains(marshal(s.T(), turning.Data), `"turn":"worst"`))
}

// A guard's cup stays down until he shows: the view carried by every step of
// his turn that the table (or a player who beat it) can read holds no rolled
// faces of his, the turned one included. Pinned because lifting the cup before
// the turn is told would put the turned faces into the `spotted` step's view,
// which the player who beat it, and that player's friends where sharing is on,
// read before `shown`.
func (s *GuardTurnSuite) TestTheViewsOfAGuardsTurnHideHisFacesUntilHeShows() {
	c := s.checker()
	c.passive["bo"] = 13
	out, err := s.deal(s.settings(nil), "sly", c, turnedRoll(), "ana", "bo")
	s.Require().NoError(err)
	rolledOf := func(v tableplay.View) ([]int, bool) {
		s.Require().NotNil(v.Hand)
		for _, seat := range v.Hand.Seats {
			if seat.Member == "guard-a" {
				return seat.Rolled, seat.UnderCup
			}
		}
		s.FailNow("guard-a is in the hand")

		return nil, false
	}

	shown := stepOf(out.Steps, tableplay.StepShown)
	faces, under := rolledOf(shown.View)
	s.Equal([]int{3, 3, 5, 2, 3}, faces, "positive first: after shown, the same seat's view has his faces, turned")
	s.False(under)

	for _, kind := range []tableplay.StepKind{tableplay.StepSpotted, tableplay.StepCompared} {
		st := stepOf(out.Steps, kind)
		s.Require().NotNil(st, string(kind))
		faces, under := rolledOf(st.View)
		s.Nil(faces, "the %s step's view holds none of his faces", kind)
		s.True(under, "his cup is still down in the %s step's view", kind)
	}
	s.Equal([]string{"bo"}, stepOf(out.Steps, tableplay.StepSpotted).Told)

	// his own turned step is told to him alone, and shows him his own faces.
	turned := stepOf(out.Steps, tableplay.StepTurned)
	s.Equal([]string{"guard-a"}, turned.Told)
	faces, under = rolledOf(turned.View)
	s.Equal([]int{3, 3, 5, 2, 3}, faces, "his own view, told to him alone")
	s.True(under)
}
