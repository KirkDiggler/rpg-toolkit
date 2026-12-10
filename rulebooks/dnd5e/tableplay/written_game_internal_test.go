// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

// written_game_internal_test.go is BASE GAME S24d (rpg-project#1681), the
// tableplay half: the table builds its game from the written game the site
// compiled (rpg-project#1680). The two written games are the two the spelling
// page writes whole (the compiled JSON is what dungeonspec.CompiledWrittenGame
// marshals to); each is held against the game the table played before, so a
// difference is a named, meant one.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
)

// writtenLadysFavor is Lady's Favor as dungeonspec compiles it (spelling page, section 4).
const writtenLadysFavor = `{
  "pieces": {"d6": {"kind": "die", "faces": [
    {"face": 1, "value": 1}, {"face": 2, "value": 2}, {"face": 3, "value": 0},
    {"face": 4, "value": 4}, {"face": 5, "value": 5}, {"face": 6, "value": 6}]}},
  "places": {
    "unrolled": {"seenBy": "everyone", "show": "count"},
    "cup": {"seenBy": "owner"},
    "showing": {"seenBy": "everyone"},
    "kept": {"seenBy": "everyone", "slots": ["Wish", "Wager", "Leap", "Favor", "Fortune"]}},
  "eachPlayerStarts": [{"pieces": 5, "of": "d6", "in": "unrolled"}],
  "scores": {
    "pot": {"shared": true},
    "watch": {"perPlayer": true, "perHand": true},
    "palm-uses": {"perPlayer": true, "perHand": true, "start": 3}},
  "steps": [
    {"open": {"cost": "stake", "into": "pot"}},
    {"turns": {"moves": ["roll", "show", "keep", "watch", "palm"],
      "doneWhen": [{"place": "kept", "holds": 5}], "endsWhen": [{"playersLeft": 1}]}},
    {"settle": {"from": "pot"}}],
  "moves": {
    "roll": {"onYourTurn": true,
      "when": [{"place": "cup", "empty": true}, {"place": "showing", "empty": true}, {"place": "unrolled", "empty": false}],
      "does": {"roll": "unrolled", "into": "cup"}},
    "show": {"onYourTurn": true, "when": [{"place": "cup", "empty": false}],
      "does": {"reveal": "cup", "into": "showing"}},
    "keep": {"onYourTurn": true, "when": [{"place": "showing", "empty": false}],
      "does": {"move": "showing", "into": "kept", "rest": "unrolled", "atLeast": 1}},
    "watch": {"oncePerHand": true, "asks": {"skill": "perception"}, "sets": "watch"},
    "palm": {"when": [{"place": "cup", "empty": false}, {"score": "palm-uses", "reaches": 1}],
      "does": {"turn": "cup", "pick": "any"}, "asks": {"skill": "sleight-of-hand"}, "pays": {"palm-uses": 1}}},
  "winner": {"lowest": "total", "of": "kept"},
  "tie": "split",
  "showBeatSeconds": 3
}`

// writtenContest is the drinking contest as dungeonspec compiles it (section 5).
const writtenContest = `{
  "scores": {
    "kitty": {"shared": true},
    "dc": {"perHand": true, "start": 12},
    "drinks": {"perPlayer": true, "perHand": true}},
  "steps": [
    {"open": {"cost": "stake", "into": "kitty"}},
    {"repeat": {"until": [{"playersLeft": 1}], "raise": {"dc": 1},
      "steps": [{"round": {"moves": ["drink"]}}]}},
    {"settle": {"from": "kitty"}}],
  "moves": {"drink": {"onYourTurn": true, "asks": {"save": "constitution"}, "sets": "drinks", "outBelow": "dc"}},
  "on": [{"moment": "ask_failed", "move": "drink", "to": "the_player",
    "give": {"status": "tipsy", "block": {"name": "Tipsy (placeholder)"}}}],
  "winner": {"highest": "total"},
  "tie": "split"
}`

func TestTheWrittenContestIsTheBuiltInContest(t *testing.T) {
	written, err := WrittenGame(&WrittenGameInput{ID: BuiltinContest, Name: "The drinking contest (placeholder)", Written: []byte(writtenContest)})
	require.NoError(t, err)
	builtin, err := BuiltinGame(BuiltinContest, "tipsy")
	require.NoError(t, err)

	require.Equal(t, builtin.Authored.Play, written.Authored.Play, "the same steps, moves, scores, winner, tie and effect")
	require.Equal(t, builtin.Authored.Pieces, written.Authored.Pieces)
	require.Equal(t, builtin.Authored.Verbs, written.Authored.Verbs)
	require.Equal(t, builtin.Authored.Kept, written.Authored.Kept)
	require.False(t, written.Cup, "a game with no pieces is played by the game's own steps, not the cup")
}

// ladysFavorBefore is the game the table played before: the dice settings and the
// palm the table allowed (the usesPerHand of 3 is the page's palm-uses start).
func ladysFavorBefore() Settings {
	return Settings{
		ID: "mess-hall-table", Name: "The mess hall table", Stake: currency.Money{Copper: 20},
		Seats: []GuardSeat{{Member: "guard-1", Purse: currency.Money{Copper: 300}}},
		Game: Game{
			ID: "ladys-favor", Name: "Lady's Favor",
			Rules: tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
			Slots: []string{"Wish", "Wager", "Leap", "Favor", "Fortune"}, RollBeatSeconds: 3,
			Cheats: []Cheat{{Name: "palm", Kind: cheatKindTurn, Skill: "sleight-of-hand", UsesPerHand: 3}},
		},
		Cheats: []string{"palm"},
	}
}

func TestTheWrittenLadysFavorIsTheGameTheTablePlayedBefore(t *testing.T) {
	before := ladysFavorBefore()
	written, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(writtenLadysFavor)})
	require.NoError(t, err)
	after := before
	after.Game, after.Cheats = written, nil // a table plays its game as written: it lists no cheat

	require.True(t, written.Cup, "a game of pieces is played through the table's cup rules")
	require.Equal(t, before.Game.Rules, written.Rules, "the dice read off the game")
	require.Equal(t, before.Game.Slots, written.Slots)
	require.Equal(t, before.Game.RollBeatSeconds, written.RollBeatSeconds)
	require.Equal(t, before.Game.Cheats, written.Cheats, "the palm is the game's own move, read as a cheat")

	was, err := rulesOf(before)
	require.NoError(t, err)
	now, err := rulesOf(after)
	require.NoError(t, err)
	require.Equal(t, was, now, "the same pieces, steps, moves, scores and verbs")
}
