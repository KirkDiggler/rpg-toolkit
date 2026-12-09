// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableMoves is the table's own moves in a seat's offers: the ones that are not
// a hand's.
func tableMoves(moves []tableplay.OfferedMove) []string {
	var out []string
	for _, m := range moves {
		switch m.Name {
		case "deal", "sit", "sit_out", "sit_in", "leave":
			if m.Name != m.Sends {
				out = append(out, "BAD:"+m.Name)
				continue
			}
			out = append(out, m.Name)
		}
	}

	return out
}

func offeredTable(t *testing.T, data tableplay.SittingData, viewer string) []string {
	t.Helper()

	return tableMoves(offeredOf(t, data, viewer))
}

func TestTheTablesOwnMovesAreOffered(t *testing.T) {
	data := newTable(t, messHall(), "ana", "bo")

	// Positive first: a seated player is offered something between hands.
	require.NotEmpty(t, offeredTable(t, data, "ana"), "a seated player is offered the table's moves")
	assert.ElementsMatch(t, []string{"deal", "sit_out", "leave"}, offeredTable(t, data, "ana"), "between hands: deal, sit out, leave")
	assert.ElementsMatch(t, []string{"deal", "sit_out", "leave"}, offeredTable(t, data, "bo"))

	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Out: true})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"sit_in", "leave"}, offeredTable(t, out.Data, "bo"),
		"sitting out, bo may sit in or leave, and is not dealt a hand")
	assert.ElementsMatch(t, []string{"deal", "sit_out", "leave"}, offeredTable(t, out.Data, "ana"), "ana is untouched by bo's sitting out")

	back, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: out.Data, Member: "bo", Out: false})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"deal", "sit_out", "leave"}, offeredTable(t, back.Data, "bo"))

	// a guard's seat and a viewer with no id are offered nothing.
	assert.Empty(t, offeredOf(t, data, "guard-a"))
	assert.Empty(t, offeredOf(t, data, ""))
}

func TestAHandInProgressOffersNoDeal(t *testing.T) {
	data := dealtPalm(t, palmTable(3, ""))
	assert.ElementsMatch(t, []string{"sit_out", "leave"}, offeredTable(t, data, "ana"), "no second hand while one is open")
	assert.ElementsMatch(t, []string{"sit_out", "leave"}, offeredTable(t, data, "bo"))
	assert.ElementsMatch(t, []string{"sit"}, offeredTable(t, data, "stranger"), "a free seat is offered to who is not seated")
}

func TestASeatSittingOutIsNotOfferedTheDeal(t *testing.T) {
	data := newTable(t, messHall(), "ana", "bo")
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana", Out: true})
	require.NoError(t, err)
	assert.NotContains(t, offeredTable(t, out.Data, "ana"), "deal", "Deal refuses a dealer who is sitting out")
	assert.Contains(t, offeredTable(t, out.Data, "bo"), "deal")
}

func TestABarredSeatIsStillOfferedTheDealBecauseDealAcceptsIt(t *testing.T) {
	data := newTable(t, messHall(), "ana", "bo")
	barred, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "ana"})
	require.NoError(t, err)
	_, err = playedDeal(ctx(), &tableplay.DealInput{Data: barred.Data, Member: "ana", Host: tableplay.HostOf(nil, openDoor(), nil), Roller: threes{}})
	require.NoError(t, err, "a barred seat can still deal")
	assert.Contains(t, offeredTable(t, barred.Data, "ana"), "deal")
}

func TestAMemberNotSeatedIsOfferedSitOnlyWhenSitWouldSeatThem(t *testing.T) {
	data := newTable(t, messHall(), "ana")
	assert.Equal(t, []string{"sit"}, offeredTable(t, data, "cy"), "positive first: a free seat")
	assert.Empty(t, offeredOf(t, data, ""), "no id, no seat")
	assert.Empty(t, offeredOf(t, data, "guard-a"), "a guard's seat is taken, and the guard is no one to sit")

	barred, err := tableplay.Bar(ctx(), &tableplay.BarInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "cy"})
	require.NoError(t, err)
	assert.Empty(t, offeredOf(t, barred.Data, "cy"), "barred")
	assert.Equal(t, []string{"sit"}, offeredTable(t, barred.Data, "dee"), "the bar is cy's alone")

	closed, err := tableplay.Close(ctx(), &tableplay.CloseInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data})
	require.NoError(t, err)
	assert.Empty(t, offeredOf(t, closed.Data, "cy"), "a closed table seats no one")
	assert.NotContains(t, offeredTable(t, closed.Data, "ana"), "deal", "and deals no hand")
	assert.Contains(t, offeredTable(t, closed.Data, "ana"), "leave")

	full := data
	for _, m := range []string{"p1", "p2", "p3", "p4", "p5"} {
		out, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: full, Member: m})
		require.NoError(t, err)
		full = out.Data
	}
	_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: full, Member: "cy"})
	require.ErrorIs(t, err, tableplay.ErrTableFull)
	assert.Empty(t, offeredOf(t, full, "cy"), "eight seats are taken")
}

func TestARefusalByTheDoorOnAnOfferedDealChangesNothing(t *testing.T) {
	data := newTable(t, messHall(), "ana", "bo")
	require.Contains(t, offeredTable(t, data, "ana"), "deal")
	door := doorFor(data, map[string]int{"ana": 100, "bo": 100})
	door.provisional = true
	door.refuse = map[string]string{"guard-b": "the till is shut"}
	before := marshal(t, data)
	out, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, door, nil), Roller: newRoller(t)})
	require.ErrorIs(t, err, tableplay.ErrCannotPay)
	assert.Nil(t, out)
	assert.Equal(t, before, marshal(t, data), "the sitting is as it was")
}

func TestALoneSeatIsNotOfferedTheDealBecauseDealNeedsTwoSeats(t *testing.T) {
	data := newTable(t, messHall(), "ana")
	require.Contains(t, offeredTable(t, data, "ana"), "deal", "positive first: with the guards seated ana may deal")
	for _, g := range []string{"guard-a", "guard-b"} {
		out, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: g, Roller: threes{}})
		require.NoError(t, err)
		data = out.Data
	}
	_, err := playedDeal(ctx(), &tableplay.DealInput{Data: data, Member: "ana", Host: tableplay.HostOf(nil, openDoor(), nil), Roller: threes{}})
	require.ErrorIs(t, err, tableplay.ErrNotEnoughSeats, "a lone seat cannot be dealt a hand")
	assert.NotContains(t, offeredTable(t, data, "ana"), "deal")
	assert.Contains(t, offeredTable(t, data, "ana"), "leave")
}

func TestOthersSittingOutLeaveTheDealerAloneAndWithoutADeal(t *testing.T) {
	settings := messHall()
	data := newTable(t, settings, "ana", "bo")
	for _, g := range []string{"guard-a", "guard-b"} {
		out, err := playedUnseat(ctx(), &tableplay.UnseatInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: g, Roller: threes{}})
		require.NoError(t, err)
		data = out.Data
	}
	require.Contains(t, offeredTable(t, data, "ana"), "deal", "positive first: two seats can be dealt in")
	out, err := tableplay.SitOut(ctx(), &tableplay.SitOutInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "bo", Out: true})
	require.NoError(t, err)
	assert.NotContains(t, offeredTable(t, out.Data, "ana"), "deal", "bo sits out: ana would be dealt in alone")
}
