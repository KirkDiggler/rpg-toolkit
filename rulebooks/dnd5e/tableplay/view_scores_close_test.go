// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S23a. Every name and number here is a PLACEHOLDER OF OURS (the contest
// fixture's), and so are the totals the saves are scripted with.

// contestThree is a contest of alice, bram and cora (placeholder names), the
// button alice's, the guards' purses empty so none is dealt in.
func contestThree(t *testing.T) (tableplay.SittingData, *testDoor) {
	t.Helper()
	settings := contestSettings()
	for i := range settings.Seats {
		settings.Seats[i].Purse = currency.Money{}
	}
	data := newTable(t, settings, "alice", "bram", "cora")
	data.Button = "alice"
	door := doorFor(data, map[string]int{"alice": 100, "bram": 100, "cora": 100})
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	door.with(dealt.Wallets)
	return dealt.Data, door
}

// drinksOf is the drinks entries of a view's list, in list order.
func drinksOf(v tableplay.View) []tableplay.ScoreView {
	var out []tableplay.ScoreView
	for _, s := range v.Scores {
		if s.Name == contestDrinks {
			out = append(out, s)
		}
	}
	return out
}

// settledContest plays alice drinking 20 (placeholder) and bram and cora failing,
// so the hand settles with alice last in.
func settledContest(t *testing.T) (tableplay.SittingData, *testDoor) {
	t.Helper()
	data, door := contestThree(t)
	for _, step := range []struct {
		member string
		total  int
	}{{"alice", 20}, {"bram", 5}, {"cora", 3}} {
		out, _, err := drinkBy(t, data, step.member, step.total)
		require.NoError(t, err)
		data = out.Data
		door.with(out.Wallets)
	}
	return data, door
}

func TestASeatThatFailsKeepsItsDrinksOnTheListBesideTheSeatsStillIn(t *testing.T) {
	data, _ := contestThree(t)
	out, _, err := drinkBy(t, data, "alice", 20)
	require.NoError(t, err)
	v, err := tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, v.Hand)
	require.Equal(t, []tableplay.ScoreView{
		{Name: contestDrinks, Member: "alice", Value: 20},
		{Name: contestDrinks, Member: "bram"},
		{Name: contestDrinks, Member: "cora"},
	}, drinksOf(v), "positive first: nobody is out, the seats still in are listed")

	out, _, err = drinkBy(t, out.Data, "bram", 5)
	require.NoError(t, err)
	v, err = tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, v.Hand)
	var in []string
	for _, s := range v.Hand.Seats {
		in = append(in, s.Member)
	}
	require.Equal(t, []string{"alice", "cora"}, in, "bram is out of the hand")
	assert.Equal(t, []tableplay.ScoreView{
		{Name: contestDrinks, Member: "alice", Value: 20},
		{Name: contestDrinks, Member: "bram", Value: 5},
		{Name: contestDrinks, Member: "cora"},
	}, drinksOf(v), "the seat that failed keeps its count, in play order")
}

func TestBetweenHandsTheListIsTheCountTheHandClosedOn(t *testing.T) {
	data, _ := settledContest(t)
	v, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Nil(t, v.Hand, "the hand closed")
	require.NotNil(t, v.Last, "positive first: a result is kept")
	want := []tableplay.ScoreView{
		{Name: contestDrinks, Member: "alice", Value: 20},
		{Name: contestDrinks, Member: "bram", Value: 5},
		{Name: contestDrinks, Member: "cora", Value: 3},
	}
	require.Equal(t, want, drinksOf(v), "the count the hand closed on")
	assert.NotEmpty(t, v.Scores, "the list holds the shared scores too")

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &back))
	again, err := tableplay.ViewOf(back, allKinds)
	require.NoError(t, err)
	assert.Equal(t, want, drinksOf(again), "after a save and reload, not the starting values")
}

func TestACalledOffContestKeepsItsClosingCount(t *testing.T) {
	data, door := contestThree(t)
	out, _, err := drinkBy(t, data, "alice", 14)
	require.NoError(t, err)
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: out.Data, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	v, err := tableplay.ViewOf(called.Data, allKinds)
	require.NoError(t, err)
	require.Nil(t, v.Hand)
	require.NotNil(t, v.Last, "positive first: the call-off kept a result")
	assert.Equal(t, []tableplay.ScoreView{
		{Name: contestDrinks, Member: "alice", Value: 14},
		{Name: contestDrinks, Member: "bram"},
		{Name: contestDrinks, Member: "cora"},
	}, drinksOf(v))
}

func TestTheNextDealStartsTheNewCount(t *testing.T) {
	data, door := settledContest(t)
	between, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Equal(t, 20, viewScore(t, between, contestDrinks, "alice"), "positive first: the closing count is held")

	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: string(data.Button), Roller: newRoller(t), Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	v, err := tableplay.ViewOf(dealt.Data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, v.Hand)
	assert.Equal(t, 0, viewScore(t, v, contestDrinks, "alice"), "the new hand's count starts again")
	assert.Equal(t, contestBarAt, viewScore(t, v, contestBar, ""))
}

func TestTheDiceTableListsNoScoresBetweenHands(t *testing.T) {
	data, _, door := dealtAnaDoor(t)
	during, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, during.Hand, "positive first: a hand is open")
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: data, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	v, err := tableplay.ViewOf(called.Data, allKinds)
	require.NoError(t, err)
	require.NotNil(t, v.Last, "positive first: a result is kept between hands")
	assert.Empty(t, v.Scores)
	for _, viewer := range []string{"ana", ""} {
		seen, err := tableplay.ViewFor(called.Data, viewer, allKinds)
		require.NoError(t, err)
		assert.Empty(t, seen.Scores, "viewer %q", viewer)
	}
}

func TestABystanderAndEverySeatReadTheSameListBetweenHands(t *testing.T) {
	data, _ := settledContest(t)
	whole, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Equal(t, 5, viewScore(t, whole, contestDrinks, "bram"), "positive first: a failed seat's count is on the list")
	for _, viewer := range []string{"alice", "bram", "cora", ""} {
		v, err := tableplay.ViewFor(data, viewer, allKinds)
		require.NoError(t, err)
		assert.Equal(t, whole.Scores, v.Scores, "viewer %q reads the same list", viewer)
	}
}

// An older save, written before a result held its scores, loads and reads: the
// result has none, and nothing is made up for it. The saved result gains
// "scores" only for a contest; the dice table's saved result never carries the key.
func TestAnOlderContestSaveLoadsWithNoClosingScores(t *testing.T) {
	data, _ := settledContest(t)
	require.NotEmpty(t, data.Results)
	require.NotEmpty(t, data.Results[0].Scores, "positive first: a result written now holds scores")
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	// a result written before it held scores has no such key at all.
	old := regexp.MustCompile(`,"scores":\[(\{"name":"[^"]*",("member":"[^"]*",)?"value":-?\d+\},?)+\]`).ReplaceAll(raw, nil)
	require.NotEqual(t, string(raw), string(old), "positive first: the key was there to remove")
	require.Contains(t, string(old), `"scores"`, "the game's own definition of its scores stays")
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(old, &back))
	v, err := tableplay.ViewOf(back, allKinds)
	require.NoError(t, err, "an older save loads")
	require.NotNil(t, v.Last)
	assert.Empty(t, v.Last.Scores)
	assert.Empty(t, v.Scores)
}

func TestTheDiceTablesSavedResultCarriesNoScoresKey(t *testing.T) {
	data, _, door := dealtAnaDoor(t)
	called, err := tableplay.CallOff(ctx(), &tableplay.CallOffInput{Data: data, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	require.NotEmpty(t, called.Data.Results, "positive first: a result is saved")
	raw, err := json.Marshal(called.Data.Results[0])
	require.NoError(t, err)
	assert.NotContains(t, string(raw), `"scores"`)
}

// A hand everyone leaves (all fail in one round, or all walk away) is a voided
// result, and it keeps the count the hand closed on too.
func TestAContestEveryoneFailsInOneRoundKeepsItsClosingCount(t *testing.T) {
	data, _ := contestThree(t)
	for i, member := range []string{"alice", "bram", "cora"} {
		require.NotNil(t, wholeView(t, data).Hand, "positive first: the hand is open before go %d", i)
		out, _, err := drinkBy(t, data, member, 5-i)
		require.NoError(t, err)
		data = out.Data
	}
	requireVoidedWithCount(t, data, []tableplay.ScoreView{
		{Name: contestDrinks, Member: "alice", Value: 5},
		{Name: contestDrinks, Member: "bram", Value: 4},
		{Name: contestDrinks, Member: "cora", Value: 3},
	})
}

func TestAContestEveryoneLeavesKeepsItsClosingCount(t *testing.T) {
	data, door := contestThree(t)
	out, _, err := drinkBy(t, data, "alice", 20)
	require.NoError(t, err)
	data = out.Data
	for _, member := range []string{"alice", "bram", "cora"} {
		require.NotNil(t, wholeView(t, data).Hand, "positive first: the hand is open when %s leaves", member)
		left, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: member, Roller: newRoller(t), Host: tableplay.HostOf(nil, door, nil)})
		require.NoError(t, err)
		data = left.Data
	}
	requireVoidedWithCount(t, data, []tableplay.ScoreView{
		{Name: contestDrinks, Member: "alice", Value: 20},
		{Name: contestDrinks, Member: "bram"},
		{Name: contestDrinks, Member: "cora"},
	})
}

func wholeView(t *testing.T, data tableplay.SittingData) tableplay.View {
	t.Helper()
	v, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	return v
}

func requireVoidedWithCount(t *testing.T, data tableplay.SittingData, want []tableplay.ScoreView) {
	t.Helper()
	v := wholeView(t, data)
	require.Nil(t, v.Hand, "the hand closed")
	require.NotNil(t, v.Last)
	require.True(t, v.Last.Voided)
	assert.Equal(t, want, drinksOf(v), "shown between hands")
	assert.Equal(t, want, drinksOf(tableplay.View{Scores: v.Last.Scores}), "saved with the result")
	assert.Equal(t, contestBarAt, viewScore(t, v, contestBar, ""), "the shared score too")
}

func TestTheDiceTablesVoidedHandSavesNoScoresKey(t *testing.T) {
	data, _, door := dealtAnaDoor(t)
	left, err := tableplay.Leave(ctx(), &tableplay.LeaveInput{Data: data, Member: "ana", Roller: newRoller(t), Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	require.NotEmpty(t, left.Data.Results, "positive first: a result is saved")
	raw, err := json.Marshal(left.Data.Results[0])
	require.NoError(t, err)
	assert.NotContains(t, string(raw), `"scores"`)
}
