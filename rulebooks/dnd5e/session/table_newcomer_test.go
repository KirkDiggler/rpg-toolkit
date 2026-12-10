// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// table_newcomer_test.go is the session's half of carrying the newcomer's Watch
// out (rpg-project#1668): a player who sits BETWEEN hands marks a watch, through
// Manager.TableMove, and sees it on Manager.Tables alone.

func TestANewcomerWhoSitsBetweenHandsMarksAWatchAndOnlyHeSeesIt(t *testing.T) {
	s := aHandPlayedOut(t)
	require.False(t, offersWatch(s.viewFor("carol").Offered), "positive first: carol, not seated, is offered no watch")
	s.rawMoveOK("carol", session.TableMoveSit)
	require.True(t, offersWatch(s.viewFor("carol").Offered), "the newcomer, seated between hands, is offered it")

	marked := s.rawMoveOK("carol", session.TableMoveWatch)
	require.True(t, marked.Table.WatchingNext, "her own answer says she is marked")
	require.True(t, s.tables("carol").Tables[0].WatchingNext, "and so does her read of the tables")

	// widening: no other seat's read shows a sign of it.
	for _, who := range []string{"alice", "bob"} {
		read := s.tables(who)
		require.False(t, read.Tables[0].WatchingNext, "%s is not shown carol's mark as his own", who)
		require.NotContains(t, asJSON(t, read), "watching_next", "%s's read carries no sign of it", who)
		require.True(t, offersWatch(read.Offers[messHall].Moves), "%s is still offered watch: it is hers alone", who)
	}
}

func TestANewcomersMarkIsRolledAtTheNextDealAndSurvivesAReload(t *testing.T) {
	s := aHandPlayedOut(t)
	s.rawMoveOK("carol", session.TableMoveSit)
	s.rawMoveOK("carol", session.TableMoveWatch)
	s.reloaded()
	require.True(t, s.viewFor("carol").WatchingNext, "the mark survives a save and a reload")

	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Equal(t, 1, watchedStepsOf(t, s, "carol"), "the next deal rolled her watch")
	require.False(t, s.viewFor("carol").WatchingNext, "and spent the mark")
}

func TestANewcomerWhoLeavesLosesTheMark(t *testing.T) {
	s := aHandPlayedOut(t)
	s.rawMoveOK("carol", session.TableMoveSit)
	s.rawMoveOK("carol", session.TableMoveWatch)
	require.True(t, s.viewFor("carol").WatchingNext, "positive first: she is marked")
	s.rawMoveOK("carol", session.TableMoveLeave)
	s.rawMoveOK("carol", session.TableMoveSit)
	require.False(t, s.viewFor("carol").WatchingNext, "sitting again she is not marked")
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Zero(t, watchedStepsOf(t, s, "carol"), "and the deal rolls nothing for her")
}

// twoCheats is a site whose game defines two face-turning cheats and whose table allows both.
const (
	twoCheatGames = "    wins: low\n    cheats:\n      - {name: palm, kind: turn}\n      - {name: swap, kind: turn}\n"
	twoCheatTable = "    stake: \"2 sp\"\n    cheats: [palm, swap]\n"
)

func TestATwoCheatTableOffersBothFaceTurningMovesByNameAndAcceptsEach(t *testing.T) {
	for _, cheat := range []string{"palm", "swap"} {
		s := aHand(t, twoCheatTable, []int{20, 20}, cheatGames, twoCheatGames)
		offered := movesOfOffered(s.viewFor("alice").Offered)
		require.Contains(t, offered, "palm", "%s: positive first, both are offered by name", cheat)
		require.Contains(t, offered, "swap")
		read := s.tables("alice").Offers[messHall].Moves
		require.Contains(t, movesOfOffered(read), "palm", "through Manager.Tables too")
		require.Contains(t, movesOfOffered(read), "swap")

		out, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
			Session: "sess", Member: "alice", Table: messHall, Kind: session.TableMoveTurn, Move: cheat, Index: 0, Face: 1, At: s.now,
		})
		require.NoError(t, err, "turning by the name %q is accepted", cheat)
		require.NotNil(t, out)
	}
}

// two limits: palm may be turned 3 times a hand, swap once (placeholders).
const limitedCheats = "    wins: low\n    cheats:\n      - {name: palm, kind: turn, usesPerHand: 3}\n      - {name: swap, kind: turn, usesPerHand: 2}\n"

func (s *tableScene) turnBy(member, cheat string, index, face int) (*session.TableMoveOutput, error) {
	return s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: messHall, Kind: session.TableMoveTurn, Move: cheat, Index: index, Face: face, At: s.now,
	})
}

func usesLeft(t *testing.T, s *tableScene, member, move string) int {
	t.Helper()
	for _, m := range s.viewFor(member).Offered {
		if m.Name == move && m.UsesLeft != nil {
			return *m.UsesLeft
		}
	}
	t.Fatalf("%s is offered no limited %q", member, move)

	return 0
}

func TestTurningByTheSecondCheatSpendsItsUsesAndLeavesTheFirstsAlone(t *testing.T) {
	s := aHand(t, twoCheatTable, []int{20, 20, 20, 20, 20, 20}, cheatGames, limitedCheats)
	require.Equal(t, 3, usesLeft(t, s, "alice", "palm"), "positive first: palm has 3 uses, and the list can hold them")
	require.Equal(t, 2, usesLeft(t, s, "alice", "swap"))
	_, err := s.turnBy("alice", "swap", 0, 5)
	require.NoError(t, err)
	require.Equal(t, 3, usesLeft(t, s, "alice", "palm"), "palm's uses are untouched")
	require.Equal(t, 1, usesLeft(t, s, "alice", "swap"), "swap's are spent")
}

func TestAnExhaustedTurnNamesTheLimitOfTheCheatTurnedNotTheFirstWritten(t *testing.T) {
	s := aHand(t, twoCheatTable, []int{20, 20, 20, 20, 20, 20}, cheatGames, limitedCheats)
	for i := 0; i < 2; i++ {
		_, err := s.turnBy("alice", "swap", i, 5)
		require.NoError(t, err, "positive first: swap may be turned twice")
	}
	_, err := s.turnBy("alice", "swap", 2, 5)
	refusedWith(t, err, session.ErrAlreadyTurned,
		"table move: already turned a die this hand: You have turned 2 dice this hand, the most this table's game allows.")
}

func TestAMoveNameOnAnyKindButAPlayOrATurnIsRefusedByItsReason(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 20})
	_, err := s.turnBy("alice", "palm", 0, 5)
	require.NoError(t, err, "positive first: a name on a turn is taken")
	before := asJSON(t, s.sitting())
	for _, kind := range []session.TableMoveKind{
		session.TableMoveSit, session.TableMoveLeave, session.TableMoveSitOut, session.TableMoveSitIn, session.TableMoveDeal,
		session.TableMoveRoll, session.TableMoveKeep, session.TableMoveShow, session.TableMoveWatch, session.TableMovePlayOn,
	} {
		_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
			Session: "sess", Member: "alice", Table: messHall, Kind: kind, Move: "palm", At: s.now,
		})
		refusedWith(t, err, session.ErrBadTableMove,
			"table move: that move cannot be made at this table now: A move's name goes only with playing the game's own move or turning a die.")
	}
	require.Equal(t, before, asJSON(t, s.sitting()), "and nothing moved")
}
