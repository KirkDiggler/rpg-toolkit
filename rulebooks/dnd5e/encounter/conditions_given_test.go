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
func givenRow(given string) encounter.SeenCondition {
	return encounter.SeenCondition{
		ConditionKey: encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource}, Given: given,
	}
}

// givenRows is an observed set of rows.
func givenRows(rows ...encounter.SeenCondition) *encounter.ConditionSet {
	return &encounter.ConditionSet{Conditions: append([]encounter.SeenCondition{}, rows...)}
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
	s.JSONEq(`{"condition_ref":"`+faerieFire+`","source_id":"cleric","given":"{\"type\":\"fire\"}"}`, string(raw))
	var back encounter.SeenCondition
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(row, back)

	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State: encounter.LocationKnown, Conditions: givenRows(row),
	})
	s.Require().NoError(err)
	testimony, ok := encounter.DecodeSightTestimony(payload)
	s.Require().True(ok)
	s.Equal(givenRows(row), testimony.Conditions)
}

// TestAnEmptyGivenEncodesAsBefore: a row with nothing given, alone and in
// testimony, encodes exactly as a bare key did, and testimony a build before
// Given wrote decodes to rows with nothing given.
func (s *givenKeySuite) TestAnEmptyGivenEncodesAsBefore() {
	raw, err := json.Marshal(givenRow(""))
	s.Require().NoError(err)
	key, err := json.Marshal(givenRow("").ConditionKey)
	s.Require().NoError(err)
	s.Equal(string(key), string(raw))
	s.Equal(`{"condition_ref":"`+faerieFire+`","source_id":"cleric"}`, string(raw))

	old := `{"state":"known","x":0,"y":0,"conditions":[{"condition_ref":"` + faerieFire + `","source_id":"cleric"}]}`
	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State: encounter.LocationKnown, Conditions: givenRows(givenRow("")),
	})
	s.Require().NoError(err)
	s.Equal(old, string(payload))
	testimony, ok := encounter.DecodeSightTestimony([]byte(old))
	s.Require().True(ok)
	s.Equal(givenRows(givenRow("")), testimony.Conditions)
}

// TestTheAddressNeverCarriesGiven: the key, and the address that embeds it,
// have no Given; two rows of one condition with different Givens share one
// key.
func (s *givenKeySuite) TestTheAddressNeverCarriesGiven() {
	fire, cold := givenRow(givenFire), givenRow(givenCold)
	s.NotEqual(fire, cold, "rows differ by what was given")
	s.Equal(fire.ConditionKey, cold.ConditionKey, "the key names the condition alone")

	address, err := json.Marshal(encounter.ConditionAddress{MemberID: goblin, ConditionKey: fire.ConditionKey})
	s.Require().NoError(err)
	s.Equal(`{"member_id":"`+string(goblin)+`","condition_ref":"`+faerieFire+`","source_id":"cleric"}`, string(address))
}

// TestOneKeyTwiceIsRefusedWhateverItsGiven: within one set the key alone
// must not repeat, so one condition reported twice with different Givens is
// refused, as a repeated key always was.
func (s *givenKeySuite) TestOneKeyTwiceIsRefusedWhateverItsGiven() {
	s.sightings.table.held[goblin] = givenRows(givenRow(givenCold), givenRow(givenFire))
	_, err := s.sightings.enc.Recheck(&encounter.RecheckInput{Members: []encounter.MemberID{goblin}})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
}

// TestASightingCarriesGivenInTheOrderReported: rows keep the order the
// rulebook reported, each with its own Given.
func (s *givenKeySuite) TestASightingCarriesGivenInTheOrderReported() {
	bolt := encounter.SeenCondition{
		ConditionKey: encounter.ConditionKey{ConditionRef: guidingBolt, SourceID: clericSource}, Given: givenCold,
	}
	s.sightings.table.held[goblin] = givenRows(bolt, givenRow(givenFire))
	s.sightings.recheck(goblin)
	g, ok := s.sightings.observed(s.sightings.enc, goblin)
	s.Require().True(ok)
	s.Equal(givenRows(bolt, givenRow(givenFire)), g.Conditions)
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
	s.Equal(want, g.Conditions)

	raw, err := json.Marshal(s.sightings.enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := encounter.LoadEncounter(s.sightings.loadInput(data, s.sightings.table))
	s.Require().NoError(err)
	g, ok = s.sightings.observed(loaded, goblin)
	s.Require().True(ok)
	s.Equal(want, g.Conditions)
}
