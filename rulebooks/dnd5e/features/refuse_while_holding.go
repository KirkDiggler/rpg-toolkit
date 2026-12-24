// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// refuseWhileHoldingInput names the activating owner, the condition a
// self-applied feature puts on it, and the refusal's reason.
type refuseWhileHoldingInput struct {
	Owner  core.Entity
	Ref    *core.Ref
	Reason string
}

// refuseWhileHolding refuses activating a self-applied feature while its owner
// already holds the condition that feature applies. The sheet would replace
// the held condition with the new one (one condition per identity); the
// operator ruled on #1944 that an already-active Rage or Reckless Attack is
// refused instead, so activating it again burns no charge and no action. The
// refusal is CodeConflictingState with the given reason. An owner that cannot
// report its conditions is refused too — not knowing is not "not holding".
func refuseWhileHolding(in *refuseWhileHoldingInput) error {
	holder, ok := in.Owner.(liveConditionHolder)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not expose its conditions")
	}
	if statuses, reads := readsStatuses(in.Owner); reads {
		// The rulebook's statuses are named by the bare id of the old
		// condition's ref ("raging"). Whether a second giving is refused, and
		// in what words, is the status's own again ([status.Game.RefusesGiving]);
		// in.Reason is the conditions' words only.
		return refusedGiving(status.RulebookGame(), statuses, in.Ref.ID)
	}
	for _, condition := range holder.GetConditions() {
		if condition != nil && condition.Ref() != nil && condition.Ref().String() == in.Ref.String() {
			return rpgerr.New(rpgerr.CodeConflictingState, in.Reason)
		}
	}
	return nil
}

// liveConditionHolder is a live sheet that can say which conditions it holds.
type liveConditionHolder interface {
	GetConditions() []dnd5eEvents.ConditionBehavior
}

// statusHolder is a live sheet that can say which statuses it holds.
type statusHolder interface {
	Statuses() []status.Data
}

// readsStatuses is the one choice of system a refusal makes for a live
// holder: its statuses when it can report them and holds no condition, its
// conditions otherwise, so no refusal reads both. It returns the statuses
// when they are the system read.
func readsStatuses(owner core.Entity) ([]status.Data, bool) {
	holder, ok := owner.(statusHolder)
	if !ok {
		return nil, false
	}
	if conditions, ok := owner.(liveConditionHolder); ok && len(conditions.GetConditions()) > 0 {
		return nil, false
	}
	return holder.Statuses(), true
}

// heldStatusReason is the one place the words of "she already holds it" are
// written: "already " and the status's display name in lower case, so Raging
// reads "already raging". A status with no display reads "already holding"
// and its ref.
func heldStatusReason(ref core.Ref) string {
	if display, ok := conditions.DisplayFor(ref); ok && display.Name != "" {
		return "already " + strings.ToLower(display.Name)
	}
	return "already holding " + ref.String()
}

// RefuseHeldStatusInput names a description and the live holder who would use it.
type RefuseHeldStatusInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Holder is the live user, asked through GetConditions. Required.
	Holder core.Entity
	// Game is the game the user plays, whose statuses say what a second
	// giving does ([RefuseHeldStatusesInput.Game]); nil is the rulebook's
	// alone. A site's status the holder holds is told only by its game.
	Game *status.Game
}

// RefuseHeldStatus refuses a description that puts a status on its user while
// the user holds that status. A description that puts none, and a user who does
// not hold it, are not refused. The refusal is CodeConflictingState and its
// whole text is the reason, "already raging" for Rage. A holder that cannot
// report its conditions is refused: not knowing is not "not holding". A
// holder that reports its statuses and holds no condition is asked
// [RefuseHeldStatuses] over its statuses instead.
func RefuseHeldStatus(in *RefuseHeldStatusInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	if statuses, reads := readsStatuses(in.Holder); reads {
		return RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: in.Definition, Statuses: statuses, Game: in.Game})
	}
	ref, puts := in.Definition.StatusOnUser()
	if !puts {
		return nil
	}
	return refuseWhileHolding(&refuseWhileHoldingInput{Owner: in.Holder, Ref: &ref, Reason: heldStatusReason(ref)})
}

// RefuseHeldStatusStoredInput names a description and a stored sheet's statuses.
type RefuseHeldStatusStoredInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Stored is the sheet's stored conditions.
	Stored []json.RawMessage
}

// RefuseHeldStatusStored asks [RefuseHeldStatus]'s question of a stored sheet
// through [conditions.HoldsRef]. A stored condition that cannot be read is an
// error, never a "not holding".
func RefuseHeldStatusStored(in *RefuseHeldStatusStoredInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	ref, puts := in.Definition.StatusOnUser()
	if !puts {
		return nil
	}
	held, err := conditions.HoldsRef(in.Stored, &ref)
	if err != nil {
		return rpgerr.Wrapf(err, "cannot tell whether the sheet already holds %s", ref.String())
	}
	if held {
		return rpgerr.New(rpgerr.CodeConflictingState, heldStatusReason(ref))
	}
	return nil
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
// block, which is compiled beside the game's statuses to be read. A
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
		compiled, err := status.CompileStatus(&status.CompileInput{ID: effect.Status.ID, Status: effect.Status.Defined})
		if err != nil {
			return rpgerr.WrapWithCode(err, rpgerr.CodeInvalidArgument, fmt.Sprintf("cannot tell whether a second giving of %q is refused", effect.Status.ID))
		}
		if game, err = game.WithSite(compiled.Site); err != nil {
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
