// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_host_test.go is rpg-project#1652 (S20d): what the session's host answers
// to a give_status. WOULD answers no only when this place does not give the
// status at all; a creature that already holds it is no refusal (the ruling on
// rpg-toolkit#2909): Would yes, Do says NothingApplied, and the table writes a
// fixed record sentence. The status names here are ours (placeholders).

func TestAStatusThisPlaceDoesNotGiveRefusesTheMoveBeforeAnyRoll(t *testing.T) {
	ok := newContestScene(t)
	ok.dice.mark()
	_, err := ok.drink("alice", 3)
	require.NoError(t, err)
	require.Equal(t, []int{3}, ok.dice.log, "positive first: the declared status lets the move be made, and one die is rolled")

	s := newContestScene(t)
	s.sess.byID["sess"].Tables[0].Settings.Game.Authored.Play.On = []game.Effect{failEffect("nonesuch")}
	before := s.frozen()
	s.dice.mark()

	_, err = s.drink("alice", 3)
	require.ErrorIs(t, err, session.ErrBadTableMove, "the move is refused, as a player's refusal")
	require.ErrorContains(t, err, "cannot be made", "in the table's own words")
	require.Empty(t, s.dice.log, "and nothing was rolled: a refusal hands nobody a second roll")
	s.requireHeld(before, "a move the host would not make")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused), "it is a refusal of the move, not a step")
}

func TestHostAnswersNoToAStatusThePlaceDoesNotGiveWithAFixedReason(t *testing.T) {
	s := newContestScene(t)
	host, err := s.mgr.NewTableCheckerForTest(context.Background(), "sess")
	require.NoError(t, err)
	asked := func(status string) *tableplay.Request {
		return &tableplay.Request{Kind: tableplay.KindGiveStatus, Member: "alice", Body: []byte(`{"id":"` + status + `"}`)}
	}

	verdict, err := host.Would(context.Background(), asked(contestStatus))
	require.NoError(t, err)
	require.Empty(t, verdict.Refused, "positive first: the declared status is one the host would give")

	verdict, err = host.Would(context.Background(), asked("nonesuch"))
	require.NoError(t, err)
	require.Equal(t, "it is not a status this place gives", verdict.Refused)
	done, err := host.Do(context.Background(), asked("nonesuch"))
	require.NoError(t, err)
	require.Equal(t, "it is not a status this place gives", done.Refused, "Do refuses it the same way, in the same words")
	require.False(t, done.NothingApplied, "a refusal and nothing applied are never both answered")
}

func TestACreatureThatAlreadyHoldsTheStatusIsNotRefusedOrFolded(t *testing.T) {
	s := newContestScene(t)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-1", OptionID: "drink-me",
	})
	require.NoError(t, err)
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "positive first: alice already holds the status")

	_, err = s.drink("alice", 3)
	require.NoError(t, err, "Would said yes, so the move was made")

	require.Len(t, stepsOfKind(tableActs(t, s.mgr, "alice"), tableplay.StepFolded), 1, "her failed save stands: she is out as any seat is")
	nothing := recordStepsOf(t, s, tableplay.StepNothingApplied)
	require.Len(t, nothing, 1, "the table records that nothing was applied")
	require.Empty(t, recordStepsOf(t, s, tableplay.StepStatusRefused), "and it is no refusal")
	require.Equal(t, 1, s.holdsStatus("alice", "Drunk"), "she holds it once")
}
