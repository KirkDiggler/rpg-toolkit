// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// refuseWhileHoldingInput names the activating owner, the status a
// self-giving feature puts on it, and the refusal's reason.
type refuseWhileHoldingInput struct {
	Owner  core.Entity
	Status string
	Reason string
}

// statusHolder is a live sheet that can say which statuses it holds.
type statusHolder interface {
	Statuses() []status.Data
}

// refuseWhileHolding refuses activating a self-giving feature while its owner
// already holds the status that feature gives. The operator ruled on #1944
// that an already-active Rage or Reckless Attack is refused, so activating it
// again burns no charge and no action. The refusal is CodeConflictingState
// with the given reason. An owner that cannot report its statuses is refused
// too: not knowing is not "not holding".
func refuseWhileHolding(in *refuseWhileHoldingInput) error {
	holder, ok := in.Owner.(statusHolder)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not expose its statuses")
	}
	if _, held := status.Find(holder.Statuses(), in.Status); held {
		return rpgerr.New(rpgerr.CodeConflictingState, in.Reason)
	}
	return nil
}

// heldStatusReason is the one place the words of "she already holds it" are
// written: "already " and the status's title in lower case, as the rulebook
// loads it, so Raging reads "already raging". A status whose title the
// rulebook cannot read (a site's) reads "already holding" and its id.
func heldStatusReason(held []status.Data, id string) string {
	found, ok := status.Find(held, id)
	if ok {
		if loaded, err := status.RulebookGame().LoadHeld([]status.Data{found}); err == nil {
			if title := status.TitleOf(loaded, id); title != "" {
				return "already " + strings.ToLower(title)
			}
		}
	}
	return "already holding " + id
}

// RefuseHeldStatusInput names a description and the live holder who would use it.
type RefuseHeldStatusInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Holder is the live user, asked through Statuses. Required.
	Holder core.Entity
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
	return RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: in.Definition, Statuses: holder.Statuses()})
}

// RefuseHeldStatusesInput names a description and the statuses its user
// holds, as they are saved.
type RefuseHeldStatusesInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Statuses are the user's held statuses.
	Statuses []status.Data
}

// RefuseHeldStatuses is the rulebook's rule for using a description that
// gives its user a status (its Effect, to itself) while the user already
// holds that status: refused, unless the giving's Again is
// [actions.StatusAgainStartsOver], whose second giving is a giving. A
// description that gives its user no status, and a user who does not hold
// it, are not refused. The refusal is CodeConflictingState and its whole text
// is the reason: "already " and the status's title in lower case ("already
// raging"), or "already holding" and its id when the rulebook has no title
// for it (a site's status).
//
// Errors: a nil input or Definition (CodeNil); the refusal above.
func RefuseHeldStatuses(in *RefuseHeldStatusesInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	effect := in.Definition.Effect
	if effect == nil || effect.To != actions.EffectSelf || effect.Status == nil {
		return nil
	}
	if effect.Status.Again == actions.StatusAgainStartsOver {
		return nil
	}
	if _, held := status.Find(in.Statuses, effect.Status.ID); !held {
		return nil
	}
	return rpgerr.New(rpgerr.CodeConflictingState, heldStatusReason(in.Statuses, effect.Status.ID))
}
