// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_watch_next_test.go is S18h (rpg-project#1640, the session's half): Watch
// pressed between hands marks the seat to watch the next hand, once.

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// aHandPlayedOut seats alice and bob (and carol, not seated, is a bystander on
// the run), plays one whole hand, and leaves the table between hands.
func aHandPlayedOut(t *testing.T) *tableScene {
	t.Helper()
	s := cheatSite(t, cheatTable)
	s.script(handScript()...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	require.Nil(t, mustView(t, s.sitting()).Hand, "positive first: the hand is over, nothing is open")

	return s
}

func offersWatch(moves []tableplay.OfferedMove) bool {
	return slices.Contains(movesOfOffered(moves), "watch")
}

func TestWatchBetweenHandsIsAcceptedAndMarksTheSeat(t *testing.T) {
	s := aHandPlayedOut(t)
	require.True(t, offersWatch(s.viewFor("bob").Offered), "positive first: between hands, watch is offered to a seated player")
	require.True(t, offersWatch(s.viewFor("alice").Offered))

	marked := s.rawMoveOK("bob", session.TableMoveWatch)
	require.True(t, marked.Table.WatchingNext, "bob's own answer says he is marked")
	require.False(t, offersWatch(marked.Offers.Moves), "and no longer offers him watch")

	// the other seat is as she was: widening test, the marker's answer differs first.
	require.NotEqual(t, s.viewFor("alice"), marked.Table, "the marker's own answer differs from another seat's")
	alice := s.viewFor("alice")
	require.False(t, alice.WatchingNext, "alice is not marked")
	require.True(t, offersWatch(alice.Offered), "and is still offered watch")
	read := s.tables("alice")
	require.False(t, read.Tables[0].WatchingNext)
	require.True(t, offersWatch(read.Offers[messHall].Moves))

	before := s.frozen()
	_, err := s.rawMove("bob", session.TableMoveWatch)
	require.ErrorIs(t, err, session.ErrAlreadyWatching, "once marked, the mark is once")
	s.requireHeld(before, "a second mark")
}

// REWRITTEN ON PURPOSE (rpg-project#1668): a seated player may now mark a watch
// before the first hand (the newcomer's Watch). The refusals that remain are
// for someone NOT seated and for a second mark, each by its reason.
func TestASeatedPlayerMayMarkAWatchBeforeTheFirstHandAndOnlyOnce(t *testing.T) {
	s := newTableScene(t)
	s.rawMoveOK("alice", session.TableMoveSit)
	require.False(t, offersWatch(s.viewFor("bob").Offered), "positive first: bob, not seated, is not offered watch")
	before := s.frozen()
	_, err := s.rawMove("bob", session.TableMoveWatch)
	require.ErrorIs(t, err, session.ErrNotAtTable, "not seated: refused by that reason")
	s.requireHeld(before, "a watch by someone not seated")

	s.rawMoveOK("bob", session.TableMoveSit)
	require.Nil(t, mustView(t, s.sitting()).Hand, "positive first: no hand has been dealt")
	require.True(t, offersWatch(s.viewFor("bob").Offered), "a seated player is offered watch before any hand")
	marked := s.rawMoveOK("bob", session.TableMoveWatch)
	require.True(t, marked.Table.WatchingNext)

	before = s.frozen()
	_, err = s.rawMove("bob", session.TableMoveWatch)
	require.ErrorIs(t, err, session.ErrAlreadyWatching, "a second mark, by its reason")
	s.requireHeld(before, "a second mark")
}

func TestTheWatchNextStepReachesOnlyTheMarker(t *testing.T) {
	s := aHandPlayedOut(t)
	acts, record := &actCapture{}, &recordCapture{}
	s.captureStreams(acts, record)
	before := len(recordAll(t, s))
	s.rawMoveOK("bob", session.TableMoveWatch)

	own, ok := actOf(t, s, "bob", tableplay.StepWatchNext)
	require.True(t, ok, "positive first: the marker is told")
	require.Equal(t, "bob", own.Step.Seat)
	for _, who := range []string{"alice", "carol"} {
		require.NotContains(t, kindsOf(t, s, who), tableplay.StepWatchNext, "%s is not told by read", who)
		for _, act := range acts.of(who) {
			raw := asJSON(t, act)
			require.NotContains(t, raw, "watch_next", "%s is not told live", who)
		}
	}
	var found bool
	for _, act := range acts.of("bob") {
		if body, isStep := act.Body.(session.TableStepAct); isStep && body.Step.Kind == tableplay.StepWatchNext {
			found = true
		}
	}
	require.True(t, found, "and told live")

	// the record row names the marker alone, and carries no mark to anyone else.
	var rows int
	for _, ev := range recordAll(t, s)[before:] {
		require.Equal(t, []string{"bob"}, ev.Audience)
		rows++
	}
	require.Equal(t, 1, rows, "the mark wrote one row")
	require.Equal(t, 1, len(record.events))

	// no other seat's view or read shows a sign of it.
	for _, who := range []string{"alice", "carol"} {
		require.NotContains(t, asJSON(t, s.tables(who)), "watching_next", "%s's table read", who)
	}
}

// recordAll is every record event, whoever it was told to.
func recordAll(t *testing.T, s *tableScene) []session.RecordEvent {
	t.Helper()
	out, err := s.mgr.Record(context.Background(), &session.RecordReadInput{Session: "sess"})
	require.NoError(t, err)

	return out.Events
}

// reloaded saves the run as bytes and builds a new host over fresh stores read
// back from them: a restart and a reload between hands.
func (s *tableScene) reloaded() {
	s.t.Helper()
	raw, err := json.Marshal(s.sess.byID)
	require.NoError(s.t, err)
	fresh := newFakeSessions()
	require.NoError(s.t, json.Unmarshal(raw, &fresh.byID))
	s.sess = fresh
	raw, err = json.Marshal(s.encs.byID)
	require.NoError(s.t, err)
	encs := newFakeEncounters()
	require.NoError(s.t, json.Unmarshal(raw, &encs.byID))
	s.encs = encs
	s.manager()
}

// aSecondHandWithAPalmingGuard plays one whole hand, optionally marks bob, saves
// and reloads the run between hands, and deals the second: guard-2, a turner,
// goes first, and palms a 6 to a 3 after bob's watch is rolled. The dice after
// the first hand: bob's watch d20 (18), guard-2's five, his pick, his cheat roll
// (a d20, 10: a total of 12, which bob's 19 beats and a passive 11 does not).
func aSecondHandWithAPalmingGuard(t *testing.T, mark, reload bool) *tableScene {
	t.Helper()
	s := machineSite(t, cheatGame, cheatGames, cheatStake, ownTable,
		"games:\n  ladys-favor:", turnerRoutine+"games:\n  ladys-favor:",
		guard2Own, guard2Own+"        behaviors: [ { id: turner, use: turner } ]\n")
	first := []int{1, 1, 1, 1, 1, 6, 3, 3, 3, 3, 1, 20, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	rest := []int{6, 3, 3, 3, 3, 1, 10}
	if mark {
		rest = append([]int{18}, rest...) // bob's watch, rolled before anyone's go
	}
	s.script(append(first, rest...)...)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	require.Nil(t, mustView(t, s.sitting()).Hand, "positive first: the first hand is over")
	if mark {
		s.rawMoveOK("bob", session.TableMoveWatch)
	}
	if reload {
		s.reloaded()
		require.Equal(t, mark, s.viewFor("bob").WatchingNext, "the mark survives a save and a reload between hands")
	}
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()

	return s
}

func TestAMarkedWatchIsRolledAtTheNextDealAndCountsAgainstAGuardsPalm(t *testing.T) {
	s := aSecondHandWithAPalmingGuard(t, true, true)
	compared := lastComparedStep(t, s)
	var bob tableplay.SeatScore
	for _, score := range compared.Scores {
		if score.Member == "bob" {
			bob = score
		}
	}
	require.Equal(t, "watch", bob.Source, "bob is compared by the watch rolled at the deal")
	require.Contains(t, compared.Beaten, "bob")
	_, ok := actOf(t, s, "bob", tableplay.StepSpotted)
	require.True(t, ok, "and told he spotted it")
	_, ok = actOf(t, s, "alice", tableplay.StepSpotted)
	require.False(t, ok, "alice is not")
	require.False(t, s.viewFor("bob").WatchingNext, "the mark was spent: it is once")
}

func TestWithNoMarkTheSameDealComparesByPassive(t *testing.T) {
	s := aSecondHandWithAPalmingGuard(t, false, true)
	compared := lastComparedStep(t, s)
	for _, score := range compared.Scores {
		if score.Member == "bob" {
			require.Equal(t, "passive", score.Source, "positive first: an unmarked seat is compared by passive")
		}
	}
	require.NotContains(t, compared.Beaten, "bob")
}

// lastComparedStep is the last cheat compared in the record: the second hand's.
func lastComparedStep(t *testing.T, s *tableScene) tableplay.Step {
	t.Helper()
	var last *tableplay.Step
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepCompared {
			last = &step
		}
	}
	require.NotNil(t, last, "positive first: a cheat was compared")

	return *last
}

// ---- the mark is given back, and is lost ---------------------------------------------

// threeAtTheTableAfterAHand seats alice, bob and carol, plays one whole hand and
// leaves the table between hands.
func threeAtTheTableAfterAHand(t *testing.T) *tableScene {
	t.Helper()
	s := cheatSite(t, cheatTable)
	s.script(handScript()...)
	for _, who := range []string{"alice", "bob", "carol"} {
		s.rawMoveOK(who, session.TableMoveSit)
	}
	s.rawMoveOK("alice", session.TableMoveDeal)
	s.nudgeAll()
	for _, who := range []string{"alice", "bob", "carol"} {
		s.turnToTheKeep(who)
		s.rawMoveOK(who, session.TableMoveKeep, 0, 1, 2, 3, 4)
	}
	require.Nil(t, mustView(t, s.sitting()).Hand, "positive first: the hand is over")

	return s
}

func watchedStepsOf(t *testing.T, s *tableScene, member string) int {
	t.Helper()
	n := 0
	for _, step := range recordSteps(t, s) {
		if step.Kind == tableplay.StepWatched && step.Seat == member {
			n++
		}
	}

	return n
}

func TestAFightCallingTheHandOffAfterAMarkedDealGivesTheMarkBack(t *testing.T) {
	s := threeAtTheTableAfterAHand(t)
	s.rawMoveOK("bob", session.TableMoveWatch)
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Equal(t, 1, watchedStepsOf(t, s, "bob"), "positive first: the marked deal rolled bob's watch")
	require.False(t, s.viewFor("bob").WatchingNext, "and spent the mark")

	s.strikeBy("carol", "guard-1")
	require.Nil(t, mustView(t, s.sitting()).Hand, "the fight called the hand off")
	require.True(t, s.viewFor("bob").WatchingNext, "and bob has his mark back, with his stake")
	require.False(t, s.viewFor("alice").WatchingNext, "alice had none to give back")

	s.endTheFight()
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Equal(t, 2, watchedStepsOf(t, s, "bob"), "the next deal rolls his watch again")
	require.False(t, s.viewFor("bob").WatchingNext)
}

func TestAPlayerWhoLeavesTheTableLosesHisMark(t *testing.T) {
	s := threeAtTheTableAfterAHand(t)
	s.rawMoveOK("bob", session.TableMoveWatch)
	require.True(t, s.viewFor("bob").WatchingNext, "positive first: he is marked")
	s.rawMoveOK("bob", session.TableMoveLeave)
	s.rawMoveOK("bob", session.TableMoveSit)
	require.False(t, s.viewFor("bob").WatchingNext, "sitting again he is not marked")
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Zero(t, watchedStepsOf(t, s, "bob"), "and the deal rolls nothing for him")
}

func TestAMarkedPlayerWhoLeavesMidHandThenTheHandIsCalledOffIsNotMarked(t *testing.T) {
	s := threeAtTheTableAfterAHand(t)
	s.rawMoveOK("bob", session.TableMoveWatch)
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Equal(t, 1, watchedStepsOf(t, s, "bob"), "positive first: the deal rolled his watch")
	s.rawMoveOK("bob", session.TableMoveLeave)
	require.NotNil(t, mustView(t, s.sitting()).Hand, "the hand goes on without him")

	s.strikeBy("carol", "guard-1")
	require.Nil(t, mustView(t, s.sitting()).Hand, "the fight called it off")
	s.endTheFight()
	s.rawMoveOK("bob", session.TableMoveSit)
	require.False(t, s.viewFor("bob").WatchingNext, "sitting again he is not marked: leaving lost it, and the call-off gave nothing back")
	s.now = s.now.Add(time.Minute)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Equal(t, 1, watchedStepsOf(t, s, "bob"), "so the next deal rolls nothing more for him")
}

// ---- a sitting dealt before the table kept the mark is refused by name -----------

// aSittingFromV0275_7 is a real sitting saved by rulebooks/dnd5e/session
// v0.275.7, between hands: its game holds the `rolls` score and no `watch-next`.
func aSittingFromV0275_7(t *testing.T) tableplay.SittingData {
	t.Helper()
	raw, err := os.ReadFile("testdata/table_sitting_v0.275.7.json")
	require.NoError(t, err)
	require.Contains(t, string(raw), `"rolls"`, "precondition: the fixture is not as old as the one before rolls")
	require.NotContains(t, string(raw), `"watch-next"`, "precondition: the fixture is the old shape")
	var sitting tableplay.SittingData
	require.NoError(t, json.Unmarshal(raw, &sitting))

	return sitting
}

func TestASittingDealtBeforeTheMarkWasKeptIsRefusedByNameAndNeverMigrated(t *testing.T) {
	const words = "This table was saved before the table changed; start a new run to play at it."
	s := newTableScene(t)
	s.rawMoveOK("alice", session.TableMoveSit)
	s.script(handScript()...)
	s.rawMoveOK("bob", session.TableMoveSit)
	s.rawMoveOK("alice", session.TableMoveDeal)
	require.Contains(t, s.sitting().Play.Game.PerPlayer, "watch-next", "positive first: a sitting dealt now holds the score the old one lacks")
	s.rawMoveOK("alice", session.TableMoveLeave)

	s.sess.byID["sess"].Tables[0] = aSittingFromV0275_7(t)
	stored := asJSON(t, s.sess.byID["sess"].Tables)
	saves := s.sess.saves
	for _, kind := range []session.TableMoveKind{
		session.TableMoveSit, session.TableMoveDeal, session.TableMoveWatch, session.TableMoveLeave, playOn,
	} {
		_, err := s.rawMove("alice", kind)
		refusedWith(t, err, session.ErrTableFromBeforeTheChange, "table move: table saved before the table changed: "+words)
	}
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: "alice"})
	require.NoError(t, err, "the read names the old table and does not refuse the member's whole list")
	require.Len(t, read.Refused, 1)
	require.Equal(t, words, read.Refused[0].Words)
	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "it is not migrated and not reset")
	require.Equal(t, saves, s.sess.saves, "and nothing was saved")

	_, err = s.mgr.Exit(context.Background(), &session.ExitInput{Session: "sess", Member: "alice", At: s.now})
	require.NoError(t, err, "the rest of the run works")
	require.Equal(t, stored, asJSON(t, s.sess.byID["sess"].Tables), "still the old table, untouched")
}
