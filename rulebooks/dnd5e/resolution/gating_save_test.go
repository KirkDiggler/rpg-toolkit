// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestASanctuarySaveGatesTheSwing: the hero's save against the ally's
// ward, made or failed, is told as the save that decided whether the
// swing was made ([SaveToTell.Gates]), so a teller can put it before the
// swing.
func (s *StrikeCourierTestSuite) TestASanctuarySaveGatesTheSwing() {
	ward := []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}}
	for _, tc := range []struct {
		name  string
		faces []int
		made  bool
	}{
		{"failed, the swing is stopped", []int{2}, false},
		{"made, the swing goes on", []int{18, 15, 3}, true},
	} {
		s.Run(tc.name, func() {
			s.roll(tc.faces...)
			_, out := s.strikeAt(s.strike(), s.three(nil, ward, nil)...)
			s.Require().Len(out.Saved, 1)
			s.Equal(tc.made, out.Saved[0].Save.Succeeded)
			s.True(out.Saved[0].Gates, "the ward's save decided whether the swing was made")
		})
	}
}

// TestASaveAfterTheHitGatesNothing: the hero's save against the ally's
// Wrath of the Storm, asked after the dagger hit, followed its act and
// does not gate it.
func (s *StrikeCourierTestSuite) TestASaveAfterTheHitGatesNothing() {
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
	s.roll(15, 5, 4, 6, 3)
	_, out := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, wrath), s.member(courierClericID))
	s.Require().Len(out.Saved, 1)
	s.False(out.Saved[0].Gates)
}

// TestAWardSaveGatesTheSpell: the hero holds a ward that asks a caster
// targeting the hero for a Wisdom save and stops the spell on a failure,
// as Sanctuary's ward against spells does (the ward itself asks only a
// hostile caster, and the party is not hostile). Toll the Dead at the hero
// asks the cleric that save as the spell targets the hero; made or failed,
// it decided whether the spell reached the hero and is told so.
func (s *CastStatusTestSuite) TestAWardSaveGatesTheSpell() {
	s.scenes.game = s.scenes.gameOf(strings.Replace(castStatusSite, `"marker":`,
		`"warding": {"again": "replace", "effects": [
    {"on": ["targeted"], "do": [{"kind": "save", "to": "attacker", "ability": "wis", "dc": 13, "for": "warding"}]},
    {"on": ["save_result"], "when": [{"for": ["warding"], "save": ["failed"]}], "do": [{"kind": "cancel"}]}]},
  "marker":`, 1))
	for _, tc := range []struct {
		name string
		d20  int
		made bool
	}{
		{"failed, the spell is lost", 2, false},
		{"made, the spell reaches", 18, true},
	} {
		s.Run(tc.name, func() {
			party := s.party(nil)
			party[0] = s.scenes.member(heroID, status.Data{ID: "warding"})
			out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", facedRoller{d20: tc.d20, other: 3}, party...)
			s.Require().NoError(err)
			s.Require().Len(out.Saved, 1, "the ward's save; the spell's own save is told on its outcome")
			s.Equal(tc.made, out.Saved[0].Save.Succeeded)
			s.True(out.Saved[0].Gates, "the ward's save decided whether the spell reached the hero")
		})
	}
}

// TestAWardSavePausedOnADieStillGatesTheSwing: the hero holds a Resistance
// die and nobody chooses for the hero; the ward's save pauses on the die,
// and the resume tells the save, made with it, as the one that gated the
// swing.
func (s *StrikeCourierTestSuite) TestAWardSavePausedOnADieStillGatesTheSwing() {
	ward := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}
	cast := func() []Participant {
		return []Participant{s.member(heroID, status.Data{ID: "resistance"}), s.member(allyID, ward), s.member(courierClericID)}
	}
	in := s.strike()
	in.Chooser = nil
	s.roll(12)
	out, err := s.run(NewStrike(in), cast()...)
	s.Require().NoError(err)
	s.Require().NotNil(out.Posed, "the ward's save pauses on the hero's die")
	s.Empty(out.Saved, "nothing is told while the save is open")

	s.roll(4, 15, 3)
	m, err := Resume(&ResumeInput{Pause: *out.Posed, Answer: Take(""), Roller: s.roller})
	s.Require().NoError(err)
	out, err = s.run(m, cast()...)
	s.Require().NoError(err)
	s.Require().Nil(out.Posed)
	s.Require().Len(out.Saved, 1)
	s.True(out.Saved[0].Save.Succeeded)
	s.True(out.Saved[0].Gates)
}
