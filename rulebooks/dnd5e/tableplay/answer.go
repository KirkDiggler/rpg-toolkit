// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// answer.go is WHAT A GUARD'S ANSWER SAYS, in the table's own words.
//
// The host carries an answer as opaque bytes and never reads them. This file
// is the only reader: it decodes the bytes, writes them back canonically,
// judges them against a game, says them in words, and turns them into picks.
//
// An answer has exactly one keep form, an optional turn, and an optional
// watch; it says something.

// TurnWorst turns the worst-scoring die rolled to the best-scoring face, once
// per ask, within the game's `<name>-uses` score. Ties between dice go to the lower
// index, ties between faces to the lower face, and a die already as good as
// the best face is nothing to improve: no turn, no roll, no trace.
const TurnWorst = "worst"

// turnWords are the words an answer's turn may be.
func turnWords() []string { return []string{TurnWorst} }

// Answer is a guard's answer as the table writes it: the keys an author puts
// on a row, in this order, each omitted when empty.
type Answer struct {
	// Keep says which dice are kept. Nil keeps by no rule of this answer.
	Keep *KeepRule `json:"keep,omitempty"`
	// Turn is how a die under the cup is turned: [TurnWorst]. Empty turns
	// nothing.
	Turn string `json:"turn,omitempty"`
	// Watch says he watches the hand. False says nothing.
	Watch bool `json:"watch,omitempty"`
}

// KeepRule is which dice an answer keeps: EXACTLY ONE of its three fields is set.
type KeepRule struct {
	// Best keeps the best N dice showing, never fewer than the game requires.
	Best int `json:"best,omitempty"`
	// BestScores keeps every die that scores one of the best K distinct scores
	// the die can have (the guard's default is best_scores 2).
	BestScores int `json:"best_scores,omitempty"`
	// Faces keeps every die showing one of these faces of the game's die. They
	// are faces, never scores: on a die whose face 3 scores 0, `[3]` keeps the
	// threes. Written ascending.
	Faces []int `json:"faces,omitempty"`
}

// keepWire is Keep as it is read: a pointer for each part, so a written zero
// is told from an omitted one.
type keepWire struct {
	Best       *int  `json:"best"`
	BestScores *int  `json:"best_scores"`
	Faces      []int `json:"faces"`
}

// answerWire is Answer as it is read.
type answerWire struct {
	Keep  *keepWire `json:"keep"`
	Turn  string    `json:"turn"`
	Watch bool      `json:"watch"`
}

// DecodeAnswer reads the keys an author wrote on a row, as one JSON object,
// and writes the answer back canonically: fixed key order, faces ascending,
// nothing empty, no spaces. Two spellings of one answer give identical
// bytes. A refusal is a sentence wrapping [ErrBadAnswer].
//
// It judges the answer's shape only; whether a face is on the game's die is
// [CheckAnswer]'s, because only a game knows its die.
func DecodeAnswer(raw []byte) (json.RawMessage, error) {
	a, err := readAnswer(raw)
	if err != nil {
		return nil, err
	}
	out, err := json.Marshal(a)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrBadAnswer, err.Error())
	}

	return out, nil
}

// readAnswer is the strict reading shared by every use of an answer's bytes.
func readAnswer(raw []byte) (Answer, error) {
	if !jsontext.Value(raw).IsValid() {
		return Answer{}, fmt.Errorf("%w: it is not one valid JSON value (a repeated key is refused too)", ErrBadAnswer)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var wire answerWire
	if err := dec.Decode(&wire); err != nil {
		return Answer{}, fmt.Errorf("%w: write `keep`, `turn` and `watch` and nothing else (%s)", ErrBadAnswer, err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Answer{}, fmt.Errorf("%w: it is more than one value", ErrBadAnswer)
	}
	a := Answer{Turn: wire.Turn, Watch: wire.Watch}
	if wire.Turn != "" && !slices.Contains(turnWords(), wire.Turn) {
		return Answer{}, fmt.Errorf("%w: %q is not a way to turn a die: they are %s",
			ErrBadAnswer, wire.Turn, strings.Join(turnWords(), ", "))
	}
	if wire.Keep != nil {
		k, err := readKeep(wire.Keep)
		if err != nil {
			return Answer{}, err
		}
		a.Keep = k
	}
	if a.Keep == nil && a.Turn == "" && !a.Watch {
		return Answer{}, fmt.Errorf("%w: it says nothing: write `keep`, `turn` or `watch`", ErrBadAnswer)
	}

	return a, nil
}

// readKeep refuses a keep that names no rule or more than one, a count below
// 1, and a list of faces that is empty or says a face twice.
func readKeep(w *keepWire) (*KeepRule, error) {
	named := 0
	for _, set := range []bool{w.Best != nil, w.BestScores != nil, w.Faces != nil} {
		if set {
			named++
		}
	}
	if named != 1 {
		return nil, fmt.Errorf("%w: `keep` names %d rules; it names exactly one of `best`, `best_scores` or `faces`",
			ErrBadAnswer, named)
	}
	k := &KeepRule{}
	switch {
	case w.Best != nil:
		if *w.Best < 1 {
			return nil, fmt.Errorf("%w: `keep` `best` counts dice: %d is below 1", ErrBadAnswer, *w.Best)
		}
		k.Best = *w.Best
	case w.BestScores != nil:
		if *w.BestScores < 1 {
			return nil, fmt.Errorf("%w: `keep` `best_scores` counts scores: %d is below 1", ErrBadAnswer, *w.BestScores)
		}
		k.BestScores = *w.BestScores
	default:
		if len(w.Faces) == 0 {
			return nil, fmt.Errorf("%w: `keep` `faces` names no face", ErrBadAnswer)
		}
		faces := slices.Clone(w.Faces)
		slices.Sort(faces)
		if len(slices.Compact(slices.Clone(faces))) != len(faces) {
			return nil, fmt.Errorf("%w: `keep` `faces` lists a face twice", ErrBadAnswer)
		}
		k.Faces = faces
	}

	return k, nil
}

// CheckAnswer judges an answer against a game: a face must be on its die, a
// count must be in range, and a turn needs a cheat of the turn kind the game
// defines. It returns [ErrBadAnswer] with the reason, and nil for an answer
// the game can carry out.
func CheckAnswer(game Game, raw json.RawMessage) error {
	a, err := readAnswer(raw)
	if err != nil {
		return err
	}
	rules := game.Rules
	if k := a.Keep; k != nil {
		switch {
		case k.Best > rules.Dice:
			return fmt.Errorf("%w: `keep` the best %d dice, and the game has %d", ErrBadAnswer, k.Best, rules.Dice)
		case k.BestScores > rules.Sides:
			return fmt.Errorf("%w: `keep` the best %d scores, and the die has %d faces", ErrBadAnswer, k.BestScores, rules.Sides)
		}
		for _, face := range k.Faces {
			if face < 1 || face > rules.Sides {
				return fmt.Errorf("%w: `keep` face %d is not a face of the die: they are 1 to %d",
					ErrBadAnswer, face, rules.Sides)
			}
		}
	}
	if a.Turn != "" && !slices.ContainsFunc(game.Cheats, func(c Cheat) bool { return c.Kind == cheatKindTurn }) {
		return fmt.Errorf("%w: it turns a die, and game %q defines no cheat of kind %q to turn with",
			ErrBadAnswer, game.ID, cheatKindTurn)
	}

	return nil
}

// AnswerOpen says whether an answer is open, from the answer and the numbers
// the table handed with the telling and nothing else: a turn is open only
// while `turns_left` is above zero; a keep and a watch are always open. Bytes
// that cannot be read are closed.
func AnswerOpen(raw json.RawMessage, numbers map[string]int) bool {
	a, err := readAnswer(raw)
	if err != nil {
		return false
	}

	return a.Turn == "" || numbers[NumberTurnsLeft] > 0
}

// AnswerWords says an answer as a clause that follows the creature, in full
// and folded: a lower-case verb phrase with no subject and no trailing stop.
func AnswerWords(raw json.RawMessage) (full, folded string, err error) {
	a, err := readAnswer(raw)
	if err != nil {
		return "", "", err
	}
	var fulls, folds []string
	if a.Watch {
		fulls = append(fulls, "watches the hand")
		folds = append(folds, "watches the hand")
	}
	if a.Turn == TurnWorst {
		fulls = append(fulls, "turns the worst die under the cup to the best face")
		folds = append(folds, "turns the worst die")
	}
	if k := a.Keep; k != nil {
		switch {
		case k.Best == 1:
			fulls = append(fulls, "keeps the best die showing and rolls the rest again")
			folds = append(folds, "keeps the best die")
		case k.Best > 1:
			fulls = append(fulls, fmt.Sprintf("keeps the best %d dice showing and rolls the rest again", k.Best))
			folds = append(folds, fmt.Sprintf("keeps the best %d dice", k.Best))
		case k.BestScores > 0:
			fulls = append(fulls, fmt.Sprintf("keeps every die at the best %d %s a die can score, or the best die when none is",
				k.BestScores, plural(k.BestScores, "score", "scores")))
			folds = append(folds, fmt.Sprintf("keeps the best %d %s", k.BestScores, plural(k.BestScores, "score", "scores")))
		default:
			faces := make([]string, len(k.Faces))
			for i, f := range k.Faces {
				faces[i] = strconv.Itoa(f)
			}
			list := joinOr(faces)
			fulls = append(fulls, "keeps every die showing "+list+" and rolls the rest again")
			folds = append(folds, "keeps every die showing "+list)
		}
	}

	return strings.Join(fulls, ", then "), strings.Join(folds, ", then "), nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}

	return many
}

// joinOr writes a list the way a sentence does: "a", "a or b", "a, b or c".
func joinOr(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}

	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

// keepPicks is the picks an answer's keep makes of the faces showing: indexes
// into showing, ascending, never fewer than the game requires.
func keepPicks(rules tablegame.Rules, showing []int, k *KeepRule) []int {
	switch {
	case k.Best != 0:
		return bestDicePicks(rules, showing, k.Best)
	case k.BestScores != 0:
		return keepBest(rules, showing, k.BestScores)
	default:
		return keepFacesPicks(rules, showing, k.Faces)
	}
}

// bestDicePicks keeps the n best dice showing, ties to the lower index, and
// never fewer than the game requires.
func bestDicePicks(rules tablegame.Rules, showing []int, n int) []int {
	if len(showing) == 0 {
		return nil
	}
	need := min(max(n, keepFloor(rules.KeepAtLeast, len(showing))), len(showing))
	picked := make([]bool, len(showing))
	for count := 0; count < need; count++ {
		picked[bestUnkept(rules, showing, picked)] = true
	}

	return pickedIndexes(picked, need)
}

// keepFacesPicks keeps every die showing one of the faces, then tops up to
// the least the game requires with the best-scoring dice not yet kept.
//
// KEPT NOTHING IS NOT A MOVE THE GAME HAS: a player must keep at least
// min(KeepAtLeast, faces showing) dice from every roll (tablegame.Keep
// refuses fewer), so a guard cannot keep nothing either.
func keepFacesPicks(rules tablegame.Rules, showing []int, faces []int) []int {
	if len(showing) == 0 {
		return nil
	}
	picked := make([]bool, len(showing))
	count := 0
	for i, face := range showing {
		if slices.Contains(faces, face) {
			picked[i] = true
			count++
		}
	}
	for count < keepFloor(rules.KeepAtLeast, len(showing)) {
		picked[bestUnkept(rules, showing, picked)] = true
		count++
	}

	return pickedIndexes(picked, count)
}

// bestUnkept is the index of the best-scoring die not yet picked, the lower
// index on a tie.
func bestUnkept(rules tablegame.Rules, showing []int, picked []bool) int {
	best := -1
	for i, face := range showing {
		if picked[i] {
			continue
		}
		if best < 0 {
			best = i
			continue
		}
		a, b := rules.FaceScores[face-1], rules.FaceScores[showing[best]-1]
		if (rules.Low && a < b) || (!rules.Low && a > b) {
			best = i
		}
	}

	return best
}

func pickedIndexes(picked []bool, count int) []int {
	picks := make([]int, 0, count)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}

	return picks
}
