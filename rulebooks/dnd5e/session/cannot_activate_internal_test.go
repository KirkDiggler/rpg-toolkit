// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// The Rage a barbarian presses while raging is refused as a stale selector
// before the resolution is asked (barbarian_rage_door_test.go), so no door
// carries its reason to this place today. These hold the sentence the door
// makes of each reason the rules give, as the resolution gives it: wrapped
// after ErrActivationRefused.
func TestAReasonTheRulesGiveReadsAsItsSentence(t *testing.T) {
	refused := func(reason string) error {
		return fmt.Errorf("%w: %s", resolution.ErrActivationRefused, reason)
	}
	for _, c := range []struct{ reason, sentence string }{
		{"already raging", "Already raging."},
		{"already holding Bull's strength", "Already holding Bull's strength."},
		{"no rage uses remaining", "No rage uses remaining."},
		{"not in combat", "Not in combat."},
		{"Hide requires a character that can make skill checks", "Hide requires a character that can make skill checks."},
		{"Already raging.", "Already raging."},
	} {
		t.Run(c.reason, func(t *testing.T) {
			err := activateRefusal(refused(c.reason))

			require.Equal(t, c.sentence, err.Error())
			require.ErrorIs(t, err, ErrCannotActivate)
			require.ErrorIs(t, err, resolution.ErrActivationRefused, "the resolution's refusal is still there to match")
			var typed *CannotActivateError
			require.ErrorAs(t, err, &typed)
		})
	}
}

// What is not a refusal with a sentence keeps the door's wording. The first
// case shows the same door DOES answer a refusal, so the second's absence of
// the typed error is read against it.
func TestARefusalWithoutASentenceKeepsTheDoorsWording(t *testing.T) {
	var typed *CannotActivateError
	require.ErrorAs(t, activateRefusal(fmt.Errorf("%w: already raging", resolution.ErrActivationRefused)), &typed,
		"a refusal is the typed error")

	err := activateRefusal(fmt.Errorf("%w: unknown thing", resolution.ErrBadActivation))
	require.False(t, errors.As(err, &typed), "a malformed activation is not one")
	require.ErrorIs(t, err, ErrBadActivation)
	require.Contains(t, err.Error(), "activate: ")
}
