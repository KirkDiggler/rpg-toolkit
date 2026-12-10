// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// gameFacts is what the table's cup code reads off a game of pieces: the dice,
// the faces' values, which end wins, the fewest dice a keep takes, and the
// face-turning moves (each a [Cheat]: its skill and its uses).
//
// THE ONE READ (rpg-project#1682): for a written game of pieces ([Game.Cup]) the
// facts are derived from [Game.Authored], the game as written, and nothing else.
// FALLBACK, deleted with the dice settings: a game with no written form reads them
// from the settings ([Game.Rules], [Game.Cheats]).
//
// It is derived on every call, from a handful of verbs and scores; the callers are
// per verb, a few times each (a view reads it for each viewer).
type gameFacts struct {
	Rules  tablegame.Rules
	Cheats []Cheat
}

// factsOf is the facts of a game.
func factsOf(g Game) gameFacts {
	if !g.Cup || g.Authored == nil {
		return gameFacts{Rules: g.Rules, Cheats: g.Cheats}
	}
	rules := g.Authored
	f := gameFacts{Rules: tablegame.Rules{KeepAtLeast: 1, Low: rules.Play.Winner == game.WinLowest}}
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
			f.Cheats = append(f.Cheats, cheatOf(rules, v.Move))
		}
	}

	return f
}

// cheatOf is a face-turning move as a cheat: the skill its ask names (the default
// when it names none) and the start of the score `<move>-uses`, which is its limit.
func cheatOf(rules *handplay.Rules, move string) Cheat {
	cheat := Cheat{Name: move, Kind: cheatKindTurn, Skill: defaultCheatSkill}
	for _, m := range rules.Play.Moves {
		if m.Name != move || m.Ask == nil {
			continue
		}
		var body skillBody
		if err := json.Unmarshal(m.Ask.Body, &body); err == nil && body.Skill != "" {
			cheat.Skill = body.Skill
		}
	}
	for _, s := range rules.Play.Scores {
		if s.Name == usesScore(move) {
			cheat.UsesPerHand = s.Start
		}
	}

	return cheat
}

// cheatNamed is the facts' cheat of that name.
func (f gameFacts) cheatNamed(name string) (Cheat, bool) {
	i := slices.IndexFunc(f.Cheats, func(c Cheat) bool { return c.Name == name })
	if i < 0 {
		return Cheat{}, false
	}

	return f.Cheats[i], true
}
