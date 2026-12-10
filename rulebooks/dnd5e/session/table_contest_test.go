// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_contest_test.go is a whole drinking contest played through the real
// session (rpg-project#1648). The bar starts at 12 and rises by 1 a round, a
// stake is 20 copper, a guard's purse is 300 copper, a goblin guard saves with
// Constitution 10 (+0) and a fighter with Constitution 14 (+2): every number is a
// PLACEHOLDER of ours.

var errPlaceholderFault = errors.New("the store hiccupped (placeholder)")

// failOn is a failed drink asking the status named.
func failOn(status string) []game.Effect { return []game.Effect{failEffect(status)} }

const coinOfTheRun = 900 // alice, bob and carol hold 100 each; two guards hold 300 each (placeholder)

// reload is a restart of the host over the same stores: what a save and a reload
// of the run is.
func (s *tableScene) reload() { s.manager() }

// savedTotalOf is the save total of the nth `saved` step a seat made, from the
// record the GM reads.
func savedTotalsOf(t *testing.T, s *tableScene, seat string) []int {
	t.Helper()
	var out []int
	for _, step := range recordStepsOf(t, s, tableplay.StepSaved) {
		if step.Seat == seat {
			out = append(out, step.Total)
		}
	}

	return out
}

func TestTheDrinkingContestPlaysToItsEnd(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{bob: true, guards: true, stopAtOne: true, blessed: "bob"})
	require.Equal(t, coinOfTheRun, s.tableCoins(), "positive first: the run holds its coin, stakes in the pot")
	require.Equal(t, map[string]int{"alice": 80, "bob": 80, "carol": 100}, s.coinsOf(), "stakes were taken at the door, from every seat")
	require.Equal(t, map[string]int{"guard-1": 280, "guard-2": 280}, s.purses(), "a guard's from his sheet")
	require.True(t, holdsBless(t, s, "bob"), "bob carries carol's Bless")

	// ROUND ONE, the bar at 12: alice 15+2 passes; bob (blessed) 8+2+Bless's 4 = 14
	// passes (without the blessing, 10, he would fail); guard-1 12+0 passes (the bar
	// is not above it); guard-2 5+0 is out.
	_, err := s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", contestMove, 8, 4, 12, 5)
	require.NoError(t, err)
	require.Equal(t, []int{14}, savedTotalsOf(t, s, "bob"), "Bless counts in a save")
	require.Equal(t, []int{12}, savedTotalsOf(t, s, "guard-1"))
	require.Equal(t, []int{5}, savedTotalsOf(t, s, "guard-2"))
	require.True(t, s.guardHolds("guard-2", contestStatus), "the guard who failed is given the status")
	require.False(t, s.guardHolds("guard-1", contestStatus))
	require.Equal(t, coinOfTheRun, s.tableCoins(), "coin is conserved, to the copper")

	// ROUND TWO, the bar rises to 13: the same 12 now fails guard-1.
	_, err = s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", contestMove, 8, 4, 12)
	require.NoError(t, err)
	require.Equal(t, []int{12, 12}, savedTotalsOf(t, s, "guard-1"))
	require.True(t, s.guardHolds("guard-1", contestStatus), "a 12 passed at 12 and fails at 13: the bar rose")
	s.reload()
	require.Equal(t, coinOfTheRun, s.tableCoins())

	// ROUND THREE, the bar at 14: alice passes; bob 1+2+1 fails, and alice is the
	// last one in: she wins without a final drink.
	_, err = s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", contestMove, 1, 1)
	require.NoError(t, err)
	require.Nil(t, mustView(t, s.sitting()).Hand, "the contest is over")
	require.Equal(t, map[string]int{"alice": 160, "bob": 80, "carol": 100}, s.coinsOf(), "alice takes the pot of four stakes")
	require.Equal(t, map[string]int{"guard-1": 280, "guard-2": 280}, s.purses())
	require.Equal(t, coinOfTheRun, s.tableCoins(), "900 copper in, 900 copper out")

	// THE STATUS OUTLASTS THE GAME, exactly once each, and a reload does not lose it.
	s.reload()
	require.Equal(t, 1, s.holdsStatus("bob", "Drunk"))
	require.Equal(t, 0, s.holdsStatus("alice", "Drunk"), "the winner never failed")
	require.True(t, s.guardHolds("guard-1", contestStatus))
	require.True(t, s.guardHolds("guard-2", contestStatus))

	// THE NEXT CONTEST IS DEALT.
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.NotNil(t, mustView(t, s.sitting()).Hand, "a new contest is open")
	require.Equal(t, coinOfTheRun, s.tableCoins())
	require.Equal(t, 80, s.tablePot(), "four new stakes")
}

// THE ENDING WHERE EVERYONE STILL IN DRINKS THE ROUND OUT (the game's round has
// no early end): when all of them fail in one round nobody wins, the pot stays
// and carries to the next contest, where it is paid. The status here is a name
// and an end and nothing more: the mark.
func TestEveryoneFailingTheSameRoundLeavesThePotAndItIsPaidNextContest(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{bob: true, guards: true, mark: true})
	require.Equal(t, coinOfTheRun, s.tableCoins(), "positive first: stakes are in the pot")

	_, err := s.play("alice", contestMove, 1)
	require.NoError(t, err)
	require.NotNil(t, mustView(t, s.sitting()).Hand, "one failed, the rest drink on: the contest is open")
	_, err = s.play("bob", contestMove, 1, 1, 1)
	require.NoError(t, err, "bob, guard-1 and guard-2 drink the round out, and every one fails")

	view := mustView(t, s.sitting())
	require.Nil(t, view.Hand, "nobody is left: the contest is over")
	require.Equal(t, 80, view.Carry, "the pot of four stakes is left in the game, carried")
	require.Empty(t, view.Last.Winners, "nobody won it")
	require.Equal(t, map[string]int{"alice": 80, "bob": 80, "carol": 100}, s.coinsOf(), "no coin moved to anyone")
	require.Equal(t, coinOfTheRun, s.tableCoins(), "and none was lost")
	for _, member := range []string{"alice", "bob"} {
		require.Equal(t, 1, s.holdsStatus(member, "Tipsy"), "%s holds the mark, once", member)
	}
	require.True(t, s.guardHolds("guard-1", markStatus))
	s.reload()
	require.Equal(t, 1, s.holdsStatus("alice", "Tipsy"), "and it survives a reload")

	// THE NEXT CONTEST: four new stakes join the carried pot, and it is paid there.
	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	require.Equal(t, 160, s.tablePot(), "the carried pot and four stakes")
	require.Equal(t, coinOfTheRun, s.tableCoins())
	_, err = s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", contestMove, 1, 1, 1)
	require.NoError(t, err, "bob and both guards fail; alice, who passed, is the last one in")

	require.Nil(t, mustView(t, s.sitting()).Hand)
	require.Equal(t, map[string]int{"alice": 80 - 20 + 160, "bob": 60, "carol": 100}, s.coinsOf(), "alice is paid the whole carried pot")
	require.Equal(t, 0, mustView(t, s.sitting()).Carry, "nothing is left to carry")
	require.Equal(t, coinOfTheRun, s.tableCoins(), "900 copper across both contests, to the copper")
	require.Equal(t, 1, s.holdsStatus("alice", "Tipsy"), "alice, who held it already, holds it once: a second giving was never needed")
}

func TestAFightAtTheContestCallsItOffAndKeepsTheStatusAlreadyGiven(t *testing.T) {
	s := newContestSceneWith(t, contestSeats{bob: true, guards: true})
	_, err := s.play("alice", contestMove, 15)
	require.NoError(t, err)
	_, err = s.play("bob", contestMove, 1, 15, 15)
	require.NoError(t, err, "bob fails and is given the status; both guards pass")
	require.Equal(t, 1, s.holdsStatus("bob", "Drunk"), "positive first: bob holds the status")
	require.NotNil(t, mustView(t, s.sitting()).Hand, "the contest is open")
	require.Equal(t, 80, s.tablePot())

	s.startAFightWith("guard-1")

	view := mustView(t, s.sitting())
	require.Nil(t, view.Hand, "the fight calls the contest off")
	require.True(t, view.Last.Voided, "it is voided, not won")
	require.Equal(t, map[string]int{"alice": 100, "bob": 100, "carol": 100}, s.coinsOf(), "every stake comes back, to the copper")
	require.Equal(t, map[string]int{"guard-1": 300, "guard-2": 300}, s.purses())
	require.Equal(t, coinOfTheRun, s.tableCoins())
	require.Equal(t, 1, s.holdsStatus("bob", "Drunk"), "a status already given is KEPT: what happens today, reported and not decided")
}

func TestARefusedGiveNeverGivesASecondSave(t *testing.T) {
	// A status this place does not give: refused before the die.
	s := newContestScene(t)
	s.sess.byID["sess"].Tables[0].Settings.Game.Authored.Play.On = failOn("nonesuch")
	s.dice.mark()
	_, err := s.play("alice", contestMove, 3, 20)
	require.ErrorIs(t, err, session.ErrBadTableMove)
	require.Empty(t, s.dice.log, "refused before any roll: the Checker was asked nothing")

	// A fault in the give, after the die: the failed save stands, and a retry is
	// refused and rolls nothing.
	f := newContestScene(t)
	f.dice.mark()
	_, err = f.drinkWith(context.DeadlineExceeded, 3)
	require.Error(t, err, "positive first: a context fault fails the verb whole, and the save is not kept")
	f.dice.mark()
	_, err = f.drinkWith(errPlaceholderFault, 3, 20)
	require.NoError(t, err, "any other fault: the failed save stands")
	require.Equal(t, []int{3}, f.dice.log, "one die")
	f.dice.mark()
	_, err = f.play("alice", contestMove, 20)
	require.Error(t, err, "alice is out: a retry is refused")
	require.Empty(t, f.dice.log, "and rolls nothing")
}
