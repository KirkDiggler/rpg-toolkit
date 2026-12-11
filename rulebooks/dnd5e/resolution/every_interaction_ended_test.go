// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// Every interaction hears what its machine ends and hands it back in
// Output.Ended, one entry per status ended on one holder, by the status's own
// name with the reason the piece gives (rpg-project#1729).

// poisoned is a status a cure lifts: it ends when the status "lifted" is given.
const poisoned = `{"name":"Poisoned","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"ends_when_given":"lifted"}],"again":"ignored"}`

// lifted is the status that cures it.
const lifted = `{"name":"Lifted","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`

// asleep is a status a hurt wakes.
const asleep = `{"name":"Asleep","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"ends_on":"hurt"}],"again":"ignored"}`

// charmed is a status a hit asks its holder to save against: a Charisma save
// of 10 or half the damage, and a failure ends it.
const charmed = `{"name":"Charmed","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"save_when":{"on":"hurt","ability":"charisma","dc":"half the damage","ends_on":"failure"}}],"again":"ignored"}`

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
// ended, for the reason hurt.
func (s *GiveStatusTestSuite) TestAHitThatWakesTellsWhatItEnded() {
	fixtures := s.fixtures()
	held := s.holdsOnTheHero(fixtures, "asleep", asleep)
	s.Require().Contains(s.namesOn(held.hero), "Asleep")

	out := s.bites(fixtures, heroID, held.hero, held.bard, hitsAnyone, passesEverySave)

	s.told(out.Ended, heroID, "Asleep", "hurt")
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
	s.told(woken.Ended, heroID, "Asleep", "hurt")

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
	s.told(woken.Ended, heroID, "Asleep", "hurt")

	held := s.bardKeeps(fixtures, [2]string{"blessing", concentratesOn("Blessing", "constitution")})
	s.Require().Contains(s.namesOn(held.bard), "Blessing", "the keeper holds the blessing before the hit")
	out := s.bites(fixtures, bardID, held.hero, held.bard, hitsAnyone, failsEverySave, passesEverySave)

	s.Require().Len(out.ConcentrationBreaks, 1, "the break is told as concentration is told")
	s.Equal("Blessing", out.ConcentrationBreaks[0].Spell.Name)
	s.Empty(s.namesOn(s.sheetOr(fixtures, out, bardID, held.bard)), "the blessing is gone from the keeper")
	s.Empty(out.Ended, "and is not also told as an ending")
}
