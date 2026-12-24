// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// resultsLater is an activation whose save and result land in a later call
// than the activation: the fighter's Second Wind, a save asked of the
// cleric, and the healing.
func resultsLater() *encounter.RecordActivationInput {
	in := validActivationInput()
	in.Target = activationCleric
	in.Save = &encounter.CastSave{
		Saver: activationCleric, Ability: "dexterity", Roll: 9, Total: 11, DC: 13,
		Calculation: saveCalculation(encounter.SpellIdentity{Ref: in.Ability.Ref, Name: in.Ability.Name}, "dexterity", 9, 11),
	}
	return in
}

// beatNamesOf is each entry's beat name.
func (s *RecordActivationSuite) beatNamesOf(entries []record.Entry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		var head struct {
			Beat string `json:"beat"`
		}
		s.Require().NoError(json.Unmarshal(entry.Payload, &head))
		out = append(out, head.Beat)
	}
	return out
}

// TestTellActivationResultsAppendsWhatRecordActivationWouldLessTheActivated
// is the verb's whole claim: the same activation's save and results, told
// on their own, land as the beats RecordActivation appends behind its
// activated beat — the same payloads, audiences and tags — with no
// activated beat, and the world is consulted once with no world-action
// price, since the activation's own call paid it.
func (s *RecordActivationSuite) TestTellActivationResultsAppendsWhatRecordActivationWouldLessTheActivated() {
	in := resultsLater()

	recorded := s.scene(everyoneStanding{})
	viaRecord, err := recorded.RecordActivation(in)
	s.Require().NoError(err)

	standing := &countingStanding{}
	told := s.scene(standing)
	callsBefore := standing.calls
	viaTell, err := told.TellActivationResults(&encounter.TellActivationResultsInput{
		Actor: in.Actor, Ability: in.Ability, Results: in.Results, Save: in.Save,
	})
	s.Require().NoError(err)
	s.Equal(callsBefore+1, standing.calls, "one consult for what was told, and no world-action price")

	s.Require().Len(viaTell.Seqs, len(viaRecord.Seqs)-1)
	for _, who := range []encounter.MemberID{activationFighter, activationCleric, activationGoblin} {
		recordEntries := s.storyEntries(recorded, who, viaRecord.Seqs)
		tellEntries := s.storyEntries(told, who, viaTell.Seqs)
		s.Equal([]string{"activated", "saved", "activation-result"}, s.beatNamesOf(recordEntries))
		s.Equal([]string{"saved", "activation-result"}, s.beatNamesOf(tellEntries), "no activated beat")
		for i := range tellEntries {
			s.JSONEq(string(recordEntries[i+1].Payload), string(tellEntries[i].Payload), "%s beat %d payload", who, i)
			s.Equal(recordEntries[i+1].Audience, tellEntries[i].Audience, "%s beat %d audience", who, i)
			s.Equal(recordEntries[i+1].Tags, tellEntries[i].Tags, "%s beat %d tags", who, i)
		}
	}
}

// TestTellActivationResultsRefusesBeforeAppending — nothing to tell is a
// caller defect, a closed encounter tells nothing, the actor must be here
// and the ability named, and a bad result refuses the whole tell. Every
// refusal costs the story nothing.
func (s *RecordActivationSuite) TestTellActivationResultsRefusesBeforeAppending() {
	ability := encounter.ActivationIdentity{Ref: "dnd5e:features:second_wind", Name: "Second Wind"}
	results := []encounter.ActivationResult{validHealingResult()}
	for _, tc := range []struct {
		name string
		in   *encounter.TellActivationResultsInput
		want error
	}{
		{"nil input", nil, encounter.ErrNilInput},
		{"nothing to tell", &encounter.TellActivationResultsInput{Actor: activationFighter, Ability: ability}, encounter.ErrInvalidData},
		{"no actor", &encounter.TellActivationResultsInput{Ability: ability, Results: results}, encounter.ErrNoMember},
		{"an unknown actor", &encounter.TellActivationResultsInput{Actor: "nobody", Ability: ability, Results: results}, encounter.ErrNotMember},
		{"no ability ref", &encounter.TellActivationResultsInput{
			Actor: activationFighter, Ability: encounter.ActivationIdentity{Name: "Second Wind"}, Results: results,
		}, encounter.ErrInvalidData},
		{"no ability name", &encounter.TellActivationResultsInput{
			Actor: activationFighter, Ability: encounter.ActivationIdentity{Ref: ability.Ref}, Results: results,
		}, encounter.ErrInvalidData},
		{"a result of no kind", &encounter.TellActivationResultsInput{
			Actor: activationFighter, Ability: ability,
			Results: []encounter.ActivationResult{validHealingResult(), {Target: activationFighter}},
		}, encounter.ErrInvalidData},
	} {
		s.Run(tc.name, func() {
			enc := s.scene(everyoneStanding{})
			before := s.storyLen(enc)
			_, err := enc.TellActivationResults(tc.in)
			s.Require().ErrorIs(err, tc.want)
			s.Equal(before, s.storyLen(enc), "a refusal appends nothing")
		})
	}

	s.Run("a closed encounter", func() {
		enc := s.scene(everyoneStanding{})
		_, err := enc.End(&encounter.EndInput{Ending: "withdrawn"})
		s.Require().NoError(err)
		_, err = enc.TellActivationResults(&encounter.TellActivationResultsInput{
			Actor: activationFighter, Ability: ability, Results: results,
		})
		s.Require().ErrorIs(err, encounter.ErrClosed)
	})
}

// storyLen is how many beats the fighter has been told.
func (s *RecordActivationSuite) storyLen(enc *encounter.Encounter) int {
	story, err := enc.Story(&encounter.StoryInput{Audience: activationFighter})
	s.Require().NoError(err)
	return len(story)
}
