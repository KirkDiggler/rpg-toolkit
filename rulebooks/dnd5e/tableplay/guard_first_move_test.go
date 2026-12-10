// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// gulpMove is a second on-turn save move (placeholder word) that asks a wisdom
// save (placeholder), so which move a guard made shows in the ability asked.
const gulpMove = "gulp"

// twoMovesListed gives the round two on-turn moves, in the order given. Both ask
// a save; drink asks constitution, gulp asks wisdom (placeholders).
func twoMovesListed(order ...string) func(*tableplay.Settings) {
	return func(s *tableplay.Settings) {
		r := s.Game.Authored
		r.Play.Steps[1].Steps[0].Moves = order
		r.Play.Moves = append(r.Play.Moves, game.Move{
			Name: gulpMove, OnTurn: true, OutBelow: contestBar,
			Ask: &game.Request{Kind: tableplay.KindSavingThrow, Body: []byte(`{"ability":"wisdom"}`)},
		})
	}
}

func guardMoves(out *tableplay.DealOutput) []string {
	var moves []string
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepSaved {
			moves = append(moves, st.Move)
		}
	}
	return moves
}

func TestAGuardOfferedTwoMovesMakesTheFirstTheGameLists(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", twoMovesListed(contestMove, gulpMove)),
		map[string][]int{"guard-a": {14}, "guard-b": {14}})
	out, err := d.deal(t)
	require.NoError(t, err)

	require.NotEmpty(t, guardMoves(out), "positive first: the guards made moves")
	assert.Equal(t, []string{contestMove, contestMove}, guardMoves(out))
	assert.Equal(t, []tableplay.SaveAsk{
		{Member: "guard-a", Ability: "constitution"}, {Member: "guard-b", Ability: "constitution"},
	}, d.checker.asks)
}

func TestListedTheOtherWayRoundHeMakesTheOther(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", twoMovesListed(gulpMove, contestMove)),
		map[string][]int{"guard-a": {14}, "guard-b": {14}})
	out, err := d.deal(t)
	require.NoError(t, err)

	assert.Equal(t, []string{gulpMove, gulpMove}, guardMoves(out), "the order is the rule, not the name")
	assert.Equal(t, []tableplay.SaveAsk{
		{Member: "guard-a", Ability: "wisdom"}, {Member: "guard-b", Ability: "wisdom"},
	}, d.checker.asks)
}

// a guard's pick asks the host's "would you?" for the move's effect as a player's
// play does: when the host would refuse the first move's change, he makes the
// second instead of folding (the review of S23c).
func TestAGuardWhoseFirstMovesChangeWouldBeRefusedMakesTheSecond(t *testing.T) {
	deal := func(refuse bool) (*tableplay.DealOutput, *guardDeal) {
		d := newGuardDeal(t, guardTable(t, "guard-a", twoMovesListed(contestMove, gulpMove)),
			map[string][]int{"guard-a": {14}, "guard-b": {14}})
		host := newRecordingHost(tableplay.HostOf(d.checker, openDoor(), d.statuses))
		if refuse {
			// drink's failing gives a status (the fixture); gulp's gives none.
			host.wouldRefuse = map[string]string{tableplay.KindGiveStatus: "immune (placeholder)"}
		}
		out, err := tableplay.Deal(ctx(), &tableplay.DealInput{
			Data: d.data, Member: "alice", Roller: newRoller(t), Host: host, Teller: d.teller,
		})
		require.NoError(t, err)
		return out, d
	}

	out, d := deal(false)
	assert.Equal(t, []string{contestMove, contestMove}, guardMoves(out), "positive first: with nothing refused he makes the first")
	assert.Equal(t, "constitution", d.checker.asks[0].Ability)

	out, d = deal(true)
	assert.Equal(t, []string{gulpMove, gulpMove}, guardMoves(out), "the first's change would be refused: he makes the second")
	assert.Equal(t, []tableplay.SaveAsk{
		{Member: "guard-a", Ability: "wisdom"}, {Member: "guard-b", Ability: "wisdom"},
	}, d.checker.asks, "and nothing was rolled for the refused first")
	for _, st := range out.Steps {
		assert.NotEqual(t, tableplay.StepFolded, st.Kind, "nobody is folded")
	}
}
