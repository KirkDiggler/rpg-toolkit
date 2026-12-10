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
		{"a palm that pays another pool", writtenLadysFavor, `"pays": {"palm-uses": 1}`, `"pays": {"pot": 1}`, `pays one use: write ` + "`pays: { palm-uses: 1 }`"},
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

// THE CUP RULES READ WHAT THEY PLAY (rpg-toolkit#2947 review): nothing a game of
// pieces writes on the cup's moves is silently ignored. What the table cannot
// play yet is refused at build, by the move, saying what to write.
func TestAGameOfPiecesTheCupCannotPlayAsWrittenIsRefusedByWhatToWrite(t *testing.T) {
	_, err := build(t, "ladys-favor", writtenLadysFavor)
	require.NoError(t, err, "positive first: the page's Lady's Favor builds")

	const rollMove = `"does": {"roll": "unrolled", "into": "cup"}`
	const showMove = `"does": {"reveal": "cup", "into": "showing"}`
	const keepMove = `"does": {"move": "showing", "into": "kept", "rest": "unrolled", "atLeast": 1}`
	const rollWhen = `"when": [{"place": "cup", "empty": true}, {"place": "showing", "empty": true}, {"place": "unrolled", "empty": false}]`
	const watchMove = `"watch": {"oncePerHand": true, "asks": {"skill": "perception"}, "sets": "watch"}`
	const palmPays = `"pays": {"palm-uses": 1}`
	cases := []struct{ name, old, new, reason string }{
		{"a roll into another place", rollMove, `"does": {"roll": "unrolled", "into": "showing"}`, `the move "roll" is played as`},
		{"a roll from another place", rollMove, `"does": {"roll": "kept", "into": "cup"}`, `the move "roll" is played as`},
		{"a show into another place", showMove, `"does": {"reveal": "cup", "into": "kept"}`, `the move "show" is played as`},
		{"a keep whose rest goes elsewhere", keepMove, `"does": {"move": "showing", "into": "kept", "rest": "cup", "atLeast": 1}`, `the move "keep" is played as`},
		{"a changed roll when", rollWhen, `"when": [{"place": "cup", "empty": true}]`, `the move "roll" is offered when`},
		{"a changed show when", `"show": {"onYourTurn": true, "when": [{"place": "cup", "empty": false}],`, `"show": {"onYourTurn": true, "when": [{"place": "unrolled", "empty": false}],`, `the move "show" is offered when`},
		{"a keep off the go", `"keep": {"onYourTurn": true,`, `"keep": {`, `the move "keep" is made on the seat's own go`},
		{"a watch pressed more than once", watchMove, `"watch": {"asks": {"skill": "perception"}, "sets": "watch"}`, `the move "watch" is made once a hand`},
		{"a watch of another skill", watchMove, `"watch": {"oncePerHand": true, "asks": {"skill": "insight"}, "sets": "watch"}`, `the move "watch" rolls perception`},
		{"a watch that asks a save", watchMove, `"watch": {"oncePerHand": true, "asks": {"save": "wisdom"}, "sets": "watch"}`, `the move "watch" rolls perception`},
		{"a watch that sets another score", watchMove, `"watch": {"oncePerHand": true, "asks": {"skill": "perception"}, "sets": "palm-uses"}`, `the move "watch" keeps its roll in the score "watch"`},
		{"a palm that asks a save", `"asks": {"skill": "sleight-of-hand"}, "pays"`, `"asks": {"save": "dexterity"}, "pays"`, `the face-turning move "palm" rolls a skill`},
		{"a palm that pays two", palmPays, `"pays": {"palm-uses": 2}`, `the face-turning move "palm" pays one use`},
		{"a palm with no pays but a uses score", `, ` + palmPays, ``, `the score "palm-uses" counts the uses of "palm"`},
		{"slots on another place", `"cup": {"seenBy": "owner"}`, `"cup": {"seenBy": "owner", "slots": ["a"]}`, `names slots on the place "cup"`},
		{"more dice dealt than the go keeps", `{"pieces": 5, "of": "d6"`, `{"pieces": 6, "of": "d6"`, `deals 6 pieces and a go is done when kept holds 5`},
		{"fewer dice dealt than the go keeps", `{"place": "kept", "holds": 5}`, `{"place": "kept", "holds": 4}`, `deals 5 pieces and a go is done when kept holds 4`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := build(t, "g", changedGame(t, writtenLadysFavor, c.old, c.new))
			require.ErrorIs(t, err, ErrBadSettings)
			require.ErrorContains(t, err, c.reason)
		})
	}
}

// THE TABLE HIDES FROM ROWS ONLY THE NAMES IT KEEPS (rpg-project#1682): `<move>-made`
// for a face-turning move, and the watch, rolls and the mark. A score an author
// calls `roll-made` (roll turns no face) is the author's, and a row may read it.
func TestOnlyTheTablesOwnCountOfAMoveIsHiddenFromRows(t *testing.T) {
	g, err := build(t, "ladys-favor", changedGame(t, writtenLadysFavor, `"pot": {"shared": true},`, `"pot": {"shared": true}, "roll-made": {"perPlayer": true},`))
	require.NoError(t, err, "positive first: a score named roll-made is an author's, and builds")
	numbers := NoticesFor(g)
	require.Contains(t, numbers, "roll-made", "a row may read it")
	require.NotContains(t, numbers, "palm-made", "the table's own count of the palm is hidden")
	require.NotContains(t, numbers, "watch", "and so is the watch")
	require.Contains(t, numbers, "palm-uses", "the palm's uses are the author's own score")
}
