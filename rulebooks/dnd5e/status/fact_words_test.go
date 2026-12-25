// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type FactWordsSuite struct{ suite.Suite }

func TestFactWordsSuite(t *testing.T) { suite.Run(t, new(FactWordsSuite)) }

func (s *FactWordsSuite) why(state effects.State, facet effects.Facet, got effects.Value) string {
	return status.WhyInWords(status.Answer{State: state, Why: "leaf words", Facet: facet, Got: got})
}

// A missing fact says what it depends on; a refusing one says what is so.
func (s *FactWordsSuite) TestAFactIsSaidPlainly() {
	s.Equal("Depends on whether you have advantage", s.why(effects.Depends, status.FacetMode, ""))
	s.Equal("No other enemy of the target is within 5 feet of it", s.why(effects.DoesNotApply, status.FacetEnemyBesideTarget, status.No))
	s.Equal("The attacker is not within 5 feet of the target", s.why(effects.DoesNotApply, status.FacetWithin5ft, status.No))
	s.Equal("It is fire damage", s.why(effects.DoesNotApply, status.FacetType, status.Fire))
	s.Equal("3 others still hold it", s.why(effects.DoesNotApply, status.FacetLeft, "3"))
}

// A status's own pool says how much of it is left.
func (s *FactWordsSuite) TestAShortPoolSaysWhatIsLeft() {
	s.Equal("No superiority dice left", s.why(effects.DoesNotApply, "superiority_dice", "0"))
	s.Equal("2 charges left", s.why(effects.DoesNotApply, "charges", "2"))
}

// The leaf's own text stays where no fact decided it, and for an author's
// value the fact's words do not name; an applying answer has no why.
func (s *FactWordsSuite) TestTheLeafsTextStaysWhereNoFactDecided() {
	s.Equal("leaf words", s.why(effects.DoesNotApply, "", ""))
	s.Equal("leaf words", s.why(effects.DoesNotApply, status.FacetHands, "three"))
	s.Empty(s.why(effects.Applies, "", ""))
}

// Rows carry the words: a wolf with no packmate known, and a battle master
// out of dice.
func (s *FactWordsSuite) TestRowsCarryTheWords() {
	answers := []status.Answer{
		{Status: "pack_tactics", State: effects.Depends, Why: "ally_beside_target is missing", Facet: status.FacetAllyBesideTarget},
		{Status: "battle-master", State: effects.DoesNotApply, Why: "dice is 0, not some", Facet: "dice", Got: "0"},
	}
	rows := status.Rows("wolf-1", nil, answers)
	s.Require().Len(rows, 2)
	s.Equal("Depends on whether an ally of the attacker is within 5 feet of the target", rows[0].Why)
	s.Equal("No dice left", rows[1].Why)
}
