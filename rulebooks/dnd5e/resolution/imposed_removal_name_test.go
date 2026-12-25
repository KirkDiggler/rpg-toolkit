// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A removal an imposed effect carries says the status's name and the reason in
// fields of their own, beside the sentence (rpg-project#1736).

// aRemovalOf is the one removal an imposed list holds.
func aRemovalOf(t *testing.T, effects []ImposedEffect) ImposedEffect {
	t.Helper()
	var found []ImposedEffect
	for _, effect := range effects {
		if effect.Kind == ImposedConditionRemoved {
			found = append(found, effect)
		}
	}
	require.Len(t, found, 1, "one removal told")

	return found[0]
}

// waryBoth is a status Dodge lifts and a hit wakes.
const waryBoth = `{"name":"Wary","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_when_given":"dodging"},{"ends_on":"damaged"}],"again":"refused"}`
