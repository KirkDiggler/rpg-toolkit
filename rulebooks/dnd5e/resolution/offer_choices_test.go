// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const (
	stormLightning = "wrath of the storm: lightning"
	stormThunder   = "wrath of the storm: thunder"
)

// takesTheChoice is a chooser that takes every offer, naming option.
type takesTheChoice struct{ option string }

// Choose takes ask with the option.
func (t takesTheChoice) Choose(context.Context, Ask) (Answer, bool) { return Take(t.option), true }

// stormed is the hero, the ally holding wrath of the storm with one use
// and its reaction, and the cleric.
func (s *StrikeCourierTestSuite) stormed() []Participant {
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
	return []Participant{s.member(heroID), s.reacting(allyID, wrath), s.member(courierClericID)}
}

// stormPause is the hero's dagger hitting the stormed ally with nobody
// choosing: the strike pauses at wrath of the storm.
func (s *StrikeCourierTestSuite) stormPause() Pause {
	in := s.strike()
	in.Chooser = nil
	s.roll(15)
	out, err := s.run(NewStrike(in), s.stormed()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the strike paused at the storm")
	return *out.Posed
}

// stormTypes is the damage types the storm dealt in o.
func stormTypes(o StrikeOutcome) []damage.Type {
	var out []damage.Type
	for _, dealt := range o.StatusDamage {
		for _, instance := range dealt.DamageInstances {
			out = append(out, instance.Type)
		}
	}
	return out
}

// TestWrathIsOfferedOnceWithTwoChoices: wrath of the storm's two offers on
// one hit are ONE ask of the ally, its choices each offer's For; the ask is
// recordable (the strike's guard ran on the pause).
func (s *StrikeCourierTestSuite) TestWrathIsOfferedOnceWithTwoChoices() {
	posed := s.stormPause()
	s.Equal(PauseStatusOffer, posed.Kind)
	s.Equal(allyID, posed.Ask.Audience)
	s.Equal(*status.RefOf("wrath_of_the_storm"), posed.Ask.Offer.Ref)
	var ids []string
	for _, choice := range posed.Ask.Offer.Choices {
		ids = append(ids, choice.ID)
		s.NotEmpty(choice.Label)
	}
	s.Equal([]string{stormLightning, stormThunder}, ids)
}

// TestEachStormChoiceDealsItsOwnType: taken on the resume, each choice runs
// its own offer only: one save, one 2d8 of that choice's type, the
// reaction and the use paid once.
func (s *StrikeCourierTestSuite) TestEachStormChoiceDealsItsOwnType() {
	posed := s.stormPause()
	for choice, kind := range map[string]damage.Type{stormLightning: damage.Lightning, stormThunder: damage.Thunder} {
		s.Run(choice, func() {
			s.roll(5, 4, 6, 3)
			m, err := Resume(&ResumeInput{Pause: posed, Answer: Take(choice), Roller: s.roller})
			s.Require().NoError(err)
			out, err := s.run(m, s.stormed()...)
			s.Require().NoError(err)
			o := s.outcomeOf(out)
			s.Empty(s.roller.faces, "one save and one 2d8")
			s.Equal([]damage.Type{kind}, stormTypes(o))
			s.Equal(10, o.StatusDamage[0].Damage)
			s.Equal(0, reactionsOf(out, allyID), "the reaction is paid once")
		})
	}
}

// TestADeclinedStormDealsAndSpendsNothing: a no answers both offers no;
// nothing is dealt, and neither the reaction nor the use is spent.
func (s *StrikeCourierTestSuite) TestADeclinedStormDealsAndSpendsNothing() {
	posed := s.stormPause()
	s.roll(3)
	m, err := Resume(&ResumeInput{Pause: posed, Answer: Decline(), Roller: s.roller})
	s.Require().NoError(err)
	out, err := s.run(m, s.stormed()...)
	s.Require().NoError(err)
	o := s.outcomeOf(out)
	s.Empty(s.roller.faces, "only the dagger rolled")
	s.Empty(o.StatusDamage)
	s.NotEqual(0, reactionsOf(out, allyID))
	for _, held := range statusesOf(out, allyID) {
		if held.ID == "wrath_of_the_storm" {
			s.Equal(1, held.Have["uses"], "the use is not spent")
		}
	}
}

// TestAStormAnswerNamingNoChoiceIsRefused: a yes that names no choice, or
// one not offered, is refused at the resume; so is a choice the pause's
// ask lists but the frozen courier does not hold.
func (s *StrikeCourierTestSuite) TestAStormAnswerNamingNoChoiceIsRefused() {
	posed := s.stormPause()
	for _, option := range []string{"", "wrath of the storm: fire"} {
		_, err := Resume(&ResumeInput{Pause: posed, Answer: Take(option), Roller: s.roller})
		s.ErrorIs(err, ErrNotOffered, option)
	}

	forged := posed
	forged.Ask.Offer.Choices = append([]Choice{{ID: "forged", Label: "forged"}}, posed.Ask.Offer.Choices...)
	m, err := Resume(&ResumeInput{Pause: forged, Answer: Take("forged"), Roller: s.roller})
	if err == nil {
		s.roll(5, 4, 6, 3)
		_, err = s.run(m, s.stormed()...)
	}
	s.ErrorIs(err, ErrBadFrozen)
}

// TestAChooserNamingAStormChoiceTakesIt: a chooser answering at once names
// the choice it takes; thunder is dealt, not the first-made lightning. One
// naming a choice not offered is refused.
func (s *StrikeCourierTestSuite) TestAChooserNamingAStormChoiceTakesIt() {
	in := s.strike()
	in.Chooser = takesTheChoice{option: stormThunder}
	s.roll(15, 5, 4, 6, 3)
	o, _ := s.strikeAt(in, s.stormed()...)
	s.Equal([]damage.Type{damage.Thunder}, stormTypes(o))

	in = s.strike()
	in.Chooser = takesTheChoice{option: "wrath of the storm: fire"}
	s.roll(15, 5, 4, 6, 3)
	_, err := s.run(NewStrike(in), s.stormed()...)
	s.ErrorIs(err, ErrNotOffered)
}

// TestASingleOfferIsAskedWithNoChoices: warding flare's one offer is asked
// as before, an offer alone with no choices.
func (s *StrikeCourierTestSuite) TestASingleOfferIsAskedWithNoChoices() {
	flare := status.Data{ID: "warding_flare", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1}}
	in := s.strike()
	in.Chooser = nil
	out, err := s.run(NewStrike(in), s.member(heroID), s.reacting(allyID, flare), s.member(courierClericID))
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed)
	s.Equal(*status.RefOf("warding_flare"), out.Posed.Ask.Offer.Ref)
	s.Empty(out.Posed.Ask.Offer.Choices)
}
