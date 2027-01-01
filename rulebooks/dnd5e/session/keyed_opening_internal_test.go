// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const servantsDoor = "servants-door"
const servantsKey = "servants-key"

func keyedCell(col, row int) spatial.Position {
	return encounter.HexCellAt(encounter.HexesArePointyTop(), col, row)
}

type keyedWitness struct{ afterSetup bool }

func (w *keyedWitness) Perceivers(*encounter.PerceiversInput) ([]encounter.MemberID, error) {
	if w.afterSetup {
		return []encounter.MemberID{"bob"}, nil
	}
	return nil, nil
}

type keyedDiscovery struct{ encounter.CheckResolver }

func (keyedDiscovery) ResolveDiscoveryCheck(in *encounter.ResolveCheckInput) (*encounter.ResolveCheckOutput, error) {
	return &encounter.ResolveCheckOutput{Applied: in.Approaches[0]}, nil
}

func keyedHall(t *testing.T, sharing encounter.Sharing, concealed, otherFirst bool,
	edit func(*encounter.SetupInput)) (*encounter.Encounter, encounter.Capabilities) {
	t.Helper()
	caps := encounter.RefusingCapabilities()
	caps.Sheets, caps.Equipment, caps.HeldStatuses = encStandStill{}, encNoHandsObserved{}, encNoHandsObserved{}
	caps.Sight, caps.Participation, caps.Announcer = shortSight{"bob": 1, "carol": 0}, walkEveryoneStanding{}, encQuietAnnouncer{}
	witness := &keyedWitness{}
	caps.Witness, caps.CheckResolver = witness, keyedDiscovery{caps.CheckResolver}
	blocked := false
	field := encounter.FieldInput{
		Canvas: pointyCanvas(), Sharing: sharing,
		Regions: []encounter.RegionInput{rectRegion("near", 2, 2, 2, 1), rectRegion("alcove", 2, 3, 1, 1), rectRegion("far", 4, 2, 2, 1)},
		Doors: []encounter.DoorInput{{ID: servantsDoor, State: encounter.DoorIsLocked(encounter.Lock{
			Approaches: []encounter.CheckApproach{{Key: servantsKey}},
		}), Edges: []encounter.DoorEdge{{From: keyedCell(3, 2), To: keyedCell(4, 2)}}}},
		Props: []encounter.PropInput{{ID: servantsKey, Ref: "dnd5e:props:test:servants-key", At: spatial.Position{X: 2, Y: 3},
			Holdable: true, BlocksMovement: &blocked, BlocksLineOfSight: &blocked}},
	}
	seats := []encounter.MemberInput{
		{ID: "alice", Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 2}},
		{ID: "bob", Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		{ID: "carol", Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 3}},
	}
	if concealed {
		caps.Sight = shortSight{"bob": 2, "carol": 2}
		field.Concealments = []encounter.ConcealmentInput{{ID: "secret", Doors: []encounter.DoorID{servantsDoor},
			Cells: []spatial.Position{{X: 4, Y: 2}}, Checks: []encounter.CheckApproach{{Ability: "wis", DC: 10}}}}
		if otherFirst {
			field.Doors = append(field.Doors, encounter.DoorInput{ID: "other", State: encounter.DoorIsOpen(),
				Edges: []encounter.DoorEdge{{From: keyedCell(2, 2), To: keyedCell(3, 2)}}})
			field.Concealments[0].Doors = []encounter.DoorID{"other", servantsDoor}
		}
	} else {
		// Bob can see the far side of the door, but Alice is beyond his
		// sight before it opens. Carol never enters either observation.
		seats[0].Position = spatial.Position{X: 3, Y: 2}
		seats[1].Position = spatial.Position{X: 5, Y: 2}
	}
	setup := &encounter.SetupInput{Field: field, Members: seats, Capabilities: caps,
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}}, Retention: encounter.RetentionUnbounded}
	if edit != nil {
		edit(setup)
	}
	world, err := encounter.NewEncounter(setup)
	require.NoError(t, err)
	if !concealed {
		keyedRelocate(t, world, "alice", keyedCell(4, 2))
	}
	keyedRelocate(t, world, "alice", keyedCell(3, 2))
	_, err = world.Hold(&encounter.HoldInput{Member: "alice", Target: servantsKey, Range: 3})
	require.NoError(t, err)
	witness.afterSetup = true
	return world, setup.Capabilities
}

func keyedRelocate(t *testing.T, world *encounter.Encounter, who encounter.MemberID, to spatial.Position) {
	t.Helper()
	_, err := world.Relocate(&encounter.RelocateInput{
		Moves: []encounter.Relocation{{Member: who, To: to}},
		Cause: encounter.RelocationCause{Ref: core.Ref{Module: "dnd5e", Type: "consequences", ID: "fixture"}},
	})
	require.NoError(t, err)
}

func keyedUnlock(t *testing.T, world *encounter.Encounter, door encounter.DoorID) (string, uint64) {
	t.Helper()
	act, err := world.OpenAct(&encounter.OpenActInput{Verb: "unlock"})
	require.NoError(t, err)
	unlocked, err := world.Unlock(&encounter.UnlockInput{Door: door, Actor: "alice", Beaten: true,
		Applied: encounter.CheckApproach{Key: servantsKey}})
	require.NoError(t, err)
	require.Equal(t, encounter.DoorOpen, unlocked.State)
	require.NoError(t, world.CloseAct())
	return act.Act, unlocked.Seq
}

func keyedRead(t *testing.T, world *encounter.Encounter, act string, recipient encounter.MemberID) keyedOpeningInput {
	t.Helper()
	read, err := world.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	roster := world.RosterView()
	storyOf := func(id encounter.MemberID) []record.Entry {
		story, storyErr := world.Story(&encounter.StoryInput{Audience: id})
		require.NoError(t, storyErr)
		return story
	}
	party := rosterParty(world.Sharing(), roster.Members)
	party.departedFrom(roster.EverMembers, storyOf)
	return keyedOpeningInput{act: act, recipient: recipient, record: read.Entries, roster: roster,
		story: party.storyFor(recipient, storyOf(recipient), storyOf)}
}

func keyedReload(t *testing.T, world *encounter.Encounter, caps encounter.Capabilities) *encounter.Encounter {
	t.Helper()
	blob, err := json.Marshal(world.ToData())
	require.NoError(t, err)
	var data encounter.EncounterData
	require.NoError(t, json.Unmarshal(blob, &data))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: caps})
	require.NoError(t, err)
	return loaded
}

func keyedView(t *testing.T, world *encounter.Encounter, act string, who encounter.MemberID) *keyedOpening {
	t.Helper()
	out, err := projectKeyedOpening(keyedRead(t, world, act, who))
	require.NoError(t, err)
	return out
}

func keyedLooks(out *keyedOpening) []*keyedOpeningLook {
	var own []*keyedOpeningLook
	for _, step := range out.steps {
		if step.look != nil {
			own = append(own, step.look)
		}
	}
	return own
}

func TestKeyedOpeningByRecipient(t *testing.T) {
	for _, sharing := range []encounter.Sharing{encounter.SharingOwn, encounter.SharingView} {
		t.Run(string(sharing), func(t *testing.T) {
			world, caps := keyedHall(t, sharing, false, false, nil)
			act, _ := keyedUnlock(t, world, servantsDoor)
			alice := keyedView(t, world, act, "alice")
			bob := keyedView(t, world, act, "bob")
			aliceLooks, bobLooks := keyedLooks(alice), keyedLooks(bob)
			require.NotEmpty(t, aliceLooks)
			require.NotEmpty(t, bobLooks)
			require.NotEqual(t, aliceLooks[0].visible, bobLooks[0].visible)
			require.Contains(t, aliceLooks[0].visible, keyedCell(5, 2))
			require.Contains(t, bobLooks[0].visible, keyedCell(5, 2))
			require.Contains(t, aliceLooks[0].visible, keyedCell(2, 2))
			require.NotContains(t, bobLooks[0].visible, keyedCell(2, 2))
			require.Contains(t, keyedPriorCells(alice), keyedCell(5, 2), "already learned while standing across the locked door")
			var relayedPrior bool
			for _, step := range bob.priorFloor {
				floor := step.body.(Perception)
				if floor.Observer == member("bob") {
					require.Nil(t, step.perceived)
				} else {
					relayedPrior = true
					require.NotNil(t, step.perceived)
					require.Contains(t, step.perceived.Via, floor.Observer)
				}
			}
			require.Equal(t, sharing == encounter.SharingView, relayedPrior)
			require.Equal(t, &keyedOpeningDoor{id: servantsDoor, state: encounter.DoorOpen,
				currentVia: []perception.Channel{perception.Sight}, at: 0}, bobLooks[0].door)
			checkKeyedStory(t, alice, true, nil)
			if sharing == encounter.SharingView {
				checkKeyedStory(t, bob, true, []Party{member("alice")})
			} else {
				checkKeyedStory(t, bob, false, nil)
			}
			_, err := world.CloseDoor(&encounter.CloseDoorInput{Door: servantsDoor, Actor: "alice"})
			require.NoError(t, err)
			loaded := keyedReload(t, world, caps)
			now, err := loaded.DoorSightings(&encounter.ViewInput{Member: "alice"})
			require.NoError(t, err)
			require.Len(t, now, 1)
			require.Equal(t, encounter.DoorClosed, now[0].Door.State.Kind(), "the current door cannot supply the historical state")
			require.Equal(t, alice, keyedView(t, loaded, act, "alice"))
			require.Equal(t, bob, keyedView(t, loaded, act, "bob"))
		})
	}
}

func keyedPriorCells(out *keyedOpening) []spatial.Position {
	var cells []spatial.Position
	for _, step := range out.priorFloor {
		if step.perceived != nil && len(step.perceived.Via) != 0 {
			continue
		}
		p := step.body.(Perception)
		if p.Cells != nil {
			for _, region := range p.Cells.Regions {
				cells = append(cells, region.Cells...)
			}
		}
	}
	return cells
}

func checkKeyedStory(t *testing.T, out *keyedOpening, disclosed bool, via []Party) {
	t.Helper()
	var actions, ticks int
	seenLook := false
	for _, step := range out.steps {
		seenLook = seenLook || step.look != nil
		switch a := step.body.(type) {
		case DoorAct:
			actions++
			require.False(t, seenLook, "the attributed action precedes its observations")
			require.Equal(t, DoorAct{By: member("alice"), Door: servantsDoor, State: "open", Key: servantsKey}, a)
			if via == nil {
				require.Nil(t, step.perceived)
			} else {
				require.Equal(t, via, step.perceived.Via)
			}
		case ClockEntry:
			ticks++
			require.True(t, seenLook, "the world tick is not the opening cut")
			require.Equal(t, ClockTick, a.Mark)
			require.Equal(t, uint64(1), a.Tick)
		}
	}
	if disclosed {
		require.Equal(t, 1, actions)
	} else {
		require.Zero(t, actions)
	}
	require.Equal(t, 1, ticks)
}

func TestKeyedOpeningRevealOrder(t *testing.T) {
	for _, tc := range []struct {
		name       string
		sharing    encounter.Sharing
		otherFirst bool
	}{
		{name: "target reveal", sharing: encounter.SharingOwn},
		{name: "shared reveal is not sight", sharing: encounter.SharingView},
		{name: "other open door discloses first", sharing: encounter.SharingOwn, otherFirst: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world, caps := keyedHall(t, tc.sharing, true, tc.otherFirst, nil)
			act, _ := keyedUnlock(t, world, servantsDoor)
			bob := keyedView(t, world, act, "bob")
			var ordered []string
			for _, step := range bob.steps {
				if step.look != nil {
					require.Equal(t, "opening", string(step.look.phase))
					if step.look.door == nil {
						ordered = append(ordered, "masked")
						require.NotContains(t, step.look.visible, keyedCell(4, 2))
					} else {
						ordered = append(ordered, "permitted")
						require.Equal(t, encounter.DoorOpen, step.look.door.state)
						require.Zero(t, step.look.door.at)
						require.Contains(t, step.look.visible, keyedCell(4, 2))
					}
				}
				if p, ok := step.body.(Perception); ok && p.Revealed != nil {
					require.Equal(t, member("bob"), p.Observer)
					require.Equal(t, "secret", p.Revealed.Concealment)
					ordered = append(ordered, "reveal")
				}
			}
			want := []string{"masked", "reveal", "permitted"}
			if tc.otherFirst {
				want = []string{"masked", "reveal"}
			}
			require.Equal(t, want, ordered)
			carol := keyedView(t, world, act, "carol")
			require.NotEmpty(t, keyedLooks(carol), "Carol had a look, not merely an empty result")
			for _, look := range keyedLooks(carol) {
				require.Nil(t, look.door)
				require.NotContains(t, look.visible, keyedCell(4, 2))
			}
			if tc.sharing == encounter.SharingView {
				// The authorized Story may report a friend's learning, even
				// while the direct diagnostic receipt remains masked.
				var shared []keyedOpeningStep
				for _, step := range append(slices.Clone(carol.priorFloor), carol.steps...) {
					if p, ok := step.body.(Perception); ok && p.Revealed != nil {
						require.Equal(t, "secret", p.Revealed.Concealment)
						require.NotEqual(t, member("carol"), p.Observer)
						require.Contains(t, step.perceived.Via, p.Observer)
						shared = append(shared, step)
					}
				}
				require.NotEmpty(t, shared)
			}
			_, err := world.CloseDoor(&encounter.CloseDoorInput{Door: servantsDoor, Actor: "alice"})
			require.NoError(t, err)
			loaded := keyedReload(t, world, caps)
			require.Equal(t, bob, keyedView(t, loaded, act, "bob"))
			require.Equal(t, carol, keyedView(t, loaded, act, "carol"))
		})
	}
}

type keyedQuietMover struct{}

func (keyedQuietMover) Move(context.Context, *encounter.Encounter, encounter.MoveStep) error {
	return nil // no host reaction to this walk
}

type keyedWalkingSheet struct{}

func (keyedWalkingSheet) Sheets(ids []encounter.MemberID) (map[encounter.MemberID]encounter.SheetFacts, error) {
	facts := make(map[encounter.MemberID]encounter.SheetFacts, len(ids))
	for _, id := range ids {
		facts[id] = encounter.SheetFacts{SpeedFeet: 5}
	}
	return facts, nil
}

type keyedPorterDriver struct{}

func (keyedPorterDriver) Act(view encounter.MonsterView) (encounter.Decision, error) {
	if view.Self == "porter" && view.Position == keyedCell(6, 2) {
		return encounter.Decision{Intent: encounter.Move{Path: []spatial.Position{keyedCell(7, 2)}}}, nil
	}
	return encounter.Decision{Intent: encounter.Pass{}}, nil
}

func keyedWalkingWake(setup *encounter.SetupInput) {
	setup.Field.Regions[2] = rectRegion("far", 4, 2, 4, 1)
	setup.Sheets = keyedWalkingSheet{}
	setup.Mover = keyedQuietMover{}
	setup.Driver = keyedPorterDriver{}
	setup.Members = append(setup.Members, encounter.MemberInput{
		ID: "porter", Kind: encounter.KindWorld, Position: spatial.Position{X: 6, Y: 2},
		Behaviors: &encounter.BehaviorInput{Instances: []encounter.BoundBehavior{{Instance: behavior.InstanceSpec{
			ID: "patrol",
			Recipe: machine.Recipe{Ref: core.Ref{Module: "test", Type: "behaviors", ID: "patrol"}, Initial: "ready",
				States: map[string]machine.State{"ready": {Transitions: []machine.Transition{
					{On: "time", Do: []machine.Act{{Pick: "time"}}},
				}}}},
			Table: encounter.Table{encounter.AnswerTime: {{Weight: 1, Hold: true}}},
		}}}},
	})
}

func TestKeyedOpeningRevealOrderSkippedSweep(t *testing.T) {
	world, caps := keyedHall(t, encounter.SharingOwn, false, false, keyedWalkingWake)
	act, _ := keyedUnlock(t, world, servantsDoor)
	bob := keyedView(t, world, act, "bob")
	looks := keyedLooks(bob)
	require.Len(t, looks, 2, "the porter moved in Bob's reach in the paid wake")
	require.Equal(t, "opening", string(looks[0].phase))
	require.True(t, looks[0].swept)
	require.NotEmpty(t, looks[0].visible)
	require.Equal(t, "wake", string(looks[1].phase))
	require.False(t, looks[1].swept, "the porter's movement does not change floor opacity")
	require.Equal(t, looks[0].visible, looks[1].visible, "the skipped sweep retains Bob's last set")
	require.NotNil(t, looks[1].door, "the same look still carried door testimony")
	require.Equal(t, bob, keyedView(t, keyedReload(t, world, caps), act, "bob"))
}

func TestKeyedOpeningSourceGap(t *testing.T) {
	const nearbyDoor = "alcove-door"
	world, caps := keyedHall(t, encounter.SharingOwn, false, false, func(setup *encounter.SetupInput) {
		setup.Field.Doors = append(setup.Field.Doors, encounter.DoorInput{ID: nearbyDoor,
			State: encounter.DoorIsLocked(encounter.Lock{Approaches: []encounter.CheckApproach{{Key: servantsKey}}}),
			Edges: []encounter.DoorEdge{{From: keyedCell(2, 2), To: keyedCell(2, 3)}},
		})
	})
	act, source := keyedUnlock(t, world, servantsDoor)
	first := keyedView(t, world, act, "alice")
	keyedRelocate(t, world, "alice", keyedCell(2, 2))
	later, laterSource := keyedUnlock(t, world, nearbyDoor)
	loaded := keyedReload(t, world, caps)
	require.Equal(t, first, keyedView(t, loaded, act, "alice"))
	require.Equal(t, encounter.DoorID(nearbyDoor), keyedLooks(keyedView(t, loaded, later, "alice"))[0].door.id)
	in := keyedRead(t, loaded, act, "bob")
	receipt := slices.IndexFunc(in.record, func(e record.Entry) bool { return e.Tags["tag"] == "unlock_observation" })
	require.NotEqual(t, -1, receipt)
	for _, tc := range []struct {
		name string
		key  string
		set  any
	}{
		{name: "missing source link", key: "source_seq"},
		{name: "mislinked source", key: "source_seq", set: source - 1},
		{name: "mislinked nearby unlock", key: "source_seq", set: laterSource},
		{name: "malformed floor cell", key: "visible", set: []any{map[string]any{"x": 0}}},
		{name: "unrecognized schema", key: "schema", set: 2},
		{name: "unrecognized phase", key: "phase", set: "later"},
		{name: "unknown seat", key: "recipient", set: "stranger"},
		{name: "door mismatch", key: "door", set: map[string]any{"id": "wrong", "state": "open", "at": 0, "current_via": []string{"sight"}}},
		{name: "missing door time", key: "door", set: map[string]any{"id": servantsDoor, "state": "open", "current_via": []string{"sight"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := in
			bad.record = slices.Clone(in.record)
			var fields map[string]any
			require.NoError(t, json.Unmarshal(bad.record[receipt].Payload, &fields))
			if tc.set == nil {
				delete(fields, tc.key)
			} else {
				fields[tc.key] = tc.set
			}
			var err error
			bad.record[receipt].Payload, err = json.Marshal(fields)
			require.NoError(t, err)
			got, err := projectKeyedOpening(bad)
			require.Error(t, err)
			require.Nil(t, got)
		})
	}
	for _, recipient := range []encounter.RosterMember{{ID: "creature", Kind: encounter.KindMonster}, {ID: "late", Kind: encounter.KindPlayer}} {
		t.Run(string(recipient.ID)+" was not a player at source", func(t *testing.T) {
			bad := in
			bad.recipient = recipient.ID
			bad.roster.Members = append(slices.Clone(in.roster.Members), recipient)
			if recipient.Kind == encounter.KindPlayer {
				bad.record = append(slices.Clone(in.record), record.Entry{Seq: laterSource + 1, Tags: map[string]string{"tag": "membership"},
					Payload: []byte(`{"beat":"joined","member":"late","kind":"player"}`)})
			}
			got, err := projectKeyedOpening(bad)
			require.ErrorContains(t, err, "recipient has no player seat")
			require.Nil(t, got)
		})
	}
	for _, tc := range []struct {
		name string
		edit func(*record.Entry)
	}{
		{name: "observation at source sequence", edit: func(e *record.Entry) { e.Seq = source }},
		{name: "wake at opening time", edit: func(e *record.Entry) {
			e.Payload = bytes.Replace(e.Payload, []byte(`"phase":"opening"`), []byte(`"phase":"wake"`), 1)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := in
			bad.record = slices.Clone(in.record)
			tc.edit(&bad.record[receipt])
			got, err := projectKeyedOpening(bad)
			require.ErrorContains(t, err, "observation does not match")
			require.Nil(t, got)
		})
	}
	t.Run("source aged out", func(t *testing.T) {
		trimmed, caps := keyedHall(t, encounter.SharingOwn, false, false, nil)
		trimmedAct, trimmedSource := keyedUnlock(t, trimmed, servantsDoor)
		require.NotEmpty(t, keyedLooks(keyedView(t, trimmed, trimmedAct, "bob")), "the live window still holds the source")
		data := trimmed.ToData()
		log, err := record.LoadLog(data.Log)
		require.NoError(t, err)
		data.Log, err = log.DataFrom(&record.DataFromInput{Since: trimmedSource + 1})
		require.NoError(t, err)
		loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: caps})
		require.NoError(t, err)
		bad := keyedRead(t, loaded, trimmedAct, "bob")
		require.NotEmpty(t, bad.record)
		require.Greater(t, bad.record[0].Seq, trimmedSource)
		require.True(t, slices.ContainsFunc(bad.record, func(e record.Entry) bool { return e.Tags["tag"] == "unlock_observation" }))
		got, err := projectKeyedOpening(bad)
		require.ErrorContains(t, err, "source")
		require.Nil(t, got)
	})
	t.Run("receipt correlated to the wrong nearby act", func(t *testing.T) {
		bad := in
		bad.record = slices.Clone(in.record)
		bad.record[receipt].Tags = maps.Clone(in.record[receipt].Tags)
		bad.record[receipt].Tags[encounter.ActTag] = later
		got, err := projectKeyedOpening(bad)
		require.Error(t, err)
		require.Nil(t, got)
	})
	t.Run("another seat's Story is not personal", func(t *testing.T) {
		bad := in
		bad.story = keyedRead(t, world, act, "alice").story
		got, err := projectKeyedOpening(bad)
		require.Error(t, err)
		require.Nil(t, got)
	})
}

func TestKeyedOpeningStoryCorrelationAndVia(t *testing.T) {
	world, _ := keyedHall(t, encounter.SharingView, false, false, nil)
	act, source := keyedUnlock(t, world, servantsDoor)
	in := keyedRead(t, world, act, "bob")
	idx := slices.IndexFunc(in.story, func(row storyEntry) bool { return row.Seq == source })
	require.NotEqual(t, -1, idx)
	require.Equal(t, []encounter.MemberID{"alice"}, in.story[idx].via)
	for _, tc := range []struct {
		name, want string
		edit       func(*storyEntry)
	}{
		{name: "record id", want: "recorded audience or content", edit: func(e *storyEntry) { e.ID += "X" }},
		{name: "record time", want: "recorded audience or content", edit: func(e *storyEntry) { e.At++ }},
		{name: "record act", want: "recorded audience or content", edit: func(e *storyEntry) { e.Tags = maps.Clone(e.Tags); e.Tags[encounter.ActTag] = "unlock:other" }},
		{name: "record payload", want: "recorded audience or content", edit: func(e *storyEntry) { e.Payload = append(slices.Clone(e.Payload), ' ') }},
		{name: "via includes recipient", want: "invalid shared story association", edit: func(e *storyEntry) { e.via = []encounter.MemberID{"alice", "bob"} }},
		{name: "via omits observer", want: "invalid shared story association", edit: func(e *storyEntry) { e.via = []encounter.MemberID{"carol"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := in
			bad.story = slices.Clone(in.story)
			tc.edit(&bad.story[idx])
			out, err := projectKeyedOpening(bad)
			require.ErrorContains(t, err, tc.want)
			require.Nil(t, out)
		})
	}
}
