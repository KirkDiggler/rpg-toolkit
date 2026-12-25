// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"slices"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/stretchr/testify/suite"
)

type SubjectWordsTableSuite struct{ suite.Suite }

func TestSubjectWordsTableSuite(t *testing.T) { suite.Run(t, new(SubjectWordsTableSuite)) }

// Every subject an effect may name has words a row's To reads, and the
// table names nothing else.
func (s *SubjectWordsTableSuite) TestEverySubjectHasWords() {
	for _, subject := range slices.Sorted(maps.Keys(subjects)) {
		s.NotEmpty(subjectWords[subject], "%s has no words", subject)
	}
	for subject := range subjectWords {
		s.True(subjects[subject], "%s has words but is no subject", subject)
	}
}

// Subjects are joined by "or"; one with no words is named as written.
func (s *SubjectWordsTableSuite) TestSubjectsAreJoined() {
	s.Equal("to its ability checks or to its saving throws", subjectsWords([]effects.Subject{Check, Save}))
	s.Equal("unheard_of", subjectsWords([]effects.Subject{"unheard_of"}))
	s.Empty(subjectsWords(nil))
}
