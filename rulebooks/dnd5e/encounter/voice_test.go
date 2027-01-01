// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// voice_test.go is WHO WOULD HEAR A VOICE, read and not landed
// (rpg-project#1949): [encounter.Encounter.HearsVoiceOf] and
// [encounter.Encounter.VoiceHearers], the two doors of one answer — the one
// a line said now would deliver.
//
// The hall of noise_test.go: rooms a | b | c, a door in each seam on row 5.
// Alice speaks from room a, four cells from door-ab.

const (
	voiceBeside     encounter.MemberID = "beside"
	voiceDoorway    encounter.MemberID = "doorway"
	voiceKeen       encounter.MemberID = "keen"
	voiceDull       encounter.MemberID = "dull"
	voiceDeaf       encounter.MemberID = "deaf"
	voiceFar        encounter.MemberID = "far"
	voiceDown       encounter.MemberID = "down"
	voiceUnnoticing encounter.MemberID = "unnoticing"
	voiceHello                         = "hello"
)

// allStandBut is a participation capability with one member down.
type allStandBut struct{ down encounter.MemberID }

// Assess reports the one member down.
func (a allStandBut) Assess(members []encounter.MemberID) (*encounter.ParticipationAssessment, error) {
	return assessmentFromDown(members, []encounter.MemberID{a.down}), nil
}

type VoiceSuite struct{ suite.Suite }

func TestVoiceSuite(t *testing.T) { suite.Run(t, new(VoiceSuite)) }

// hall is the hall with door-ab as given (door-bc open) and its listeners:
//
//   - beside: room a, next to alice, passive 0;
//   - doorway: room b, just through door-ab, passive 0;
//   - keen (10) and dull (9) and deaf (0): room b, far from the door;
//   - far: room c, passive 15;
//   - down: room a, passive 15, down;
//   - unnoticing: room a, passive 15, its sheet says it cannot notice.
func (s *VoiceSuite) hall(ab encounter.DoorState) *encounter.Encounter {
	sheets := sheetFacts{
		alice:           {SpeedFeet: 30},
		voiceBeside:     {SpeedFeet: 30},
		voiceDoorway:    {SpeedFeet: 30},
		voiceKeen:       {SpeedFeet: 30, PassivePerception: 10},
		voiceDull:       {SpeedFeet: 30, PassivePerception: 9},
		voiceDeaf:       {SpeedFeet: 30},
		voiceFar:        {SpeedFeet: 30, PassivePerception: 15},
		voiceDown:       {SpeedFeet: 30, PassivePerception: 15},
		voiceUnnoticing: {SpeedFeet: 30, PassivePerception: 15, CannotNotice: []string{"Deafened"}},
	}
	beside := at(voiceBeside, encounter.KindMonster, 6, 5)
	beside.Options = []encounter.Option{{ID: voiceHello, Say: "Evening.", Success: []encounter.Answer{{Weight: 1}}}}
	setup := noiseHallSetup(ab, encounter.DoorIsOpen(), sheets, passDriver{},
		at(alice, encounter.KindPlayer, 7, 5), beside,
		at(voiceDoorway, encounter.KindMonster, 11, 5),
		at(voiceKeen, encounter.KindMonster, 15, 1), at(voiceDull, encounter.KindMonster, 15, 8),
		at(voiceDeaf, encounter.KindMonster, 14, 2),
		at(voiceFar, encounter.KindMonster, 25, 8),
		at(voiceDown, encounter.KindMonster, 5, 3), at(voiceUnnoticing, encounter.KindMonster, 4, 3),
	)
	setup.Participation = allStandBut{down: voiceDown}
	enc, err := encounter.NewEncounter(setup)
	s.Require().NoError(err)
	return enc
}

// listeners is every member but alice.
var listeners = []encounter.MemberID{
	voiceBeside, voiceDoorway, voiceKeen, voiceDull, voiceDeaf, voiceFar, voiceDown, voiceUnnoticing,
}

// hears asks HearsVoiceOf of each listener, holding known true and the
// plural door to the same answer.
func (s *VoiceSuite) hears(enc *encounter.Encounter) map[encounter.MemberID]bool {
	hearers, known := enc.VoiceHearers(alice)
	s.Require().True(known)
	out := map[encounter.MemberID]bool{}
	for _, id := range listeners {
		hears, known := enc.HearsVoiceOf(id, alice)
		s.Require().True(known, id)
		s.Equal(slices.Contains(hearers, id), hears, "%s: the two doors are one answer", id)
		out[id] = hears
	}
	return out
}

// Catches a read that is not the voice's rule: in the room the words are
// caught flat (passive 0 included); through an OPEN door within thirty feet
// they carry (passive 0 included); beyond, passive Perception above zero
// against 5, plus 5 a room; a down or unnoticing listener hears nothing.
func (s *VoiceSuite) TestThroughAnOpenDoor() {
	s.Equal(map[encounter.MemberID]bool{
		voiceBeside:     true,  // in the room: the words, no roll
		voiceDoorway:    true,  // the words carry through the open doorway
		voiceKeen:       true,  // 10 beats 5 + 5 for the room
		voiceDull:       false, // 9 does not
		voiceDeaf:       false, // passive 0 notices nothing beyond the words
		voiceFar:        true,  // 15 beats 5 + 5 + 5, two rooms on
		voiceDown:       false, // a body hears nothing
		voiceUnnoticing: false, // cannot notice: perceives nothing
	}, s.hears(s.hall(encounter.DoorIsOpen())))
}

// Catches a closed door that lets the voice through: the words stop at it,
// and it is one more room to notice the voice across.
func (s *VoiceSuite) TestThroughAClosedDoor() {
	heard := s.hears(s.hall(encounter.DoorIsClosed()))
	s.True(heard[voiceBeside], "the room still hears")
	s.False(heard[voiceDoorway], "a closed door stops the words")
	s.False(heard[voiceKeen], "10 does not beat 5 + 5 for the room + 5 for the door")
	s.False(heard[voiceFar], "15 does not beat 20")
}

// Catches a read that drifts from what `say` delivers: a line alice says to
// beside lands the voice on exactly the members the read named, with the
// door open and shut.
func (s *VoiceSuite) TestItAgreesWithWhatALineDelivers() {
	for _, ab := range []encounter.DoorState{encounter.DoorIsOpen(), encounter.DoorIsClosed()} {
		enc := s.hall(ab)
		before := s.hears(enc)
		_, err := enc.Speak(context.Background(), &encounter.SpeakInput{
			Range: speakReach, Actor: alice, Target: voiceBeside, OptionID: voiceHello, Roller: rollsLowest{},
		})
		s.Require().NoError(err)
		for _, id := range listeners {
			_, landed := soundsHeldBy(s.T(), enc, id)[encounter.SoundVoice]
			s.Equal(before[id], landed, "%s: the read and the line agree", id)
		}
		after := s.hears(enc)
		s.Equal(before, after, "reading landed nothing that changes the answer")
	}
}

// Catches a read that writes: asking lands no voice on anybody.
func (s *VoiceSuite) TestReadingLandsNothing() {
	enc := s.hall(encounter.DoorIsOpen())
	s.hears(enc)
	for _, id := range listeners {
		s.NotContains(soundsHeldBy(s.T(), enc, id), encounter.SoundVoice, id)
	}
}

// Catches the speaker left out of her own voice: she hears it, so Song of
// Rest counts the bard without a case for her.
func (s *VoiceSuite) TestTheSpeakerHearsHerself() {
	enc := s.hall(encounter.DoorIsOpen())
	hears, known := enc.HearsVoiceOf(alice, alice)
	s.True(known)
	s.True(hears)
	hearers, _ := enc.VoiceHearers(alice)
	s.Contains(hearers, alice)
}

// Catches an unknown member answered as a known "no": a listener or speaker
// the encounter does not place is unknown.
func (s *VoiceSuite) TestAnUnplacedMemberIsUnknown() {
	enc := s.hall(encounter.DoorIsOpen())
	hears, known := enc.HearsVoiceOf("nobody", alice)
	s.False(hears)
	s.False(known, "no such listener")
	hears, known = enc.HearsVoiceOf(voiceKeen, "nobody")
	s.False(hears)
	s.False(known, "no such speaker")
	hearers, known := enc.VoiceHearers("nobody")
	s.Nil(hearers)
	s.False(known)
}
