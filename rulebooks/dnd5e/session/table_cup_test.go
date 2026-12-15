// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_cup_test.go is rpg-project#1523 at the session: a player's roll goes
// under the cup and is shown to the table by a second move once the game's
// beat has passed. The time is the host's: every move here is stamped by the
// scene's own clock, never by anything the move carries from a player.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// aBeatOnTheSite is the lead's placeholder for a game's beat, three seconds,
// written on this test's copy of the site only. No authored site names a beat.
const (
	beatWins = "    tie: split\n"
	beatLine = "    tie: split\n    showBeatSeconds: 3\n"
)

func newBeatScene(t *testing.T) *tableScene {
	t.Helper()
	s, err := launchTableScene(t, 100, beatWins, beatLine)
	require.NoError(t, err)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)

	return s
}

// handKinds is the kinds of table acts a member holds from one seat.
func handKinds(t *testing.T, s *tableScene, member, seat string) []tableplay.StepKind {
	t.Helper()
	var out []tableplay.StepKind
	for _, act := range tableActs(t, s.mgr, member) {
		if act.Step.Seat == seat {
			out = append(out, act.Step.Kind)
		}
	}

	return out
}

func TestTableShowIsAMove(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.move("alice", session.TableMoveRoll)
	require.NotNil(t, s.sitting().Cup, "precondition: the roll is under the cup")

	steps := s.move("alice", session.TableMoveShow)
	require.Nil(t, s.sitting().Cup, "shown, the cup is down")
	require.Len(t, steps, 1)
	require.Equal(t, tableplay.StepShown, steps[0].Kind)
	require.NotEmpty(t, steps[0].Faces)
}

func TestATableReadHidesAnotherSeatsCup(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.move("alice", session.TableMoveRoll)
	ctx := context.Background()

	reader := actionReader(t, s.sess, s.encs, s.chars)
	seatOf := func(member, seat string) tableplay.HandSeatView {
		in := &session.TablesInput{Session: "sess", Member: member}
		full, err := s.mgr.Tables(ctx, in)
		require.NoError(t, err)
		out, err := reader.Tables(ctx, in)
		require.NoError(t, err)
		require.Equal(t, full, out, "including purses and offers for %s", member)
		require.NotNil(t, out.Tables[0].Hand)
		for _, hs := range out.Tables[0].Hand.Seats {
			if hs.Member == seat {
				return hs
			}
		}
		t.Fatalf("no seat %s", seat)

		return tableplay.HandSeatView{}
	}
	mine := seatOf("alice", "alice")
	require.NotEmpty(t, mine.Rolled, "the roller reads her own faces")
	require.True(t, mine.UnderCup)
	theirs := seatOf("bob", "alice")
	require.True(t, theirs.UnderCup, "another seat reads that a roll is under the cup")
	require.Empty(t, theirs.Rolled, "and not what is under it")
}

func TestARolledStepReachesOnlyTheRoller(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	s.move("alice", session.TableMoveRoll)

	require.Contains(t, handKinds(t, s, "alice", "alice"), tableplay.StepRolled, "precondition: the roller holds her rolled step")
	for _, act := range tableActs(t, s.mgr, "alice") {
		if act.Step.Seat == "alice" && act.Step.Kind == tableplay.StepRolled {
			require.NotEmpty(t, act.Step.Faces, "with its faces")
		}
	}
	other := handKinds(t, s, "bob", "alice")
	require.Contains(t, other, tableplay.StepCupped, "the other seat is told a roll is under the cup")
	require.NotContains(t, other, tableplay.StepRolled, "and never the roll")
}

func TestACupIsNeverSharedWithAFriend(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)

	// Positive first: a step told to the whole table is held by the friend.
	require.Contains(t, handKinds(t, s, "bob", "alice"), tableplay.StepSat, "an untold step reaches the friend")

	s.move("alice", session.TableMoveRoll)
	friend := handKinds(t, s, "bob", "alice")
	require.Contains(t, friend, tableplay.StepCupped, "the friend is told the cup is down")
	require.NotContains(t, friend, tableplay.StepRolled, "the party dial never shows her the roller's faces")
}

func TestAShowBeforeTheBeatIsRefusedInWordsAndOneAfterIsAccepted(t *testing.T) {
	s := newBeatScene(t)
	s.move("alice", session.TableMoveRoll)
	before := asJSON(t, s.sitting())

	_, err := s.rawMove("alice", session.TableMoveShow)
	refusedWith(t, err, session.ErrBeatNotPassed,
		"table move: the beat has not passed: The roll has not been under the cup long enough to show yet.")
	require.Equal(t, before, asJSON(t, s.sitting()), "a refused show changes nothing")

	s.now = s.now.Add(3 * time.Second)
	steps := s.move("alice", session.TableMoveShow)
	require.Len(t, steps, 1)
	require.False(t, steps[0].Slow, "inside twice the beat is not slow")
}

func TestALateShowIsMarkedSlow(t *testing.T) {
	s := newBeatScene(t)
	s.move("alice", session.TableMoveRoll)
	s.now = s.now.Add(7 * time.Second)
	steps := s.move("alice", session.TableMoveShow)
	require.True(t, steps[0].Slow, "after twice the beat is slow")
}

func TestARollOrKeepUnderTheCupIsToldInWords(t *testing.T) {
	s := newBeatScene(t)
	s.move("alice", session.TableMoveRoll)
	before := asJSON(t, s.sitting())
	s.dice.mark()

	_, err := s.rawMove("alice", session.TableMoveKeep, 0)
	refusedWith(t, err, session.ErrNotShown,
		"table move: the roll under the cup is not shown yet: Show the roll under the cup to the table first.")
	_, err = s.rawMove("alice", session.TableMoveRoll)
	refusedWith(t, err, session.ErrNotShown,
		"table move: the roll under the cup is not shown yet: Show the roll under the cup to the table first.")
	require.Empty(t, s.dice.log, "nothing was rolled")
	require.Equal(t, before, asJSON(t, s.sitting()))
}

func TestAShowWithNoRollUnderTheCupIsToldInWords(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)

	_, err := s.rawMove("alice", session.TableMoveShow)
	refusedWith(t, err, session.ErrNoCup,
		"table move: no roll under the cup: You have no roll under the cup to show.")
}

func TestARollOrShowWithNoTimeIsRefused(t *testing.T) {
	const noTime = "table move: that move cannot be made at this table now: The table has no time for this move."
	ctx := context.Background()
	atNothing := func(s *tableScene, kind session.TableMoveKind) error {
		_, err := s.mgr.TableMove(ctx, &session.TableMoveInput{Session: "sess", Member: "alice", Table: messHall, Kind: kind})
		return err
	}
	dealt := func() *tableScene {
		s := newTableScene(t)
		s.script(handScript()...)
		s.move("alice", session.TableMoveSit)
		s.move("bob", session.TableMoveSit)
		s.move("alice", session.TableMoveDeal)

		return s
	}

	// A roll that carries a time goes through; the same roll with none is refused.
	s := dealt()
	before := asJSON(t, s.sitting())
	refusedWith(t, atNothing(s, session.TableMoveRoll), session.ErrBadTableMove, noTime)
	require.Equal(t, before, asJSON(t, s.sitting()), "a roll with no time changes nothing")
	s.move("alice", session.TableMoveRoll)
	require.NotNil(t, s.sitting().Cup, "the stamped roll went under the cup")

	// A show that carries a time goes through; the same show with none is refused.
	cupped := asJSON(t, s.sitting())
	refusedWith(t, atNothing(s, session.TableMoveShow), session.ErrBadTableMove, noTime)
	require.Equal(t, cupped, asJSON(t, s.sitting()), "a show with no time changes nothing")
	s.move("alice", session.TableMoveShow)
	require.Nil(t, s.sitting().Cup, "the stamped show put it before the table")
}

func TestTheBeatReachesTheGameAtLaunch(t *testing.T) {
	require.Zero(t, newTableScene(t).sitting().Settings.Game.RollBeatSeconds, "a site that names no beat has none")
	require.Equal(t, 3, newBeatScene(t).sitting().Settings.Game.RollBeatSeconds)
}

// TestTheMoversOwnViewComesBackFromAMove: the table a move returns is the view
// of the one who moved. Positive first: the roller's own roll output carries
// her faces; then another seat's move, while her roll is under the cup, shows
// her cup and not what is under it.
func TestTheMoversOwnViewComesBackFromAMove(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	s.move("alice", session.TableMoveDeal)
	seatIn := func(view tableplay.View, seat string) tableplay.HandSeatView {
		require.NotNil(t, view.Hand)
		for _, hs := range view.Hand.Seats {
			if hs.Member == seat {
				return hs
			}
		}
		t.Fatalf("no seat %s", seat)

		return tableplay.HandSeatView{}
	}

	rolled, err := s.rawMove("alice", session.TableMoveRoll)
	require.NoError(t, err)
	require.NotEmpty(t, seatIn(rolled.Table, "alice").Rolled, "the roller's own output carries her faces")

	out, err := s.rawMove("bob", session.TableMoveSitOut)
	require.NoError(t, err)
	theirs := seatIn(out.Table, "alice")
	require.True(t, theirs.UnderCup, "another seat's move shows her roll under the cup")
	require.Empty(t, theirs.Rolled, "and not the faces")
}

// A PLAY WITH NO TIME IS REFUSED like a roll or a show (review gap on
// rpg-toolkit#2914): a game's own move stamps the host's clock too. Positive
// first: with a time the refusal, whatever it is, is not about time. (Mutant,
// run: `play` removed from needsATime fails the second assertion.)
func TestAPlayWithNoTimeIsRefused(t *testing.T) {
	const noTime = "table move: that move cannot be made at this table now: The table has no time for this move."
	s := newTableScene(t)
	with := func(at time.Time) error {
		_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
			Session: "sess", Member: "alice", Table: messHall, Kind: session.TableMovePlay, Move: "no-such-move", At: at})

		return err
	}
	require.Error(t, with(s.now), "positive first: with a time it is refused for another reason")
	require.NotContains(t, with(s.now).Error(), noTime)
	refusedWith(t, with(time.Time{}), session.ErrBadTableMove, noTime)
}
