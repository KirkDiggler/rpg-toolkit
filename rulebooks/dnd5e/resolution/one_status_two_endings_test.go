// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// One status that says two ways to end, hit once (rpg-project#1740). Damage
// ends the status at once; the same hit also asks the holder the question the
// status carries. An answer that names an ending for a status that has already
// ended inside the interaction changes nothing and refuses nothing: the hit
// lands, the question is still rolled, and the ending is told once.

const (
	// tranceHeldByDamageOrConcentration is a blessing its giver keeps up by
	// concentrating, and that damage ends too. The concentration is asked
	// first, then damage ends it.
	tranceHeldByDamageOrConcentration = `{"name":"Trance","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"concentration":"constitution"},{"ends_on":"damaged"}],"again":"ignored"}`

	// tranceHeldByDamageOrSave is the same, its question a save of its own.
	tranceHeldByDamageOrSave = `{"name":"Trance","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":13,"ends_on":"failure"}},{"ends_on":"damaged"}],"again":"ignored"}`

	// tranceOnTheReceiver is the save form with no keeper: only its holder.
	tranceOnTheReceiver = `{"name":"Trance","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"save_when":{"on":"damaged","ability":"wisdom","dc":13,"ends_on":"failure"}},{"ends_on":"damaged"}],"again":"ignored"}`

	// damageFirst asks nothing of the hit: damage ends it before any question.
	tranceDamageFirst = `{"name":"Trance","kept_by":"giver","changes":[{"advantage":"saves"}],` +
		`"maintenance":[{"ends_on":"damaged"},{"concentration":"constitution"}],"again":"ignored"}`
)

// aWakeIsTold gives Ended its positive for the test that calls it: a hit on a
// sleeper hands back one ending.
func (s *GiveStatusTestSuite) aWakeIsTold(fixtures *ContestDamageTestSuite) {
	held := s.holdsOnTheHero(fixtures, "asleep", asleep)
	woken := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, passesEverySave)
	s.told(woken.Ended, heroID, "Asleep", "damaged")
}

// bardIsBitten is the wolf biting the bard, who keeps the status, with the
// d20 the status's question is rolled on.
func (s *GiveStatusTestSuite) bardIsBitten(fixtures *ContestDamageTestSuite, words string, d20 int) (handed, *Output) {
	held := s.bardKeeps(fixtures, [2]string{"trance", words})
	s.Require().Equal([]string{"Trance"}, s.namesOn(held.bard), "the keeper holds it before the hit")
	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, d20, passesEverySave)
	s.Less(s.sheetOr(fixtures, out, bardID, held.bard).HitPoints, held.bard.HitPoints, "the bite's damage stands")
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)), "the status is gone from the keeper")
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, heroID, held.hero)), "and from the receiver")

	return held, out
}

// told twice: the keeper's and the receiver's entry of one status are two
// holders, and each is told once with the reason damage gave.
func (s *GiveStatusTestSuite) toldOnEachHolder(ended []encounter.ActivationResult) {
	s.Require().Len(ended, 2, "one ending per holder")
	holders := []string{string(ended[0].Address.MemberID), string(ended[1].Address.MemberID)}
	s.ElementsMatch([]string{heroID, bardID}, holders)
	for _, one := range ended {
		s.Equal("Trance", one.Name)
		s.Equal("damaged", one.Reason)
	}
}

// (a) A concentration the same hit damage-ends, the check failed: the hit
// lands, the check is rolled and recorded, and the ending is told once as the
// break, with the reason damage gave.
func (s *GiveStatusTestSuite) TestAConcentrationDamageEndsIsToldOnceWhenItsCheckFails() {
	fixtures := s.fixtures()
	s.aWakeIsTold(fixtures)
	s.aCheckIsTold(fixtures)

	_, out := s.bardIsBitten(fixtures, tranceHeldByDamageOrConcentration, failsEverySave)

	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1, "the check that was asked is still rolled")
	s.rolled(rolls[0], bardID, abilities.CON, failsEverySave+1, hitDC)
	s.False(rolls[0].Save.Result.Success)
	s.Require().Len(out.ConcentrationBreaks, 1, "the ending is told once")
	s.Equal("damaged", out.ConcentrationBreaks[0].Reason)
	s.Equal("Trance", out.ConcentrationBreaks[0].Spell.Name)
	s.Empty(out.Ended, "and not again in Ended")
	s.Empty(out.ConcentrationChecks, "a failed check is no kept check")
}

// (a) The same, the check passed: the roll is a kept check, and the ending is
// still told once.
func (s *GiveStatusTestSuite) TestAConcentrationDamageEndsIsToldOnceWhenItsCheckPasses() {
	fixtures := s.fixtures()
	s.aWakeIsTold(fixtures)

	_, out := s.bardIsBitten(fixtures, tranceHeldByDamageOrConcentration, passesEverySave)

	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1, "the check that was asked is still rolled")
	s.rolled(rolls[0], bardID, abilities.CON, passesEverySave+1, hitDC)
	s.True(rolls[0].Save.Result.Success)
	s.Require().Len(out.ConcentrationChecks, 1, "a made check is told as one")
	s.Require().Len(out.ConcentrationBreaks, 1, "and the ending is told once")
	s.Equal("damaged", out.ConcentrationBreaks[0].Reason)
	s.Empty(out.Ended, "and not again in Ended")
}

// (b) A save the status asks of the hit, failed, on a status damage also ends:
// the hit lands and the roll stands; the ending is told once per holder with
// the reason damage gave, not the save's.
func (s *GiveStatusTestSuite) TestASaveOnAStatusDamageEndsIsToldOnceWhenItFails() {
	fixtures := s.fixtures()
	s.aBreakIsTold(fixtures)

	_, out := s.bardIsBitten(fixtures, tranceHeldByDamageOrSave, failsEverySave)

	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1, "the save that was asked is still rolled")
	s.rolled(rolls[0], bardID, abilities.WIS, failsEverySave, songDCForTrance)
	s.False(rolls[0].Save.Result.Success)
	s.toldOnEachHolder(out.Ended)
	s.Empty(out.ConcentrationBreaks, "it is no concentration")
}

// songDCForTrance is the difficulty the trance's save writes for itself.
const songDCForTrance = 13

// (b) The same save, passed: a pass ends nothing and was never going to
// refuse; the ending damage gave is told once. This pins today's behaviour.
func (s *GiveStatusTestSuite) TestASaveOnAStatusDamageEndsIsToldOnceWhenItPasses() {
	fixtures := s.fixtures()
	s.aBreakIsTold(fixtures)

	_, out := s.bardIsBitten(fixtures, tranceHeldByDamageOrSave, passesEverySave)

	rolls := s.struckBy(out).FollowUps
	s.Require().Len(rolls, 1, "the save that was asked is still rolled")
	s.rolled(rolls[0], bardID, abilities.WIS, passesEverySave, songDCForTrance)
	s.True(rolls[0].Save.Result.Success)
	s.toldOnEachHolder(out.Ended)
	s.Empty(out.ConcentrationBreaks, "it is no concentration")
}

// Damage that ends the status BEFORE any question is asked asks nothing: the
// hit lands, the ending is told once and no check is rolled. This pins today's
// behaviour for the other authoring order.
func (s *GiveStatusTestSuite) TestADamageEndingBeforeTheQuestionAsksNothing() {
	fixtures := s.fixtures()
	s.aCheckIsTold(fixtures)

	held := s.bardKeeps(fixtures, [2]string{"trance", tranceDamageFirst})
	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)

	s.Less(s.sheetOr(fixtures, out, bardID, held.bard).HitPoints, held.bard.HitPoints, "the bite's damage stands")
	s.Require().Len(out.ConcentrationBreaks, 1, "the ending is told once")
	s.Equal("damaged", out.ConcentrationBreaks[0].Reason)
	s.Empty(s.struckBy(out).FollowUps, "no question was asked of a status that had ended")
}

// (c) A cast that damages the keeper, who holds the concentration damage also
// ends: the cast lands, the check is rolled, the ending is told once.
func (s *GiveStatusTestSuite) TestACastThatDamagesAConcentrationDamageEndsIsToldOnce() {
	fixtures := s.fixtures()
	s.aWakeIsTold(fixtures)
	held := s.bardKeeps(fixtures, [2]string{"trance", tranceHeldByDamageOrConcentration})

	out := s.castsMockeryAt(fixtures, bardID, held)

	outcome, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast produces a CastOutcome")
	s.Require().NotEmpty(outcome.Targets[0].Applied)
	s.Equal(ImposedDamage, outcome.Targets[0].Applied[0].Kind, "the cast's damage stands")
	s.Require().Len(outcome.FollowUps, 1, "the check that was asked is still rolled")
	s.rolled(outcome.FollowUps[0], bardID, abilities.CON, straightRoll+1, hitDC)
	s.Require().Len(out.ConcentrationBreaks, 1, "the ending is told once")
	s.Equal("damaged", out.ConcentrationBreaks[0].Reason)
	s.Empty(out.Ended, "and not again in Ended")
}

// (c) The same cast on the receiver of the save form: the ending is told once
// and the roll stands.
func (s *GiveStatusTestSuite) TestACastThatDamagesASaveStatusDamageEndsIsToldOnce() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "trance", tranceOnTheReceiver)

	out := s.castsMockeryAt(fixtures, heroID, held)

	outcome, ok := out.Outcome.(CastOutcome)
	s.Require().True(ok, "a cast produces a CastOutcome")
	s.Equal(ImposedDamage, outcome.Targets[0].Applied[0].Kind, "the cast's damage stands")
	s.Require().Len(outcome.FollowUps, 1, "the save that was asked is still rolled")
	s.rolled(outcome.FollowUps[0], heroID, abilities.WIS, straightRoll+1, songDCForTrance)
	s.told(out.Ended, heroID, "Trance", "damaged")
}

// castsMockeryAt is the bard casting Vicious Mockery at a target; the d20 is
// straightRoll, which fails the target's save so the damage lands.
func (s *GiveStatusTestSuite) castsMockeryAt(fixtures *ContestDamageTestSuite, target string, held handed) *Output {
	definition := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.ViciousMockery, SpellSaveDC: spellSaveDC})
	s.Require().NotNil(definition)
	definition.Cost = oneAction()
	machine, err := NewAction(&ActionInput{
		ApplicationID: testApplicationID(s.T()), Definition: *definition, AttackerID: bardID, TargetIDs: []string{target},
		Roller: facedRoller{d20: straightRoll, other: psychicFace},
	})
	s.Require().NoError(err)
	out, err := fixtures.resolve(held.hero, machine, castCost(), held.bard)
	s.Require().NoError(err)

	return out
}
