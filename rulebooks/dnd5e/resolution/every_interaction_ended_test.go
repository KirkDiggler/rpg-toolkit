// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// Every interaction records what its machine ends and hands it back in
// Output.Ended, one entry per status ended on one holder, by the status's own
// name with the reason the piece gives (rpg-project#1729).

// poisoned is a status a cure lifts: it ends when the status "lifted" is given.
const poisoned = `{"name":"Poisoned","changes":[{"disadvantage":"attacks"}],` +
	`"maintenance":[{"ends_when_given":"lifted"}],"again":"refused"}`

// lifted is the status that cures it.
const lifted = `{"name":"Lifted","changes":[{"advantage":"saves"}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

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

// wary is a status that Dodge lifts: it ends when the rulebook's dodging is
// given.
const wary = `{"name":"Wary","changes":[{"advantage":"saves"}],` +
	`"maintenance":[{"ends_when_given":"dodging"}],"again":"refused"}`
