// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// rpg-project#1701: the encounter asks a sender's Notices() at every landing, and
// a table's notices are the same for the whole life of its words, so they are
// worked out where the words are built and only handed out afterwards.
func (s *WordsSuite) TestNoticesAreWorkedOutOnceAndOnlyHandedOut() {
	w := s.words()
	first := w.Notices()
	s.Require().NotEmpty(first, "positive first: there are notices to hand")

	// a read after the first does no work of its own: one copy of the list, and
	// nothing built (a rebuild of a game's rules is dozens of allocations).
	allocs := testing.AllocsPerRun(50, func() { _ = w.Notices() })
	s.Require().LessOrEqual(allocs, 2.0, "a read of the notices builds nothing")

	// and each caller has a list of its own: writing to one changes nobody's.
	first[0] = "scribbled"
	s.Require().NotEqual("scribbled", w.Notices()[0])
	require.Equal(s.T(), w.Notices(), w.Notices())
}
