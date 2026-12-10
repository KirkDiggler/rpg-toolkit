// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// written_refusals_internal_test.go: what the table refuses of a written game,
// each by its reason on a fresh input that is Lady's Favor or the contest as the
// page writes them (built first, so a refusal is the one change's).

func build(t *testing.T, id, written string) (Game, error) {
	t.Helper()
	return WrittenGame(&WrittenGameInput{ID: id, Name: id, Written: json.RawMessage(written)})
}

// changedGame is the page's game with one thing written another way.
func changedGame(t *testing.T, source, old, replacement string) string {
	t.Helper()
	require.Equal(t, 1, strings.Count(source, old), "the game says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

func TestAWrittenGameTheTableOrEngineRefusesFailsByItsReason(t *testing.T) {
	_, err := build(t, "ladys-favor", writtenLadysFavor)
	require.NoError(t, err, "positive first: the page's Lady's Favor builds")
	_, err = build(t, "drinking-contest", writtenContest)
	require.NoError(t, err, "positive first: the page's contest builds")

	cases := []struct{ name, game, old, new, reason string }{
		{"a key the table cannot play", writtenContest, `"tie": "split"`, `"tie": "split", "rake": 1`, `unknown field "rake"`},
		{"a step the engine refuses (its own check, its own reason)", writtenContest, `"moves": ["drink"]`, `"moves": ["sip"]`, `offers no OnTurn move`},
		{"a test no count answers", writtenContest, `{"playersLeft": 1}`, `{}`, "a test names no count the table reads"},
		{"an effect that gives nothing", writtenContest, `,
    "give": {"status": "tipsy", "block": {"name": "Tipsy (placeholder)"}}`, ``, "gives nothing the table can hand out"},
		{"faces out of order", writtenLadysFavor, `{"face": 2, "value": 2}, {"face": 3, "value": 0}`, `{"face": 3, "value": 0}, {"face": 2, "value": 2}`, "counts faces from 1 in the order written"},
		{"a cup game with no cup", writtenLadysFavor, `"cup": {"seenBy": "owner"},`, ``, `read the place "cup"`},
		{"a cup game with no watch move", writtenLadysFavor, `"watch": {"oncePerHand": true, "asks": {"skill": "perception"}, "sets": "watch"},`, ``, `read the move "watch"`},
		{"a cup game with no watch score", writtenLadysFavor, `"watch": {"perPlayer": true, "perHand": true},`, ``, `read the score "watch"`},
		{"a palm that pays another pool", writtenLadysFavor, `"pays": {"palm-uses": 1}`, `"pays": {"pot": 1}`, `counts a face-turning move's uses in the score "palm-uses"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(t, "g", changedGame(t, c.game, c.old, c.new))
			require.ErrorIs(t, err, ErrBadSettings)
			require.ErrorContains(t, err, c.reason)
			require.ErrorContains(t, err, `"g"`, "the game is named")
		})
	}
}

func TestTheTablesOwnScoreNamesAreRefusedByNameInAWrittenGame(t *testing.T) {
	for _, own := range []string{"rolls", "watch-next", "watch-marked", "palm-made"} {
		t.Run(own, func(t *testing.T) {
			game := changedGame(t, writtenLadysFavor, `"pot": {"shared": true},`, `"pot": {"shared": true}, "`+own+`": {"perPlayer": true},`)
			_, err := build(t, "ladys-favor", game)
			require.ErrorIs(t, err, ErrBadSettings)
			require.ErrorContains(t, err, `"`+own+`"`)
			require.ErrorContains(t, err, "the table's own")
		})
	}
}

func TestAWrittenGameOfPiecesTakesTheTablesOwnScores(t *testing.T) {
	g, err := build(t, "ladys-favor", writtenLadysFavor)
	require.NoError(t, err)
	var names []string
	for _, s := range g.Authored.Play.Scores {
		names = append(names, s.Name)
	}
	require.Equal(t, []string{"pot", "watch", "rolls", "watch-next", "watch-marked", "palm-uses", "palm-made"}, names)

	contest, err := build(t, "drinking-contest", writtenContest)
	require.NoError(t, err)
	for _, s := range contest.Authored.Play.Scores {
		require.NotContains(t, []string{"rolls", "watch-next", "watch-marked"}, s.Name, "a game with no pieces has no watch: the table adds none")
	}
}

func TestACupGameIsPlayedAsWrittenOrNotAtAll(t *testing.T) {
	g, err := build(t, "ladys-favor", writtenLadysFavor)
	require.NoError(t, err)
	settings := ladysFavorBefore()
	settings.Game, settings.Cheats = g, nil
	_, err = NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.NoError(t, err, "positive first: a written game with no cheat listed is a sitting")

	settings.Cheats = []string{"palm"}
	_, err = NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.ErrorIs(t, err, ErrBadSettings)
	require.ErrorContains(t, err, "plays its game as written")

	settings.Cheats = nil
	settings.Game.Authored = nil
	_, err = NewSitting(context.Background(), &NewSittingInput{Settings: settings, Host: anyHost})
	require.ErrorIs(t, err, ErrBadSettings, "a game of pieces that holds none")
}

func TestAWrittenGameIsSavedAsItsWrittenFormAndOmitsTheMarkWhenItIsNone(t *testing.T) {
	g, err := build(t, "ladys-favor", writtenLadysFavor)
	require.NoError(t, err)
	raw, err := json.Marshal(g)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"cup":true`)
	var back Game
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, g, back)

	dice, err := json.Marshal(ladysFavorBefore().Game)
	require.NoError(t, err)
	require.NotContains(t, string(dice), `"cup"`, "a dice game's saved bytes do not move")
}
