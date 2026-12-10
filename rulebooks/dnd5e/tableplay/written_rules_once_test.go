// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// A VERB BUILDS THE RULES OF ITS TABLE ONCE (rpg-project#1682). The opened table
// is the one holder of its rules; the view, the offers, the allowed cheats, the
// kinds the host must answer, the telling's numbers and a guard's go read them
// from it. The mutant is any reader that builds the rules again (rulesOf).
func TestAVerbBuildsTheRulesOfItsTableOnce(t *testing.T) {
	settings := harnessSettings()
	settings.Game, settings.Cheats = writtenLadysFavorAsHarness(t), nil
	data := newTable(t, settings, "ana", "bo")
	door := doorFor(data, map[string]int{"ana": 400, "bo": 400})
	log := &drawLog{}
	rolls := &stream{state: 7, log: log}
	teller := &harnessTeller{rng: &stream{state: 11, log: log}, log: log}
	checker := streamChecker{s: rolls}
	host := func() tableplay.Host { return tableplay.HostOf(checker, door, nil) }
	clock := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)

	builds, stop := tableplay.CountRulesBuilds()
	defer stop()
	once := func(what string, run func()) {
		t.Helper()
		before := builds()
		run()
		require.Equal(t, 1, builds()-before, "%s builds the table's rules once", what)
	}
	once("the whole view", func() {
		_, err := tableplay.ViewOf(data, allKinds)
		require.NoError(t, err)
	})
	once("a seat's view", func() {
		_, err := tableplay.ViewFor(data, "ana", allKinds)
		require.NoError(t, err)
	})
	once("the deal", func() {
		out, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: host(), Roller: rolls, Teller: teller, At: clock})
		require.NoError(t, err)
		data = out.Data
		door.apply(out.Wallets)
	})
	for i := 0; ; i++ {
		member, at, ok := nextNudge(data)
		if !ok {
			break
		}
		require.Less(t, i, 50, "the guards finish their goes")
		once("a nudge, a guard's go played on", func() {
			out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{Data: data, Member: member, At: at, Roller: rolls, Teller: teller, Host: host()})
			require.NoError(t, err)
			data = out.Data
			door.apply(out.Wallets)
		})
	}
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	who := view.Hand.Active
	once("a seat's view of an open hand, with its offers", func() {
		_, err := tableplay.ViewFor(data, who, allKinds)
		require.NoError(t, err)
	})
	once("a watch", func() {
		out, err := tableplay.Watch(ctx(), &tableplay.WatchInput{Data: data, Member: who, Host: host()})
		require.NoError(t, err)
		data = out.Data
	})
	once("a roll", func() {
		out, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: who, Roller: rolls, At: clock, Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		data = out.Data
	})
	once("a turn", func() {
		out, err := tableplay.Turn(ctx(), &tableplay.TurnInput{Data: data, Member: who, Index: 0, Face: 3, Host: host(), Teller: teller})
		require.NoError(t, err)
		data = out.Data
	})
	once("a show", func() {
		out, err := tableplay.Show(ctx(), &tableplay.ShowInput{Data: data, Member: who, At: clock.Add(3 * time.Second), Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		data = out.Data
	})
}
