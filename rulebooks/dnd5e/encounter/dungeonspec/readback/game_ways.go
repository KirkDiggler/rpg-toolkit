// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// ConnWay is the kind of a connection naming a game's way of playing by its
// name. It is `game-way`, not `way`: `way` already means a passage between
// places (hubs.go, ways.go), which a studio follows as a link. On
// a way's own statement (role `is`, or `is-built-in`) and on a row that plays
// it (role `plays`), so one name joins the row to the way. A name is a game's
// own: the way's statement is about that game.
const ConnWay = "game-way"

// The roles of a [ConnWay] connection.
const (
	RoleIsWay        = "is"
	RoleIsBuiltInWay = "is-built-in"
	RolePlays        = "plays"
)

// builtInWayWords is, for each built-in way, what it keeps, said from the
// rulebook's own rule (tableplay/ways.go and guard.go) in the game's own terms:
// its faces, best first, and the fewest dice it keeps. A built-in with no words
// is said as unsaid, never left out (see the pin in game_ways_internal_test.go).
var builtInWayWords = map[string]func(g dungeonspec.GameSpec) string{
	"best-two": func(g dungeonspec.GameSpec) string {
		return keepsBestFaces(g, 2, "two") + ". It is how a guard plays when no `play:` row says otherwise"
	},
	"careful": func(g dungeonspec.GameSpec) string { return keepsBestFaces(g, 3, "three") },
	"reckless": func(g dungeonspec.GameSpec) string {
		if g.KeepAtLeast <= 1 {
			return "it keeps only its best die and rolls the rest again"
		}

		// The rule keeps min(keepAtLeast, dice showing).
		return fmt.Sprintf("it keeps only its best %d dice, or all it has showing if fewer, and rolls the rest again", g.KeepAtLeast)
	},
}

// keepsBestFaces says what a way that keeps every die at the k best scores
// does (keepBest in tableplay): the faces of those scores, best first in the
// game's own order, then its one best die if none shows, and the top-up when
// the game keeps more than one die. When ties make the faces more than k, the
// words say scores, not faces.
func keepsBestFaces(g dungeonspec.GameSpec, k int, word string) string {
	faces, scores := bestFaces(g.FaceScores, g.Wins == "low", k)
	var s string
	switch {
	case scores < k && len(faces) > 0:
		// Fewer different scores than the way counts: every face is at one of
		// them, so every die is kept and there is nothing to top up.
		return "it keeps every die, as this game's faces have only " + numberWord(scores) + " different " + pluralWord(scores, "score", "scores")
	case len(faces) == 0:
		s = "it keeps every die showing one of the " + word + " best scores the die can show, or its one best die if none does"
	case len(faces) == k && scores == k:
		s = fmt.Sprintf("it keeps every die showing %s, the %s best faces in this game, or its one best die if none does", orList(faces), word)
	default:
		s = fmt.Sprintf("it keeps every die showing %s, the faces with the %s best scores in this game, or its one best die if none does", orList(faces), word)
	}
	if g.KeepAtLeast > 1 {
		// The rule tops up to min(keepAtLeast, dice showing).
		s += fmt.Sprintf(", and then tops up with its best remaining dice until %d are kept, or all it has showing if fewer", g.KeepAtLeast)
	}

	return s
}

// numberWord is a small count in words.
func numberWord(n int) string {
	words := []string{"no", "one", "two", "three"}
	if n < len(words) {
		return words[n]
	}

	return fmt.Sprint(n)
}

func pluralWord(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}

// bestFaces is the faces at the k best distinct scores, best score first and
// faces in ascending order within a score, and how many distinct scores that
// was. A die has its faces numbered from 1; scores[i] is face i+1's.
func bestFaces(scores []int, low bool, k int) (faces []int, used int) {
	distinct := slices.Clone(scores)
	sort.Ints(distinct)
	distinct = slices.Compact(distinct)
	if !low {
		slices.Reverse(distinct)
	}
	if len(distinct) > k {
		distinct = distinct[:k]
	}
	for _, score := range distinct {
		for i, sc := range scores {
			if sc == score {
				faces = append(faces, i+1)
			}
		}
	}

	return faces, len(distinct)
}

// orList writes numbers as "3", "3 or 1", "3, 1 or 2".
func orList(n []int) string {
	words := make([]string, len(n))
	for i, v := range n {
		words[i] = fmt.Sprint(v)
	}
	if len(words) == 1 {
		return words[0]
	}

	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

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
				Sentence: fmt.Sprintf("%s has a way of playing named %s, built into the table rules: %s", game.Name, quote(name), words(game)),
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
