// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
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
		// condition's ref ("raging").
		if _, held := status.Find(statuses, in.Ref.ID); held {
			return rpgerr.New(rpgerr.CodeConflictingState, in.Reason)
		}
		return nil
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
		return RefuseHeldStatuses(&RefuseHeldStatusesInput{Definition: in.Definition, Statuses: statuses})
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
	found, held := status.Find(in.Statuses, effect.Status.ID)
	if !held {
		return nil
	}
	return rpgerr.New(rpgerr.CodeConflictingState, heldStatusesReason(found))
}

// heldStatusesReason is [heldStatusReason]'s words for a held status: the
// status's title as the rulebook loads it, or its id when the rulebook
// cannot load it.
func heldStatusesReason(held status.Data) string {
	if loaded, err := status.RulebookGame().LoadHeld([]status.Data{held}); err == nil {
		if title := status.TitleOf(loaded, held.ID); title != "" {
			return "already " + strings.ToLower(title)
		}
	}
	return "already holding " + held.ID
}
