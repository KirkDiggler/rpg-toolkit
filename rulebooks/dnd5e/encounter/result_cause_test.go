// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// result_cause_test.go: a giving on the record names what gave it (its
// origin, and the link of the ending that gave it) and how deep it now runs
// (rpg-project#2057); an ending may carry words for why it ended
// (rpg-project#2059). The encounter carries each as opaque data: it reads no
// origin kind, no resource and no words. The doors are
// [encounter.Encounter.TellGiven], [encounter.Encounter.TellEnded] and
// [encounter.Encounter.RecordActivation], which validate every result
// through the same function.

// endingGave is a giving an ending gave: one level of a deepening status on
// billy, from a held status's own ref under that status's link.
func endingGave(member encounter.MemberID) encounter.ActivationResult {
	given := givenTo(member, "dnd5e:statuses:wearied", "Wearied", "")
	given.Origin = &encounter.ResultOrigin{
		Kind: "ref", ID: "dnd5e:statuses:fury", Link: "fury:billy/1",
	}
	given.Deepened = &encounter.ResultDeepened{Resource: "level", Before: 1, After: 2}
	return given
}

// soleResult is the one activation-result beat in member's story, as keys.
func (s *SessionVerbsSuite) soleResult(enc *encounter.Encounter, member encounter.MemberID) map[string]json.RawMessage {
	story, err := enc.Story(&encounter.StoryInput{Audience: member})
	s.Require().NoError(err)
	var found []map[string]json.RawMessage
	for _, entry := range story {
		var beat struct {
			Beat   string                     `json:"beat"`
			Result map[string]json.RawMessage `json:"result"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat.Beat == encounter.BeatActivationResult {
			found = append(found, beat.Result)
		}
	}
	s.Require().Len(found, 1, "the one result told to %s", member)
	return found[0]
}

// TestTellGivenCarriesTheOriginAndTheLinkOfTheEndingThatGaveIt: the
// origin's kind, id and link are written verbatim under one key.
func (s *SessionVerbsSuite) TestTellGivenCarriesTheOriginAndTheLinkOfTheEndingThatGaveIt() {
	enc := s.freeRoam()
	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{endingGave(billy)}})
	s.Require().NoError(err)

	fields := s.soleResult(enc, billy)
	s.Require().Contains(fields, "origin")
	s.JSONEq(`{"kind":"ref","id":"dnd5e:statuses:fury","link":"fury:billy/1"}`, string(fields["origin"]))
}

// TestTellGivenFromADoorWritesNoLink: a giving no ending made names its
// origin with no link key.
func (s *SessionVerbsSuite) TestTellGivenFromADoorWritesNoLink() {
	enc := s.freeRoam()
	given := givenTo(billy, "dnd5e:statuses:blessed", "Blessed", "")
	given.Origin = &encounter.ResultOrigin{Kind: "prop", ID: "chapel-bell"}
	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{given}})
	s.Require().NoError(err)

	s.JSONEq(`{"kind":"prop","id":"chapel-bell"}`, string(s.soleResult(enc, billy)["origin"]))
}

// TestTellGivenWithNoOriginSaysNothingOfOne: an origin not handed in is
// not said, and no key stands for "no cause".
func (s *SessionVerbsSuite) TestTellGivenWithNoOriginSaysNothingOfOne() {
	enc := s.freeRoam()
	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(billy, "dnd5e:statuses:blessed", "Blessed", ""),
	}})
	s.Require().NoError(err)

	fields := s.soleResult(enc, billy)
	s.NotContains(fields, "origin")
	s.NotContains(fields, "deepened")
	s.Contains(fields, "ref", "the rest of the result is written")
}

// TestTellGivenCarriesTheCountItDeepenedTo: the resource and the count
// before and after are written; a count of 0 is written as 0, never left
// out, so a reader cannot take a missing key for a stated count.
func (s *SessionVerbsSuite) TestTellGivenCarriesTheCountItDeepenedTo() {
	enc := s.freeRoam()
	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{endingGave(billy)}})
	s.Require().NoError(err)
	s.JSONEq(`{"resource":"level","before":1,"after":2}`, string(s.soleResult(enc, billy)["deepened"]))

	zero := s.freeRoam()
	given := endingGave(billy)
	given.Deepened = &encounter.ResultDeepened{Resource: "level", Before: 0, After: 0}
	_, err = zero.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{given}})
	s.Require().NoError(err)
	s.JSONEq(`{"resource":"level","before":0,"after":0}`, string(s.soleResult(zero, billy)["deepened"]))
}

// TestTellGivenRefusesAHalfSaidCause: an origin with no kind or no id, and a
// deepening with no resource, are refused by name and record nothing.
func (s *SessionVerbsSuite) TestTellGivenRefusesAHalfSaidCause() {
	for field, set := range map[string]func(*encounter.ActivationResult){
		"origin kind": func(r *encounter.ActivationResult) { r.Origin.Kind = "" },
		"origin id":   func(r *encounter.ActivationResult) { r.Origin.ID = "" },
		"deepened resource": func(r *encounter.ActivationResult) {
			r.Deepened.Resource = ""
		},
	} {
		s.Run(field, func() {
			enc := s.freeRoam()
			given := endingGave(billy)
			set(&given)
			before := s.storyJSON(enc)
			_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{given}})
			s.Require().ErrorIs(err, encounter.ErrInvalidData)
			s.ErrorContains(err, field)
			s.Equal(before, s.storyJSON(enc), "nothing is recorded")
		})
	}
}

// TestTellEndedCarriesItsWords: an ending's words are written as handed in,
// beside the reason id, which is kept.
func (s *SessionVerbsSuite) TestTellEndedCarriesItsWords() {
	enc := s.freeRoam()
	ended := endedOn(billy, "dnd5e:statuses:frenzied", "Frenzied", "members_empty")
	ended.Description = "the rage it came with ended"
	_, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{ended}})
	s.Require().NoError(err)

	fields := s.soleResult(enc, billy)
	var words, reason string
	s.Require().NoError(json.Unmarshal(fields["description"], &words))
	s.Require().NoError(json.Unmarshal(fields["reason"], &reason))
	s.Equal("the rage it came with ended", words)
	s.Equal("members_empty", reason)
}

// TestTellEndedWithoutWordsIsStillTold: words are allowed and not yet
// required: an ending handed in with none is told as before, with no key.
func (s *SessionVerbsSuite) TestTellEndedWithoutWordsIsStillTold() {
	enc := s.freeRoam()
	_, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(billy, "dnd5e:statuses:frenzied", "Frenzied", "members_empty"),
	}})
	s.Require().NoError(err)
	s.NotContains(s.soleResult(enc, billy), "description")
}

// TestTheCauseIsRefusedOnEveryOtherKind: no result but a giving carries an
// origin or a deepening, an ending included (its reason says why it
// ended), and no kind that refused words before takes them now.
func (s *RecordActivationSuite) TestTheCauseIsRefusedOnEveryOtherKind() {
	damage := psychicDamage()
	damage.Target = activationFighter
	moved := slidTwoCells()
	moved.Target = activationFighter
	capacity := encounter.ActivationResult{
		Kind: encounter.ResultCapacityGranted, Target: activationFighter, Description: "30ft movement",
	}
	for name, result := range map[string]encounter.ActivationResult{
		"healing-applied":  validHealingResult(),
		"damage-applied":   damage,
		"stabilized":       stabilizedResult(),
		"moved":            moved,
		"capacity-granted": capacity,
		"status-ended":     immunityRemoved(""),
	} {
		for field, set := range map[string]func(*encounter.ActivationResult){
			"origin": func(r *encounter.ActivationResult) {
				r.Origin = &encounter.ResultOrigin{Kind: "ref", ID: "dnd5e:spells:bless"}
			},
			"deepened": func(r *encounter.ActivationResult) {
				r.Deepened = &encounter.ResultDeepened{Resource: "level", Before: 1, After: 2}
			},
		} {
			s.Run(name+"/"+field, func() {
				enc := s.scene(everyoneStanding{})
				one := result
				set(&one)
				before := enc.WorldView().Log
				_, err := enc.RecordActivation(&encounter.RecordActivationInput{
					Actor:   activationFighter,
					Ability: encounter.ActivationIdentity{Ref: "dnd5e:features:any", Name: "Any"},
					Results: []encounter.ActivationResult{one},
				})
				s.Require().ErrorIs(err, encounter.ErrInvalidData)
				s.ErrorContains(err, field)
				s.Equal(before, enc.WorldView().Log)
			})
		}
	}
	for name, result := range map[string]encounter.ActivationResult{
		"healing-applied": validHealingResult(),
		"status-given":    detailedCondition(""),
		"stabilized":      stabilizedResult(),
		"moved":           moved,
	} {
		s.Run(name+"/description", func() {
			enc := s.scene(everyoneStanding{})
			one := result
			one.Description = "words"
			_, err := enc.RecordActivation(&encounter.RecordActivationInput{
				Actor:   activationFighter,
				Ability: encounter.ActivationIdentity{Ref: "dnd5e:features:any", Name: "Any"},
				Results: []encounter.ActivationResult{one},
			})
			s.Require().ErrorIs(err, encounter.ErrInvalidData)
			s.ErrorContains(err, "description")
		})
	}
}

// TestAGivenStatusStillRefusesTheResultCounts: the deepening has its own
// field; Amount, Before and After stay refused on a giving, so a count is
// read in one place only.
func (s *RecordActivationSuite) TestAGivenStatusStillRefusesTheResultCounts() {
	for field, set := range map[string]func(*encounter.ActivationResult){
		"amount": func(r *encounter.ActivationResult) { r.Amount = 2 },
		"before": func(r *encounter.ActivationResult) { r.Before = 1 },
		"after":  func(r *encounter.ActivationResult) { r.After = 2 },
	} {
		s.Run(field, func() {
			enc := s.scene(everyoneStanding{})
			one := detailedCondition("")
			one.Deepened = &encounter.ResultDeepened{Resource: "level", Before: 1, After: 2}
			set(&one)
			_, err := enc.RecordActivation(&encounter.RecordActivationInput{
				Actor:   activationFighter,
				Ability: encounter.ActivationIdentity{Ref: "dnd5e:features:any", Name: "Any"},
				Results: []encounter.ActivationResult{one},
			})
			s.Require().ErrorIs(err, encounter.ErrInvalidData)
			s.ErrorContains(err, field)
		})
	}
}

// everyMemberSees is every member's View and story in the yard, as text,
// with every payload decoded so a reader of the text reads the keys.
func (s *SessionVerbsSuite) everyMemberSees(enc *encounter.Encounter) map[encounter.MemberID]string {
	out := map[encounter.MemberID]string{}
	for _, member := range []encounter.MemberID{alice, bob, billy} {
		view, err := enc.View(&encounter.ViewInput{Member: member})
		s.Require().NoError(err)
		story, err := enc.Story(&encounter.StoryInput{Audience: member})
		s.Require().NoError(err)
		var text strings.Builder
		for _, held := range view {
			fmt.Fprintf(&text, "view %s %s %s %v\n", held.Subject, held.Channel, held.Payload, held.CurrentVia)
		}
		for _, entry := range story {
			fmt.Fprintf(&text, "story %d %v %v %s\n", entry.Seq, entry.Audience, entry.Tags, entry.Payload)
		}
		out[member] = text.String()
	}
	return out
}

// tellBoth tells billy a giving behind the wall (told to billy only) and
// alice an ending (told to alice and bob only), the giving with its cause
// when cause is set, the ending with its words when words is set.
func (s *SessionVerbsSuite) tellBoth(cause, words bool) map[encounter.MemberID]string {
	enc := s.freeRoam()
	given := endingGave(billy)
	if !cause {
		given.Origin, given.Deepened = nil, nil
	}
	ended := endedOn(alice, "dnd5e:statuses:frenzied", "Frenzied", "members_empty")
	if words {
		ended.Description = "the rage it came with ended"
	}
	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{given}})
	s.Require().NoError(err)
	_, err = enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{ended}})
	s.Require().NoError(err)
	return s.everyMemberSees(enc)
}

// TestWhoIsNotToldTheGivingIsToldNoneOfItsCause: the cause and the words
// ride their own beat and nothing else. With billy's giving's cause set or
// not, alice's and bob's View and story are byte-identical; with alice's
// ending's words set or not, billy's are. Only the told members' results
// gain the keys.
func (s *SessionVerbsSuite) TestWhoIsNotToldTheGivingIsToldNoneOfItsCause() {
	plain := s.tellBoth(false, false)
	caused := s.tellBoth(true, false)
	worded := s.tellBoth(false, true)

	s.Contains(caused[billy], `"origin":`, "billy is told his giving's cause")
	s.Contains(caused[billy], `"deepened":`)
	s.NotContains(plain[billy], `"origin":`)
	for _, member := range []encounter.MemberID{alice, bob} {
		s.Equal(plain[member], caused[member], "%s, not told billy's giving, sees the same bytes", member)
		s.Contains(worded[member], "the rage it came with ended", "%s is told alice's ending's words", member)
	}
	s.Equal(plain[billy], worded[billy], "billy, not told alice's ending, sees the same bytes")
}

// TestASavedCauseLoadsAndTellsTheSameStory: a record holding the cause and
// the words, saved and loaded, tells every member the same.
func (s *SessionVerbsSuite) TestASavedCauseLoadsAndTellsTheSameStory() {
	enc := s.freeRoam()
	ended := endedOn(alice, "dnd5e:statuses:frenzied", "Frenzied", "members_empty")
	ended.Description = "the rage it came with ended"
	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{endingGave(billy)}})
	s.Require().NoError(err)
	_, err = enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{ended}})
	s.Require().NoError(err)

	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	var data encounter.EncounterData
	s.Require().NoError(json.Unmarshal(raw, &data))
	sheets := sheetFacts{}
	for _, id := range []encounter.MemberID{alice, bob, billy} {
		sheets[id] = encounter.SheetFacts{SpeedFeet: 30}
	}
	loaded, err := encounter.LoadEncounter(&encounter.LoadEncounterInput{
		Data: data, Capabilities: sessionVerbsCapabilities(sheets),
	})
	s.Require().NoError(err)
	s.Equal(s.everyMemberSees(enc), s.everyMemberSees(loaded))
}
