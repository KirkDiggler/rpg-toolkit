// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestAnAuthoredGameIsPlayedInPlaceOfTheDice(t *testing.T) {
	// the table carries the dice settings too: the authored game wins.
	settings := contestSettings()
	settings.Game.Rules = rulesCopy(ladysFavor)
	out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err)
	data := out.Data
	sat, err := tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: data, Member: "alice"})
	require.NoError(t, err)
	data = sat.Data
	data.Button = "alice"

	door := doorFor(data, map[string]int{"alice": 100})
	roller := newRoller(t) // no die is rolled: a contest has no pieces
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "alice", Roller: roller, Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)
	roller.assertDone()
	assert.Equal(t, []tableplay.WalletChange{{Member: "alice", Delta: -20}}, door.with(dealt.Wallets))

	// positive first: a hand is open, with the pot the authored stake step filled.
	view, err := tableplay.ViewOf(dealt.Data, allKinds)
	require.NoError(t, err, "a sitting dealt on an authored game loads again")
	require.NotNil(t, view.Hand)
	assert.Equal(t, 60, view.Hand.Pot)
	assert.Equal(t, "alice", view.Hand.Active)
	require.Len(t, view.Hand.Seats, 3)
	for _, seat := range view.Hand.Seats {
		assert.Empty(t, seat.Rolled, "%s holds no dice: the dice settings were not played", seat.Member)
		assert.Empty(t, seat.Kept, seat.Member)
	}
	require.NotNil(t, view.Game.Authored, "the view carries the game being played")
	assert.Equal(t, "drinking-contest", view.Game.Authored.Play.ID)
}

func TestAnAuthoredGameThatFailsItsCheckIsRefusedByName(t *testing.T) {
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: contestSettings(), Host: anyHost})
	require.NoError(t, err, "positive first: the contest as written is accepted")

	bad := contestSettings()
	bad.Game.Authored.Play.Moves[0].OutBelow = "no-such-score"
	_, err = tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: bad, Host: anyHost})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	require.ErrorIs(t, err, game.ErrBadDefinition, "the game's own refusal stays reachable")
	assert.Contains(t, err.Error(), "no-such-score", "it names the score")
	assert.Contains(t, err.Error(), contestMove, "and the move")
	assert.Contains(t, err.Error(), "drinking-contest", "and the game")
}

func TestAnAuthoredGameWithCheatsIsRefusedByName(t *testing.T) {
	bad := contestSettings()
	bad.Game.Cheats = []tableplay.Cheat{{Name: "Palm", Kind: "turn"}}
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: bad, Host: anyHost})
	require.ErrorIs(t, err, tableplay.ErrBadSettings)
	assert.Contains(t, err.Error(), "cheat", "a cheat turns a die, and an authored game's cheats are its own moves")
}

func TestAnAuthoredSittingSavesAndLoadsAsItWasWritten(t *testing.T) {
	data := contestAlice(t)
	door := doorFor(data, map[string]int{"alice": 100})
	dealt, err := tableplay.Deal(ctx(), &tableplay.DealInput{Data: data, Member: "alice", Roller: newRoller(t), Host: tableplay.HostOf(nil, door, nil)})
	require.NoError(t, err)

	raw, err := json.Marshal(dealt.Data)
	require.NoError(t, err)
	var back tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &back))
	again, err := json.Marshal(back)
	require.NoError(t, err)
	assert.JSONEq(t, string(raw), string(again), "the saved shape round-trips")
	want, err := tableplay.ViewOf(dealt.Data, allKinds)
	require.NoError(t, err)
	got, err := tableplay.ViewOf(back, allKinds)
	require.NoError(t, err)
	assert.Equal(t, want, got, "a loaded sitting reads as the one saved")
}

func TestASittingWithNoAuthoredGameSavesNoAuthoredKey(t *testing.T) {
	// the field of the older shape: omitted when empty, so every saved table
	// from before it loads and saves unchanged.
	data := newTable(t, messHall(), "ana")
	assert.NotContains(t, marshal(t, data), `"authored"`)
	assert.True(t, strings.Contains(marshal(t, contestAlice(t)), `"authored"`), "positive: an authored game is written")
}

func TestTheSittingDoesNotShareItsAuthoredGameWithItsSource(t *testing.T) {
	settings := contestSettings()
	data := func() tableplay.SittingData {
		out, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
		require.NoError(t, err)
		return out.Data
	}()
	before := marshal(t, data)

	// every slice and map the author's value holds is copied: change each, and
	// the sitting is as it was.
	settings.Game.Authored.Play.Steps[1].Steps[0].Moves[0] = "tampered"
	settings.Game.Authored.Play.Steps[1].Until[0].N = 9
	settings.Game.Authored.Play.Moves[0].Name = "tampered"
	settings.Game.Authored.Play.Scores[1].Start = 99
	assert.Equal(t, before, marshal(t, data), "the sitting holds a copy of the authored game")

	// and a view hands out a copy of it too.
	view, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	view.Game.Authored.Play.Moves[0].Name = "tampered"
	view.Game.Authored.Play.Steps[1].Steps[0].Moves[0] = "tampered"
	view.Game.Authored.Play.Scores[0].Name = "tampered"
	assert.Equal(t, before, marshal(t, data), "a view shares nothing with the sitting")
	again, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	assert.Equal(t, contestMove, again.Game.Authored.Play.Moves[0].Name)
}
