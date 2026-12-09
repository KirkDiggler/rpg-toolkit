// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestTheViewOffersDrinkToTheSeatToAct(t *testing.T) {
	data, _ := contestPlayers(t, nil)

	// positive first: the seat on the go is offered the game's move, sent as Play.
	offered := handMoves(offeredOf(t, data, "alice"))
	require.NotEmpty(t, offered, "alice is on the go, so her view offers her a move")
	assert.Equal(t, []tableplay.OfferedMove{{Name: contestMove, Sends: "play"}}, offered,
		"the game's own word for the move, and the one verb that makes it")

	assert.Empty(t, handMoves(offeredOf(t, data, "bram")), "bram is not on the go: nothing is offered him")

	out, _, err := drinkBy(t, data, "alice", 20)
	require.NoError(t, err)
	assert.Equal(t, []tableplay.OfferedMove{{Name: contestMove, Sends: "play"}}, handMoves(offeredOf(t, out.Data, "bram")),
		"the go has passed: bram is offered it")
	assert.Empty(t, handMoves(offeredOf(t, out.Data, "alice")), "and alice is not")
}

// walkContest plays a contest of alice and bram against the two guards to its
// winner and hands each point it stands at, after the deal and after each go of
// a player, to look. The totals are placeholders of ours: the bar is 12 and rises
// by 1 a round, so everyone passes two rounds and in the third only alice does.
func walkContest(t *testing.T, look func(label string, data tableplay.SittingData, steps []tableplay.Step)) {
	t.Helper()
	settings := contestSettings()
	data := newTable(t, settings, "alice", "bram")
	data.Button = "alice"
	log := &[]string{}
	checker := newSaveChecker(t, map[string][]int{
		"alice": {13, 14, 20}, "bram": {13, 14, 3}, "guard-a": {13, 14, 3}, "guard-b": {13, 14, 3},
	})
	checker.log = log
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{
		Data: data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(checker, doorFor(data, map[string]int{"alice": 100, "bram": 100}), nil), Teller: &momentTeller{log: log},
	})
	require.NoError(t, err)
	data = dealt.Data
	look("the deal", data, dealt.Steps)
	for goes := 1; ; goes++ {
		view, err := tableplay.ViewOf(data, allKinds)
		require.NoError(t, err)
		if view.Hand == nil {
			return
		}
		require.Less(t, goes, 20, "the contest ends")
		out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
			Data: data, Member: view.Hand.Active, Move: contestMove, Host: tableplay.HostOf(checker, openDoor(), nil), Teller: &momentTeller{log: log},
		})
		require.NoError(t, err, "go %d, %s", goes, view.Hand.Active)
		data = out.Data
		look("after go "+view.Hand.Active, data, out.Steps)
	}
}

func TestNoViewOffersAnotherSeatsMovesInTheContest(t *testing.T) {
	looked := 0
	offeredSomeone := false
	walkContest(t, func(label string, data tableplay.SittingData, steps []tableplay.Step) {
		looked++
		for i, st := range steps {
			assert.Empty(t, st.View.Offered, "%s: step %d (%s) carries no offers", label, i, st.Kind)
		}
		whole, err := tableplay.ViewOf(data, allKinds)
		require.NoError(t, err)
		assert.Empty(t, whole.Offered, "%s: the author's view is no seat's", label)
		for _, viewer := range []string{"alice", "bram", "guard-a", "guard-b", "stranger", ""} {
			for _, m := range handMoves(offeredOf(t, data, viewer)) {
				if m.Name == "sit" { // the table's own, offered to a member who is not seated
					assert.Equal(t, "stranger", viewer, label)
					continue
				}
				offeredSomeone = true
				require.NotNil(t, whole.Hand, label)
				assert.Equal(t, viewer, whole.Hand.Active, "%s: %q is offered %q, a move only the seat on the go has", label, viewer, m.Name)
				assert.Equal(t, contestMove, m.Name, label)
			}
		}
	})
	require.Greater(t, looked, 3, "the walk looked at several points")
	require.True(t, offeredSomeone, "and at some a seat was offered the move, so the checks above looked at something")
}

func TestWhatTheContestOffersPlayAccepts(t *testing.T) {
	tried, taken := 0, 0
	walkContest(t, func(label string, data tableplay.SittingData, _ []tableplay.Step) {
		whole, err := tableplay.ViewOf(data, allKinds)
		require.NoError(t, err)
		if whole.Hand == nil {
			return
		}
		for _, member := range []string{"alice", "bram"} {
			offered := false
			for _, m := range offeredOf(t, data, member) {
				offered = offered || (m.Name == contestMove && m.Sends == "play")
			}
			for _, move := range []string{contestMove, "no-such-move"} {
				tried++
				// a fresh request each: a refused Play leaves nothing behind.
				_, err := tableplay.Play(ctx(), &tableplay.PlayInput{
					Data: data, Member: member, Move: move, Host: tableplay.HostOf(newSaveChecker(t, map[string][]int{"alice": {99}, "bram": {99}, "guard-a": {99}, "guard-b": {99}}), openDoor(), nil),
				})
				if offered && move == contestMove {
					require.NoError(t, err, "%s: %s is offered %q and Play takes it", label, member, move)
					taken++
					continue
				}
				require.ErrorIs(t, err, tableplay.ErrNotOffered, "%s: %s is not offered %q and Play refuses it", label, member, move)
			}
		}
	})
	require.Positive(t, taken, "some offers were taken, so the accepted side was looked at")
	require.Greater(t, tried, taken, "and some tries were refused")
}
