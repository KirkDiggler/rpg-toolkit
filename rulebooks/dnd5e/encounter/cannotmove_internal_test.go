// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// cannotmove_internal_test.go is the two holds side by side (rpg-project#990):
// the gate's custody and a held effect stay separate, and a member both in
// custody and held always hears custody's refusal.

// holdingSheets answers inner's sheets with held named as holding each listed
// member.
type holdingSheets struct {
	inner Sheets
	held  map[MemberID][]string
}

func (h holdingSheets) Sheets(members []MemberID) (map[MemberID]SheetFacts, error) {
	out, err := h.inner.Sheets(members)
	if err != nil {
		return nil, err
	}
	for id, names := range h.held {
		if facts, ok := out[id]; ok {
			facts.CannotMove = names
			out[id] = facts
		}
	}
	return out, nil
}

// Catches a hold that silences its holder: a held member still speaks.
func TestAHeldMemberStillSpeaks(t *testing.T) {
	enc := escapeSite(t, spatial.Position{X: 3, Y: 1})
	enc.sheets = holdingSheets{inner: enc.sheets, held: map[MemberID][]string{escPris: {"Held"}}}
	enc.members[escGuard].Options = []Option{{ID: "hello", Say: "Hello.", Success: []Answer{{Weight: 1}}}}

	_, err := enc.Speak(context.Background(), &SpeakInput{
		Actor: escPris, Target: escGuard, OptionID: "hello", Range: 3, Roller: lowestDie{},
	})
	require.NoError(t, err)
}
