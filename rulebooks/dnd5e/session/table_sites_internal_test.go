// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// EVERY GAME OF EVERY SITE THE SESSION LOADS IS BUILT (rpg-project#1681, the
// compiler's second half): the compiler judges the shape of what an author wrote
// and that its names agree; the table judges what it can play. A site whose game
// the compiler lets through and the table refuses would otherwise fail only
// when a run launches, so each site of this module with a table is compiled and
// every table's game built through the table's own constructor here.
func TestEveryGameOfEverySiteWithATableIsBuilt(t *testing.T) {
	files, err := filepath.Glob("testdata/*.yaml")
	require.NoError(t, err)
	built := 0
	for _, file := range files {
		raw, err := os.ReadFile(file)
		require.NoError(t, err)
		if !strings.Contains(string(raw), "\ngameTables:") {
			continue
		}
		compiled, err := dungeonspec.LoadWith(&dungeonspec.LoadInput{Raw: raw, SendersFor: SendersFor})
		require.NoError(t, err, "%s compiles", file)
		sittings, err := launchTables(context.Background(), &compiled)
		require.NoError(t, err, "%s: every table's game is built and every table is a sitting", file)
		require.Len(t, sittings, len(compiled.GameTables), file)
		built += len(sittings)
	}
	require.Positive(t, built, "positive first: a site with tables was found and built")
}
