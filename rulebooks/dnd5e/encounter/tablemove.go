// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// tablemove.go is the table move as it is saved and recorded
// (rpg-project#1562, ruling 21): the words a row carries when it answers what
// a creature does at a table game. THE ENCOUNTER CARRIES THEM VERBATIM and
// learns no dice rule: tableplay turns them into picks.

// MoveData is a [behavior.Move] as it is saved.
type MoveData struct {
	Keep  *KeepData `json:"keep,omitempty"`
	Turn  string    `json:"turn,omitempty"`
	Watch *bool     `json:"watch,omitempty"`
}

// KeepData is a [behavior.Keep] as it is saved.
type KeepData struct {
	Best       int   `json:"best,omitempty"`
	BestScores int   `json:"best_scores,omitempty"`
	Faces      []int `json:"faces,omitempty"`
}

func moveDataFrom(m *behavior.Move) *MoveData {
	if m == nil {
		return nil
	}
	out := &MoveData{Turn: m.Turn}
	if m.Keep != nil {
		out.Keep = &KeepData{Best: m.Keep.Best, BestScores: m.Keep.BestScores, Faces: append([]int(nil), m.Keep.Faces...)}
	}
	if m.Watch != nil {
		w := *m.Watch
		out.Watch = &w
	}

	return out
}

func moveFromData(d *MoveData) *behavior.Move {
	if d == nil {
		return nil
	}
	out := &behavior.Move{Turn: d.Turn}
	if d.Keep != nil {
		out.Keep = &behavior.Keep{Best: d.Keep.Best, BestScores: d.Keep.BestScores}
		if d.Keep.Faces != nil {
			out.Keep.Faces = append([]int(nil), d.Keep.Faces...)
		}
	}
	if d.Watch != nil {
		w := *d.Watch
		out.Watch = &w
	}

	return out
}

// The two beats a creature's machine is stepped on at a table game
// (rpg-project#1562, ruling 21). They are two words because an author writes
// "when a hand is dealt to him" and "when he sees his roll" as different
// steps. NOTHING LANDS THEM ON THE WORLD CLOCK: [Encounter.TableTurn] steps
// the machine on one, in the player's move, and tells nobody.
const (
	// TableBeatDealt is a hand dealt to him: asked once a hand, before his
	// first roll. What he decides here is whether to watch.
	TableBeatDealt machine.Beat = "dealt"
	// TableBeatRolled is him seeing his roll under the cup: "what do you do
	// now?", asked after each roll. What he decides here is a turn or a keep.
	TableBeatRolled machine.Beat = "rolled"
)

// isTableBeat reports whether a beat is one of the two table beats.
func isTableBeat(b machine.Beat) bool { return b == TableBeatDealt || b == TableBeatRolled }

// moveListsOf is every list a step on a table beat picks. A list that a
// step on any other beat picks too is refused: one list answers one kind of
// question.
func moveListsOf(recipe *machine.Recipe) (map[AnswerKey]bool, error) {
	moves := map[AnswerKey]bool{}
	other := map[AnswerKey]string{}
	for _, name := range slices.Sorted(maps.Keys(recipe.States)) {
		for _, transition := range recipe.States[name].Transitions {
			for _, act := range transition.Do {
				if act.Pick == "" {
					continue
				}
				if isTableBeat(transition.On) {
					moves[AnswerKey(act.Pick)] = true
				} else {
					other[AnswerKey(act.Pick)] = name
				}
			}
		}
	}
	for _, list := range slices.Sorted(maps.Keys(moves)) {
		if state, clash := other[list]; clash {
			return nil, fmt.Errorf("the list %q is picked by a table beat and by another beat (in the state %q): "+
				"a list of table moves answers a game's ask and nothing else: %w", list, state, ErrBadAnswer)
		}
	}

	return moves, nil
}
