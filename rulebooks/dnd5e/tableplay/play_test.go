// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func TestAPlayerDrinksByPlay(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	out, checker, err := drinkBy(t, data, "alice", 14)
	require.NoError(t, err)

	assert.Equal(t, []tableplay.SaveAsk{{Member: "alice", Ability: "constitution"}}, checker.asks,
		"the ask `save:constitution` was rolled as alice's constitution save")
	require.Len(t, out.Steps, 2, "steps: %v", kinds(out.Steps))
	assert.Equal(t, tableplay.StepSaved, out.Steps[0].Kind)
	assert.Equal(t, "alice", out.Steps[0].Seat)
	assert.Equal(t, contestMove, out.Steps[0].Move)
	assert.Equal(t, 14, out.Steps[0].Total, "the save's result is in the story")
	assert.Empty(t, out.Steps[0].Roll, "the public step carries the total and no working")
	assert.Equal(t, tableplay.StepTurn, out.Steps[1].Kind)
	assert.Equal(t, "bram", out.Steps[1].Seat, "the go passes to the next seat")
	assert.Nil(t, out.Wallets)

	view, err := tableplay.ViewOf(out.Data)
	require.NoError(t, err)
	assert.Equal(t, "bram", view.Hand.Active)
	assert.Len(t, view.Hand.Seats, 2, "a passed save keeps its seat in the hand")
}

func TestPlayRefusesAMoveNotOffered(t *testing.T) {
	fresh := func(t *testing.T) tableplay.SittingData {
		data, _ := contestPlayers(t, nil)
		_, _, err := drinkBy(t, data, "alice", 20)
		require.NoError(t, err, "positive first: the seat to act drinks")
		return data
	}
	for _, c := range []struct{ name, member, move string }{
		{"a seat whose go it is not", "bram", contestMove},
		{"a move the game does not have", "alice", "pour-it-away"},
	} {
		t.Run(c.name, func(t *testing.T) {
			data := fresh(t) // a fresh request: nothing an earlier refusal left
			before := marshal(t, data)
			checker := newSaveChecker(t, map[string][]int{c.member: {20}})
			out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
				Data: data, Member: c.member, Move: c.move, Checker: checker, Door: openDoor(),
			})
			require.ErrorIs(t, err, tableplay.ErrNotOffered)
			assert.Contains(t, err.Error(), c.move, "the reason names the move")
			assert.Nil(t, out)
			assert.Empty(t, checker.asks, "nothing was rolled")
			assert.Equal(t, before, marshal(t, data), "the caller's data is unchanged")
		})
	}
}

func TestPlayRefusesAMoveWithoutAHand(t *testing.T) {
	data := contestAlice(t) // seated, no hand dealt
	_, _, err := drinkBy(t, data, "alice", 20)
	require.ErrorIs(t, err, tableplay.ErrNoHand)
}

func TestPlayRefusesAGuardSeat(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	_, _, err := drinkBy(t, data, "guard-a", 20)
	require.ErrorIs(t, err, tableplay.ErrGuardSeat)
}

func TestPlayRefusesNilInputs(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	cases := map[string]*tableplay.PlayInput{
		"no input":   nil,
		"no member":  {Data: data, Move: contestMove, Checker: newSaveChecker(t, nil), Door: openDoor()},
		"no move":    {Data: data, Member: "alice", Checker: newSaveChecker(t, nil), Door: openDoor()},
		"no door":    {Data: data, Member: "alice", Move: contestMove, Checker: newSaveChecker(t, nil)},
		"no checker": {Data: data, Member: "alice", Move: contestMove, Door: openDoor()},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := tableplay.Play(ctx(), in)
			require.ErrorIs(t, err, tableplay.ErrNilInput)
			assert.Nil(t, out)
		})
	}
}

// pieceGame is an authored game that does keep pieces: one die a seat tosses
// into `kept`. Every name and number is a placeholder of ours.
func pieceGame() *tableplay.GameRules {
	r := contestRules()
	r.Pieces.Sources = []pieces.Source{{ID: "die", Kind: pieces.KindDie, Faces: []pieces.Face{{Name: "1", Value: 1}, {Name: "2", Value: 2}}}}
	r.Pieces.Places = []pieces.Place{{ID: "cold", Seen: pieces.SeenEveryone, CountOnly: true}, {ID: "kept", Seen: pieces.SeenEveryone}}
	r.Pieces.Start = []pieces.Holding{{Source: "die", Count: 1, Place: "cold"}}
	r.Play.Steps = []game.Step{
		{Word: game.StepOpen, Cost: "stake", Into: contestPot},
		{Word: game.StepTurns, Moves: []string{"toss"}, Done: []game.Test{{Kind: game.TestHolds, Count: "kept", N: 1}}},
		{Word: game.StepSettle, From: contestPot},
	}
	r.Play.Moves = []game.Move{{Name: "toss", OnTurn: true, When: []game.Test{{Kind: game.TestNotEmpty, Count: "cold"}}}}
	r.Play.Scores = []game.Score{{Name: contestPot}}
	r.Verbs = []handplay.MoveVerbs{{Move: "toss", Verb: handplay.VerbMove, From: []string{"cold"}, To: "kept"}}
	r.Kept = "kept"
	return r
}

func TestAnAuthoredGameWithPiecesIsRefusedAtBuildByTheMove(t *testing.T) {
	settings := contestSettings()
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	require.NoError(t, err, "positive first: the contest is accepted")

	settings.Game.Authored = pieceGame()
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"toss"`, "the move is named")
	assert.Contains(t, err.Error(), "piece", "and why")
}

func TestAnAuthoredMoveWithAnAskThatIsNotASaveIsRefusedAtBuildByTheMove(t *testing.T) {
	settings := contestSettings()
	settings.Game.Authored.Play.Moves[0].Ask = &game.Request{Kind: "perception"}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), `"`+contestMove+`"`, "the move is named")
	assert.Contains(t, err.Error(), "perception", "and its ask")
}

// the dice table's own moves are never Play's: roll moves pieces, watch asks a skill.
func TestPlayRefusesTheDiceTablesMovesByTheirReason(t *testing.T) {
	data, _ := dealtAna(t)
	view, err := tableplay.ViewFor(data, "ana")
	require.NoError(t, err)
	var offered []string
	for _, m := range view.Offered {
		offered = append(offered, m.Name)
	}
	require.Contains(t, offered, "roll", "positive first: the dice table offers ana the move")

	for move, why := range map[string]string{"roll": "piece", "watch": "perception"} {
		out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
			Data: data, Member: "ana", Move: move, Checker: newChecker(t), Door: openDoor(),
		})
		require.ErrorIs(t, err, tableplay.ErrNotPlayable, move)
		assert.Contains(t, err.Error(), why, move)
		assert.Nil(t, out)
	}
}

func TestADrinkIsAConstitutionSaveAgainstTheGamesDC(t *testing.T) {
	folded := func(out *tableplay.PlayOutput) bool {
		for _, st := range out.Steps {
			if st.Kind == tableplay.StepFolded {
				return true
			}
		}
		return false
	}
	// the bar is the game's own score, read at the answer: at the bar passes,
	// below it does not, whatever the bar is. (placeholders: 12 and 15)
	for _, c := range []struct {
		name  string
		bar   int
		total int
		out   bool
	}{
		{"at the bar", contestBarAt, contestBarAt, false},
		{"one below the bar", contestBarAt, contestBarAt - 1, true},
		{"a higher bar the same total does not clear", 15, contestBarAt, true},
		{"a lower bar the same total clears", 8, contestBarAt - 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			data, _ := contestPlayers(t, func(s *tableplay.Settings) { s.Game.Authored.Play.Scores[1].Start = c.bar })
			out, checker, err := drinkBy(t, data, "alice", c.total)
			require.NoError(t, err)
			require.Len(t, checker.asks, 1)
			assert.Equal(t, "constitution", checker.asks[0].Ability)
			assert.Equal(t, c.out, folded(out))
		})
	}
}

func TestTheBarRisesEachRound(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	// round one at 12: both pass with exactly 12.
	one, _, err := drinkBy(t, data, "alice", contestBarAt)
	require.NoError(t, err)
	two, _, err := drinkBy(t, one.Data, "bram", contestBarAt)
	require.NoError(t, err)

	// round two at 13: 12 now fails.
	out, _, err := drinkBy(t, two.Data, "alice", contestBarAt)
	require.NoError(t, err)
	var seats []string
	for _, st := range out.Steps {
		if st.Kind == tableplay.StepFolded {
			seats = append(seats, st.Seat)
		}
	}
	assert.Equal(t, []string{"alice"}, seats, "the bar the game raised is the bar the save met")
}

func TestAFailedSavePutsTheDrinkerOut(t *testing.T) {
	data, _ := contestPlayers(t, nil)
	// positive first: a drink that passes leaves the drinker in.
	passed, _, err := drinkBy(t, data, "alice", 14)
	require.NoError(t, err)
	assert.NotContains(t, kinds(passed.Steps), tableplay.StepFolded)

	out, _, err := drinkBy(t, passed.Data, "bram", contestBarAt-3)
	require.NoError(t, err)
	assert.Equal(t, []tableplay.StepKind{
		tableplay.StepSaved, tableplay.StepFolded, tableplay.StepPaid, tableplay.StepSettled, tableplay.StepButton,
	}, kinds(out.Steps), "bram is out, alice is the last one in and takes the pot")
	assert.Equal(t, "bram", out.Steps[1].Seat)
	assert.Equal(t, []tableplay.WalletChange{{Member: "alice", Delta: 40}}, out.Wallets, "the stakes stay in the pot")

	view, err := tableplay.ViewOf(out.Data)
	require.NoError(t, err)
	assert.Nil(t, view.Hand, "the hand is settled")
	require.NotNil(t, view.Last)
	assert.Equal(t, []string{"alice"}, view.Last.Winners)
}
