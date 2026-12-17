// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	lootableID = "loose-sword"
	fixedID    = "fixed-statue"
	holdableID = "holdable-key"
	lootDoor   = "loot-room-door"
	awayViewer = encounter.MemberID("away-viewer")
)

type LootablePlacementSuite struct {
	suite.Suite
	caps encounter.Capabilities
}

func TestLootablePlacementSuite(t *testing.T) { suite.Run(t, new(LootablePlacementSuite)) }

func (s *LootablePlacementSuite) SetupTest() {
	s.caps = (&LootPlacedThingSuite{}).capabilities()
}

func lootRoomMember(id encounter.MemberID, col, row int) encounter.MemberInput {
	return encounter.MemberInput{ID: id, Kind: encounter.KindPlayer, Position: authoredAt(col, row)}
}

func lootRoomProp(id encounter.PropID, col, row int) encounter.PlacedPropInput {
	return placed(id, coveredBox(1, centreOf(cellAt(col, row))), false, false)
}

func (s *LootablePlacementSuite) setup(door encounter.DoorState, extra []encounter.PlacedPropInput, others ...encounter.MemberInput) *encounter.Encounter {
	field := doorField(3, door, lootDoor, 1)
	item := lootRoomProp(lootableID, 4, 1)
	grant := longswordGrant
	item.Item = &grant
	field.Placed = append([]encounter.PlacedPropInput{lootRoomProp(fixedID, 5, 0), item}, extra...)
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:        field,
		Members:      append([]encounter.MemberInput{lootRoomMember(alice, 5, 1)}, others...),
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: s.caps,
	})
	s.Require().NoError(err)
	return enc
}

func placedByID(atlas encounter.Atlas) map[encounter.PropID]encounter.AtlasPlacedProp {
	out := make(map[encounter.PropID]encounter.AtlasPlacedProp, len(atlas.Placed))
	for _, p := range atlas.Placed {
		out[p.ID] = p
	}
	return out
}

func sightingsByPlacedID(t *testing.T, enc *encounter.Encounter, member encounter.MemberID) map[encounter.PropID]encounter.PropSighting {
	t.Helper()
	sightings, err := enc.PropSightings(&encounter.ViewInput{Member: member})
	require.NoError(t, err)
	out := make(map[encounter.PropID]encounter.PropSighting, len(sightings))
	for _, sighting := range sightings {
		if sighting.Placed != nil {
			out[sighting.Placed.ID] = sighting
		}
	}
	return out
}

func (s *LootablePlacementSuite) TestItemPlacementIsAPropSightingNotFixedLayout() {
	enc := s.setup(encounter.DoorIsClosed(), nil)
	atlas, err := enc.AtlasFor(alice)
	s.Require().NoError(err)
	fixed := placedByID(atlas)
	s.Require().Contains(fixed, fixedID)
	s.False(fixed[fixedID].Holdable)
	s.False(fixed[fixedID].Lootable)
	s.NotContains(fixed, lootableID)

	sightings := sightingsByPlacedID(s.T(), enc, alice)
	s.Require().Contains(sightings, lootableID)
	sighting := sightings[lootableID]
	s.Nil(sighting.Prop)
	s.False(sighting.ObservedEmpty)
	s.False(sighting.Placed.Holdable)
	s.True(sighting.Placed.Lootable)
	s.Equal([]perception.Channel{perception.Sight}, sighting.CurrentVia)
	truth, err := enc.Atlas()
	s.Require().NoError(err)
	s.True(placedByID(truth)[lootableID].Lootable, "truth still lists the standing item")
}

func (s *LootablePlacementSuite) TestItemPlacementIsNotToldUntilSeen() {
	s.caps.Sight = &sightList{fallback: 20, reach: map[encounter.MemberID]int{bella: 1}}
	enc := s.setup(encounter.DoorIsClosed(), nil, lootRoomMember(bella, 2, 1))
	atlas, err := enc.AtlasFor(bella)
	s.Require().NoError(err)
	s.NotContains(placedByID(atlas), lootableID)
	s.NotContains(sightingsByPlacedID(s.T(), enc, bella), lootableID)

	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Actor: bella, Door: lootDoor})
	s.Require().NoError(err)
	s.NotContains(sightingsByPlacedID(s.T(), enc, bella), lootableID, "outside sight range even with the door open")
	_, err = enc.Step(&encounter.StepInput{Member: bella, To: cellAt(3, 1)})
	s.Require().NoError(err)
	sightings := sightingsByPlacedID(s.T(), enc, bella)
	s.Require().Contains(sightings, lootableID)
	s.Equal([]perception.Channel{perception.Sight}, sightings[lootableID].CurrentVia)
}

func (s *LootablePlacementSuite) TestLootLeavesObservedEmptyForWitnessesAndMemoryForAnAbsentViewer() {
	enc := s.setup(encounter.DoorIsOpen(), nil,
		lootRoomMember(bella, 0, 1), lootRoomMember(cora, 5, 2), lootRoomMember(awayViewer, 3, 1))
	_, err := enc.Step(&encounter.StepInput{Member: awayViewer, To: cellAt(2, 1)})
	s.Require().NoError(err)
	_, err = enc.CloseDoor(&encounter.CloseDoorInput{Actor: awayViewer, Door: lootDoor})
	s.Require().NoError(err)
	before := sightingsByPlacedID(s.T(), enc, awayViewer)[lootableID]

	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: lootableID})
	s.Require().NoError(err)
	for _, viewer := range []encounter.MemberID{alice, cora} {
		sightings := sightingsByPlacedID(s.T(), enc, viewer)
		s.Require().Contains(sightings, lootableID, "%s saw the taking", viewer)
		sighting := sightings[lootableID]
		s.True(sighting.ObservedEmpty, "%s saw the space empty", viewer)
		s.Empty(sighting.Placed.Cells)
		s.Zero(sighting.Placed.Placement)
	}
	atlas, err := enc.Atlas()
	s.Require().NoError(err)
	s.NotContains(placedByID(atlas), lootableID)

	s.Require().NotNil(before.Placed)
	s.True(before.Placed.Lootable)
	s.Empty(before.CurrentVia)
	s.False(before.ObservedEmpty)
	s.Equal(lootRoomProp(lootableID, 4, 1).Placement, before.Placed.Placement)
	s.Equal(before, sightingsByPlacedID(s.T(), enc, awayViewer)[lootableID], "the unseen loot does not rewrite memory")

	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Actor: awayViewer, Door: lootDoor})
	s.Require().NoError(err)
	_, err = enc.Step(&encounter.StepInput{Member: awayViewer, To: cellAt(3, 1)})
	s.Require().NoError(err)
	s.True(sightingsByPlacedID(s.T(), enc, awayViewer)[lootableID].ObservedEmpty, "later sight corrects the memory")
}

func (s *LootablePlacementSuite) holdableRun() *encounter.Encounter {
	key := lootRoomProp(holdableID, 4, 2)
	key.Holdable = true
	return s.setup(encounter.DoorIsClosed(), []encounter.PlacedPropInput{key})
}

func (s *LootablePlacementSuite) TestHoldablePlacementIsNotLootable() {
	enc := s.holdableRun()
	atlas, err := enc.Atlas()
	s.Require().NoError(err)
	whole := placedByID(atlas)
	s.Require().Contains(whole, holdableID)
	s.True(whole[holdableID].Holdable)
	sightings := sightingsByPlacedID(s.T(), enc, alice)
	s.Require().Contains(sightings, holdableID)
	s.True(sightings[holdableID].Placed.Holdable)
	s.False(whole[holdableID].Lootable)
	s.False(sightings[holdableID].Placed.Lootable)
}

func (s *LootablePlacementSuite) reload(enc *encounter.Encounter) *encounter.Encounter {
	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: s.caps})
	s.Require().NoError(err)
	return loaded
}

func (s *LootablePlacementSuite) TestHoldableSightingSurvivesCheckpoint() {
	enc := s.holdableRun()
	before := sightingsByPlacedID(s.T(), enc, alice)
	s.Require().Contains(before, holdableID)
	s.Equal(before[holdableID], sightingsByPlacedID(s.T(), s.reload(enc), alice)[holdableID])
}

func (s *LootablePlacementSuite) TestRememberedLootableSightingSurvivesCheckpoint() {
	enc := s.setup(encounter.DoorIsOpen(), nil, lootRoomMember(awayViewer, 2, 1))
	_, err := enc.CloseDoor(&encounter.CloseDoorInput{Actor: awayViewer, Door: lootDoor})
	s.Require().NoError(err)
	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: lootableID})
	s.Require().NoError(err)

	before := sightingsByPlacedID(s.T(), enc, awayViewer)
	s.Require().Contains(before, lootableID)
	s.True(before[lootableID].Placed.Lootable)
	s.False(before[lootableID].ObservedEmpty)
	s.Empty(before[lootableID].CurrentVia)
	s.Equal(before[lootableID], sightingsByPlacedID(s.T(), s.reload(enc), awayViewer)[lootableID])
}
