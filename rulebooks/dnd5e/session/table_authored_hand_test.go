// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// TestAnAuthoredGameDealtIsNotASittingFromBeforeTheChange: the session refuses a
// table whose hand was dealt before the table counted each seat's rolls and kept
// the mark to watch the next hand, by looking for those two scores in the game.
// An authored game (the contest) has neither, as it is not a dice game, and a
// hand dealt NOW must be playable. The dice table is the positive first.
func TestAnAuthoredGameDealtIsNotASittingFromBeforeTheChange(t *testing.T) {
	dice := newTableScene(t)
	dice.script(handScript()...)
	dice.move("alice", session.TableMoveSit)
	dice.move("bob", session.TableMoveSit)
	dice.move("alice", session.TableMoveDeal)
	_, err := dice.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "positive first: a dice hand dealt now is read")

	contest := newContestScene(t)
	require.NotNil(t, contest.sitting().Play.Game, "the contest hand is open")
	_, err = contest.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "an authored hand dealt now is not from before the change")
	require.NotErrorIs(t, err, session.ErrTableFromBeforeTheChange)
}
