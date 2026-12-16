// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// lock_key_internal_test.go pins A LOCK OPENS TO A KEY (rpg-project#1476,
// story #1448): a lock lists a key way beside its checks; told that a member
// opened the door by a listed key, the encounter opens it with no roll; the
// host reads a lock's keys and its checks apart. Each test builds its door in
// code, on the smallest hall that shows it, never the castle.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

var (
	keyWay   = CheckApproach{Key: "servant-key"}
	otherKey = CheckApproach{Key: "cellar-key"}
	pickWay  = CheckApproach{Ability: "dex", Tool: "dnd5e:tools:thieves-tools", DC: 13}
	// keyAndPick is the lock with a check and a key.
	keyAndPick = Lock{Approaches: []CheckApproach{pickWay, keyWay}}
	// keyOnly is the lock that cannot be picked or forced.
	keyOnly = Lock{Approaches: []CheckApproach{keyWay}}
)

// keyHallInput is lock_worked_internal_test.go's hall (a posted hall with two
// locked edge doors, a gate beside alice and bob) with gate-a locked with lock.
func keyHallInput(t *testing.T, lock Lock) *SetupInput {
	t.Helper()
	locked := func(id DoorID, row float64, l Lock) DoorInput {
		return DoorInput{ID: id, State: DoorIsLocked(l), Edges: []DoorEdge{{
			From: HexCellAt(HexesArePointyTop(), 3, int(row)), To: HexCellAt(HexesArePointyTop(), 4, int(row)),
		}}}
	}
	in := postedSetup(everyoneSeesTheWholeMap{}, lwGuard(t, lwG1, 2, 2), MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
	in.Members[0].Position = spatial.Position{X: 3, Y: 2}
	in.Field.Doors = []DoorInput{locked(lkGateA, 2, lock), locked(lkGateB, 1, heldLock)}
	// A KEY IS A HOLDABLE PROP (rpg-project#1492): the keys the locks name lie on
	// the floor beside the party, one beside alice and one beside bob.
	no := false
	for id, at := range map[PropID]spatial.Position{"servant-key": {X: 2, Y: 3}, "cellar-key": {X: 4, Y: 3}} {
		in.Field.Props = append(in.Field.Props, PropInput{
			ID: id, Ref: "dnd5e:props:test:" + string(id), At: at, Holdable: true, BlocksMovement: &no, BlocksLineOfSight: &no,
		})
	}

	return in
}

// keyHold has a member pick the key up through the door a hand has.
func keyHold(t *testing.T, enc *Encounter, who MemberID, key PropID) {
	t.Helper()
	_, err := enc.Hold(&HoldInput{Member: who, Target: key, Range: 3})
	require.NoError(t, err)
}

// keyHall is that hall, built.
func keyHall(t *testing.T, lock Lock) lwRoom {
	t.Helper()
	in := keyHallInput(t, lock)
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return lwRoom{enc: enc, caps: in.Capabilities}
}

func keyUnlock(enc *Encounter, applied CheckApproach, beaten bool) (*UnlockOutput, error) {
	return enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: beaten, Applied: applied})
}

// Test 1: a lock with a check and a key says each apart.
func TestALockWithACheckAndAKeyReadsEachApart(t *testing.T) {
	keys := keyAndPick.Keys()
	require.Len(t, keys, 1)
	require.Equal(t, []string{"servant-key"}, keys)
	checks := keyAndPick.Checks()
	require.Len(t, checks, 1)
	require.Equal(t, pickWay, checks[0])
	require.Nil(t, Lock{Approaches: []CheckApproach{pickWay}}.Keys(), "a lock with no key way has none")

	keys[0] = "changed"
	checks[0].DC = 99
	require.Equal(t, []string{"servant-key"}, keyAndPick.Keys(), "Keys is a copy")
	require.Equal(t, 13, keyAndPick.Checks()[0].DC, "Checks is a copy")
}

// Test 2: the key opens the door, with no roll, and whoever sees it is told.
func TestAKeyOpensTheDoorAndTheBeatSaysSo(t *testing.T) {
	room := keyHall(t, keyAndPick)
	keyHold(t, room.enc, "alice", "servant-key")

	out, err := keyUnlock(room.enc, keyWay, true)

	require.NoError(t, err)
	require.True(t, out.Beaten)
	require.Equal(t, DoorOpen, room.enc.doorsByID[lkGateA].state.Kind())
	require.Equal(t, keyWay, out.Applied)
	var opened []map[string]any
	for _, beat := range beatsTagged(t, room.enc, BeatDoor) {
		if beat["door"] == string(lkGateA) {
			opened = append(opened, beat)
		}
	}
	require.Len(t, opened, 1, "alice sees the door open")
	applied, _ := opened[0]["applied"].(map[string]any)
	require.Equal(t, "servant-key", applied["key"], "the beat says the way applied was the key")
	require.Equal(t, true, opened[0]["beaten"])
	require.Equal(t, float64(0), opened[0]["dc"])
}

// Test 3: what a key way refuses.
func TestAKeyWayIsRefusedWhereNothingWasUsed(t *testing.T) {
	for name, tc := range map[string]struct {
		applied CheckApproach
		beaten  bool
		total   int
		calc    *RollCalculation
		message string
	}{
		"a key the lock does not list": {otherKey, true, 0, nil, "the applied route (DC 0) is not one the lock lists"},
		"a key that did not open":      {keyWay, false, 0, nil, "a key opens or it is not used: say it opened, or do not apply it"},
		"a key with a total":           {keyWay, true, 17, nil, "nothing was rolled for a key: it carries no total"},
		"a key with a calculation":     {keyWay, true, 0, &RollCalculation{}, "nothing was rolled for a key: it carries no calculation"},
	} {
		t.Run(name, func(t *testing.T) {
			room := keyHall(t, keyAndPick)
			before, err := room.enc.NextStorySeq()
			require.NoError(t, err)

			_, err = room.enc.Unlock(&UnlockInput{
				Door: lkGateA, Actor: "alice", Beaten: tc.beaten, Total: tc.total, Calculation: tc.calc, Applied: tc.applied,
			})

			require.ErrorIs(t, err, ErrBadDoor)
			require.Contains(t, err.Error(), tc.message)
			after, err := room.enc.NextStorySeq()
			require.NoError(t, err)
			require.Equal(t, before, after, "nothing was written")
			require.Equal(t, DoorLocked, room.enc.doorsByID[lkGateA].state.Kind(), "the door stays locked")
		})
	}
}

// Test 4: a key-only lock opens to its key and lists no check.
func TestAKeyOnlyLockOpensToItsKeyAndLetsNoCheckThrough(t *testing.T) {
	room := keyHall(t, keyOnly)
	keyHold(t, room.enc, "alice", "servant-key")
	_, err := keyUnlock(room.enc, pickWay, true)
	require.ErrorIs(t, err, ErrBadDoor, "the lock lists no check")
	require.Contains(t, err.Error(), "is not one the lock lists")
	require.Equal(t, DoorLocked, room.enc.doorsByID[lkGateA].state.Kind())

	_, err = keyUnlock(room.enc, keyWay, true)

	require.NoError(t, err)
	require.Equal(t, DoorOpen, room.enc.doorsByID[lkGateA].state.Kind())
}

// Test 5: a lock being worked by another member's waiting roll refuses the
// key too; a post holding the door answers Refused and the door stays locked.
func TestAKeyDoesNotGetPastALockBeingWorkedOrADoorHeld(t *testing.T) {
	t.Run("a lock being worked", func(t *testing.T) {
		room := keyHall(t, keyAndPick)
		lkOpen(t, room.enc, "bob", lkGateA)

		_, err := keyUnlock(room.enc, keyWay, true)

		require.ErrorIs(t, err, ErrLockWorked)
		require.Equal(t, DoorLocked, room.enc.doorsByID[lkGateA].state.Kind())
	})
	t.Run("a door a post holds", func(t *testing.T) {
		// The post's hall with the key lying beside alice (a key is a holdable prop).
		guard := holder(t, postedGuard, holdSouthWest, holdLeaf, holdSouthWest)
		in := holdSetup(everyoneSeesTheWholeMap{}, holdLeafDoor(DoorIsLocked(keyAndPick)), holdSouthEast, guard)
		no := false
		in.Field.Props = []PropInput{{
			ID: "servant-key", Ref: "dnd5e:props:test:servant-key", At: spatial.Position{X: 5, Y: 1},
			Holdable: true, BlocksMovement: &no, BlocksLineOfSight: &no,
		}}
		enc, err := NewEncounter(in)
		require.NoError(t, err)
		keyHold(t, enc, "alice", "servant-key")

		out, err := enc.Unlock(&UnlockInput{Door: holdLeaf, Actor: "alice", Beaten: true, Applied: keyWay})

		refused, err := unlockRefusal(out, err)
		requireDoorHeld(t, refused, err, "Gate guard bars the door")
		require.Equal(t, DoorLocked, enc.doorsByID[holdLeaf].state.Kind())
	})
}

// A key way landed in a roll window is a verdict like any other: the window
// does not know the way when it is recorded (rollscene.go), so nothing is
// refused there; a host does not pass a window for a key.
func TestARollWindowDoesNotKnowTheWayWhenItIsRecorded(t *testing.T) {
	room := keyHall(t, keyAndPick)
	keyHold(t, room.enc, "alice", "servant-key")
	window := lkOpen(t, room.enc, "alice", lkGateA)

	out, err := room.enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: true, Applied: keyWay, RollWindow: window})

	require.NoError(t, err)
	require.Equal(t, DoorOpen, room.enc.doorsByID[lkGateA].state.Kind())
	require.Equal(t, keyWay, out.Applied)
}

// Test 6: a locked door with a key way comes back with it; a lock with none
// saves with no `key` in its JSON.
func TestAKeyWaySurvivesASaveAndLoad(t *testing.T) {
	room := keyHall(t, keyAndPick)
	keyHold(t, room.enc, "alice", "servant-key")

	blob, err := json.Marshal(room.enc.ToData())
	require.NoError(t, err)
	doors, err := json.Marshal(room.enc.ToData().Doors)
	require.NoError(t, err)
	require.Contains(t, string(doors), `"key":"servant-key"`)
	var data EncounterData
	require.NoError(t, json.Unmarshal(blob, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: room.caps})
	require.NoError(t, err)

	lock, locked := loaded.doorsByID[lkGateA].state.Lock()
	require.True(t, locked)
	require.Equal(t, keyAndPick.Approaches, lock.Approaches)
	_, err = loaded.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: true, Applied: keyWay})
	require.NoError(t, err, "and the loaded door opens to its key")
}

func TestALockWithNoKeyWaySavesWithNoKeyInItsJSON(t *testing.T) {
	room := lkHall(t)

	doors, err := json.Marshal(room.enc.ToData().Doors)

	require.NoError(t, err)
	require.Contains(t, string(doors), `"approaches"`, "the locked doors are saved")
	require.NotContains(t, string(doors), `"key"`)
}

// A key way is only a lock's: validated at construction, each refusal in its
// own sentence.
func TestAKeyWayIsOnlyWellFormedOnALock(t *testing.T) {
	for name, tc := range map[string]struct {
		way     CheckApproach
		message string
	}{
		"a key with an ability": {CheckApproach{Key: "k", Ability: "dex"}, "a key way names no ability, tool or DC"},
		"a key with a tool":     {CheckApproach{Key: "k", Tool: "dnd5e:tools:thieves-tools"}, "a key way names no ability, tool or DC"},
		"a key with a DC":       {CheckApproach{Key: "k", DC: 10}, "a key way names no ability, tool or DC"},
	} {
		t.Run(name, func(t *testing.T) {
			in := keyHallInput(t, Lock{Approaches: []CheckApproach{tc.way}})

			_, err := NewEncounter(in)

			require.ErrorIs(t, err, ErrBadDoor)
			require.Contains(t, err.Error(), tc.message)
		})
	}
	t.Run("the same key twice", func(t *testing.T) {
		in := keyHallInput(t, Lock{Approaches: []CheckApproach{keyWay, pickWay, keyWay}})

		_, err := NewEncounter(in)

		require.ErrorIs(t, err, ErrBadDoor)
		require.Contains(t, err.Error(), `lists the key "servant-key" twice`)
	})
}

// A key way is a way through a door's lock, and nothing else's: a line's check
// and a concealment's checks refuse one, even one that also names a roll.
func TestAKeyWayIsRefusedOnALinesCheckAndAConcealment(t *testing.T) {
	both := CheckApproach{Key: "servant-key", Ability: "dex", DC: 10}

	err := validateOptions([]Option{{
		ID: "plead", Say: "Please.", Check: []CheckApproach{both}, Success: []Answer{{Weight: 1, Say: "Hm."}},
	}})
	require.Error(t, err)
	require.Contains(t, err.Error(), `option "plead" lists a key way: a key is a way through a door's lock only`)

	err = validateConcealmentCheck("hidden-door", "lists no way", []CheckApproach{both})
	require.ErrorIs(t, err, ErrBadConcealment)
	require.Contains(t, err.Error(), `concealment "hidden-door" lists a key way: a key is a way through a door's lock only`)
}
