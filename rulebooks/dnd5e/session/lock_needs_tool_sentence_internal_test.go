// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestLockNeedsToolSentence pins the words of the refusal (rpg-project#1823): each
// distinct tool by the name its table gives, else its id, joined with " or " in
// the order written.
func TestLockNeedsToolSentence(t *testing.T) {
	names := map[string]string{"thieves-tools": "Thieves' Tools", "masterwork-picks": "Masterwork picks"}
	cases := []struct {
		name  string
		tools []string
		want  string
	}{
		{"one tool by its name", []string{"thieves-tools"}, `picking the lock on "storeroom" needs Thieves' Tools`},
		{"a custom item by its name", []string{"masterwork-picks"}, `picking the lock on "storeroom" needs Masterwork picks`},
		{"several in the written order", []string{"masterwork-picks", "thieves-tools"},
			`picking the lock on "storeroom" needs Masterwork picks or Thieves' Tools`},
		{"the same tool twice is said once", []string{"thieves-tools", "thieves-tools"},
			`picking the lock on "storeroom" needs Thieves' Tools`},
		{"an unknown tool by its id", []string{"lockpiks"}, `picking the lock on "storeroom" needs lockpiks`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, lockNeedsToolSentence("storeroom", c.tools, names))
		})
	}
}
