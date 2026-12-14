// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

func statusSave(saver encounter.MemberID, roll int, succeeded bool) encounter.SavedToTell {
	source := encounter.SpellIdentity{Ref: "dnd5e:conditions:poisoned", Name: "Poisoned"}
	const ability = "constitution"
	calculation := saveCalculation(source, ability, roll, roll+2)
	calculation.Components[0].Source.SourceID = string(saver)
	return encounter.SavedToTell{Source: source, Save: encounter.CastSave{
		Saver: saver, Ability: ability, Roll: roll, Total: roll + 2, DC: 13,
		Calculation: calculation, Succeeded: succeeded,
	}}
}

func (s *SessionVerbsSuite) TestTellSavedTellsAPassedSave() {
	enc := s.freeRoam()
	passed := statusSave(alice, 14, true)
	passed.Source.Ref = "" // A named source need not have a catalog ref.
	out, err := enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{passed}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 1)
	s.Equal(alice, out.Told[0].Member)
	s.Equal([]encounter.MemberID{alice, bob}, out.Told[0].Audience)

	for _, viewer := range []encounter.MemberID{alice, bob} {
		beats := s.beatsOfKind(enc, viewer, encounter.BeatSaved)
		s.Require().Len(beats, 1, viewer)
		beat := beats[0]
		s.Equal("alice", beat["saver"], viewer)
		s.Equal("constitution", beat["ability"], viewer)
		s.Equal(float64(14), beat["roll"], viewer)
		s.Equal(float64(16), beat["total"], viewer)
		s.Equal(float64(13), beat["dc"], viewer)
		s.Equal(true, beat["succeeded"], viewer)
		s.Equal(map[string]any{"ref": "", "name": "Poisoned"}, beat["source"], viewer)
	}
}

func (s *SessionVerbsSuite) TestTellSavedTellsAFailedSave() {
	enc := s.freeRoam()
	_, err := enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{statusSave(alice, 6, false)}})
	s.Require().NoError(err)

	for _, viewer := range []encounter.MemberID{alice, bob} {
		beats := s.beatsOfKind(enc, viewer, encounter.BeatSaved)
		s.Require().Len(beats, 1, viewer)
		beat := beats[0]
		s.Equal("alice", beat["saver"], viewer)
		s.Equal("constitution", beat["ability"], viewer)
		s.Equal(float64(6), beat["roll"], viewer)
		s.Equal(float64(8), beat["total"], viewer)
		s.Equal(float64(13), beat["dc"], viewer)
		s.Equal(false, beat["succeeded"], viewer)
		s.Equal(map[string]any{"ref": "dnd5e:conditions:poisoned", "name": "Poisoned"}, beat["source"], viewer)
	}
}

func (s *SessionVerbsSuite) TestTellSavedWithholdsASaveAcrossTheWall() {
	enc := s.freeRoam()
	_, err := enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{statusSave(billy, 15, true)}})
	s.Require().NoError(err)
	before := s.beatsOfKind(enc, billy, encounter.BeatSaved)
	s.Require().Len(before, 1)
	s.Require().Equal("billy", before[0]["saver"])

	_, err = enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{statusSave(alice, 6, false)}})
	s.Require().NoError(err)
	s.Equal(before, s.beatsOfKind(enc, billy, encounter.BeatSaved), "Billy still reads only his own save")
}

func (s *SessionVerbsSuite) TestTellSavedRecordKeepsTheStandaloneBeat() {
	enc := s.freeRoam()
	out, err := enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{statusSave(alice, 6, false)}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 1)
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	entries := s.savedEntries(read.Entries)
	s.Require().Len(entries, 1)
	entry := entries[0]
	s.Equal(out.Told[0].Seq, entry.Seq)
	s.Equal([]encounter.MemberID{alice, bob}, entry.Audience)
	s.Equal(map[string]string{"tag": "outcome"}, entry.Tags)

	const want = `{
		"beat":"saved","saver":"alice","ability":"constitution","roll":6,"total":8,"dc":13,"succeeded":false,
		"calculation":{"components":[
			{"source":{"ref":"dnd5e:conditions:poisoned","name":"Poisoned","source_id":"alice"},
			 "dice":{"notation":"1d20","die_size":20,"original_rolls":[6],"final_rolls":[6],"subtotal":6}},
			{"source":{"ref":"dnd5e:abilities:constitution","name":"constitution"},"modifier":2}
		],"total":8},
		"source":{"ref":"dnd5e:conditions:poisoned","name":"Poisoned"}
	}`
	s.JSONEq(want, string(entry.Payload))
	s.T().Logf("failed saved payload: %s", entry.Payload)
}

func (s *SessionVerbsSuite) savedEntries(entries []record.Entry) []record.Entry {
	var saved []record.Entry
	for _, entry := range entries {
		var payload struct {
			Beat string `json:"beat"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &payload))
		if payload.Beat == encounter.BeatSaved {
			saved = append(saved, entry)
		}
	}
	return saved
}

func (s *SessionVerbsSuite) TestTellSavedTellsTwoEntriesInOrderOnceEach() {
	enc := s.freeRoam()
	out, err := enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{
		statusSave(alice, 6, false), statusSave(billy, 15, true),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 2)
	s.Less(out.Told[0].Seq, out.Told[1].Seq)

	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	beats := s.savedEntries(read.Entries)
	s.Require().Len(beats, 2)
	for i, want := range []struct {
		saver    encounter.MemberID
		audience []encounter.MemberID
	}{
		{alice, []encounter.MemberID{alice, bob}},
		{billy, []encounter.MemberID{billy}},
	} {
		var payload struct {
			Saver encounter.MemberID `json:"saver"`
		}
		s.Require().NoError(json.Unmarshal(beats[i].Payload, &payload))
		s.Equal(want.saver, payload.Saver)
		s.Equal(want.audience, beats[i].Audience, "recorded audience for %s's save", want.saver)
		s.Equal(want.saver, out.Told[i].Member)
		s.Equal(want.audience, out.Told[i].Audience, "returned audience for %s's save", want.saver)
		s.Equal(out.Told[i].Seq, beats[i].Seq)
	}
}

func (s *SessionVerbsSuite) TestTellSavedRefusesWithItsReason() {
	input := func(mutate func(*encounter.SavedToTell)) *encounter.TellSavedInput {
		entry := statusSave(alice, 6, false)
		mutate(&entry)
		return &encounter.TellSavedInput{Saved: []encounter.SavedToTell{entry}}
	}
	cases := []struct {
		name   string
		in     *encounter.TellSavedInput
		closed bool
		kind   error
		say    string
	}{
		{name: "nil", kind: encounter.ErrNilInput, say: "tell saved: encounter: nil input"},
		{name: "closed", in: &encounter.TellSavedInput{Saved: []encounter.SavedToTell{statusSave(alice, 6, false)}}, closed: true,
			kind: encounter.ErrClosed, say: "tell saved: encounter: encounter closed"},
		{name: "empty", in: &encounter.TellSavedInput{}, kind: encounter.ErrInvalidData,
			say: "tell saved: nothing saved to tell: encounter: invalid encounter data"},
		{name: "no_saver", in: input(func(p *encounter.SavedToTell) { p.Save.Saver = "" }), kind: encounter.ErrNoMember,
			say: "tell saved: saved[0]: save saver: encounter: no member given"},
		{name: "not_a_member", in: input(func(p *encounter.SavedToTell) { p.Save.Saver = "nobody" }), kind: encounter.ErrNotMember,
			say: `tell saved: saved[0]: save saver "nobody": encounter: not a member`},
		{name: "no_saver_or_source_name", in: input(func(p *encounter.SavedToTell) {
			p.Save.Saver, p.Source.Name = "", ""
		}), kind: encounter.ErrNoMember, say: "tell saved: saved[0]: save saver: encounter: no member given"},
		{name: "not_a_member_or_source_name", in: input(func(p *encounter.SavedToTell) {
			p.Save.Saver, p.Source.Name = "nobody", ""
		}), kind: encounter.ErrNotMember, say: `tell saved: saved[0]: save saver "nobody": encounter: not a member`},
		{name: "no_source_name", in: input(func(p *encounter.SavedToTell) { p.Source.Name = "" }), kind: encounter.ErrInvalidData,
			say: `tell saved: saved[0] on "alice" has no source name to tell: encounter: invalid encounter data`},
		{name: "no_ability", in: input(func(p *encounter.SavedToTell) { p.Save.Ability = "" }), kind: encounter.ErrInvalidData,
			say: "tell saved: saved[0]: save ability: encounter: invalid encounter data"},
		{name: "roll_below_d20", in: input(func(p *encounter.SavedToTell) { p.Save.Roll = 0 }), kind: encounter.ErrInvalidData,
			say: "tell saved: saved[0]: save roll 0 is not a d20: encounter: invalid encounter data"},
		{name: "roll_above_d20", in: input(func(p *encounter.SavedToTell) { p.Save.Roll = 21 }), kind: encounter.ErrInvalidData,
			say: "tell saved: saved[0]: save roll 21 is not a d20: encounter: invalid encounter data"},
		{name: "no_dc", in: input(func(p *encounter.SavedToTell) { p.Save.DC = 0 }), kind: encounter.ErrInvalidData,
			say: "tell saved: saved[0]: save dc 0: encounter: invalid encounter data"},
		{name: "no_calculation", in: input(func(p *encounter.SavedToTell) { p.Save.Calculation = nil }), kind: encounter.ErrInvalidData,
			say: "tell saved: saved[0]: save calculation: roll calculation is required: encounter: invalid encounter data"},
		{name: "calculation_disagrees", in: input(func(p *encounter.SavedToTell) { p.Save.Roll = 5 }), kind: encounter.ErrInvalidData,
			say: "tell saved: saved[0]: save calculation: roll summary is 5, want calculation d20 subtotal 6: encounter: invalid encounter data"},
	}
	for _, tc := range cases {
		s.Run(tc.name, func() {
			enc := s.freeRoam()
			if tc.closed {
				_, err := enc.End(&encounter.EndInput{Ending: "withdrawn"})
				s.Require().NoError(err)
			}
			_, err := enc.TellSaved(tc.in)
			s.Require().EqualError(err, tc.say)
			s.ErrorIs(err, tc.kind)
		})
	}
}

func (s *SessionVerbsSuite) TestTellSavedRefusesTheWholeBatch() {
	enc := s.freeRoam()
	before := s.storyJSON(enc)
	good := statusSave(alice, 6, false)
	bad := statusSave(bob, 15, true)
	bad.Source.Name = ""
	_, err := enc.TellSaved(&encounter.TellSavedInput{Saved: []encounter.SavedToTell{good, bad}})
	s.Require().EqualError(err, `tell saved: saved[1] on "bob" has no source name to tell: encounter: invalid encounter data`)
	s.Equal(before, s.storyJSON(enc), "a later refusal must not write the earlier valid beat")
}
