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
// the Telling carries the numbers in the open at the table, in copper, fresh
// for that ask.
type NumbersSuite struct{ suite.Suite }

func TestNumbersSuite(t *testing.T) { suite.Run(t, new(NumbersSuite)) }

// mutatingTeller records each telling's numbers as handed, then scribbles on
// them.
type mutatingTeller struct {
	seen    []map[string]int
	handles []map[string]int // the very maps handed, to check none is shared
	moments []tableplay.Moment
}

func (d *mutatingTeller) Tell(_ context.Context, in *tableplay.Telling) (*tableplay.Told, error) {
	copyOf := map[string]int{}
	for k, v := range in.Numbers {
		copyOf[k] = v
	}
	d.seen = append(d.seen, copyOf)
	d.handles = append(d.handles, in.Numbers)
	d.moments = append(d.moments, in.Moment)
	in.Numbers[tableplay.NumberPot] = -1
	in.Numbers[tableplay.NumberStake] = -1
	in.Numbers["extra"] = 99

	return &tableplay.Told{}, nil
}

// settings is the mess hall with a stake that is no round number of silver.
func (s *NumbersSuite) settings() tableplay.Settings {
	settings := messHall()
	settings.Stake = currency.Money{Copper: 23}

	return settings
}

func (s *NumbersSuite) TestTheNamesAreExactlyTheExportedList() {
	fixed := []string{"best_showing", "dice_left", "kept", "pot", "roll", "stake"}
	s.Equal(fixed, tableplay.HandedNumbers())
	s.True(sort.StringsAreSorted(tableplay.HandedNumbers()))
	s.Contains(tableplay.NoticesFor(messHall().Game), "showing.6", "every face of every place a seat sees is a name")
	s.Contains(tableplay.NoticesFor(messHall().Game), "cup.3")
	s.NotContains(tableplay.NoticesFor(messHall().Game), "unrolled.3", "a place that only counts has no faces to hand")

	t := &scriptTeller{}
	data := newTable(s.T(), s.settings(), "ana")
	_, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: threes{}, Teller: t,
	})
	s.Require().NoError(err)
	s.Require().NotEmpty(t.tellings)
	want := tableplay.NoticesFor(data.Settings.Game)
	for _, in := range t.tellings {
		names := make([]string, 0, len(in.Numbers))
		for name := range in.Numbers {
			names = append(names, name)
		}
		sort.Strings(names)
		s.Equal(want, names, "a telling at %s hands exactly the exported names, no more", in.Moment)
	}
}

func (s *NumbersSuite) TestTheTellerSeesThePotAndTheStakeInCopper() {
	t := &scriptTeller{}
	data := newTable(s.T(), s.settings(), "ana", "bo")
	_, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), doorFor(data, map[string]int{"ana": 1000, "bo": 1000}), nil), Roller: threes{}, Teller: t,
	})
	s.Require().NoError(err)
	s.Require().NotEmpty(t.tellings)
	// four seats ante 23 copper each.
	for _, in := range t.tellings {
		if in.Moment == tableplay.MomentDealing {
			s.Equal(0, in.Numbers[tableplay.NumberPot], "no pot yet: the stakes are not taken")
			s.Equal(23, in.Numbers[tableplay.NumberStake])
			continue
		}
		s.Equal(92, in.Numbers[tableplay.NumberPot], "the pot in copper")
		s.Equal(23, in.Numbers[tableplay.NumberStake], "the stake in copper, a number that is no round count of silver")
	}
}

// A pot that grew since the last telling is seen grown: the second hand's
// guard is told before ana plays, then a fine raises the pot, and the guard who
// plays after her sees the new pot.
func (s *NumbersSuite) TestEachTellingSeesThePotAsItIsThen() {
	settings := s.settings()
	wallets := map[string]int{"ana": 1000}
	data := newTable(s.T(), settings, "ana")
	first, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, wallets), nil), Roller: threes{}})
	s.Require().NoError(err)
	folded, err := playedFoldSeat(ctx(), &tableplay.FoldSeatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: first.Data, Member: "ana", Roller: threes{}})
	s.Require().NoError(err)

	t := &scriptTeller{}
	second, err := playedDeal(ctx(), &tableplay.DealInput{Data: folded.Data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), doorFor(folded.Data, wallets), nil), Roller: threes{}, Teller: t})
	s.Require().NoError(err)
	var dealt []tableplay.Telling
	for _, in := range t.tellings {
		if in.Moment == tableplay.MomentDealt {
			dealt = append(dealt, in)
		}
	}
	s.Require().NotEmpty(dealt, "a guard plays before ana in the second hand")
	before := dealt[0].Numbers[tableplay.NumberPot]
	s.Positive(before)

	fined, err := tableplay.Fine(ctx(), &tableplay.FineInput{Data: second.Data, Member: "ana", Amount: 50, To: tableplay.ToPot, Host: tableplay.HostOf(nil, doorFor(second.Data, wallets), nil)})
	s.Require().NoError(err)
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: fined.Data, Member: "ana", At: rolledAt, Roller: threes{}})
	s.Require().NoError(err)
	shown, err := tableplay.Show(ctx(), &tableplay.ShowInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: rolled.Data, Member: "ana", At: rolledAt})
	s.Require().NoError(err)
	_, err = playedKeep(ctx(), &tableplay.KeepInput{Host: tableplay.HostOf(newChecker(s.T()), openDoor(), nil), Data: shown.Data, Member: "ana", Picks: keepAll(), Roller: threes{}, Teller: t})
	s.Require().NoError(err)
	var after []tableplay.Telling
	for _, in := range t.tellings {
		if in.Moment == tableplay.MomentDealt {
			after = append(after, in)
		}
	}
	s.Require().Greater(len(after), len(dealt), "the guard after her was told")
	s.Equal(before+50, after[len(after)-1].Numbers[tableplay.NumberPot], "the pot grew by the fine, and the telling sees it grown")
	s.Equal(before, dealt[0].Numbers[tableplay.NumberPot], "the first telling's numbers are as they were")
}

// What the Teller does to the numbers changes nothing at the table, and the
// next telling holds its own map.
func (s *NumbersSuite) TestTheHandedNumbersAreFreshAndHarmless() {
	d := &mutatingTeller{}
	data := newTable(s.T(), s.settings(), "ana")
	out, err := playedDeal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(newChecker(s.T()), doorFor(data, map[string]int{"ana": 1000}), nil), Roller: threes{}, Teller: d,
	})
	s.Require().NoError(err)
	s.Require().GreaterOrEqual(len(d.seen), 2, "two guards were told")
	for i, seen := range d.seen {
		if d.moments[i] == tableplay.MomentDealing {
			continue
		}
		s.Equal(69, seen[tableplay.NumberPot], "telling %d saw the real pot, not the last one's scribble", i)
		s.Equal(23, seen[tableplay.NumberStake], "telling %d", i)
		s.NotContains(seen, "extra", "telling %d", i)
	}
	// each telling had its own map.
	d.handles[0]["probe"] = 1
	s.NotContains(d.handles[1], "probe", "one telling's map is not shared with the next")
	view, err := tableplay.ViewOf(out.Data, allKinds)
	s.Require().NoError(err)
	s.Equal(69, view.Hand.Pot, "the table's pot is untouched")
	s.Equal(23, out.Data.Settings.Stake.Copper, "and so is the stake")
}
