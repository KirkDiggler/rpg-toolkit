// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// conditions_given_test.go covers a key's Given: what a condition was given
// with, carried opaquely so a reader can give it again from a sighting. It is
// part of the key's identity, and an empty one encodes as before it existed.

// givenFire and givenCold are two Givens of one condition, as canonical JSON.
const (
	givenFire = `{"type":"fire"}`
	givenCold = `{"type":"cold"}`
)

// givenKeySuite is the key's Given, on its own and through a sighting.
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

// TestAKeyWithGivenRoundTrips: the key, and testimony carrying it, encode
// Given and decode it back unchanged, never parsed.
func (s *givenKeySuite) TestAKeyWithGivenRoundTrips() {
	key := encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenFire}
	raw, err := json.Marshal(key)
	s.Require().NoError(err)
	s.JSONEq(`{"condition_ref":"`+faerieFire+`","source_id":"cleric","given":"{\"type\":\"fire\"}"}`, string(raw))
	var back encounter.ConditionKey
	s.Require().NoError(json.Unmarshal(raw, &back))
	s.Equal(key, back)

	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State: encounter.LocationKnown, Conditions: heldSet(key),
	})
	s.Require().NoError(err)
	testimony, ok := encounter.DecodeSightTestimony(payload)
	s.Require().True(ok)
	s.Equal(heldSet(key), testimony.Conditions)
}

// TestAnEmptyGivenEncodesAsBefore: a key with nothing given, alone and in
// testimony, encodes exactly as it did before Given existed.
func (s *givenKeySuite) TestAnEmptyGivenEncodesAsBefore() {
	raw, err := json.Marshal(encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource})
	s.Require().NoError(err)
	s.Equal(`{"condition_ref":"`+faerieFire+`","source_id":"cleric"}`, string(raw))

	payload, err := encounter.EncodeSightTestimony(encounter.SightTestimony{
		State:      encounter.LocationKnown,
		Conditions: heldSet(encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource}),
	})
	s.Require().NoError(err)
	s.Equal(`{"state":"known","x":0,"y":0,"conditions":[{"condition_ref":"`+faerieFire+`","source_id":"cleric"}]}`,
		string(payload))

	address, err := json.Marshal(encounter.ConditionAddress{
		MemberID: goblin, ConditionKey: encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource},
	})
	s.Require().NoError(err)
	s.Equal(`{"member_id":"`+string(goblin)+`","condition_ref":"`+faerieFire+`","source_id":"cleric"}`, string(address))
}

// TestGivenIsPartOfTheKeysIdentity: keys differing only in Given are
// different keys, as values and as map keys.
func (s *givenKeySuite) TestGivenIsPartOfTheKeysIdentity() {
	fire := encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenFire}
	cold := encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenCold}
	bare := encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource}
	s.NotEqual(fire, cold)
	s.NotEqual(fire, bare)
	s.Equal(fire, encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenFire})

	keys := map[encounter.ConditionKey]bool{fire: true, cold: true, bare: true}
	s.Len(keys, 3, "three keys, three entries")
}

// TestASightingCarriesGivenInTheOrderReported: one condition given twice
// with different Givens is two facts, carried in the order reported; the
// same key twice, Given and all, is still refused.
func (s *givenKeySuite) TestASightingCarriesGivenInTheOrderReported() {
	fire := encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenFire}
	cold := encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenCold}
	s.sightings.table.held[goblin] = heldSet(cold, fire)
	s.sightings.recheck(goblin)
	g, ok := s.sightings.observed(s.sightings.enc, goblin)
	s.Require().True(ok)
	s.Equal(heldSet(cold, fire), g.Conditions)

	s.sightings.table.held[goblin] = heldSet(fire, fire)
	_, err := s.sightings.enc.Recheck(&encounter.RecheckInput{Members: []encounter.MemberID{goblin}})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
}

// TestAChangedGivenIsAChangedSighting: the same condition re-given with a
// different Given is seen at the next refresh, and survives a save and load.
func (s *givenKeySuite) TestAChangedGivenIsAChangedSighting() {
	s.sightings.table.held[goblin] = heldSet(
		encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenFire})
	s.sightings.recheck(goblin)
	s.sightings.table.held[goblin] = heldSet(
		encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenCold})
	s.sightings.recheck(goblin)

	want := heldSet(encounter.ConditionKey{ConditionRef: faerieFire, SourceID: clericSource, Given: givenCold})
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
