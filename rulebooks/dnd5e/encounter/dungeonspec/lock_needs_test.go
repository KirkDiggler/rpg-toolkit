// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// lock_needs_test.go is A LOCK'S ROLLED WAY CAN NEED A THING CARRIED
// (rpg-project#1812, story #1531), the compiler's half: `- { ability: dex,
// dc: 13, needs: brass-key }` names a HOLDABLE PROP of the site the one rolling
// must hold, and only a door's lock may list one. Played on lock_keys_test.go's
// small site, where brass-key is the one holdable prop.

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func TestARolledWayCanNeedAThing_CompilesAndLowers(t *testing.T) {
	lock := theGatesLock(t, gateLocked(t, "[{ ability: dex, dc: 13, needs: brass-key }, { ability: str, dc: 18 }]"))

	require.Equal(t, []encounter.CheckApproach{
		{Ability: "dex", DC: 13, Needs: "brass-key"}, {Ability: "str", DC: 18},
	}, lock.Approaches)
	require.Empty(t, lock.Keys(), "it is a rolled way still")
	require.Len(t, lock.Checks(), 2)
}

func TestARolledWayCanNeedAThing_Refusals(t *testing.T) {
	const onALockOnly = "a thing needed is a way through a door's lock only: a line's check and a concealment's checks need nothing carried"
	for name, tc := range map[string]struct{ source, path, message string }{
		"a prop nobody can pick up": {gateLocked(t, "[{ ability: dex, dc: 13, needs: dish }]"), lockAt + "[0].needs",
			`a needed thing is a thing held, and the prop "dish" is not holdable: bind it holdable: true, or name a holdable prop (the holdable props are brass-key)`},
		"an id the site does not place": {gateLocked(t, "[{ ability: dex, dc: 13, needs: gold-crown }]"), lockAt + "[0].needs",
			`a needed thing is a thing held, and no prop in this site has the id "gold-crown": place a prop and bind it holdable: true (the holdable props are brass-key)`},
		"a needed thing beside a key": {gateLocked(t, "[{ key: brass-key, needs: brass-key }]"), lockAt + "[0].needs",
			"a key way has no `needs`: holding the key opens the door, with no roll"},
		"a needed thing on a line's check": {strings.Replace(giveSource(t), "          - ability: persuasion\n            dc: 11\n",
			"          - ability: persuasion\n            dc: 11\n            needs: brass-key\n", 1), "conversations.the-gifts.lines[3].check[0].needs", onALockOnly},
		"a needed thing on a concealment's checks": {giveSource(t) + "concealments:\n  hidden-shelf:\n    checks: [{ ability: dex, dc: 12, needs: brass-key }]\n    props: [shelf]\n",
			"concealments.hidden-shelf.checks[0].needs", onALockOnly},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, tc.source), tc.path, tc.message)
		})
	}
}
