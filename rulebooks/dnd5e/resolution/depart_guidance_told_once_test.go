// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// TestGuidanceEndsWithOneReasonWhoeverLeaves: the cleric keeps Guidance up
// on the hero. Whoever leaves, the hero's Guidance is told ended for one
// reason, departed, in every list: the departure's Ended and the hold's
// break's Removed agree, so the host tells it once. The hero leaving ends
// Guidance first and the hold then empties (its break is members_empty);
// Guidance keeps the reason it ended for.
func (s *CastStatusTestSuite) TestGuidanceEndsWithOneReasonWhoeverLeaves() {
	out, err := s.castIn(spells.Guidance, "g-1", []string{heroID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	party := s.party(out)
	for name, leaver := range map[string]int{"the hero leaves": 0, "the cleric leaves": 2} {
		s.Run(name, func() {
			var others []Participant
			for i, p := range party {
				if i != leaver {
					others = append(others, p)
				}
			}
			left, err := Depart(s.ctx, &DepartInput{Character: party[leaver].Character, Others: others, Game: s.scenes.game})
			s.Require().NoError(err)
			reasons := map[string]bool{}
			for _, e := range left.Ended {
				if string(e.Address.MemberID) == heroID && e.Address.ConditionRef == ref("guided") {
					reasons[e.Reason] = true
				}
			}
			s.Require().Len(left.ConcentrationBreaks, 1)
			for _, e := range left.ConcentrationBreaks[0].Removed {
				if string(e.Address.MemberID) == heroID && e.Address.ConditionRef == ref("guided") {
					reasons[e.Reason] = true
				}
			}
			s.Equal(map[string]bool{DepartedReason: true}, reasons, "one ending, one reason")
		})
	}
}
