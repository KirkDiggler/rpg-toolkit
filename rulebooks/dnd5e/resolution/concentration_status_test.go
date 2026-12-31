// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// blessIdentity is Bless as the record names the spell a hold keeps up.
func blessIdentity() encounter.SpellIdentity {
	d := spells.CastDefinition(spells.CastDefinitionInput{Spell: spells.Bless})
	return encounter.SpellIdentity{Ref: d.Ref.String(), Name: d.Name}
}

// blessed is the party after the cleric blesses the hero, concentrating.
func (s *CastStatusTestSuite) blessed() []Participant {
	cast, err := s.castIn(spells.Bless, "bless-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Require().Contains(links(statusesOf(cast, courierClericID)), status.ConcentratingID)
	return s.party(cast)
}

// strikeTheCleric is the hero's dagger at the concentrating cleric on faces.
func (s *CastStatusTestSuite) strikeTheCleric(party []Participant, faces ...int) *Output {
	roller := &facesRoller{faces: faces}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: courierClericID, Definition: dagger(), Chooser: takeEveryOffer{}, Roller: roller,
	}), roller, party...)
	s.Require().NoError(err)
	s.Empty(roller.faces, "the script is spent")
	return out
}

// TestAFailedConcentrationSaveIsABreakInTheRecord: the blow's concentration
// save fails; the break names the cleric, Bless, "damage", the failed save,
// and the hero's blessing that came off. The save is told on the break, not
// on Saved as well; the blessing's removal under the break says its own
// reason, concentration_broken (concentrating's lets-go), not the break's
// word, and the hold is told as its break alone.
func (s *CastStatusTestSuite) TestAFailedConcentrationSaveIsABreakInTheRecord() {
	out := s.strikeTheCleric(s.blessed(), 18, 1, 3, 1)

	s.Empty(out.ConcentrationChecks)
	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal(encounter.MemberID(courierClericID), broke.Caster)
	s.Equal(blessIdentity(), broke.Spell)
	s.Equal(string(status.ReasonDamaged), broke.Reason, "the rulebook's reason, no vocabulary of the break's own")
	s.Equal("its holder failed to keep concentrating", broke.Description, "concentrating's own line for it")
	s.Require().NotNil(broke.Save, "the failed save rides the break")
	s.Equal(encounter.MemberID(courierClericID), broke.Save.Saver)
	s.False(broke.Save.Succeeded)
	s.Equal(1, broke.Save.Roll)
	s.Require().Len(broke.Removed, 1)
	s.Equal(encounter.MemberID(heroID), broke.Removed[0].Address.MemberID)
	s.Equal(ref("blessed"), broke.Removed[0].Address.StatusRef)
	s.Equal(string(status.ReasonConcentrationBroken), broke.Removed[0].Reason, "the blessing's own reason, not the break's")
	s.Empty(out.Saved, "the concentration save is told once, on its break")
	s.False(endedHas(out, heroID, ref("blessed")), "what came off is told once, under the break, not on Ended as well")
	s.NotContains(endedReasons(out), [3]string{courierClericID, ref(status.ConcentratingID), string(status.ReasonDamaged)},
		"the hold is told once, as its break")
}

// TestAMadeConcentrationSaveIsACheckInTheRecord: the save is made; the
// check names Bless and the save, nothing broke, and Saved stays empty.
func (s *CastStatusTestSuite) TestAMadeConcentrationSaveIsACheckInTheRecord() {
	out := s.strikeTheCleric(s.blessed(), 18, 1, 3, 20)

	s.Empty(out.ConcentrationBreaks)
	s.Require().Len(out.ConcentrationChecks, 1)
	check := out.ConcentrationChecks[0]
	s.Equal(blessIdentity(), check.Spell)
	s.Equal(encounter.MemberID(courierClericID), check.Save.Saver)
	s.True(check.Save.Succeeded)
	s.Equal(20, check.Save.Roll)
	s.Empty(out.Saved, "the concentration save is told once, on its check")
}

// TestARestEndsTheHoldWithTheRestsWord: a long rest ends the spell's
// lasting (rested), which ends the hold through its link; the break says
// "rested", the word the statuses the rest ended are told, with no save.
// What came off is told under the break only (line 28 reversed: a
// removal is told once).
func (s *CastStatusTestSuite) TestARestEndsTheHoldWithTheRestsWord() {
	party := s.blessed()
	out, err := LongRest(s.ctx, &LongRestInput{Character: party[2].Character, Others: party[:2], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	broke := out.ConcentrationBreaks[0]
	s.Equal(blessIdentity(), broke.Spell)
	s.Equal("rested", broke.Reason, "the word the statuses it ended are told")
	s.Equal("a rest ended it", broke.Description)
	s.Nil(broke.Save)
	s.Require().Len(broke.Removed, 1)
	s.Equal(encounter.MemberID(heroID), broke.Removed[0].Address.MemberID)
	for _, e := range out.Ended {
		s.False(string(e.Address.MemberID) == heroID && e.Address.StatusRef == ref("blessed"),
			"the blessing is told once, under the break, not in the rest's Ended as well")
	}
}

// TestADepartureEndsTheHoldWithTheDepartureWord: the cleric leaves; the
// break says "departed" ([DepartedReason]).
func (s *CastStatusTestSuite) TestADepartureEndsTheHoldWithTheDepartureWord() {
	party := s.blessed()
	out, err := Depart(s.ctx, &DepartInput{Character: party[2].Character, Others: party[:2], Game: s.scenes.game})
	s.Require().NoError(err)
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal(blessIdentity(), out.ConcentrationBreaks[0].Spell)
	s.Equal(DepartedReason, out.ConcentrationBreaks[0].Reason)
	s.Equal("the one holding or keeping it left the run", out.ConcentrationBreaks[0].Description)
	s.Nil(out.ConcentrationBreaks[0].Save)
}

// ConcentrationWordsTestSuite holds the reason mapping to the rulebook's
// statuses.
type ConcentrationWordsTestSuite struct {
	suite.Suite
}

func TestConcentrationWordsSuite(t *testing.T) {
	suite.Run(t, new(ConcentrationWordsTestSuite))
}

// TestEveryReasonConcentratingCanEndWithHasAWord: concentrating's own
// endings, the leaf's replace (its Again), a departure, and, through its
// link, every ending of spell_lasting: each has a legacy word.
func (s *ConcentrationWordsTestSuite) TestEveryReasonConcentratingCanEndWithHasAWord() {
	whys := []generic.Value{generic.Replaced, status.ReasonDeparted}
	found := 0
	for _, st := range status.Rulebook() {
		if st.Name != status.ConcentratingID && st.Name != status.SpellLastingID {
			continue
		}
		found++
		for _, ending := range st.Ends {
			whys = append(whys, ending.Why)
		}
	}
	s.Require().Equal(2, found, "the rulebook holds concentrating and spell_lasting")
	for _, why := range whys {
		s.Run(string(why), func() {
			s.NotEmpty(why, "every ending names its reason")
			cause, err := breakCause(goneRecord{Holder: "c", Gone: generic.Gone{Status: status.ConcentratingID, Link: "l", Why: why}}, nil)
			s.Require().NoError(err)
			s.NotEmpty(cause.reason())
			words, err := status.RulebookGame().EndedWords(&status.EndedWordsInput{Status: status.ConcentratingID, Why: cause.why})
			s.Require().NoError(err, "every reason a break is told with is worded for concentrating")
			s.NotEmpty(words.Words)
		})
	}
}

// TestAHoldEndedThroughItsLinkTakesWhatEndedTheLink: concentrating ended
// "ended" takes the word of what ended first under its link.
func (s *ConcentrationWordsTestSuite) TestAHoldEndedThroughItsLinkTakesWhatEndedTheLink() {
	hold := goneRecord{Holder: "c", Gone: generic.Gone{Status: status.ConcentratingID, Link: "l", Why: generic.Ended}}
	all := []goneRecord{
		{Holder: "c", Gone: generic.Gone{Status: status.SpellLastingID, Link: "l", Why: status.ReasonExpired}},
		hold,
	}
	cause, err := breakCause(hold, all)
	s.Require().NoError(err)
	s.Equal(status.ReasonExpired, cause.why, "the rulebook's reason for what ended the link")

	_, err = breakCause(goneRecord{Gone: generic.Gone{Status: status.ConcentratingID, Why: "nonsense"}}, nil)
	s.ErrorIs(err, ErrBadStep, "a reason with no word is refused")
}

// TestAHoldEmptiedByItsKeepersRestIsToldAsTheRest: a rest reaches the
// spell's lasting before the hold, and the link it empties ends the hold
// members_empty. The hold was still ended by the rest, so its break says
// rested, not members_empty. A target's status ending under the link is not
// its keeper's, and the hold keeps members_empty.
func (s *ConcentrationWordsTestSuite) TestAHoldEmptiedByItsKeepersRestIsToldAsTheRest() {
	hold := goneRecord{Holder: "c", Gone: generic.Gone{Status: status.ConcentratingID, Link: "l", Why: status.ReasonMembersEmpty}}
	cause, err := breakCause(hold, []goneRecord{
		{Holder: "c", Gone: generic.Gone{Status: status.SpellLastingID, Link: "l", Why: status.ReasonRested}},
		hold,
	})
	s.Require().NoError(err)
	s.Equal(status.ReasonRested, cause.why)

	cause, err = breakCause(hold, []goneRecord{
		{Holder: "target", Gone: generic.Gone{Status: "blessed", Link: "l", Why: status.ReasonDeparted}},
		hold,
	})
	s.Require().NoError(err)
	s.Equal(status.ReasonMembersEmpty, cause.why, "a target's ending is not its keeper's")
}
