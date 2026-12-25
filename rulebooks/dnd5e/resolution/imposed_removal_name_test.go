// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// A removal an imposed effect carries says the status's name and the reason in
// fields of their own, beside the sentence (rpg-project#1736).

// aRemovalOf is the one removal an imposed list holds.
func aRemovalOf(t *testing.T, effects []ImposedEffect) ImposedEffect {
	t.Helper()
	var found []ImposedEffect
	for _, effect := range effects {
		if effect.Kind == ImposedConditionRemoved {
			found = append(found, effect)
		}
	}
	require.Len(t, found, 1, "one removal told")

	return found[0]
}

// A replacement an obeyed word makes: the condition's display name and the
// reason replaced.
func (s *ObeyTestSuite) TestAReplacementSaysTheConditionNameAndReason() {
	fixtures := s.fixtures()
	standing, err := conditions.NewProneCondition(heroID).ToJSON()
	s.Require().NoError(err)

	out, err := Obey(s.ctx, &ObeyInput{
		Interaction: s.interaction(fixtures,
			Participant{Character: fixtures.saver(14, standing)}, Participant{Character: fixtures.bard(1)}),
		Member: heroID, CasterID: bardID, Word: wordGrovel, Source: commandedRef(),
	})
	s.Require().NoError(err)

	removal := aRemovalOf(s.T(), out.Effects)
	s.Equal("Prone", removal.Name)
	s.Equal(ConditionReplacedReason, removal.Reason)
	s.Equal("Prone replaced by a newer instance", removal.Description, "the sentence is as it was")
}

// A removal the cast's gateless arm reads back from the activation it ran.
func TestACastsDeliveredRemovalSaysTheNameAndReasonTheActivationGave(t *testing.T) {
	address := dnd5eEvents.ConditionAddress{MemberID: "hero", ConditionRef: refs.Conditions.LinkedEffects().String(), SourceID: "blade-ward"}
	applied, err := deliveredEffects(*refs.Spells.Command(), []ActivationEffect{
		{Kind: EffectConditionRemoved, TargetID: "hero", Name: "Warded", Reason: "given_blade_ward", Address: address},
	})
	require.NoError(t, err)

	removal := aRemovalOf(t, applied)
	assert.Equal(t, "Warded", removal.Name)
	assert.Equal(t, "given_blade_ward", removal.Reason)
	assert.Equal(t, "Warded ended (given_blade_ward)", removal.Description, "the sentence is as it was")
}

// waryBoth is a status Dodge lifts and a hit wakes.
const waryBoth = `{"name":"Wary","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_when_given":"dodging"},{"ends_on":"damaged"}],"again":"refused"}`
