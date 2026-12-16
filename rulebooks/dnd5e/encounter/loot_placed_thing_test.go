// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// loot_placed_thing_test.go is A PLACED THING IS A RULEBOOK ITEM, AND LOOT
// TAKES IT (rpg-project#1825, story rpg-project#1824): the one call that takes
// everything a body carries also takes a placed prop that is an item, and the
// thing leaves the floor for everyone with nobody carrying it.
//
// The existing body-loot scenes that must keep passing untouched are
// [HoldingsSuite.TestLootRefusesInOrder] (holdingsrefusals_test.go) and
// [HoldingsSuite.TestTheLootedBeatIsTheSameWithGearOrWithout]
// (looting_equipment_test.go).

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	theLongsword = "floor-longsword"
	theGem       = "hidden-gem"
	theVase      = "vase"
	theRing      = "hidden-ring"
	theArrows    = "arrow-bundle"
)

// longswordGrant is the rulebook's own id for a thing: no authored block.
var longswordGrant = encounter.ItemGrant{ID: "longsword", Name: "Longsword", Rulebook: true}

// arrowsGrant is a counted rulebook thing.
var arrowsGrant = encounter.ItemGrant{ID: "arrows-20", Name: "Arrows (20)", Rulebook: true, Count: 2}

// LootPlacedThingSuite runs every scene on one small hall: a longsword and a
// bundle of arrows lie on the floor, a gem and a ring are hidden by a secret,
// and a vase is scenery.
type LootPlacedThingSuite struct {
	suite.Suite
}

func TestLootPlacedThingSuite(t *testing.T) {
	suite.Run(t, new(LootPlacedThingSuite))
}

// hall is the field: floor from (0,0) to (6,6).
func (s *LootPlacedThingSuite) hall() encounter.FieldInput {
	at := func(col, row int) spatial.FootprintPlacement { return coveredBox(1, centreOf(cellAt(col, row))) }
	sword, arrows, gem, ring := longswordGrant, arrowsGrant, longswordGrant, longswordGrant
	gem.ID, gem.Name = "gem", "Gem"
	ring.ID, ring.Name = "ring", "Ring"

	return encounter.FieldInput{
		Canvas:  openAir(),
		Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 7, 7)},
		Placed: []encounter.PlacedPropInput{
			{ID: theLongsword, Placement: at(3, 2), Item: &sword},
			{ID: theArrows, Placement: at(2, 3), Item: &arrows},
			{ID: theVase, Placement: at(4, 4)},
			{ID: theGem, Placement: at(6, 6), Item: &gem},
			{ID: theRing, Placement: at(6, 5), Holdable: true},
		},
		Concealments: []encounter.ConcealmentInput{{
			ID: "secret", Checks: vaultCheck(), Props: []encounter.PropID{theGem, theRing},
		}},
	}
}

func (s *LootPlacedThingSuite) capabilities() encounter.Capabilities {
	return encounter.Capabilities{
		Sight:         everyoneSeesTheWholeMap{},
		Equipment:     encounter.UnobservedEquipment{},
		Conditions:    encounter.UnobservedEquipment{},
		Sheets:        zeroSheets{},
		Participation: everyoneStanding{},
		Initiative:    orderAsGiven{},
		Driver:        passDriver{},
		CheckResolver: findsNothing{},
		Witness:       nobodyPerceives{},
		Actors:        encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
	}
}

// open builds the hall with alice beside the sword and the arrows and bella
// across the room from both.
func (s *LootPlacedThingSuite) open() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: s.hall(),
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: authoredAt(2, 2)},
			{ID: bella, Kind: encounter.KindPlayer, Position: authoredAt(0, 6)},
		},
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Retention:    encounter.RetentionUnbounded,
		Capabilities: s.capabilities(),
	})
	s.Require().NoError(err)

	return enc
}

func (s *LootPlacedThingSuite) reload(enc *encounter.Encounter) *encounter.Encounter {
	out, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: enc.ToData(), Capabilities: s.capabilities()})
	s.Require().NoError(err)

	return out
}

// floorFor is every footprint on one member's own atlas, by id.
func (s *LootPlacedThingSuite) floorFor(enc *encounter.Encounter, member encounter.MemberID) []encounter.PropID {
	atlas, err := enc.AtlasFor(member)
	s.Require().NoError(err)
	out := make([]encounter.PropID, 0, len(atlas.Placed))
	for _, p := range atlas.Placed {
		out = append(out, p.ID)
	}

	return out
}

// (1) The positive: an adjacent member who can see it takes the thing.
func (s *LootPlacedThingSuite) TestAnAdjacentMemberLootsAPlacedRulebookItem() {
	enc := s.open()
	s.Require().Equal(float64(1), enc.Distance(cellAt(2, 2), cellAt(3, 2)), "alice stands beside the sword")
	s.Require().Contains(s.floorFor(enc, bella), theLongsword, "bella sees it on the floor first")

	out, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)
	s.Require().Len(out.Items, 1)
	s.Equal(encounter.TakenItem{Member: alice, Grant: longswordGrant}, out.Items[0])

	s.NotContains(s.floorFor(enc, bella), theLongsword, "the thing is gone for a second member")
	s.NotContains(s.floorFor(enc, alice), theLongsword)
	held, err := enc.HeldProps(&encounter.ViewInput{Member: alice})
	s.Require().NoError(err)
	s.Empty(held, "and nobody carries it: it is no holding")

	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrAlreadyHeld, "a second loot of it is refused")
}

// A counted thing says its count, and the grant is a copy.
func (s *LootPlacedThingSuite) TestACountedThingCarriesItsCount() {
	enc := s.open()
	out, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theArrows})
	s.Require().NoError(err)
	s.Require().Len(out.Items, 1)
	s.Equal(2, out.Items[0].Grant.Count)
	s.True(out.Items[0].Grant.Rulebook)
	s.Empty(out.Items[0].Grant.Item)
}

// The looted beat reaches everyone present and names the prop and the item.
func (s *LootPlacedThingSuite) TestTheLootedBeatNamesThePropAndTheItem() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	for _, who := range []encounter.MemberID{alice, bella} {
		beats := beatsOfKindFor(s.T(), enc, who, encounter.BeatLooted)
		s.Require().Len(beats, 1, "%s is told", who)
		s.Equal(map[string]any{
			"beat": "looted", "member": string(alice), "prop": theLongsword, "item": "longsword", "name": "Longsword",
		}, beats[0])
	}
}

// (2) Reach and the probe law.
func (s *LootPlacedThingSuite) TestAMemberOutOfReachIsRefused() {
	enc := s.open()
	s.Require().Greater(enc.Distance(cellAt(0, 6), cellAt(3, 2)), float64(1))

	_, err := enc.Loot(&encounter.LootInput{Member: bella, Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrOutOfRange)
	s.Contains(s.floorFor(enc, alice), theLongsword, "a refusal changes nothing")

	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err, "the same thing is taken by the one beside it: the refusal was about reach")
}

func (s *LootPlacedThingSuite) TestAnUnseenThingIsRefusedExactlyAsHoldRefusesAnUnseenId() {
	enc := s.open()

	// The control: a hold of an unseen holdable, so this is about what Hold says.
	_, held := enc.Hold(&encounter.HoldInput{Member: bella, Target: theRing, Range: 99})
	s.Require().ErrorIs(held, encounter.ErrNoProp)

	_, looted := enc.Loot(&encounter.LootInput{Member: bella, Target: theGem, Range: 99})
	s.Require().ErrorIs(looted, encounter.ErrNoProp, "the same sentinel Hold answers an unseen id with")

	_, invented := enc.Loot(&encounter.LootInput{Member: bella, Target: "no-such-thing", Range: 99})
	s.Require().ErrorIs(invented, encounter.ErrNoProp, "an id that names nothing earns the same sentinel")
	s.Require().ErrorIs(invented, encounter.ErrNotMember, "and keeps the refusal a loot of a non-member always had")
	s.Equal(
		strings.Replace(invented.Error(), "no-such-thing", "«id»", 1),
		strings.Replace(looted.Error(), theGem, "«id»", 1),
		"the two are the same sentence, so a guess learns nothing")
	s.NotContains(looted.Error(), "item", "and the sentence says nothing of what the thing is")
	s.NotContains(looted.Error(), "reach")
	s.NotContains(looted.Error(), "range")
}

// A prop that is no item says so, once it is seen; a held-in-the-hand holdable
// is not an item either.
func (s *LootPlacedThingSuite) TestAPropThatIsNoItemIsRefusedByName() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theVase, Range: 9})
	s.Require().ErrorIs(err, encounter.ErrNotAnItem)
	s.Contains(s.floorFor(enc, alice), theVase, "and it is still on the floor")
}

// (3) Save, restore and departure.
func (s *LootPlacedThingSuite) TestALootedThingStaysGoneAcrossASaveAndNobodyCarriesIt() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	back := s.reload(enc)
	s.NotContains(s.floorFor(back, bella), theLongsword, "the loaded run still has it off the floor")
	held, err := back.HeldProps(&encounter.ViewInput{Member: alice})
	s.Require().NoError(err)
	s.Empty(held)
	_, err = back.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrAlreadyHeld, "and it cannot be taken twice")

	// The same bytes the loaded run writes: the loot is the journal's, not a field of the run.
	first, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	second, err := json.Marshal(back.ToData())
	s.Require().NoError(err)
	s.JSONEq(string(first), string(second))
}

func (s *LootPlacedThingSuite) TestTheLooterLeavingDropsNothing() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	_, err = enc.Exit(&encounter.ExitInput{Member: alice})
	s.Require().NoError(err)

	s.Empty(beatsOfKindFor(s.T(), enc, bella, encounter.BeatDropped), "nothing was carried, so nothing is put down")
	s.NotContains(s.floorFor(enc, bella), theLongsword, "and it did not come back to the floor")
}

// (4) A body's loot hands nothing of a looted thing on.
func (s *LootPlacedThingSuite) TestAThingTakenOffTheFloorIsNotOnAnyBody() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	held, err := enc.HeldProps(&encounter.ViewInput{Member: bella})
	s.Require().NoError(err)
	s.Empty(held)
}

// The refusals about the looter are a body loot's.
func (s *LootPlacedThingSuite) TestTheLooterIsJudgedAsForABody() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: "ghost", Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrNotMember)
	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword, Range: -1})
	s.Require().ErrorIs(err, encounter.ErrBadReach)
	_, err = enc.Loot(nil)
	s.Require().ErrorIs(err, encounter.ErrNilInput)

	_, err = enc.End(&encounter.EndInput{Ending: "withdrawn"})
	s.Require().NoError(err)
	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrClosed)
}

// A grant nobody could author on purpose is refused when the field is built.
func (s *LootPlacedThingSuite) TestAMalformedRulebookGrantIsRefusedAtConstruction() {
	for name, grant := range map[string]encounter.ItemGrant{
		"a rulebook item with a block":  {ID: "longsword", Rulebook: true, Item: json.RawMessage(`{"name":"x"}`)},
		"a rulebook item counted below": {ID: "arrows-20", Rulebook: true, Count: -1},
		"a custom item with a count":    {ID: "cloak", Item: json.RawMessage(`{"name":"Cloak"}`), Count: 2},
	} {
		s.Run(name, func() {
			field := s.hall()
			field.Placed[0].Item = &grant
			_, err := encounter.NewEncounter(&encounter.SetupInput{
				Field:        field,
				Members:      []encounter.MemberInput{{ID: alice, Kind: encounter.KindPlayer, Position: authoredAt(2, 2)}},
				Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
				Capabilities: s.capabilities(),
			})
			s.Require().ErrorIs(err, encounter.ErrNoField)
		})
	}
}
