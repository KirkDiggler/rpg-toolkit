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

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// answer.go is WHAT A GUARD'S ANSWER SAYS, in the table's own words.
//
// The host carries an answer as opaque bytes and never reads them. This file
// is the only reader: it decodes the bytes, writes them back canonically,
// judges them against a game, says them in words, and turns them into picks.
//
// An answer has exactly one keep form, an optional turn, and an optional
// watch; it says something.

// The picks a row's make may name, and what each chooses: the die by the value
// of the face it shows (ties to the lower index), or, for any, the first die not
// already showing one of the faces the row turns to.
const (
	// PickHighest makes the move on the die showing the highest value.
	PickHighest = "highest"
	// PickLowest makes the move on the die showing the lowest value.
	PickLowest = "lowest"
	// PickAny makes the move on the first die not already showing a face of `to`.
	PickAny = "any"
)

// pickWords are the picks a row may make, in the order they are named.
func pickWords() []string { return []string{PickHighest, PickLowest, PickAny} }

// Answer is a guard's answer as the table writes it: the keys an author puts
// on a row, in this order, each omitted when empty.
type Answer struct {
	// Keep says which dice are kept. Nil keeps by no rule of this answer.
	Keep *KeepRule `json:"keep,omitempty"`
	// Make is the one face-turning move he makes, by its name, with his own pick
	// and faces (no wider than the move allows). Nil makes none.
	Make map[string]MakeRule `json:"make,omitempty"`
	// Watch says he watches the hand. False says nothing.
	Watch bool `json:"watch,omitempty"`
}

// MakeRule is how a row makes a move. On a face-turning move: which die (Pick) and
// the faces it turns it to (To, in the author's order: the first one the die is
// not already showing is the one it takes). On a move the game's own Play makes
// (it moves no piece) the body is empty, `{}`: the move is the whole choice.
type MakeRule struct {
	Pick string `json:"pick,omitempty"`
	To   []int  `json:"to,omitempty"`
}

// makeWire is a MakeRule as it is read.
type makeWire struct {
	Pick string `json:"pick"`
	To   []int  `json:"to"`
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
	Keep  *keepWire           `json:"keep"`
	Turn  string              `json:"turn"`
	Make  map[string]makeWire `json:"make"`
	Watch bool                `json:"watch"`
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
		return Answer{}, fmt.Errorf("%w: write `keep`, `make` and `watch` and nothing else (%s)", ErrBadAnswer, err.Error())
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Answer{}, fmt.Errorf("%w: it is more than one value", ErrBadAnswer)
	}
	if wire.Turn != "" {
		return Answer{}, fmt.Errorf("%w: `turn: %s` is not a key any more: name the move and say which die and which faces: "+
			"`make: { <move>: { pick: <highest when low wins>, to: [<best face>] } }`", ErrBadAnswer, wire.Turn)
	}
	a := Answer{Watch: wire.Watch}
	if wire.Make != nil {
		m, err := readMake(wire.Make)
		if err != nil {
			return Answer{}, err
		}
		a.Make = m
	}
	if wire.Keep != nil {
		k, err := readKeep(wire.Keep)
		if err != nil {
			return Answer{}, err
		}
		a.Keep = k
	}
	if a.Keep == nil && a.Make == nil && !a.Watch {
		return Answer{}, fmt.Errorf("%w: it says nothing: write `keep`, `make` or `watch`", ErrBadAnswer)
	}

	return a, nil
}

// readMake refuses a make that names no move or more than one, a pick that is
// not one of [pickWords], and a list of faces that is empty or says a face
// twice, or that comes without its pick or the pick without its faces; the empty
// body is allowed (a move Play makes). The faces keep the author's order.
func readMake(w map[string]makeWire) (map[string]MakeRule, error) {
	if len(w) != 1 {
		return nil, fmt.Errorf("%w: `make` names %d moves; it names exactly one", ErrBadAnswer, len(w))
	}
	out := map[string]MakeRule{}
	for move, r := range w {
		switch {
		case r.Pick == "" && len(r.To) == 0:
			// the empty body: a move Play makes, judged against the game (checkMake)
		case r.Pick == "":
			return nil, fmt.Errorf("%w: `make` %s needs a `pick`: %s", ErrBadAnswer, move, strings.Join(pickWords(), ", "))
		case !slices.Contains(pickWords(), r.Pick):
			return nil, fmt.Errorf("%w: %q is not a pick: they are %s", ErrBadAnswer, r.Pick, strings.Join(pickWords(), ", "))
		case len(r.To) == 0:
			return nil, fmt.Errorf("%w: `make` %s needs `to`: the faces it turns the die to", ErrBadAnswer, move)
		case len(slices.Compact(slices.Sorted(slices.Values(r.To)))) != len(r.To):
			return nil, fmt.Errorf("%w: `make` %s `to` lists a face twice", ErrBadAnswer, move)
		}
		out[move] = MakeRule{Pick: r.Pick, To: slices.Clone(r.To)}
	}

	return out, nil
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
// count must be in range, and a make must be a face-turning move the game has,
// with a pick and faces the move allows. It returns [ErrBadAnswer] with the reason, and nil for an answer
// the game can carry out.
func CheckAnswer(game Game, raw json.RawMessage) error { return checkAnswer(game, nil, raw) }

// checkAnswer is CheckAnswer with the rules a table already holds for the game
// (nil builds them for a make that needs them): a table's own go judges a
// guard's answer against the rules it opened, not against a second build.
func checkAnswer(game Game, held *handplay.Rules, raw json.RawMessage) error {
	a, err := readAnswer(raw)
	if err != nil {
		return err
	}
	rules := factsOf(game).Rules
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
	for move, rule := range a.Make {
		if err := checkMake(game, held, move, rule); err != nil {
			return err
		}
	}

	return nil
}

// checkMake judges a row's make against the game's own rules for the move. A
// face-turning move is judged by the rules a turn is judged by: the row's pick
// one the move allows (a move that picks `any` allows every pick), its faces
// among the move's (no list allows every face of the die). A move the game's
// own Play makes (it moves no piece and asks a request, in a game with no pieces)
// takes the empty body and nothing else: it moves no piece. A move the game does
// not list is refused by name, listing the moves a row may name.
func checkMake(game Game, held *handplay.Rules, move string, rule MakeRule) error {
	facts := factsOf(game)
	rules := held
	if rules == nil {
		built, err := rulesOf(Settings{Game: game})
		if err != nil {
			return fmt.Errorf("%w: game %q cannot be played: %s", ErrBadAnswer, game.ID, err.Error())
		}
		rules = &built
	}
	if slices.ContainsFunc(rules.Verbs, func(v handplay.MoveVerbs) bool { return v.Verb == handplay.VerbTurn && v.Move == move }) {
		return checkMakeAgainst(rules.Verbs, game.ID, facts.Rules.Sides, move, rule)
	}
	settings := Settings{Game: game}
	if _, err := playableIn(settings, *rules, move); err == nil {
		if why, ok := guardMakes(*rules, move); !ok {
			return fmt.Errorf("%w: `make` %s is not a move a row can make: %s (a row may name: %s)",
				ErrBadAnswer, move, why, strings.Join(makeableMoves(settings, *rules), ", "))
		}
		if rule.Pick != "" || len(rule.To) > 0 {
			return fmt.Errorf("%w: `make` %s takes no pick and no faces: it moves no piece", ErrBadAnswer, move)
		}

		return nil
	}

	return fmt.Errorf("%w: `make` %q: game %q has no such move to make (it has: %s)",
		ErrBadAnswer, move, game.ID, strings.Join(makeableMoves(settings, *rules), ", "))
}

// makeableMoves is the moves a row may name at the game, in the game's own order:
// its face-turning moves and the moves Play makes.
func makeableMoves(settings Settings, rules handplay.Rules) []string {
	var out []string
	for _, m := range rules.Play.Moves {
		if slices.ContainsFunc(rules.Verbs, func(v handplay.MoveVerbs) bool { return v.Verb == handplay.VerbTurn && v.Move == m.Name }) {
			out = append(out, m.Name)
			continue
		}
		if _, err := playableIn(settings, rules, m.Name); err == nil {
			if _, ok := guardMakes(rules, m.Name); ok {
				out = append(out, m.Name)
			}
		}
	}

	return out
}

// checkMakeAgainst is checkMake over the verbs of a game's rules, for a move that
// turns a face.
func checkMakeAgainst(verbs []handplay.MoveVerbs, gameID string, sides int, move string, rule MakeRule) error {
	var turns []string
	var verb *handplay.MoveVerbs
	for i := range verbs {
		if verbs[i].Verb != handplay.VerbTurn {
			continue
		}
		turns = append(turns, verbs[i].Move)
		if verbs[i].Move == move {
			verb = &verbs[i]
		}
	}
	if verb == nil {
		return fmt.Errorf("%w: `make` %q: game %q has no such face-turning move (it has: %s)",
			ErrBadAnswer, move, gameID, strings.Join(turns, ", "))
	}
	if rule.Pick == "" {
		return fmt.Errorf("%w: `make` %s turns a face, and needs a pick and the faces (`pick` and `to`)", ErrBadAnswer, move)
	}
	if verb.Pick != handplay.PickAny && rule.Pick != verb.Pick {
		return fmt.Errorf("%w: `make` %s picks %s, and the move allows only %s",
			ErrBadAnswer, move, rule.Pick, verb.Pick)
	}
	for _, face := range rule.To {
		switch {
		case face < 1 || face > sides:
			return fmt.Errorf("%w: `make` %s turns to face %d, which is not a face of the die: they are 1 to %d",
				ErrBadAnswer, move, face, sides)
		case len(verb.Faces) > 0 && !slices.Contains(verb.Faces, face):
			return fmt.Errorf("%w: `make` %s turns to face %d, and the move turns only to %v",
				ErrBadAnswer, move, face, verb.Faces)
		}
	}

	return nil
}

// AnswerOpen says whether an answer is open, from the answer and the numbers
// the table handed with the telling and nothing else: a make is open while the
// move's own `<move>-uses` score is above zero (a move that holds no such
// score hands no number and is not limited); a keep and a watch are always
// open. Bytes that cannot be read are closed.
func AnswerOpen(raw json.RawMessage, numbers map[string]int) bool {
	a, err := readAnswer(raw)
	if err != nil {
		return false
	}

	for move := range a.Make {
		if left, limited := numbers[usesScore(move)]; limited && left <= 0 {
			return false
		}
	}

	return true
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
	for move, rule := range a.Make {
		if rule.Pick == "" {
			// a move Play makes: the move is the whole choice
			fulls = append(fulls, "makes "+move)
			folds = append(folds, "makes "+move)
			continue
		}
		faces := make([]string, len(rule.To))
		for i, f := range rule.To {
			faces[i] = strconv.Itoa(f)
		}
		on := "his " + rule.Pick + " die"
		if rule.Pick == PickAny {
			on = "a die"
		}
		fulls = append(fulls, fmt.Sprintf("makes %s on %s, to %s", move, on, joinOr(faces)))
		folds = append(folds, "makes "+move)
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
func keepPicks(rules diceFacts, showing []int, k *KeepRule) []int {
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
func bestDicePicks(rules diceFacts, showing []int, n int) []int {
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
// min(KeepAtLeast, faces showing) dice from every roll (the keep refuses
// fewer), so a guard cannot keep nothing either.
func keepFacesPicks(rules diceFacts, showing []int, faces []int) []int {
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
func bestUnkept(rules diceFacts, showing []int, picked []bool) int {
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
