// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// lock_needs_internal_test.go is A LOCK'S ROLLED WAY CAN NEED A THING CARRIED
// (rpg-project#1812, story #1531): a rolled way names a holdable prop the one
// rolling must hold to try it, and the encounter says which ways a member may
// try now and which are shut to them for want of a thing. Played on
// lock_key_internal_test.go's hall, where servant-key lies beside alice.

import (
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	needsPickWay  = CheckApproach{Ability: "dex", DC: 13, Needs: "servant-key"}
	needsForceWay = CheckApproach{Ability: "str", DC: 18}
)

// needsHall is the key hall with the servant-key given words.
func needsHall(t *testing.T, lock Lock) *Encounter {
	t.Helper()
	in := keyHallInput(t, lock)
	in.Field.PropPresentations = append(in.Field.PropPresentations, PropPresentation{
		ID: "servant-key", Ref: "dnd5e:props:test:servant-key", HeightScale: 1, Label: "Lockpicks",
	})
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

// Test 1: who may try which way. The positive stands first.
func TestALockWaysAreOpenToThoseWhoCarryWhatTheyNeed(t *testing.T) {
	enc := needsHall(t, Lock{Approaches: []CheckApproach{needsPickWay, needsForceWay}})
	keyHold(t, enc, "alice", "servant-key")

	got, ok := enc.LockWaysFor("alice", lkGateA)
	require.True(t, ok)
	require.Equal(t, []CheckApproach{needsPickWay, needsForceWay}, got.Open, "the holder may try both, in the order written")
	require.Empty(t, got.Missing)

	got, ok = enc.LockWaysFor("bob", lkGateA)
	require.True(t, ok)
	require.Equal(t, []CheckApproach{needsForceWay}, got.Open, "bob holds nothing: the way that needs nothing")
	require.Equal(t, []HeldKey{{Key: "servant-key", Label: "Lockpicks"}}, got.Missing, "and the thing that would open the other")
}

func TestALockOfOnlyAWayThatNeedsAThingIsShutToThoseWhoLackIt(t *testing.T) {
	enc := needsHall(t, Lock{Approaches: []CheckApproach{needsPickWay}})

	got, ok := enc.LockWaysFor("bob", lkGateA)

	require.True(t, ok)
	require.Empty(t, got.Open)
	require.Len(t, got.Missing, 1)
}

func TestLockWaysNameEachMissingThingOnceAndLeaveKeyWaysOut(t *testing.T) {
	second := CheckApproach{Ability: "int", DC: 15, Needs: "servant-key"}
	enc := needsHall(t, Lock{Approaches: []CheckApproach{needsPickWay, keyWay, second}})

	got, ok := enc.LockWaysFor("bob", lkGateA)

	require.True(t, ok)
	require.Empty(t, got.Open, "a key way is in neither list")
	require.Len(t, got.Missing, 1, "one per distinct prop")
	_, ok = enc.LockWaysFor("bob", "no-such-door")
	require.False(t, ok)
}

func TestLockWaysAreAnsweredForALockedDoorOnly(t *testing.T) {
	enc := needsHall(t, Lock{Approaches: []CheckApproach{needsPickWay, needsForceWay}})
	_, ok := enc.LockWaysFor("alice", lkGateA)
	require.True(t, ok, "precondition: a locked door answers")
	_, err := enc.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: true, Total: 20, Applied: needsForceWay})
	require.NoError(t, err)

	_, ok = enc.LockWaysFor("alice", lkGateA)

	require.False(t, ok, "an open door has no lock to face")
}

// Test 2: what a needing way may not be.
func TestAWayThatNeedsAThingIsRefusedWhereItCannotBeHeld(t *testing.T) {
	both := CheckApproach{Needs: "servant-key", Key: "servant-key"}
	err := validateCheck("gate", "lists no way", []CheckApproach{both})
	require.ErrorIs(t, err, ErrBadDoor)
	require.Contains(t, err.Error(), `door "gate" lists the key "servant-key" with a thing needed: a key way is the thing held, and needs nothing more`)

	err = validateConcealmentCheck("hidden-door", "lists no way", []CheckApproach{needsPickWay})
	require.ErrorIs(t, err, ErrBadConcealment)
	require.Contains(t, err.Error(), `concealment "hidden-door" lists a way that needs a thing: a thing needed is a way through a door's lock only`)

	err = validateOptions([]Option{{
		ID: "plead", Say: "Please.", Check: []CheckApproach{needsPickWay}, Success: []Answer{{Weight: 1, Say: "Hm."}},
	}})
	require.Error(t, err)
	require.Contains(t, err.Error(), `option "plead" lists a way that needs a thing: a thing needed is a way through a door's lock only`)

	require.NoError(t, validateCheck("gate", "lists no way", []CheckApproach{needsPickWay}), "a lock takes it")
}
