// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback_test

// lock_keys_test.go is THE READ-BACK SAYS A LOCK'S KEY (rpg-project#1476,
// story #1448): a lock that lists a key way says it in plain words beside its
// checks, and a lock with only a key says it cannot be picked or forced.

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec/readback"
)

// theGatesWords is what the read-back says of the small site's gate door when
// it is locked with ways.
func theGatesWords(t *testing.T, ways string) string {
	t.Helper()
	raw, err := os.ReadFile("../../castletest/testdata/a-locks-key-is-held-site.yaml")
	require.NoError(t, err)
	const closed = "      gate-wall-door:\n        closed: true\n"
	site := strings.ReplaceAll(string(raw), "\r\n", "\n")
	require.Equal(t, 1, strings.Count(site, closed))
	rb, err := readback.Of([]byte(strings.Replace(site, closed, "      gate-wall-door:\n        locked: "+ways+"\n", 1)))
	require.NoError(t, err)
	for _, st := range rb.Statements() {
		if st.Path == "room.room.doorBindings.gate-wall-door" {
			return st.Sentence
		}
	}
	require.FailNow(t, "the gate door is read back")

	return ""
}

// Test 8: a check and a key.
func TestALockOpensToAKey_TheReadBackSaysTheKeyBesideTheCheck(t *testing.T) {
	said := theGatesWords(t, "[{ ability: dex, tool: 'dnd5e:tools:thieves-tools', dc: 13 }, { key: brass-key }]")

	require.Contains(t, said, "opening it takes Dexterity with `dnd5e:tools:thieves-tools` against DC 13, "+
		"or holding the key `brass-key` (Brass key): whoever holds it opens the door with no roll")
}

// A lock with only a key.
func TestALockOpensToAKey_TheReadBackSaysAKeyOnlyLockCannotBePicked(t *testing.T) {
	said := theGatesWords(t, "[{ key: brass-key }]")

	require.Contains(t, said, "opening it takes holding the key `brass-key` (Brass key): whoever holds it opens the door with no roll")
	require.Contains(t, said, "it cannot be picked or forced")
}
