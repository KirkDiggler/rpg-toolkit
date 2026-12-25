// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// TestATellingRefusesAReceiverAnsweredWithNoAddress: a given receiver the
// rules answer with no address names nothing to tell, fresh or started
// over, and the telling is refused rather than told at a guessed address.
func TestATellingRefusesAReceiverAnsweredWithNoAddress(t *testing.T) {
	for _, tc := range []struct {
		name      string
		restarted bool
	}{{"fresh", false}, {"starts over", true}} {
		t.Run(tc.name, func(t *testing.T) {
			answer := resolution.GiveStatusReceiverOutcome{Member: "alice", AlreadyHeld: tc.restarted, StartedOver: tc.restarted}
			told, err := addressedGivingToTell("Held", heldGrant("alice"), answer)
			require.ErrorContains(t, err, `status "held" for "alice": the rules gave it but name no address of it on them to tell`)
			require.Nil(t, told, "nothing can land when the address to tell is missing")
		})
	}
}
