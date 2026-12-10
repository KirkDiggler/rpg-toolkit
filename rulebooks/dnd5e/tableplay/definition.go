// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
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

// rulesOf is the game a table plays: the written game it holds, as the rules of a
// handplay.Table, once it passes its own check. A game of pieces is played by the
// table's cup rules, a game with none by its own steps. The table adds nothing to
// the game it was handed; a settings with no written game is refused by name.
//
// The cup's wait is 0 (ruling A): the beat stays the table's rule on a player's
// own Show, judged on Cup.RolledAt, and a guard's nudge ([PlayOn]).
func rulesOf(s Settings) (handplay.Rules, error) {
	if onRulesBuilt != nil {
		onRulesBuilt()
	}
	// THE SAME WORDS ARE REFUSED AT EVERY DOOR: a game handed straight to a table, or
	// found in a save, is held to what WrittenGame holds.
	if err := checkWords(s.Game.Words); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: game %q: %s", ErrBadSettings, s.Game.ID, err)
	}
	switch {
	case s.Game.Authored == nil:
		return handplay.Rules{}, fmt.Errorf("%w: game %q has no written form: a table plays the game its site wrote", ErrBadSettings, s.Game.ID)
	case s.Game.hasPieces():
		return cupRules(s)
	}

	return authoredRules(s)
}

// authoredRules is the game the author wrote, a copy of it, once it passes its
// own check: the table plays it as it stands and adds nothing to it. A game that
// fails is ErrBadSettings naming the game, and its own refusal stays reachable.
func authoredRules(s Settings) (handplay.Rules, error) {
	rules := s.Game.Authored.Clone()
	if err := rules.Check(); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: authored game %q: %w", ErrBadSettings, s.Game.ID, err)
	}
	if err := checkEffects(rules, s.Game.ID); err != nil {
		return handplay.Rules{}, err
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
	rules := s.Game.Authored.Clone()
	if err := rules.Check(); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: written game %q: %w", ErrBadSettings, s.Game.ID, err)
	}
	if err := checkPotEnds(rules, s.Game.ID); err != nil {
		return handplay.Rules{}, err
	}
	// THE CUP'S SHAPE IS JUDGED AT EVERY DOOR: a game handed straight to a table, or
	// found in a save, is held to what the page's own is.
	if err := cupShape(&rules); err != nil {
		return handplay.Rules{}, fmt.Errorf("%w: written game %q: %s", ErrBadSettings, s.Game.ID, err.Error())
	}
	if err := checkEffects(rules, s.Game.ID); err != nil {
		return handplay.Rules{}, err
	}

	return rules, nil
}

// onRulesBuilt is called at every build of a table's rules, for the test that
// counts them; nil outside it.
var onRulesBuilt func()

// skillAsk is the ask of a roll of a skill, as a game's moves write it: a
// skill_check, and the skill's id in the body.
func skillAsk(skill string) *game.Request {
	body, _ := json.Marshal(skillBody{Skill: skill})

	return &game.Request{Kind: KindSkillCheck, Body: body}
}
