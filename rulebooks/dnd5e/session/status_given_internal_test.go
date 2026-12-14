// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func TestKeptTellingRefusesMissingReceiverAddressEvenWithDeliveryEffects(t *testing.T) {
	for _, tc := range []struct {
		name      string
		restarted bool
	}{{"fresh", false}, {"starts over", true}} {
		t.Run(tc.name, func(t *testing.T) {
			grant := heldGrant("alice")
			out := &resolution.GiveStatusOutput{
				Receivers: []resolution.GiveStatusReceiverOutcome{{Member: "alice", AlreadyHeld: tc.restarted, StartedOver: tc.restarted}},
				Effects: []resolution.ImposedEffect{{Kind: resolution.ImposedCondition, RecipientID: "alice", Address: dndevents.ConditionAddress{
					MemberID: "alice", ConditionRef: "dnd5e:conditions:linked-effects", SourceID: "delivered-benefit",
				}}},
			}
			asked, err := readStatusAnswers([]encounter.GrantedStatus{grant}, &status.CompileOutput{Name: "Held", KeptByGiver: true}, "cook", "giving", out, nil)
			require.ErrorContains(t, err, `status "held" for "alice": the rules did not supply the kept receiver's address`)
			require.Empty(t, asked, "nothing can land when the address to tell is missing")
		})
	}
}
