// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/tablegame"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S24d, the session's half (rpg-project#1681): the table's game is the written
// game the site compiled, and a table saved with a game in the old dice shape is
// refused by name.

// A TABLE SAVED WITH ITS GAME IN THE OLD SHAPE (the dice settings, no written
// game) is refused by name, never migrated and never reset: the table is set up
// again from the site, which is a new run.
func TestATableSavedWithTheOldDiceGameIsRefusedByName(t *testing.T) {
	const words = "This table was saved before the table changed; start a new run to play at it."
	s := newTableScene(t)
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Len(t, read.Tables, 1, "positive first: a fresh run's table answers")
	require.NotNil(t, s.sitting().Settings.Game.Authored, "and its game is the written form")
	s.move("alice", session.TableMoveSit)

	old := s.sitting()
	old.Settings.Game = tableplay.Game{
		ID: old.Settings.Game.ID, Name: old.Settings.Game.Name,
		Rules: tablegame.Rules{Dice: 5, Sides: 6, KeepAtLeast: 1, FaceScores: []int{1, 2, 0, 4, 5, 6}, Low: true},
		Slots: []string{"Wish", "Wager", "Leap", "Favor", "Fortune"},
	}
	s.sess.byID["sess"].Tables[0] = old
	stored := asJSON(t, s.sess.byID["sess"].Tables)
	saves := s.sess.saves
	for _, kind := range []session.TableMoveKind{session.TableMoveSit, session.TableMoveDeal, session.TableMoveRoll, session.TableMoveLeave} {
		_, err = s.rawMove("alice", kind)
		refusedWith(t, err, session.ErrTableFromBeforeTheChange, "table move: table saved before the table changed: "+words)
	}
	_, err = s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	refusedWith(t, err, session.ErrTableFromBeforeTheChange, "tables: table saved before the table changed: "+words)
	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "it is not migrated and not reset")
	require.Equal(t, saves, s.sess.saves, "and nothing was saved")
}

// A GAME THE ENGINE REFUSES FAILS THE LAUNCH BY ITS REASON: the compiler judges
// the shape of what is written, the table what it can play (a game of pieces is
// played by the cup rules, which read their own moves as the page writes them).
func TestAGameTheTableCannotPlayFailsTheLaunchByItsReason(t *testing.T) {
	_, err := launchTableScene(t, 100)
	require.NoError(t, err, "positive first: the site as written launches")

	_, err = launchTableScene(t, 100, "        does: { reveal: cup, into: showing }\n", "        does: { reveal: cup, into: kept }\n")
	require.ErrorIs(t, err, session.ErrInvalidWorld)
	require.True(t, strings.Contains(err.Error(), `the move "show" is played as`), "the reason is the table's: %v", err)
}

// A TABLE SAVED AT session v0.276.11 WITH THE BUILT-IN CONTEST STILL LOADS: its
// game is in the form it is dealt in today (`builtin:` reads until S24e), so
// the bytes are what a contest dealt now saves, and nothing is refused.
func TestABuiltInContestSavedBeforeStillLoadsAndIsTheSameBytes(t *testing.T) {
	raw, err := os.ReadFile("testdata/table_sitting_builtin_v0.276.11.json")
	require.NoError(t, err)
	var saved tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &saved))

	s := newContestScene(t)
	require.Equal(t, string(raw), asJSON(t, s.sitting()), "positive first: a contest dealt now saves the same bytes")
	s.sess.byID["sess"].Tables[0] = saved
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "it loads, and is not refused as a table saved before the change")
	require.Len(t, read.Tables, 1)
}
