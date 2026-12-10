// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

// NOTHING AN AUTHOR WRITES IS SILENTLY IGNORED (rpg-project#1705): a written word
// the table does not read is refused at build, by the move, saying what the table
// plays today. Each case is the page's game with ONE word added, built first
// without it (the positive neighbour), then with it.

// withWords is the page's game with each replacement applied in turn.
func withWords(t *testing.T, source string, pairs ...string) string {
	t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		source = changedGame(t, source, pairs[i], pairs[i+1])
	}

	return source
}

const (
	rollDoes  = `"does": {"roll": "unrolled", "into": "cup"}`
	showDoes  = `"does": {"reveal": "cup", "into": "showing"}`
	keepDoes  = `"does": {"move": "showing", "into": "kept", "rest": "unrolled", "atLeast": 1}`
	watchLine = `"asks": {"skill": "perception"}, "sets": "watch"}`
	palmOpen  = `"palm": {"when"`
)

func TestAWrittenWordTheTableIgnoresIsRefusedByNameAndWhatToWrite(t *testing.T) {
	_, err := build(t, "ladys-favor", writtenLadysFavor)
	require.NoError(t, err, "positive first: the page's Lady's Favor builds")
	_, err = build(t, "drinking-contest", writtenContest)
	require.NoError(t, err, "positive first: the page's contest builds")

	cases := []struct {
		name, source string
		pairs        []string
		reason       string
	}{
		// a game of pieces
		{"a skill-check move that moves no piece", writtenLadysFavor,
			[]string{`"watch", "palm"]`, `"watch", "palm", "peek"]`, `"moves": {`, `"moves": {"peek": {"asks": {"skill": "insight"}}, `},
			`the move "peek" asks a roll and moves no piece`},
		{"pays on a roll", writtenLadysFavor, []string{rollDoes, rollDoes + `, "pays": {"palm-uses": 1}`}, `the move "roll" writes pays`},
		{"pays on a show", writtenLadysFavor, []string{showDoes, showDoes + `, "pays": {"palm-uses": 1}`}, `the move "show" writes pays`},
		{"pays on a keep", writtenLadysFavor, []string{keepDoes, keepDoes + `, "pays": {"palm-uses": 1}`}, `the move "keep" writes pays`},
		{"pays on the watch", writtenLadysFavor, []string{watchLine, `"asks": {"skill": "perception"}, "sets": "watch", "pays": {"palm-uses": 1}}`}, `the move "watch" writes pays`},
		{"asks on a roll", writtenLadysFavor, []string{rollDoes, rollDoes + `, "asks": {"skill": "athletics"}`}, `the move "roll" writes asks`},
		{"asks on a show", writtenLadysFavor, []string{showDoes, showDoes + `, "asks": {"skill": "athletics"}`}, `the move "show" writes asks`},
		{"asks on a keep", writtenLadysFavor, []string{keepDoes, keepDoes + `, "asks": {"skill": "athletics"}`}, `the move "keep" writes asks`},
		{"oncePerHand on a roll", writtenLadysFavor, []string{`"roll": {"onYourTurn": true,`, `"roll": {"onYourTurn": true, "oncePerHand": true,`}, `the move "roll" writes oncePerHand`},
		{"oncePerHand on a show", writtenLadysFavor, []string{`"show": {"onYourTurn": true,`, `"show": {"onYourTurn": true, "oncePerHand": true,`}, `the move "show" writes oncePerHand`},
		{"sets on a roll", writtenLadysFavor, []string{`"roll": {"onYourTurn": true,`, `"roll": {"onYourTurn": true, "sets": "pot",`}, `the move "roll" writes sets`},
		{"sets on a show", writtenLadysFavor, []string{`"show": {"onYourTurn": true,`, `"show": {"onYourTurn": true, "sets": "pot",`}, `the move "show" writes sets`},
		{"sets on a keep", writtenLadysFavor, []string{`"keep": {"onYourTurn": true,`, `"keep": {"onYourTurn": true, "sets": "pot",`}, `the move "keep" writes sets`},
		{"a condition on the watch", writtenLadysFavor, []string{`"watch": {"oncePerHand"`, `"watch": {"when": [{"score": "pot", "reaches": 999}], "oncePerHand"`}, `the move "watch" writes when`},
		{"onYourTurn on the watch", writtenLadysFavor, []string{`"watch": {"oncePerHand"`, `"watch": {"onYourTurn": true, "oncePerHand"`}, `the move "watch" writes onYourTurn`},
		{"a verb on the watch", writtenLadysFavor, []string{`"watch": {"oncePerHand"`, `"watch": {"does": {"turn": "cup", "pick": "any"}, "oncePerHand"`}, `the move "watch" writes does`},
		{"a winner with no place to sum", writtenLadysFavor, []string{`, "of": "kept"`, ``}, `writes no ` + "`of`"},
		{"oncePerHand on a keep", writtenLadysFavor, []string{`"keep": {"onYourTurn": true,`, `"keep": {"onYourTurn": true, "oncePerHand": true,`}, `the move "keep" writes oncePerHand`},
		{"oncePerHand on a face-turning move", writtenLadysFavor, []string{palmOpen, `"palm": {"oncePerHand": true, "when"`}, `the face-turning move "palm" writes oncePerHand`},
		{"outBelow on a face-turning move", writtenLadysFavor, []string{palmOpen, `"palm": {"outBelow": "pot", "when"`}, `the face-turning move "palm" writes outBelow`},
		{"outBelow on the watch", writtenLadysFavor, []string{watchLine, `"asks": {"skill": "perception"}, "sets": "watch", "outBelow": "pot"}`}, `the move "watch" writes outBelow`},
		{"sets on a face-turning move", writtenLadysFavor, []string{palmOpen, `"palm": {"sets": "palm-uses", "when"`}, `the face-turning move "palm" writes sets`},
		{"onYourTurn on a face-turning move", writtenLadysFavor, []string{palmOpen, `"palm": {"onYourTurn": true, "when"`}, `the face-turning move "palm" writes onYourTurn`},
		{"a winner summed from another place", writtenLadysFavor, []string{`"of": "kept"`, `"of": "showing"`}, `sums the place "kept" only`},
		{"fewer slots than dice", writtenLadysFavor, []string{`["Wish", "Wager", "Leap", "Favor", "Fortune"]`, `["Wish", "Wager", "Leap", "Favor"]`}, `the place "kept" names 4 slots and the game deals 5 pieces`},
		// a game with no pieces
		{"pays on a move with no pieces", writtenContest, []string{`"drink": {"onYourTurn": true,`, `"drink": {"onYourTurn": true, "pays": {"kitty": 1},`}, `the move "drink" writes pays`},
		{"a show beat with no pieces", writtenContest, []string{`"tie": "split"`, `"tie": "split", "showBeatSeconds": 3`}, `showBeatSeconds`},
		// both
		{"an effect on another moment", writtenContest, []string{`"moment": "ask_failed"`, `"moment": "ask_answered"`}, `is not an effect the table carries out`},
		{"an effect that names no move", writtenContest, []string{`"move": "drink", `, ``}, `names no move`},
		{"an effect to everyone in", writtenContest, []string{`"to": "the_player"`, `"to": "everyone_in"`}, `is not an effect the table carries out`},
		{"an effect on a game of pieces", writtenLadysFavor,
			[]string{`"tie": "split",`, `"tie": "split", "on": [{"moment": "step_started", "to": "everyone_in", "give": {"status": "tipsy", "block": {"name": "Tipsy (placeholder)"}}}],`},
			`is not an effect the table carries out`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(t, "g", withWords(t, c.source, c.pairs...))
			require.ErrorIs(t, err, ErrBadSettings)
			require.ErrorContains(t, err, c.reason)
			require.ErrorContains(t, err, `"g"`, "the game is named")
		})
	}
}

// THE VALID NEIGHBOUR OF EACH: the same word where the table reads it still builds.
func TestTheValidNeighbourOfEachIgnoredWordStillBuilds(t *testing.T) {
	cases := []struct {
		name, source string
		pairs        []string
	}{
		{"pays on the face-turning move", writtenLadysFavor, nil},
		{"asks, oncePerHand and sets on the watch", writtenLadysFavor, nil},
		{"outBelow, onYourTurn and sets on a game with no pieces", writtenContest, nil},
		{"the effect the table gives", writtenContest, nil},
		{"the page's own slots and beat", writtenLadysFavor, nil},
		{"a winner summed from kept", writtenLadysFavor, []string{`"of": "kept"`, `"of": "kept"`}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(t, "g", withWords(t, c.source, c.pairs...))
			require.NoError(t, err)
		})
	}
}

// EVERY DOOR SAYS THE SAME WORDS: a game that reaches a table by NewSitting, or is
// found in a save, is judged by the compiled rules as the page's own is.
func TestAnIgnoredWordIsRefusedAtEveryDoorByTheSameWords(t *testing.T) {
	settings := ladysFavorSettings()
	_, err := NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err, "positive first: the page's game is a sitting")

	// a roll that asks: the compiled game holds the word, whoever built it
	asking := ladysFavorSettings()
	for i, m := range asking.Game.Authored.Play.Moves {
		if m.Name == moveRoll {
			asking.Game.Authored.Play.Moves[i].Ask = skillAsk("athletics")
		}
	}
	_, err = NewSitting(context.Background(), &NewSittingInput{Settings: asking, Host: anyHost})
	require.ErrorIs(t, err, ErrBadSettings)
	require.ErrorContains(t, err, `the move "roll" writes asks`)

	// a sitting saved with such a game is refused by name when it is read, not crashed on
	good, err := NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err)
	raw, err := json.Marshal(good.Data)
	require.NoError(t, err)
	var data SittingData
	require.NoError(t, json.Unmarshal(raw, &data))
	for i, m := range data.Settings.Game.Authored.Play.Moves {
		if m.Name == moveRoll {
			data.Settings.Game.Authored.Play.Moves[i].Ask = skillAsk("athletics")
		}
	}
	raw, err = json.Marshal(data)
	require.NoError(t, err)
	var old SittingData
	require.NoError(t, json.Unmarshal(raw, &old))
	_, err = ViewOf(old, anyHost)
	require.ErrorIs(t, err, ErrBadSettings)
	require.ErrorContains(t, err, `the move "roll" writes asks`)
}

// THE EFFECT REFUSAL SPEAKS THE AUTHOR'S WORDS and names the game: the author wrote
// `on:` entries with a `moment`, a `to` and a `give`, not the engine's `Play.On` or
// a request kind.
func TestTheEffectRefusalIsInTheAuthorsWordsAndNamesTheGame(t *testing.T) {
	_, err := build(t, "drinking-contest", writtenContest)
	require.NoError(t, err, "positive first: the effect the table gives builds")

	for name, pairs := range map[string][]string{
		"another moment": {`"moment": "ask_failed"`, `"moment": "ask_answered"`},
		"to everyone in": {`"to": "the_player"`, `"to": "everyone_in"`},
		"no move":        {`"move": "drink", `, ``},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := build(t, "drinking-contest", withWords(t, writtenContest, pairs...))
			require.ErrorIs(t, err, ErrBadSettings)
			require.ErrorContains(t, err, `"drinking-contest"`, "the game is named")
			require.ErrorContains(t, err, "on[0]", "the entry is the author's")
			require.ErrorContains(t, err, "ask_failed")
			require.NotContains(t, err.Error(), "Play.On", "no engine word")
			require.NotContains(t, err.Error(), "give_status", "no request kind")
		})
	}
}

// A GAME OF PIECES WITH NO `of` ON ITS WINNER is told the place is missing and what to
// write, not `the place ""`.
func TestAMissingWinnerPlaceIsSaidSo(t *testing.T) {
	_, err := build(t, "g", withWords(t, writtenLadysFavor, `, "of": "kept"`, ``))
	require.ErrorIs(t, err, ErrBadSettings)
	require.NotContains(t, err.Error(), `place ""`)
	require.ErrorContains(t, err, "writes no `of`")
	require.ErrorContains(t, err, "of: kept", "and what to write")
}

// EFFECTS ARE JUDGED AT LOAD TOO (same words at every door): a saved effect of a shape
// the table does not carry out is refused by name when the sitting is read, not loaded
// and silently never given.
func TestAnEffectOfAnotherShapeIsRefusedWhenASittingIsLoaded(t *testing.T) {
	g, err := build(t, "drinking-contest", writtenContest)
	require.NoError(t, err)
	settings := ladysFavorSettings()
	settings.Game = g
	good, err := NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err, "positive first: the contest with its effect is a sitting")
	_, err = ViewOf(good.Data, anyHost)
	require.NoError(t, err, "and is read")

	raw, err := json.Marshal(good.Data)
	require.NoError(t, err)
	var data SittingData
	require.NoError(t, json.Unmarshal(raw, &data))
	require.NotEmpty(t, data.Settings.Game.Authored.Play.On)
	data.Settings.Game.Authored.Play.On[0].To = "everyone_in"
	_, err = ViewOf(data, anyHost)
	require.ErrorIs(t, err, ErrBadSettings)
	require.ErrorContains(t, err, "on[0]")
}

// A GAME OF PIECES IS JUDGED AT LOAD TOO: Lady's Favor takes the cup's door (cupRules),
// not the contest's, and a saved effect of a shape the table does not carry out is
// refused by name there, and at NewSitting, in the author's words.
func TestAnEffectOfAnotherShapeInAGameOfPiecesIsRefusedAtLoadAndAtNewSitting(t *testing.T) {
	good := ladysFavorSettings()
	made, err := NewSitting(context.Background(), &NewSittingInput{Settings: good, Host: anyHost})
	require.NoError(t, err, "positive first: Lady's Favor with no effect is a sitting")
	_, err = ViewOf(made.Data, anyHost)
	require.NoError(t, err, "and is read")

	bad := game.Effect{Moment: game.HandStarted, To: game.EveryoneIn, Request: game.Request{Kind: KindGiveStatus, Body: []byte(`{"id":"tipsy"}`)}}

	asBuilt := ladysFavorSettings()
	asBuilt.Game.Authored.Play.On = []game.Effect{bad}
	_, err = NewSitting(context.Background(), &NewSittingInput{Settings: asBuilt, Host: anyHost})
	require.ErrorIs(t, err, ErrBadSettings)
	require.ErrorContains(t, err, "on[0]")
	require.ErrorContains(t, err, `"ladys-favor"`)

	raw, err := json.Marshal(made.Data)
	require.NoError(t, err)
	var data SittingData
	require.NoError(t, json.Unmarshal(raw, &data))
	data.Settings.Game.Authored.Play.On = []game.Effect{bad}
	_, err = ViewOf(data, anyHost)
	require.ErrorIs(t, err, ErrBadSettings)
	require.ErrorContains(t, err, "on[0]")
	require.ErrorContains(t, err, `"ladys-favor"`)
}
