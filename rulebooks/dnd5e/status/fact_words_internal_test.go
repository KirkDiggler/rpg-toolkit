// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

type FactWordsTableSuite struct{ suite.Suite }

func TestFactWordsTableSuite(t *testing.T) { suite.Run(t, new(FactWordsTableSuite)) }

// leaf is the leaf's own text, which a fact with words must never fall back to.
const leaf = "the leaf's own text"

// Every facet a when can name has words, and the table names nothing else.
func (s *FactWordsTableSuite) TestEveryFacetHasWords() {
	for _, f := range slices.Sorted(maps.Keys(facets)) {
		words, ok := factWords[f]
		s.Require().True(ok, "%s has no words", f)
		s.NotEmpty(words.Unknown, "%s says nothing when it is missing", f)
		s.True(strings.HasPrefix(words.Unknown, "Depends on "), "%s: %q", f, words.Unknown)
		s.True(len(words.Is) > 0 || words.Other != "", "%s says nothing when it refuses", f)
	}
	for f := range factWords {
		s.True(facets[f], "%s has words but is no facet", f)
	}
}

// Every value a closed fact can take has its own words, never the leaf's.
func (s *FactWordsTableSuite) TestEveryClosedValueHasWords() {
	for f, set := range closedFacts {
		for v := range set {
			said := WhyInWords(Answer{State: effects.DoesNotApply, Why: leaf, Facet: f, Got: v})
			s.NotEqual(leaf, said, "%s %s", f, v)
			s.NotContains(said, "{got}", "%s %s", f, v)
		}
	}
}
