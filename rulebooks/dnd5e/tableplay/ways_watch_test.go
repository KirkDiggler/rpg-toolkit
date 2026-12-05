// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// GuardWatchSuite is part 2 of rpg-project#1562, the tableplay half: a way may
// watch. Played on the mess hall (stake 20 cp), guards rolling threes (one roll
// each), the scripted checker of the watch tests.
type GuardWatchSuite struct{ suite.Suite }

func TestGuardWatchSuite(t *testing.T) { suite.Run(t, new(GuardWatchSuite)) }

// decider names, per guard, the way it plays.
func (s *GuardWatchSuite) decider(per map[string]tableplay.Way) tableplay.Decider {
	return &recordingDecider{log: &log{}, answer: tableplay.WayBestTwo, per: per}
}

func (s *GuardWatchSuite) settings(ways map[tableplay.Way]tableplay.WayDef, mut func(*tableplay.Settings)) tableplay.Settings {
	settings := messHall()
	settings.Game.Ways = ways
	settings.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	settings.Cheats = []string{"Palm"}
	if mut != nil {
		mut(&settings)
	}

	return settings
}

// deal deals ana (and the others) in, guards playing on with their ways.
func (s *GuardWatchSuite) deal(settings tableplay.Settings, per map[string]tableplay.Way, c *fakeChecker, players ...string) (*tableplay.DealOutput, error) {
	data := newTable(s.T(), settings, players...)
	wallets := map[string]int{}
	for _, p := range players {
		wallets[p] = 1000
	}

	return tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: wallets, Roller: threes{}, Decider: s.decider(per), Checker: c,
	})
}

func (s *GuardWatchSuite) checker() *fakeChecker {
	c := newChecker(s.T())
	c.totals["guard-a|perception"] = []int{14}
	c.totals["guard-b|perception"] = []int{9}
	c.totals["ana|sleight-of-hand"] = []int{12}
	for _, m := range []string{"guard-a", "guard-b", "bo", "ana"} {
		c.passive[m] = 5
	}

	return c
}

// potOf is the pot at the guards' first roll: what the deal opened.
func (s *GuardWatchSuite) potOf(players ...string) int {
	out, err := s.deal(s.settings(nil, nil), nil, s.checker(), players...)
	s.Require().NoError(err)
	dealt := stepOf(out.Steps, tableplay.StepDealt)
	s.Require().NotNil(dealt)

	return dealt.Amount
}

func watchingWay(def tableplay.WatchDef) map[tableplay.Way]tableplay.WayDef {
	return map[tableplay.Way]tableplay.WayDef{"eyes": {Keep: tableplay.WayCareful, Watch: &def}}
}

func (s *GuardWatchSuite) watched(c *fakeChecker, member string) bool {
	for _, a := range c.asks {
		if a.Member == member && a.Skill == "perception" {
			return true
		}
	}

	return false
}

func (s *GuardWatchSuite) TestAWayWithPotAtLeastWatchesWhenThePotIsBig() {
	pot := s.potOf("ana", "bo")
	s.Require().Positive(pot)
	per := map[string]tableplay.Way{"guard-a": "eyes"}

	c := s.checker()
	out, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{PotAtLeast: pot}), nil), per, c, "ana", "bo")
	s.Require().NoError(err)
	s.True(s.watched(c, "guard-a"), "the pot is exactly the number: it watches (inclusive)")
	s.False(s.watched(c, "guard-b"), "guard-b plays best-two and never watches")
	s.Equal(14, out.Data.Watch["guard-a"].Total, "his roll is kept as his score")
	s.NotContains(out.Data.Watch, "guard-b")
}

func (s *GuardWatchSuite) TestAWayWithPotAtLeastDoesNotWatchWhenThePotIsSmall() {
	pot := s.potOf("ana", "bo")
	c := s.checker()
	out, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{PotAtLeast: pot + 1}), nil),
		map[string]tableplay.Way{"guard-a": "eyes"}, c, "ana", "bo")
	s.Require().NoError(err)
	s.False(s.watched(c, "guard-a"), "one copper short: it does not")
	s.Empty(out.Data.Watch)
}

func (s *GuardWatchSuite) TestAnAlwaysWayWatchesEveryHand() {
	c := s.checker()
	_, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil),
		map[string]tableplay.Way{"guard-a": "eyes"}, c, "ana", "bo")
	s.Require().NoError(err)
	s.True(s.watched(c, "guard-a"))
}

// sequenceDecider answers each guard's asks from its own list, in order, and
// the last answer after that.
type sequenceDecider struct{ ways map[string][]tableplay.Way }

func (d *sequenceDecider) Way(_ context.Context, in *tableplay.WayAsk) (tableplay.Way, error) {
	list := d.ways[in.Member]
	if len(list) == 0 {
		return tableplay.WayBestTwo, nil
	}
	way := list[0]
	if len(list) > 1 {
		d.ways[in.Member] = list[1:]
	}

	return way, nil
}

// twoRolls is guard-a keeping one die from his first roll (so he rolls twice),
// then guard-b rolling all threes.
func twoRolls(s *suite.Suite) *scriptRoller {
	return newRoller(s.T(),
		rollCall{5, 6, []int{3, 5, 6, 6, 6}, nil}, rollCall{4, 6, []int{3, 3, 3, 3}, nil},
		rollCall{5, 6, []int{3, 3, 3, 3, 3}, nil})
}

// Once per hand, before his first roll: a guard who is not watching at his first
// roll does not start at his second, whatever the decider names then; one who
// watches at his first does not watch again.
func (s *GuardWatchSuite) TestWatchingIsDecidedOncePerHandNotPerRoll() {
	run := func(first, second tableplay.Way) *fakeChecker {
		c := s.checker()
		data := newTable(s.T(), s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil), "ana")
		_, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: twoRolls(&s.Suite),
			Decider: &sequenceDecider{ways: map[string][]tableplay.Way{"guard-a": {first, second}}}, Checker: c,
		})
		s.Require().NoError(err)

		return c
	}
	c := run("eyes", tableplay.WayBestTwo)
	s.Equal(1, countAsks(c, "guard-a"), "positive first: he watches at his first roll, once")
	c = run("eyes", "eyes")
	s.Equal(1, countAsks(c, "guard-a"), "and not again at his second roll")
	c = run(tableplay.WayBestTwo, "eyes")
	s.Equal(0, countAsks(c, "guard-a"), "a way named only at his second roll does not start a watch")
}

func countAsks(c *fakeChecker, member string) int {
	n := 0
	for _, a := range c.asks {
		if a.Member == member && a.Skill == "perception" {
			n++
		}
	}

	return n
}

// The next hand decides again.
func (s *GuardWatchSuite) TestTheNextHandDecidesAgain() {
	c := s.checker()
	c.totals["guard-a|perception"] = []int{14, 15}
	c.totals["guard-b|perception"] = []int{9, 10}
	settings := s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil)
	data := newTable(s.T(), settings, "ana")
	per := map[string]tableplay.Way{"guard-a": "eyes", "guard-b": "eyes"}
	first, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: threes{}, Decider: s.decider(per), Checker: c,
	})
	s.Require().NoError(err)
	s.Equal(2, countAsks(c, "guard-a")+countAsks(c, "guard-b"), "positive first: the guards who played before ana watched in the first hand")
	inFirst := len(c.asks)
	folded, err := tableplay.FoldSeat(ctx(), &tableplay.FoldSeatInput{Data: first.Data, Member: "ana", Roller: threes{}, Decider: s.decider(per), Checker: c})
	s.Require().NoError(err)
	s.Empty(folded.Data.Watch, "the hand closed: no watch stands")
	second, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: folded.Data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: threes{}, Decider: s.decider(per), Checker: c,
	})
	s.Require().NoError(err)
	s.Greater(len(c.asks), inFirst, "the next hand rolled a guard's Perception again")
	for member, score := range second.Data.Watch {
		s.NotEqual(first.Data.Watch[member], score, "%s: a new roll for the new hand", member)
	}
}

// A guard who watches is scored by his roll; one who does not, by passive
// Perception, as before.
func (s *GuardWatchSuite) TestAWatchingGuardScoresByHisRoll() {
	c := s.checker()
	dealt, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil),
		map[string]tableplay.Way{"guard-a": "eyes"}, c, "ana", "bo")
	s.Require().NoError(err)
	out := s.anaTurns(dealt.Data, c)
	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Require().NotNil(compared)
	s.Contains(compared.Scores, tableplay.SeatScore{Member: "guard-a", Score: 14, Source: "watch"}, "his roll")
	s.Contains(compared.Scores, tableplay.SeatScore{Member: "guard-b", Score: 5, Source: "passive"}, "the other guard, as before")
	s.NotContains(c.passed, "guard-a", "his passive was never asked")
}

// anaTurns has ana roll under her cup and turn a die (cheat total 12).
func (s *GuardWatchSuite) anaTurns(data tableplay.SittingData, c *fakeChecker) *tableplay.TurnOutput {
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{
		Data: data, Member: "ana", At: rolledAt, Roller: newRoller(s.T(), rollCall{5, 6, []int{6, 2, 2, 2, 2}, nil}),
	})
	s.Require().NoError(err)
	out, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Data: rolled.Data, Member: "ana", Index: 0, Face: 3, Checker: c})
	s.Require().NoError(err)

	return out
}

// A watching guard catches a PLAYER's turned die: recorded in `compared`, the
// note follows caughtTopic, and no `spotted` goes to anyone for him.
func (s *GuardWatchSuite) TestAWatchingGuardCatchesAPlayersTurnedDie() {
	c := s.checker()
	dealt, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{Always: true}), caughtTopic("cheated")),
		map[string]tableplay.Way{"guard-a": "eyes"}, c, "ana", "bo")
	s.Require().NoError(err)
	out := s.anaTurns(dealt.Data, c)

	compared := stepOf(out.Steps, tableplay.StepCompared)
	s.Equal([]string{"guard-a"}, compared.Beaten, "his 14 beats 12")
	s.Require().NotNil(compared.Note)
	s.Equal("cheated", compared.Note.Topic)
	s.Equal([]string{"guard-a"}, compared.Note.Holders)
	s.True(compared.RecordOnly)
	s.Nil(stepOf(out.Steps, tableplay.StepSpotted), "no player beat it, and a guard is never told")
	for _, m := range []string{"ana", "bo", "guard-a", "guard-b"} {
		s.Nil(stepOf(story(out.Steps, m), tableplay.StepSpotted), m)
	}
}

// Told to nobody, and indistinguishable: what each seat is told is the same
// whether or not a guard watched.
func (s *GuardWatchSuite) TestAGuardsWatchIsToldToNoOne() {
	players := []string{"ana", "bo"}
	// positive first: a PLAYER's watch adds a watched step for that player.
	data := newTable(s.T(), s.settings(nil, nil), players...)
	pc := s.checker()
	pc.totals["bo|perception"] = []int{15}
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000, "bo": 1000}, Roller: threes{}})
	s.Require().NoError(err)
	own, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: dealt.Data, Member: "bo", Checker: pc})
	s.Require().NoError(err)
	s.NotNil(stepOf(story(own.Steps, "bo"), tableplay.StepWatched), "a player's own watch is told to her")

	watching := s.checker()
	with, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil),
		map[string]tableplay.Way{"guard-a": "eyes"}, watching, players...)
	s.Require().NoError(err)
	s.True(s.watched(watching, "guard-a"), "the guard did watch")
	recorded := stepOf(with.Steps, tableplay.StepWatched)
	s.Require().NotNil(recorded, "the record keeps it")
	s.True(recorded.RecordOnly)
	s.Equal("guard-a", recorded.Seat)

	idle := s.checker()
	without, err := s.deal(s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil),
		map[string]tableplay.Way{"guard-a": tableplay.WayCareful}, idle, players...)
	s.Require().NoError(err)
	s.False(s.watched(idle, "guard-a"))
	// (guard-a's own told steps are his roll's record; his own view carries his own
	// flag, as a player's does: a guard has no screen, so no one reads it.)
	for _, m := range []string{"ana", "bo", "guard-b"} {
		told := story(with.Steps, m)
		s.Nil(stepOf(told, tableplay.StepWatched), "%s is not told a guard watched", m)
		s.Equal(kindsOf(story(without.Steps, m)), kindsOf(told), "%s: the same step kinds and count", m)
		s.Equal(marshal(s.T(), story(without.Steps, m)), marshal(s.T(), told), "%s: the same steps, views included", m)
	}
	// (a guard's own view would carry his own flag, as a player's does: a guard has no screen.)
	for _, viewer := range []string{"", "ana", "bo"} {
		var v tableplay.View
		if viewer == "" {
			v, err = tableplay.ViewOf(with.Data)
		} else {
			v, err = tableplay.ViewFor(with.Data, viewer)
		}
		s.Require().NoError(err)
		for _, seat := range v.Hand.Seats {
			s.False(seat.Watching && seat.Member == "guard-a", "viewer %q: the view does not say a guard watches", viewer)
		}
	}
}

func (s *GuardWatchSuite) TestAWatchingWayWithNoCheckerIsRefusedBeforeAnyRoll() {
	data := newTable(s.T(), s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil), "ana")
	before := marshal(s.T(), data)
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: newRoller(s.T()),
		Decider: s.decider(map[string]tableplay.Way{"guard-a": "eyes"}),
	})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Nil(out)
	s.Contains(err.Error(), "which watches, and no Checker was given")
	s.Equal(before, marshal(s.T(), data))
}

func (s *GuardWatchSuite) TestEachWatchRefusalSaysItsReason() {
	pot := func(n int) *tableplay.WatchDef { return &tableplay.WatchDef{PotAtLeast: n} }
	good := map[tableplay.Way]tableplay.WayDef{"x": {Keep: tableplay.WayCareful, Watch: pot(60)}}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(good, nil)})
	s.Require().NoError(err, "positive first: a well formed watch is accepted")
	for name, tc := range map[string]struct {
		def  tableplay.WatchDef
		says string
	}{
		"both":     {tableplay.WatchDef{Always: true, PotAtLeast: 5}, `way "x" watches both always and by the pot: write one`},
		"neither":  {tableplay.WatchDef{}, `way "x" has a watch that says nothing`},
		"negative": {tableplay.WatchDef{PotAtLeast: -3}, `way "x" watches at a pot of at least -3 copper`},
	} {
		s.Run(name, func() {
			def := tc.def
			ways := map[tableplay.Way]tableplay.WayDef{"x": {Keep: tableplay.WayCareful, Watch: &def}}
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(ways, nil)})
			s.Require().ErrorIs(err, tableplay.ErrBadSettings)
			s.Contains(err.Error(), tc.says)
		})
	}
}

// A sitting with no watching way saves with no watch key, and a save with one
// loads and saves again byte for byte.
func (s *GuardWatchSuite) TestTheWatchFieldIsOmittedWhenEmptyAndRoundTrips() {
	plain, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(map[tableplay.Way]tableplay.WayDef{"x": {Keep: tableplay.WayCareful}}, nil)})
	s.Require().NoError(err)
	s.NotContains(marshal(s.T(), plain.Data), `"watch"`, "a way that does not watch writes no watch key")

	watching, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: s.settings(watchingWay(tableplay.WatchDef{PotAtLeast: 40}), nil)})
	s.Require().NoError(err)
	saved := marshal(s.T(), watching.Data)
	s.Contains(saved, `"watch":{"pot_at_least":40}`)
	var back tableplay.SittingData
	s.Require().NoError(json.Unmarshal([]byte(saved), &back))
	s.Equal(saved, marshal(s.T(), back))
}

// countingRoller is the dice of the tests that prove a refusal rolled nothing:
// the threes, counting every call.
type countingRoller struct{ calls int }

func (r *countingRoller) RollN(c context.Context, count, size int) ([]int, error) {
	r.calls++

	return threes{}.RollN(c, count, size)
}

// guardBWatches is the settings where guard-b alone plays the watching way:
// guard-a, ahead of him, plays best-two and rolls first.
func (s *GuardWatchSuite) guardBWatches() (tableplay.Settings, map[string]tableplay.Way) {
	return s.settings(watchingWay(tableplay.WatchDef{Always: true}), nil), map[string]tableplay.Way{"guard-b": "eyes"}
}

func (s *GuardWatchSuite) TestAWatchingGuardBehindAnotherDealsWithAChecker() {
	settings, per := s.guardBWatches()
	c := s.checker()
	out, err := s.deal(settings, per, c, "ana")
	s.Require().NoError(err, "positive first: the same Deal plays with a Checker")
	s.True(s.watched(c, "guard-b"))
	s.Contains(out.Data.Watch, "guard-b")
}

func (s *GuardWatchSuite) TestADealWithNoCheckerIsRefusedWithoutRollingForTheGuardsAhead() {
	settings, per := s.guardBWatches()
	data := newTable(s.T(), settings, "ana")
	before := marshal(s.T(), data)
	roller := &countingRoller{}
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: roller, Decider: s.decider(per),
	})
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Nil(out)
	s.Contains(err.Error(), "which watches, and no Checker was given")
	s.Zero(roller.calls, "guard-a is ahead of the watcher: his dice were not rolled")
	s.Equal(before, marshal(s.T(), data))
}

func (s *GuardWatchSuite) TestAKeepWithNoCheckerIsRefusedWithoutRollingForTheGuardsAhead() {
	settings, per := s.guardBWatches()
	settings.Seats = append(settings.Seats, tableplay.GuardSeat{Member: "guard-c", Purse: settings.Seats[0].Purse})
	data := newTable(s.T(), settings, "ana")
	play := func(c tableplay.Checker) (tableplay.SittingData, tableplay.SittingData) {
		out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: threes{}, Decider: s.decider(per), Checker: c,
		})
		s.Require().NoError(err)
		rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: out.Data, Member: "ana", Roller: threes{}})
		s.Require().NoError(err)

		return out.Data, showIt(s.T(), rolled.Data, "ana")
	}
	// Two hands in, the button has moved so that guard-a and then guard-b
	// play on after ana's keep.
	for range 2 {
		_, shown := play(s.checker())
		kept, err := tableplay.Keep(ctx(), &tableplay.KeepInput{
			Data: shown, Member: "ana", Picks: keepAll(), Roller: threes{}, Decider: s.decider(per), Checker: s.checker(),
		})
		s.Require().NoError(err)
		data = kept.Data
	}
	_, shown := play(s.checker())
	keep := func(roller tableplay.Roller, c tableplay.Checker) (*tableplay.KeepOutput, error) {
		return tableplay.Keep(ctx(), &tableplay.KeepInput{
			Data: shown, Member: "ana", Picks: keepAll(), Roller: roller, Decider: s.decider(per), Checker: c,
		})
	}

	c := s.checker()
	ok, err := keep(threes{}, c)
	s.Require().NoError(err, "positive first: with a Checker the same Keep plays, guard-a first")
	s.NotNil(ok)
	s.True(s.watched(c, "guard-b"), "the watcher rolled his Perception")

	before := marshal(s.T(), shown)
	roller := &countingRoller{}
	out, err := keep(roller, nil)
	s.Require().ErrorIs(err, tableplay.ErrNilInput)
	s.Nil(out)
	s.Contains(err.Error(), "which watches, and no Checker was given")
	s.Zero(roller.calls, "guard-a plays ahead of the watcher: his dice were not rolled")
	s.Equal(before, marshal(s.T(), shown))
}

func (s *GuardWatchSuite) TestAGameWithNoWatchingWayNeedsNoChecker() {
	out, err := s.deal(s.settings(nil, nil), nil, nil, "ana")
	s.Require().NoError(err)
	s.NotNil(out)
}
