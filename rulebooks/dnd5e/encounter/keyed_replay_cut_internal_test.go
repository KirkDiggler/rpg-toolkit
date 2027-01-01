// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// A complete atlas cannot be obtained from cells_revealed's partial regions.
// The keyed cut has to retain the observer's permitted atlas (including Start)
// at the actual reveal, not ask the world after the fact.
func TestKeyedReplayCutRetainsCompleteAuthorizedAtlasAtFloor(t *testing.T) {
	in := unlockViewHall(t, SharingOwn)
	in.Members = []MemberInput{in.Members[0], {ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 2}}}
	in.Field.Regions = []RegionInput{rectRegion("near", 2, 2, 2, 2), rectRegion("far", 4, 2, 5, 1)}
	in.Field.Start = &FieldStart{At: spatial.Position{X: 3, Y: 2}, Facing: "n"}
	e, err := NewEncounter(in)
	require.NoError(t, err)
	keyHold(t, e, "alice", hkServant)
	before, err := e.AtlasFor("bob")
	require.NoError(t, err)
	act, err := e.OpenAct(&OpenActInput{Verb: "unlock"})
	require.NoError(t, err)
	opened, err := keyUnlock(e, keyWay, true)
	require.NoError(t, err)
	require.NoError(t, e.CloseAct())
	after, err := e.AtlasFor("bob")
	require.NoError(t, err)
	require.NotNil(t, after.Start)
	require.Greater(t, len(after.Cells), len(before.Cells), "Bob's own floor changed in the actual opening")

	// Read back the saved Record, not any detached producer result.
	blob, err := json.Marshal(e.ToData())
	require.NoError(t, err)
	var saved EncounterData
	require.NoError(t, json.Unmarshal(blob, &saved))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: saved, Capabilities: in.Capabilities})
	require.NoError(t, err)
	read, err := loaded.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var cuts int
	for _, entry := range read.Entries {
		if entry.Tags["tag"] != "unlock_replay_cut" {
			continue
		}
		cut, err := ReadUnlockReplayCut(entry)
		require.NoError(t, err)
		if cut.Recipient != "bob" || cut.FloorSeq == 0 {
			continue
		}
		cuts++
		require.Empty(t, entry.Audience, "projection input is not a new Story audience")
		require.Equal(t, act.Act, entry.Tags[ActTag])
		require.Equal(t, opened.Seq, cut.SourceSeq)
		require.Greater(t, cut.FloorSeq, opened.Seq)
		require.Greater(t, entry.Seq, cut.FloorSeq)
		idx := slices.IndexFunc(read.Entries, func(row record.Entry) bool { return row.Seq == cut.FloorSeq })
		require.NotEqual(t, -1, idx)
		require.Equal(t, []MemberID{"bob"}, read.Entries[idx].Audience)
		require.Contains(t, string(read.Entries[idx].Payload), `"beat":"cells_revealed"`)
		require.Equal(t, OrientationPointyTop, cut.Atlas.Orientation.Kind())
		require.Equal(t, after, cut.Atlas)
		invalid := entry
		invalid.Payload = []byte(strings.Replace(string(entry.Payload), `"Orientation":"pointy"`, `"Orientation":"unrecognized"`, 1))
		_, err = ReadUnlockReplayCut(invalid)
		require.ErrorIs(t, err, ErrInvalidData)
		require.NotContains(t, string(entry.Payload), string(hkServant), "no key can be inferred from fixed geometry")
	}
	require.Equal(t, 1, cuts, "retain the matching complete atlas at Bob's direct floor cut")

	// An apparently complete prefix cannot certify itself. The same action's
	// closure must positively enumerate its private evidence, including the
	// original observations, and occur after the final retained result.
	var listed, observed []uint64
	for _, row := range read.Entries {
		if row.Tags[ActTag] != act.Act {
			continue
		}
		switch row.Tags["tag"] {
		case "unlock_observation", "unlock_replay_cut", "unlock_replay_sight":
			observed = append(observed, row.Seq)
		case "unlock_replay_end":
			require.Nil(t, listed, "one closure per action")
			require.Empty(t, row.Audience)
			var end struct {
				SourceSeq uint64   `json:"source_seq"`
				Complete  bool     `json:"complete"`
				Evidence  []uint64 `json:"evidence"`
			}
			require.NoError(t, json.Unmarshal(row.Payload, &end))
			require.True(t, end.Complete)
			require.Equal(t, opened.Seq, end.SourceSeq)
			require.NotEmpty(t, end.Evidence)
			require.Greater(t, row.Seq, end.Evidence[len(end.Evidence)-1])
			listed = end.Evidence
		}
	}
	require.Equal(t, observed, listed, "a missing observation, atlas or sight coverage never looks like a valid shorter cut")
}

func TestKeyedReplaySightDistinguishesSkippedSweepFromUnsupportedWake(t *testing.T) {
	e := hkOpen(t, keyAndPick).enc
	keyHold(t, e, "alice", hkServant)
	e.everyoneLooks = true // exercise the skipped floor sweep in a real paid look

	opened, err := keyUnlock(e, keyWay, true)
	require.NoError(t, err)
	read, err := e.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var sawWake bool
	for _, entry := range read.Entries {
		if entry.Tags["tag"] != "unlock_replay_sight" {
			continue
		}
		var cut struct {
			Recipient   MemberID `json:"recipient"`
			SourceSeq   uint64   `json:"source_seq"`
			Phase       string   `json:"phase"`
			Swept       *bool    `json:"swept"`
			Unsupported *bool    `json:"unsupported"`
		}
		require.NoError(t, json.Unmarshal(entry.Payload, &cut))
		if cut.Recipient != "bob" || cut.Phase != "wake" {
			continue
		}
		sawWake = true
		require.Equal(t, opened.Seq, cut.SourceSeq)
		require.Empty(t, entry.Audience)
		require.NotNil(t, cut.Swept)
		require.False(t, *cut.Swept, "no visibility replacement when the floor sweep did not run")
		require.NotNil(t, cut.Unsupported)
		require.True(t, *cut.Unsupported, "confirming the otherwise unchanged creature sightings at the new tick needs results beyond the target-door receipt")
	}
	require.True(t, sawWake, "a skipped sweep is an affirmative observation, not missing evidence")
}

type keyedPauseAnnouncer struct{ paused bool }

func (a *keyedPauseAnnouncer) Announce(_ context.Context, _ *Encounter, crossed []Boundary) error {
	for _, b := range crossed {
		if b.Kind == WorldRoundPassed && !a.paused {
			a.paused = true
			return fmt.Errorf("test boundary: %w", ErrAnnouncePaused)
		}
	}
	return nil
}

func TestKeyedReplayPausedWakeDoesNotCertifyClosure(t *testing.T) {
	in := unlockViewHall(t, SharingOwn)
	in.Announcer = &keyedPauseAnnouncer{}
	e, err := NewEncounter(in)
	require.NoError(t, err)
	keyHold(t, e, "alice", hkServant)
	opened, err := keyUnlock(e, keyWay, true)
	require.NoError(t, err)
	require.True(t, e.Paused())
	read, err := e.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	idx := slices.IndexFunc(read.Entries, func(row record.Entry) bool { return row.Tags["tag"] == UnlockReplayEndTag })
	require.NotEqual(t, -1, idx)
	end, err := ReadUnlockReplayEnd(read.Entries[idx])
	require.NoError(t, err)
	require.Equal(t, opened.Seq, end.SourceSeq)
	require.False(t, end.Complete)
}

func TestKeyedReplayNewCreatureIsNotCoveredByTargetDoor(t *testing.T) {
	in := unlockViewHall(t, SharingOwn)
	in.Members = []MemberInput{in.Members[0],
		{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		{ID: "goblin", Kind: KindMonster, Position: spatial.Position{X: 5, Y: 2}}}
	e, err := NewEncounter(in)
	require.NoError(t, err)
	keyHold(t, e, "alice", hkServant)
	opened, err := keyUnlock(e, keyWay, true)
	require.NoError(t, err)
	read, err := e.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	for _, row := range read.Entries {
		if row.Tags["tag"] != UnlockReplaySightTag {
			continue
		}
		cut, err := ReadUnlockReplaySight(row)
		require.NoError(t, err)
		if cut.Recipient != "bob" || cut.Phase != "opening" {
			continue
		}
		require.Equal(t, opened.Seq, cut.SourceSeq)
		require.True(t, cut.Swept)
		require.True(t, cut.Target)
		require.True(t, cut.Unsupported)
		idx := slices.IndexFunc(read.Entries, func(row record.Entry) bool { return row.Seq == cut.MarkerSeq })
		require.NotEqual(t, -1, idx)
		require.Contains(t, string(read.Entries[idx].Payload), `"gained":["goblin"]`)
		return
	}
	t.Fatal("no opening coverage for Bob")
}

func TestKeyedReplaySightRefusesUnmappedCorrection(t *testing.T) {
	look := newUnlockLook("gate")
	look.replaySight = make(map[MemberID]UnlockReplaySight)
	look.inspectReplaySight("bob", &perception.Delta{}, true, true, false)
	require.True(t, look.replaySight["bob"].Unsupported)
}
