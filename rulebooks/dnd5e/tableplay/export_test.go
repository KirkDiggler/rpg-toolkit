// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"context"
	"encoding/json"
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// RulesOf is the authored game of a table's settings, for the tests that play
// the game on the engine itself to reach a state no verb of the table can
// leave a sitting in (a ready hand with one seat in it).
func RulesOf(s Settings) (handplay.Rules, error) { return rulesOf(s) }

// WithMade is a sitting whose game counts n of every cheat the table allows made
// by member this hand, for a test that must show a seat's flags without playing
// out the hand that made them. It panics on a sitting that cannot be loaded.
func WithMade(data SittingData, member string, n int) SittingData {
	w, err := load(data)
	if err != nil {
		panic(err)
	}
	allowed := allowedCheats(w.data.Settings, w.table.Rules())
	if len(allowed) == 0 {
		panic("tableplay: WithMade needs a table that allows a cheat")
	}
	for _, cheat := range allowed {
		if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: madeScore(cheat.Name), Amount: n}); err != nil {
			panic(err)
		}
	}

	return w.save()
}

// AnyMade says whether any seat of the game has made any face-turning move this hand.
func AnyMade(data SittingData) bool {
	w, err := load(data)
	if err != nil {
		panic(err)
	}
	if !w.handOpen() {
		return false
	}
	for _, cheat := range allowedCheats(w.data.Settings, w.table.Rules()) {
		for _, seat := range w.data.Seats {
			if n, err := w.table.Score(madeScore(cheat.Name), seat); err == nil && n > 0 {
				return true
			}
		}
	}

	return false
}

// CountRulesBuilds counts every build of a table's rules until the returned
// function is called, for the test that a verb builds them once.
func CountRulesBuilds() (builds func() int, stop func()) {
	n := 0
	onRulesBuilt = func() { n++ }

	return func() int { return n }, func() { onRulesBuilt = nil }
}

// DiceNumbers are the numbers of a dice game, for the test helper that writes it.
type DiceNumbers struct {
	Dice, Sides, KeepAtLeast int
	FaceScores               []int
	Low                      bool
}

// PalmSpec is a face-turning move to write into a test game: its name, the skill
// it asks (the default when empty) and its uses a hand (none: no limit).
type PalmSpec struct {
	Name, Skill string
	Uses        int
}

// WrittenDice is a game of dice written the way the spelling page writes Lady's
// Favor, from numbers: the pieces' faces and values, the keep floor, which end
// wins, the beat, and a move that turns a face for each palm. It is the one test
// way to make a table's game with other numbers, and it panics on a game the table
// refuses: a test that wants the refusal calls [WrittenDiceRefused].
func WrittenDice(n DiceNumbers, slots []string, beat int, palms ...PalmSpec) Game {
	g, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: diceJSON(n, slots, beat, palms)})
	if err != nil {
		panic(err)
	}

	return g
}

// WrittenDiceRefused is the refusal of a written dice game, for a test of one.
func WrittenDiceRefused(n DiceNumbers, slots []string, beat int, palms ...PalmSpec) error {
	_, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: diceJSON(n, slots, beat, palms)})

	return err
}

func diceJSON(n DiceNumbers, slots []string, beat int, palms []PalmSpec) []byte {
	faces := make([]map[string]int, 0, len(n.FaceScores))
	for i, v := range n.FaceScores {
		faces = append(faces, map[string]int{"face": i + 1, "value": v})
	}
	kept := map[string]any{"seenBy": "everyone"}
	if len(slots) > n.Dice && n.Dice > 0 {
		slots = slots[:n.Dice] // one slot for each die dealt: the table refuses any other count
	}
	if len(slots) > 0 {
		kept["slots"] = slots
	}
	moves := []string{"roll", "show", "keep", "watch"}
	scores := map[string]any{"pot": map[string]any{"shared": true}, "watch": map[string]any{"perPlayer": true, "perHand": true}}
	defs := map[string]any{
		"roll": map[string]any{"onYourTurn": true, "when": []any{
			map[string]any{"place": "cup", "empty": true}, map[string]any{"place": "showing", "empty": true}, map[string]any{"place": "unrolled", "empty": false}},
			"does": map[string]any{"roll": "unrolled", "into": "cup"}},
		"show": map[string]any{"onYourTurn": true, "when": []any{map[string]any{"place": "cup", "empty": false}},
			"does": map[string]any{"reveal": "cup", "into": "showing"}},
		"keep": map[string]any{"onYourTurn": true, "when": []any{map[string]any{"place": "showing", "empty": false}},
			"does": map[string]any{"move": "showing", "into": "kept", "rest": "unrolled", "atLeast": n.KeepAtLeast}},
		"watch": map[string]any{"oncePerHand": true, "asks": map[string]any{"skill": "perception"}, "sets": "watch"},
	}
	for _, p := range palms {
		skill := p.Skill
		if skill == "" {
			skill = "sleight-of-hand"
		}
		when := []any{map[string]any{"place": "cup", "empty": false}}
		move := map[string]any{"does": map[string]any{"turn": "cup", "pick": "any"}, "asks": map[string]any{"skill": skill}}
		if p.Uses > 0 {
			scores[p.Name+"-uses"] = map[string]any{"perPlayer": true, "perHand": true, "start": p.Uses}
			when = append(when, map[string]any{"score": p.Name + "-uses", "reaches": 1})
			move["pays"] = map[string]any{p.Name + "-uses": 1}
		}
		move["when"] = when
		defs[p.Name] = move
		moves = append(moves, p.Name)
	}
	winner := map[string]any{"highest": "total", "of": "kept"}
	if n.Low {
		winner = map[string]any{"lowest": "total", "of": "kept"}
	}
	game := map[string]any{
		"pieces": map[string]any{"d6": map[string]any{"kind": "die", "faces": faces}},
		"places": map[string]any{
			"unrolled": map[string]any{"seenBy": "everyone", "show": "count"},
			"cup":      map[string]any{"seenBy": "owner"},
			"showing":  map[string]any{"seenBy": "everyone"},
			"kept":     kept,
		},
		"eachPlayerStarts": []any{map[string]any{"pieces": n.Dice, "of": "d6", "in": "unrolled"}},
		"scores":           scores,
		"steps": []any{
			map[string]any{"open": map[string]any{"cost": "stake", "into": "pot"}},
			map[string]any{"turns": map[string]any{"moves": moves,
				"doneWhen": []any{map[string]any{"place": "kept", "holds": n.Dice}}, "endsWhen": []any{map[string]any{"playersLeft": 1}}}},
			map[string]any{"settle": map[string]any{"from": "pot"}},
		},
		"moves":  defs,
		"winner": winner,
		"tie":    "split",
	}
	if beat != 0 {
		game["showBeatSeconds"] = beat
	}
	raw, err := json.Marshal(game)
	if err != nil {
		panic(err)
	}

	return raw
}

// MaxGoAskings is the bound on askings a guard's go takes, for the tests.
const MaxGoAskings = maxGoAskings

// GuardChoiceForTest is what a guard's answer chooses of the move he makes on his
// go, judged by the one filter and the checks the default runs, with the load check
// (CheckAnswer) bypassed: the move chosen ("" for none) and the record's words. It
// panics on a sitting that cannot be loaded.
func GuardChoiceForTest(data SittingData, guard string, a Answer) (string, []string, error) {
	w, err := load(data)
	if err != nil {
		panic(err)
	}

	return w.chosenFrom(context.Background(), guard, a, nil)
}
