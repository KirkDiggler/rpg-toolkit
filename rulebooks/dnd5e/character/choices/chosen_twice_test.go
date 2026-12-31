// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// ChosenTwiceSuite is the one refusal for an answer given more than once
// (rpg-project#2022): the thing is named as a player reads it, and a thing
// no catalogue knows is quoted as sent.
type ChosenTwiceSuite struct {
	suite.Suite
}

func TestChosenTwiceSuite(t *testing.T) {
	suite.Run(t, new(ChosenTwiceSuite))
}

// refusals is every message Validate gives for subs against reqs.
func (s *ChosenTwiceSuite) refusals(reqs *Requirements, subs ...Submission) []string {
	all := NewSubmissions()
	for _, sub := range subs {
		all.Add(sub)
	}
	result := NewValidator().Validate(reqs, all)
	s.Require().False(result.Valid, "the answer is refused")
	messages := make([]string, 0, len(result.Errors))
	for _, e := range result.Errors {
		messages = append(messages, e.Message)
	}
	return messages
}

func cantrips(id ChoiceID, values ...shared.SelectionID) Submission {
	return Submission{Category: shared.ChoiceCantrips, Source: shared.SourceClass, ChoiceID: id, Values: values}
}

// Door: Validator.Validate, a cantrip choice (the fixed-count check).
func (s *ChosenTwiceSuite) TestACantripChosenTwiceInOneChoice() {
	reqs := &Requirements{Cantrips: &CantripRequirement{
		ID: "cantrips", Count: 2, Options: []spells.Spell{spells.FireBolt, spells.MageHand},
	}}

	s.Equal([]string{"Fire Bolt is chosen more than once"},
		s.refusals(reqs, cantrips("cantrips", spells.FireBolt, spells.FireBolt)))
	s.Equal([]string{`"not-a-thing" is chosen more than once`},
		s.refusals(reqs, cantrips("cantrips", "not-a-thing", "not-a-thing")))
}

// Door: Validator.Validate, a spellbook choice.
func (s *ChosenTwiceSuite) TestASpellChosenTwiceInTheSpellbook() {
	reqs := &Requirements{Spellbook: &SpellbookRequirement{
		ID: "spellbook", Count: 2, Options: []spells.Spell{spells.MagicMissile, spells.Shield},
	}}

	s.Equal([]string{"Magic Missile is chosen more than once"}, s.refusals(reqs, Submission{
		Category: shared.ChoiceSpells, Source: shared.SourceClass, ChoiceID: "spellbook",
		Values: []shared.SelectionID{spells.MagicMissile, spells.MagicMissile},
	}))
}

// Door: Validator.Validate, a bonus cantrip that repeats a cantrip another
// choice already took: the same thing, chosen twice.
func (s *ChosenTwiceSuite) TestABonusCantripChosenInAnotherChoice() {
	reqs := &Requirements{
		Cantrips: &CantripRequirement{
			ID: "cantrips", Count: 1, Options: []spells.Spell{spells.FireBolt, spells.MageHand},
		},
		AdditionalCantrips: []*CantripRequirement{{
			ID: "bonus", Count: 1, Options: []spells.Spell{spells.FireBolt},
		}},
	}

	s.Equal([]string{"Fire Bolt is chosen more than once"},
		s.refusals(reqs, cantrips("cantrips", spells.FireBolt), cantrips("bonus", spells.FireBolt)))
}
