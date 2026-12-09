// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// playOnOf is the nudge among a seat's offers, and whether there is one.
func playOnOf(moves []tableplay.OfferedMove) (tableplay.OfferedMove, bool) {
	for _, m := range moves {
		if m.Name == "play_on" {
			return m, true
		}
	}
	return tableplay.OfferedMove{}, false
}

// Every seated member is offered the nudge while a guard's wait runs, with
// NotBefore the end of that wait; a spectator, a stranger and a guard are not.
func TestEverySeatIsOfferedPlayOnDuringAGuardsWait(t *testing.T) {
	w := newWaiting(t, "")
	end := dealtAt.Add(3 * time.Second)

	for _, member := range []string{"ana", "bo"} {
		offer, ok := playOnOf(offeredOf(t, w.data, member))
		require.True(t, ok, "%s is offered the nudge", member)
		require.Equal(t, tableplay.OfferedMove{Name: "play_on", Sends: "play_on", NotBefore: end}, offer)
	}
	for _, member := range []string{"stranger", "", "guard-a", "guard-b"} {
		_, ok := playOnOf(offeredOf(t, w.data, member))
		require.False(t, ok, "%q is not", member)
	}

	// a seat sitting out and a seat that has folded are seated: they are offered it too.
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Data: w.data, Member: "bo", Out: true, Host: tableplay.HostOf(nil, w.door, nil)})
	require.NoError(t, err)
	_, ok := playOnOf(offeredOf(t, out.Data, "bo"))
	require.True(t, ok, "a seat sitting out is offered it")
	folded, err := tableplay.FoldSeat(ctx(), &tableplay.FoldSeatInput{Data: w.data, Member: "bo", Host: tableplay.HostOf(nil, w.door, nil), Roller: w.roller, At: dealtAt})
	require.NoError(t, err)
	offer, ok := playOnOf(offeredOf(t, folded.Data, "bo"))
	require.True(t, ok, "a seat that folded is offered it")
	require.Equal(t, end, offer.NotBefore, "folding a player does not move a guard's wait")
}

// No nudge is offered when nothing waits: between hands, on a player's go, or
// when no guard's cup is down.
func TestNoPlayOnIsOfferedWhenNothingWaits(t *testing.T) {
	w := newWaiting(t, "")
	_, ok := playOnOf(offeredOf(t, w.data, "ana"))
	require.True(t, ok, "positive first: it is offered while the guard's roll waits")

	between := newTable(t, messHall(), "ana", "bo")
	for _, member := range []string{"ana", "bo"} {
		_, ok := playOnOf(offeredOf(t, between, member))
		require.False(t, ok, "between hands, to %s", member)
	}

	// a player's own roll under his cup is not a wait the nudge ends.
	data := w.data
	for i := 0; i < 20; i++ {
		member, at, ok := nextNudge(data)
		if !ok {
			break
		}
		out, err := tableplay.PlayOn(ctx(), &tableplay.PlayOnInput{
			Data: data, Member: member, At: at, Host: tableplay.HostOf(w.checker, w.door, nil), Roller: threes{},
		})
		require.NoError(t, err)
		data = out.Data
	}
	view := mustView(data)
	require.NotEqual(t, "guard-a", view.Hand.Active)
	require.NotEqual(t, "guard-b", view.Hand.Active, "the guards are done: a player is on the go")
	for _, member := range []string{"ana", "bo"} {
		_, ok := playOnOf(offeredOf(t, data, member))
		require.False(t, ok, "on a player's go, to %s", member)
	}
	rolled, err := tableplay.Roll(ctx(), &tableplay.RollInput{Data: data, Member: view.Hand.Active, At: dealtAt, Host: tableplay.HostOf(nil, w.door, nil), Roller: threes{}})
	require.NoError(t, err)
	require.NotNil(t, rolled.Data.Cup)
	for _, member := range []string{"ana", "bo"} {
		_, ok := playOnOf(offeredOf(t, rolled.Data, member))
		require.False(t, ok, "a player's cup is shown by him, not nudged, to %s", member)
	}
}

// A game with no beat offers it with no instant, and it is accepted at once.
func TestPlayOnWithNoBeatCarriesNoInstant(t *testing.T) {
	data := newTable(t, messHall(), "ana", "bo")
	roller := newRoller(t, guardAFour()[0])
	out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "ana", Host: tableplay.HostOf(nil, doorFor(data, map[string]int{"ana": 100, "bo": 100}), nil), Roller: roller,
	})
	require.NoError(t, err)
	offer, ok := playOnOf(offeredOf(t, out.Data, "bo"))
	require.True(t, ok)
	require.True(t, offer.NotBefore.IsZero())
	require.Equal(t, "play_on", offer.Sends)
}
