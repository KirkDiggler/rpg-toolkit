// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// ConnWay is the kind of a connection naming a way of playing by its name: on
// a way's own statement (role `is`, or `is-built-in`) and on a row that plays
// it (role `plays`), so one name joins the row to the way. A name is a game's
// own: the way's statement is about that game.
const ConnWay = "way"

// The roles of a [ConnWay] connection.
const (
	RoleIsWay        = "is"
	RoleIsBuiltInWay = "is-built-in"
	RolePlays        = "plays"
)

// builtInWayWords is, for each built-in way, what it keeps, said from the
// rulebook's own rule (tableplay/ways.go and guard.go): keepAtLeast is the
// game's least dice kept. A built-in with no words is said as unsaid, never
// left out (see the pin in game_ways_internal_test.go).
var builtInWayWords = map[string]func(keepAtLeast int) string{
	"best-two": func(least int) string {
		return "it keeps every die showing one of the two best scores the die can show, or its one best die if none does, " +
			"and then tops up with its best remaining die until " + fewest(least) + " are kept. " +
			"It is how a guard plays when no `play:` row says otherwise"
	},
	"careful": func(least int) string {
		return "it keeps every die showing one of the three best scores the die can show, or its one best die if none does, " +
			"and then tops up with its best remaining die until " + fewest(least) + " are kept"
	},
	"reckless": func(least int) string {
		return "it keeps only the fewest dice the game requires (" + diceWord(least) + "), its best ones, and rolls the rest again"
	},
}

// diceWord is a number of dice: "1 die", "2 dice".
func diceWord(n int) string {
	if n == 1 {
		return "1 die"
	}

	return fmt.Sprintf("%d dice", n)
}

// fewest says the game's least dice kept, set off by commas in a sentence.
func fewest(least int) string { return "the game's least, " + diceWord(least) + "," }

// gameWayGroups says, for each game, the built-in ways of playing and each way
// the game defines, each with the keep rule it plays by (rpg-project#1562). A
// `play:` row says "plays the way …" (routinewords.go); this is what that way
// is, for the built-ins too: they need no definition, and still mean something.
func (b *builder) gameWayGroups() []Group {
	var out []Group
	for _, id := range sortedKeys(b.spec.Games) {
		game := b.spec.Games[id]
		about := Subject{Kind: "game", ID: id}
		group := Group{Title: fmt.Sprintf("%s (%s)", game.Name, id), About: about}
		for _, name := range dungeonspec.BuiltInWays {
			words, ok := builtInWayWords[name]
			if !ok {
				b.unsaid = append(b.unsaid, Unsaid{Path: "games." + id, Kind: "built-in way",
					Why: fmt.Sprintf("the built-in way %q has no words in the read-back yet", name)})
				continue
			}
			group.Statements = append(group.Statements, Statement{
				Kind: KindGameWay, About: about, Path: "games." + id,
				Sentence: fmt.Sprintf("%s has a way of playing named %s, built into the table rules: %s", game.Name, quote(name), words(game.KeepAtLeast)),
				Connects: []Connection{{Kind: ConnWay, ID: name, Role: RoleIsBuiltInWay}},
			})
		}
		for _, name := range sortedKeys(game.Ways) {
			group.Statements = append(group.Statements, Statement{
				Kind: KindGameWay, About: about, Path: "games." + id + ".ways." + name,
				Sentence: fmt.Sprintf("%s has a way of playing named %s: %s", game.Name, quote(name), wayKeeps(game.Ways[name])+wayWatches(game.Ways[name].Watch)+wayTurns(game.Ways[name].Turn)),
				Connects: []Connection{{Kind: ConnWay, ID: name, Role: RoleIsWay}},
			})
		}
		out = append(out, group)
	}

	return out
}

// wayKeeps says what a way keeps.
func wayKeeps(w dungeonspec.WaySpec) string {
	if len(w.KeepFaces) > 0 {
		faces := make([]string, len(w.KeepFaces))
		for i, f := range w.KeepFaces {
			faces[i] = fmt.Sprint(f)
		}

		return "it keeps every die showing " + strings.Join(faces, " or ") + ", and tops up with the best die only when the game requires more kept"
	}

	return "it keeps the way " + quote(w.Keep) + " does"
}

// wayWatches says when a way watches: nothing for a way that never does.
func wayWatches(w *dungeonspec.WatchSpec) string {
	switch {
	case w == nil:
		return ""
	case w.Always:
		return ", and it watches every hand"
	}

	return ", and it watches when the pot is at least " + w.PotAtLeast
}

// wayTurns says what a way does with a die: nothing for a way that never turns.
func wayTurns(turn string) string {
	if turn == "" {
		return ""
	}

	return ", and it turns its worst die"
}
