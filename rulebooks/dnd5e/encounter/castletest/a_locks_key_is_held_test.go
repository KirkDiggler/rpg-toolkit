// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// a_locks_key_is_held_test.go is A LOCK'S KEY IS A HELD THING (rpg-project#1492,
// story #1448), the trip through the compiler and the running encounter on the
// small site (testdata/a-locks-key-is-held-site.yaml), never the castle: the
// brass key lies in the scene with its own label, a lock names it, and the
// scene answers who holds it, with the key's own words.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestTheSceneAnswersWhoHoldsTheBrassKeyWithItsLabel(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("testdata/a-locks-key-is-held-site.yaml")
	require.NoError(t, err)
	source := strings.Replace(string(raw), "      gate-wall-door:\n        closed: true\n",
		"      gate-wall-door:\n        locked: [{ ability: dex, dc: 13 }, { key: brass-key }]\n", 1)
	require.NotEqual(t, string(raw), source)
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	var gate encounter.DoorID
	for _, d := range compiled.Field.Doors {
		if strings.HasSuffix(string(d.ID), "gate-wall-door") {
			gate = d.ID
		}
	}
	require.NotEmpty(t, gate, "precondition: the site's gate")
	path := filepath.Join(t.TempDir(), "a-locks-key-is-held-site.yaml")
	require.NoError(t, os.WriteFile(path, []byte(source), 0o600))
	s := openTheCastleAs(t, castleHost{
		at: besideTheRowGuards, fixture: path,
		players: []encounter.MemberInput{{ID: rowPilgrim, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 11}}},
	})
	_, holds := s.enc.HeldKeyFor(hero, gate)
	require.False(t, holds, "precondition: nobody holds the key yet")

	_, err = s.enc.Hold(&encounter.HoldInput{Member: hero, Target: "brass-key", Range: 30})
	require.NoError(t, err)

	got, holds := s.enc.HeldKeyFor(hero, gate)
	require.True(t, holds)
	require.Equal(t, encounter.HeldKey{Key: "brass-key", Label: "Brass key"}, got, "the key's own words, from its scene node")
	_, holds = s.enc.HeldKeyFor(rowPilgrim, gate)
	require.False(t, holds, "and the other member holds none")
}
