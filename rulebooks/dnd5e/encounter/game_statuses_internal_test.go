// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// game_statuses_internal_test.go: S22b part 2 (rpg-project#1658). A status only
// a game gives (a table's failed drink) has no row or state to carry its block,
// so the run carries it: SetupInput.GameStatuses, saved as EncounterData's
// `game_statuses`, omitted when empty. It is the SAME StatusGrant a row's
// apply_status carries, the status named by its id, without a receiver or a
// time (the member and the end are the game's). The id below is a PLACEHOLDER
// OF OURS.

func gameStatus() StatusGrant {
	return StatusGrant{ID: "tipsy"} // (placeholder id)
}

func gameStatusSetup(statuses ...StatusGrant) *SetupInput {
	in := defaultActivitySetup(activityThoughtful)
	in.GameStatuses = statuses

	return in
}

func TestAGameStatusIsSavedWithTheRun(t *testing.T) {
	enc, err := NewEncounter(gameStatusSetup(gameStatus()))
	require.NoError(t, err)
	data := enc.ToData()
	require.Len(t, data.GameStatuses, 1)
	require.Equal(t, "tipsy", data.GameStatuses[0].ID)
	require.Equal(t, gameStatus(), data.GameStatuses[0])
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"game_statuses"`, "positive first: the key is written when there is one")
}

func TestARunWithNoGameStatusWritesNoKey(t *testing.T) {
	enc, err := NewEncounter(gameStatusSetup())
	require.NoError(t, err)
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(raw), "game_statuses")
}

func TestAGameStatusSurvivesSaveAndReload(t *testing.T) {
	setup := gameStatusSetup(gameStatus())
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var back EncounterData
	require.NoError(t, json.Unmarshal(raw, &back))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: back, Capabilities: setup.Capabilities})
	require.NoError(t, err)
	got := loaded.ToData().GameStatuses
	require.Len(t, got, 1)
	require.Equal(t, "tipsy", got[0].ID)
	require.Equal(t, gameStatus(), got[0])
}

func TestARunSavedBeforeGameStatusesLoadsWithNone(t *testing.T) {
	setup := gameStatusSetup()
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.False(t, strings.Contains(string(raw), "game_statuses"), "an older save has no such key")
	var old EncounterData
	require.NoError(t, json.Unmarshal(raw, &old))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: old, Capabilities: setup.Capabilities})
	require.NoError(t, err)
	require.Empty(t, loaded.ToData().GameStatuses)
}

func TestTheRunCopiesItsGameStatuses(t *testing.T) {
	given := []StatusGrant{gameStatus()}
	enc, err := NewEncounter(gameStatusSetup(given...))
	require.NoError(t, err)
	given[0].ID = "changed"
	out := enc.ToData()
	require.Equal(t, "tipsy", out.GameStatuses[0].ID, "the caller's list is not the run's")
	require.Equal(t, gameStatus(), out.GameStatuses[0])
	out.GameStatuses[0].ID = "changed"
	again := enc.ToData()
	require.Equal(t, "tipsy", again.GameStatuses[0].ID, "a read is not the run's own")
	require.Equal(t, gameStatus(), again.GameStatuses[0])
}

func TestAGameStatusIsRefusedByItsReason(t *testing.T) {
	_, err := NewEncounter(gameStatusSetup(gameStatus()))
	require.NoError(t, err, "positive first: a whole one is taken")

	bad := map[string]struct {
		grant  StatusGrant
		reason string
	}{
		"no id":      {StatusGrant{}, "no id"},
		"a receiver": {StatusGrant{ID: "tipsy", To: "speaker"}, "no receiver"},
		"a time":     {StatusGrant{ID: "tipsy", Until: &StatusUntil{Rounds: 3}}, "no time"},
	}
	for name, c := range bad {
		t.Run(name, func(t *testing.T) {
			_, err := NewEncounter(gameStatusSetup(c.grant))
			require.Error(t, err)
			require.Contains(t, err.Error(), c.reason)
		})
	}
	dup := gameStatus()
	_, err = NewEncounter(gameStatusSetup(dup, dup))
	require.ErrorContains(t, err, "twice")

	// the same refusals at load: a saved run whose game status has a receiver is refused, by ErrInvalidData.
	setup := gameStatusSetup(gameStatus())
	enc, err := NewEncounter(setup)
	require.NoError(t, err)
	data := enc.ToData()
	data.GameStatuses[0].To = "speaker"
	_, err = LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: setup.Capabilities})
	require.ErrorIs(t, err, ErrInvalidData)
}

func TestAGameStatusSurvivesTheSplitIntoPiecesAndTheJoin(t *testing.T) {
	enc, err := NewEncounter(gameStatusSetup(gameStatus()))
	require.NoError(t, err)
	ck, err := enc.ToCheckpoint(&ToCheckpointInput{})
	require.NoError(t, err)
	out, err := SplitPieces(&SplitPiecesInput{Data: &ck.Rest})
	require.NoError(t, err)
	pieces := map[PieceKey][]byte{}
	for key, p := range out.Pieces {
		pieces[key] = p.Bytes
	}
	joined, err := JoinPieces(&JoinPiecesInput{Pieces: pieces})
	require.NoError(t, err)
	require.Len(t, joined.GameStatuses, 1, "a field in no piece is lost on every save")
	require.Equal(t, gameStatus(), joined.GameStatuses[0])
}
