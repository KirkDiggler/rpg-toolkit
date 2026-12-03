// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// held_key_internal_test.go is A LOCK'S KEY IS A HELD THING, AND THE SCENE
// ANSWERS FOR IT (rpg-project#1492, story #1448): a key way names a holdable
// prop, the encounter's journal says who holds it, and Unlock no longer takes a
// host's word for a key. The hall is lock_key_internal_test.go's: two locked
// edge doors beside alice and bob, a servant-key beside alice and a cellar-key
// beside bob. A member holds a key by a real Hold, never by a written fact.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	hkServant = PropID("servant-key")
	hkCellar  = PropID("cellar-key")
)

// hkRoom is the key hall with its members' standing in the test's hands.
type hkRoom struct {
	enc      *Encounter
	caps     Capabilities
	standing *rsStanding
}

func hkOpen(t *testing.T, lock Lock) hkRoom {
	t.Helper()
	in := keyHallInput(t, lock)
	standing := &rsStanding{down: map[MemberID]bool{}}
	in.Participation = standing
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return hkRoom{enc: enc, caps: in.Capabilities, standing: standing}
}

// hkKeyFor is the key the scene says a member holds for gate-a.
func hkKeyFor(enc *Encounter, who MemberID) (HeldKey, bool) { return enc.HeldKeyFor(who, lkGateA) }

// TEST 3: before anyone picks the key up, the scene answers no key for both;
// after one member's Hold, it answers the key for that member and still none for
// the other. The positive stands beside the absence.
func TestTheSceneAnswersWhichKeyAMemberHolds(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	_, aliceHolds := hkKeyFor(room.enc, "alice")
	_, bobHolds := hkKeyFor(room.enc, "bob")
	require.False(t, aliceHolds || bobHolds, "precondition: nobody holds it yet")

	keyHold(t, room.enc, "alice", hkServant)

	got, ok := hkKeyFor(room.enc, "alice")
	require.True(t, ok, "alice holds it")
	require.Equal(t, "servant-key", got.Key)
	_, ok = hkKeyFor(room.enc, "bob")
	require.False(t, ok, "and bob, who does not, is answered none")
	_, ok = room.enc.HeldKeyFor("alice", lkGateB)
	require.False(t, ok, "a door with no key way is answered none, whoever holds what")
}

// TEST 4: the holder's Unlock told the key opens the door: open, quiet, no
// roll, and the beat carries `applied.key`.
func TestTheHoldersUnlockToldTheKeyOpensTheDoor(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	keyHold(t, room.enc, "alice", hkServant)

	out, err := keyUnlock(room.enc, keyWay, true)

	require.NoError(t, err)
	require.True(t, out.Beaten)
	require.Equal(t, DoorOpen, room.enc.doorsByID[lkGateA].state.Kind())
	var applied map[string]any
	for _, beat := range beatsTagged(t, room.enc, BeatDoor) {
		if beat["door"] == string(lkGateA) {
			applied, _ = beat["applied"].(map[string]any)
		}
	}
	require.Equal(t, "servant-key", applied["key"])
}

// TEST 5: an Unlock told the key by a member who does NOT hold it is refused in
// a sentence naming the member and the key; the door stays locked and the saved
// encounter is byte-equal before and after. The holder is shown to open it in
// the same test (a refusal beside its positive).
func TestAnUnlockToldAKeyTheMemberDoesNotHoldIsRefused(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	keyHold(t, room.enc, "bob", hkServant)
	before, err := json.Marshal(room.enc.ToData())
	require.NoError(t, err)

	_, err = keyUnlock(room.enc, keyWay, true)

	require.ErrorIs(t, err, ErrBadDoor)
	require.Contains(t, err.Error(), `alice does not hold the key "servant-key"`)
	after, err := json.Marshal(room.enc.ToData())
	require.NoError(t, err)
	require.Equal(t, string(before), string(after), "nothing was written")
	require.Equal(t, DoorLocked, room.enc.doorsByID[lkGateA].state.Kind())

	_, err = room.enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "bob", Beaten: true, Applied: keyWay})
	require.NoError(t, err, "the one who holds it opens it")
}

// TEST 6: the key-only door opens to the holder and the scene answers none for
// the other member.
func TestAKeyOnlyDoorOpensToTheHolderAndNobodyElse(t *testing.T) {
	room := hkOpen(t, keyOnly)
	keyHold(t, room.enc, "alice", hkServant)

	_, ok := hkKeyFor(room.enc, "bob")
	require.False(t, ok, "bob holds nothing")
	_, err := room.enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "bob", Beaten: true, Applied: keyWay})
	require.ErrorIs(t, err, ErrBadDoor)
	_, err = keyUnlock(room.enc, keyWay, true)
	require.NoError(t, err, "alice, who holds it, opens it")
	require.Equal(t, DoorOpen, room.enc.doorsByID[lkGateA].state.Kind())
}

// TEST 7: the key moves: the holder leaves by an exit that ends nothing, the key
// drops where they stood, the other member picks it up and the scene answers
// for them.
func TestAKeyMovesWithItsHolder(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	keyHold(t, room.enc, "alice", hkServant)
	_, ok := hkKeyFor(room.enc, "alice")
	require.True(t, ok, "precondition: alice holds it")

	rsExit(t, room.enc, "alice")
	keyHold(t, room.enc, "bob", hkServant)

	got, ok := hkKeyFor(room.enc, "bob")
	require.True(t, ok, "bob picked up the key alice dropped")
	require.Equal(t, "servant-key", got.Key)
	_, err := room.enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "bob", Beaten: true, Applied: keyWay})
	require.NoError(t, err)
}

// TEST 8: a key taken from a fallen holder by Loot opens the lock for the
// looter.
func TestAKeyLootedFromAFallenHolderOpensTheLock(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	keyHold(t, room.enc, "alice", hkServant)
	_, ok := hkKeyFor(room.enc, "bob")
	require.False(t, ok, "precondition: bob does not hold it")
	room.standing.down["alice"] = true

	_, err := room.enc.Loot(&LootInput{Member: "bob", Target: "alice"})
	require.NoError(t, err)

	_, ok = hkKeyFor(room.enc, "bob")
	require.True(t, ok, "the looter holds it now")
	_, err = room.enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "bob", Beaten: true, Applied: keyWay})
	require.NoError(t, err)
}

// TEST 9: the key is kept: after opening, the member still holds it and the
// scene still answers for the second door that names it.
func TestAKeyIsKeptWhenItOpensADoor(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	keyHold(t, room.enc, "alice", hkServant)
	_, err := keyUnlock(room.enc, keyWay, true)
	require.NoError(t, err)

	require.Contains(t, room.enc.heldPropsOf("alice"), hkServant, "still in hand")
	room.enc.doorsByID[lkGateB].state = DoorIsLocked(keyOnly)
	got, ok := room.enc.HeldKeyFor("alice", lkGateB)
	require.True(t, ok, "and it answers for another door that names it")
	require.Equal(t, "servant-key", got.Key)
}

// TEST 10: save and load between the Hold and the Unlock: the key still opens
// the door.
func TestAHeldKeySurvivesASaveAndLoad(t *testing.T) {
	room := hkOpen(t, keyAndPick)
	keyHold(t, room.enc, "alice", hkServant)

	loaded := reload(t, room.enc, room.caps)

	got, ok := loaded.HeldKeyFor("alice", lkGateA)
	require.True(t, ok)
	require.Equal(t, "servant-key", got.Key)
	_, err := loaded.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: true, Applied: keyWay})
	require.NoError(t, err)
}

// A key way that names no holdable prop of the field is refused when the run is
// built: a word that could never be met.
func TestAKeyWayNamingNoHoldablePropIsRefusedWhenTheRunIsBuilt(t *testing.T) {
	for name, tc := range map[string]struct {
		key     string
		message string
	}{
		"a prop the field does not have": {"no-such-key", `names no prop of this field`},
		"a prop nobody can pick up":      {"scenery", `which nobody can pick up`},
	} {
		t.Run(name, func(t *testing.T) {
			in := keyHallInput(t, Lock{Approaches: []CheckApproach{{Key: tc.key}}})
			no := false
			in.Field.Props = append(in.Field.Props, PropInput{
				ID: "scenery", Ref: "dnd5e:props:test:scenery", At: in.Field.Props[0].At, BlocksMovement: &no, BlocksLineOfSight: &no,
			})
			in.Field.Props[len(in.Field.Props)-1].At.X = 6

			_, err := NewEncounter(in)

			require.ErrorIs(t, err, ErrBadDoor)
			require.Contains(t, err.Error(), tc.message)
		})
	}
}
