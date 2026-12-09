// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func newTable(t *testing.T, def game.Definition) *game.Game {
	t.Helper()
	g, err := game.NewTable(&game.NewTableInput{Definition: def})
	require.NoError(t, err)
	return g
}

func TestAGameWithNoHandWaitsOnTheFirstHand(t *testing.T) {
	g := newTable(t, seatDef())
	require.Equal(t, game.Wait{Kind: game.WaitHand}, next(t, g))
	d := g.ToData()
	require.Zero(t, d.Hand, "no hand has begun")
	require.Empty(t, d.Players)
	require.Empty(t, d.Seated)
	require.Equal(t, 0, score(t, g, "pot", ""), "a shared score is at its start")

	_, err := apply(g, ana, "roll")
	require.ErrorIs(t, err, game.ErrNotNow)
	_, err = g.Offered(&game.OfferedInput{Player: ana, Active: ana, Counts: empty})
	require.ErrorIs(t, err, game.ErrNotInGame)
	_, err = g.EndHand(&game.EndHandInput{})
	require.ErrorIs(t, err, game.ErrNotNow, "there is no hand to end")
	_, err = g.Score(&game.ScoreInput{Name: "mark", Player: ana})
	require.ErrorIs(t, err, game.ErrNotInGame, "nobody has sat")

	_, err = seat(g, ana)
	require.NoError(t, err, "a player can be seated before the first hand")
	require.Equal(t, 2, score(t, g, "mark", ana))
}

func TestNewTableRefusesWhatNewRefuses(t *testing.T) {
	_, err := game.NewTable(nil)
	require.ErrorIs(t, err, game.ErrNilInput)
	_, err = game.NewTable(&game.NewTableInput{Definition: game.Definition{Steps: []game.Step{{Word: "loop"}}}})
	require.ErrorIs(t, err, game.ErrUnknownWord, "NewTable runs Check")
	_, err = game.NewTable(&game.NewTableInput{Definition: seatDef()})
	require.NoError(t, err, "positive first")
}

func TestTheTableKeepsItsOwnCopyOfTheDefinition(t *testing.T) {
	def := seatDef()
	g := newTable(t, def)
	def.Scores[len(def.Scores)-1].Start = 99 // a shared Scores slice would change a seated player's start
	def.Steps[1].Moves[0] = "changed"
	_, err := seat(g, ana)
	require.NoError(t, err)
	require.Equal(t, 2, score(t, g, "mark", ana))
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	payAll(t, g)
	require.Contains(t, offered(t, g, ana, empty), "roll", "the steps are the ones it was built with")
}

func TestNextHandStartsTheFirstHand(t *testing.T) {
	g := newTable(t, seatDef())
	_, err := seat(g, cy)
	require.NoError(t, err)
	_, err = g.Add(&game.AddInput{Score: "mark", Player: cy, Amount: 4})
	require.NoError(t, err)

	out, err := g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, bo}})
	require.NoError(t, err)
	require.Equal(t, game.Milestone{Kind: game.HandStarted, Amount: 1}, out.Milestones[0], "no hand ended before the first")
	for _, m := range out.Milestones {
		require.NotEqual(t, game.HandEnded, m.Kind)
	}
	require.Equal(t, game.WaitPay, out.Next.Kind)
	require.Equal(t, []core.EntityID{ana, bo}, out.Next.Players)
	d := g.ToData()
	require.Equal(t, 1, d.Hand)
	require.Equal(t, []core.EntityID{cy, ana, bo}, d.Seated, "cy was seated before the hand, ana and bo by it")
	require.Equal(t, 6, score(t, g, "mark", cy), "what was done to cy's score before the hand is kept")
	require.Equal(t, 2, score(t, g, "mark", ana))
	require.Equal(t, 3, score(t, g, "palm-uses", bo))

	payAll(t, g)
	_, err = g.NextHand(&game.NextHandInput{Players: []core.EntityID{ana}})
	require.ErrorIs(t, err, game.ErrNotNow, "the first hand is open")
}

func TestATableRoundTrips(t *testing.T) {
	g := newTable(t, seatDef())
	_, err := seat(g, cy)
	require.NoError(t, err)

	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"players"`, "an empty players list is omitted")
	require.Contains(t, string(raw), `"hand":0`)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	back, err := game.Load(data, seatDef())
	require.NoError(t, err)
	require.Equal(t, g.ToData(), back.ToData())
	require.Equal(t, game.WaitHand, next(t, back).Kind)
	_, err = back.NextHand(&game.NextHandInput{Players: []core.EntityID{ana, cy}})
	require.NoError(t, err)
	require.Equal(t, 1, back.ToData().Hand)

	nobody := newTable(t, seatDef()).ToData()
	raw, err = json.Marshal(nobody)
	require.NoError(t, err)
	var none game.GameData
	require.NoError(t, json.Unmarshal(raw, &none))
	_, err = game.Load(none, seatDef())
	require.NoError(t, err, "a table nobody sat at round-trips")
}

func TestASaveIsNeverMistakenForATableOrBack(t *testing.T) {
	hand := func() game.GameData { return newGame(t, seatDef(), ana, bo).ToData() }
	table := func() game.GameData {
		g := newTable(t, seatDef())
		_, err := seat(g, ana)
		require.NoError(t, err)
		return g.ToData()
	}
	_, err := game.Load(hand(), seatDef())
	require.NoError(t, err, "positive first: a game saved with a hand loads")
	_, err = game.Load(table(), seatDef())
	require.NoError(t, err, "positive first: a table loads")

	d := hand()
	d.Hand = 0
	_, err = game.Load(d, seatDef())
	require.ErrorIs(t, err, game.ErrInvalidData, "a hand's players with no hand begun")
	d = hand()
	d.Hand, d.Players, d.Folded, d.Over = 0, nil, nil, nil
	_, err = game.Load(d, seatDef())
	require.ErrorIs(t, err, game.ErrInvalidData, "no hand begun, and the game stands in a step")
	d = table()
	d.Hand = 1
	_, err = game.Load(d, seatDef())
	require.ErrorIs(t, err, game.ErrInvalidData, "a begun hand with nobody playing")
	d = table()
	d.Folded = []core.EntityID{ana}
	_, err = game.Load(d, seatDef())
	require.ErrorIs(t, err, game.ErrInvalidData, "a table has nobody to have folded")
	d = table()
	d.Reporting, d.ReportingMove = ana, "palm"
	_, err = game.Load(d, seatDef())
	require.ErrorIs(t, err, game.ErrInvalidData, "a table waits on no counts")
}
