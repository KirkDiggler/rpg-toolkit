// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// flaredStep is the hero's step, the ally swinging, with roller and the
// door's chooser.
func (s *MoveStatusTestSuite) flaredStep(roller *facesRoller, chooser StatusChooser) Machine {
	machine, err := NewMovement(&MovementInput{
		Mover: heroID, MoverKind: "character",
		From: spatial.Position{X: 2, Y: 1}, To: spatial.Position{X: 5, Y: 1},
		Reactions: &everyoneSwings{}, Roller: roller, Chooser: chooser,
	})
	s.Require().NoError(err)
	return machine
}

// TestASeatedPlayersOfferInsideAnOpportunityAttackPauses: the hero, a
// seated player holding Warding Flare, leaves the ally's reach; the
// ally's swing offers her the flare, and the door's chooser does not
// answer for her, so the step pauses inside the swing, not moved. Taken,
// the swing rolls at disadvantage and her reaction is spent; declined, it
// rolls as it stands. Either way the step lands once, on the resume.
func (s *MoveStatusTestSuite) TestASeatedPlayersOfferInsideAnOpportunityAttackPauses() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	s.game = status.RulebookGame()
	cast := func() []Participant {
		return []Participant{s.fighting(heroID, 1, flare), s.fighting(allyID, 1), s.fighting(courierClericID, 1)}
	}
	out, err := s.run(s.flaredStep(&facesRoller{}, silentChooser{}), cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the step paused inside the swing")
	s.Equal(PauseStatusOffer, out.Posed.Kind)
	s.Equal(heroID, out.Posed.Ask.Audience)
	if moved, ok := out.Outcome.(MovementOutcome); ok {
		s.Equal(spatial.Position{}, moved.To, "the step has not landed")
	}
	posed := *out.Posed

	for _, tc := range []struct {
		name   string
		answer Answer
		faces  []int
		roll   int
		left   int
	}{
		{"taken", Take(""), []int{16, 4, 1, 1, 1}, 4, 0},
		{"declined", Decline(), []int{16, 1, 1, 1}, 16, 1},
	} {
		s.Run(tc.name, func() {
			m, err := Resume(&ResumeInput{Pause: posed, Answer: tc.answer, Roller: &facesRoller{faces: tc.faces}, Chooser: silentChooser{}})
			s.Require().NoError(err)
			out, err := s.run(m, cast()...)
			s.Require().NoError(err)
			s.Require().Nil(out.Posed, "the step completes")
			moved := s.moved(out)
			s.Equal(spatial.Position{X: 5, Y: 1}, moved.To, "the step lands, once")
			s.Require().Len(moved.Reactions, 1)
			s.Equal(tc.roll, moved.Reactions[0].Struck.Roll)
			s.Equal(tc.left, reactionsOf(out, heroID))
		})
	}
}

// TestWithNoChooserAHerosSwingOfferIsAsked: with no door's chooser the
// hero's flare inside the ally's swing is ASKED of her, never taken for
// her: the step pauses inside the swing (finding 9; a creature nobody
// plays would take it).
func (s *MoveStatusTestSuite) TestWithNoChooserAHerosSwingOfferIsAsked() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	s.game = status.RulebookGame()
	out, err := s.run(s.flaredStep(&facesRoller{faces: []int{16, 4, 1, 1, 1}}, nil),
		s.fighting(heroID, 1, flare), s.fighting(allyID, 1), s.fighting(courierClericID, 1))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the hero is asked")
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(status.RefOf("warding_flare").String(), out.Posed.Ask.Offer.Ref.String())
	s.Nil(out.Outcome, "nothing is settled for her")
}

// TestAStormOfferWithChoicesInsideAnOpportunityAttackPauses: the hero, a
// seated Tempest cleric, leaves the ally's reach and the ally's swing
// hits her; Wrath of the Storm's two offers are one ask of her, with its
// two choices, and the door's chooser does not answer, so the step pauses
// inside the swing. Resumed with each choice, the swing deals the storm of
// that choice's type back at the ally, her reaction is spent once, and the
// step lands once.
func (s *MoveStatusTestSuite) TestAStormOfferWithChoicesInsideAnOpportunityAttackPauses() {
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
	s.game = status.RulebookGame()
	cast := func() []Participant {
		return []Participant{s.fighting(heroID, 1, wrath), s.fighting(allyID, 1), s.fighting(courierClericID, 1)}
	}
	out, err := s.run(s.flaredStep(&facesRoller{faces: []int{19}}, silentChooser{}), cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the step paused inside the swing")
	posed := *out.Posed
	s.Equal(heroID, posed.Ask.Audience)
	var ids []string
	for _, choice := range posed.Ask.Offer.Choices {
		ids = append(ids, choice.ID)
	}
	s.Equal([]string{stormLightning, stormThunder}, ids, "the pause carries the offer's choices")

	for choice, kind := range map[string]damage.Type{stormLightning: damage.Lightning, stormThunder: damage.Thunder} {
		s.Run(choice, func() {
			roller := &facesRoller{faces: []int{1, 1, 1, 1, 1, 1, 5, 4, 6, 3}}
			m, err := Resume(&ResumeInput{Pause: posed, Answer: Take(choice), Roller: roller, Chooser: silentChooser{}})
			s.Require().NoError(err)
			out, err := s.run(m, cast()...)
			s.Require().NoError(err)
			s.Require().Nil(out.Posed, "the step completes")
			moved := s.moved(out)
			s.Equal(spatial.Position{X: 5, Y: 1}, moved.To, "the step lands, once")
			s.Require().Len(moved.Reactions, 1)
			s.Equal([]damage.Type{kind}, stormTypes(moved.Reactions[0].Struck))
			s.Equal(0, reactionsOf(out, heroID), "her reaction is spent once")
			var rows []encounter.ActivationResult
			for _, act := range out.Acts {
				if act.Damage != nil {
					s.Equal(heroID, act.Holder, "her storm dealt it")
					rows = append(rows, *act.Damage)
				}
			}
			s.Require().Len(rows, 1, "the storm's damage is told on the move's acts too")
			s.Equal(encounter.ResultDamageApplied, rows[0].Kind)
			s.Equal(encounter.MemberID(allyID), rows[0].Target)
			s.Equal(string(kind), rows[0].DamageType)
			s.Equal(rows[0].Before-rows[0].Amount, rows[0].After)
		})
	}
}

// TestAnOpportunityAttackTakenTellsTheSwingAndNoTaking: the hero leaves the
// ally's reach and the ally takes its opportunity attack. What the yes does
// is a swing by the ally ([status.MakeAttack]), told as the ally's own
// attack, so no taking is told ahead of it; the hero's Warding Flare, taken
// inside that swing by the door's chooser, imposes disadvantage and is
// told as taken.
func (s *MoveStatusTestSuite) TestAnOpportunityAttackTakenTellsTheSwingAndNoTaking() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	s.game = status.RulebookGame()
	out, err := s.run(s.flaredStep(&facesRoller{faces: []int{16, 4, 1, 1, 1}}, takeEveryOffer{}),
		s.fighting(heroID, 1, flare), s.fighting(allyID, 1), s.fighting(courierClericID, 1))
	s.Require().NoError(err)
	s.Require().Len(s.moved(out).Reactions, 1, "the ally's swing is told as its own")
	s.Equal([]StatusAct{taken(heroID, "warding_flare", "Warding Flare", "warding flare", "Warding Flare")}, takenOffers(out),
		"the flare is told taken; the opportunity attack is not told a second time")
}
