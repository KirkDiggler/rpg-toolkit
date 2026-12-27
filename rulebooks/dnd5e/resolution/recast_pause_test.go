// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestARecastThatStopsToAskHasEndedTheOldConcentration: the cleric keeps
// Bless up on the hero and casts Bane at the hero, who holds a Resistance
// die. Casting a second concentration spell ends the first at once, so the
// cast that stops to ask on the hero's save has already ended Bless: the
// pause tells the break, recast, and the cleric no longer concentrates on
// it. Declined, the resume tells no break again, and the cleric
// concentrates on Bane.
func (s *CastStatusTestSuite) TestARecastThatStopsToAskHasEndedTheOldConcentration() {
	party := s.blessed()
	party[0] = s.scenes.member(heroID, append(statusesOfParticipant(party[0]), status.Data{ID: "resistance"})...)

	paused, err := s.castIn(spells.Bane, "bane-1", []string{heroID}, "", facedRoller{d20: 2, other: 1}, party...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed, "the cast stops to ask the hero")
	s.Require().Len(paused.ConcentrationBreaks, 1, "the old concentration's end is told at the pause")
	s.Equal("recast", paused.ConcentrationBreaks[0].Reason)
	s.Equal(blessIdentity(), paused.ConcentrationBreaks[0].Spell)
	for _, held := range statusesOf(paused, courierClericID) {
		s.NotEqual("bless-1", held.Link, "nothing of Bless is still kept")
	}

	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(), Roller: facedRoller{d20: 2, other: 1}})
	s.Require().NoError(err)
	out, err := s.scenes.resolveWith(m, facedRoller{d20: 2, other: 1}, s.party(paused)...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(out.ConcentrationBreaks, "told once, at the pause")
	var keeps string
	for _, held := range statusesOf(out, courierClericID) {
		if held.ID == status.ConcentratingID {
			keeps = held.Link
		}
	}
	s.Equal("bane-1", keeps, "the cleric concentrates on Bane")
}

// statusesOfParticipant is what p holds as saved.
func statusesOfParticipant(p Participant) []status.Data {
	if p.Character != nil {
		return p.Character.Statuses
	}
	if p.Monster != nil {
		return p.Monster.Statuses
	}
	return nil
}
