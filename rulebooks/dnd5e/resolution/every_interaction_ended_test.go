// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// Every interaction records what its machine ends and hands it back in
// Output.Ended, one entry per status ended on one holder, by the status's own
// name with the reason the piece gives (rpg-project#1729).

// poisoned is a status a cure lifts: it ends when the status "lifted" is given.
const poisoned = `{"name":"Poisoned","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"ends_when_given":"lifted"}],"again":"ignored"}`

// lifted is the status that cures it.
const lifted = `{"name":"Lifted","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`

// asleep is a status damage wakes.
const asleep = `{"name":"Asleep","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"ends_on":"damaged"}],"again":"ignored"}`

// charmed is a status a hit asks its holder to save against: a Charisma save
// of 10 or half the damage, and a failure ends it.
const charmed = `{"name":"Charmed","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"save_when":{"on":"damaged","ability":"charisma","dc":"half the damage","ends_on":"failure"}}],"again":"ignored"}`

// holdsOnTheHero is the hero holding one status the bard gave, on the sheets
// as the giving handed them back.
func (s *GiveStatusTestSuite) holdsOnTheHero(fixtures *ContestDamageTestSuite, id, words string) handed {
	return s.gives(fixtures, s.compiledAs(id, words), bardID, fixtures.saver(14), fixtures.bard(1))
}

// told is the one ending a list holds, asserted by what it says.
func (s *GiveStatusTestSuite) told(ended []encounter.ActivationResult, holder, name, reason string) {
	s.Require().Len(ended, 1, "one status ended, told once")
	s.Equal(encounter.ResultConditionRemoved, ended[0].Kind)
	s.Equal(encounter.MemberID(holder), ended[0].Address.MemberID)
	s.Equal(name, ended[0].Name)
	s.Equal(reason, ended[0].Reason)
}

// EXAMPLE 1. A cure inside a giving: the status that lifts Poisoned is given,
// and the giving hands back that Poisoned ended, with the reason the piece gives.
func (s *GiveStatusTestSuite) TestACureInsideAGivingTellsWhatItEnded() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "poisoned", poisoned)
	s.Require().Contains(s.namesOn(held.hero), "Poisoned", "she holds it before the cure")

	cured, err := GiveStatus(s.ctx, &GiveStatusInput{
		Interaction: s.interaction(fixtures, Participant{Character: held.hero}, Participant{Character: held.bard}),
		Member:      heroID, Library: s.compiledAs("lifted", lifted).Library, StatusID: "lifted",
		SourceID: bardID, Source: StatusSourceRef("lifted"), ApplicationID: "lifted:" + heroID,
	})
	s.Require().NoError(err)

	s.told(cured.Resolved.Ended, heroID, "Poisoned", "given_lifted")
	after := s.namesOn(s.sheetOr(fixtures, cured.Resolved, heroID, held.hero))
	s.Contains(after, "Lifted")
	s.NotContains(after, "Poisoned", "Poisoned is gone from her sheet")
}

// EXAMPLE 2. A hit wakes: a strike that hurts a sleeper hands back that Asleep
// ended, for the reason damaged.
func (s *GiveStatusTestSuite) TestAHitThatWakesTellsWhatItEnded() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "asleep", asleep)
	s.Require().Contains(s.namesOn(held.hero), "Asleep")

	out := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, passesEverySave)

	s.told(out.Ended, heroID, "Asleep", "damaged")
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, heroID, held.hero)), "she is awake")
}

// EXAMPLE 3. A failed save on a hit breaks the status: it is told once with the
// reason the save gives, and the roll is still on the strike's follow-ups.
func (s *GiveStatusTestSuite) TestAFailedSaveOnAHitTellsTheBreakOnce() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "charmed", charmed)
	s.Require().Contains(s.namesOn(held.hero), "Charmed")

	out := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)

	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1, "the roll is still told as a follow-up")
	s.rolled(rolls[0], heroID, abilities.CHA, failsEverySave-1, 10) // the hero's Charisma modifier is -1
	s.False(rolls[0].Save.Result.Success)
	s.told(out.Ended, heroID, "Charmed", "save_failed")
}

// EXAMPLE 4. Nothing ended: a hit on someone holding nothing that ends hands
// back an empty list. The hit on the sleeper comes first, from the same reader.
func (s *GiveStatusTestSuite) TestAHitThatEndsNothingTellsNothing() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "asleep", asleep)
	woken := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, passesEverySave)
	s.told(woken.Ended, heroID, "Asleep", "damaged")

	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, passesEverySave)

	s.Empty(out.Ended, "the bard held nothing that ends")
}

// EXAMPLE 5. A concentration a hit breaks is told once, as a concentration
// break, and is not also in Ended. The hit on the sleeper comes first, from the
// same reader, so the list is shown able to hold something.
func (s *GiveStatusTestSuite) TestAConcentrationBrokenByAHitIsNotAlsoToldAsEnded() {
	fixtures := s.fixtures()
	asleepHero := s.holdsOnTheHero(fixtures, "asleep", asleep)
	woken := s.bites(fixtures, heroID, asleepHero.hero, asleepHero.bard, hitsAnyone, passesEverySave)
	s.told(woken.Ended, heroID, "Asleep", "damaged")

	held := s.bardKeeps(fixtures, [2]string{"blessing", concentratesOn("Blessing", "constitution")})
	s.Require().Contains(s.namesOn(held.bard), "Blessing", "the keeper holds the blessing before the hit")
	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)

	s.Require().Len(out.ConcentrationBreaks, 1, "the break is told as concentration is told")
	s.Equal("Blessing", out.ConcentrationBreaks[0].Spell.Name)
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)), "the blessing is gone from the keeper")
	s.Empty(out.Ended, "and is not also told as an ending")
}

// wary is a status that Dodge lifts: it ends when the rulebook's dodging is
// given.
const wary = `{"name":"Wary","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_when_given":"dodging"}],"again":"ignored"}`

// EXAMPLE 6 (rpg-project#1732). An ending inside an activation is handed back
// once: in the activation's own effects, and not also in Output.Ended. The hit
// on the sleeper comes first, from the same reader, so Output.Ended is shown
// able to hold an ending.
func (s *GiveStatusTestSuite) TestAnEndingInsideAnActivationIsToldOnce() {
	fixtures := s.fixtures()
	asleepHero := s.holdsOnTheHero(fixtures, "asleep", asleep)
	woken := s.bites(fixtures, heroID, asleepHero.hero, asleepHero.bard, hitsAnyone, passesEverySave)
	s.told(woken.Ended, heroID, "Asleep", "damaged")

	compiled := s.compiledAs("wary", wary)
	given, err := s.giveFrom(fixtures, compiled, heroID, bardID, Participant{Character: fixtures.saver(14)}, Participant{Character: fixtures.bard(1)})
	s.Require().NoError(err)
	bard := s.sheetOr(fixtures, given.Resolved, bardID, fixtures.bard(1))
	s.Require().Contains(s.namesOn(bard), "Wary", "the bard holds it before Dodge")
	hero := s.sheetOr(fixtures, given.Resolved, heroID, fixtures.saver(14))

	machine, err := NewActivation(&ActivationInput{MemberID: bardID, Ability: refs.CombatAbilities.Dodge(), Roller: dice.NewRoller()})
	s.Require().NoError(err)
	interaction := s.interaction(fixtures, Participant{Character: hero}, Participant{Character: bard})
	interaction.Machine = machine
	out, err := Resolve(s.ctx, interaction)
	s.Require().NoError(err)

	activated, ok := out.Outcome.(ActivationOutcome)
	s.Require().True(ok, "Dodge is an activation, got %T", out.Outcome)
	var removed []ActivationEffect
	for _, effect := range activated.Effects {
		if effect.Kind == EffectConditionRemoved {
			removed = append(removed, effect)
		}
	}
	s.Require().Len(removed, 1, "the activation tells the ending once in its own effects")
	s.Equal(bardID, removed[0].TargetID)
	s.Equal("Wary", removed[0].Name)
	s.Equal("given_dodging", removed[0].Reason)
	s.Empty(out.Ended, "and the interaction does not tell it again")
}

// EXAMPLE 7 (rpg-project#1732). A removal a contest itself reports is told once
// across the whole output: in the contest's imposed effects, and not again in
// Output.Ended. The hit on the sleeper comes first, from the same reader.
func (s *GiveStatusTestSuite) TestAContestsOwnRemovalIsToldOnce() {
	fixtures := s.fixtures()
	asleepHero := s.holdsOnTheHero(fixtures, "asleep", asleep)
	woken := s.bites(fixtures, heroID, asleepHero.hero, asleepHero.bard, hitsAnyone, passesEverySave)
	s.told(woken.Ended, heroID, "Asleep", "damaged")

	hero, _ := s.cursedBoth("rest")
	owner := s.coordinatorOf(hero)
	machine := NewContest(&ContestInput{
		Gate: mockeryGate(), SaverID: heroID, Cause: mockedCause(), Roller: facedRoller{d20: straightRoll, other: psychicFace},
		Removal: &ConditionRemoval{Owner: owner, Reason: "broken"},
	})
	out, err := s.fixtures().resolve(hero, machine, nil, nil)
	s.Require().NoError(err)

	imposed := s.fixtures().outcome(out).Imposed
	s.Require().Len(imposed, 1, "the contest tells the removal once in its own effects")
	s.Equal("Cursed ended (broken)", imposed[0].Description)
	s.Empty(out.Ended, "and the interaction does not tell it again")
}

// EXAMPLE 8 (rpg-project#1732). An ending a cast only caused is not lost: the
// cast's damage wakes a sleeper, and the wake is in Output.Ended, because the
// cast's own outcome does not carry it. The cast's own outcome is shown to hold
// its damage and no removal first.
func (s *GiveStatusTestSuite) TestAnEndingACastOnlyCausedIsToldInEnded() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "asleep", asleep)
	s.Require().Contains(s.namesOn(held.hero), "Asleep")

	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(definition)
	definition.Cost = oneAction()
	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()), Definition: *definition, AttackerID: bardID, TargetIDs: []string{heroID},
		Roller: facedRoller{d20: straightRoll, other: psychicFace},
	})
	s.Require().NoError(err)
	out, err := fixtures.resolve(held.hero, machine, castCost(), held.bard)
	s.Require().NoError(err)

	outcome, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast produces a CastOutcome")
	s.Require().NotEmpty(outcome.Targets[0].Applied, "the cast carries what it imposed")
	s.Equal(ImposedDamage, outcome.Targets[0].Applied[0].Kind, "its damage")
	for _, effect := range outcome.Targets[0].Applied {
		s.NotEqual(ImposedConditionRemoved, effect.Kind, "and no removal of its own")
	}
	s.told(out.Ended, heroID, "Asleep", "damaged")
}
