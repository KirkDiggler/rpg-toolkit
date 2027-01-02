// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"
)

type ApplyOnlyWordsSuite struct{ suite.Suite }

func TestApplyOnlyWordsSuite(t *testing.T) { suite.Run(t, new(ApplyOnlyWordsSuite)) }

// Every fact and value an [Apply.Only] may ask has a player's words, and
// the words name nothing else: a new fact cannot fall back to its bare
// name on a row ("with recipient_type undead"). Catches: a fact added to
// the set with no words.
func (s *ApplyOnlyWordsSuite) TestEveryOnlyFactHasWords() {
	for _, f := range slices.Sorted(maps.Keys(OnlyFacts())) {
		for _, v := range OnlyFacts()[f] {
			s.NotEmpty(onlySaid[f][v], "%s %s has no words", f, v)
		}
	}
	for f, values := range onlySaid {
		for v := range values {
			s.Contains(OnlyFacts()[f], v, "%s %s has words but is not asked", f, v)
		}
	}
}
