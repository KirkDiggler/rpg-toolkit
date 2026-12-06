// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// table_move.go is the table move as an author writes it (rpg-project#1562,
// ruling 21 on rpg-project#851): `keep`, `turn` and `watch` on a row of a list
// a `dealt` or `rolled` step picks.
//
// THE WORDS ARE CARRIED, NEVER READ. Which dice a keep means is tableplay's;
// this dialect knows only the shape of the words and the names the table hands
// a row's `number:` condition.

// MoveTurnWords is every word `turn` may be. It MIRRORS tableplay's turn
// words (`worst`), the way [TableNumbers] mirrors the numbers: this module
// cannot import the rulebook that owns them, and a test in the session pins the
// two equal.
var MoveTurnWords = []string{"worst"}

// MoveNumbers is every fixed number name a table hands a row of a list of
// moves, sorted. Beside them the table hands `showing.<face>`: how many dice
// show that face ([MoveShowingPrefix]). It MIRRORS tableplay's handed numbers.
var MoveNumbers = []string{"best_showing", "dice_left", "kept", "pot", "roll", "stake", "turns_left"}

// MoveShowingPrefix is the prefix of the number that counts the dice showing
// one face: `showing.3` is how many dice show a 3.
const MoveShowingPrefix = "showing."

// isMoveNumber reports whether a name is one a table hands a list of moves.
func isMoveNumber(name string) bool {
	if slices.Contains(MoveNumbers, name) {
		return true
	}
	face, found := strings.CutPrefix(name, MoveShowingPrefix)
	if !found {
		return false
	}
	n, err := strconv.Atoi(face)

	return err == nil && n >= 1 && strconv.Itoa(n) == face
}

// moveNumbers refuses a `number: { name }`, anywhere in a row's `when`, in a
// list of moves, whose name is not one the table hands.
func (g *grammar) moveNumbers(at string, list WhenListSpec) {
	for i := range list {
		for w := &list[i]; w != nil; w = w.Not {
			if w.Number == nil || w.Number.Name == "" || isMoveNumber(w.Number.Name) {
				continue
			}
			g.fail(at+".when", "`number: %s` is not a number a table hands a move: they are %s, and %sN for the dice showing face N (line %d)",
				w.Number.Name, strings.Join(MoveNumbers, ", "), MoveShowingPrefix, w.Line)
		}
	}
}

// moveShape judges a move's own words: `keep` names one rule with a count of
// at least 1 or at least one face, and `turn` is a word the table turns by.
func (g *grammar) moveShape(at string, entry AnswerSpec) {
	if entry.Turn != nil && !slices.Contains(MoveTurnWords, strings.TrimSpace(*entry.Turn)) {
		g.fail(at+".turn", "%q is not a way to turn a die: they are %s (line %d)",
			*entry.Turn, strings.Join(MoveTurnWords, ", "), entry.Line)
	}
	k := entry.Keep
	if k == nil {
		return
	}
	switch {
	case k.Best != nil && *k.Best < 1:
		g.fail(at+".keep.best", "`best` keeps at least one die: %d keeps none (line %d)", *k.Best, entry.Line)
	case k.BestScores != nil && *k.BestScores < 1:
		g.fail(at+".keep.best_scores", "`best_scores` counts from the best score: %d is not one (line %d)", *k.BestScores, entry.Line)
	case k.Faces != nil && len(k.Faces) == 0:
		g.fail(at+".keep.faces", "`faces` names no face (line %d)", entry.Line)
	}
	for _, face := range k.Faces {
		if face < 1 {
			g.fail(at+".keep.faces", "a face is a number from 1: %d is not one (line %d)", face, entry.Line)
		}
	}
}

// moveOf is the move a row writes, nil when it writes none.
func moveOf(entry AnswerSpec) *behavior.Move {
	if entry.Keep == nil && entry.Turn == nil && entry.Watch == nil {
		return nil
	}
	out := &behavior.Move{}
	if entry.Keep != nil {
		out.Keep = &behavior.Keep{Faces: slices.Clone(entry.Keep.Faces)}
		if entry.Keep.Best != nil {
			out.Keep.Best = *entry.Keep.Best
		}
		if entry.Keep.BestScores != nil {
			out.Keep.BestScores = *entry.Keep.BestScores
		}
		if entry.Keep.Faces == nil {
			out.Keep.Faces = nil
		}
	}
	if entry.Turn != nil {
		out.Turn = strings.TrimSpace(*entry.Turn)
	}
	if entry.Watch != nil {
		watch := *entry.Watch
		out.Watch = &watch
	}

	return out
}

// moveListsOf is every list a routine's steps on a table beat pick, by name.
// A recipe that does not decode names none: its own refusal comes elsewhere.
func moveListsOf(def BehaviorDefinitionSpec) map[string]bool {
	if def.Recipe == nil {
		return nil
	}
	var recipe machine.Recipe
	if err := decodeBehaviorValue(def.Recipe, &recipe); err != nil {
		return nil
	}
	out := map[string]bool{}
	for _, state := range recipe.States {
		for _, transition := range state.Transitions {
			if transition.On != encounter.TableBeatDealt && transition.On != encounter.TableBeatRolled {
				continue
			}
			for _, act := range transition.Do {
				if act.Pick != "" {
					out[act.Pick] = true
				}
			}
		}
	}

	return out
}
