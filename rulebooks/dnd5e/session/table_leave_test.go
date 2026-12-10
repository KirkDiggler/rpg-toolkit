// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_leave_test.go is what leaving a run does to a game table when coins
// are owed (rpg-project#1500, found in the review of rpg-toolkit#2727): a
// leave that pays someone, and a run closed by another verb with a player
// still seated.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// owed is what a leave's wallet changes add up to, by member.
func owed(changes []tableplay.WalletChange) map[string]int {
	out := map[string]int{}
	for _, change := range changes {
		out[change.Member] += change.Delta
	}
	return out
}

// TestALeaveThatPaysSomeoneMovesTheCoins: alice keeps five threes (total 0, the
// low hand), then bob leaves the run. Bob's leaving settles the hand, and the
// pot is paid to alice through the departure's own copy of her sheet.
func TestALeaveThatPaysSomeoneMovesTheCoins(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.rollAndShow("alice")
	s.move("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	before, wallets, doors := s.sitting(), s.coinsOf(), s.expectDoor()
	require.Equal(t, map[string]int{"alice": 80, "bob": 80}, wallets)

	s.dice.mark()
	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
	require.NoError(t, err)

	ctx := context.Background()
	want, err := tableplay.Leave(ctx, &tableplay.LeaveInput{Data: before, Member: "bob", Roller: &replay{faces: s.dice.log}, Host: doors})
	require.NoError(t, err)
	pay := owed(want.Wallets)
	require.Positive(t, pay["alice"], "precondition: bob's leaving pays alice")
	require.Equal(t, asJSON(t, want.Data), asJSON(t, s.sitting()))
	require.Equal(t, wallets["alice"]+pay["alice"], s.coins("alice"), "alice is paid the pot")
	require.Equal(t, wallets["bob"]+pay["bob"], s.coins("bob"), "bob loses what he put in")
}

// TestARunClosedWhileAPlayerIsSeatedTakesThemOffTheTable: an ending the party
// reaches closes the run in a Move, with both players seated at a hand. The
// run's close puts each off the table and moves the coins, with no beats.
func TestARunClosedWhileAPlayerIsSeatedTakesThemOffTheTable(t *testing.T) {
	ctx := context.Background()
	s, exit := closingTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	before, wallets, doors := s.sitting(), s.coinsOf(), s.expectDoor()
	require.Equal(t, map[string]int{"alice": 80, "bob": 80}, wallets)
	told := len(tableActs(t, s.mgr, "bob"))

	s.dice.mark()
	moved, err := s.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "alice", Path: []spatial.Position{exit}})
	require.NotNil(t, moved)
	require.NoError(t, err)
	status, err := s.mgr.Status(ctx, &session.StatusInput{Session: "sess"})
	require.NoError(t, err)
	require.False(t, status.Open, "precondition: the move closed the run")

	// Each player leaves in id order, through tableplay.Leave and the dice.
	replaying := &replay{faces: s.dice.log}
	data, pay := before, map[string]int{}
	for _, member := range []string{"alice", "bob"} {
		out, err := tableplay.Leave(ctx, &tableplay.LeaveInput{Data: data, Member: member, Roller: replaying, Host: doors})
		require.NoError(t, err)
		data = out.Data
		for who, delta := range owed(out.Wallets) {
			pay[who] += delta
		}
	}
	require.Equal(t, asJSON(t, data), asJSON(t, s.sitting()))
	for _, seat := range s.sitting().Seats {
		require.NotContains(t, []string{"alice", "bob"}, string(seat), "nobody is left seated at a closed run")
	}
	require.Equal(t, wallets["alice"]+pay["alice"], s.coins("alice"))
	require.Equal(t, wallets["bob"]+pay["bob"], s.coins("bob"))
	require.Len(t, tableActs(t, s.mgr, "bob"), told, "a closed run tells no table step")
}

// closingTableScene is the table scene with an ending alice reaches by one
// step, and that step's cell.
func closingTableScene(t *testing.T) (*tableScene, spatial.Position) {
	t.Helper()
	ctx := context.Background()
	probe := newTableScene(t)
	start := aliceAt(ctx, t, probe.mgr)
	exit := spatial.Position{X: start.X + 1, Y: start.Y}
	// An ending names an AUTHORED offset cell; find the one that is the exit.
	authored := spatial.Position{}
	for col := -30; col <= 30; col++ {
		if cell := hexCell(col, int(exit.Y)); cell == exit {
			authored = spatial.Position{X: float64(col), Y: exit.Y}
		}
	}
	require.NotZero(t, authored.Y, "the exit has an authored cell")

	s, err := launchTableSceneEdited(t, 100, func(c *dungeonspec.Compiled) {
		c.Endings = append(c.Endings, encounter.EndingInput{
			Key: "out", Trigger: encounter.TriggerReachedPosition{Position: authored, Member: "alice"},
		})
	})
	require.NoError(t, err)
	return s, exit
}
