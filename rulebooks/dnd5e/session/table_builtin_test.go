// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_builtin_test.go is S22b part 3 (rpg-project#1658) and the scores proof
// of S22a (rpg-project#1657). A site names the built-in contest by `builtin:`
// and `gives:`. EVERY KEY, WORD AND NAME HERE IS A PLACEHOLDER OF OURS: the keys,
// `drinking-contest`, the status `tipsy`, the move `drink`, the scores `kitty`,
// `dc` and `drinks`.

const (
	builtinWord = "drinking-contest" // (placeholder)
	tipsyName   = "Tipsy"            // (placeholder) the status's name, as the sheet shows it
)

// ladysFavorBody is the game the table-games site writes, to be replaced: the
// site's own text between its game's key and the tables.
var ladysFavorBody = func() string {
	raw, err := os.ReadFile(tableSitePath)
	if err != nil {
		panic(err)
	}
	text := string(raw)
	from := strings.Index(text, "  ladys-favor:\n") + len("  ladys-favor:\n")
	to := strings.Index(text, "\ngameTables:")

	return text[from:to]
}()

// builtinSite is the pairs that make the site's game the built-in contest giving
// the status named, the guards' purses too small to be dealt in (1 cp, below the
// stake), and the status declared. NO DIALOGUE LINE GIVES IT unless extra does.
func builtinSite(gives, statusBlock string, extra ...string) []string {
	pairs := []string{
		"games:\n  ladys-favor:", statusBlock + "games:\n  ladys-favor:",
		ladysFavorBody, "    name: The site's own contest (placeholder)\n    builtin: " + builtinWord + "\n    gives: " + gives + "\n",
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
		"        purse: \"3 gp\"\n", "        purse: \"1 cp\"\n",
	}

	return append(pairs, extra...)
}

const tipsyBlock = "statuses:\n  tipsy:\n    name: Tipsy\n    maintenance: [ { ends_on: rest } ]\n"

// builtinScene launches the site and has alice and bob sit and be dealt in.
func builtinScene(t *testing.T, pairs []string) *tableScene {
	t.Helper()
	s := &tableScene{t: t, sess: newFakeSessions(), encs: newFakeEncounters(), dice: &tableDice{}, now: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)}
	people := []string{"alice", "bob", "carol"} // carol never sits: the bystander
	sheets := make([]*character.Data, 0, len(people))
	for _, id := range people {
		sheet := talkingFighter(id)
		sheet.Wallet = currency.FromCopper(100)
		sheets = append(sheets, sheet)
	}
	s.chars = newFakeCharacters(sheets...)
	s.manager()
	compiled, err := dungeonspec.Load([]byte(tableSiteText(t, pairs...)))
	require.NoError(t, err)
	_, err = s.mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: "table-games-site", Dungeon: &compiled, Party: people,
	})
	require.NoError(t, err, "positive first: the site with a built-in game launches")
	s.script()
	for _, member := range []string{"alice", "bob"} {
		_, err := s.rawMove(member, session.TableMoveSit)
		require.NoError(t, err)
	}
	s.sess.byID["sess"].Tables[0].Button = "alice"
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)

	return s
}

func TestASiteNamingTheBuiltinContestLaunchesATableThatPlaysIt(t *testing.T) {
	s := builtinScene(t, builtinSite("tipsy", tipsyBlock))
	require.Equal(t, "play", sendsOf(t, s, "alice")[contestMove], "the contest's move is offered by name, sent as play")
	view := mustView(t, s.sitting())
	require.NotNil(t, view.Hand, "a hand is open")
	assert.Equal(t, "ladys-favor", view.Game.ID, "the site's own id for the game")
	assert.Equal(t, "The site's own contest (placeholder)", view.Game.Name, "the author's name stands for the built-in's own")
	require.Equal(t, 40, view.Hand.Pot, "two stakes of 20 copper in the kitty")

	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, []int{1 + 2}, savedTotalsOf(t, s, "alice"), "alice's save was judged (a placeholder total)")
}

func TestAFailedDrinkGivesTheStatusTheSiteGivesWithNoDialogueLine(t *testing.T) {
	pairs := builtinSite("tipsy", tipsyBlock)
	require.NotContains(t, strings.Join(pairs, ""), "apply_status", "positive first: no line of the site gives the status")
	s := builtinScene(t, pairs)
	require.Equal(t, 0, s.holdsStatus("alice", tipsyName), "alice holds nothing before the drink")

	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", tipsyName), "a failed drink gave the status the site's gives names")
}

func TestTheGivenStatusIsStillGivenAfterAReload(t *testing.T) {
	s := builtinScene(t, builtinSite("tipsy", tipsyBlock))
	s.reload()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	statuses := enc.ToData().GameStatuses
	require.Len(t, statuses, 1, "the run carries the one status its two tables' game gives, once")
	require.Equal(t, "tipsy", statuses[0].ID)

	_, err = s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", tipsyName), "a run saved and loaded still gives it")
}

func TestAStatusALineAndTheGameBothGiveIsOneStatusHeldOnce(t *testing.T) {
	s := builtinScene(t, builtinSite("drunk", "", drunkStatus...))
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "drink-me",
	})
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "positive first: the line gave it")

	_, err = s.play("alice", contestMove, 1)
	require.NoError(t, err, "a creature that already holds it is neither refused nor folded")
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "the game's giving is the same status: held once")
	require.Len(t, recordStepsOf(t, s, tableplay.StepNothingApplied), 1, "the table records that nothing was applied")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused), "and it is no refusal")
}

func TestEveryBuiltinWordTheCompilerKnowsIsOneTheToolkitKnows(t *testing.T) {
	require.NotEmpty(t, tableplay.BuiltinGames(), "positive first: there is a word")
	for _, word := range tableplay.BuiltinGames() {
		_, err := tableplay.BuiltinGame(word, "")
		require.NoError(t, err, word)
		site := tableSiteText(t, builtinSite("tipsy", tipsyBlock)...)
		site = strings.Replace(site, "builtin: "+builtinWord, "builtin: "+word, 1)
		_, err = dungeonspec.Load([]byte(site))
		require.NoError(t, err, "the compiler takes the toolkit's word %q", word)
	}
	// and the compiler knows no word the toolkit does not: its refusal is EXACTLY the
	// sentence naming the toolkit's words, so a word either list gains alone fails here.
	site := strings.Replace(tableSiteText(t, builtinSite("tipsy", tipsyBlock)...), "builtin: "+builtinWord, "builtin: no-such-game", 1)
	_, err := dungeonspec.Load([]byte(site))
	var invalid *dungeonspec.ValidationError
	require.ErrorAs(t, err, &invalid)
	require.Contains(t, invalid.Errors, dungeonspec.FieldError{
		Path:    "games.ladys-favor.builtin",
		Message: `"no-such-game" is not a built-in game: the built-in games are ` + strings.Join(tableplay.BuiltinGames(), ", "),
	})
}

func TestAContestTablesSessionReadCarriesTheScoresForASeatAndABystander(t *testing.T) {
	s := builtinScene(t, builtinSite("tipsy", tipsyBlock))
	_, err := s.play("alice", contestMove, 20)
	require.NoError(t, err)

	read := func(member string) []tableplay.ScoreView {
		for _, view := range s.tables(member).Tables {
			if view.ID == messHall {
				return view.Scores
			}
		}
		t.Fatalf("%s is not shown the table", member)

		return nil
	}
	seat := read("alice")
	require.NotEmpty(t, seat, "positive first: the read carries scores")
	assert.Contains(t, seat, tableplay.ScoreView{Name: "dc", Value: 12}, "the bar")
	assert.Contains(t, seat, tableplay.ScoreView{Name: "drinks", Member: "alice", Value: 22}, "alice's drink, read now (20 and a placeholder +2)")
	for _, s := range seat {
		assert.NotEqual(t, "kitty", s.Name, "the pot is Hand.Pot, drawn once")
	}
	// THE WIDENING TEST: every seat and a bystander read the very same list; a view
	// that handed one viewer more, or less, fails here.
	assert.Equal(t, seat, read("bob"), "the other seat reads the same")
	assert.Equal(t, seat, read("carol"), "a bystander reads the same")
}

func TestADiceTablesSessionReadCarriesNoScores(t *testing.T) {
	s := newTableScene(t)
	got := s.tables("alice")
	require.NotEmpty(t, got.Tables, "positive first: the read lists the table")
	for _, view := range got.Tables {
		assert.Empty(t, view.Scores, view.ID)
	}
}

// THE TWO ENDINGS OF A ROUND, both proven through the session. The built-in plays
// the round out (a placeholder of ours); an authored definition may end the round
// the moment one seat is left. alice fails first, so the difference is whether
// bob, the one left, still drinks.

func TestARoundThatStopsWhenOneSeatIsLeftPaysTheSurvivorWithNoFinalDrink(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{bob: true, stopAtOne: true})
	require.Equal(t, 40, s.tablePot(), "positive first: two stakes are in")
	s.dice.mark()
	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.Equal(t, []int{1}, s.dice.log, "only alice's save was rolled: bob drank no final drink")
	require.Nil(t, mustView(t, s.sitting()).Hand, "the contest is over the moment one seat is left")
	require.Equal(t, 120, s.coins("bob"), "bob takes the pot with no final drink")
}

func TestTheBuiltinContestPlaysTheRoundOutSoTheSurvivorStillDrinks(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{bob: true})
	s.dice.mark()
	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.NotNil(t, mustView(t, s.sitting()).Hand, "the round is played out: the hand is still open")
	require.Equal(t, "play", sendsOf(t, s, "bob")[contestMove], "bob, the one left, is offered his drink")
	_, err = s.play("bob", contestMove, 15)
	require.NoError(t, err)
	require.Equal(t, []int{1, 15}, s.dice.log, "alice's save and then bob's were rolled")
	require.Nil(t, mustView(t, s.sitting()).Hand, "and then the contest is over")
	require.Equal(t, 120, s.coins("bob"))
}
