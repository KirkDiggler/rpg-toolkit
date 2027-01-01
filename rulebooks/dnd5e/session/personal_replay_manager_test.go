// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestPersonalReplayManagerResumesOnlyPersonalCompleteEvidence(t *testing.T) {
	ctx := context.Background()
	raw, err := os.ReadFile(keySitePath)
	require.NoError(t, err)
	base, err := dungeonspec.Load(raw)
	require.NoError(t, err)
	s := newKeySceneWith(t, false, func(compiled *dungeonspec.Compiled) { *compiled = base })
	checkpoint := func(who, player string) (*session.PersonalCheckpointOutput, error) {
		return s.mgr.PersonalCheckpoint(ctx, &session.PersonalCheckpointInput{Session: "sess", Member: who, Player: player})
	}
	story := func(who, after string) *session.PersonalStoryOutput {
		out, err := s.mgr.PersonalStory(ctx, &session.PersonalStoryInput{Session: "sess", Member: who, Player: "player-" + who, AfterEvidenceID: after})
		require.NoError(t, err)
		return out
	}
	seats := []string{"alice", "bob", "cleric"}
	s.hold("alice")
	for _, who := range seats {
		_, err := checkpoint(who, "player-"+who)
		require.ErrorIs(t, err, session.ErrUnavailablePersonalCheckpoint)
	}
	_, err = walkOn(ctx, s.mgr, &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{{X: -5, Y: 12}}})
	require.NoError(t, err)
	aliceWalk, err := checkpoint("alice", "player-alice")
	require.NoError(t, err)
	_, err = s.unlock("alice", twoWayDoor)
	require.NoError(t, err)

	for _, who := range seats {
		cp, err := checkpoint(who, "player-"+who)
		require.NoError(t, err, who)
		require.Equal(t, who, cp.Owner.Member)
		require.NotEmpty(t, cp.EvidenceID)
		require.Contains(t, cp.Index.DeliveryKeys, cp.EvidenceID)
		resumed := story(who, cp.EvidenceID)
		require.Empty(t, resumed.Gap)
		require.Empty(t, resumed.Deliveries)
		require.Equal(t, cp.Index, resumed.Index)
		beginning := story(who, "")
		require.Equal(t, session.PersonalStoryMissingSource, beginning.Gap)
		require.Empty(t, beginning.Deliveries)
	}
	_, err = checkpoint("alice", "player-bob")
	require.ErrorIs(t, err, session.ErrNotSeated)
	_, err = s.mgr.PersonalStory(ctx, &session.PersonalStoryInput{Session: "sess", Member: "alice", Player: "player-bob"})
	require.ErrorIs(t, err, session.ErrNotSeated)

	opened := story("alice", aliceWalk.EvidenceID)
	require.Empty(t, opened.Gap)
	require.NotEmpty(t, opened.Deliveries)
	first := opened.Deliveries[0]
	require.NotNil(t, first.Cue)
	require.Empty(t, first.Cue.Key)
	require.Equal(t, opened.Deliveries[1:], story("alice", first.EvidenceID).Deliveries)

	stored := s.encs.byID[s.sess.byID["sess"].Encounter]
	var aliceLook, closure string
	for _, row := range stored.Log.Entries {
		if row.Tags["tag"] == encounter.UnlockObservationTag {
			look, err := encounter.ReadUnlockObservation(record.Entry{Tags: row.Tags, At: row.At, Payload: row.Payload})
			require.NoError(t, err)
			if look.Recipient == "alice" {
				aliceLook = row.ID
			}
		}
		if row.Tags["tag"] == encounter.UnlockReplayEndTag {
			closure = row.ID
		}
	}
	require.NotEmpty(t, aliceLook)
	require.NotEmpty(t, closure)
	for _, id := range []string{aliceLook, closure, "fabricated"} {
		result := story("bob", id)
		require.Equal(t, session.PersonalStoryMissingSource, result.Gap)
		require.Empty(t, result.Deliveries)
	}
	require.Empty(t, story("alice", aliceLook).Gap, "Alice's complete look is her own boundary")

	for _, tc := range []struct {
		name, tag, field string
		value            any
	}{
		{name: "missing listed evidence", tag: encounter.UnlockReplaySightTag},
		{name: "paused closure", tag: encounter.UnlockReplayEndTag, field: "complete", value: false},
		{name: "unmapped sight", tag: encounter.UnlockReplaySightTag, field: "unsupported", value: true},
		{name: "corrupt floor source", tag: encounter.UnlockReplayCutTag, field: "floor_seq", value: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storedID := s.sess.byID["sess"].Encounter
			changed, err := s.encs.GetEncounter(ctx, storedID)
			require.NoError(t, err)
			var edited bool
			for i := range changed.Log.Entries {
				row := &changed.Log.Entries[i]
				if row.Tags["tag"] != tc.tag {
					continue
				}
				if tc.field == "" {
					// Keep a loadable contiguous Record, but remove every listed
					// sight receipt from the opening's evidence set.
					delete(row.Tags, "tag")
				} else {
					var body map[string]json.RawMessage
					require.NoError(t, json.Unmarshal(row.Payload, &body))
					body[tc.field], err = json.Marshal(tc.value)
					require.NoError(t, err)
					row.Payload, err = json.Marshal(body)
					require.NoError(t, err)
				}
				edited = true
			}
			require.True(t, edited)
			s.encs.byID[storedID] = changed
			t.Cleanup(func() { s.encs.byID[storedID] = stored })
			for _, who := range seats {
				cp, err := checkpoint(who, "player-"+who)
				require.ErrorIs(t, err, session.ErrUnavailablePersonalCheckpoint)
				require.Nil(t, cp)
			}
			result := story("alice", aliceWalk.EvidenceID)
			require.Equal(t, session.PersonalStoryMissingSource, result.Gap)
			require.Empty(t, result.Deliveries, "no partial opening may escape")
		})
	}
}
