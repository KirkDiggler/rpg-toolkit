// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_fault_log_test.go is rpg-project#1648: the CAUSE of a change the table's
// host failed to make is logged, once, at error level with the kind, the member and
// the cause, and is in no act, no story and no record: a player reads only the
// table's fixed sentence.

func TestAHostFaultsCauseIsLoggedAndNeverToldToAnyone(t *testing.T) {
	var logged bytes.Buffer
	s := newContestScene(t)
	s.logger = slog.New(slog.NewJSONHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))
	s.manager()
	cause := errors.New("the vault of the store is on fire (placeholder secret)")

	_, err := s.drinkWith(cause, 3)
	require.NoError(t, err, "the failed save stands")
	require.Len(t, recordStepsOf(t, s, tableplay.StepStatusRefused), 1, "positive first: the table recorded its fixed sentence")

	var lines []map[string]any
	for _, raw := range bytes.Split(bytes.TrimSpace(logged.Bytes()), []byte("\n")) {
		if len(raw) == 0 {
			continue
		}
		var line map[string]any
		require.NoError(t, json.Unmarshal(raw, &line))
		lines = append(lines, line)
	}
	require.Len(t, lines, 1, "exactly one structured line")
	require.Equal(t, "ERROR", lines[0]["level"])
	require.Equal(t, tableplay.KindGiveStatus, lines[0]["kind"])
	require.Equal(t, "alice", lines[0]["member"])
	require.Contains(t, lines[0]["cause"], "vault of the store")

	for _, member := range []string{"alice", "bob", "carol"} {
		raw, err := json.Marshal(tableActs(t, s.mgr, member))
		require.NoError(t, err)
		require.NotContains(t, string(raw), "vault", member+"'s acts")
	}
	raw, err := json.Marshal(recordSteps(t, s))
	require.NoError(t, err)
	require.NotContains(t, string(raw), "vault", "the record")
}
