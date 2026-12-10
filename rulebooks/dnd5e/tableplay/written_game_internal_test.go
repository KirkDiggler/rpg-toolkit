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

// ladysFavorSettings is a table that plays the written Lady's Favor, with one guard.
func ladysFavorSettings() Settings {
	game, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(writtenLadysFavor)})
	if err != nil {
		panic(err)
	}

	return Settings{
		ID: "mess-hall-table", Name: "The mess hall table", Stake: currency.Money{Copper: 20},
		Seats: []GuardSeat{{Member: "guard-1", Purse: currency.Money{Copper: 300}}},
		Game:  game,
	}
}

// THE WRITTEN GAME IS READ AS WHAT IT SAYS: the dice, the faces' values, the slots,
// the beat and the palm with its skill and its uses come off the page's Lady's Favor.
func TestTheWrittenLadysFavorIsReadAsWhatItSays(t *testing.T) {
	g := ladysFavorSettings().Game
	require.Equal(t, []string{"Wish", "Wager", "Leap", "Favor", "Fortune"}, g.Slots)
	require.Equal(t, 3, g.RollBeatSeconds, "the page's showBeatSeconds is the game's beat, and its one home")
	require.Equal(t, gameFacts{
		Rules: diceFacts{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
		Turns: []TurnMove{{Name: "palm", Kind: "turn", Skill: "sleight-of-hand", UsesPerHand: 3}},
	}, factsOf(g))
	require.NotNil(t, g.Authored)
	require.True(t, g.hasPieces(), "a game of pieces is played through the table's cup rules")
}

func TestTheWrittenContestHasNoPiecesAndIsPlayedByItsOwnSteps(t *testing.T) {
	g, err := WrittenGame(&WrittenGameInput{ID: "drinking-contest", Name: "The drinking contest (placeholder)", Written: []byte(writtenContest)})
	require.NoError(t, err)
	require.True(t, g.pieceless())
	require.Equal(t, gameFacts{}, factsOf(g))
}
