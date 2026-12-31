// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// area_words_test.go holds rpg-project#2071's encounter half: every area
// membership that ends is told with words. Walking out, and an area removed
// for no stated reason, are this module's own facts (geometry), worded here
// in the clause voice an ending's words read in; an area removed for a
// reason is the remover's, whose words ride beside its reason, opaque.

import (
	"encoding/json"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// endedWordsAbout is the words on every membership ending about member, as
// member's own story tells it.
func (s *EncounterAnswersSuite) endedWordsAbout(enc *encounter.Encounter, member encounter.MemberID) []string {
	s.T().Helper()
	var out []string
	for _, told := range s.tellingsAbout(enc, member) {
		if told.kind != string(encounter.ResultStatusEnded) {
			continue
		}
		var beat struct {
			Result struct {
				Description string `json:"description"`
			} `json:"result"`
		}
		s.Require().NoError(json.Unmarshal([]byte(told.raw), &beat))
		out = append(out, told.reason+": "+beat.Result.Description)
	}
	return out
}

// insideFog is the encounter with a member, "centre", standing in the fog.
func (s *EncounterAnswersSuite) insideFog() *encounter.Encounter {
	data := validEncounterData()
	data.Members = append(data.Members,
		encounter.MemberData{ID: "centre", Kind: encounter.KindPlayer, Cell: &encounter.PositionData{X: 4, Y: 1}})
	data.EverMembers = append(data.EverMembers, "centre")
	enc := s.loadData(data)
	s.Require().NoError(enc.AddSightArea(fogAt(spatial.Position{X: 4, Y: 1})))
	return enc
}

// Door: Step. Walking out of an area is this module's own fact: no rule
// ends it, the area stays. It is told in this module's own words.
func (s *EncounterAnswersSuite) TestAWalkOutIsToldInItsOwnWords() {
	enc := s.loadData(validEncounterData())
	s.Require().NoError(enc.AddSightArea(fogAt(spatial.Position{X: 4, Y: 1})))
	for _, cell := range []spatial.Position{{X: 2, Y: 1}, {X: 3, Y: 1}, {X: 2, Y: 1}} {
		_, err := enc.Step(&encounter.StepInput{Member: "p1", To: cell})
		s.Require().NoError(err)
	}
	s.Equal([]string{"left area: its holder walked out of it"}, s.endedWordsAbout(enc, "p1"))
}

// Door: RemoveSightArea, no reason named. All this module knows is that the
// area went away, which is its own fact, worded here.
func (s *EncounterAnswersSuite) TestAnAreaRemovedForNoStatedReasonIsToldInItsOwnWords() {
	enc := s.insideFog()
	removed, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster"})
	s.Require().NoError(err)
	s.Require().True(removed)
	s.Equal([]string{"area ended: its area went away"}, s.endedWordsAbout(enc, "centre"))
}

// Door: RemoveSightArea, a reason named. The cause is the remover's (its
// time ran out, a place closed, a concentration broke): its words ride
// beside its reason, carried as given and never read here.
func (s *EncounterAnswersSuite) TestAnAreaRemovedForAReasonCarriesItsRemoversWords() {
	enc := s.insideFog()
	removed, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{
		SourceID: "caster", Reason: "expired", Description: "its time ran out",
	})
	s.Require().NoError(err)
	s.Require().True(removed)
	s.Equal([]string{"expired: its time ran out"}, s.endedWordsAbout(enc, "centre"))

	again := s.insideFog()
	_, err = again.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster", Reason: "expired"})
	s.Require().NoError(err, "words are allowed, not yet required")
	s.Equal([]string{"expired: "}, s.endedWordsAbout(again, "centre"), "a reason with no words is told without any")
}

// Door: RemoveSightArea. Words with no reason are refused: they would stand
// beside no id. The area stays open and nothing is told.
func (s *EncounterAnswersSuite) TestWordsWithNoReasonAreRefused() {
	enc := s.insideFog()
	removed, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster", Description: "its time ran out"})
	s.Require().ErrorIs(err, encounter.ErrInvalidData)
	s.ErrorContains(err, "description")
	s.False(removed)
	s.Empty(s.endedWordsAbout(enc, "centre"), "nothing is told")
	still, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster"})
	s.Require().NoError(err)
	s.True(still, "the area is still open")
}

// --- per observer ---

// fogOn is a told area over alice and bob, above the wall billy is behind.
func fogOn() *encounter.SightAreaInput {
	return &encounter.SightAreaInput{
		ID: "fog", SourceID: "caster", Center: spatial.Position{X: 6, Y: 2}, RadiusFeet: 5,
		Ref: "dnd5e:spells:fog-cloud", Told: "In Fog",
	}
}

// fogEnded opens the fog over alice and bob and ends it for expired, with
// its words when words is set, and is every member's View and story.
func (s *SessionVerbsSuite) fogEnded(words bool) map[encounter.MemberID]string {
	enc := s.freeRoam()
	s.Require().NoError(enc.AddSightArea(fogOn()))
	end := &encounter.RemoveSightAreaInput{SourceID: "caster", Reason: "expired"}
	if words {
		end.Description = "its time ran out"
	}
	removed, err := enc.RemoveSightArea(end)
	s.Require().NoError(err)
	s.Require().True(removed)
	return s.everyMemberSees(enc)
}

// TestWhoIsNotToldTheAreaEndedIsToldNoneOfItsWords: an area's ending's
// words ride its membership beats and nothing else. Alice and bob, in the
// fog, are told it ended in its words; billy, behind the wall, is told none
// of it: his View and story are byte-identical with the words set or not.
func (s *SessionVerbsSuite) TestWhoIsNotToldTheAreaEndedIsToldNoneOfItsWords() {
	plain := s.fogEnded(false)
	worded := s.fogEnded(true)

	for _, member := range []encounter.MemberID{alice, bob} {
		s.Contains(worded[member], "its time ran out", "%s is told the fog's ending in its words", member)
		s.NotContains(plain[member], "its time ran out")
	}
	s.Equal(plain[billy], worded[billy], "billy, not told the fog ended, sees the same bytes")
	s.NotContains(worded[billy], "its time ran out")
}

// TestWhoDoesNotSeeTheWalkOutIsToldNoneOfIt: alice walks out of the fog
// and is told it in this module's words. Bob, in the fog, has lost sight of
// her, and billy is behind the wall: neither is told any of it.
func (s *SessionVerbsSuite) TestWhoDoesNotSeeTheWalkOutIsToldNoneOfIt() {
	enc := s.freeRoam()
	s.Require().NoError(enc.AddSightArea(fogOn()))
	for _, x := range []float64{7, 8, 9, 10} {
		_, err := enc.Step(&encounter.StepInput{Member: alice, To: spatial.Position{X: x, Y: 2}})
		s.Require().NoError(err)
	}

	sees := s.everyMemberSees(enc)
	s.Contains(sees[alice], "its holder walked out of it")
	s.NotContains(sees[bob], "walked out", "bob, in the fog, does not see her go")
	s.NotContains(sees[billy], "walked out")
}

// TestASavedAreaEndingLoadsAndTellsTheSameStory: a record holding an
// area's ending's words, saved and loaded, tells every member the same.
func (s *SessionVerbsSuite) TestASavedAreaEndingLoadsAndTellsTheSameStory() {
	enc := s.freeRoam()
	s.Require().NoError(enc.AddSightArea(fogOn()))
	_, err := enc.RemoveSightArea(&encounter.RemoveSightAreaInput{SourceID: "caster", Reason: "expired", Description: "its time ran out"})
	s.Require().NoError(err)

	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	sheets := sheetFacts{}
	for _, id := range []encounter.MemberID{alice, bob, billy} {
		sheets[id] = encounter.SheetFacts{SpeedFeet: 30}
	}
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: sessionVerbsCapabilities(sheets)})
	s.Require().NoError(err)
	before, after := s.everyMemberSees(enc), s.everyMemberSees(loaded)
	s.Equal(before, after)
	s.True(strings.Contains(after[alice], "its time ran out"), "the words survive the save")
}
