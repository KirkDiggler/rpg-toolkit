// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// takenOffers is every offer taken that out tells ([StatusAct.Taken]).
func takenOffers(out *Output) []StatusAct {
	var taken []StatusAct
	for _, act := range out.Acts {
		if act.Taken != nil {
			taken = append(taken, act)
		}
	}
	return taken
}

// taken is the act of reactor taking choice, called label, of the cleric
// status id; a yes that acts on someone names them as target.
func taken(reactor, id, name, choice, label string, target ...string) StatusAct {
	act := StatusAct{Holder: reactor, Status: id, Taken: &TakenOffer{
		By: reactor, Ref: status.RefOf(id).String(), Name: name, For: choice, Label: label,
		Spent: generic.Cost{status.TurnCost: {status.CostReaction: 1}, id: {"uses": 1}},
	}}
	if len(target) > 0 {
		act.Taken.Target = target[0]
	}
	return act
}

// TestAWrathTakenOnTheResumeIsToldOnce: the ally, seated, is asked at the
// hit; the paused call tells no taking. Resumed with lightning taken, the
// resume tells it once: who took it, which status, which choice, and the
// reaction and the use it spent.
func (s *StrikeCourierTestSuite) TestAWrathTakenOnTheResumeIsToldOnce() {
	in := s.strike()
	in.Chooser = nil
	s.roll(15)
	paused, err := s.run(NewStrike(in), s.stormed()...)
	s.Require().NoError(err)
	s.Require().NotNil(paused.Posed)
	s.Empty(takenOffers(paused), "nothing is taken while the ally is asked")

	s.roll(5, 4, 6, 3)
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(stormLightning), Roller: s.roller})
	s.Require().NoError(err)
	out, err := s.run(m, s.stormed()...)
	s.Require().NoError(err)

	s.Equal([]StatusAct{taken(allyID, "wrath_of_the_storm", "Wrath of the Storm", stormLightning, "Lightning", heroID)}, takenOffers(out))
}

// TestAWrathTakenAtOnceIsToldOnce: the ally, unseated, answers at once
// through the strike's chooser, which names thunder: the call tells the
// taking once, of thunder.
func (s *StrikeCourierTestSuite) TestAWrathTakenAtOnceIsToldOnce() {
	in := s.strike()
	in.Chooser = takesTheChoice{option: stormThunder}
	s.roll(15, 5, 4, 6, 3)
	out, err := s.run(NewStrike(in), s.stormed()...)
	s.Require().NoError(err)

	s.Equal([]StatusAct{taken(allyID, "wrath_of_the_storm", "Wrath of the Storm", stormThunder, "Thunder", heroID)}, takenOffers(out))
}

// TestAWardingFlareTakenBeforeTheRollIsTold: the ally's flare, taken
// before the hero's d20 by the chooser, is told as the ally's act: the
// table sees who imposed the disadvantage.
func (s *StrikeCourierTestSuite) TestAWardingFlareTakenBeforeTheRollIsTold() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	s.roll(16, 4)
	o, out := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, flare), s.member(courierClericID))
	s.Require().Equal(4, o.Roll, "the flare imposed the lower die")

	s.Equal([]StatusAct{taken(allyID, "warding_flare", "Warding Flare", "warding flare", "Warding Flare")}, takenOffers(out))
}

// TestADeclinedOfferTellsNothing: the ally declines the storm on the
// resume; no taking is told.
func (s *StrikeCourierTestSuite) TestADeclinedOfferTellsNothing() {
	posed := s.stormPause()
	s.roll(3)
	m, err := Resume(&ResumeInput{Pause: posed, Answer: Decline(), Roller: s.roller})
	s.Require().NoError(err)
	out, err := s.run(m, s.stormed()...)
	s.Require().NoError(err)

	s.Empty(takenOffers(out), "a declined offer is no act")
}

// TestEachStormChoiceIsAskedInItsOwnWords: the ask's two choices carry the
// root's words for each offer: its label to pick it by, its sentence as
// its description; the ask itself is the status's title and detail.
func (s *StrikeCourierTestSuite) TestEachStormChoiceIsAskedInItsOwnWords() {
	posed := s.stormPause()
	s.Equal("Wrath of the Storm", posed.Ask.Offer.Name)
	s.Require().Len(posed.Ask.Offer.Choices, 2)
	lightning, thunder := posed.Ask.Offer.Choices[0], posed.Ask.Offer.Choices[1]
	s.Equal(Choice{ID: stormLightning, Label: "Lightning",
		Description: "Deal 2d8 lightning damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success."}, lightning)
	s.Equal(Choice{ID: stormThunder, Label: "Thunder",
		Description: "Deal 2d8 thunder damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success."}, thunder)
}

// TestALoneOfferIsAskedInItsOwnWords: warding flare's one offer is asked by
// the offer's label and sentence, with no choices.
func (s *StrikeCourierTestSuite) TestALoneOfferIsAskedInItsOwnWords() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	in := s.strike()
	in.Chooser = nil
	out, err := s.run(NewStrike(in), s.member(heroID), s.reacting(allyID, flare), s.member(courierClericID))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Equal("Warding Flare", out.Posed.Ask.Offer.Name)
	s.Equal("As a reaction, spend a use to impose disadvantage on an attack roll against you from a creature you can see within 30 feet.",
		out.Posed.Ask.Offer.Description)
	s.Empty(out.Posed.Ask.Offer.Choices)
}
