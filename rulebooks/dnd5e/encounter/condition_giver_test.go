// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// condition_giver_test.go: a condition result carries who gave the
// condition and what it was given with beside its address, so a reader
// names the giver without parsing the source and a removal says which of
// two copies at one address ended.

// immunityRemoved is the armor's immunity to poison ending, given by
// nobody, at an address with no source.
func immunityRemoved(given string) encounter.ActivationResult {
	return encounter.ActivationResult{
		Kind: encounter.ResultConditionRemoved,
		Address: &encounter.ConditionAddress{
			MemberID:     activationFighter,
			ConditionKey: encounter.ConditionKey{ConditionRef: "dnd5e:statuses:immunity"},
		},
		Name: "Immunity", Reason: "dispelled", Given: given,
	}
}

// stringField is fields[key] read as a string, failing without the key.
func (s *RecordActivationSuite) stringField(fields map[string]json.RawMessage, key string) string {
	s.Require().Contains(fields, key)
	var got string
	s.Require().NoError(json.Unmarshal(fields[key], &got))
	return got
}

// TestAnAppliedConditionWritesItsGiverAndGiven: an applied condition under
// a link names the bard who gave it and what it was given with, each under
// its own key; without them neither key is written.
func (s *RecordActivationSuite) TestAnAppliedConditionWritesItsGiverAndGiven() {
	applied := detailedCondition("")
	applied.Address.SourceID = "cast:act-1/application/0"
	applied.Giver, applied.Given = "bard", `{"word":"grovel"}`
	fields := s.resultFields(applied)
	s.Equal("cast:act-1/application/0", s.stringField(fields, "source_id"), "the address keeps the link")
	s.Equal("bard", s.stringField(fields, "giver"))
	s.Equal(`{"word":"grovel"}`, s.stringField(fields, "given"))

	bare := s.resultFields(detailedCondition(""))
	s.NotContains(bare, "giver")
	s.NotContains(bare, "given")
}

// TestARemovalSaysWhichCopyEnded: of the armor's two immunities at one
// address, the poison one ends; the removal says so by what it was given
// with, and names its giver when one gave it.
func (s *RecordActivationSuite) TestARemovalSaysWhichCopyEnded() {
	removed := immunityRemoved(`{"type":"poison"}`)
	removed.Giver = "wizard"
	fields := s.resultFields(removed)
	s.Equal(`{"type":"poison"}`, s.stringField(fields, "given"))
	s.Equal("wizard", s.stringField(fields, "giver"))
	s.NotContains(fields, "source_id", "no source")

	bare := s.resultFields(immunityRemoved(""))
	s.NotContains(bare, "giver")
	s.NotContains(bare, "given")
}

// TestGiverAndGivenAreRefusedOnEveryOtherKind: no result but a condition's
// carries a giver or a given; a refused result leaves the log untouched.
func (s *RecordActivationSuite) TestGiverAndGivenAreRefusedOnEveryOtherKind() {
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
	} {
		for field, set := range map[string]func(*encounter.ActivationResult){
			"giver": func(r *encounter.ActivationResult) { r.Giver = "bard" },
			"given": func(r *encounter.ActivationResult) { r.Given = `{"x":1}` },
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
}
