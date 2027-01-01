// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func TestKeyedReplayEvidenceRejectsAnIncompleteOperation(t *testing.T) {
	world, _ := keyedHall(t, encounter.SharingView, false, false, nil)
	act, _ := keyedUnlock(t, world, servantsDoor)
	in := keyedRead(t, world, act, "bob")
	out, err := checkedKeyedReplayEvidence(in)
	require.NoError(t, err)
	require.NotNil(t, out)

	for name, mutate := range map[string]func([]record.Entry) []record.Entry{
		"missing end": func(entries []record.Entry) []record.Entry {
			return slices.DeleteFunc(entries, func(e record.Entry) bool { return e.Tags["tag"] == "unlock_replay_end" })
		},
		"missing listed observation": func(entries []record.Entry) []record.Entry {
			return slices.DeleteFunc(entries, func(e record.Entry) bool { return e.Tags["tag"] == "unlock_observation" })
		},
		"paused": func(entries []record.Entry) []record.Entry {
			for i, e := range entries {
				if e.Tags["tag"] == "unlock_replay_end" {
					entries[i].Payload = bytes.Replace(e.Payload, []byte(`"complete":true`), []byte(`"complete":false`), 1)
				}
			}
			return entries
		},
	} {
		t.Run(name, func(t *testing.T) {
			broken := in
			broken.record = mutate(slices.Clone(in.record))
			require.NotEqual(t, in.record, broken.record, "the negative control changed retained inputs")
			out, err := checkedKeyedReplayEvidence(broken)
			require.Error(t, err)
			require.Nil(t, out, "do not expose an incomplete projection")
		})
	}
}

func TestKeyedSightMarkerRequiresExactTargetOnlyCoverage(t *testing.T) {
	const act = "unlock:keyed"
	row := record.Entry{Seq: 7, Audience: []encounter.MemberID{"alice"}, Tags: map[string]string{encounter.ActTag: act},
		Payload: []byte(`{"beat":"sighted","observer":"alice","knowledge_changed":true}`)}
	for _, tc := range []struct {
		name                                       string
		via                                        []encounter.MemberID
		covered, target, unsupported, direct, want bool
	}{
		{name: "covered relayed marker", via: []encounter.MemberID{"alice"}, covered: true, target: true, direct: true, want: true},
		{name: "missing coverage", via: []encounter.MemberID{"alice"}, target: true, direct: true},
		{name: "coverage changed", via: []encounter.MemberID{"alice"}, covered: true, direct: true},
		{name: "additional sight effect", via: []encounter.MemberID{"alice"}, covered: true, target: true, unsupported: true, direct: true},
		{name: "wrong provenance", via: []encounter.MemberID{"carol"}, covered: true, target: true, direct: true},
		{name: "missing direct outcome", via: []encounter.MemberID{"alice"}, covered: true, target: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := keyedOpeningInput{act: act, recipient: "bob", story: []storyEntry{{Entry: row, via: tc.via, observer: "alice"}}}
			check := &reviewedKeyedEvidence{markers: map[uint64]*encounter.UnlockReplaySight{}}
			if tc.covered {
				check.markers[row.Seq] = &encounter.UnlockReplaySight{Recipient: "alice", Target: tc.target, Unsupported: tc.unsupported}
			}
			err := verifyCoveredKeyedStory(in, map[uint64]record.Entry{row.Seq: row}, check, 2, tc.direct)
			if tc.want {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestKeyedDeliveriesAcrossRealHallCuts(t *testing.T) {
	for _, sharing := range []encounter.Sharing{encounter.SharingOwn, encounter.SharingView} {
		t.Run(string(sharing), func(t *testing.T) {
			world, caps := keyedHall(t, sharing, false, false, nil)
			act, _ := keyedUnlock(t, world, servantsDoor)
			for _, state := range []*encounter.Encounter{world, keyedReload(t, world, caps)} {
				out, err := readKeyedDeliveries(keyedRead(t, state, act, "alice"), "dungeon")
				require.ErrorContains(t, err, "unsupported direct sight changes")
				require.Nil(t, out)
				out, err = readKeyedDeliveries(keyedRead(t, state, act, "bob"), "dungeon")
				if sharing == encounter.SharingView {
					// Alice’s relayed sight marker also names a newly seen creature.
					require.ErrorContains(t, err, "unsupported effect")
					require.Nil(t, out)
					continue
				}
				require.NoError(t, err)
				require.NotEmpty(t, out)
				require.NotNil(t, out[len(out)-1].Tick)
				var door bool
				for _, delivery := range out {
					require.Nil(t, delivery.Cue, "a direct door look is not an attributed cue")
					if delivery.Look != nil && delivery.Look.Door != nil && delivery.Look.Door.Door.State == "open" {
						door = true
						require.Nil(t, delivery.Perceived)
					}
				}
				require.True(t, door)
				out, err = readKeyedDeliveries(keyedRead(t, state, act, "carol"), "dungeon")
				require.NoError(t, err)
				require.NotEmpty(t, out)
			}
		})
	}
}

func TestKeyedDeliveriesSeparateConcealmentFromInvalidFloorLink(t *testing.T) {
	world, caps := keyedHall(t, encounter.SharingView, true, false, nil)
	act, source := keyedUnlock(t, world, servantsDoor)
	for _, state := range []*encounter.Encounter{world, keyedReload(t, world, caps)} {
		in := keyedRead(t, state, act, "bob")
		bySeq := make(map[uint64]record.Entry)
		for _, row := range in.record {
			bySeq[row.Seq] = row
		}
		checked, err := reviewKeyedRows(in, bySeq, source, "dungeon")
		require.NoError(t, err)
		require.NotEmpty(t, checked.concealed)
		out, err := readKeyedDeliveries(in, "dungeon")
		require.ErrorContains(t, err, "unsupported concealment result")
		require.Nil(t, out)
		for seq := range checked.concealed {
			row := bySeq[seq]
			row.Audience = []encounter.MemberID{"stranger"}
			bySeq[seq] = row
		}
		_, err = reviewKeyedRows(in, bySeq, source, "dungeon")
		require.ErrorContains(t, err, "invalid floor source")
	}
}
