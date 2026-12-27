// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OfferWordsSuite holds every rulebook offer to words a player can read:
// a short Label and a sentence (Says), so no option is shown by its For.
type OfferWordsSuite struct {
	suite.Suite
}

func TestOfferWordsSuite(t *testing.T) { suite.Run(t, new(OfferWordsSuite)) }

// offersOf is every Offer st's effects make, in order.
func offersOf(st status.Status) []status.Offer {
	var out []status.Offer
	for _, effect := range st.Effects {
		out = append(out, status.Of[status.Offer](effect.Do)...)
	}
	return out
}

func (s *OfferWordsSuite) TestEveryRulebookOfferHasALabelAndASentence() {
	seen := 0
	for _, st := range status.Rulebook() {
		offers := offersOf(st)
		for _, offer := range offers {
			seen++
			s.NotEmpty(offer.Label, "%s offers %q with no label", st.Name, offer.For)
			s.NotEmpty(offer.Says, "%s offers %q with no sentence", st.Name, offer.For)
		}
		if len(offers) > 1 {
			labels := map[string]bool{}
			for _, offer := range offers {
				s.False(labels[offer.Label], "%s: two options are both called %q", st.Name, offer.Label)
				labels[offer.Label] = true
			}
		}
	}
	s.GreaterOrEqual(seen, 8, "the rulebook's offers were found")
}

func (s *OfferWordsSuite) TestWrathsTwoOptionsAreToldByTheirWords() {
	var wrath status.Status
	for _, st := range status.Rulebook() {
		if st.Name == "wrath_of_the_storm" {
			wrath = st
		}
	}
	offers := offersOf(wrath)
	s.Require().Len(offers, 2)
	s.Equal("Lightning", offers[0].Label)
	s.Equal("Deal 2d8 lightning damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success.", offers[0].Says)
	s.Equal("Thunder", offers[1].Label)
	s.Equal("offers Thunder: Deal 2d8 thunder damage to the attacker. It makes a Dexterity saving throw and takes half damage on a success.",
		status.SayDo(offers[1]))
}
