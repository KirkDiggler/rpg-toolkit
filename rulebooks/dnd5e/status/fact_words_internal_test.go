// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"regexp"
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
			for _, holder := range []string{"", "Grik"} {
				said := WhyInWords(Answer{State: effects.DoesNotApply, Why: leaf, Facet: f, Got: v}, holder)
				s.NotEqual(leaf, said, "%s %s", f, v)
				s.NotContains(said, "{", "%s %s", f, v)
			}
		}
	}
}

// saysYou is whether words speak to the holder.
var saysYou = regexp.MustCompile(`(?i)\byou(r)?\b`)

// all is every line of words.
func all(w FactWords) []string {
	out := []string{w.Unknown, w.Other, w.Met}
	for _, said := range w.Is {
		out = append(out, said)
	}
	return out
}

// speaksToYou is whether any line of words says you.
func speaksToYou(w FactWords) bool {
	return slices.ContainsFunc(all(w), saysYou.MatchString)
}

// Every entry that says you has the same words naming the holder, line for
// line, and those words never say you.
func (s *FactWordsTableSuite) TestEveryYouHasTheHoldersName() {
	tables := map[string]FactWords{"pool": poolWords("dice"), "not given": notGivenWords}
	for f, w := range factWords {
		tables[string(f)] = w
	}
	for c, w := range causeWords {
		tables["cause "+string(c)] = w
	}
	for name, w := range tables {
		if w.Theirs == nil {
			s.False(speaksToYou(w), "%s says you with no words for anyone else", name)
			continue
		}
		t := *w.Theirs
		s.False(speaksToYou(t), "%s: its words for anyone else say you", name)
		s.Equal(w.Unknown == "", t.Unknown == "", "%s: Unknown", name)
		s.Equal(w.Other == "", t.Other == "", "%s: Other", name)
		s.Equal(w.Met == "", t.Met == "", "%s: Met", name)
		s.ElementsMatch(slices.Collect(maps.Keys(w.Is)), slices.Collect(maps.Keys(t.Is)), "%s: Is", name)
		s.True(slices.ContainsFunc(all(t), func(line string) bool { return strings.Contains(line, "{holder}") }), "%s names no holder", name)
	}
}

// Every cause the leaf gives has words.
func (s *FactWordsTableSuite) TestEveryCauseHasWords() {
	for _, c := range []effects.Cause{effects.CauseOverlap, effects.CauseOncePer, effects.CauseFromNotHeld, effects.CauseShort} {
		s.NotEmpty(causeWords[c].Other, c)
		s.Require().NotNil(causeWords[c].Theirs, c)
		s.NotEmpty(causeWords[c].Theirs.Other, c)
	}
	s.Len(causeWords, 4)
}
