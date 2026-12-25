// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// rowIDs is every row's ID in rows, in order.
func rowIDs(rows []status.Row) []string {
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out
}

// TestWhatDodgingCarriesBeyondTheSwingIsShownWithNoTargetOnly: a dodging
// attacker's own swing asks nothing of its dodge (attacks against it, its
// Dexterity saves). The untargeted list shows both as not bearing, saying
// what they do and to what; a candidate's list is the swing's alone.
func (s *PreviewTestSuite) TestWhatDodgingCarriesBeyondTheSwingIsShownWithNoTargetOnly() {
	dodging := refs.Conditions.Dodging().ID
	actor := s.rogue(s.given(dodging, "", nil))
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), actor, informGoblin1)

	rows := previewRowsOf(out.StatusRows, dodging)
	s.Equal([]string{informRogue + ":dodging#0:harder to hit", informRogue + ":dodging#0:dex saves"}, rowIDs(rows))
	for _, row := range rows {
		s.Equal(status.NotBearing, row.State, row.ID)
		s.NotEmpty(row.Does, row.ID)
		s.NotEmpty(row.To, row.ID)
		s.Equal("Dodging", row.Title, row.ID)
	}
	s.Empty(previewRowsOf(out.StatusRowsByTarget[informGoblin1], dodging), "a candidate's list is the swing's alone")
}

// TestEachEffectIsOneRowAcrossTheMoment: the actor's events are read as one
// moment, so Bless's attack bonus, asked by the attack and not by the
// damage, is one applying row and never also not bearing; no ID repeats.
func (s *PreviewTestSuite) TestEachEffectIsOneRowAcrossTheMoment() {
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), s.armed(), informGoblin1)

	for name, rows := range map[string][]status.Row{
		"untargeted": out.StatusRows, "against the goblin": out.StatusRowsByTarget[informGoblin1],
	} {
		ids := rowIDs(rows)
		seen := map[string]bool{}
		for _, id := range ids {
			s.False(seen[id], "%s: %q appears twice in %v", name, id, ids)
			seen[id] = true
		}
		var bless []status.Row
		for _, row := range rows {
			if row.ID == informRogue+":blessed@bless-1:bless" {
				bless = append(bless, row)
			}
		}
		s.Require().Len(bless, 1, "%s: %v", name, ids)
		s.Equal(generic.Applies, bless[0].State, name)
	}
}

// TestSanctuarySaysItEndsWhenTheActorAttacks: declaring an attack ends the
// actor's own ward, so the preview asks declares_attack of the actor and
// says so, with no target and against one.
func (s *PreviewTestSuite) TestSanctuarySaysItEndsWhenTheActorAttacks() {
	actor := s.rogue(s.given("sanctuary", "sanctuary-1",
		map[string]any{status.GiverHole: informFighter, status.NumberCasterSaveDC: 13}))
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), actor, informGoblin1)

	for name, rows := range map[string][]status.Row{
		"untargeted": out.StatusRows, "against the goblin": out.StatusRowsByTarget[informGoblin1],
	} {
		ends := previewRowsOf(rows, "sanctuary")
		s.Require().NotEmpty(ends, name)
		last := ends[len(ends)-1]
		s.Equal(informRogue+":sanctuary@sanctuary-1:(ends)", last.ID, name)
		s.Equal(generic.Applies, last.State, name)
		s.Equal("ends", last.Does, name)
		s.Equal(status.TakesNow, last.Takes, name)
	}
}

// TestANotBearingRowSaysItsHoldersNumber: steady adds its holder's
// Dexterity modifier when it is attacked, which the rogue's own swing never
// asks. Its row says the number from the rogue's sheet (DEX 16, +3): the
// moment carries the holder's own numbers.
func (s *PreviewTestSuite) TestANotBearingRowSaysItsHoldersNumber() {
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), s.rogue(s.given("steady", "", nil)))

	row := s.rowOf(out.StatusRows, "steady")
	s.Equal(status.NotBearing, row.State)
	s.Equal(informRogue+":steady#0:braced", row.ID)
	s.Equal("+3", row.Does, "the holder's dex_mod fills the row")
}

// TestARowCarriesItsGiver: a row names who gave the status
// ([status.Row.Giver]), as the root fills it; the preview carries it as
// it is.
func (s *PreviewTestSuite) TestARowCarriesItsGiver() {
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil),
		s.rogue(s.given("blessed", "bless-1", map[string]any{status.GiverHole: "cleric-x"})))
	s.Equal("cleric-x", s.rowOf(out.StatusRows, "blessed").Giver)
}
