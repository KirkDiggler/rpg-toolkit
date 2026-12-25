// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// frame_repeat_test.go: one creature holding one status twice, told apart
// by what each was given with (the animated armor's poison and psychic
// immunities), is framed holding both.

// armorImmunity is what the armor's immunity to kind was given with, as a
// sighting row carries it ([status.GivenKey]).
func (s *PreviewTestSuite) armorImmunity(kind string) string {
	key, err := status.GivenKey(map[string]any{"type": kind})
	s.Require().NoError(err)
	return key
}

// TestAnAffordAgainstTheArmorAnswersBothImmunities: the goblin is seen
// holding immunity twice, to poison and to psychic, under no link. The
// preview frames both and answers both: each immunity does not apply to
// the dagger's piercing.
func (s *PreviewTestSuite) TestAnAffordAgainstTheArmorAnswersBothImmunities() {
	poison, psychic := previewSeenStatus("immunity", ""), previewSeenStatus("immunity", "")
	poison.Given, psychic.Given = s.armorImmunity("poison"), s.armorImmunity("psychic")
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, previewSeen{informGoblin1: {poison, psychic}}), s.armed(), informGoblin1)

	rows := previewRowsOf(out.StatusRowsHeldByTarget[informGoblin1], "immunity")
	s.Require().Len(rows, 2, "both immunities answer")
	for _, row := range rows {
		s.Equal(generic.DoesNotApply, row.State)
	}
	s.Contains(rows[0].Why+rows[1].Why, "poison")
	s.Contains(rows[0].Why+rows[1].Why, "psychic")
}

// TestTheArmorsStoredImmunitiesFrameBoth: the catalog armor's two stored
// immunity traits share one address; the sheet's held list carries what
// each was given with, so a frame holding both validates. The same trait
// stored twice is the same holding twice, and is refused.
func (s *FrameTestSuite) TestTheArmorsStoredImmunitiesFrameBoth() {
	armor := monsters.NewAnimatedArmor("armor").ToData()
	held, err := sheetHeld("armor", armor.Conditions)
	s.Require().NoError(err)
	s.Require().Len(held, 2)
	s.NotEqual(held[0].Given, held[1].Given)
	frame := contributions.Frame{Actor: "armor", Target: contributions.Unknown[string](),
		Action: contributions.ActionFacts{Roll: contributions.Known(contributions.RollKindAttack)}, Held: []contributions.MemberHeld{{Member: "armor", Conditions: held}}}
	s.Require().NoError(frame.Validate())

	twice, err := sheetHeld("armor", append(armor.Conditions[:1:1], armor.Conditions[0]))
	s.Require().NoError(err)
	frame.Held[0].Conditions = twice
	s.Error(frame.Validate(), "one trait stored twice is one holding twice")
}
