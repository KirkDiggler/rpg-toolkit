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

	// a real save from v0.275.7: its game the dice settings, no written game
	raw, err := os.ReadFile("testdata/table_sitting_v0.275.7.json")
	require.NoError(t, err)
	require.Contains(t, string(raw), `"rules"`, "positive first: it is a real older save, in the dice shape")
	var old tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &old))
	require.Nil(t, old.Settings.Game.Authored)
	// seated as this run's table, so the member can see it
	stored0 := s.sitting()
	old.Settings.ID, old.Settings.Seats, old.Seats = stored0.Settings.ID, stored0.Settings.Seats, stored0.Seats
	s.sess.byID["sess"].Tables[0] = old
	stored := asJSON(t, s.sess.byID["sess"].Tables)
	saves := s.sess.saves
	for _, kind := range []session.TableMoveKind{session.TableMoveSit, session.TableMoveDeal, session.TableMoveRoll, session.TableMoveLeave} {
		_, err = s.rawMove("alice", kind)
		refusedWith(t, err, session.ErrTableFromBeforeTheChange, "table move: table saved before the table changed: "+words)
	}
	// THE READ NAMES THE TABLE AND READS THE REST: it is refused by its id, not the
	// member's whole list.
	read, err = s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, []session.TableRefused{{Table: old.Settings.ID, Words: words}}, read.Refused)
	for _, view := range read.Tables {
		require.NotEqual(t, old.Settings.ID, view.ID, "the old table is not listed")
	}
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

// A TABLE SAVED AT session v0.276.11 WITH THE BUILT-IN CONTEST STILL LOADS AND PLAYS:
// its game is saved in the written form (the contest was always built as written rules),
// so it is read as any written game, and the move made at it is judged by the game.
// The save is a real one (testdata/table_sitting_builtin_v0.276.11.json), its game
// still holding the `rules` the dice settings left behind, which are read no more.
func TestABuiltInContestSavedBeforeStillLoadsAndPlays(t *testing.T) {
	raw, err := os.ReadFile("testdata/table_sitting_builtin_v0.276.11.json")
	require.NoError(t, err)
	require.Contains(t, string(raw), `"rules"`, "positive first: it is a real older save, in the older game shape")
	var saved tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &saved))
	require.NotNil(t, saved.Settings.Game.Authored)

	s := newContestScene(t)
	s.sess.byID["sess"].Tables[0] = saved
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "it loads, and is not refused as a table saved before the change")
	require.Len(t, read.Tables, 1)
	require.Empty(t, read.Refused)
}

// AN OLD TABLE IS REFUSED PER TABLE: the run's other tables are still read and still
// played. A run holding one table saved in the dice shape (a real save, v0.275.7) beside
// one written game names the old one in Refused and lists the other; a move at the other
// is made.
func TestAnOldTableDoesNotStopTheRunsOtherTables(t *testing.T) {
	s := newTableScene(t)
	good := s.sitting()
	other := good
	other.Settings.ID, other.Settings.Name = "other-table", "The other table"
	raw, err := os.ReadFile("testdata/table_sitting_v0.275.7.json")
	require.NoError(t, err)
	var old tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &old))
	require.Nil(t, old.Settings.Game.Authored, "positive first: the save is in the dice shape")
	old.Settings.ID, old.Settings.Seats, old.Seats = good.Settings.ID, good.Settings.Seats, good.Seats
	s.sess.byID["sess"].Tables = []tableplay.SittingData{old, other}

	in := &session.TablesInput{Session: "sess", Member: "alice"}
	full, err := s.mgr.Tables(context.Background(), in)
	require.NoError(t, err)
	read, err := actionReader(t, s.sess, s.encs, s.chars).Tables(context.Background(), in)
	require.NoError(t, err)
	require.Equal(t, full, read)
	require.Equal(t, []session.TableRefused{{Table: good.Settings.ID, Words: "This table was saved before the table changed; start a new run to play at it."}}, read.Refused)
	require.Len(t, read.Tables, 1)
	require.Equal(t, "other-table", read.Tables[0].ID, "the other table is read")

	_, err = s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: "other-table", Kind: session.TableMoveSit, At: s.now,
	})
	require.NoError(t, err, "and played")
	_, err = s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: good.Settings.ID, Kind: session.TableMoveSit, At: s.now,
	})
	require.ErrorIs(t, err, session.ErrTableFromBeforeTheChange, "while the old one is refused by name")
}
