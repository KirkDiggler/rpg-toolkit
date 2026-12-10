// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// The names the authored game is written in. They are this file's own: the
// settings an author writes never carry them.
const (
	sourceDie  = "d6"
	placeCold  = "unrolled" // dice not yet rolled this go: a count, seen by everyone
	placeCup   = "cup"      // a roll under the cup: seen by its owner
	placeShown = "showing"  // a roll brought up: seen by everyone
	placeKept  = "kept"     // dice kept: seen by everyone

	scorePot   = "pot"
	scoreWatch = "watch"
	scoreRolls = "rolls" // each seat's rolls this hand: what a telling's `roll` reads

	// scoreWatchNext is a seat's mark to watch the NEXT hand. It is not per hand:
	// it is raised between hands and kept until a hand is dealt that the seat
	// plays, so it survives the game's NextHand (rpg-project#1640).
	scoreWatchNext = "watch-next"

	// scoreWatchMarked says a seat's watch THIS hand was rolled from his mark (not
	// pressed mid-hand), so a hand called off can give that watch back.
	scoreWatchMarked = "watch-marked"

	costStake = "stake"

	moveRoll  = "roll"
	moveShow  = "show"
	moveKeep  = "keep"
	moveWatch = "watch"

	askWatch = "perception"
)

// usesScore is the name of the score that counts a cheat's uses down.
func usesScore(cheat string) string { return cheat + "-uses" }

// madeScore is the name of the score that counts a cheat's made this hand,
// whatever its limit: the game's own record of who has cheated.
func madeScore(cheat string) string { return cheat + "-made" }

// engineEpoch is the time the engine is handed when a verb is handed none: the
// engine's clock never refuses anything here, because the cup's wait is 0 and
// the beat is the table's own rule (rpg-project#1625, ruling A).
var engineEpoch = time.Unix(0, 0).UTC()

// engineAt is the time the engine is handed for a verb's At. A zero time is
// one the engine refuses, and a verb of this package has always accepted it.
func engineAt(at time.Time) time.Time {
	if at.IsZero() {
		return engineEpoch
	}
	return at
}

// rulesOf is the authored game a table plays, built from the settings it is
// given today: the dice and their scores, a cup, the moves of a go and the
// cheats the table allows, as the rules of a handplay.Table.
//
// THIS IS THE ONE PLACE THE OLD SETTINGS BECOME AN AUTHORED GAME, until S14
// replaces the input (rpg-project#1605): the game is written here, in code,
// the way an author would write it, and read back by the table like any other.
// Nothing in a sitting names it: it is rebuilt from the settings at every load.
//
// The game is: every player starts with Dice dice in `unrolled`. Each pays the
// stake into the pot. A go is made of `roll` (every unrolled die into the cup,
// only when nothing is showing), `show` (the cup comes up), `keep` (the picked
// dice of those showing are kept, the rest go back to `unrolled`) and, any
// time, `watch` once a hand and each allowed cheat. A go is over when every die
// is kept. The lowest (Low) or highest total takes the pot; a tie splits it.
//
// The cup's wait is 0 (ruling A): the beat stays the table's rule on a
// player's own Show, judged on Cup.RolledAt, and a guard's nudge ([PlayOn]).
func rulesOf(s Settings) (handplay.Rules, error) {
	if s.Game.Cup {
		return cupRules(s)
	}
	if s.Game.Authored != nil {
		return authoredRules(s)
	}
	r := s.Game.Rules
	if r.Sides < 2 || len(r.FaceScores) != r.Sides {
		return handplay.Rules{}, fmt.Errorf("%w: %d face scores for %d sides", ErrBadSettings, len(r.FaceScores), r.Sides)
	}
	faces := make([]pieces.Face, r.Sides)
	for i := range faces {
		faces[i] = pieces.Face{Name: strconv.Itoa(i + 1), Value: r.FaceScores[i]}
	}

	moves := []string{moveRoll, moveShow, moveKeep, moveWatch}
	defs := []game.Move{
		{Name: moveRoll, OnTurn: true, When: []game.Test{
			{Kind: game.TestEmpty, Count: placeCup},
			{Kind: game.TestEmpty, Count: placeShown},
			{Kind: game.TestNotEmpty, Count: placeCold},
		}},
		{Name: moveShow, OnTurn: true, When: []game.Test{{Kind: game.TestNotEmpty, Count: placeCup}}},
		{Name: moveKeep, OnTurn: true, When: []game.Test{{Kind: game.TestNotEmpty, Count: placeShown}}},
		{Name: moveWatch, OncePerHand: true, Ask: skillAsk(askWatch), Sets: scoreWatch},
	}
	scores := []game.Score{
		{Name: scorePot},
		{Name: scoreWatch, PerPlayer: true, PerHand: true},
		{Name: scoreRolls, PerPlayer: true, PerHand: true},
		{Name: scoreWatchNext, PerPlayer: true},
		{Name: scoreWatchMarked, PerPlayer: true, PerHand: true},
	}
	verbs := []handplay.MoveVerbs{
		{Move: moveRoll, Verb: handplay.VerbRoll, From: []string{placeCold}, To: placeCup},
		{Move: moveShow, Verb: handplay.VerbReveal, From: []string{placeCup}, To: placeShown},
		{Move: moveKeep, Verb: handplay.VerbMove, From: []string{placeShown}, To: placeKept, Rest: placeCold, AtLeast: r.KeepAtLeast},
	}

	for _, name := range s.Cheats {
		cheat, ok := cheatNamed(s.Game, name)
		if !ok {
			return handplay.Rules{}, fmt.Errorf("%w: the table allows cheat %q, which the game does not define", ErrBadSettings, name)
		}
		if cheat.Kind != cheatKindTurn {
			continue
		}
		skill := cheat.Skill
		if skill == "" {
			skill = defaultCheatSkill
		}
		move := game.Move{
			Name: cheat.Name, Ask: skillAsk(skill),
			When: []game.Test{{Kind: game.TestNotEmpty, Count: placeCup}},
		}
		if cheat.UsesPerHand > 0 {
			// THE GAME HOLDS THE USES BUT NEVER LOWERS THEM: the cheat is offered only
			// while one is left, and the one decrement is the Door's, through the
			// budget the table hands it (payUse). A move with Uses would lower
			// them itself and count each use twice.
			uses := usesScore(cheat.Name)
			move.When = append(move.When, game.Test{Kind: game.TestReaches, Count: uses, N: 1})
			scores = append(scores, game.Score{Name: uses, PerPlayer: true, PerHand: true, Start: cheat.UsesPerHand})
		}
		scores = append(scores, game.Score{Name: madeScore(cheat.Name), PerPlayer: true, PerHand: true})
		moves = append(moves, cheat.Name)
		defs = append(defs, move)
		verbs = append(verbs, handplay.MoveVerbs{Move: cheat.Name, Verb: handplay.VerbTurn, From: []string{placeCup}, Pick: handplay.PickAny})
	}

	winner := game.WinHighest
	if r.Low {
		winner = game.WinLowest
	}

	return handplay.Rules{
		Pieces: pieces.Rules{
			Sources: []pieces.Source{{ID: sourceDie, Kind: pieces.KindDie, Faces: faces}},
			Places: []pieces.Place{
				{ID: placeCold, Seen: pieces.SeenEveryone, CountOnly: true},
				{ID: placeCup, Seen: pieces.SeenOwner, ShownAfterSeconds: 0},
				{ID: placeShown, Seen: pieces.SeenEveryone},
				{ID: placeKept, Seen: pieces.SeenEveryone},
			},
			Start: []pieces.Holding{{Source: sourceDie, Count: r.Dice, Place: placeCold}},
		},
		Play: game.Definition{
			ID:   s.Game.ID,
			Name: s.Game.Name,
			Steps: []game.Step{
				{Word: game.StepOpen, Cost: costStake, Into: scorePot},
				{
					Word:  game.StepTurns,
					Moves: moves,
					Done:  []game.Test{{Kind: game.TestHolds, Count: placeKept, N: r.Dice}},
					Until: []game.Test{{Kind: game.TestPlayersLeft, N: 1}},
				},
				{Word: game.StepSettle, From: scorePot},
			},
			Moves:  defs,
			Scores: scores,
			Winner: winner,
			Tie:    game.TieSplit,
		},
		Verbs: verbs,
		Kept:  placeKept,
	}, nil
}

// cheatNamed is the game's cheat of that name.
func cheatNamed(g Game, name string) (Cheat, bool) {
	i := slices.IndexFunc(g.Cheats, func(c Cheat) bool { return c.Name == name })
	if i < 0 {
		return Cheat{}, false
	}
	return g.Cheats[i], true
}

// authoredRules is the game the author wrote, a copy of it, once it passes its
// own check: the table plays it as it stands and adds nothing to it. A game that
// fails is ErrBadSettings naming the game, and its own refusal stays reachable.
func authoredRules(s Settings) (handplay.Rules, error) {
	return rulesFor("authored", s.Game, func() (handplay.Rules, error) { return buildAuthoredRules(s) })
}

func buildAuthoredRules(s Settings) (handplay.Rules, error) {
	rules := s.Game.Authored.Clone()
	if err := rules.Check(); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: authored game %q: %w", ErrBadSettings, s.Game.ID, err)
	}
	// WHAT IS OFFERED MUST BE WHAT IS ACCEPTED: the one verb that makes a move of an
	// authored game is Play, which makes a move with no piece verbs whose ask is a
	// save. A game with a move it cannot make, or one that keeps pieces, would be
	// offered moves nothing accepts, so it is refused here, by the move. (Until the
	// piece verbs are generic, S14.)
	if len(rules.Verbs) > 0 {
		return handplay.Rules{}, fmt.Errorf("%w: authored game %q: the move %q moves pieces, and no verb plays a piece move of an authored game until the piece verbs are generic",
			ErrBadSettings, s.Game.ID, rules.Verbs[0].Move)
	}
	for _, m := range rules.Play.Moves {
		if _, err := playableIn(s, rules, m.Name); err != nil {
			return handplay.Rules{}, fmt.Errorf("%w: authored game %q: %w", ErrBadSettings, s.Game.ID, err)
		}
	}
	if err := checkPotEnds(rules, s.Game.ID); err != nil {
		return handplay.Rules{}, err
	}
	if len(rules.Pieces.Sources) > 0 || len(rules.Pieces.Places) > 0 || len(rules.Pieces.Start) > 0 {
		return handplay.Rules{}, fmt.Errorf("%w: authored game %q keeps pieces, and no verb plays a piece move of an authored game until the piece verbs are generic",
			ErrBadSettings, s.Game.ID)
	}
	return rules, nil
}

// cupRules is the written game of pieces the table plays by its cup rules, a
// copy of it, once it passes its own check. The table plays it as it stands.
func cupRules(s Settings) (handplay.Rules, error) {
	if s.Game.Authored == nil {
		return handplay.Rules{}, fmt.Errorf("%w: game %q is a game of pieces and holds none", ErrBadSettings, s.Game.ID)
	}

	return rulesFor("cup", s.Game, func() (handplay.Rules, error) { return buildCupRules(s) })
}

func buildCupRules(s Settings) (handplay.Rules, error) {
	if s.Game.Authored == nil {
		return handplay.Rules{}, fmt.Errorf("%w: game %q is a game of pieces and holds none", ErrBadSettings, s.Game.ID)
	}
	rules := s.Game.Authored.Clone()
	if err := rules.Check(); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: written game %q: %w", ErrBadSettings, s.Game.ID, err)
	}
	if err := checkPotEnds(rules, s.Game.ID); err != nil {
		return handplay.Rules{}, err
	}

	return rules, nil
}

// skillAsk is the ask of a roll of a skill, as the dice table's moves write it: a
// skill_check, and the skill's id in the body.
func skillAsk(skill string) *game.Request {
	body, _ := json.Marshal(skillBody{Skill: skill})

	return &game.Request{Kind: KindSkillCheck, Body: body}
}
