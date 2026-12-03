// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec_test

// creature_holds_test.go is A CREATURE STARTS THE RUN HOLDING A THING
// (rpg-project#1494, story #1448), the compiler's half: a monster binding's
// `holds:` takes an intel record OR a holdable prop of the site, a prop split
// from a record by what the id is, and what could never be met is refused at
// its own path. Played on the small a-creature-starts-holding site
// (castletest/testdata), never on the castle.

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

func holdsSource(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("../castletest/testdata/a-creature-starts-holding-site.yaml")
	require.NoError(t, err)

	return strings.ReplaceAll(string(raw), "\r\n", "\n")
}

func holdsWith(t *testing.T, old, replacement string) string {
	t.Helper()
	source := holdsSource(t)
	require.Equal(t, 1, strings.Count(source, old), "the site says %q once", old)

	return strings.Replace(source, old, replacement, 1)
}

const (
	guardOneDeclared = "      - id: guard-1\n        ref: dnd5e:monsters:guard\n        startingCell:\n          location: {q: -5, r: 9}\n          facing: s\n"
	guardOneBinding  = "      guard-1:\n        faction: garrison\n        holds:\n          - gate-rumour\n          - brass-key\n"
	guardAt          = "room.room.monsterBindings.guard-1.holds"
)

// withASecondGuardHolding adds guard-2, bound with the holds given.
func withASecondGuardHolding(t *testing.T, holds string) string {
	t.Helper()
	source := holdsWith(t, guardOneDeclared, guardOneDeclared+
		"      - id: guard-2\n        ref: dnd5e:monsters:guard\n        startingCell:\n          location: {q: -3, r: 9}\n          facing: s\n")

	return strings.Replace(source, guardOneBinding, guardOneBinding+"      guard-2:\n        faction: garrison\n        holds: "+holds+"\n", 1)
}

// TEST 1: the grammar accepts a creature whose `holds:` lists a record and a
// holdable prop; the compiled placement tells them apart.
func TestACreatureHolds_ARecordAndAHoldablePropCompile(t *testing.T) {
	c, err := dungeonspec.Load([]byte(holdsSource(t)))
	require.NoError(t, err)

	var guard *dungeonspec.MonsterPlacement
	for i := range c.Monsters {
		if c.Monsters[i].MemberID == "guard-1" {
			guard = &c.Monsters[i]
		}
	}
	require.NotNil(t, guard)
	require.Equal(t, []string{"a-creature-starts-holding-site/gate-rumour"}, guard.Holds, "the record, minted as ever")
	require.Equal(t, []string{"brass-key"}, guard.HoldsProps, "the prop, by the id the scene knows it by")
}

// TEST 2: what could never be met, each at its path with its sentence.
func TestACreatureHolds_IsRefusedWhereItCannotBeMet(t *testing.T) {
	for name, tc := range map[string]struct{ source, path, message string }{
		"an id that is neither": {holdsWith(t, guardOneBinding, "      guard-1:\n        faction: garrison\n        holds:\n          - gate-rumour\n          - nothing\n"),
			guardAt + "[1]", `"guard-1" holds "nothing", and this dungeon has neither an intel record nor a holdable prop with that id`},
		"a prop that is not holdable": {holdsWith(t, guardOneBinding, "      guard-1:\n        faction: garrison\n        holds:\n          - gate-rumour\n          - dish\n"),
			guardAt + "[1]", `"guard-1" holds the prop "dish", which is not holdable: bind it holdable: true to have a creature hold it`},
		"an id that is both a record and a prop": {holdsWith(t, "intel:\n  - id: gate-rumour\n", "intel:\n  - id: brass-key\n    reveals:\n      fact: a-key\n  - id: gate-rumour\n"),
			guardAt + "[1]", `"guard-1" holds "brass-key", which is both an intel record and a prop of this dungeon: rename one, so what it holds is not ambiguous`},
		"one prop in two creatures": {withASecondGuardHolding(t, "[brass-key]"),
			"room.room.monsterBindings.guard-2.holds[0]", `"guard-2" holds the prop "brass-key", which "guard-1" already holds: a thing is one object and has one holder`},
		"a prop that says arrives": {holdsWith(t, "      brass-key:\n        holdable: true\n", "      brass-key:\n        holdable: true\n        arrives: { round: 3 }\n"),
			guardAt + "[1]", `"guard-1" holds the prop "brass-key", which says arrives: a thing in someone's hands is not waiting to arrive`},
	} {
		t.Run(name, func(t *testing.T) {
			requireExactDefect(t, refusals(t, tc.source), tc.path, tc.message)
		})
	}
}

// TEST 8: a site whose creatures hold only records compiles with no `holdsProps`
// key: the castle's picture is the guard for every newer key, and a creature
// that holds a prop writes it.
func TestACompiledSiteWhoseCreaturesHoldOnlyRecordsHasNoHoldsPropsKey(t *testing.T) {
	picture := pictureOf(t, "testdata/world-builder-v4-castle.yaml")
	require.Contains(t, picture, `"Holds"`, "precondition: the castle's creatures hold records")
	require.Zero(t, strings.Count(picture, `"HoldsProps"`), "a creature that holds no prop leaves no key")

	raw, err := json.MarshalIndent(loadSource(t, holdsSource(t)), "", "  ")
	require.NoError(t, err)
	require.Contains(t, string(raw), `"HoldsProps"`, "a creature that holds one writes it")
}
