// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// refuseWhileHoldingInput names the activating owner and the status a
// self-giving feature puts on it.
type refuseWhileHoldingInput struct {
	Owner  core.Entity
	Status string
}

// statusHolder is a live sheet that can say which statuses it holds.
type statusHolder interface {
	Statuses() []status.Data
}

// refuseWhileHolding refuses activating a self-giving feature while its owner
// already holds the status that feature gives. The operator ruled on #1944
// that an already-active Rage or Reckless Attack is refused, so activating it
// again burns no charge and no action. Whether a second giving is refused,
// and in what words, is the status's own again ([status.Game.RefusesGiving]):
// CodeConflictingState in those words. An owner that cannot report its
// statuses is refused too: not knowing is not "not holding".
func refuseWhileHolding(in *refuseWhileHoldingInput) error {
	holder, ok := in.Owner.(statusHolder)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not expose its statuses")
	}
	return refusedGiving(status.RulebookGame(), holder.Statuses(), in.Status)
}

// RefuseHeldStatusInput names a description and the live holder who would use it.
type RefuseHeldStatusInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Holder is the live user, asked through Statuses. Required.
	Holder core.Entity
	// Game is the game the user plays, whose statuses say what a second
	// giving does ([RefuseHeldStatusesInput.Game]); nil is the rulebook's
	// alone. A site's status the holder holds is told only by its game.
	Game *status.Game
}

// RefuseHeldStatus asks [RefuseHeldStatuses] of a live holder's statuses. A
// holder that cannot report its statuses is refused: not knowing is not "not
// holding".
func RefuseHeldStatus(in *RefuseHeldStatusInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	holder, ok := in.Holder.(statusHolder)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not expose its statuses")
	}
	return RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: in.Definition, Statuses: holder.Statuses(), Game: in.Game})
}

// RefuseHeldStatusesInput names a description and the statuses its user
// holds, as they are saved.
type RefuseHeldStatusesInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Statuses are the user's held statuses.
	Statuses []status.Data
	// Game is the game the user plays, whose statuses say what a second
	// giving does; nil is the rulebook's alone ([status.RulebookGame]).
	Game *status.Game
}

// RefuseHeldStatuses is the rulebook's rule for using a description that
// gives its user a status (its Effect, to itself) while the user already
// holds that status: refused when the status's own again says a second
// giving is refused ([status.Game.RefusesGiving]), in the status's words. A
// thing's own status (its giving carries Defined) says its again in its own
// block: when the game does not have it, the block is read as the one
// entry on a world's list beside the rulebook. A
// description that gives its user no status, a user who does not hold it,
// and a status whose second giving is a giving, are not refused. The
// refusal is CodeConflictingState and its whole text is the reason
// ("already raging").
//
// Errors: a nil input or Definition (CodeNil); a thing's block that does
// not compile, or a status neither the game nor the thing defines
// (CodeInvalidArgument: not knowing is not "not refused"); the refusal
// above.
func RefuseHeldStatuses(in *RefuseHeldStatusesInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	effect := in.Definition.Effect
	if effect == nil || effect.To != actions.EffectSelf || effect.Status == nil {
		return nil
	}
	if _, held := status.Find(in.Statuses, effect.Status.ID); !held {
		return nil
	}
	game := in.Game
	if game == nil {
		game = status.RulebookGame()
	}
	if !effect.Status.Rulebook() && !game.Has(effect.Status.ID) {
		// The thing's block is a world entry the game was not handed: read
		// it as the rulebook's game with that one entry on its list.
		var err error
		game, err = status.RulebookGame().WithWorld(map[string]json.RawMessage{effect.Status.ID: effect.Status.Defined})
		if err != nil {
			return rpgerr.WrapWithCode(err, rpgerr.CodeInvalidArgument, fmt.Sprintf("cannot tell whether a second giving of %q is refused", effect.Status.ID))
		}
	}
	return refusedGiving(game, in.Statuses, effect.Status.ID)
}

// refusedGiving is [status.Game.RefusesGiving] as a feature's refusal:
// CodeConflictingState in the status's words, nil when not refused, and
// CodeInvalidArgument when the game cannot say.
func refusedGiving(game *status.Game, held []status.Data, id string) error {
	words, refused, err := game.RefusesGiving(held, id)
	if err != nil {
		return rpgerr.WrapWithCode(err, rpgerr.CodeInvalidArgument, fmt.Sprintf("cannot tell whether a second giving of %q is refused", id))
	}
	if refused {
		return rpgerr.New(rpgerr.CodeConflictingState, words)
	}
	return nil
}
