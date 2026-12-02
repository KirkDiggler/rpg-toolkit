// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// lock_worked_internal_test.go is A LOCK BEING WORKED IS NOT OFFERED AGAIN
// (rpg-project#989, #1441): while one member's roll on an Unlock waits, the
// lock is being worked, and no other member is offered it or may try it. The
// record is the roll window's, read and nothing stored beside it.
//
// THE HALL is the posted hall with two locked edge doors, a gate beside alice
// and bob and a second gate beside them both, and a guard with the claim of
// line_weighed_internal_test.go for the tests that set a line against a lock.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	lkGateA = DoorID("gate-a")
	lkGateB = DoorID("gate-b")
)

func lkHall(t *testing.T) lwRoom {
	t.Helper()
	locked := func(id DoorID, row float64) DoorInput {
		return DoorInput{ID: id, State: DoorIsLocked(heldLock), Edges: []DoorEdge{{
			From: HexCellAt(HexesArePointyTop(), 3, int(row)), To: HexCellAt(HexesArePointyTop(), 4, int(row)),
		}}}
	}
	in := postedSetup(everyoneSeesTheWholeMap{}, lwGuard(t, lwG1, 2, 2), MemberInput{ID: "bob", Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
	in.Members[0].Position = spatial.Position{X: 3, Y: 2}
	in.Field.Doors = []DoorInput{locked(lkGateA, 2), locked(lkGateB, 1)}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return lwRoom{enc: enc, caps: in.Capabilities}
}

// lkWindow has a member's Unlock of a door wait on its roll.
func lkWindow(enc *Encounter, who MemberID, door DoorID) (*RollWindowOutput, error) {
	return enc.RecordRollWindow(&RollWindowInput{
		Audience: who, Offer: rsInspiration, Roll: 8, Total: 8, For: &RollFor{Door: door},
	})
}

func lkOpen(t *testing.T, enc *Encounter, who MemberID, door DoorID) uint64 {
	t.Helper()
	out, err := lkWindow(enc, who, door)
	require.NoError(t, err)

	return out.Seq
}

func lkUnlock(enc *Encounter, who MemberID, door DoorID, window uint64, beaten bool) (*UnlockOutput, error) {
	return enc.Unlock(&UnlockInput{
		Door: door, Actor: who, Beaten: beaten, Total: 8, Applied: heldLock.Approaches[0], RollWindow: window,
	})
}

func lkWorked(t *testing.T, enc *Encounter, who MemberID, door DoorID) (MemberID, bool) {
	t.Helper()
	by, worked, err := enc.LockWorkedBy(who, door)
	require.NoError(t, err)

	return by, worked
}

// TEST 1: another member is not offered the lock, and is still offered the
// door's other verbs and the other door.
func TestALockBeingWorkedIsNotOfferedToAnotherMember(t *testing.T) {
	room := lkHall(t)
	_, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.False(t, worked, "precondition: nobody is working it yet")
	lkOpen(t, room.enc, "alice", lkGateA)

	by, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.True(t, worked)
	require.Equal(t, MemberID("alice"), by)
	_, worked = lkWorked(t, room.enc, "alice", lkGateA)
	require.False(t, worked, "the asked member's own lock is the session's to hold")
	_, worked = lkWorked(t, room.enc, "bob", lkGateB)
	require.False(t, worked, "another door is untouched")
	doors, err := room.enc.DoorsFor("bob")
	require.NoError(t, err)
	require.Len(t, doors, 2, "the door is still shown to him")
	held, _, err := room.enc.DoorHeldFor("bob", lkGateA)
	require.NoError(t, err)
	require.False(t, held, "and no post holds it: only the Unlock is held")
}

// TEST 2: attempting it anyway is refused with the new error; nothing is
// written; no second record.
func TestUnlockingALockBeingWorkedIsRefused(t *testing.T) {
	room := lkHall(t)
	lkOpen(t, room.enc, "alice", lkGateA)
	before, err := room.enc.NextStorySeq()
	require.NoError(t, err)

	_, err = lkUnlock(room.enc, "bob", lkGateA, 0, true)
	require.ErrorIs(t, err, ErrLockWorked, "Unlock")
	require.Contains(t, err.Error(), "alice is at it", "the sentence says who")
	_, err = lkWindow(room.enc, "bob", lkGateA)
	require.ErrorIs(t, err, ErrLockWorked, "a second window on it")

	after, err := room.enc.NextStorySeq()
	require.NoError(t, err)
	require.Equal(t, before, after, "nothing was written")
	require.Len(t, rsSaved(t, room.enc), 1, "no second record")
	require.Equal(t, DoorLocked, room.enc.doorsByID[lkGateA].state.Kind())
}

// TEST 3: the roll lands as a failure: still locked, offered again; as a
// success: open as today.
func TestAMissedUnlockLeavesTheLockOfferedAgain(t *testing.T) {
	room := lkHall(t)
	window := lkOpen(t, room.enc, "alice", lkGateA)
	_, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.True(t, worked, "precondition: held while it waits")

	_, err := lkUnlock(room.enc, "alice", lkGateA, window, false)
	require.NoError(t, err)
	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window, End: RollWindowDeclined})
	require.NoError(t, err)

	require.Equal(t, DoorLocked, room.enc.doorsByID[lkGateA].state.Kind())
	_, worked = lkWorked(t, room.enc, "bob", lkGateA)
	require.False(t, worked)
	_, err = lkUnlock(room.enc, "bob", lkGateA, 0, false)
	require.NoError(t, err, "he may try it now")
}

func TestAWonUnlockOpensTheDoorAsToday(t *testing.T) {
	room := lkHall(t)
	window := lkOpen(t, room.enc, "alice", lkGateA)
	_, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.True(t, worked, "precondition: held while it waits")

	_, err := lkUnlock(room.enc, "alice", lkGateA, window, true)
	require.NoError(t, err)
	_, err = room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window, End: RollWindowTaken})
	require.NoError(t, err)

	require.Equal(t, DoorOpen, room.enc.doorsByID[lkGateA].state.Kind())
	_, worked = lkWorked(t, room.enc, "bob", lkGateA)
	require.False(t, worked)
}

// TEST 4: the question closes with no verdict, and separately the asked member
// leaves: the lock is offered again.
func TestAWithdrawnUnlockOffersTheLockAgain(t *testing.T) {
	room := lkHall(t)
	window := lkOpen(t, room.enc, "alice", lkGateA)
	_, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.True(t, worked, "precondition: held")

	_, err := room.enc.CloseRollWindow(&RollWindowClosedInput{Window: window, End: RollWindowWithdrawn, Reason: "the door was held"})
	require.NoError(t, err)

	_, worked = lkWorked(t, room.enc, "bob", lkGateA)
	require.False(t, worked)
}

func TestTheAskedMemberLeavingOffersTheLockAgain(t *testing.T) {
	room := lkHall(t)
	lkOpen(t, room.enc, "alice", lkGateA)
	_, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.True(t, worked, "precondition: held")

	rsExit(t, room.enc, "alice")

	_, worked = lkWorked(t, room.enc, "bob", lkGateA)
	require.False(t, worked)
}

// TEST 5: a save and a load mid-question: still held.
func TestAWorkedLockIsStillHeldAfterASaveAndLoad(t *testing.T) {
	room := lkHall(t)
	lkOpen(t, room.enc, "alice", lkGateA)

	loaded := reload(t, room.enc, room.caps)

	_, worked := lkWorked(t, loaded, "bob", lkGateA)
	require.True(t, worked)
	_, err := lkUnlock(loaded, "bob", lkGateA, 0, true)
	require.ErrorIs(t, err, ErrLockWorked)
}

// TEST 6: a waiting line does not hold a lock, and a waiting lock does not
// hold a line.
func TestAWaitingLineDoesNotHoldALock(t *testing.T) {
	room := lkHall(t)
	lwWindow(t, room.enc)
	require.ErrorIs(t, lwSay(room.enc, "bob", lwG1, lwClaim), ErrLineWeighed, "precondition: the line is held")
	lkOpen(t, room.enc, "alice", lkGateB)
	_, worked := lkWorked(t, room.enc, "bob", lkGateB)
	require.True(t, worked, "precondition: a lock window is the one that holds a lock")

	_, worked = lkWorked(t, room.enc, "bob", lkGateA)
	require.False(t, worked, "the line holds no lock")
	_, err := lkUnlock(room.enc, "bob", lkGateA, 0, false)
	require.NoError(t, err)
}

func TestAWaitingLockDoesNotHoldALine(t *testing.T) {
	room := lkHall(t)
	lkOpen(t, room.enc, "alice", lkGateA)
	_, worked := lkWorked(t, room.enc, "bob", lkGateA)
	require.True(t, worked, "precondition: the lock is held")

	require.Contains(t, lwOffered(t, room.enc, "bob", lwG1), lwClaim)
	require.NoError(t, lwSay(room.enc, "bob", lwG1, lwClaim))
	_ = context.Background()
}
