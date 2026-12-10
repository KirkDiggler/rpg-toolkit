// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// diceFacts is what the table's cup code reads of the dice of a game of pieces: how
// many a seat starts with, how many faces a die has and what each is worth, the
// fewest dice a keep takes, and which end of the totals wins.
type diceFacts struct {
	Dice        int
	Sides       int
	KeepAtLeast int
	FaceScores  []int // FaceScores[f-1] is what face f counts
	Low         bool  // true: the lowest total wins
}

// gameFacts is what the table's cup code reads off a game of pieces: the dice, and
// the face-turning moves (each a [TurnMove]). Both are derived from [Game.Authored],
// the game as written, and nothing else: no copy of them is saved beside it.
//
// It is derived on every call, from a handful of verbs and scores; the callers are
// per verb, a few times each (a view reads it for each viewer).
type gameFacts struct {
	Rules diceFacts
	Turns []TurnMove
}

// factsOf is the facts of a game: none for a game with no written form or no pieces.
func factsOf(g Game) gameFacts {
	if g.Authored == nil {
		return gameFacts{}
	}
	rules := g.Authored
	if len(rules.Pieces.Sources) == 0 {
		return gameFacts{}
	}
	f := gameFacts{Rules: diceFacts{KeepAtLeast: 1, Low: rules.Play.Winner == game.WinLowest}}
	if len(rules.Pieces.Start) > 0 {
		f.Rules.Dice = rules.Pieces.Start[0].Count
	}
	if len(rules.Pieces.Sources) > 0 {
		for _, face := range rules.Pieces.Sources[0].Faces {
			f.Rules.FaceScores = append(f.Rules.FaceScores, face.Value)
		}
		f.Rules.Sides = len(f.Rules.FaceScores)
	}
	for _, v := range rules.Verbs {
		switch v.Verb {
		case handplay.VerbMove:
			if v.AtLeast > 0 {
				f.Rules.KeepAtLeast = v.AtLeast
			}
		case handplay.VerbTurn:
			f.Turns = append(f.Turns, turnMoveOf(rules, v.Move))
		}
	}

	return f
}

// check refuses dice no game can be played with.
func (d diceFacts) check() error {
	switch {
	case d.Dice < 1:
		return fmt.Errorf("dice %d is below 1", d.Dice)
	case d.Sides < 2:
		return fmt.Errorf("sides %d is below 2", d.Sides)
	case d.KeepAtLeast < 1 || d.KeepAtLeast > d.Dice:
		return fmt.Errorf("keepAtLeast %d is outside 1..%d", d.KeepAtLeast, d.Dice)
	case len(d.FaceScores) != d.Sides:
		return fmt.Errorf("%d face scores for %d sides", len(d.FaceScores), d.Sides)
	}

	return nil
}

// turnMoveOf is a face-turning move: the skill its ask names (the default when it
// names none) and the start of the score `<move>-uses`, which is its limit.
func turnMoveOf(rules *handplay.Rules, move string) TurnMove {
	turn := TurnMove{Name: move, Kind: cheatKindTurn, Skill: defaultCheatSkill}
	for _, m := range rules.Play.Moves {
		if m.Name != move || m.Ask == nil {
			continue
		}
		var body skillBody
		if err := json.Unmarshal(m.Ask.Body, &body); err == nil && body.Skill != "" {
			turn.Skill = body.Skill
		}
	}
	for _, s := range rules.Play.Scores {
		if s.Name == usesScore(move) {
			turn.UsesPerHand = s.Start
		}
	}

	return turn
}

// turnNamed is the facts' face-turning move of that name.
func (f gameFacts) turnNamed(name string) (TurnMove, bool) {
	i := slices.IndexFunc(f.Turns, func(c TurnMove) bool { return c.Name == name })
	if i < 0 {
		return TurnMove{}, false
	}

	return f.Turns[i], true
}
