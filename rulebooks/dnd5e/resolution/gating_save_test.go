// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestASanctuarySaveGatesTheSwing: the hero's save against the ally's
// ward decided whether the swing was made. Made, the swing goes on and the
// save is told on Saved, marked as gating ([SaveToTell.Gates]), so a teller
// puts it before the swing. Failed, the swing is stopped and the save is
// told once, on the ward outcome with its calculation, and not on Saved.
func (s *StrikeCourierTestSuite) TestASanctuarySaveGatesTheSwing() {
	ward := []status.Data{{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}}
	s.Run("made, the swing goes on", func() {
		s.roll(18, 15, 3)
		o, out := s.strikeAt(s.strike(), s.three(nil, ward, nil)...)
		s.Nil(o.Warded)
		s.Require().Len(out.Saved, 1)
		s.True(out.Saved[0].Save.Succeeded)
		s.True(out.Saved[0].Gates, "the ward's save decided whether the swing was made")
	})
	s.Run("failed, the swing is stopped", func() {
		s.roll(2)
		o, out := s.strikeAt(s.strike(), s.three(nil, ward, nil)...)
		s.Require().NotNil(o.Warded)
		s.Require().NotNil(o.Warded.Save)
		s.False(o.Warded.Save.Success)
		s.Require().NotNil(o.Warded.Save.Calculation, "the ward's record requires the save's calculation")
		s.Empty(out.Saved, "the stopping save is told on the ward, not twice")
	})
}

// TestASaveAfterTheHitGatesNothing: the hero's save against the ally's
// Wrath of the Storm, asked after the dagger hit, followed its act and
// does not gate it.
func (s *StrikeCourierTestSuite) TestASaveAfterTheHitGatesNothing() {
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
	s.roll(15, 3, 5, 4, 6)
	_, out := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, wrath), s.member(courierClericID))
	s.Require().Len(out.Saved, 1)
	s.False(out.Saved[0].Gates)
}

// TestAWardSaveGatesTheSpell: the hero holds a ward that asks a caster
// targeting the hero for a Wisdom save and stops the spell on a failure,
// as Sanctuary's ward against spells does (the ward itself asks only a
// hostile caster, and the party is not hostile). Toll the Dead at the hero
// asks the cleric that save as the spell targets the hero. Made, the spell
// reaches and the save is told on Saved as gating; failed, the spell is
// lost and the save is told once, on the ward outcome with its
// calculation.
func (s *CastStatusTestSuite) TestAWardSaveGatesTheSpell() {
	s.scenes.game = s.scenes.gameOf(wardingSite())
	cast := func(d20 int) *Output {
		party := s.party(nil)
		party[0] = s.scenes.member(heroID, status.Data{ID: "warding"})
		out, err := s.castIn(spells.TollTheDead, "", []string{heroID}, "", facedRoller{d20: d20, other: 3}, party...)
		s.Require().NoError(err)
		return out
	}
	s.Run("made, the spell reaches", func() {
		out := cast(18)
		s.Require().Len(out.Saved, 1, "the ward's save; the spell's own save is told on its outcome")
		s.True(out.Saved[0].Save.Succeeded)
		s.True(out.Saved[0].Gates, "the ward's save decided whether the spell reached the hero")
	})
	s.Run("failed, the spell is lost", func() {
		out := cast(2)
		targets := s.castOf(out).Targets
		s.Require().Len(targets, 1)
		s.Require().NotNil(targets[0].Warded)
		s.Require().NotNil(targets[0].Warded.Save)
		s.False(targets[0].Warded.Save.Success)
		s.Require().NotNil(targets[0].Warded.Save.Calculation, "the ward's record requires the save's calculation")
		s.Empty(out.Saved, "the stopping save is told on the ward, not twice")
	})
}

// wardingSite is the cast site with warding: a ward against spells any
// caster meets, its save asked of the caster as the spell targets the
// holder, the spell stopped on a failure.
func wardingSite() string {
	return strings.Replace(castStatusSite, `"marker":`,
		`"warding": {"again": "replace", "effects": [
    {"on": ["targeted"], "do": [{"kind": "save", "to": "attacker", "ability": "wis", "dc": 13, "for": "warding"}]},
    {"on": ["save_result"], "when": [{"for": ["warding"], "save": ["failed"]}], "do": [{"kind": "cancel"}]}]},
  "marker":`, 1)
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
