// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/interrupt"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// waiting_rolls.go is NO WAITING ROLL OUTLIVES WHAT IT ASKED ABOUT
// (rpg-project#989): in free roam a check waits on its member's roll beside
// whatever the rest of the table does, so at every commit each open check
// window is asked again of the encounter.
//
// THE ENCOUNTER SAYS WHICH KIND A WAITING ROLL IS ([encounter.Encounter.CheckRollWindow])
// and this package adds no kinds of its own:
//
//   - stands: nothing is done.
//   - kept: the speaker and the target lost reach or sight of each other, and
//     "a roll is a roll that is kept" (rpg-project#938). The roll settles NOW,
//     without the offered die, in this same commit: the verdict lands, the
//     offer is not spent, and the window is recorded closed, declined.
//   - unlandable: the line can no longer land for any other reason. The window
//     is closed with no verdict, the offer is not spent, and the encounter is
//     told it was withdrawn, with the door's refusal as the reason.
//
// A DOOR HELD SINCE is asked first, with [refuseHeldDoor] as the answer path
// asks it, and never landed on to find out: the encounter's read-only door
// does not ask about a hold, and landing on a held door answers a bump
// measured from where the actor stands now. A held door closes the waiting
// Unlock with no verdict, as [Manager.declineHeldUnlock] does.

// heldReason is the reason a window is withdrawn for a held door: the
// sentence the actor is shown, or a plain one when there is none.
func heldReason(refusal *DoorHeldError) string {
	if refusal == nil || refusal.Reason == "" {
		return "the door is held"
	}
	return refusal.Reason
}

// settleCheckWindows asks every open check window that has a record what its
// line can still do, and ends the ones that cannot wait. It runs at the top
// of every commit, whatever clock a window's member is on, so the beats it
// writes ride the same save as the verb that moved the world.
func (m *Manager) settleCheckWindows(ctx context.Context, scope *writeScope) error {
	open, err := scope.ledger.Open()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidSession, err)
	}
	for _, window := range open {
		w, err := thawWindow(window.Payload, string(window.Audience))
		if err != nil || w.Story.Kind != storyCheck || w.Story.RollWindow == 0 {
			continue
		}
		if err := m.settleCheckWindow(ctx, scope, window, w); err != nil {
			return err
		}
	}
	return nil
}

// settleCheckWindow is one window's pass of [Manager.settleCheckWindows].
func (m *Manager) settleCheckWindow(
	ctx context.Context, scope *writeScope, window interrupt.Window, w pendingWindow,
) error {
	if w.Story.Door != "" {
		var refusal *DoorHeldError
		if errors.As(refuseHeldDoor(scope.enc, w.Story.Door, w.Audience), &refusal) {
			return withdrawCheck(scope, window, w, heldReason(refusal))
		}
	}
	// WHAT THE MEMBER HAS NOW (rpg-project#1448): a waiting line is weighed with
	// what is on their sheet at this commit, not what was there when it was
	// said. One that required a thing they no longer hold is unlandable.
	has, err := m.scopeHasKeys(ctx, scope, w.Audience)
	if err != nil {
		return err
	}
	checked, err := scope.enc.CheckRollWindow(&encounter.RollWindowCheckInput{Window: w.Story.RollWindow, Has: has})
	if errors.Is(err, encounter.ErrNoRollWindow) {
		// The encounter holds no record of this window (it was closed already):
		// nothing is left for the question to be about.
		return closeWindow(scope, window, ledgerDecline)
	}
	if err != nil {
		return translate(err)
	}
	switch checked.Fate {
	case encounter.RollWindowKept:
		if err := closeWindow(scope, window, ledgerDecline); err != nil {
			return err
		}
		return m.landCheck(ctx, scope, w, resolution.Decline(), encounter.RollWindowDeclined, declineRest)
	case encounter.RollWindowUnlandable:
		reason := "the line can no longer land"
		if checked.Refusal != nil {
			reason = checked.Refusal.Error()
		}
		return withdrawCheck(scope, window, w, reason)
	}
	return nil
}

// withdrawCheck closes a check's window with no verdict: declined on the
// ledger, so the offered die is not spent, and withdrawn on the encounter,
// with the reason.
func withdrawCheck(scope *writeScope, window interrupt.Window, w pendingWindow, reason string) error {
	if err := closeWindow(scope, window, ledgerDecline); err != nil {
		return err
	}
	return closeRollWindow(scope, w.Story, encounter.RollWindowWithdrawn, reason)
}
