// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// line_requires_a_thing_test.go is A LINE REQUIRES A THING CARRIED OR A SUM
// (rpg-project#1448, #1462), the one trip through the compiler and the
// encounter: the small site (testdata/row-gives-a-thing-site.yaml) rewritten
// so a line requires the key, compiled, launched, and offered to a member the
// host says meets it and to one it says nothing of. Never the castle.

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

func TestALineRequiresAThingIsOfferedThroughTheCompiledSite(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(rowThingFixture)
	require.NoError(t, err)
	head := "      - id: hand-key\n        say: Is there a key for the servants' door?\n"
	source := strings.Replace(string(raw), head, head+"        requires:\n          - has: { item: brass-key }\n", 1)
	require.NotEqual(t, string(raw), source)
	path := filepath.Join(t.TempDir(), "line-requires-a-thing-site.yaml")
	require.NoError(t, os.WriteFile(path, []byte(source), 0o600))
	compiled, err := dungeonspec.Load([]byte(source))
	require.NoError(t, err)
	require.Equal(t, []dungeonspec.HasRequirement{{Key: "brass-key", Item: "brass-key"}}, compiled.HasRequirements(),
		"what the host must answer")

	s := openTheCastleAs(t, castleHost{
		at: besideTheRowGuards, fixture: path,
		players: []encounter.MemberInput{{ID: rowPilgrim, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 11}}},
	})
	offered := func(has []encounter.HasKey) []string {
		options, err := s.enc.OptionsForHaving(hero, rowGuard1, has)
		require.NoError(t, err)
		ids := []string{}
		for _, o := range options {
			ids = append(ids, o.ID)
		}
		return ids
	}

	require.NotContains(t, offered(nil), "hand-key", "nothing handed in: not met")
	require.Contains(t, offered([]encounter.HasKey{"brass-key"}), "hand-key", "the key met: offered")
	require.Contains(t, offered(nil), "ask-pay", "a line that asks nothing is untouched")
}
