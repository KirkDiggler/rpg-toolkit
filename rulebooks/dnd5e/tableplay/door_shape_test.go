// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// THE VIEW CARRIES THE GAME'S DICE (rpg-project#1682): `View.Facts`, a GameFacts, is
// what the wire reads (dice, sides, keep floor, face values, which end wins), filled
// once from the table's rules so nothing downstream derives it.
func TestTheViewCarriesTheDiceOfTheWrittenGame(t *testing.T) {
	for name, tc := range map[string]struct {
		numbers tableplay.DiceNumbers
		want    tableplay.GameFacts
	}{
		"Lady's Favor": {ladysFavor, tableplay.GameFacts{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, LowWins: true}},
		"a varied game": {tableplay.DiceNumbers{Dice: 3, Sides: 4, KeepAtLeast: 2, FaceScores: []int{5, 0, 9, 1}},
			tableplay.GameFacts{Dice: 3, Sides: 4, KeepAtLeast: 2, FaceScores: []int{5, 0, 9, 1}}},
	} {
		t.Run(name, func(t *testing.T) {
			settings := messHall()
			settings.Game = tableplay.WrittenDice(tc.numbers, ladysSlots[:tc.numbers.Dice], 0, tableplay.PalmSpec{Name: "Palm", Uses: 2})
			data := newTable(t, settings, "ana")
			for _, view := range []func() (tableplay.View, error){
				func() (tableplay.View, error) { return tableplay.ViewOf(data, allKinds) },
				func() (tableplay.View, error) { return tableplay.ViewFor(data, "ana", allKinds) },
				func() (tableplay.View, error) { return tableplay.ViewFor(data, "", allKinds) },
			} {
				v, err := view()
				require.NoError(t, err)
				require.NotNil(t, v.Facts, "positive first: a game of pieces has facts")
				require.Equal(t, tc.want, *v.Facts)
			}

			// WIDENING: the facts are the game's public rules and nothing a seat may not
			// see: no use left, no count the table keeps.
			v, err := tableplay.ViewOf(data, allKinds)
			require.NoError(t, err)
			raw, err := json.Marshal(v.Facts)
			require.NoError(t, err)
			var keys map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(raw, &keys))
			for key := range keys {
				require.Contains(t, []string{"dice", "sides", "keep_at_least", "face_scores", "low_wins"}, key)
			}
		})
	}
}

func TestAGameWithNoPiecesHasNoFacts(t *testing.T) {
	data := newTable(t, contestSettings(), "ana")
	v, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err)
	require.Nil(t, v.Facts)
	require.Contains(t, marshal(t, v.Game), `"authored"`, "positive first: the game is read, and has no dice")
}

// misshapen is the game with its written form changed in one way the table's cup code
// cannot play as written, as a caller (or a save) can hand it past WrittenGame.
func misshapen(g tableplay.Game, change func(*tableplay.GameRules)) tableplay.Game {
	rules := g.Authored.Clone()
	change(&rules)
	g.Authored = &rules

	return g
}

var cupMisshapes = map[string]struct {
	change func(*tableplay.GameRules)
	reason string
}{
	"a roll into showing": {func(r *tableplay.GameRules) {
		for i := range r.Verbs {
			if r.Verbs[i].Move == "roll" {
				r.Verbs[i].To = "showing"
			}
		}
	}, `the move "roll" is played as`},
	"a watch that may be pressed again": {func(r *tableplay.GameRules) {
		for i := range r.Play.Moves {
			if r.Play.Moves[i].Name == "watch" {
				r.Play.Moves[i].OncePerHand = false
			}
		}
	}, `the move "watch" is made once a hand`},
	"a keep off the go": {func(r *tableplay.GameRules) {
		for i := range r.Play.Moves {
			if r.Play.Moves[i].Name == "keep" {
				r.Play.Moves[i].OnTurn = false
			}
		}
	}, `the move "keep" is made on the seat's own go`},
	"dice dealt that a go does not keep": {func(r *tableplay.GameRules) { r.Pieces.Start[0].Count = 6 },
		`deals 6 pieces and a go is done when kept holds 5`},
}

// A GAME OF PIECES IS HELD TO THE CUP'S SHAPE AT EVERY DOOR, not only where a written
// game is built: handed straight to NewSitting it is refused, by the move.
func TestAMisshapenGameOfPiecesIsRefusedAtNewSittingByItsReason(t *testing.T) {
	settings := messHall()
	_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err, "positive first: the page's game is taken")
	for name, tc := range cupMisshapes {
		t.Run(name, func(t *testing.T) {
			bad := settings
			bad.Game = misshapen(settings.Game, tc.change)
			_, err := tableplay.NewSitting(ctx(), &tableplay.NewSittingInput{Settings: bad, Host: anyHost})
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			require.ErrorContains(t, err, tc.reason)
		})
	}
}

// ... and a save holding one is refused at load, by the same words, whatever reads it.
func TestAMisshapenGameOfPiecesInASaveIsRefusedAtLoadByItsReason(t *testing.T) {
	data, _ := dealtAna(t)
	_, err := tableplay.ViewOf(data, allKinds)
	require.NoError(t, err, "positive first: the sitting as saved loads")
	for name, tc := range cupMisshapes {
		t.Run(name, func(t *testing.T) {
			bad := data
			bad.Settings.Game = misshapen(data.Settings.Game, tc.change)
			_, err := tableplay.ViewOf(bad, allKinds)
			require.ErrorIs(t, err, tableplay.ErrBadSettings)
			require.ErrorContains(t, err, tc.reason)
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: bad, Member: "zed"})
			require.ErrorContains(t, err, tc.reason, "a verb refuses it too")
		})
	}
}

// THE SAVES OF EARLIER TAGS STILL LOAD: a written Lady's Favor saved by v0.298.1 (its
// game still holding `rules` and `cup: true`, which are read no more) and the built-in
// contest saved by the same tag (a game of the contest's own steps, no pieces).
func TestSavesMadeByEarlierTagsStillLoad(t *testing.T) {
	for _, file := range []string{"testdata/saved-ladys-favor-v0.298.1-cup-true.json", "testdata/saved-contest-builtin-v0.298.1.json"} {
		t.Run(file, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			require.NoError(t, err)
			require.Contains(t, string(raw), `"rules"`, "positive first: it is a real older save, in the older game shape")
			var old tableplay.SittingData
			require.NoError(t, json.Unmarshal(raw, &old))
			require.NotNil(t, old.Settings.Game.Authored)
			view, err := tableplay.ViewOf(old, anyHost)
			require.NoError(t, err)
			require.NotNil(t, view.Hand, "its hand is open")
			_, err = tableplay.Sit(ctx(), &tableplay.SitInput{Host: tableplay.HostOf(nil, openDoor(), nil), Data: old, Member: "zed"})
			require.NoError(t, err)
		})
	}
}
