// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// thing_words_live_test.go is what a used thing's status does when given,
// with statuses live: its words are shown to its holder, from what the rules
// report it did ([resolution.ActivationOutcome.WhenGiven]), once per giving.
// A second tonic whose status starts over shows them again and is told with
// that detail; the status is still held once, and bob is shown nothing of it.

func TestALiveThingsStatusShowsItsWordsAndAStartOverShowsThemAgain(t *testing.T) {
	s := launchOverScene(t, true, fighter("alice", 40), fighter("bob", 40))
	holdNoConditions(s.chars, s.sess, s.run)
	s.givenBy("alice", "give-bulls-tonic", "give-bulls-tonic-again")
	require.True(t, heldOf(t, s.mgr, s.run, "alice").Statuses, "precondition: alice is read from her statuses")

	s.activate("alice", s.rowsNamed("alice", overTonicRow)[0].ID)
	require.Equal(t, 1, s.holds("alice", bullsName), "the first tonic gave it")
	require.Equal(t, 1, timesShown(s.shown("alice"), bullsWords), "and showed its words once")
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}}, s.toldGiven("alice"))

	out, err := s.tryActivate("alice", s.rowsNamed("alice", overTonicRow)[0].ID)
	require.NoError(t, err, "the second tonic is used, not refused")
	require.NotNil(t, out)
	require.Equal(t, 2, timesShown(s.shown("alice"), bullsWords), "alice is shown the words a second time")
	require.Equal(t, []given{{Holder: "alice", Name: bullsName}, {Holder: "alice", Name: bullsName, Detail: "starts over"}},
		s.toldGiven("alice"), "the second giving is told with its detail")
	require.Equal(t, 1, s.holds("alice", bullsName), "she holds exactly one Bull's strength")
	require.Zero(t, timesShown(s.shown("bob"), bullsWords), "none of alice's words reached bob")
}
