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
// the dagger's piercing, for that reason. Neither row says what it would
// do (a row that does not apply shows no Does, [previewRows]); the two are
// told apart by their titles, each copy titled by the type it was given
// with.
func (s *PreviewTestSuite) TestAnAffordAgainstTheArmorAnswersBothImmunities() {
	poison, psychic := previewSeenStatus("immunity", ""), previewSeenStatus("immunity", "")
	poison.Given, psychic.Given = s.armorImmunity("poison"), s.armorImmunity("psychic")
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, previewSeen{informGoblin1: {poison, psychic}}), s.armed(), informGoblin1)

	rows := previewRowsOf(out.StatusRowsHeldByTarget[informGoblin1], "immunity")
	s.Require().Len(rows, 2, "both immunities answer")
	titles := []string{}
	for _, row := range rows {
		s.Equal(generic.DoesNotApply, row.State)
		s.Equal("It is piercing damage", row.Why)
		s.Empty(row.Does)
		titles = append(titles, row.Title)
	}
	s.ElementsMatch([]string{"Poison Immunity", "Psychic Immunity"}, titles, "each copy keeps its own title")
}

// TestTheArmorsStoredImmunitiesFrameBoth: the catalog armor's two
// immunity statuses share one address; the sheet's held list carries what
// each was given with (its GivenKey), so a frame holding both validates.
// The same status saved twice is the same holding twice, and is refused.
func (s *FrameTestSuite) TestTheArmorsStoredImmunitiesFrameBoth() {
	armor := monsters.NewAnimatedArmor("armor").ToData()
	held, err := sheetHeld("armor", armor.Statuses)
	s.Require().NoError(err)
	immunity := status.RefOf("immunity").String()
	var immune []contributions.HeldCondition
	for _, h := range held {
		if h.Ref == immunity {
			immune = append(immune, h)
		}
	}
	s.Require().Len(immune, 2, "both immunities are held")
	s.NotEqual(immune[0].Given, immune[1].Given)
	for i, d := range armor.Statuses {
		want, err := status.GivenKey(d.With)
		s.Require().NoError(err)
		s.Equal(want, held[i].Given, "status %d's row carries its GivenKey", i)
	}
	frame := contributions.Frame{Actor: "armor", Target: contributions.Unknown[string](),
		Action: contributions.ActionFacts{Roll: contributions.Known(contributions.RollKindAttack)}, Held: []contributions.MemberHeld{{Member: "armor", Conditions: held}}}
	s.Require().NoError(frame.Validate())

	twice, err := sheetHeld("armor", append(armor.Statuses[:1:1], armor.Statuses[0]))
	s.Require().NoError(err)
	frame.Held[0].Conditions = twice
	s.Error(frame.Validate(), "one status saved twice is one holding twice")
}
