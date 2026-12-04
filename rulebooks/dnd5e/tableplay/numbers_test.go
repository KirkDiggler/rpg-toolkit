// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"context"
	"sort"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// NumbersSuite is rpg-project#1569, the table's half (ruling 19): every ask of
// the Decider carries the numbers in the open at the table, in copper, fresh
// for that ask.
type NumbersSuite struct{ suite.Suite }

func TestNumbersSuite(t *testing.T) { suite.Run(t, new(NumbersSuite)) }

// mutatingDecider records each ask's numbers as handed, then scribbles on them.
type mutatingDecider struct {
	seen    []map[string]int
	handles []map[string]int // the very maps handed, to check none is shared
}

func (d *mutatingDecider) Way(_ context.Context, in *tableplay.WayAsk) (tableplay.Way, error) {
	copyOf := map[string]int{}
	for k, v := range in.Numbers {
		copyOf[k] = v
	}
	d.seen = append(d.seen, copyOf)
	d.handles = append(d.handles, in.Numbers)
	in.Numbers[tableplay.NumberPot] = -1
	in.Numbers[tableplay.NumberStake] = -1
	in.Numbers["extra"] = 99

	return tableplay.WayBestTwo, nil
}

// settings is the mess hall with a stake that is no round number of silver.
func (s *NumbersSuite) settings() tableplay.Settings {
	settings := messHall()
	settings.Stake = currency.Money{Copper: 23}

	return settings
}

func (s *NumbersSuite) TestTheNamesAreExactlyTheExportedList() {
	s.Equal([]string{"pot", "stake"}, tableplay.HandedNumbers())
	s.True(sort.StringsAreSorted(tableplay.HandedNumbers()))
	d := recordingDecider{log: &log{}, answer: tableplay.WayBestTwo}
	data := newTable(s.T(), s.settings(), "ana")
	_, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: threes{}, Decider: &d,
	})
	s.Require().NoError(err)
	s.Require().NotEmpty(d.asks)
	for _, ask := range d.asks {
		names := make([]string, 0, len(ask.Numbers))
		for name := range ask.Numbers {
			names = append(names, name)
		}
		sort.Strings(names)
		s.Equal(tableplay.HandedNumbers(), names, "an ask hands exactly the exported names")
	}
}

func (s *NumbersSuite) TestTheDeciderSeesThePotAndTheStakeInCopper() {
	d := recordingDecider{log: &log{}, answer: tableplay.WayBestTwo}
	data := newTable(s.T(), s.settings(), "ana", "bo")
	_, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000, "bo": 1000}, Roller: threes{}, Decider: &d,
	})
	s.Require().NoError(err)
	// four seats ante 23 copper each.
	for _, ask := range d.asks {
		s.Equal(92, ask.Numbers[tableplay.NumberPot], "the pot in copper")
		s.Equal(23, ask.Numbers[tableplay.NumberStake], "the stake in copper, a number that is no round count of silver")
	}
}

// A pot that grew since the last ask is seen grown: the second hand's guard
// asks before ana plays, then a fine raises the pot, and the guard who plays
// after her sees the new pot.
func (s *NumbersSuite) TestEachAskSeesThePotAsItIsThen() {
	settings := s.settings()
	wallets := map[string]int{"ana": 1000}
	data := newTable(s.T(), settings, "ana")
	first, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Wallets: wallets, Roller: threes{}})
	s.Require().NoError(err)
	folded, err := tableplay.FoldSeat(ctx(), &tableplay.FoldSeatInput{Data: first.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)

	d := recordingDecider{log: &log{}, answer: tableplay.WayBestTwo}
	second, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: folded.Data, Member: "ana", Wallets: wallets, Roller: threes{}, Decider: &d})
	s.Require().NoError(err)
	s.Require().Len(d.asks, 1, "one guard plays before ana in the second hand")
	before := d.asks[0].Numbers[tableplay.NumberPot]
	s.Positive(before)

	fined, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: second.Data, Member: "ana", Amount: 50, To: tableplay.ToPot, Wallets: wallets})
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: fined.Data, Member: "ana", At: rolledAt, Roller: threes{}})
	s.Require().NoError(err)
	shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: rolled.Data, Member: "ana", At: rolledAt})
	s.Require().NoError(err)
	_, err = tableplay.Keep(ctx(), &tableplay.KeepInput{Data: shown.Data, Member: "ana", Picks: keepAll(), Roller: threes{}, Decider: &d})
	s.Require().NoError(err)
	s.Require().Len(d.asks, 2, "the guard after her asked")
	s.Equal(before+50, d.asks[1].Numbers[tableplay.NumberPot], "the pot grew by the fine, and the ask sees it grown")
	s.Equal(before, d.asks[0].Numbers[tableplay.NumberPot], "the first ask's numbers are as they were")
}

// What the Decider does to the numbers changes nothing at the table, and the
// next ask holds its own map.
func (s *NumbersSuite) TestTheHandedNumbersAreFreshAndHarmless() {
	d := &mutatingDecider{}
	data := newTable(s.T(), s.settings(), "ana")
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Wallets: map[string]int{"ana": 1000}, Roller: threes{}, Decider: d,
	})
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(len(d.seen), 2, "two guards asked")
	for i, seen := range d.seen {
		s.Equal(69, seen[tableplay.NumberPot], "ask %d saw the real pot, not the last ask's scribble", i)
		s.Equal(23, seen[tableplay.NumberStake], "ask %d", i)
		s.NotContains(seen, "extra", "ask %d", i)
	}
	// each ask had its own map.
	d.handles[0]["probe"] = 1
	s.NotContains(d.handles[1], "probe", "one ask's map is not shared with the next")
	view, err := tableplay.ViewOf(out.Data)
	s.Require().NoError(err)
	s.Equal(69, view.Hand.Pot, "the table's pot is untouched")
	s.Equal(23, out.Data.Settings.Stake.Copper, "and so is the stake")
}

func (s *NumbersSuite) TestTheDefaultDeciderIgnoresThem() {
	way, err := tableplay.DefaultDecider{}.Way(ctx(), &tableplay.WayAsk{Member: "guard-a", Numbers: map[string]int{"pot": 1 << 30}})
	s.Require().NoError(err)
	s.Equal(tableplay.WayBestTwo, way)
	way, err = tableplay.DefaultDecider{}.Way(ctx(), &tableplay.WayAsk{Member: "guard-a"})
	s.Require().NoError(err)
	s.Equal(tableplay.WayBestTwo, way)
}
