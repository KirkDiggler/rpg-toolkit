// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statusHolder is an owner that reports the statuses it holds, as they are
// saved: a character's or a monster's Statuses.
type statusHolder interface {
	Statuses() []status.Data
}

// refuseWhileHoldingInput names the activating owner, the id of the rulebook
// status a self-given feature gives it, and the refusal's reason.
type refuseWhileHoldingInput struct {
	Owner  core.Entity
	ID     string
	Reason string
}

// refuseWhileHolding refuses activating a self-given feature while its owner
// already holds the status that feature gives, read from the owner's
// Statuses by id. The operator ruled on #1944 that an already-active Rage or
// Reckless Attack is refused, so activating it again burns no charge and no
// action. The refusal is CodeConflictingState with the given reason. An owner
// that cannot report its statuses is refused too: not knowing is not "not
// holding".
func refuseWhileHolding(in *refuseWhileHoldingInput) error {
	holder, ok := in.Owner.(statusHolder)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not expose its statuses")
	}
	if holdsStatus(holder.Statuses(), in.ID) {
		return rpgerr.New(rpgerr.CodeConflictingState, in.Reason)
	}
	return nil
}

// holdsStatus reports whether held carries a status with this id.
func holdsStatus(held []status.Data, id string) bool {
	for _, d := range held {
		if d.ID == id {
			return true
		}
	}
	return false
}

// heldStatusReason is the one place the words of "she already holds it" are
// written: "already " and the rulebook status's title in lower case, so
// raging reads "already raging". An id the rulebook has no title for reads
// "already holding" and the id.
func heldStatusReason(id string) string {
	for _, st := range status.Rulebook() {
		if st.Name == id && st.Title != "" {
			return "already " + strings.ToLower(st.Title)
		}
	}
	return "already holding " + id
}

// RefuseHeldStatusInput names a description and the live holder who would use it.
type RefuseHeldStatusInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Holder is the live user, asked through its Statuses. Required.
	Holder core.Entity
}

// RefuseHeldStatus refuses a description that gives its user a rulebook status
// ([actions.Definition.RulebookStatusOnUser]) while the user holds that status.
// A description that gives none, and a user who does not hold it, are not
// refused. The refusal is CodeConflictingState and its whole text is the
// reason, "already raging" for Rage. A holder that cannot report its statuses
// is refused: not knowing is not "not holding".
func RefuseHeldStatus(in *RefuseHeldStatusInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	id, gives := in.Definition.RulebookStatusOnUser()
	if !gives {
		return nil
	}
	return refuseWhileHolding(&refuseWhileHoldingInput{Owner: in.Holder, ID: id, Reason: heldStatusReason(id)})
}

// RefuseHeldStatusStoredInput names a description and a stored sheet's
// statuses.
type RefuseHeldStatusStoredInput struct {
	// Definition is the description about to be used. Required.
	Definition *actions.Definition
	// Statuses is the sheet's stored statuses, as they are saved.
	Statuses []status.Data
	// Stored is the sheet's stored conditions. It is read by nothing: no
	// description gives a condition any more, so a held status is asked of
	// Statuses. It stays until its last writer passes Statuses instead.
	Stored []json.RawMessage
}

// RefuseHeldStatusStored asks [RefuseHeldStatus]'s question of a stored sheet:
// whether Statuses holds the rulebook status the description gives its user.
func RefuseHeldStatusStored(in *RefuseHeldStatusStoredInput) error {
	if in == nil || in.Definition == nil {
		return rpgerr.New(rpgerr.CodeNil, "no description to ask whether its status is held")
	}
	id, gives := in.Definition.RulebookStatusOnUser()
	if gives && holdsStatus(in.Statuses, id) {
		return rpgerr.New(rpgerr.CodeConflictingState, heldStatusReason(id))
	}
	return nil
}
