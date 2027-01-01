// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// Decode the persisted contract independently of its writer.
type retainedUnlockView struct {
	Recipient MemberID           `json:"recipient"`
	SourceSeq uint64             `json:"source_seq"`
	Phase     string             `json:"phase"`
	Visible   []spatial.Position `json:"visible"`
	Door      *struct {
		ID         DoorID               `json:"id"`
		State      DoorStateKind        `json:"state"`
		CurrentVia []perception.Channel `json:"current_via"`
		At         *uint64              `json:"at"`
	} `json:"door"`
}

func retainedUnlockViews(t *testing.T, e *Encounter) ([]record.Entry, map[string]map[MemberID]retainedUnlockView) {
	t.Helper()
	read, err := e.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	var entries []record.Entry
	views := make(map[string]map[MemberID]retainedUnlockView)
	for _, entry := range read.Entries {
		if entry.Tags["tag"] != "unlock_observation" {
			continue
		}
		var view retainedUnlockView
		require.NoError(t, json.Unmarshal(entry.Payload, &view))
		if views[view.Phase] == nil {
			views[view.Phase] = make(map[MemberID]retainedUnlockView)
		}
		require.NotContains(t, views[view.Phase], view.Recipient, "one receipt per real cut and seat in this fixture")
		views[view.Phase][view.Recipient] = view
		entries = append(entries, entry)
	}
	return entries, views
}

func unlockCells(t *testing.T, e *Encounter, member MemberID) []spatial.Position {
	t.Helper()
	out, err := e.VisibleCellsFor(&VisibleCellsInput{Member: member})
	require.NoError(t, err)
	return out.Cells
}

func unlockSighting(t *testing.T, e *Encounter, member MemberID) DoorSighting {
	t.Helper()
	doors, err := e.DoorSightings(&ViewInput{Member: member})
	require.NoError(t, err)
	for _, door := range doors {
		if door.Door.ID == lkGateA {
			return door
		}
	}
	t.Fatalf("expected %s to hold door testimony", member)
	return DoorSighting{}
}

// A real two-seat key hall with a solid wall separating the gate's two sides.
func unlockViewHall(t *testing.T, sharing Sharing) *SetupInput {
	t.Helper()
	in := keyHallInput(t, keyAndPick)
	in.Field.Sharing = sharing
	in.Field.Doors = in.Field.Doors[:1]
	in.Field.Props = in.Field.Props[:0]
	no := false
	in.Field.Props = []PropInput{{ID: hkServant, Ref: "dnd5e:props:test:servant-key", At: spatial.Position{X: 2, Y: 3}, Holdable: true,
		BlocksMovement: &no, BlocksLineOfSight: &no}}
	// One narrow lane on row 2: both seats can stand beside the door, but
	// the wall's lowest cell has no second way across on row 3.
	in.Field.Regions = []RegionInput{rectRegion("near", 2, 2, 2, 2), rectRegion("far", 4, 2, 2, 1)}
	return in
}

type unlockRoundObserver func(*Encounter, []Boundary)

func (f unlockRoundObserver) Announce(_ context.Context, e *Encounter, boundaries []Boundary) error {
	f(e, boundaries)
	return nil
}

func TestKeyedUnlockRetainsObserverView(t *testing.T) {
	in := unlockViewHall(t, SharingOwn)
	in.Members[0].Position = spatial.Position{X: 4, Y: 2}
	light := &lightsUp{seeing: map[MemberID]bool{"alice": true, "bob": true, lwG1: true}}
	in.Sight = light
	wantCells := map[MemberID][]spatial.Position{}
	wantDoor := map[MemberID]DoorSighting{}
	// A torch burns out on Bob's sheet at round one: the paid wake's real
	// out-of-range check now puts Bob into a different look. Read BEFORE
	// changing that sheet, at the boundary between opening and wake.
	in.Announcer = unlockRoundObserver(func(e *Encounter, boundaries []Boundary) {
		for _, b := range boundaries {
			if b.Kind != WorldRoundPassed || b.WorldRound != 1 {
				continue
			}
			for _, m := range []MemberID{"alice", "bob"} {
				wantCells[m], wantDoor[m] = unlockCells(t, e, m), unlockSighting(t, e, m)
			}
			light.seeing["bob"] = false
		}
	})
	e, err := NewEncounter(in)
	require.NoError(t, err)
	far := e.field.cellAt(spatial.Position{X: 4, Y: 2})
	// Starting across the gate teaches this cell to Alice. Her relocation
	// makes it remembered, not visible, with the gate still locked.
	_, err = e.Relocate(&RelocateInput{
		Moves: []Relocation{{Member: "alice", To: e.field.cellAt(spatial.Position{X: 3, Y: 2})}},
		Cause: RelocationCause{Ref: core.Ref{Module: "dnd5e", Type: "consequences", ID: "test-relocation"}},
	})
	require.NoError(t, err)
	keyHold(t, e, "alice", hkServant)
	require.NotContains(t, unlockCells(t, e, "alice"), far)
	require.True(t, e.world.knownCells("alice")[far])

	baseline, err := e.NextStorySeq()
	require.NoError(t, err)
	act, err := e.OpenAct(&OpenActInput{Verb: "unlock"})
	require.NoError(t, err)
	out, err := keyUnlock(e, keyWay, true)
	require.NoError(t, err)
	require.NoError(t, e.CloseAct())
	wakeCells := unlockCells(t, e, "bob")
	wakeDoor := unlockSighting(t, e, "bob")
	require.NotEqual(t, wantCells["bob"], wakeCells)
	require.NotEmpty(t, wantDoor["bob"].CurrentVia)
	require.Empty(t, wakeDoor.CurrentVia)
	require.Contains(t, wantCells["alice"], far)
	require.Zero(t, wantDoor["alice"].At, "the real opening was observed before the first world round")
	story, err := e.Story(&StoryInput{Audience: "alice", AfterSeq: baseline})
	require.NoError(t, err)
	attributed := slices.IndexFunc(story, func(entry record.Entry) bool { return entry.Seq == out.Seq })
	require.NotEqual(t, -1, attributed)
	require.Contains(t, string(story[attributed].Payload), `"key":"servant-key"`, "alpha2 keeps its existing attributed action")
	require.Equal(t, act.Act, story[attributed].Tags[ActTag])

	_, err = e.CloseDoor(&CloseDoorInput{Door: lkGateA, Actor: "alice"})
	require.NoError(t, err)
	blob, err := json.Marshal(e.ToData())
	require.NoError(t, err)
	var saved EncounterData
	require.NoError(t, json.Unmarshal(blob, &saved))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: saved, Capabilities: in.Capabilities})
	require.NoError(t, err)
	require.NotContains(t, unlockCells(t, loaded, "alice"), far)
	require.Equal(t, DoorClosed, unlockSighting(t, loaded, "alice").Door.State.Kind())

	entries, views := retainedUnlockViews(t, loaded)
	require.Len(t, views["opening"], 2)
	require.NotEqual(t, wantCells["alice"], wantCells["bob"], "the two seats have different views")
	for _, entry := range entries {
		require.Empty(t, entry.Audience)
	}
	for _, m := range []MemberID{"alice", "bob"} {
		got, want := views["opening"][m], wantDoor[m]
		require.Equal(t, out.Seq, got.SourceSeq)
		require.Equal(t, wantCells[m], got.Visible)
		require.NotNil(t, got.Door)
		require.Equal(t, want.Door.ID, got.Door.ID)
		require.Equal(t, want.Door.State.Kind(), got.Door.State)
		require.Equal(t, want.CurrentVia, got.Door.CurrentVia)
		require.NotNil(t, got.Door.At, "zero time is present, not missing")
		require.Equal(t, want.At, *got.Door.At)
	}
	require.Len(t, views["wake"], 1, "only the seat whose sight shrank was asked again")
	wake := views["wake"]["bob"]
	require.Equal(t, out.Seq, wake.SourceSeq)
	require.Equal(t, wakeCells, wake.Visible)
	require.NotNil(t, wake.Door)
	require.Equal(t, wakeDoor.Door.State.Kind(), wake.Door.State)
	require.Empty(t, wake.Door.CurrentVia)
	require.NotNil(t, wake.Door.At)
	require.Equal(t, wakeDoor.At, *wake.Door.At, "remembered testimony retains when it was first observed")
	require.Equal(t, uint64(0), entries[0].At)
	require.Equal(t, uint64(1), entries[len(entries)-1].At)
}

func TestKeyedUnlockObservationPrivacy(t *testing.T) {
	for _, sharing := range []Sharing{SharingOwn, SharingView} {
		t.Run(string(sharing), func(t *testing.T) {
			in := unlockViewHall(t, sharing)
			in.CheckResolver, in.Witness = searchFindsNothing{}, nobodyPerceives{}
			secretFloor := spatial.Position{X: 4, Y: 2}
			in.Field.Concealments = []ConcealmentInput{{ID: "hiding-the-gate", Doors: []DoorID{lkGateA},
				Cells: []spatial.Position{secretFloor}, Checks: []CheckApproach{{Ability: "wis", DC: 10}}}}
			e, err := NewEncounter(in)
			require.NoError(t, err)
			keyHold(t, e, "alice", hkServant)
			require.NoError(t, e.revealConcealmentTo("alice", e.field.concealmentOf("hiding-the-gate"), "found it", 0))
			require.True(t, e.hiddenDoorTo("bob", lkGateA))
			start, err := e.NextStorySeq()
			require.NoError(t, err)

			out, err := keyUnlock(e, keyWay, true)
			require.NoError(t, err)

			entries, views := retainedUnlockViews(t, e)
			require.Len(t, views["opening"], 2)
			alice, bob := views["opening"]["alice"], views["opening"]["bob"]
			require.NotNil(t, alice.Door)
			require.Equal(t, lkGateA, alice.Door.ID)
			require.Nil(t, bob.Door, "a withheld door does not become testimony through its provenance")
			require.Equal(t, unlockCells(t, e, "bob"), bob.Visible)
			require.Contains(t, alice.Visible, e.field.cellAt(secretFloor))
			require.NotContains(t, bob.Visible, e.field.cellAt(secretFloor))
			for _, entry := range entries {
				require.Empty(t, entry.Audience)
				for _, secret := range []string{`"actor"`, `"approaches"`, `"key"`, "servant-key", "hiding-the-gate"} {
					require.NotContains(t, string(entry.Payload), secret)
				}
			}
			for _, member := range []MemberID{"alice", "bob"} {
				story, err := e.Story(&StoryInput{Audience: member, AfterSeq: start})
				require.NoError(t, err)
				for _, row := range story {
					require.NotEqual(t, "unlock_observation", row.Tags["tag"], "not an input to own or shared Story")
					if member == "bob" {
						require.NotEqual(t, out.Seq, row.Seq, "the original attributed action did not widen")
					}
				}
			}
		})
	}
	t.Run("a witness sees the door but not the actor", func(t *testing.T) {
		in := unlockViewHall(t, SharingOwn)
		in.Members[len(in.Members)-1].Position = spatial.Position{X: 4, Y: 2}
		in.Sight = &lightsUp{seeing: map[MemberID]bool{"alice": true, lwG1: true}}
		e, err := NewEncounter(in)
		require.NoError(t, err)
		keyHold(t, e, "alice", hkServant)
		require.Equal(t, DoorLocked, unlockSighting(t, e, "bob").Door.State.Kind(), "Bob sees the door at his own footing")

		out, err := keyUnlock(e, keyWay, true)
		require.NoError(t, err)

		_, views := retainedUnlockViews(t, e)
		bob := views["opening"]["bob"]
		require.NotNil(t, bob.Door, "the door's testimony does not require seeing the actor")
		require.Equal(t, DoorOpen, bob.Door.State)
		story, err := e.Story(&StoryInput{Audience: "bob", AfterSeq: out.Seq})
		require.NoError(t, err)
		for _, row := range story {
			require.NotEqual(t, out.Seq, row.Seq, "the original action cannot disclose the unseen actor or key")
		}
	})
}

func TestKeyedUnlockReceiptsFollowRecordRetention(t *testing.T) {
	in := unlockViewHall(t, SharingOwn)
	in.Retention = 1
	e, err := NewEncounter(in)
	require.NoError(t, err)
	keyHold(t, e, "alice", hkServant)
	out, err := keyUnlock(e, keyWay, true)
	require.NoError(t, err)
	entries, _ := retainedUnlockViews(t, e)
	require.Len(t, entries, 2, "the live verb never trims its own receipts")

	loaded, err := LoadEncounter(&LoadEncounterInput{Data: e.ToData(), Capabilities: in.Capabilities})
	require.NoError(t, err)
	entries, _ = retainedUnlockViews(t, loaded)
	require.Empty(t, entries, "the subsequent tick filled the finite Record window")
	read, err := loaded.ReadRecord(&ReadRecordInput{})
	require.NoError(t, err)
	require.Len(t, read.Entries, 1)
	require.Equal(t, "clock", read.Entries[0].Tags["tag"])
	_, err = loaded.Story(&StoryInput{Audience: "alice", AfterSeq: out.Seq})
	require.ErrorIs(t, err, ErrTrimmed)
}

func TestKeyedUnlockUsesExistingSweep(t *testing.T) {
	t.Run("quiet paid wake", func(t *testing.T) {
		room := hkOpen(t, keyAndPick)
		e := room.enc
		keyHold(t, e, "alice", hkServant)
		before := maps.Clone(e.sightSweepsRun)
		memoReads := e.visibleHits + e.visibleMisses
		var looks [][]MemberID
		e.rebuildProbe = func(ids []MemberID) { looks = append(looks, slices.Clone(ids)) }

		_, err := keyUnlock(e, keyWay, true)

		require.NoError(t, err)
		require.Len(t, looks, 2, "ordinary opening look and the paid world's notice pass")
		require.ElementsMatch(t, e.rosterIDs(), looks[0])
		require.Empty(t, looks[1], "no observer was asked to look at an unchanged world")
		for member, count := range before {
			require.Equal(t, count+1, e.sightSweepsRun[member])
		}
		require.Equal(t, len(looks[0]), e.visibleHits+e.visibleMisses-memoReads, "one disk read per sweep")
		_, views := retainedUnlockViews(t, e)
		require.Len(t, views["opening"], 2)
		require.NotContains(t, views, "wake", "the notice pass did not make a seat look")
	})
	t.Run("refused key", func(t *testing.T) {
		e := hkOpen(t, keyAndPick).enc
		_, err := keyUnlock(e, keyWay, true)
		require.ErrorIs(t, err, ErrBadDoor)
		entries, _ := retainedUnlockViews(t, e)
		require.Empty(t, entries)
	})
	t.Run("roll-window verdict is not the unrolled key verb", func(t *testing.T) {
		e := hkOpen(t, keyAndPick).enc
		keyHold(t, e, "alice", hkServant)
		window := lkOpen(t, e, "alice", lkGateA)
		out, err := e.Unlock(&UnlockInput{Door: lkGateA, Actor: "alice", Beaten: true, Applied: keyWay, RollWindow: window})
		require.NoError(t, err)
		require.Equal(t, DoorOpen, out.State)
		entries, _ := retainedUnlockViews(t, e)
		require.Empty(t, entries)
	})
	t.Run("already swept at the paid look", func(t *testing.T) {
		e := hkOpen(t, keyAndPick).enc
		keyHold(t, e, "alice", hkServant)
		e.everyoneLooks = true // exercise an actual wake look for unchanged observers
		before := maps.Clone(e.sightSweepsRun)

		out, err := keyUnlock(e, keyWay, true)
		require.NoError(t, err)

		_, views := retainedUnlockViews(t, e)
		require.Len(t, views["wake"], 2)
		for m, wake := range views["wake"] {
			require.Nil(t, wake.Visible, "a skipped floor sweep reports no new visibility set")
			require.NotNil(t, wake.Door, "the observer still looked at the door")
			require.Equal(t, out.Seq, wake.SourceSeq)
			require.Equal(t, before[m]+1, e.sightSweepsRun[m])
		}
	})
}
