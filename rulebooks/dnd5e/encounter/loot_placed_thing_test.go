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
	theReserved  = "reserved-coin"
	theOrc       = "orc"
	cora         = encounter.MemberID("cora")
)

// longswordGrant names a rulebook thing by full ref, with no authored block.
var longswordGrant = encounter.ItemGrant{ID: "dnd5e:weapons:longsword", Name: "Longsword"}

// arrowsGrant is a counted rulebook thing.
var arrowsGrant = encounter.ItemGrant{ID: "dnd5e:equipment:arrows-20", Name: "Arrows (20)", Count: 2}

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
	reservedGrant, longswordGrantCopy := longswordGrant, longswordGrant
	reservedGrant.ID, reservedGrant.Name = "dnd5e:equipment:coin", "Coin"
	gem.ID, gem.Name = "dnd5e:equipment:gem", "Gem"
	ring.ID, ring.Name = "dnd5e:equipment:ring", "Ring"

	return encounter.FieldInput{
		Canvas:  openAir(),
		Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 7, 7)},
		Placed: []encounter.PlacedPropInput{
			{ID: theLongsword, Placement: at(3, 2), Item: &sword},
			{ID: theArrows, Placement: at(2, 3), Item: &arrows},
			{ID: theVase, Placement: at(4, 4)},
			{ID: theGem, Placement: at(6, 6), Item: &gem},
			{ID: theRing, Placement: at(6, 5), Holdable: true},
			// Reserved: waiting on a fact nobody can teach yet, so it is on no floor.
			{ID: theReserved, Placement: at(5, 5), Item: &reservedGrant, Arrives: encounter.TriggerFact{Fact: "never"}},
			// A prop whose id is also a member's: a loot of that id is the body's.
			{ID: string(bella), Placement: at(1, 1), Item: &longswordGrantCopy},
		},
		Intel: []encounter.IntelRecord{{ID: "unreachable-note", Reveals: encounter.RevealTargets{Fact: "never"}}},
		Concealments: []encounter.ConcealmentInput{{
			ID: "secret", Checks: vaultCheck(), Props: []encounter.PropID{theGem, theRing},
		}},
	}
}

func (s *LootPlacedThingSuite) capabilities() encounter.Capabilities {
	return s.capabilitiesWith(everyoneSeesTheWholeMap{}, zeroSheets{}, everyoneStanding{})
}

// capabilitiesWith is the scene's capabilities with the three a scene most
// often changes: who sees what, what a sheet says, and who is standing.
func (s *LootPlacedThingSuite) capabilitiesWith(
	sight encounter.Sight, sheets encounter.Sheets, standing encounter.Participation,
) encounter.Capabilities {
	return encounter.Capabilities{
		Sight:         sight,
		Equipment:     encounter.UnobservedEquipment{},
		Conditions:    encounter.UnobservedEquipment{},
		Sheets:        sheets,
		Participation: standing,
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
	return s.openWith(s.capabilities())
}

// openWith is open with the capabilities the scene is about, and an orc far
// from both players so a fight can form when the scene asks for one.
func (s *LootPlacedThingSuite) openWith(caps encounter.Capabilities, extra ...encounter.MemberInput) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: s.hall(),
		Members: append([]encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: authoredAt(2, 2)},
			{ID: bella, Kind: encounter.KindPlayer, Position: authoredAt(0, 6)},
		}, extra...),
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Retention:    encounter.RetentionUnbounded,
		Capabilities: caps,
	})
	s.Require().NoError(err)

	return enc
}

func (s *LootPlacedThingSuite) reload(enc *encounter.Encounter) *encounter.Encounter {
	out, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: enc.ToData(), Capabilities: s.capabilities()})
	s.Require().NoError(err)

	return out
}

func (s *LootPlacedThingSuite) requireCurrentPlacement(enc *encounter.Encounter, member encounter.MemberID, id encounter.PropID) {
	s.T().Helper()
	sightings := sightingsByPlacedID(s.T(), enc, member)
	s.Require().Contains(sightings, id)
	s.Require().False(sightings[id].ObservedEmpty)
	s.Require().NotEmpty(sightings[id].CurrentVia)
}

func (s *LootPlacedThingSuite) requireObservedEmpty(enc *encounter.Encounter, member encounter.MemberID, id encounter.PropID) {
	s.T().Helper()
	sightings := sightingsByPlacedID(s.T(), enc, member)
	s.Require().Contains(sightings, id)
	s.Require().True(sightings[id].ObservedEmpty)
}

func (s *LootPlacedThingSuite) requireGone(enc *encounter.Encounter, id encounter.PropID) {
	s.T().Helper()
	atlas, err := enc.Atlas()
	s.Require().NoError(err)
	s.Require().NotContains(placedByID(atlas), id, "the placement is off the floor for everyone")
}

// (1) The positive: an adjacent member who can see it takes the thing.
func (s *LootPlacedThingSuite) TestAnAdjacentMemberLootsAPlacedRulebookItem() {
	enc := s.open()
	s.Require().Equal(float64(1), enc.Distance(cellAt(2, 2), cellAt(3, 2)), "alice stands beside the sword")
	s.requireCurrentPlacement(enc, bella, theLongsword)

	out, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)
	s.Require().Len(out.Items, 1)
	s.Equal(encounter.TakenItem{Member: alice, Grant: longswordGrant}, out.Items[0])

	s.requireObservedEmpty(enc, bella, theLongsword)
	s.requireObservedEmpty(enc, alice, theLongsword)
	s.requireGone(enc, theLongsword)
	held, err := enc.HeldProps(&encounter.ViewInput{Member: alice})
	s.Require().NoError(err)
	s.Empty(held, "and nobody carries it: it is no holding")

	_, err = enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrAlreadyHeld, "a second loot of it is refused")
}

// The ref is the whole identity, even after a save and load before the loot.
func (s *LootPlacedThingSuite) TestAPlacedRulebookItemReturnsItsFullRefAfterReload() {
	raw, err := json.Marshal(s.open().ToData())
	s.Require().NoError(err)
	var saved encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &saved))
	enc, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: saved, Capabilities: s.capabilities()})
	s.Require().NoError(err)
	out, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)
	s.Require().Len(out.Items, 1)
	s.Equal("dnd5e:weapons:longsword", out.Items[0].Grant.ID)
}

// A counted thing says its count, and the grant is a copy.
func (s *LootPlacedThingSuite) TestACountedThingCarriesItsCount() {
	enc := s.open()
	out, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theArrows})
	s.Require().NoError(err)
	s.Require().Len(out.Items, 1)
	s.Equal(2, out.Items[0].Grant.Count)
	ref, ok := out.Items[0].Grant.Ref()
	s.Require().True(ok)
	s.Equal("dnd5e:equipment:arrows-20", ref.String())
	s.Empty(out.Items[0].Grant.Item)
}

// The looted beat reaches those who saw it and names the prop and the item.
func (s *LootPlacedThingSuite) TestTheLootedBeatNamesThePropAndTheItem() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	for _, who := range []encounter.MemberID{alice} {
		beats := beatsOfKindFor(s.T(), enc, who, encounter.BeatLooted)
		s.Require().Len(beats, 1, "%s is told", who)
		s.Equal(map[string]any{
			"beat": "looted", "member": string(alice), "prop": theLongsword, "item": "dnd5e:weapons:longsword", "name": "Longsword",
		}, beats[0])
	}
}

// (2) Reach and the probe law.
func (s *LootPlacedThingSuite) TestAMemberOutOfReachIsRefused() {
	enc := s.open()
	s.Require().Greater(enc.Distance(cellAt(0, 6), cellAt(3, 2)), float64(1))

	_, err := enc.Loot(&encounter.LootInput{Member: bella, Target: theLongsword})
	s.Require().ErrorIs(err, encounter.ErrOutOfRange)
	s.requireCurrentPlacement(enc, alice, theLongsword) // A refusal changes nothing.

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
	atlas, err := enc.AtlasFor(alice)
	s.Require().NoError(err)
	s.Contains(placedByID(atlas), theVase, "fixed scenery is still on the floor")
}

// (3) Save, restore and departure.
func (s *LootPlacedThingSuite) TestALootedThingStaysGoneAcrossASaveAndNobodyCarriesIt() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	back := s.reload(enc)
	s.requireObservedEmpty(back, bella, theLongsword)
	s.requireGone(back, theLongsword)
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
	s.requireObservedEmpty(enc, bella, theLongsword)
	s.requireGone(enc, theLongsword)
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
		"a rulebook item with a block":  {ID: "dnd5e:weapons:longsword", Item: json.RawMessage(`{"name":"x"}`)},
		"a rulebook item counted below": {ID: "dnd5e:equipment:arrows-20", Count: -1},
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

// THE PROBE LAW HOLDS FOR A LOOTER WHO CANNOT ACT (review of #3069): an id the
// member has not been shown is refused as an id that names nothing BEFORE
// anything that depends on the looter's own state, so a sleeper cannot tell a
// reserved or unseen prop from a nonexistent id.
func (s *LootPlacedThingSuite) TestTheUnseenGateComesBeforeWhatTheLooterIsAble() {
	sheets := sheetFacts{alice: {}, bella: {CannotAct: asleep}}
	blind := &toggledSight{blind: map[encounter.MemberID]bool{bella: true}}

	s.Run("positive first: a sleeper who sees the thing is told they cannot act", func() {
		enc := s.openWith(s.capabilitiesWith(everyoneSeesTheWholeMap{}, sheets, everyoneStanding{}))
		_, err := enc.Loot(&encounter.LootInput{Member: bella, Target: theLongsword, Range: 99})
		s.Require().ErrorIs(err, encounter.ErrCannotAct)
	})

	for name, caps := range map[string]encounter.Capabilities{
		"a sleeper who sees everything":    s.capabilitiesWith(everyoneSeesTheWholeMap{}, sheets, everyoneStanding{}),
		"a sleeper who can see nothing":    s.capabilitiesWith(blind, sheets, everyoneStanding{}),
		"a waking member who sees nothing": s.capabilitiesWith(blind, zeroSheets{}, everyoneStanding{}),
		"a waking member who sees all":     s.capabilities(),
	} {
		s.Run(name, func() {
			enc := s.openWith(caps)
			_, invented := enc.Loot(&encounter.LootInput{Member: bella, Target: "no-such-thing", Range: 99})
			s.Require().ErrorIs(invented, encounter.ErrNoProp)
			want := strings.Replace(invented.Error(), "no-such-thing", "«id»", 1)

			unshown := []string{theGem, theReserved}
			if name == "a sleeper who can see nothing" || name == "a waking member who sees nothing" {
				unshown = append(unshown, theLongsword, theVase)
			}
			for _, id := range unshown {
				_, err := enc.Loot(&encounter.LootInput{Member: bella, Target: encounter.MemberID(id), Range: 99})
				s.Require().ErrorIs(err, encounter.ErrNoProp, id)
				s.Equal(want, strings.Replace(err.Error(), id, "«id»", 1), "%s is refused as an id that names nothing", id)
			}
		})
	}
}

// The `looted` beat goes to those who can see it happen, as Hold's `held` beat
// does: a member with no sight of the prop learns neither its id nor the item.
func (s *LootPlacedThingSuite) TestTheLootedBeatReachesOnlyWhoSawIt() {
	blind := &toggledSight{blind: map[encounter.MemberID]bool{bella: true}}
	enc := s.openWith(s.capabilitiesWith(blind, zeroSheets{}, everyoneStanding{}),
		encounter.MemberInput{ID: cora, Kind: encounter.KindPlayer, Position: authoredAt(3, 3)})

	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: theLongsword})
	s.Require().NoError(err)

	s.Require().Len(beatsOfKindFor(s.T(), enc, alice, encounter.BeatLooted), 1, "the looter saw it")
	s.Require().Len(beatsOfKindFor(s.T(), enc, cora, encounter.BeatLooted), 1, "and so did the one standing beside them")
	for _, beat := range beatsOfKindFor(s.T(), enc, bella, encounter.BeatLooted) {
		s.Failf("a member who saw nothing was told", "%v", beat)
	}
	story, err := enc.Story(&encounter.StoryInput{Audience: bella})
	s.Require().NoError(err)
	for _, entry := range story {
		s.NotContains(string(entry.Payload), theLongsword)
	}
}

// Off the looter's turn in a fight the loot is refused, by the verb's own name.
func (s *LootPlacedThingSuite) TestAPlacedThingCannotBeLootedOffTurn() {
	fight := &downList{}
	enc := s.openWith(s.capabilitiesWith(everyoneSeesTheWholeMap{}, zeroSheets{}, fight),
		encounter.MemberInput{ID: theOrc, Kind: encounter.KindMonster, Position: authoredAt(6, 0)})

	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, clock.Kind, "a player and an orc in one room are a fight")
	active, waiting := alice, bella
	if clock.Active != alice {
		active, waiting = bella, alice
	}

	_, err = enc.Loot(&encounter.LootInput{Member: waiting, Target: theLongsword, Range: 99})
	s.Require().ErrorIs(err, encounter.ErrNotActive)
	s.Contains(err.Error(), "loot:")
	s.requireCurrentPlacement(enc, active, theLongsword)
	_, err = enc.Loot(&encounter.LootInput{Member: active, Target: theLongsword, Range: 99})
	s.Require().NoError(err, "on their own turn the same loot is taken")
}

// A target id that is both a member and a placed prop is the body's.
func (s *LootPlacedThingSuite) TestATargetThatIsAMemberAndAPropTakesTheBodyPath() {
	enc := s.open()
	_, err := enc.Loot(&encounter.LootInput{Member: alice, Target: bella, Range: 99})
	s.Require().ErrorIs(err, encounter.ErrNotDown, "bella is standing: this is the body's refusal")
	s.requireCurrentPlacement(enc, alice, string(bella)) // The prop sharing the ID was not taken.
}
