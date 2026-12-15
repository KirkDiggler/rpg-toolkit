// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// lock_needs_internal_test.go is A LOCK'S ROLLED WAY CAN NEED A THING CARRIED
// (rpg-project#1812, story #1531): a rolled way names a holdable prop the one
// rolling must hold to try it, and the encounter says which ways a member may
// try now and which are shut to them for want of a thing. Played on
// lock_key_internal_test.go's hall, where servant-key lies beside alice.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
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

// A rolled way's needed thing is a holdable prop of THIS field, or no member
// could ever meet it: a field built directly is refused as one built through
// the site grammar is (the review of rpg-toolkit#3060).
func TestAFieldWhoseLockNeedsAThingNoMemberCanHoldIsRefused(t *testing.T) {
	built := func(lock Lock) error {
		in := keyHallInput(t, lock)
		no := false
		in.Field.Props = append(in.Field.Props, PropInput{
			ID: "crate", Ref: "dnd5e:props:test:crate", At: spatial.Position{X: 2, Y: 2}, BlocksMovement: &no, BlocksLineOfSight: &no,
		})
		_, err := NewEncounter(in)

		return err
	}
	require.NoError(t, built(Lock{Approaches: []CheckApproach{needsPickWay}}), "positive first: a holdable prop is taken")

	err := built(Lock{Approaches: []CheckApproach{{Ability: "dex", DC: 13, Needs: "ghost"}}})
	require.ErrorIs(t, err, ErrBadDoor)
	require.Contains(t, err.Error(), `door "gate-a" needs "ghost", which names no prop of this field: a thing needed is a prop a member holds`)

	err = built(Lock{Approaches: []CheckApproach{{Ability: "dex", DC: 13, Needs: "crate"}}})
	require.ErrorIs(t, err, ErrBadDoor)
	require.Contains(t, err.Error(), `door "gate-a" needs "crate", which nobody can pick up: a thing needed is a prop a member holds`)
}

func TestANeededThingSurvivesASaveAndLoad(t *testing.T) {
	in := keyHallInput(t, Lock{Approaches: []CheckApproach{needsPickWay, needsForceWay}})
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	blob, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data EncounterData
	require.NoError(t, json.Unmarshal(blob, &data))

	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: in.Capabilities})

	require.NoError(t, err)
	lock, locked := loaded.doorsByID[lkGateA].state.Lock()
	require.True(t, locked)
	require.Equal(t, []CheckApproach{needsPickWay, needsForceWay}, lock.Approaches)
}

func TestMissingThingsAreInTheOrderWritten(t *testing.T) {
	// cellar-key sorts before servant-key; written the other way round.
	enc := needsHall(t, Lock{Approaches: []CheckApproach{
		{Ability: "dex", DC: 13, Needs: "servant-key"}, {Ability: "int", DC: 15, Needs: "cellar-key"},
	}})

	got, ok := enc.LockWaysFor("bob", lkGateA)

	require.True(t, ok)
	require.Equal(t, []string{"servant-key", "cellar-key"}, []string{got.Missing[0].Key, got.Missing[1].Key})
}
