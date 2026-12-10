// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_playon_test.go is Base game S18b (rpg-project#1638; ruling 33 on
// rpg-project#851): a guard's roll waits under his cup, and any seated player
// may send the nudge that plays the table on.

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// playOn is the nudge as the wire's kind names it.
const playOn = session.TableMoveKind("play_on")

// aDealtTable seats alice and bob and has alice deal, so a guard's roll is
// under his cup and the table waits for the nudge.
func aDealtTable(t *testing.T) *tableScene {
	t.Helper()
	s := newTableScene(t)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)

	return s
}

func (s *tableScene) rawMoveOK(member string, kind session.TableMoveKind, picks ...int) *session.TableMoveOutput {
	s.t.Helper()
	out, err := s.rawMove(member, kind, picks...)
	require.NoError(s.t, err)

	return out
}

// guardKept is whether the record holds a guard's kept step.
func guardKept(t *testing.T, s *tableScene) bool {
	t.Helper()
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepKept && step.Seat == "guard-1" {
			return true
		}
	}

	return false
}

func TestAnySeatedMemberCanPlayTheTableOn(t *testing.T) {
	for _, nudger := range []string{"alice", "bob"} {
		t.Run(nudger, func(t *testing.T) {
			s := aDealtTable(t)
			require.False(t, guardKept(t, s), "positive first: the guard's go waits under his cup after the deal")
			offered := false
			for _, move := range s.viewFor(nudger).Offered {
				offered = offered || move.Name == string(playOn)
			}
			require.True(t, offered, "the table offers the nudge to a seated player while a guard waits")

			s.rawMoveOK(nudger, playOn)

			require.True(t, guardKept(t, s), "the nudge plays the guard's go on")
		})
	}
}

func TestASpectatorCannotPlayOn(t *testing.T) {
	s := cheatSite(t, cheatTable)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	before := asJSON(t, s.sitting())

	_, err := s.rawMove("carol", playOn)

	require.ErrorIs(t, err, session.ErrNotAtTable)
	require.Contains(t, err.Error(), "You are not sitting at this table. Sit down first.")
	require.Equal(t, before, asJSON(t, s.sitting()), "a refused nudge changes nothing")
}

// aBeatTable is the small site with a three second beat, alice and bob seated
// and alice's deal made: guard-1's roll is under his cup at the scene's time.
func aBeatTable(t *testing.T) *tableScene {
	t.Helper()
	s, err := launchTableScene(t, 100, beatWins, beatLine)
	require.NoError(t, err)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)

	return s
}

// requireNothingDue sends the nudge and says it answered the table as it was:
// no error, no step, no draw, nothing paid, nothing saved.
func (s *tableScene) requireNothingDue(member, why string) {
	s.t.Helper()
	before, records := s.frozen(), recordLen(s.t, s)
	s.dice.mark()
	out, err := s.rawMove(member, playOn)
	require.NoError(s.t, err, "nothing due is no refusal: %s", why)
	require.Empty(s.t, s.dice.log, "no die is drawn: %s", why)
	require.Equal(s.t, records, recordLen(s.t, s), "no step is told: %s", why)
	s.requireHeld(before, why)
	require.Equal(s.t, s.viewFor(member), out.Table, "the answer is the table as the nudger sees it: %s", why)
}

func TestPlayOnWithNothingDueAnswersTheTableUnchanged(t *testing.T) {
	t.Run("before any hand", func(t *testing.T) {
		s := newTableScene(t)
		s.rawMoveOK("alice", session.TableMoveSit)
		s.rawMoveOK("bob", session.TableMoveSit)
		s.requireNothingDue("alice", "no hand is open")
	})
	t.Run("a player's go", func(t *testing.T) {
		s := aDealtTable(t)
		s.playTheTableOn()
		offered := s.viewFor("alice").Offered
		require.NotContains(t, movesOfOffered(offered), string(playOn), "positive first: no guard waits, so nothing is offered")
		s.requireNothingDue("bob", "it is alice's go")
	})
	t.Run("before the wait has ended", func(t *testing.T) {
		s := aBeatTable(t)
		nudge := offeredPlayOn(t, s, "alice")
		require.True(t, nudge.NotBefore.After(s.now), "positive first: the wait is not over at the time of the deal")
		s.requireNothingDue("bob", "the guard's wait has not ended")
		s.now = nudge.NotBefore
		s.rawMoveOK("bob", playOn)
		require.True(t, guardKept(t, s), "and at the end of the wait the same nudge plays him on")
	})
	t.Run("two in a row", func(t *testing.T) {
		s := aBeatTable(t)
		s.now = offeredPlayOn(t, s, "alice").NotBefore
		s.rawMoveOK("alice", playOn)
		s.rawMoveOK("bob", playOn)
		s.requireNothingDue("alice", "the second nudge of a pair")
	})
}

// movesOfOffered is the names of a list of offered moves.
func movesOfOffered(moves []tableplay.OfferedMove) []string {
	names := make([]string, 0, len(moves))
	for _, move := range moves {
		names = append(names, move.Name)
	}

	return names
}

// offeredPlayOn is the nudge as the table offers it to a member now.
func offeredPlayOn(t *testing.T, s *tableScene, member string) tableplay.OfferedMove {
	t.Helper()
	for _, move := range s.viewFor(member).Offered {
		if move.Name == string(playOn) {
			return move
		}
	}
	require.Fail(t, "the nudge is not offered", member)

	return tableplay.OfferedMove{}
}

// ---- offers: what is offered is accepted, the nudge included ---------------------

// aBeatHall is the cheat site (alice, bob, carol; carol never sits) with a
// three second beat, at the scene's own time.
func aBeatHall(t *testing.T) *tableScene {
	t.Helper()
	s := cheatSite(t, cheatTable, "    tie: split\n", "    tie: split\n    showBeatSeconds: 3\n")
	s.script(handScript()...)

	return s
}

// fork is the scene as it stands, over copies of its stores: a probe made on it
// changes nothing of the scene it came from.
func (s *tableScene) fork() *tableScene {
	s.t.Helper()
	f := *s
	sessions, encs, chars, dice := *s.sess, *s.encs, *s.chars, *s.dice
	sessions.byID, encs.byID, chars.byID = map[string]*session.SessionData{}, map[string]*encounter.EncounterData{}, map[string]*character.Data{}
	chars.asked = map[string]int{}
	for id, data := range s.sess.byID {
		copied, err := copyOf(data)
		require.NoError(s.t, err)
		sessions.byID[id] = copied
	}
	for id, data := range s.encs.byID {
		copied, err := copyOf(data)
		require.NoError(s.t, err)
		encs.byID[id] = copied
	}
	for id, data := range s.chars.byID {
		copied, err := copyOf(data)
		require.NoError(s.t, err)
		chars.byID[id] = copied
	}
	for id, n := range s.chars.asked {
		chars.asked[id] = n
	}
	f.sess, f.encs, f.chars, f.dice = &sessions, &encs, &chars, &dice
	f.manager()

	return &f
}

// aStep is one move of a walk: who, which, and whether the clock first runs on to
// the instant the table offers the nudge for.
type aStep struct {
	who      string
	kind     session.TableMoveKind
	waitedOn bool
}

// theWalk is a hand from the first seat to the second guard's go and alice's
// roll, the nudge sent twice on the way.
var theWalk = []aStep{
	{"alice", session.TableMoveSit, false}, {"bob", session.TableMoveSit, false},
	{"alice", session.TableMoveDeal, false},
	{"bob", playOn, true}, {"alice", playOn, true},
	{"alice", session.TableMoveRoll, false},
}

// reach makes a fresh hall and plays the first n steps of the walk on it.
func reach(t *testing.T, n int) *tableScene {
	t.Helper()
	s := aBeatHall(t)
	for _, step := range theWalk[:n] {
		if step.waitedOn {
			s.now = offeredPlayOn(t, s, step.who).NotBefore
		}
		s.rawMoveOK(step.who, step.kind)
	}
	if n < len(theWalk) && theWalk[n].waitedOn {
		s.now = offeredPlayOn(t, s, theWalk[n].who).NotBefore
	}

	return s
}

// offeredIsAcceptedAfter plays the first n moves of the walk and says, for each
// member, that every bare move the table offers is accepted (from the instant it
// is offered for), and that the nudge it does not offer is no refusal to a seat
// and a refusal to a member who is not seated, changing nothing either way.
// It answers whether the nudge was offered to anyone.
func offeredIsAcceptedAfter(t *testing.T, n int) bool {
	t.Helper()
	bare := []session.TableMoveKind{
		session.TableMoveSit, session.TableMoveLeave, session.TableMoveSitOut,
		session.TableMoveDeal, session.TableMoveRoll, session.TableMoveShow, playOn,
	}
	read := reach(t, n)
	anyNudge := false
	for _, who := range []string{"alice", "bob", "carol"} {
		offered := movesOfOffered(read.viewFor(who).Offered)
		anyNudge = anyNudge || slices.Contains(offered, string(playOn))
		for _, kind := range bare {
			if !slices.Contains(offered, string(kind)) {
				continue
			}
			s := read.fork()
			for _, move := range read.viewFor(who).Offered {
				if move.Name == string(kind) && move.NotBefore.After(s.now) {
					s.now = move.NotBefore // offered for then, accepted from then
				}
			}
			_, err := s.rawMove(who, kind)
			require.NoError(t, err, "after %d moves %s was offered %s, so it is accepted", n, who, kind)
		}
		if !slices.Contains(offered, string(playOn)) {
			s := read.fork()
			before := asJSON(t, s.sitting())
			_, err := s.rawMove(who, playOn)
			if !slices.Contains(s.sitting().Seats, core.EntityID(who)) {
				require.ErrorIs(t, err, session.ErrNotAtTable, "after %d moves %s is not seated", n, who)
			} else {
				require.NoError(t, err, "after %d moves %s's nudge with nothing due", n, who)
			}
			require.Equal(t, before, asJSON(t, s.sitting()), "after %d moves a nudge not offered to %s changes nothing", n, who)
		}
	}

	return anyNudge
}

func TestOfferedIsAcceptedAfterNoMoves(t *testing.T)      { offeredIsAcceptedAfter(t, 0) }
func TestOfferedIsAcceptedAfterTheFirstSit(t *testing.T)  { offeredIsAcceptedAfter(t, 1) }
func TestOfferedIsAcceptedAfterTheSecondSit(t *testing.T) { offeredIsAcceptedAfter(t, 2) }

func TestOfferedIsAcceptedWhileTheFirstGuardWaits(t *testing.T) {
	require.True(t, offeredIsAcceptedAfter(t, 3), "positive first: the nudge is offered to a seat")
}

func TestOfferedIsAcceptedWhileTheSecondGuardWaits(t *testing.T) {
	require.True(t, offeredIsAcceptedAfter(t, 4), "positive first: the nudge is offered to a seat")
}

func TestOfferedIsAcceptedOnAPlayersGo(t *testing.T) {
	require.False(t, offeredIsAcceptedAfter(t, 5), "positive first: no guard waits, the nudge is offered to no one")
}

func TestOfferedIsAcceptedUnderAPlayersCup(t *testing.T) { offeredIsAcceptedAfter(t, 6) }

func TestPlayOnIsOfferedToSeatedPlayersOnlyAsTheTableOffersIt(t *testing.T) {
	s := reach(t, 3)
	cup := s.sitting().Cup
	require.NotNil(t, cup, "positive first: a guard's roll is under his cup")
	want := tableplay.OfferedMove{Name: string(playOn), Sends: string(playOn), NotBefore: cup.RolledAt.Add(3 * time.Second)}

	for _, who := range []string{"alice", "bob"} {
		require.Contains(t, s.viewFor(who).Offered, want, "%s is offered the nudge, not before the end of the wait", who)
		require.Contains(t, s.tables(who).Offers[messHall].Moves, want, "the read answers the same")
	}
	require.NotContains(t, movesOfOffered(s.viewFor("carol").Offered), string(playOn), "a member not seated is not offered it")
	require.NotContains(t, movesOfOffered(s.tables("carol").Offers[messHall].Moves), string(playOn))

	moved := s.rawMoveOK("alice", session.TableMoveSitOut)
	require.Contains(t, moved.Offers.Moves, want, "a move's own answer carries it too, as the table offers it")

	for slices.Contains(movesOfOffered(s.viewFor("bob").Offered), string(playOn)) {
		s.now = offeredPlayOn(t, s, "bob").NotBefore
		s.rawMoveOK("bob", playOn)
	}
	for _, who := range []string{"alice", "bob", "carol"} {
		require.NotContains(t, movesOfOffered(s.viewFor(who).Offered), string(playOn), "nothing is due, so %s is not offered it", who)
	}
}

// ---- the host's clock stamps the cup on every verb that puts a guard down ---------

// nudgeAll plays the table on, the clock running on to each instant the table
// offers the nudge for, until nothing is due.
func (s *tableScene) nudgeAll() {
	s.t.Helper()
	for range 10 {
		var nudger string
		for _, who := range []string{"alice", "bob"} {
			if slices.Contains(movesOfOffered(s.viewFor(who).Offered), string(playOn)) {
				nudger = who
				break
			}
		}
		if nudger == "" {
			return
		}
		if at := offeredPlayOn(s.t, s, nudger).NotBefore; at.After(s.now) {
			s.now = at
		}
		s.rawMoveOK(nudger, playOn)
	}
	s.t.Fatal("the table never stopped waiting")
}

// aPlayerTurn is a player's whole turn on a table with a beat: roll, wait the
// beat, show.
func (s *tableScene) turnToTheKeep(member string) {
	s.t.Helper()
	s.rawMoveOK(member, session.TableMoveRoll)
	s.now = s.now.Add(3 * time.Second)
	s.rawMoveOK(member, session.TableMoveShow)
}

// theSecondHandAt is the second hand dealt, the guards before alice played on,
// at bob's go: the order is guard-2, alice, bob, guard-1.
func theSecondHandAtBobsGo(t *testing.T) *tableScene {
	t.Helper()
	s := aBeatTable(t)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	s.now = s.now.Add(time.Minute)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	s.turnToTheKeep("alice")
	s.rawMoveOK("alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	s.now = s.now.Add(time.Second)

	return s
}

// requireTheCupIsStampedAt says guard-1's roll is under his cup stamped with the
// host's time, that the nudge before the end of the wait changes nothing and
// that at its end it plays him on.
func requireTheCupIsStampedAt(t *testing.T, s *tableScene, stamp time.Time, nudger string) {
	t.Helper()
	require.NotNil(t, s.sitting().Cup, "positive first: guard-1's roll is under his cup")
	require.Equal(t, "guard-1", s.sitting().Cup.Seat)
	require.True(t, stamp.Equal(s.sitting().Cup.RolledAt), "the cup is stamped with the host's own time %v, not %v", stamp, s.sitting().Cup.RolledAt)
	s.requireNothingDue(nudger, "inside the wait")
	s.now = stamp.Add(3 * time.Second)
	s.rawMoveOK(nudger, playOn)
	require.True(t, guardKept(t, s), "at the end of the wait the nudge plays him on")
}

func TestAKeepStampsTheGuardsCupWithTheHostsClock(t *testing.T) {
	s := theSecondHandAtBobsGo(t)
	s.turnToTheKeep("bob")
	stamp := s.now
	s.rawMoveOK("bob", session.TableMoveKeep, 0, 1, 2, 3, 4)
	requireTheCupIsStampedAt(t, s, stamp, "alice")
}

func TestALeaveStampsTheGuardsCupWithTheHostsClock(t *testing.T) {
	s := theSecondHandAtBobsGo(t)
	stamp := s.now
	s.rawMoveOK("bob", session.TableMoveLeave)
	requireTheCupIsStampedAt(t, s, stamp, "alice")
}

func TestADealStampsTheGuardsCupWithTheHostsClock(t *testing.T) {
	s := aBeatTable(t)
	requireTheCupIsStampedAt(t, s, s.now, "bob")
}

func TestATableMoveThatWaitsOnTheClockIsRefusedWithoutOne(t *testing.T) {
	s := aDealtTable(t)
	for _, kind := range []session.TableMoveKind{session.TableMoveDeal, session.TableMoveKeep, session.TableMoveLeave, playOn} {
		before := s.frozen()
		_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
			Session: "sess", Member: "alice", Table: messHall, Kind: kind,
		})
		require.ErrorIs(t, err, session.ErrBadTableMove, "%s with no time", kind)
		require.ErrorContains(t, err, "The table has no time for this move.")
		s.requireHeld(before, "a move with no time")
	}
}

// ---- a watch made during a guard's wait counts against his cheat -----------------

// aTurningGuardWaits is the cheat site with a three second beat and guard-1 a
// turner, alice and bob seated and alice's deal made: his roll [6 3 3 3 3] is
// under his cup, and the dice after it are the faces given, in the order the
// moves ask for them.
func aTurningGuardWaits(t *testing.T, then ...int) *tableScene {
	t.Helper()
	s := machineSite(t, cheatGame, "    tie: split\n    showBeatSeconds: 3\n    #cheat palm\n",
		cheatStake, ownTable,
		"games:\n  ladys-favor:", turnerRoutine+"games:\n  ladys-favor:",
		guard1Own, guard1Own+"        behaviors: [ { id: turner, use: turner } ]\n")
	s.script(append([]int{6, 3, 3, 3, 3}, then...)...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)

	return s
}

// comparedStep is the one compare of a guard's cheat in the record.
func comparedStep(t *testing.T, s *tableScene) tableplay.Step {
	t.Helper()
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepCompared {
			return step
		}
	}
	require.Fail(t, "no cheat was compared")

	return tableplay.Step{}
}

func TestAWatchDuringAGuardsWaitCountsAgainstHisCheatThroughTheSession(t *testing.T) {
	// the dice after his roll: bob's watch (a d20), the pick, the cheat roll (a d20).
	s := aTurningGuardWaits(t, 18, 1, 10)
	s.rawMoveOK("bob", session.TableMoveWatch)
	s.now = offeredPlayOn(t, s, "alice").NotBefore
	s.rawMoveOK("alice", playOn)

	compared := comparedStep(t, s)
	var bob tableplay.SeatScore
	for _, score := range compared.Scores {
		if score.Member == "bob" {
			bob = score
		}
	}
	require.Equal(t, "watch", bob.Source, "bob is compared by the watch he made while the guard's roll waited")
	require.Contains(t, compared.Beaten, "bob")
	spotted, ok := actOf(t, s, "bob", tableplay.StepSpotted)
	require.True(t, ok, "and he is told he spotted it")
	require.Equal(t, "guard-1", spotted.Step.Seat)
	require.NotContains(t, kindsOf(t, s, "alice"), tableplay.StepSpotted)
}

func TestAWatchAfterTheNudgeIsComparedByPassiveThroughTheSession(t *testing.T) {
	// the dice after his roll: the pick, the cheat roll (a d20); bob watches after.
	s := aTurningGuardWaits(t, 1, 10)
	s.now = offeredPlayOn(t, s, "alice").NotBefore
	s.rawMoveOK("alice", playOn)

	compared := comparedStep(t, s)
	var bob tableplay.SeatScore
	for _, score := range compared.Scores {
		if score.Member == "bob" {
			bob = score
		}
	}
	require.Equal(t, "passive", bob.Source, "a seat that did not watch is compared by passive")
	require.NotContains(t, compared.Beaten, "bob", "positive first: the same cheat that the watch beat, passive does not")
	_, ok := actOf(t, s, "bob", tableplay.StepSpotted)
	require.False(t, ok)
	s.script(18)
	s.rawMoveOK("bob", session.TableMoveWatch)
	_, ok = actOf(t, s, "bob", tableplay.StepSpotted)
	require.False(t, ok, "a watch after the compare spots nothing already made")
}

// ---- the table cannot get stuck waiting for a nudge nobody can send --------------

// requireTheHandSettled says no hand is open and no cup is down, and that the
// guards played through: the record holds guard-1's keep and the hand's result.
func requireTheHandSettled(t *testing.T, s *tableScene, why string) {
	t.Helper()
	view := mustView(t, s.sitting())
	require.Nil(t, view.Hand, "no hand is left open: %s", why)
	require.Nil(t, s.sitting().Cup, "no cup is down: %s", why)
	require.True(t, guardKept(t, s), "the guards played through: %s", why)
	require.NotEmpty(t, s.sitting().Results, "the hand has its result: %s", why)
}

// aHallWithTwoPlayersAndAWaitingGuard is alice and bob seated at the beat hall,
// carol not, alice's deal made, guard-1's roll under his cup.
func aHallWithTwoPlayersAndAWaitingGuard(t *testing.T) *tableScene {
	t.Helper()
	s := aBeatHall(t)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.NotNil(t, s.sitting().Cup, "positive first: a guard waits under his cup")
	require.False(t, guardKept(t, s))

	return s
}

func TestTheLastPlayerWhoLeavesDuringAWaitSettlesTheHand(t *testing.T) {
	s := aHallWithTwoPlayersAndAWaitingGuard(t)
	s.rawMoveOK("alice", session.TableMoveLeave)
	require.NotNil(t, s.sitting().Cup, "positive first: one player is still seated, so the wait stands")
	require.False(t, guardKept(t, s))

	s.rawMoveOK("bob", session.TableMoveLeave)
	requireTheHandSettled(t, s, "the last player left")
}

func TestTheLastPlayerWhoExitsTheRunDuringAWaitSettlesTheHand(t *testing.T) {
	s := aHallWithTwoPlayersAndAWaitingGuard(t)
	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.NotNil(t, s.sitting().Cup, "positive first: bob is still seated, so the wait stands")
	require.False(t, guardKept(t, s))

	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "bob"})
	require.NoError(t, err)
	requireTheHandSettled(t, s, "the last player exited the run")
}

func TestAPlayerWhoSitsOutButStaysSeatedCanStillNudge(t *testing.T) {
	s := aBeatHall(t)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.rawMoveOK(who, session.TableMoveSit)
	}
	s.rawMoveOK("carol", session.TableMoveSitOut)
	s.rawMoveOK("alice", session.TableMoveDeal)
	hand := mustView(t, s.sitting()).Hand
	require.True(t, slices.ContainsFunc(hand.Seats, func(seat tableplay.HandSeatView) bool { return seat.Member == "alice" }),
		"positive first: alice is in the hand")
	require.False(t, slices.ContainsFunc(hand.Seats, func(seat tableplay.HandSeatView) bool { return seat.Member == "carol" }),
		"carol is not")
	require.Contains(t, movesOfOffered(s.viewFor("carol").Offered), string(playOn), "she is offered the nudge")

	s.now = offeredPlayOn(t, s, "carol").NotBefore
	s.rawMoveOK("carol", playOn)
	require.True(t, guardKept(t, s), "and her nudge plays the guard on")
}

// ---- a fight calls the hand off, a guard's held go and cup with it ---------------

// theCalledOffActs is every act that tells the call-off, to every seat, and
// the record's own row of it read the way a host reads it.
func theCalledOffActs(t *testing.T, s *tableScene) []session.TableStepAct {
	t.Helper()
	var out []session.TableStepAct
	for _, acts := range calledOffActs(t, s) {
		out = append(out, acts...)
	}
	events, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	for _, event := range events.Events {
		if event.Beat != "table_step" {
			continue
		}
		act, err := session.TableStepOfRecord(event.Fields)
		require.NoError(t, err)
		if act.Step.Kind == tableplay.StepCalledOff {
			out = append(out, act)
		}
	}

	return out
}

func TestTheCalledOffActReadsAsTheWorldsDoing(t *testing.T) {
	s := mixedFactionSite(t)
	for _, who := range []string{"alice", "bob"} {
		s.rawMoveOK(who, session.TableMoveSit)
	}
	s.rawMoveOK("alice", session.TableMoveDeal)
	var dealt *session.TableStepAct
	for _, act := range tableActs(t, s.mgr, "carol") {
		if act.Step.Kind == tableplay.StepDealt {
			dealt = &act
		}
	}
	require.NotNil(t, dealt, "positive first: the deal is told")
	require.Equal(t, session.PartyMember, dealt.By.Kind, "and a player's move is a member's act")
	s.strikeBy("carol", "guard-1")

	acts := theCalledOffActs(t, s)
	require.GreaterOrEqual(t, len(acts), 4, "three seats' acts and the record's row")
	for _, act := range acts {
		require.Equal(t, session.Party{Kind: session.PartyWorld}, act.By, "the world called it off, no seat and no fighter")
		require.Empty(t, act.Step.Seat, "the step names no seat")
	}
}

func TestAFightCallsOffAHandWhileAGuardsGoIsHeldUnderHisCup(t *testing.T) {
	s := newGamblerlessSite(t)
	for _, who := range []string{"alice", "bob"} {
		s.rawMoveOK(who, session.TableMoveSit)
	}
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.NotNil(t, s.sitting().Cup, "positive first: guard-1's roll is under his cup and his go is held")
	require.False(t, guardKept(t, s))
	before, want, total := s.holdings(), s.expectCalledOff(), s.tableCoins()
	seats := seatMembers(t, s.sitting())
	require.Equal(t, 1000-20, before["alice"], "positive first: every seat paid")
	require.Equal(t, 300-20, before["guard-1"])
	require.Equal(t, 300-20, before["guard-2"])
	faces := recordedFaces(t, s)
	require.NotEmpty(t, faces, "positive first: the record holds the roll told to him, so the later check can tell")

	s.strikeBy("carol", "guard-1")

	s.requireCalledOff(before, want, seats)
	require.Nil(t, s.sitting().Cup, "his cup is cleared")
	require.Nil(t, mustView(t, s.sitting()).Hand, "and nothing is left of his held go")
	require.Equal(t, 1000, s.coins("alice"), "every seat that paid has its stake back")
	require.Equal(t, 1000, s.coins("bob"))
	require.Equal(t, 300, s.purse("guard-1"))
	require.Equal(t, 300, s.purse("guard-2"))
	require.Equal(t, total, s.tableCoins(), "coin is conserved")
	require.Equal(t, faces, recordedFaces(t, s), "no face of his roll was shown in any step, act, event or record entry")
	for _, step := range recordSteps(t, s) {
		require.False(t, step.Seat == "guard-1" && (step.Kind == tableplay.StepShown || step.Kind == tableplay.StepKept),
			"he showed and kept nothing: %s", step.Kind)
	}
	for _, who := range []string{"alice", "bob", "carol"} {
		for _, act := range tableActs(t, s.mgr, who) {
			if act.Step.Kind == tableplay.StepShown || act.Step.Kind == tableplay.StepKept {
				require.NotEqual(t, "guard-1", act.Step.Seat, "%s is shown nothing of his roll", who)
			}
		}
	}

	s.endTheFight()
	s.script(handScript()...)
	s.rawMoveOK("bob", session.TableMoveDeal)
	require.NotNil(t, mustView(t, s.sitting()).Hand, "after the fight the next deal works")
	s.nudgeAll()
	kept := false
	for _, step := range recordSteps(t, s) {
		kept = kept || (step.Kind == tableplay.StepKept && step.Seat == "guard-2")
	}
	require.True(t, kept, "and the guard who goes first plays on in it (the button moved)")
}

// recordedFaces is every face the record's steps carry for a guard's roll, in
// the order the record holds them: steps that show or keep it, and the roll
// told to him.
func recordedFaces(t *testing.T, s *tableScene) [][]int {
	t.Helper()
	var out [][]int
	for _, step := range recordSteps(t, s) {
		if step.Seat == "guard-1" && len(step.Faces) > 0 {
			out = append(out, step.Faces)
		}
	}

	return out
}

// ---- a sitting dealt by an older build is refused by name -----------------------

// aSittingFromV0275 is a real sitting saved by rulebooks/dnd5e/session
// v0.275.5, mid-hand, alice's roll under her cup: the table before a guard's
// roll waited, whose game holds no `rolls` score.
func aSittingFromV0275(t *testing.T) tableplay.SittingData {
	t.Helper()
	raw, err := os.ReadFile("testdata/table_sitting_v0.275.5.json")
	require.NoError(t, err)
	require.NotContains(t, string(raw), `"rolls"`, "precondition: the fixture is the old shape")
	var sitting tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &sitting))

	return sitting
}

func TestASittingDealtByAnOlderBuildIsRefusedByNameAndNeverMigrated(t *testing.T) {
	const words = "This table was saved before the table changed; start a new run to play at it."
	s := newTableScene(t)
	_, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "positive first: the table of a fresh run answers")
	s.rawMoveOK("alice", session.TableMoveSit)
	s.script(handScript()...)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Contains(t, s.sitting().Play.Game.PerPlayer, "rolls", "positive first: a sitting dealt now holds the score the old one lacks")
	s.rawMoveOK("alice", session.TableMoveLeave)

	s.sess.byID["sess"].Tables[0] = aSittingFromV0275(t)
	stored := asJSON(t, s.sess.byID["sess"].Tables)
	saves := s.sess.saves
	for _, kind := range []session.TableMoveKind{
		session.TableMoveSit, session.TableMoveDeal, session.TableMoveRoll, session.TableMoveKeep, session.TableMoveLeave, playOn,
	} {
		_, err = s.rawMove("alice", kind)
		refusedWith(t, err, session.ErrTableFromBeforeTheChange, "table move: table saved before the table changed: "+words)
	}
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "the read names the old table and does not refuse the member's whole list")
	require.Len(t, read.Refused, 1)
	require.Equal(t, words, read.Refused[0].Words)
	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "it is not migrated and not reset")
	require.Equal(t, saves, s.sess.saves, "and nothing was saved")

	// THE REST OF THE RUN WORKS: a seat of the old table leaves the run past it.
	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "still the old table, untouched")
}

// ---- a failed nudge changes nothing -----------------------------------------------

func TestAFailedNudgeChangesNothing(t *testing.T) {
	// the dice after his roll: the pick (the 6th draw), then his cheat roll (the 7th).
	for name, failAt := range map[string]int{"the pick": 6, "the cheat roll the checker makes": 7} {
		t.Run(name, func(t *testing.T) {
			s := aTurningGuardWaits(t, 1, 10)
			before, records := s.frozen(), recordLen(t, s)
			s.now = offeredPlayOn(t, s, "alice").NotBefore
			s.dice.mark()
			s.dice.count, s.dice.failAt = 5, failAt // his five dice were drawn at the deal

			_, err := s.rawMove("alice", playOn)
			require.ErrorContains(t, err, "the dice failed")
			s.requireHeld(before, "the nudge failed after "+name)
			require.Equal(t, records, recordLen(t, s), "nothing was recorded")
			require.False(t, guardKept(t, s), "and his go is still held under his cup")

			// positive first, after the fact: the same nudge with the dice working.
			s.dice.failAt = 0
			s.script(1, 10)
			s.rawMoveOK("alice", playOn)
			require.True(t, guardKept(t, s), "plays him on")
		})
	}
}
