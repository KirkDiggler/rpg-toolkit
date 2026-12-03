// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// loot_held_beat_internal_test.go is A HELD THING TAKEN BY LOOT IS TOLD LIKE A
// HAND-OVER (rpg-project#1516, story #1448): a loot writes, for each prop it
// moves, the `held` beat a hand-over writes (the looter as holder, `from` the
// fallen member), and nothing for a record. Played on the key hall of
// creature_holds_internal_test.go: alice and bob, a guard, two locked doors.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// lootHall opens the key hall with the guard holding props and a record, down,
// and returns what a test needs to loot him.
func lootHall(t *testing.T, record bool, props ...PropID) (*Encounter, Capabilities, *rsStanding) {
	t.Helper()
	in, standing := chInput(t, props...)
	if record {
		in.Field.Intel = []IntelRecord{{ID: "letter", Reveals: RevealTargets{Fact: "letter-read"}}}
		for i := range in.Members {
			if in.Members[i].ID == lwG1 {
				in.Members[i].Holds = []IntelID{"letter"}
			}
		}
	}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc, in.Capabilities, standing
}

// rawBeats is the beats of one kind a member was told, as written, in order.
func rawBeats(t *testing.T, enc *Encounter, who MemberID, kind string) []string {
	t.Helper()
	story, err := enc.Story(&StoryInput{Audience: who})
	require.NoError(t, err)
	var out []string
	for _, entry := range story {
		var beat map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind {
			out = append(out, string(entry.Payload))
		}
	}

	return out
}

func lootGuard(t *testing.T, enc *Encounter) {
	t.Helper()
	_, err := enc.Loot(&LootInput{Member: "alice", Target: lwG1, Range: 5})
	require.NoError(t, err)
}

// TEST 1 and 2: the key the guard held is the looter's, and the beat says so to
// the looter and to a second member who sees it; the looter opens its lock.
func TestALootedKeyIsToldAsAHandOverIsAndOpensItsLock(t *testing.T) {
	enc, _, standing := lootHall(t, false, hkServant)
	standing.down[lwG1] = true

	lootGuard(t, enc)

	want := `{"beat":"held","from":"g1","holder":"alice","prop":"servant-key"}`
	require.Equal(t, []string{want}, rawBeats(t, enc, "alice", BeatHeld), "the looter is told")
	require.Equal(t, []string{want}, rawBeats(t, enc, "bob", BeatHeld), "and so is a second member who sees it")
	got, ok := enc.HeldKeyFor("alice", lkGateA)
	require.True(t, ok, "the scene answers for the looter")
	require.Equal(t, "servant-key", got.Key)
	_, err := enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: true, Applied: CheckApproach{Key: "servant-key"}})
	require.NoError(t, err, "and the looter's Unlock opens it")
}

// TEST 3: a body that held two props writes two beats, in the order they were
// held (the servant key first, though the cellar key sorts before it).
func TestALootOfTwoPropsWritesTwoBeatsInTheOrderTheyWereHeld(t *testing.T) {
	enc, _, standing := lootHall(t, false, hkServant, hkCellar)
	standing.down[lwG1] = true

	lootGuard(t, enc)

	require.Equal(t, []string{
		`{"beat":"held","from":"g1","holder":"alice","prop":"servant-key"}`,
		`{"beat":"held","from":"g1","holder":"alice","prop":"cellar-key"}`,
	}, rawBeats(t, enc, "bob", BeatHeld))
}

// TEST 4: a body that held no prop writes no `held` beat, beside the loot's own
// beat, which it does write.
func TestALootOfABodyWithNoPropWritesNoHeldBeat(t *testing.T) {
	enc, _, standing := lootHall(t, false)
	standing.down[lwG1] = true

	lootGuard(t, enc)

	require.Len(t, rawBeats(t, enc, "bob", BeatLooted), 1, "the loot is told")
	require.Empty(t, rawBeats(t, enc, "bob", BeatHeld), "and no held beat is written")
}

// TEST 5: a body that held a record and no prop: the record moves as today and
// no `held` beat is written.
func TestALootOfARecordWritesNoHeldBeat(t *testing.T) {
	enc, _, standing := lootHall(t, true)
	standing.down[lwG1] = true

	lootGuard(t, enc)

	require.True(t, enc.holdings.holdsRecord("alice", "letter"), "the looter holds the record now")
	require.Len(t, rawBeats(t, enc, "bob", BeatLooted), 1)
	require.Empty(t, rawBeats(t, enc, "bob", BeatHeld), "a record is not a thing in hands: no held beat")
}

// TEST 6: a save and a load between the fall and the loot: the beat is written
// once.
func TestALootedKeyIsToldOnceAcrossASaveAndLoad(t *testing.T) {
	enc, caps, standing := lootHall(t, false, hkServant)
	standing.down[lwG1] = true
	enc = reload(t, enc, caps)

	lootGuard(t, enc)

	require.Len(t, rawBeats(t, enc, "bob", BeatHeld), 1, "once")
	enc = reload(t, enc, caps)
	require.Len(t, rawBeats(t, enc, "bob", BeatHeld), 1, "and still once after another")
}
