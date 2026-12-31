// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// resisting is party with the cleric also holding a Resistance die of
// someone else's giving.
func resisting(party []Participant) []Participant {
	for i := range party {
		if party[i].Character != nil && party[i].Character.ID == courierClericID {
			party[i].Character.Statuses = append(party[i].Character.Statuses, status.Data{ID: "resistance"})
		}
	}
	return party
}

// afterThePause is party with each sheet the pause wrote back in place of
// its own, whole: the blow it landed included.
func afterThePause(party []Participant, out *Output) []Participant {
	for i := range party {
		for _, ch := range out.DirtyCharacters {
			if party[i].Character != nil && ch.ID == party[i].Character.ID {
				party[i] = Participant{Character: ch}
			}
		}
	}
	return party
}

// strikeTheResistingCleric is the hero's dagger at the cleric over party
// with nobody choosing for the cleric, on faces: the concentration save
// pauses on the cleric's die. It returns the pause's output.
func (s *CastStatusTestSuite) strikeTheResistingCleric(party []Participant, faces ...int) *Output {
	roller := &facesRoller{faces: faces}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: courierClericID, Definition: dagger(), Roller: roller,
	}), roller, party...)
	s.Require().NoError(err, "a legal attack is never refused because two statuses meet")
	s.Empty(roller.faces)
	s.Require().NotNil(out.Posed, "the concentration save pauses on the cleric's die")
	return out
}

// resumeTheCleric answers the pause, rolling faces, over party as the
// pause left it.
func (s *CastStatusTestSuite) resumeTheCleric(paused *Output, party []Participant, answer Answer, faces ...int) *Output {
	roller := &facesRoller{faces: faces}
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: answer, Roller: roller})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(m, roller, afterThePause(party, paused)...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(roller.faces)
	return out
}

// TestAResistedConcentrationSavePausesOnTheDie: the hero's dagger hits
// the cleric, concentrating on Bless and holding a Resistance die, with
// nobody choosing for her. The concentration save is heard on hurt, which
// the strike hears where it can pause: it stops on her die, showing the
// save's 5 (9 against DC 10). Taken, the die's 2 makes it (11) and she
// keeps Bless; declined, the save fails and Bless breaks for damage.
func (s *CastStatusTestSuite) TestAResistedConcentrationSavePausesOnTheDie() {
	s.Run("taken: the save is made and Bless is kept", func() {
		party := resisting(s.blessed())
		paused := s.strikeTheResistingCleric(party, 18, 1, 3, 5)
		s.Equal(courierClericID, paused.Posed.Ask.Audience)
		s.Equal(*status.RefOf("resistance"), paused.Posed.Ask.Offer.Ref)
		s.Equal(5, paused.Posed.Ask.Roll)
		s.Equal(9, paused.Posed.Ask.Total)

		out := s.resumeTheCleric(paused, party, Take(""), 2)
		s.Empty(out.ConcentrationBreaks)
		s.Require().Len(out.ConcentrationChecks, 1)
		s.True(out.ConcentrationChecks[0].Save.Succeeded)
		s.Equal(11, out.ConcentrationChecks[0].Save.Total)
		s.Equal(blessIdentity(), out.ConcentrationChecks[0].Spell)
		s.Contains(links(statusesOf(out, courierClericID)), status.ConcentratingID, "she keeps concentrating")
		s.NotContains(links(statusesOf(out, courierClericID)), "resistance", "the die is spent")
	})
	s.Run("declined: the save fails and Bless breaks", func() {
		party := resisting(s.blessed())
		paused := s.strikeTheResistingCleric(party, 18, 1, 3, 5)
		out := s.resumeTheCleric(paused, party, Decline())
		s.Empty(out.ConcentrationChecks)
		s.Require().Len(out.ConcentrationBreaks, 1)
		s.Equal(string(status.ReasonDamaged), out.ConcentrationBreaks[0].Reason)
		s.Require().NotNil(out.ConcentrationBreaks[0].Save)
		s.Equal(9, out.ConcentrationBreaks[0].Save.Total)
		s.NotContains(links(statusesOf(out, courierClericID)), status.ConcentratingID)
		s.Contains(links(statusesOf(out, courierClericID)), "resistance", "the die is kept")
	})
}

// TestAnUnseatedResistedConcentrationSaveTakesTheDieAtOnce: a chooser
// that answers for the cleric takes her die at once; nothing pauses, the
// save is made and Bless is kept.
func (s *CastStatusTestSuite) TestAnUnseatedResistedConcentrationSaveTakesTheDieAtOnce() {
	roller := &facesRoller{faces: []int{18, 1, 3, 5, 2}}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: courierClericID, Definition: dagger(), Roller: roller,
		Chooser: answersOnly{audience: courierClericID},
	}), roller, resisting(s.blessed())...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(roller.faces)
	s.Empty(out.ConcentrationBreaks)
	s.Require().Len(out.ConcentrationChecks, 1)
	s.True(out.ConcentrationChecks[0].Save.Succeeded)
}

// TestAResistedConcentrationSaveIsToldOnceAcrossTheResume: the blow has
// landed when the cleric's concentration save stops for her die, so the
// pause tells the strike and its damage and writes her sheet back with it;
// the save is still open, so no check is told yet. The resume tells the
// strike's Continued half, the check once and the die taken, and lands the
// blow on nobody again.
func (s *CastStatusTestSuite) TestAResistedConcentrationSaveIsToldOnceAcrossTheResume() {
	party := resisting(s.blessed())
	paused := s.strikeTheResistingCleric(party, 18, 1, 3, 5)
	hit, ok := paused.Outcome.(StrikeOutcome)
	s.Require().True(ok, "the settled hit is told at the pause")
	s.True(hit.Hit)
	s.Equal(6, hit.Damage, "the blow is told once, at the pause")
	s.False(hit.Continued)
	s.Empty(paused.ConcentrationChecks, "the save is still open")
	s.Empty(paused.ConcentrationBreaks)
	s.Empty(paused.Saved)
	landed := hitPointsOf(paused, courierClericID)

	out := s.resumeTheCleric(paused, party, Take(""), 2)
	struck, ok := out.Outcome.(StrikeOutcome)
	s.Require().True(ok)
	s.Equal(StrikeOutcome{Continued: true, AttackerID: heroID, TargetID: courierClericID}, struck,
		"the resume tells only what came after the hit")
	s.Equal(landed, hitPointsOf(out, courierClericID), "and lands once, at the pause")
	s.Require().Len(out.ConcentrationChecks, 1, "the check is told once")
	s.Require().Len(out.Acts, 1, "the cleric's die, taken")
	s.Require().NotNil(out.Acts[0].Taken)
	s.Equal(courierClericID, out.Acts[0].Taken.By)
}

// TestAClericConcentratingOnHerOwnResistanceIsAskedForItsDie: the cleric
// casts Resistance on herself, concentrating on it, and the hero hits
// her. Her concentration save pauses on the spell's own die; taken, the
// save is made (11), and the die spent empties the spell, which ends by
// its own rule ("members_empty"), not by the damage.
func (s *CastStatusTestSuite) TestAClericConcentratingOnHerOwnResistanceIsAskedForItsDie() {
	cast, err := s.castIn(spells.Resistance, "res-1", []string{courierClericID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(cast)
	paused := s.strikeTheResistingCleric(party, 18, 1, 5)
	s.Equal(*status.RefOf("resistance"), paused.Posed.Ask.Offer.Ref)

	out := s.resumeTheCleric(paused, party, Take(""), 2)
	s.Require().Len(out.ConcentrationChecks, 1)
	s.True(out.ConcentrationChecks[0].Save.Succeeded, "the die made the save")
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal("members_empty", out.ConcentrationBreaks[0].Reason, "the spent die ends the spell, not the blow")
	s.Nil(out.ConcentrationBreaks[0].Save)
}
