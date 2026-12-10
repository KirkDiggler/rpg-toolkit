// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_door_test.go is the session's Door (rpg-project#1616, S8a): coin is
// paid at it, from a guard's monster sheet or a player's character sheet, and
// a seat that is not in a fight pays because the cost names only coin.

// stakeOf is the ask a deal makes of one seat: the open step's cost, in coin.
func stakeOf(member string, copper int) *session.PayAskT {
	return &session.PayAskT{
		Member: member, Key: "stake",
		Profile: &combat.SpendProfile{Pools: map[coreResources.ResourceKey]int{combat.CoinPool: copper}},
	}
}

// aDoor is the table's door over a scene whose guard-1 holds 300 copper on
// his sheet (set here, so these tests do not wait on what launch sets).
func aDoor(t *testing.T, s *tableScene) *session.TableDoorForTest {
	t.Helper()
	for i := range s.sess.byID["sess"].NPCs {
		if s.sess.byID["sess"].NPCs[i].ID == "guard-1" {
			s.sess.byID["sess"].NPCs[i].Wallet = currency.FromCopper(300)
		}
	}
	door, err := s.mgr.NewTableDoorForTest(context.Background(), "sess")
	require.NoError(t, err)

	return door
}

func TestTheDoorPaysAGuardFromHisSheet(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)
	ctx := context.Background()

	ok, err := door.CanPay(ctx, stakeOf("guard-1", 20))
	require.NoError(t, err)
	require.True(t, ok, "positive first: a guard with 300 copper can pay 20")
	require.Equal(t, 300, door.GuardCoin("guard-1"), "asking changes nothing")

	paid, err := door.Pay(ctx, stakeOf("guard-1", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused)
	require.Equal(t, 280, door.GuardCoin("guard-1"), "the coin left his sheet")

	paid, err = door.Pay(ctx, stakeOf("guard-1", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused)
	require.Equal(t, 260, door.GuardCoin("guard-1"), "a second pay in the verb reads what the first took")

	held, err := door.Holds(ctx, &session.HoldsAskT{Members: []string{"guard-1", "guard-2", "alice"}})
	require.NoError(t, err)
	require.Equal(t, 260, held.Coin["guard-1"], "Holds answers from his sheet")
	require.NotContains(t, held.Coin, "alice", "a player has no purse to hold")
	require.Equal(t, 100, s.coins("alice"), "no character sheet was touched")
}

func TestTheDoorPaysAPlayerOutOfAFight(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)

	ok, err := door.CanPay(context.Background(), stakeOf("alice", 20))
	require.NoError(t, err)
	require.True(t, ok, "alice is in no fight and holds no round, and the stake names only coin")

	paid, err := door.Pay(context.Background(), stakeOf("alice", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused)
	coin, held := door.HeldCoin("alice")
	require.True(t, held, "the sheet is held by the verb, to be saved when it returns nil")
	require.Equal(t, 80, coin)
	require.Equal(t, 100, s.coins("alice"), "and not yet saved")
}

func TestTheDoorRefusesWhatTheWalletCannotCover(t *testing.T) {
	s := newTableScene(t)
	door := aDoor(t, s)
	ctx := context.Background()

	paid, err := door.Pay(ctx, stakeOf("bob", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused, "positive first: bob's 100 copper covers 20")

	ok, err := door.CanPay(ctx, stakeOf("bob", 200))
	require.NoError(t, err)
	require.False(t, ok, "80 copper does not cover 200")
	paid, err = door.Pay(ctx, stakeOf("bob", 200))
	require.NoError(t, err, "a refusal is an answer, not an error")
	require.NotEmpty(t, paid.Refused)
	coin, _ := door.HeldCoin("bob")
	require.Equal(t, 80, coin, "a refused pay takes nothing")

	paid, err = door.Pay(ctx, stakeOf("guard-1", 301))
	require.NoError(t, err)
	require.NotEmpty(t, paid.Refused, "a guard's sheet is held to his wallet too")
	require.Equal(t, 300, door.GuardCoin("guard-1"))
}

func TestAGuardsPurseIsOnHisSheetAtLaunch(t *testing.T) {
	s := newTableScene(t)

	require.Equal(t, 300, s.sitting().Settings.Seats[0].Purse.Copper, "positive first: the site's purse is 3 gp, 300 copper")
	require.Equal(t, map[string]int{"guard-1": 300, "guard-2": 300}, s.purses(), "each seat's purse is on his sheet")

	seated := map[string]int{}
	for _, table := range s.sess.byID["sess"].Tables {
		for _, seat := range table.Settings.Seats {
			seated[seat.Member] = seat.Purse.Copper
		}
	}
	for _, npc := range s.sess.byID["sess"].NPCs {
		require.Equal(t, seated[npc.ID], npc.Wallet.Copper, "%s carries what his seat's purse was, or nothing", npc.ID)
	}

}

// TestAGuardsWinningsLandOnHisSheetNotACharacters: a hand the guards win pays
// into his monster sheet. No character is loaded for him (the store would
// answer "no such character" for his id, and the fake counts every ask).
func TestAGuardsWinningsLandOnHisSheetNotACharacters(t *testing.T) {
	s := newTableScene(t)
	s.script(3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	require.Equal(t, 280, s.purse("guard-1"), "positive first: his stake left his sheet at the deal")
	before := s.purses()

	s.rollAndShow("alice")
	s.move("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	s.rollAndShow("bob")
	s.move("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)

	after := s.purses()
	require.Greater(t, after["guard-1"]+after["guard-2"], before["guard-1"]+before["guard-2"], "a guard won the pot")
	require.Zero(t, s.chars.asked["guard-1"]+s.chars.asked["guard-2"], "no character sheet was asked for a guard")
	require.NotContains(t, s.chars.byID, "guard-1", "and none was made")
}

// TestTheViewShowsAGuardsPurseFromHisSheet: ViewFor leaves a guard's purse 0
// for the host to fill, and the host fills it from his monster sheet, in a
// read of the tables and in what a move answers.
func TestTheViewShowsAGuardsPurseFromHisSheet(t *testing.T) {
	s := newTableScene(t)
	for i := range s.sess.byID["sess"].NPCs {
		if s.sess.byID["sess"].NPCs[i].ID == "guard-1" {
			s.sess.byID["sess"].NPCs[i].Wallet = currency.FromCopper(250)
		}
	}
	purses := func(seats []tableplay.SeatView) map[string]int {
		out := map[string]int{}
		for _, seat := range seats {
			if seat.Guard {
				out[seat.Member] = seat.Purse
			}
		}

		return out
	}

	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Len(t, read.Tables, 1)
	require.Len(t, read.Tables[0].Seats, 2, "positive first: both guards are at the table")
	require.Equal(t, map[string]int{"guard-1": 250, "guard-2": 300}, purses(read.Tables[0].Seats), "a read shows each purse from his sheet")

	moved, err := s.rawMove("alice", session.TableMoveSit)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"guard-1": 250, "guard-2": 300}, purses(moved.Table.Seats), "so does a move's answer")
}

// TestASeatedPlayerPaysCoinWithNoTurnAndNothingOfATurn: a seated player is not
// in a fight and holds no round at the table. The stake is paid because it names
// only coin; a table cost that names an action is refused whole, coin unspent.
func TestASeatedPlayerPaysCoinWithNoTurnAndNothingOfATurn(t *testing.T) {
	s := newTableScene(t)
	require.Nil(t, s.chars.byID["alice"].ActionEconomy, "precondition: alice holds no action economy")
	door := aDoor(t, s)
	ctx := context.Background()

	paid, err := door.Pay(ctx, stakeOf("alice", 20))
	require.NoError(t, err)
	require.Empty(t, paid.Refused, "positive first: the coin-only stake is paid with no round")
	coin, _ := door.HeldCoin("alice")
	require.Equal(t, 80, coin)

	both := stakeOf("bob", 20)
	both.Profile.Slots = map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}
	ok, err := door.CanPay(ctx, both)
	require.NoError(t, err)
	require.False(t, ok, "a cost that names an action is not paid out of a fight")
	paid, err = door.Pay(ctx, both)
	require.NoError(t, err)
	require.NotEmpty(t, paid.Refused, "it is refused whole")
	_, held := door.HeldCoin("bob")
	require.False(t, held, "and bob's coin was never touched")
	require.Equal(t, 100, s.coins("bob"))
}

// oldSitting is a table saved by this module at rulebooks/dnd5e/session
// v0.275.2, mid-hand: the stored form of the sitting before the table held its
// guards' coin on their sheets (it carries `purses`).
func oldSitting(t *testing.T) tableplay.SittingData {
	t.Helper()
	raw, err := os.ReadFile("testdata/table_sitting_v0.275.2.json")
	require.NoError(t, err)
	require.Contains(t, string(raw), `"purses"`, "precondition: the fixture is the old shape")
	var sitting tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &sitting))

	return sitting
}

func TestATableSavedBeforeTheChangeIsRefusedWithASentence(t *testing.T) {
	const words = "This table was saved before the table changed; start a new run to play at it."
	s := newTableScene(t)
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Len(t, read.Tables, 1, "positive first: a fresh run's table answers")
	s.move("alice", session.TableMoveSit)

	s.sess.byID["sess"].Tables[0] = oldSitting(t)
	stored := asJSON(t, s.sess.byID["sess"].Tables)
	saves := s.sess.saves

	for _, kind := range []session.TableMoveKind{
		session.TableMoveSit, session.TableMoveDeal, session.TableMoveRoll, session.TableMoveLeave,
	} {
		_, err = s.rawMove("alice", kind)
		refusedWith(t, err, session.ErrTableFromBeforeTheChange, "table move: table saved before the table changed: "+words)
	}
	// the read names the table and does not refuse the member's whole list
	read, err = s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, []session.TableRefused{{Table: oldSitting(t).Settings.ID, Words: words}}, read.Refused)
	require.Empty(t, read.Tables, "the old table is not listed")

	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "it is not migrated and not reset")
	require.Equal(t, saves, s.sess.saves, "and nothing was saved")

	// THE REST OF THE RUN WORKS: a member leaves the run past the old table.
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "still the old table, untouched")
}

// TestAnOldTableOutOfSightIsNoSuchTable: in a run saved before the change, a
// member who cannot see a table gets what a new run gives for it ("no such
// table"), not the old-table sentence, which would say a table exists that
// they may not know of. A member who can see it gets the sentence.
func TestAnOldTableOutOfSightIsNoSuchTable(t *testing.T) {
	const farWords = "table move: no such table: There is no such table in this run."
	s := newTableScene(t)
	_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: "far-table", Kind: session.TableMoveSit, At: s.now,
	})
	refusedWith(t, err, session.ErrNoTable, farWords)
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Len(t, read.Tables, 1, "positive first: in a new run alice reads the one table she can see")

	stored := s.sess.byID["sess"].Tables
	old := oldSitting(t)
	far := old
	far.Settings.ID, far.Settings.Seats = stored[1].Settings.ID, stored[1].Settings.Seats
	far.Seats = nil // nobody sits at it
	s.sess.byID["sess"].Tables[1] = far
	_, err = s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: "alice", Table: "far-table", Kind: session.TableMoveSit, At: s.now,
	})
	refusedWith(t, err, session.ErrNoTable, farWords)
	read, err = s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "an old table she cannot see is not told of")
	require.Len(t, read.Tables, 1)
	require.Empty(t, read.Refused, "not even by name")

	s.sess.byID["sess"].Tables[0] = old
	_, err = s.rawMove("alice", session.TableMoveSit)
	require.ErrorIs(t, err, session.ErrTableFromBeforeTheChange, "and the table she can see says it is old")
}
