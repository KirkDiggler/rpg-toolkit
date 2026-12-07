// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// The tests of [encounter.Encounter.TellGiven] (rpg-project#1600): what was
// given to someone, told with no actor, in or out of a fight. They run on the
// session-verbs yard: alice and bob above the wall in sight of each other,
// billy below it in sight of nobody, and (in a fight) the goblin above it.

// givenTo is a condition-applied result as the rules hand it back for one
// member.
func givenTo(member encounter.MemberID, ref, name, detail string) encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind:    encounter.ResultConditionApplied,
		Address: &encounter.ConditionAddress{MemberID: member, ConditionKey: encounter.ConditionKey{ConditionRef: ref}},
		Name:    name, Detail: detail,
	}
}

// recordResults is every activation-result beat in the whole record, in order,
// whoever it was told to.
func (s *SessionVerbsSuite) recordResults(enc *encounter.Encounter) []map[string]any {
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	s.Require().NoError(err)
	out := make([]map[string]any, 0)
	for _, entry := range all.Entries {
		var beat map[string]any
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == encounter.BeatActivationResult {
			out = append(out, beat)
		}
	}
	return out
}

// Out of a fight: one given entry lands as exactly one condition-applied entry
// in the member's own story, with the name; with a detail handed in, it
// carries it, and without one it writes no detail key.
func (s *SessionVerbsSuite) TestTellGivenTellsOneGivingOutOfAFight() {
	enc := s.freeRoam()
	detailOf := func(beat map[string]any) (string, bool) {
		detail, has := beat["result"].(map[string]any)["detail"].(string)
		return detail, has
	}

	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(bob, "dnd5e:conditions:drunk", "Drunk", "three cups deep"),
	}})
	s.Require().NoError(err)
	withDetail := s.resultBeats(enc, bob)
	s.Require().Len(withDetail, 1, "bob's story holds exactly one result")
	detail, has := detailOf(withDetail[0])
	s.True(has, "a detail handed in is carried")
	s.Equal("three cups deep", detail)

	_, err = enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(alice, "dnd5e:conditions:cursed", "Cursed", ""),
	}})
	s.Require().NoError(err)
	beats := s.resultBeats(enc, alice)
	s.Require().Len(beats, 2, "alice sees bob's and has her own")
	_, has = detailOf(beats[0])
	s.True(has, "the same reader returns bob's detail in alice's story")
	result := beats[1]["result"].(map[string]any)
	s.Equal(string(encounter.ResultConditionApplied), result["kind"])
	s.Equal("Cursed", result["name"])
	s.Equal(string(alice), result["target"])
	s.Equal("dnd5e:conditions:cursed", result["ref"])
	_, has = detailOf(beats[1])
	s.False(has, "no detail handed in writes no key")
}

// In a fight: the same, and nothing is refused.
func (s *SessionVerbsSuite) TestTellGivenWorksForAMemberInAFight() {
	enc, _, waiting := s.fight()

	out, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(waiting, "dnd5e:conditions:cursed", "Cursed", "by the sentry's word"),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 1)

	beats := s.resultBeats(enc, waiting)
	s.Require().Len(beats, 1)
	result := beats[0]["result"].(map[string]any)
	s.Equal(string(encounter.ResultConditionApplied), result["kind"])
	s.Equal("Cursed", result["name"])
	s.Equal("by the sentry's word", result["detail"])
}

// The told entry is the one an activation's applied condition becomes: the
// same pieces.
func (s *SessionVerbsSuite) TestTellGivenIsTheResultAnActivationsAppliedConditionBecomes() {
	enc := s.freeRoam()

	_, err := enc.RecordActivation(&encounter.RecordActivationInput{
		Actor:   alice,
		Ability: encounter.ActivationIdentity{Ref: "dnd5e:features:hex", Name: "Hex"},
		Results: []encounter.ActivationResult{givenTo(alice, "dnd5e:conditions:cursed", "Cursed", "a mark")},
	})
	s.Require().NoError(err)
	_, err = enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(alice, "dnd5e:conditions:cursed", "Cursed", "a mark"),
	}})
	s.Require().NoError(err)

	beats := s.resultBeats(enc, alice)
	s.Require().Len(beats, 2, "the activation's result and the told giving")
	s.Equal(beats[0]["result"], beats[1]["result"], "every piece a reader gets is the same")
}

// Who is told for a party member is who an ending is told to: the member and
// whoever sees them. alice is seen by bob, billy by nobody.
func (s *SessionVerbsSuite) TestTellGivenIsToldToWhoSeesThePartyMember() {
	enc := s.freeRoam()

	out, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(alice, "dnd5e:conditions:cursed", "Cursed", ""),
	}})
	s.Require().NoError(err)
	s.ElementsMatch([]encounter.MemberID{alice, bob}, out.Told[0].Audience, "alice and bob, who sees her")
	_, err = enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(billy, "dnd5e:conditions:cursed", "Cursed", ""),
	}})
	s.Require().NoError(err)

	s.Equal([]string{string(alice)}, s.resultTargets(enc, bob), "bob was told of alice's, and not of billy's behind the wall")
	s.Equal([]string{string(billy)}, s.resultTargets(enc, billy), "billy was told his own, and not alice's")
	s.Equal([]string{string(alice)}, s.resultTargets(enc, alice))
}

// A creature the party does not play: the record holds it and no story does,
// though alice and bob see the goblin.
func (s *SessionVerbsSuite) TestTellGivenOfACreatureIsInTheRecordAndNoStory() {
	enc, _, _ := s.fight()

	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(alice, "dnd5e:conditions:cursed", "Cursed", ""),
	}})
	s.Require().NoError(err)
	s.Require().Equal([]string{string(alice)}, s.resultTargets(enc, bob), "bob's story reader returns alice's giving")

	out, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(goblin, "dnd5e:conditions:bribed", "Bribed", "a purse"),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 1)
	s.Equal(goblin, out.Told[0].Member)

	recorded := s.recordResults(enc)
	s.Require().Len(recorded, 2, "the record holds alice's and the goblin's")
	result := recorded[1]["result"].(map[string]any)
	s.Equal(string(goblin), result["target"])
	s.Equal("Bribed", result["name"])
	s.Equal("a purse", result["detail"])

	s.Equal([]string{string(alice)}, s.resultTargets(enc, bob), "bob sees the goblin and is not told what it holds")
	s.Equal([]string{string(alice)}, s.resultTargets(enc, alice), "nor is alice")
	s.Equal([]string{string(alice)}, s.resultTargets(enc, goblin), "the goblin is told of alice's, who it sees, and not of its own")
}

// Two entries for two holders in one call: each lands by its own rule, once.
func (s *SessionVerbsSuite) TestTellGivenLandsEachEntryByItsOwnRule() {
	enc, _, _ := s.fight()

	out, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(alice, "dnd5e:conditions:cursed", "Cursed", ""),
		givenTo(goblin, "dnd5e:conditions:bribed", "Bribed", ""),
	}})
	s.Require().NoError(err)
	s.Require().Len(out.Told, 2)
	s.Equal(alice, out.Told[0].Member)
	s.ElementsMatch([]encounter.MemberID{alice, bob, goblin}, out.Told[0].Audience, "alice, and bob and the goblin who see her")
	s.Equal(goblin, out.Told[1].Member)
	s.Empty(out.Told[1].Audience, "the goblin's is told to no one")
	s.Less(out.Told[0].Seq, out.Told[1].Seq)

	s.Equal([]string{string(alice)}, s.resultTargets(enc, alice), "alice is told hers once")
	s.Equal([]string{string(alice), string(goblin)}, targetsOf(s.recordResults(enc)), "the record holds each once")
}

func targetsOf(beats []map[string]any) []string {
	out := make([]string, 0, len(beats))
	for _, beat := range beats {
		out = append(out, beat["result"].(map[string]any)["target"].(string))
	}
	return out
}

// Each refusal says what is wrong with the entry, and one bad entry among good
// ones records nothing.
func (s *SessionVerbsSuite) TestTellGivenRefusesWithItsReason() {
	enc := s.freeRoam()
	good := givenTo(alice, "dnd5e:conditions:cursed", "Cursed", "")

	_, err := enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{good}})
	s.Require().NoError(err)
	s.Require().Len(s.resultBeats(enc, alice), 1, "the good entry on its own is told")
	before := s.storyJSON(enc)

	notApplied := givenTo(alice, "dnd5e:conditions:cursed", "Cursed", "")
	notApplied.Kind = encounter.ResultConditionRemoved
	noName := givenTo(alice, "dnd5e:conditions:cursed", "", "")
	noOne := givenTo("", "dnd5e:conditions:cursed", "Cursed", "")
	cases := map[string]struct {
		in   *encounter.TellGivenInput
		want error
		say  string
	}{
		"an empty list": {&encounter.TellGivenInput{}, encounter.ErrInvalidData,
			"tell given: nothing given to tell"},
		"someone who is not in the encounter": {
			&encounter.TellGivenInput{Given: []encounter.ActivationResult{givenTo("nobody", "dnd5e:conditions:cursed", "Cursed", "")}},
			encounter.ErrNotMember, `tell given: given[0] names "nobody", who is not in this encounter now`},
		"an entry that names no one": {
			&encounter.TellGivenInput{Given: []encounter.ActivationResult{noOne}},
			encounter.ErrNoMember, `tell given: given[0] names no one for it to have been given to`},
		"an entry that is not an applied condition": {
			&encounter.TellGivenInput{Given: []encounter.ActivationResult{notApplied}},
			encounter.ErrInvalidData, `tell given: given[0] is a "condition-removed", and only a "condition-applied" is told here`},
		"an entry with no name": {
			&encounter.TellGivenInput{Given: []encounter.ActivationResult{noName}},
			encounter.ErrInvalidData, `tell given: given[0] on "alice" has no name to tell`},
		"a bad entry after a good one": {
			&encounter.TellGivenInput{Given: []encounter.ActivationResult{good, noName}},
			encounter.ErrInvalidData, `tell given: given[1] on "alice" has no name to tell`},
	}
	for name, tc := range cases {
		_, err := enc.TellGiven(tc.in)
		s.Require().ErrorIs(err, tc.want, name)
		s.ErrorContains(err, tc.say, name)
	}

	s.Len(s.resultBeats(enc, alice), 1, "no refusal told anything more")
	s.Equal(before, s.storyJSON(enc), "no refusal wrote anything")
}

// Nothing is charged and no "uses" beat is written.
func (s *SessionVerbsSuite) TestTellGivenChargesNothingAndWritesNoUsesBeat() {
	enc := s.freeRoam()
	start := s.highWater(enc)

	_, err := enc.RecordActivation(&encounter.RecordActivationInput{
		Actor:   alice,
		Ability: encounter.ActivationIdentity{Ref: "dnd5e:features:hex", Name: "Hex"},
		Results: []encounter.ActivationResult{givenTo(bob, "dnd5e:conditions:cursed", "Cursed", "")},
	})
	s.Require().NoError(err)
	paid := s.highWater(enc)
	s.Require().Greater(paid, start, "an activation is charged to the world clock")
	s.Require().Len(s.beatsOfKind(enc, alice, encounter.BeatActivated), 1, "an activation writes its uses beat")

	_, err = enc.TellGiven(&encounter.TellGivenInput{Given: []encounter.ActivationResult{
		givenTo(alice, "dnd5e:conditions:drunk", "Drunk", ""),
	}})
	s.Require().NoError(err)

	s.Equal(paid, s.highWater(enc), "the world clock did not move")
	s.Len(s.beatsOfKind(enc, alice, encounter.BeatActivated), 1, "no second uses beat")
	s.Len(s.resultBeats(enc, alice), 2, "the activation's result and the told giving")
}
