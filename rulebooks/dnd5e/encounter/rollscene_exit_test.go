// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// rollscene_exit_test.go is AN EXIT CLOSES THE LEAVER'S QUESTION
// (rpg-project#989, #1435): a question is asked of someone who is there, so a
// member leaving closes the windows asked of them, and the last one leaving
// closes the run's. The fixture is the posted hall of rollscene_ending_test.go.

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// rsMemberLeft is the reason a window is recorded withdrawn with when the
// member it asked left.
const rsMemberLeft = "the member left"

func rsExit(t *testing.T, enc *Encounter, who MemberID) *ExitOutput {
	t.Helper()
	out, err := enc.Exit(&ExitInput{Member: who})
	require.NoError(t, err)

	return out
}

// rsClosedFor is the closed beats by window seq: window -> beat.
func rsClosedFor(t *testing.T, enc *Encounter) map[uint64]map[string]any {
	t.Helper()
	out := map[uint64]map[string]any{}
	for _, beat := range rsClosedBeats(t, enc) {
		seq := uint64(beat["window"].(float64))
		_, twice := out[seq]
		require.False(t, twice, "window %d is recorded closed twice", seq)
		out[seq] = beat
	}

	return out
}

// TEST 1: one leaves, the others stay.
func TestAnExitClosesTheLeaversOpenRollWindow(t *testing.T) {
	room := rsOpenEnding(t)
	window := rsOpenWindow(t, room.enc, "alice")

	rsExit(t, room.enc, "alice")

	closed := rsClosedFor(t, room.enc)
	require.Len(t, closed, 1)
	require.Equal(t, string(RollWindowWithdrawn), closed[window.seq]["answer"])
	require.Equal(t, rsMemberLeft, closed[window.seq]["reason"])
	require.Empty(t, rsSaved(t, room.enc), "no window asks someone who is gone")
	loaded := reload(t, room.enc, room.caps)
	require.Empty(t, rsSaved(t, loaded))
	_, err := room.enc.CheckRollWindow(&RollWindowCheckInput{Window: window.seq})
	require.ErrorIs(t, err, ErrNoRollWindow)
}

// TEST 2: the last one leaves while asked.
func TestTheLastExitWhileAskedClosesTheRunWithItsWindowClosed(t *testing.T) {
	room := rsOpenEnding(t)
	window := rsOpenWindow(t, room.enc, "alice")
	rsExit(t, room.enc, "bob")
	rsExit(t, room.enc, "carol")
	rsExit(t, room.enc, soGuard)

	out := rsExit(t, room.enc, "alice")

	require.NotNil(t, out.Closed)
	require.Equal(t, "abandoned", out.Closed.Ending)
	closed := rsClosedFor(t, room.enc)
	require.Equal(t, string(RollWindowWithdrawn), closed[window.seq]["answer"])
	require.Empty(t, rsSaved(t, room.enc))
	require.NotNil(t, reload(t, room.enc, room.caps))
}

// TEST 3: another member's window is not the leaver's.
func TestAnExitLeavesAnotherMembersWindowStanding(t *testing.T) {
	room := rsOpenEnding(t)
	rsOpenWindow(t, room.enc, "alice")
	other := rsOpenPleaWindow(t, room.enc, "bob")

	rsExit(t, room.enc, "alice")

	require.Len(t, rsSaved(t, room.enc), 1)
	require.Equal(t, other.seq, rsSaved(t, room.enc)[0].Seq)
	require.NotContains(t, rsClosedFor(t, room.enc), other.seq)
	out, err := room.enc.CheckRollWindow(&RollWindowCheckInput{Window: other.seq})
	require.NoError(t, err)
	require.True(t, out.Lands)
}

// TEST 4: a continuing window is the leaver's too.
func TestAnExitClosesTheLeaversContinuingWindowOnce(t *testing.T) {
	room := rsOpenEnding(t)
	first := rsOpenWindow(t, room.enc, "alice")
	second, err := rsContinue(room.enc, "alice", first, first.revision)
	require.NoError(t, err)

	rsExit(t, room.enc, "alice")

	closed := rsClosedFor(t, room.enc)
	require.Len(t, closed, 2)
	require.Contains(t, closed, first.seq)
	require.Contains(t, closed, second.Seq)
	require.Empty(t, rsSaved(t, room.enc))
}

// TEST 5 (stays): an exit with no window open writes no window beat.
func TestAnExitWithNoRollWindowOpenWritesNoWindowBeat(t *testing.T) {
	room := rsOpenEnding(t)

	rsExit(t, room.enc, "alice")

	require.Empty(t, rsClosedBeats(t, room.enc))
}
