// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// The tests of [encounter.Encounter.TellEnded] (rpg-project#1576): what ended
// on someone, told with no actor, in or out of a fight. They run on the
// session-verbs yard: alice and bob above the wall in sight of each other,
// billy below it in sight of nobody.

// endedOn is a condition removal as the rules hand it back for one member.
func endedOn(member encounter.MemberID, ref, name, reason string) encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind:    encounter.ResultConditionRemoved,
		Address: &encounter.ConditionAddress{MemberID: member, ConditionKey: encounter.ConditionKey{ConditionRef: ref}},
		Name:    name, Reason: reason,
	}
}

// resultBeats is every activation-result beat in one member's story, in order.
func (s *SessionVerbsSuite) resultBeats(enc *encounter.Encounter, viewer core.EntityID) []map[string]any {
	return s.beatsOfKind(enc, viewer, encounter.BeatActivationResult)
}

// resultTargets is who each activation-result beat in one member's story is
// about, in order.
func (s *SessionVerbsSuite) resultTargets(enc *encounter.Encounter, viewer core.EntityID) []string {
	out := make([]string, 0)
	for _, beat := range s.resultBeats(enc, viewer) {
		result, ok := beat["result"].(map[string]any)
		s.Require().True(ok, "an activation-result beat carries its result")
		target, ok := result["target"].(string)
		if !ok {
			target = ""
		}
		out = append(out, target)
	}
	return out
}

func (s *SessionVerbsSuite) storyJSON(enc *encounter.Encounter) string {
	raw, err := json.Marshal(enc.ToData())
	s.Require().NoError(err)
	return string(raw)
}

// Out of a fight: one ended entry lands as exactly one condition-removed
// entry in the member's own story, with the name and the reason handed in.
func (s *SessionVerbsSuite) TestTellEndedTellsOneRemovalOutOfAFight() {
	enc := s.freeRoam()

	out, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(alice, "dnd5e:conditions:blessed", "Blessed", "its rounds were up"),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 1)
	s.Equal(alice, out.Told[0].Member)

	beats := s.resultBeats(enc, alice)
	s.Require().Len(beats, 1, "alice's story holds exactly one result")
	s.Equal(string(alice), beats[0]["actor"], "the beat's actor key is the member it ended on, as the area beat writes it")
	result := beats[0]["result"].(map[string]any)
	s.Equal(string(encounter.ResultConditionRemoved), result["kind"])
	s.Equal("Blessed", result["name"])
	s.Equal("its rounds were up", result["reason"])
	s.Equal(string(alice), result["target"])
	s.Equal("dnd5e:conditions:blessed", result["ref"])
}

// In a fight: the verb tells it, after showing that RecordRest refuses the
// same member — which is why this verb exists.
func (s *SessionVerbsSuite) TestTellEndedWorksForAMemberInAFight() {
	enc, _, waiting := s.fight()

	_, err := enc.RecordRest(&encounter.RecordRestInput{Kind: encounter.RestShort, Members: []encounter.RestingMember{
		{Member: waiting, Ended: []encounter.ActivationResult{endedOn(waiting, "dnd5e:conditions:blessed", "Blessed", "rest")}},
	}})
	s.Require().ErrorIs(err, encounter.ErrInBubble, "a rest refuses a member in a fight")

	out, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(waiting, "dnd5e:conditions:blessed", "Blessed", "the fight began"),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 1)

	beats := s.resultBeats(enc, waiting)
	s.Require().Len(beats, 1)
	result := beats[0]["result"].(map[string]any)
	s.Equal(string(encounter.ResultConditionRemoved), result["kind"])
	s.Equal("Blessed", result["name"])
	s.Equal("the fight began", result["reason"])
}

// The told entry is the one a rest's ended entry becomes: the same pieces, bar
// the reason.
func (s *SessionVerbsSuite) TestTellEndedIsTheResultARestsEndedEntryBecomes() {
	enc := s.freeRoam()

	_, err := enc.RecordRest(&encounter.RecordRestInput{Kind: encounter.RestShort, Members: []encounter.RestingMember{
		{Member: alice, Ended: []encounter.ActivationResult{endedOn(alice, "dnd5e:conditions:prone", "Prone", "rest")}},
	}})
	s.Require().NoError(err)
	_, err = enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(alice, "dnd5e:conditions:prone", "Prone", "its rounds were up"),
	}})
	s.Require().NoError(err)

	rested := s.beatsOfKind(enc, alice, encounter.BeatRested)
	s.Require().Len(rested, 1)
	restEnded, ok := rested[0]["ended"].([]any)
	s.Require().True(ok, "the rest carries its ended entry")
	s.Require().Len(restEnded, 1)
	fromRest := restEnded[0].(map[string]any)

	beats := s.resultBeats(enc, alice)
	s.Require().Len(beats, 1)
	fromTell := beats[0]["result"].(map[string]any)

	s.Equal("rest", fromRest["reason"])
	s.Equal("its rounds were up", fromTell["reason"])
	delete(fromRest, "reason")
	delete(fromTell, "reason")
	s.Equal(fromRest, fromTell, "every other piece a reader gets is the same")
}

// Who is told is who a rest's ending is told to: the member and whoever sees
// them. alice is seen by bob, billy by nobody.
func (s *SessionVerbsSuite) TestTellEndedIsToldToWhoSeesTheMember() {
	enc := s.freeRoam()

	out, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(alice, "dnd5e:conditions:blessed", "Blessed", "its rounds were up"),
	}})
	s.Require().NoError(err)
	s.ElementsMatch([]encounter.MemberID{alice, bob}, out.Told[0].Audience, "alice and bob, who sees her")
	_, err = enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(billy, "dnd5e:conditions:blessed", "Blessed", "its rounds were up"),
	}})
	s.Require().NoError(err)

	s.Equal([]string{string(alice)}, s.resultTargets(enc, bob), "bob was told of alice's, and not of billy's behind the wall")
	s.Equal([]string{string(billy)}, s.resultTargets(enc, billy), "billy was told his own, and not alice's")
	s.Equal([]string{string(alice)}, s.resultTargets(enc, alice))
}

// Two entries for two members in one call: each is told once, for their own.
func (s *SessionVerbsSuite) TestTellEndedTellsTwoMembersInOneCallOnceEach() {
	enc := s.freeRoam()

	out, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(alice, "dnd5e:conditions:blessed", "Blessed", "its rounds were up"),
		endedOn(billy, "dnd5e:conditions:prone", "Prone", "its rounds were up"),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 2)
	s.Equal(alice, out.Told[0].Member)
	s.Equal(billy, out.Told[1].Member)
	s.Less(out.Told[0].Seq, out.Told[1].Seq)

	s.Equal([]string{string(alice)}, s.resultTargets(enc, alice), "alice is told hers once")
	s.Equal([]string{string(billy)}, s.resultTargets(enc, billy), "billy is told his once")
}

// Each refusal says what is wrong with the entry, and one bad entry among good
// ones records nothing.
func (s *SessionVerbsSuite) TestTellEndedRefusesWithItsReason() {
	enc := s.freeRoam()
	good := endedOn(alice, "dnd5e:conditions:blessed", "Blessed", "its rounds were up")

	_, err := enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{good}})
	s.Require().NoError(err)
	s.Require().Len(s.resultBeats(enc, alice), 1, "the good entry on its own is told")
	before := s.storyJSON(enc)

	notARemoval := endedOn(alice, "dnd5e:conditions:blessed", "Blessed", "")
	notARemoval.Kind = encounter.ResultConditionApplied
	noName := endedOn(alice, "dnd5e:conditions:blessed", "", "its rounds were up")
	cases := map[string]struct {
		in   *encounter.TellEndedInput
		want error
		say  string
	}{
		"an empty list": {&encounter.TellEndedInput{}, encounter.ErrInvalidData,
			"tell ended: nothing ended to tell"},
		"someone who is not a member": {
			&encounter.TellEndedInput{Ended: []encounter.ActivationResult{endedOn("nobody", "dnd5e:conditions:blessed", "Blessed", "r")}},
			encounter.ErrNotMember, `tell ended: ended[0] names "nobody", who is not a member of this encounter now`},
		"an entry that is not a removal": {
			&encounter.TellEndedInput{Ended: []encounter.ActivationResult{notARemoval}},
			encounter.ErrInvalidData, `tell ended: ended[0] is a "condition-applied", and only a "condition-removed" is told here`},
		"an entry with no name": {
			&encounter.TellEndedInput{Ended: []encounter.ActivationResult{noName}},
			encounter.ErrInvalidData, `tell ended: ended[0] on "alice" has no name to tell`},
		"a bad entry after a good one": {
			&encounter.TellEndedInput{Ended: []encounter.ActivationResult{good, noName}},
			encounter.ErrInvalidData, `tell ended: ended[1] on "alice" has no name to tell`},
	}
	for name, tc := range cases {
		_, err := enc.TellEnded(tc.in)
		s.Require().ErrorIs(err, tc.want, name)
		s.ErrorContains(err, tc.say, name)
	}

	s.Len(s.resultBeats(enc, alice), 1, "no refusal told anything more")
	s.Equal(before, s.storyJSON(enc), "no refusal wrote anything")
}

// Nothing is charged and no "uses" beat is written: a real activation raises
// the world clock and writes an activated beat, and telling an ending does
// neither.
func (s *SessionVerbsSuite) TestTellEndedChargesNothingAndWritesNoUsesBeat() {
	enc := s.freeRoam()
	start := s.highWater(enc)

	_, err := enc.RecordActivation(&encounter.RecordActivationInput{
		Actor:   alice,
		Ability: encounter.ActivationIdentity{Ref: "dnd5e:features:second_wind", Name: "Second Wind"},
		Results: []encounter.ActivationResult{endedOn(alice, "dnd5e:conditions:prone", "Prone", "stood up")},
	})
	s.Require().NoError(err)
	paid := s.highWater(enc)
	s.Require().Greater(paid, start, "an activation is charged to the world clock")
	s.Require().Len(s.beatsOfKind(enc, alice, encounter.BeatActivated), 1, "an activation writes its uses beat")

	_, err = enc.TellEnded(&encounter.TellEndedInput{Ended: []encounter.ActivationResult{
		endedOn(alice, "dnd5e:conditions:blessed", "Blessed", "its rounds were up"),
	}})
	s.Require().NoError(err)

	s.Equal(paid, s.highWater(enc), "the world clock did not move")
	s.Len(s.beatsOfKind(enc, alice, encounter.BeatActivated), 1, "no second uses beat")
	s.Len(s.resultBeats(enc, alice), 2, "the activation's result and the told ending")
}
