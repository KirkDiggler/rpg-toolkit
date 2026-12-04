// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

type DeciderSuite struct{ suite.Suite }

func TestDeciderSuite(t *testing.T) { suite.Run(t, new(DeciderSuite)) }

// log is the order things happened in: a decider's answers and a roller's rolls.
type log struct{ events []string }

// recordingDecider answers a fixed way for every seat and writes each ask to
// the log; a seat in per answers its own way.
type recordingDecider struct {
	log    *log
	asks   []tableplay.WayAsk
	answer tableplay.Way
	per    map[string]tableplay.Way
	err    error
	errAt  int // the ask (counting from 1) that fails; 0 fails every ask when err is set
}

func (d *recordingDecider) Way(_ context.Context, in *tableplay.WayAsk) (tableplay.Way, error) {
	d.asks = append(d.asks, *in)
	d.log.events = append(d.log.events, "way:"+in.Member)
	if d.err != nil && (d.errAt == 0 || d.errAt == len(d.asks)) {
		return "", d.err
	}
	if w, ok := d.per[in.Member]; ok {
		return w, nil
	}
	return d.answer, nil
}

// loggedRoller is a scripted roller that writes each roll to the log.
type loggedRoller struct {
	*scriptRoller
	log *log
}

func (r *loggedRoller) RollN(ctx context.Context, count, size int) ([]int, error) {
	r.log.events = append(r.log.events, "roll")
	return r.scriptRoller.RollN(ctx, count, size)
}

func (s *DeciderSuite) deal(d tableplay.Decider, roller tableplay.Roller, data tableplay.SittingData) (*tableplay.DealOutput, error) {
	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: roller, Decider: d,
	})
}

func (s *DeciderSuite) TestTheDeciderIsAskedBeforeEveryGuardKeep() {
	l := &log{}
	d := &recordingDecider{log: l, answer: tableplay.WayBestTwo}
	roller := &loggedRoller{newRoller(s.T(), join(guardAFour(), guardBFour())...), l}
	out, err := s.deal(d, roller, newTable(s.T(), messHall(), "ana"))
	s.Require().NoError(err)

	guardRolls := 0
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepRolled {
			guardRolls++
		}
	}
	s.Require().Equal(8, guardRolls, "both guards rolled four times")
	s.Require().Len(d.asks, guardRolls, "asked once per guard roll")
	for _, ask := range d.asks {
		s.Equal("mess-hall-table", ask.Table)
		s.Equal("keep", ask.Decision)
		s.Contains([]string{"guard-a", "guard-b"}, ask.Member)
	}
	// every ask comes straight before its roll, never after.
	s.Require().Len(l.events, 2*guardRolls)
	for i := 0; i < len(l.events); i += 2 {
		s.Contains(l.events[i], "way:", "event %d", i)
		s.Equal("roll", l.events[i+1], "event %d", i+1)
	}
}

func (s *DeciderSuite) TestTheDeciderIsNotAskedForAPlayer() {
	l := &log{}
	d := &recordingDecider{log: l, answer: tableplay.WayBestTwo}
	roller := &loggedRoller{newRoller(s.T(), join(guardAFour(), guardBFour())...), l}
	dealt, err := s.deal(d, roller, newTable(s.T(), messHall(), "ana"))
	s.Require().NoError(err)
	s.NotEmpty(d.asks, "a guard was asked in this hand")

	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: dealt.Data, Member: "ana", Roller: newRoller(s.T(), rollCall{5, 6, []int{3, 3, 3, 1, 1}, nil}),
	})
	s.Require().NoError(err)
	shown := showIt(s.T(), rolled.Data, "ana")
	asked := len(d.asks)
	_, err = tableplay.Keep(ctx(), &tableplay.KeepInput{
		Data: shown, Member: "ana", Picks: keepAll(), Roller: newRoller(s.T()), Decider: d,
	})
	s.Require().NoError(err)
	s.Equal(asked, len(d.asks), "ana's roll and keep asked nothing")
	for _, ask := range d.asks {
		s.NotEqual("ana", ask.Member)
	}
}

func (s *DeciderSuite) TestAnUnknownWayIsRefusedBeforeAnyRoll() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)
	d := &recordingDecider{log: &log{}, answer: tableplay.Way("wild")}

	out, err := s.deal(d, newRoller(s.T()), data) // the empty roller fails the test on any call
	s.Require().ErrorIs(err, tableplay.ErrUnknownWay)
	s.Nil(out)
	s.Contains(err.Error(), "wild")
	s.Contains(err.Error(), "guard-a")
	s.Equal(before, marshal(s.T(), data))
	s.Len(d.asks, 1, "it stopped at the first answer")
}

func (s *DeciderSuite) TestAWayNamedLateIsRefusedAndChangesNothing() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)
	// guard-a is fine, guard-b names a way that does not exist.
	d := &recordingDecider{log: &log{}, answer: tableplay.WayBestTwo, per: map[string]tableplay.Way{"guard-b": "wild"}}
	roller := newRoller(s.T(), guardAFour()...)

	out, err := s.deal(d, roller, data)
	s.Require().ErrorIs(err, tableplay.ErrUnknownWay)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))
	roller.assertDone()
}

func (s *DeciderSuite) TestADeciderThatErrsStopsTheVerbAndChangesNothing() {
	data := newTable(s.T(), messHall(), "ana")
	before := marshal(s.T(), data)
	boom := errors.New("boom")
	d := &recordingDecider{log: &log{}, answer: tableplay.WayBestTwo, err: boom, errAt: 3}
	roller := newRoller(s.T(), guardAFour()...)

	out, err := s.deal(d, roller, data)
	s.Require().ErrorIs(err, boom)
	s.Nil(out)
	s.Equal(before, marshal(s.T(), data))
}

func (s *DeciderSuite) TestANilDeciderIsTheDefault() {
	data := newTable(s.T(), messHall(), "ana")
	roller := newRoller(s.T(), join(guardAFour(), guardBFour())...)
	out, err := s.deal(nil, roller, data)
	s.Require().NoError(err, "a nil decider is not an error")
	assertSteps(s.Require(), out.Steps, fullDealWants())
	roller.assertDone()
}

// The decider's answer is the way the guard keeps: from the same roll of
// [3 1 2 6 6], each way keeps what its rule says.
func (s *DeciderSuite) TestTheWayTheDeciderNamesIsTheWayTheGuardKeeps() {
	for way, want := range map[tableplay.Way][]int{
		tableplay.WayBestTwo:  {3, 1},
		tableplay.WayCareful:  {3, 1, 2},
		tableplay.WayReckless: {3},
	} {
		d := &recordingDecider{log: &log{}, answer: way}
		s.Equal(want, s.firstGuardKeep(d), "%s keeps %v of [3 1 2 6 6]", way, want)
	}
}

// firstGuardKeep is the faces guard-a keeps from its first roll, [3 1 2 6 6];
// every roll after it is threes, which any way plays out.
func (s *DeciderSuite) firstGuardKeep(d tableplay.Decider) []int {
	roller := &scriptThenThrees{script: newRoller(s.T(), rollCall{5, 6, []int{3, 1, 2, 6, 6}, nil}), remaining: 1}
	out, err := s.deal(d, roller, newTable(s.T(), messHall(), "ana"))
	s.Require().NoError(err)
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepKept && st.Seat == "guard-a" {
			return st.Faces
		}
	}
	s.FailNow("guard-a kept nothing")

	return nil
}

// scriptThenThrees answers the scripted rolls first, then rolls threes.
type scriptThenThrees struct {
	script    *scriptRoller
	remaining int
}

func (r *scriptThenThrees) RollN(c context.Context, count, size int) ([]int, error) {
	if r.remaining > 0 {
		r.remaining--
		return r.script.RollN(c, count, size)
	}
	return threes{}.RollN(c, count, size)
}

// everyVerbThatPlaysGuardsOn is each verb that lets the guards play on, run on
// a hand where the guards come after ana in the play order, so the verb itself
// is what hands them the turn. Each returns the steps the verb made. d is the
// decider the verb is given.
func (s *DeciderSuite) everyVerbThatPlaysGuardsOn() map[string]func(d tableplay.Decider) []tableplay.Step {
	// ana has the button, so she acts first and the guards follow her.
	hand := func() tableplay.SittingData {
		data := newTable(s.T(), messHall(), "ana")
		data.Table.Button = "ana"
		dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: threes{},
		})
		s.Require().NoError(err)
		s.Require().NotNil(dealt.Data.Table.Hand)
		for _, st := range dealt.Steps {
			s.Require().NotEqual(tableplay.StepRolled, st.Kind, "no guard has played yet: ana is first")
		}

		return dealt.Data
	}
	roller := func() tableplay.Roller { return &firstRollThenThrees{} }

	return map[string]func(d tableplay.Decider) []tableplay.Step{
		"Deal": func(d tableplay.Decider) []tableplay.Step {
			data := newTable(s.T(), messHall(), "ana") // the button is a guard's: the guards play first
			out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
				Data: data, Member: "ana", Wallets: map[string]int{"ana": 100}, Roller: roller(), Decider: d,
			})
			s.Require().NoError(err)
			return out.Steps
		},
		"Keep": func(d tableplay.Decider) []tableplay.Step {
			data := hand()
			rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: "ana", Roller: threes{}})
			s.Require().NoError(err)
			shown := showIt(s.T(), rolled.Data, "ana")
			out, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
				Data: shown, Member: "ana", Picks: keepAll(), Roller: roller(), Decider: d,
			})
			s.Require().NoError(err)
			return out.Steps
		},
		"Leave": func(d tableplay.Decider) []tableplay.Step {
			out, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: hand(), Member: "ana", Roller: roller(), Decider: d})
			s.Require().NoError(err)
			return out.Steps
		},
		"FoldSeat": func(d tableplay.Decider) []tableplay.Step {
			out, err := tableplay.FoldSeat(ctx(), &tableplay.FoldSeatInput{Data: hand(), Member: "ana", Roller: roller(), Decider: d})
			s.Require().NoError(err)
			return out.Steps
		},
		"Unseat": func(d tableplay.Decider) []tableplay.Step {
			out, err := tableplay.Unseat(ctx(), &tableplay.UnseatInput{Data: hand(), Member: "ana", Roller: roller(), Decider: d})
			s.Require().NoError(err)
			return out.Steps
		},
	}
}

// firstRollThenThrees rolls [3 1 2 6 6] for a full hand of five dice, so the
// ways part on the first keep, and threes for every roll after it.
type firstRollThenThrees struct{}

func (firstRollThenThrees) RollN(c context.Context, count, size int) ([]int, error) {
	if count == 5 {
		return []int{3, 1, 2, 6, 6}, nil
	}
	return threes{}.RollN(c, count, size)
}

func firstGuardAKept(steps []tableplay.Step) []int {
	for _, st := range steps {
		if st.Kind == tableplay.StepKept && st.Seat == "guard-a" {
			return st.Faces
		}
	}
	return nil
}

// Every verb that lets the guards play on passes the decider to them: a
// spying decider that names careful is asked once per guard turn, and the
// guards keep as careful keeps. Positive first: the same hand with no decider
// keeps as best-two, so a dropped decider shows on the dice.
func (s *DeciderSuite) TestEveryVerbThatPlaysGuardsOnAsksTheDecider() {
	for name, run := range s.everyVerbThatPlaysGuardsOn() {
		s.Run(name, func() {
			plain := run(nil)
			s.Equal([]int{3, 1}, firstGuardAKept(plain), "with no decider, best-two keeps [3 1] of [3 1 2 6 6]")

			spy := &recordingDecider{log: &log{}, answer: tableplay.WayCareful}
			steps := run(spy)
			s.Equal([]int{3, 1, 2}, firstGuardAKept(steps), "careful keeps [3 1 2]")
			s.Require().NotEmpty(spy.asks, "the decider was asked")
			guardRolls := 0
			for _, st := range steps {
				if st.Kind == tableplay.StepRolled {
					guardRolls++
				}
			}
			s.Len(spy.asks, guardRolls, "once per guard roll")
			for _, ask := range spy.asks {
				s.Equal("keep", ask.Decision)
				s.Equal("mess-hall-table", ask.Table)
				s.Contains([]string{"guard-a", "guard-b"}, ask.Member)
			}
			s.Equal("guard-a", spy.asks[0].Member)
		})
	}
}
