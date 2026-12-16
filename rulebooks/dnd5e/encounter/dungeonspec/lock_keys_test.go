// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// lock_keys_test.go is A LOCK OPENS TO A KEY (rpg-project#1476, story #1448),
// the compiler's half: a lock's list of ways through takes a key way,
// `- { key: brass-key }`, naming a HOLDABLE PROP of the site (rpg-project#1492); a key
// way names no roll; a key is a way through a door's lock and nothing else's.
// Played on the small a-locks-key-is-held site (castletest/testdata), never on
// the castle.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

const (
	gateClosed = "      gate-wall-door:\n        closed: true\n"
	lockAt     = "room.room.doorBindings.gate-wall-door.locked"
)

func lockSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/a-locks-key-is-held-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// giveSource is the row-gives-a-thing site, which has a line and a prop to hang
// a key way that is not a lock's on (the refusal comes before any id is read).
func giveSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/row-gives-a-thing-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

// gateLocked is the small site with its gate door locked with the ways written.
func gateLocked(t *testing.T, ways string) string {
	t.Helper()
	source := lockSource(t)
	require.Equal(t, 1, strings.Count(source, gateClosed), "the site shuts its gate once")

	return strings.Replace(source, gateClosed, "      gate-wall-door:\n        locked: "+ways+"\n", 1)
}

// theGatesLock is the lock the compiled site's gate door carries.
func theGatesLock(t *testing.T, source string) encounter.Lock {
	t.Helper()
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	for _, d := range compiled.Field.Doors {
		if strings.HasSuffix(string(d.ID), "gate-wall-door") {
			lock, locked := d.State.Lock()
			require.True(t, locked, "the gate is locked")

			return lock
		}
	}
	require.FailNow(t, "the site has its gate door")

	return encounter.Lock{}
}

// Test 1 (the compiler's half): a lock with a check way and a key way.
func TestALockOpensToAKey_ACheckAndAKeyCompile(t *testing.T) {
	lock := theGatesLock(t, gateLocked(t, "[{ ability: dex, tool: 'dnd5e:tools:thieves-tools', dc: 13 }, { key: brass-key }]"))

	require.Equal(t, []encounter.CheckApproach{
		{Ability: "dex", Tool: "dnd5e:tools:thieves-tools", DC: 13}, {Key: "brass-key"},
	}, lock.Approaches)
	require.Equal(t, []string{"brass-key"}, lock.Keys())
	require.Len(t, lock.Checks(), 1)
}

// Test 4 (the compiler's half): a lock may list a key alone.
func TestALockOpensToAKey_AKeyAloneCompiles(t *testing.T) {
	lock := theGatesLock(t, gateLocked(t, "[{ key: brass-key }]"))

	require.Equal(t, []encounter.CheckApproach{{Key: "brass-key"}}, lock.Approaches)
	require.Empty(t, lock.Checks(), "it cannot be picked or forced")
}

// Test 7: what a key way may not be, each sentence at its own path.
func TestALockOpensToAKey_Refusals(t *testing.T) {
	const keyOnlyLock = "a key is a way through a door's lock only: a line's check and a concealment's checks take rolls"
	for name, tc := range map[string]struct{ source, path, message string }{
		"an id the site does not have": {gateLocked(t, "[{ key: gold-crown }]"), lockAt + "[0].key",
			`a key is a thing held, and no prop in this site has the id "gold-crown": place a prop and bind it holdable: true (the holdable props are brass-key)`},
		"a custom item": {gateLocked(t, "[{ key: toy-soldier }]"), lockAt + "[0].key",
			`a key is a thing held, and "toy-soldier" is a custom item, which is taken into the inventory: bind a placed prop holdable: true and name that (the holdable props are brass-key)`},
		"a prop nobody can pick up": {gateLocked(t, "[{ key: dish }]"), lockAt + "[0].key",
			`a key is a thing held, and the prop "dish" is not holdable: bind it holdable: true, or name a holdable prop (the holdable props are brass-key)`},
		"a key with an ability": {gateLocked(t, "[{ key: brass-key, ability: dex }]"), lockAt + "[0].ability",
			"a key way has no `ability`: holding the key opens the door, with no roll"},
		"a key with a tool": {gateLocked(t, "[{ key: brass-key, tool: dnd5e:tools:thieves-tools }]"), lockAt + "[0].tool",
			"a key way has no `tool`: holding the key opens the door, with no roll"},
		"a key with a dc": {gateLocked(t, "[{ key: brass-key, dc: 10 }]"), lockAt + "[0].dc",
			"a key way has no `dc`: holding the key opens the door, with no roll"},
		"the same key twice": {gateLocked(t, "[{ key: brass-key }, { ability: dex, dc: 12 }, { key: brass-key }]"), lockAt + "[2].key",
			`the key "brass-key" is already a way through this lock, at [0]`},
		"a key on a line's check": {strings.Replace(giveSource(t), "          - ability: persuasion\n            dc: 11\n",
			"          - key: brass-key\n", 1), "conversations.the-gifts.lines[3].check[0].key", keyOnlyLock},
		"a key on a concealment's checks": {giveSource(t) + "concealments:\n  hidden-shelf:\n    checks: [{ key: brass-key }]\n    props: [shelf]\n",
			"concealments.hidden-shelf.checks[0].key", keyOnlyLock},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, tc.source), tc.path, tc.message)
		})
	}
}

// A v2 door's `concealed` takes rolls, not a key; and a v2 lock's key names an
// item that site cannot declare.
func TestALockOpensToAKey_AV2DoorsConcealedRefusesAKey(t *testing.T) {
	raw, err := os.ReadFile("testdata/reference-tomb.yaml")
	require.NoError(t, err)
	const locked = "    locked: [{ ability: dex, dc: 12 }]\n"
	require.Equal(t, 1, strings.Count(string(raw), locked))
	source := strings.Replace(string(raw), locked, locked+"    concealed: [{ key: brass-key }]\n", 1)

	errs := refusals(t, source)

	var found bool
	for _, e := range errs {
		if strings.HasSuffix(e.Path, ".concealed[0].key") {
			found = true
			require.Equal(t, "a key is a way through a door's lock only: a line's check and a concealment's checks take rolls", e.Message)
		}
	}
	require.True(t, found, "refused at the key: %v", errs)
}

// Test 9: a site with no key way compiles to the same picture as before: the
// new field is left out of a lock's JSON, so every committed picture is the
// same bytes (TestEveryContentFileCompilesToItsCommittedPicture is the proof
// over every file; this one names the word).
func TestALockOpensToAKey_ALockWithNoKeyWayHasNoKeyInItsJSON(t *testing.T) {
	compiled := loadContent(t, "testdata/reference-tomb.yaml")
	var locks []string
	for _, d := range compiled.Field.Doors {
		if lock, locked := d.State.Lock(); locked {
			raw, err := json.Marshal(lock.Approaches)
			require.NoError(t, err)
			locks = append(locks, string(raw))
		}
	}

	require.NotEmpty(t, locks, "the site has a locked door, or this proves nothing")
	for _, raw := range locks {
		require.Contains(t, raw, `"DC":`)
		require.NotContains(t, raw, `Key`, "a lock with no key way leaves no key")
	}

	keyed, err := json.Marshal([]encounter.CheckApproach{{Key: "brass-key"}})
	require.NoError(t, err)
	require.Equal(t, `[{"Ability":"","Tool":"","DC":0,"Key":"brass-key"}]`, string(keyed), "and a key way writes it")
}
