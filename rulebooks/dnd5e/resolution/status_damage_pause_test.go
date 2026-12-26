// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// stormedHero is the stormed cast with the hero, the attacker, holding a
// Resistance die and what else held, on hp hit points (0 keeps the
// sheet's 14).
func (s *StrikeCourierTestSuite) stormedHero(hp int, held ...status.Data) []Participant {
	cast := s.stormed()
	cast[0] = s.member(heroID, append([]status.Data{{ID: "resistance"}}, held...)...)
	if hp > 0 {
		cast[0].Character.HitPoints = hp
	}
	return cast
}

// stormDamagePause is the hero's dagger hitting the stormed ally for 3 on
// its die, who then takes
// lightning; the hero's Dexterity save rolls 9 and its Resistance die is
// declined there; the storm's 2d8 rolls 4 and 6 for 10 lightning on the
// failed save, and after them the faces. The call pauses on the hero's
// Resistance die again, at a save the storm's damage made it throw: the
// pause's output is returned.
func (s *StrikeCourierTestSuite) stormDamagePause(cast func() []Participant, faces ...int) *Output {
	in := s.strike()
	in.Chooser = nil
	s.roll(15, 3)
	out, err := s.run(NewStrike(in), cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the strike paused at the storm")
	s.roll(9)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(stormLightning), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the call pauses on the hero's die at the storm's save")
	s.roll(append([]int{4, 6}, faces...)...)
	m, err = Resume(&ResumeInput{Pause: *out.Posed, Answer: Decline(), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the storm's damage pauses on the hero's die")
	s.Equal(heroID, out.Posed.Ask.Audience)
	s.Equal(*status.RefOf("resistance"), out.Posed.Ask.Offer.Ref)
	s.Empty(s.roller.faces)
	s.Empty(passed(out), "nothing is passed over")
	return out
}

// resumeStorm resumes paused with answer and faces over cast, each sheet
// the pause wrote back in place of its own, and returns the finished
// output.
func (s *StrikeCourierTestSuite) resumeStorm(paused *Output, answer Answer, cast []Participant, faces ...int) *Output {
	s.roll(faces...)
	m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: answer, Roller: s.roller})
	s.Require().NoError(err)
	out, err := s.run(m, afterThePause(cast, paused)...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Empty(s.roller.faces)
	return out
}

// TestAConcentrationSaveTheStormsDamageMakesPausesAndResumes: the hero
// keeps focus up (a DC 10 Constitution save on hurt) and holds a
// Resistance die. The storm's 10 lightning lands on it and its focus save
// rolls 3 (7): the call pauses on the die, the blow landed and not yet
// told.
// Taken, the die's 3 makes the save and the focus holds; declined, it
// fails and the focus ends. The storm's damage is told once, after the
// save, in the resume; the dagger's blow on the ally landed before the
// storm was offered.
func (s *StrikeCourierTestSuite) TestAConcentrationSaveTheStormsDamageMakesPausesAndResumes() {
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, focusedSite+`"watchful":`, 1))
	cast := func() []Participant { return s.stormedHero(0, status.Data{ID: "focused"}) }
	for _, tc := range []struct {
		name   string
		answer Answer
		faces  []int
		holds  bool
	}{
		{"taken, the focus holds", Take(""), []int{3}, true},
		{"declined, the focus ends", Decline(), nil, false},
	} {
		s.Run(tc.name, func() {
			paused := s.stormDamagePause(cast, 3)
			s.Equal(7, paused.Posed.Ask.Total, "3 and the save's 4 against 10")
			for _, saved := range paused.Saved {
				s.NotEqual("con", saved.Save.Ability, "the focus save has not settled")
			}
			for _, act := range stormActs(paused) {
				s.Nil(act.Damage, "the storm's damage is not told before its hurt is heard")
			}

			out := s.resumeStorm(paused, tc.answer, cast(), tc.faces...)
			s.Equal(4, hitPointsOf(out, heroID), "the storm's 10 landed before the pause, once")
			_, focused := links(statusesOf(out, heroID))["focused"]
			s.Equal(tc.holds, focused)
			var told int
			for _, act := range stormActs(out) {
				if act.Damage != nil {
					told++
				}
			}
			s.Equal(1, told, "the storm's damage is told once, in the resume")
		})
	}
}

// TestAFortitudeSaveTheStormsDamageMakesPausesAndResumes: the hero, on 5
// hit points, holds undead fortitude and a Resistance die. The storm's 10
// lightning drops it to nothing, and its fortitude save (DC 15) rolls 7
// (11):
// the call pauses on the die with the blow pending, nothing of it landed.
// Taken, the die's 4 makes the save and the hero is left at 1; declined,
// the save fails and the hero drops to 0.
func (s *StrikeCourierTestSuite) TestAFortitudeSaveTheStormsDamageMakesPausesAndResumes() {
	cast := func() []Participant { return s.stormedHero(5, status.Data{ID: "undead_fortitude"}) }
	for _, tc := range []struct {
		name   string
		answer Answer
		faces  []int
		hp     int
	}{
		{"taken, left at 1", Take(""), []int{4}, 1},
		{"declined, dropped", Decline(), nil, 0},
	} {
		s.Run(tc.name, func() {
			paused := s.stormDamagePause(cast, 7)
			s.Equal(11, paused.Posed.Ask.Total, "7 and the save's 4 against 15")
			s.Contains([]int{-1, 5}, hitPointsOf(paused, heroID), "nothing of the blow has landed")

			out := s.resumeStorm(paused, tc.answer, cast(), tc.faces...)
			s.Equal(tc.hp, hitPointsOf(out, heroID))
		})
	}
}

// TestAFrozenBlowHoldingWhatItsHearingDoesNotIsRefused: a status's blow
// frozen at dropped_to_zero holds its pending blow and nothing landed; one
// frozen at hurt holds what landed and no pending blow; either names its
// target, and its step deals damage. Anything else is refused.
func (s *StrikeCourierTestSuite) TestAFrozenBlowHoldingWhatItsHearingDoesNotIsRefused() {
	step, err := encodeSourced([]sourced{{Holder: allyID, Status: "wrath_of_the_storm",
		Do: status.DealDamage{Dice: "2d8", Type: "lightning", To: "saver"}}})
	s.Require().NoError(err)
	save, err := encodeSourced([]sourced{{Holder: allyID, Status: "wrath_of_the_storm",
		Do: status.AskSave{To: "attacker", Ability: "dex", DC: 13}}})
	s.Require().NoError(err)
	landed := &frozenReceived{Applied: &combat.ApplyDamageResult{TotalDamage: 10}}
	for _, ok := range []frozenStatusBlow{
		{Step: step[0], To: heroID, Phase: blowDropped, Landing: &pendingBlow{}},
		{Step: step[0], To: heroID, Phase: blowHurt, Received: landed},
	} {
		_, err := thawBlow(&ok)
		s.NoError(err, "%+v", ok)
	}
	for _, bad := range []frozenStatusBlow{
		{Step: save[0], To: heroID, Phase: blowDropped, Landing: &pendingBlow{}},
		{Step: step[0], Phase: blowDropped, Landing: &pendingBlow{}},
		{Step: step[0], To: heroID, Phase: blowDropped},
		{Step: step[0], To: heroID, Phase: blowDropped, Landing: &pendingBlow{}, Received: landed},
		{Step: step[0], To: heroID, Phase: blowHurt},
		{Step: step[0], To: heroID, Phase: blowHurt, Received: &frozenReceived{}},
		{Step: step[0], To: heroID, Phase: blowHurt, Received: landed, Landing: &pendingBlow{}},
		{Step: step[0], To: heroID, Received: landed},
	} {
		_, err := thawBlow(&bad)
		s.ErrorIs(err, ErrBadFrozen, "%+v", bad)
	}
}
