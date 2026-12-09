// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// table_blessed_door_test.go is rpg-toolkit#2897 part 1, one layer down: the
// door's payment hands in the run's other sheets, so a player blessed by another
// member (carol keeps Bless up) can sit, pay a stake, be dealt in, have his watch
// rolled with the blessing counted, and be refunded.

// blessedSite is the cheat site with carol's Bless on bob, laid in after the launch.
func blessedSite(t *testing.T) *tableScene {
	t.Helper()
	blessed, carol := blessedSheets(t, "bob")
	s := cheatSite(t, cheatTable)
	s.bless("bob", blessed, carol)
	require.True(t, holdsBless(t, s, "bob"), "precondition, positive first: bob carries Bless, kept up by carol")

	return s
}

func TestABlessedPlayerCanSit(t *testing.T) {
	s := blessedSite(t)
	_, err := s.rawMove("bob", session.TableMoveSit)
	require.NoError(t, err)
	require.Contains(t, seatMembers(t, s.sitting()), "bob")
}

func TestABlessedPlayerPaysTheStakeAndIsDealtIn(t *testing.T) {
	s := blessedSite(t)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)

	require.Equal(t, 80, s.coins("bob"), "his 20 cp stake was taken")
	hand := mustView(t, s.sitting()).Hand
	require.NotNil(t, hand)
	var dealt []string
	for _, seat := range hand.Seats {
		dealt = append(dealt, string(seat.Member))
	}
	require.Contains(t, dealt, "bob", "and he is dealt in")
}

func TestADealRollsTheBlessedWatchersWatchWithTheBlessingCounted(t *testing.T) {
	s := blessedSite(t)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	require.Nil(t, mustView(t, s.sitting()).Hand, "positive first: the hand is over")
	s.rawMoveOK("bob", session.TableMoveWatch)
	require.True(t, s.viewFor("bob").WatchingNext, "bob is marked to watch the next hand")

	s.script(handScript()...)
	s.dice.mark()
	_, err := s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err, "the next deal pays his stake and rolls his watch")

	watched, ok := actOf(t, s, "bob", tableplay.StepWatched)
	require.True(t, ok, "bob is told his watch")
	var d20, d4 int
	for i, size := range s.dice.sizes {
		if size == 20 && i+1 < len(s.dice.sizes) && s.dice.sizes[i+1] == 4 {
			d20, d4 = s.dice.log[i], s.dice.log[i+1]
		}
	}
	require.Positive(t, d4, "Bless's d4 was rolled right after the watch's d20")
	require.Equal(t, d20+1+d4, watched.Step.Total, "the d20, Wisdom 12 (+1) and Bless's d4: the blessing is counted")
}

func TestAFightCallingTheHandOffRefundsABlessedPlayer(t *testing.T) {
	s := aHandWithACupBlessed(t)
	require.Equal(t, 1000-20, s.coins("bob"), "positive first: bob paid his stake")

	s.startAFightWith("guard-1")
	require.Equal(t, 1000, s.coins("bob"), "bob has his stake back")
}

// aHandWithACupBlessed is aHandWithACup with carol's Bless on bob, laid in
// before the deal.
func aHandWithACupBlessed(t *testing.T) *tableScene {
	t.Helper()
	s := newGamblerlessSite(t)
	blessed, carol := blessedSheets(t, "bob")
	s.bless("bob", blessed, carol)
	for _, who := range []string{"alice", "bob"} {
		s.rawMoveOK(who, session.TableMoveSit)
	}
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.playTheTableOn()
	s.rawMoveOK("alice", session.TableMoveRoll)

	return s
}
