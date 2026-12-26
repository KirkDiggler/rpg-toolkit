// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// conditions_given_test.go covers a sighting row's Given: what a condition
// was given with, carried opaquely beside its key so a reader can give it
// again. A changed Given is a changed sighting; an empty one encodes as a
// bare key did; the key, and so an address, never carries it.

// givenFire and givenCold are two Givens of one condition, as canonical JSON.
const (
	givenFire = `{"type":"fire"}`
	givenCold = `{"type":"cold"}`
)

// givenRow is a seen row of faerie fire from the cleric, given with given.
func givenRow(given string) encounter.SeenStatus {
	return encounter.SeenStatus{
		StatusKey: encounter.StatusKey{StatusRef: faerieFire, Link: clericSource}, Given: given,
	}
}

// givenRows is an observed set of rows.
func givenRows(rows ...encounter.SeenStatus) *encounter.StatusSet {
	return &encounter.StatusSet{Statuses: append([]encounter.SeenStatus{}, rows...)}
}

// givenKeySuite is a sighting row's Given, on its own and through a sighting.
type givenKeySuite struct {
	suite.Suite
	sightings *sightingConditionsSuite
}

func TestGivenKeySuite(t *testing.T) {
	suite.Run(t, new(givenKeySuite))
}

func (s *givenKeySuite) SetupTest() {
	s.sightings = &sightingConditionsSuite{}
	s.sightings.SetT(s.T())
	s.sightings.SetupTest()
}

// TestARowWithGivenRoundTrips: the row, and testimony carrying it, encode
// Given beside the key's fields and decode it back unchanged, never parsed.
func (s *givenKeySuite) TestARowWithGivenRoundTrips() {
	row := givenRow(givenFire)
	raw, err := json.Marshal(row)
	s.Require().NoError(err)
	s.JSONEq(`{"status_ref":"`+faerieFire+`","link":"cleric","given":"{\"type\":\"fire\"}"}`, string(raw))
	var back encounter.SeenStatus
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(row, back)

	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State: encounter.LocationKnown, Statuses: givenRows(row),
	})
	s.Require().NoError(err)
	testimony, ok := encounter.DecodeSightTestimony(payload)
	s.Require().True(ok)
	s.Equal(givenRows(row), testimony.Statuses)
}

// TestAnEmptyGivenEncodesAsBefore: a row with nothing given, alone and in
// testimony, encodes exactly as a bare key did, and testimony a build before
// Given wrote decodes to rows with nothing given.
func (s *givenKeySuite) TestAnEmptyGivenEncodesAsBefore() {
	raw, err := json.Marshal(givenRow(""))
	s.Require().NoError(err)
	key, err := json.Marshal(givenRow("").StatusKey)
	s.Require().NoError(err)
	s.Equal(string(key), string(raw))
	s.Equal(`{"status_ref":"`+faerieFire+`","link":"cleric"}`, string(raw))

	old := `{"state":"known","x":0,"y":0,"statuses":[{"status_ref":"` + faerieFire + `","link":"cleric"}]}`
	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State: encounter.LocationKnown, Statuses: givenRows(givenRow("")),
	})
	s.Require().NoError(err)
	s.Equal(old, string(payload))
	testimony, ok := encounter.DecodeSightTestimony([]byte(old))
	s.Require().True(ok)
	s.Equal(givenRows(givenRow("")), testimony.Statuses)
}

// TestTheAddressNeverCarriesGiven: the key, and the address that embeds it,
// have no Given; two rows of one condition with different Givens share one
// key.
func (s *givenKeySuite) TestTheAddressNeverCarriesGiven() {
	fire, cold := givenRow(givenFire), givenRow(givenCold)
	s.NotEqual(fire, cold, "rows differ by what was given")
	s.Equal(fire.StatusKey, cold.StatusKey, "the key names the condition alone")

	address, err := json.Marshal(encounter.StatusAddress{MemberID: goblin, StatusKey: fire.StatusKey})
	s.Require().NoError(err)
	s.Equal(`{"member_id":"`+string(goblin)+`","status_ref":"`+faerieFire+`","link":"cleric"}`, string(address))
}

// immunity is the monster trait a creature can hold more than once, told
// apart by its Given; bladeWard is a status two casters can each give.
const (
	immunity  = "dnd5e:monster_traits:immunity"
	bladeWard = "dnd5e:statuses:blade_ward"
)

// TestTheSameStatusHeldTwiceIsSeenTwice: the animated armor's two
// immunities (one trait, no source, poison and psychic given) launch and
// are both seen, in the order held; reported twice with nothing to tell
// them apart (a sheet that carries no Given), both rows are still seen.
func (s *givenKeySuite) TestTheSameStatusHeldTwiceIsSeenTwice() {
	poison := encounter.SeenStatus{StatusKey: encounter.StatusKey{StatusRef: immunity}, Given: `{"type":"poison"}`}
	psychic := encounter.SeenStatus{StatusKey: encounter.StatusKey{StatusRef: immunity}, Given: `{"type":"psychic"}`}
	bare := encounter.SeenStatus{StatusKey: encounter.StatusKey{StatusRef: immunity}}
	for name, held := range map[string]*encounter.StatusSet{
		"told apart by Given": givenRows(poison, psychic),
		"alike":               givenRows(bare, bare),
	} {
		table := &conditionTable{held: map[encounter.MemberID]*encounter.StatusSet{goblin: held, bob: heldSet()}}
		enc, err := encounter.NewEncounter(s.sightings.setup(table))
		s.Require().NoError(err, "%s: the creature launches", name)
		g, ok := s.sightings.observed(enc, goblin)
		s.Require().True(ok, name)
		s.Equal(held, g.Statuses, "%s: both holdings are seen", name)

		payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{State: encounter.LocationKnown, Statuses: held})
		s.Require().NoError(err, name)
		back, ok := encounter.DecodeSightTestimony(payload)
		s.Require().True(ok, "%s: testimony holding both decodes", name)
		s.Equal(held, back.Statuses, name)
	}
}

// TestTwoCastersBladeWardsAreSeenAndEachEndsOnItsOwn: the goblin holds a
// Blade Ward from the cleric and one from the druid, each under its own
// link and given by its own caster: both are seen. The druid's ends; the
// next refresh sees the cleric's alone, and a save and load keeps it.
func (s *givenKeySuite) TestTwoCastersBladeWardsAreSeenAndEachEndsOnItsOwn() {
	cleric := encounter.SeenStatus{StatusKey: encounter.StatusKey{StatusRef: bladeWard, Link: "ward-cleric"}, Given: `{"giver":"cleric"}`}
	druid := encounter.SeenStatus{StatusKey: encounter.StatusKey{StatusRef: bladeWard, Link: "ward-druid"}, Given: `{"giver":"druid"}`}
	s.sightings.table.held[goblin] = givenRows(cleric, druid)
	s.sightings.recheck(goblin)
	g, ok := s.sightings.observed(s.sightings.enc, goblin)
	s.Require().True(ok)
	s.Equal(givenRows(cleric, druid), g.Statuses, "both wards are seen")

	s.sightings.table.held[goblin] = givenRows(cleric)
	s.sightings.recheck(goblin)
	g, ok = s.sightings.observed(s.sightings.enc, goblin)
	s.Require().True(ok)
	s.Equal(givenRows(cleric), g.Statuses, "the druid's ended; the cleric's stands")

	raw, err := json.Marshal(s.sightings.enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := encounter.LoadEncounter(s.sightings.loadInput(data, s.sightings.table))
	s.Require().NoError(err)
	g, ok = s.sightings.observed(loaded, goblin)
	s.Require().True(ok)
	s.Equal(givenRows(cleric), g.Statuses)
}

// TestASightingCarriesGivenInTheOrderReported: rows keep the order the
// rulebook reported, each with its own Given.
func (s *givenKeySuite) TestASightingCarriesGivenInTheOrderReported() {
	bolt := encounter.SeenStatus{
		StatusKey: encounter.StatusKey{StatusRef: guidingBolt, Link: clericSource}, Given: givenCold,
	}
	s.sightings.table.held[goblin] = givenRows(bolt, givenRow(givenFire))
	s.sightings.recheck(goblin)
	g, ok := s.sightings.observed(s.sightings.enc, goblin)
	s.Require().True(ok)
	s.Equal(givenRows(bolt, givenRow(givenFire)), g.Statuses)
}

// TestAChangedGivenIsAChangedSighting: the same condition given again with
// a different Given is seen at the next refresh, and survives a save and
// load.
func (s *givenKeySuite) TestAChangedGivenIsAChangedSighting() {
	s.sightings.table.held[goblin] = givenRows(givenRow(givenFire))
	s.sightings.recheck(goblin)
	s.sightings.table.held[goblin] = givenRows(givenRow(givenCold))
	s.sightings.recheck(goblin)

	want := givenRows(givenRow(givenCold))
	g, ok := s.sightings.observed(s.sightings.enc, goblin)
	s.Require().True(ok)
	s.Equal(want, g.Statuses)

	raw, err := json.Marshal(s.sightings.enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := encounter.LoadEncounter(s.sightings.loadInput(data, s.sightings.table))
	s.Require().NoError(err)
	g, ok = s.sightings.observed(loaded, goblin)
	s.Require().True(ok)
	s.Equal(want, g.Statuses)
}
