// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/dice"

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

// A contest's own removal of a held status: the status's own name, the reason
// the contest was asked with.
func (s *GiveStatusTestSuite) TestAContestsRemovalSaysTheStatusNameAndReason() {
	hero, _ := s.cursedBoth("rest")
	owner := s.coordinatorOf(hero)
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), Roller: facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &ConditionRemoval{Owner: owner, Reason: "broken"},
	})
	out, err := s.fixtures().resolve(hero, machine, nil, nil)
	s.Require().NoError(err)

	removal := aRemovalOf(s.T(), s.fixtures().outcome(out).Imposed)
	s.Equal("Cursed", removal.Name)
	s.Equal("broken", removal.Reason)
	s.Equal("Cursed ended (broken)", removal.Description, "the sentence is as it was")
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
	`"maintenance":[{"ends_when_given":"dodging"},{"ends_on":"damaged"}],"again":"ignored"}`

// One status told three ways names itself the same way each time: an
// activation's effect, an imposed effect and an Output.Ended entry.
func (s *GiveStatusTestSuite) TestAnActivationAnImposedEffectAndEndedNameOneStatusAlike() {
	fixtures := s.fixtures()
	compiled := s.compiledAs("wary", waryBoth)

	// Ended: a hit wakes the hero.
	held := s.gives(fixtures, compiled, bardID, fixtures.saver(14), fixtures.bard(1))
	hit := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, passesEverySave)
	s.Require().Len(hit.Ended, 1, "the hit ended it")
	s.Equal("Wary", hit.Ended[0].Name)
	s.Equal("damaged", hit.Ended[0].Reason)

	// Imposed: a contest removes the hero's own coordinator.
	removing := s.gives(fixtures, compiled, bardID, fixtures.saver(14), fixtures.bard(1))
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), Roller: facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &ConditionRemoval{Owner: s.coordinatorOf(removing.hero), Reason: "damaged"},
	})
	contested, err := s.fixtures().resolve(removing.hero, machine, nil, nil)
	s.Require().NoError(err)
	imposed := aRemovalOf(s.T(), s.fixtures().outcome(contested).Imposed)
	s.Equal(hit.Ended[0].Name, imposed.Name, "the imposed effect names it as Ended does")
	s.Equal(hit.Ended[0].Reason, imposed.Reason, "for the same reason")

	// Activation: the bard holds it and uses Dodge.
	given, err := s.giveFrom(fixtures, compiled, heroID, bardID, Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	s.Require().NoError(err)
	dodging, err := NewActivation(&ActivationInput{MemberID: bardID, Ability: refs.CombatAbilities.Dodge(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	interaction := s.interaction(fixtures,
		Participant{Character: s.sheetOr(fixtures, given.Resolved, heroID, fixtures.saver(14))},
		Participant{Character: s.sheetOr(fixtures, given.Resolved, bardID, fixtures.bard(1))})
	interaction.Machine = dodging
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)
	var effect *ActivationEffect
	for i, e := range out.Outcome.(ActivationOutcome).Effects {
		if e.Kind == EffectConditionRemoved {
			effect = &out.Outcome.(ActivationOutcome).Effects[i]
		}
	}
	s.Require().NotNil(effect, "Dodge lifted it")
	s.Equal(hit.Ended[0].Name, effect.Name, "the activation's effect names it as Ended does")
	s.Equal("given_dodging", effect.Reason)
}
