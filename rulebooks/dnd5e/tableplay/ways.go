// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
)

// Way is what a seat chooses to do for a decision: a named, small rule with no
// opinion about who uses it. The one decision today is how a guard keeps the
// dice it rolled, and there a way reads the dice showing: "best" means the
// lowest score when Rules.Low is set, otherwise the highest; ties go to the
// lower index; picks are indexes into the faces showing, ascending. A later
// decision (whether to watch, whether to turn a die) is asked through the same
// door and answered by a name the same way.
type Way string

const (
	// WayBestTwo is how every guard has kept since the table began: keep every
	// face that scores the best or the second-best distinct score the die can
	// have; if none, the single best face; then top up with the best faces not
	// yet kept until min(KeepAtLeast, showing) are kept.
	WayBestTwo Way = "best-two"
	// WayCareful keeps every face that scores one of the best three distinct
	// scores; if none, the single best face; then tops up the same way. It
	// locks more dice in. The set of ways is the lead's placeholder.
	WayCareful Way = "careful"
	// WayReckless keeps only the min(KeepAtLeast, showing) best faces and rolls
	// the rest again. The set of ways is the lead's placeholder.
	WayReckless Way = "reckless"
)

// Ways lists every way, sorted, for a read-back to name.
func Ways() []Way {
	ways := []Way{WayBestTwo, WayCareful, WayReckless}
	sort.Slice(ways, func(i, j int) bool { return ways[i] < ways[j] })

	return ways
}

// waysPicks is the picks a way makes of the faces showing. An unknown way is
// ErrUnknownWay.
func waysPicks(way Way, rules tablegame.Rules, showing []int) ([]int, error) {
	switch way {
	case WayBestTwo:
		return guardPicks(rules, showing), nil
	case WayCareful:
		return carefulPicks(rules, showing), nil
	case WayReckless:
		return recklessPicks(rules, showing), nil
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownWay, way)
	}
}

// carefulPicks keeps every face that scores one of the best three distinct
// scores, the single best face when none does, and tops up to the game's least.
func carefulPicks(rules tablegame.Rules, showing []int) []int {
	return keepBest(rules, showing, 3)
}

// recklessPicks keeps only the least the game requires: the min(KeepAtLeast,
// showing) best faces, ties to the lower index, ascending.
func recklessPicks(rules tablegame.Rules, showing []int) []int {
	if len(showing) == 0 {
		return nil
	}
	need := min(rules.KeepAtLeast, len(showing))
	picked := make([]bool, len(showing))
	for n := 0; n < need; n++ {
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
		picked[best] = true
	}
	picks := make([]int, 0, need)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}

	return picks
}

// WayDef is a way of playing the author defines on a game, under a name of the
// author's own. Today it is a keep rule and nothing else, and EXACTLY ONE of
// its two fields is set:
//
//   - Keep names a built-in keep rule (best-two, careful, reckless), so an
//     authored way can be "careful, under another name" and later gain a watch
//     or a turn the built-in never has.
//   - KeepFaces are the author's own faces: keep every die showing one of them.
//     "Sometimes only the 3s, sometimes only the 1s." They are FACES of the
//     game's die, never scores: on a die whose face 3 scores 0, `[3]` keeps the
//     threes.
//
// Two fields and not one string, because a rule named by word and a rule made
// of faces are different kinds of thing, and a single field would have to
// parse a word out of a list. The way itself has no chance in it.
type WayDef struct {
	Keep      Way   `json:"keep,omitempty"`
	KeepFaces []int `json:"keep_faces,omitempty"`

	// Watch is when a guard playing this way watches the hand, and nil is
	// never (the built-in ways never watch). Omitted when nil.
	Watch *WatchDef `json:"watch,omitempty"`

	// Turn is whether, and how, a guard playing this way turns a die under his
	// cup before he shows it: empty is never (the built-in ways never turn),
	// [TurnWorst] the one word there is. Omitted when empty.
	Turn string `json:"turn,omitempty"`
}

// TurnWorst turns the worst-scoring die rolled to the best-scoring face, once
// per roll, within the cheat's UsesPerHand. Ties between dice go to the lower
// index, ties between faces to the lower face, and a die that is already as
// good as the best face is nothing to improve: no turn, no roll, no trace.
const TurnWorst = "worst"

// turnWords are the words a way's Turn may be.
func turnWords() []string { return []string{TurnWorst} }

// WatchDef is when a way watches: always, or when the pot at the guard's
// decision (before his first roll of the hand) is at least PotAtLeast copper.
// Exactly one is set. The way itself has no chance in it.
type WatchDef struct {
	Always     bool `json:"always,omitempty"`
	PotAtLeast int  `json:"pot_at_least,omitempty"`
}

// watches reports whether the way watches a hand whose pot is pot.
func (d WatchDef) watches(pot int) bool {
	return d.Always || pot >= d.PotAtLeast
}

// checkWays refuses a way the game cannot define: a name that is blank or a
// built-in's, a rule that is neither or both, a rule that is not a built-in,
// and faces that are empty, repeated or not faces of the game's die.
func checkWays(g Game) error {
	names := make([]string, 0, len(g.Ways))
	for name := range g.Ways {
		names = append(names, string(name))
	}
	sort.Strings(names)
	for _, n := range names {
		name, def := Way(n), g.Ways[Way(n)]
		switch {
		case name == "":
			return fmt.Errorf("%w: a way has no name", ErrBadSettings)
		case slices.Contains(Ways(), name):
			return fmt.Errorf("%w: way %q is a built-in way and exists without a definition: give an authored way a name of its own", ErrBadSettings, name)
		case def.Keep != "" && def.KeepFaces != nil:
			return fmt.Errorf("%w: way %q names both a keep rule and keep faces: write one", ErrBadSettings, name)
		case def.Keep == "" && def.KeepFaces == nil:
			return fmt.Errorf("%w: way %q has no keep rule: write `keep` (one of %s) or `keep_faces`", ErrBadSettings, name, builtInList())
		case def.Keep != "" && !slices.Contains(Ways(), def.Keep):
			return fmt.Errorf("%w: way %q keeps by %q, which is not a keep rule: they are %s", ErrBadSettings, name, def.Keep, builtInList())
		case def.KeepFaces != nil && len(def.KeepFaces) == 0:
			return fmt.Errorf("%w: way %q has no keep faces: list at least one, or write `keep`", ErrBadSettings, name)
		}
		if def.Turn != "" {
			switch {
			case !slices.Contains(turnWords(), def.Turn):
				return fmt.Errorf("%w: way %q turns %q, which is not a way to turn: they are %s", ErrBadSettings, name, def.Turn, strings.Join(turnWords(), ", "))
			case !slices.ContainsFunc(g.Cheats, func(c Cheat) bool { return c.Kind == cheatKindTurn }):
				return fmt.Errorf("%w: way %q turns a die, and game %q defines no cheat of kind %q to turn with", ErrBadSettings, name, g.ID, cheatKindTurn)
			}
		}
		if def.Watch != nil {
			switch w := *def.Watch; {
			case w.Always && w.PotAtLeast != 0:
				return fmt.Errorf("%w: way %q watches both always and by the pot: write one", ErrBadSettings, name)
			case !w.Always && w.PotAtLeast == 0:
				return fmt.Errorf("%w: way %q has a watch that says nothing: write `always` or a pot of at least 1 copper", ErrBadSettings, name)
			case w.PotAtLeast < 0:
				return fmt.Errorf("%w: way %q watches at a pot of at least %d copper, which is less than nothing: write 1 or more", ErrBadSettings, name, w.PotAtLeast)
			}
		}
		for i, face := range def.KeepFaces {
			if face < 1 || face > g.Rules.Sides {
				return fmt.Errorf("%w: way %q keeps face %d, which is not a face of the die: they are 1 to %d", ErrBadSettings, name, face, g.Rules.Sides)
			}
			if slices.Contains(def.KeepFaces[:i], face) {
				return fmt.Errorf("%w: way %q lists face %d twice", ErrBadSettings, name, face)
			}
		}
	}

	return nil
}

func builtInList() string {
	words := make([]string, 0, 3)
	for _, w := range Ways() {
		words = append(words, string(w))
	}

	return strings.Join(words, ", ")
}

// knowsWay reports whether a way is one a guard may play at this game: a
// built-in, or one the game defines.
func (g Game) knowsWay(way Way) bool {
	if slices.Contains(Ways(), way) {
		return true
	}
	_, ok := g.Ways[way]

	return ok
}

// picksFor is the picks a way makes of the faces showing at this game: a
// built-in by its rule, an authored way by its own. A way neither is
// ErrUnknownWay.
//
// KEPT NOTHING IS NOT A MOVE THE GAME HAS: a player must keep at least
// min(KeepAtLeast, faces showing) dice from every roll (tablegame.Keep refuses
// fewer), so a guard cannot keep nothing either. When the author's faces
// match fewer dice than that, the guard tops up exactly as every built-in
// does: the best-scoring faces not yet kept, ties to the lower index.
func (g Game) picksFor(way Way, showing []int) ([]int, error) {
	def, authored := g.Ways[way]
	if !authored {
		return waysPicks(way, g.Rules, showing)
	}
	if def.Keep != "" {
		return waysPicks(def.Keep, g.Rules, showing)
	}

	return keepFacesPicks(g.Rules, showing, def.KeepFaces), nil
}

// keepFacesPicks keeps every die showing one of the faces, then tops up to
// the least the game requires with the best-scoring dice not yet kept.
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
	for count < min(rules.KeepAtLeast, len(showing)) {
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
		picked[best] = true
		count++
	}
	picks := make([]int, 0, count)
	for i, ok := range picked {
		if ok {
			picks = append(picks, i)
		}
	}

	return picks
}
