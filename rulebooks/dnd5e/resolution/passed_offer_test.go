// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// passed is out's passed-over offers as holder, status, audience and why.
func passed(out *Output) [][4]string {
	var got [][4]string
	for _, p := range out.Passed {
		got = append(got, [4]string{p.Holder, p.Status, p.Ask.Audience, string(p.Why)})
	}
	return got
}

// TestAnOfferAtABoundaryIsPassedOverAndTold: a status offering at its
// holder's turn end, where the call cannot pause and nobody chooses, does
// not refuse the turn end: the offer is passed over and told on the
// output, the ask as it would have been put.
func (s *BoundaryStatusesTestSuite) TestAnOfferAtABoundaryIsPassedOverAndTold() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)}},
		s.scenes.member(heroID, status.Data{ID: "turnoffer"}))
	s.Require().NoError(err, "the turn end is not refused")
	s.Equal([][4]string{{heroID, "turnoffer", heroID, string(PassedCannotPause)}}, passed(out))
	s.Equal(*status.RefOf("turnoffer"), out.Passed[0].Ask.Offer.Ref)
}

// TestAResistedTurnEndSaveIsPassedOverNotRefused: the hero holds failsaver
// (a Constitution save at its turn end, ending it on a failure) and a
// Resistance die. The save is asked inside the turn end, which cannot
// pause, and nobody chooses: the turn end is not refused. Resistance's
// offer is passed over and told, showing the save's roll; the die is not
// spent; the save fails on its own 1 and failsaver ends.
func (s *BoundaryStatusesTestSuite) TestAResistedTurnEndSaveIsPassedOverNotRefused() {
	out, err := s.cross(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, heroID)},
		Roller: &sequenceRoller{singles: []int{1}}},
		s.scenes.member(heroID, status.Data{ID: "failsaver"}, status.Data{ID: "resistance"}))
	s.Require().NoError(err, "a turn end is never refused because two statuses meet")
	s.Equal([][4]string{{heroID, "resistance", heroID, string(PassedCannotPause)}}, passed(out))
	s.Equal(*status.RefOf("resistance"), out.Passed[0].Ask.Offer.Ref)
	s.Equal(1, out.Passed[0].Ask.Roll, "the ask shows the save's die")
	s.Equal([][3]string{{heroID, ref("failsaver"), "rule"}}, boundaryEnded(out), "the save failed without the die")
	s.Contains(held(out, heroID), "resistance", "the die is not spent")
}

// TestAResistedConcentrationSaveIsPassedOverNotRefused: the hero's dagger
// hits the concentrating cleric, who holds a Resistance die, and nobody
// chooses for the cleric. The concentration save is asked inside the
// damage hearing, which cannot pause: the strike is not refused, the die
// is passed over and told, and the save breaks the hold on its own 1.
func (s *CastStatusTestSuite) TestAResistedConcentrationSaveIsPassedOverNotRefused() {
	party := s.blessed()
	for i := range party {
		if party[i].Character != nil && party[i].Character.ID == courierClericID {
			party[i].Character.Statuses = append(party[i].Character.Statuses, status.Data{ID: "resistance"})
		}
	}
	roller := &facesRoller{faces: []int{18, 1, 3, 1}}
	out, err := s.scenes.resolveWith(NewStrike(&StrikeInput{
		AttackerID: heroID, TargetID: courierClericID, Definition: dagger(), Roller: roller,
	}), roller, party...)
	s.Require().NoError(err, "a legal attack is never refused because two statuses meet")
	s.Nil(out.Posed)
	s.Empty(roller.faces, "no die of Resistance's was rolled")
	s.Equal([][4]string{{courierClericID, "resistance", courierClericID, string(PassedCannotPause)}}, passed(out))
	s.Require().Len(out.ConcentrationBreaks, 1, "the save failed without the die")
}

// TestAResistedFortitudeSaveIsPassedOverNotRefused: the ally, on 5 hit
// points with undead fortitude and a Resistance die, drops to nothing
// under the hero's dagger, and nobody chooses for the ally. Its fortitude
// save is asked inside the dropped-to-zero hearing, which cannot pause:
// the strike is not refused, the die is passed over and told, and the save
// fails on its own 2.
func (s *DamageCourierTestSuite) TestAResistedFortitudeSaveIsPassedOverNotRefused() {
	in := s.strike()
	in.Chooser = nil
	s.roll(15, 3, 2)
	out, err := s.run(NewStrike(in), s.member(heroID),
		s.sturdy(allyID, 5, status.Data{ID: "undead_fortitude"}, status.Data{ID: "resistance"}), s.member(courierClericID))
	s.Require().NoError(err, "a legal attack is never refused because two statuses meet")
	s.Nil(out.Posed)
	s.Empty(s.roller.faces)
	s.Equal([][4]string{{allyID, "resistance", allyID, string(PassedCannotPause)}}, passed(out))
	s.Equal(0, hitPointsOf(out, allyID), "the save failed without the die")
}
