// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
)

// A RESTORE SPEAKS THE WORDS A LAUNCH DID: the senders built from a stored
// run's sittings are the senders built from the compiled tables, so a list that
// stated the table when the site was loaded loads again when the run is.
func TestTheSendersOfARestoreAreTheSendersOfLaunch(t *testing.T) {
	raw, err := os.ReadFile("testdata/table-games-site.yaml")
	require.NoError(t, err)
	compiled, err := dungeonspec.Load(raw)
	require.NoError(t, err)

	atLaunch, err := SendersFor(compiled.GameTables)
	require.NoError(t, err)
	sittings, err := launchTables(context.Background(), &compiled)
	require.NoError(t, err)
	atRestore, err := sendersOfSittings(sittings)
	require.NoError(t, err)
	require.Len(t, atLaunch, 1)
	require.Len(t, atRestore, 1)

	require.Equal(t, atLaunch[0].Name(), atRestore[0].Name())
	require.Equal(t, atLaunch[0].Moments(), atRestore[0].Moments())
	require.Equal(t, atLaunch[0].Notices(), atRestore[0].Notices())
	for _, creature := range []encounter.MemberID{"", "guard-1", "guard-far", "nobody"} {
		for _, row := range []string{`{"keep":{"faces":[6]}}`, `{"keep":{"faces":[7]}}`, `{"make":{"Palm":{"pick":"highest","to":[3]}}}`, `{"watch":true}`} {
			in := &encounter.CheckRowInput{Key: "hand", Row: &behavior.Answer{Weight: 1, Host: json.RawMessage(row)}, Creature: creature}
			launched, restored := atLaunch[0].CheckRow(in), atRestore[0].CheckRow(in)
			require.Equal(t, launched == nil, restored == nil, "%s on %q", row, creature)
			if launched != nil {
				require.Equal(t, launched.Error(), restored.Error())
			}
		}
	}

	none, err := sendersOfSittings(nil)
	require.NoError(t, err)
	require.Empty(t, none)
}
