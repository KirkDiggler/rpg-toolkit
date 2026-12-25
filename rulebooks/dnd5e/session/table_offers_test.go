// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_offers_test.go is rpg-project#1631 (S8b): a viewer's own moves ride on
// the two per-viewer answers (a table move's, and the tables read), built for
// that viewer from the table's per-viewer view, and on nothing else. An answer
// says "you may make no move" (present, empty) apart from "not built" (nil).

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// movesOf is the names of a list of offered moves.
func movesOf(offers *session.TableOffers) []string {
	names := make([]string, 0, len(offers.Moves))
	for _, move := range offers.Moves {
		names = append(names, move.Name)
	}

	return names
}

func (s *tableScene) tables(member string) *session.TablesOutput {
	s.t.Helper()
	out, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: member})
	require.NoError(s.t, err)

	return out
}

func TestTheMoveAnswerCarriesTheMoversOffers(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)

	// POSITIVE FIRST: a seated player is offered moves, and the answer is the
	// view's own list.
	sat, err := s.rawMove("alice", session.TableMoveSit)
	require.NoError(t, err)
	require.NotNil(t, sat.Offers, "built")
	require.Equal(t, []string{"watch", "deal", "sit_out", "leave"}, movesOf(sat.Offers), "a seated player outside a hand may mark a watch (rewritten: the newcomer's Watch, rpg-project#1668)")
	require.Equal(t, sat.Table.Offered, sat.Offers.Moves, "one list: the view's own")

	// Bob has not sat: the same table offers him a seat and nothing of alice's.
	require.Equal(t, []string{"sit"}, movesOf(s.tables("bob").Offers[messHall]))
	bobSat, err := s.rawMove("bob", session.TableMoveSit)
	require.NoError(t, err)
	require.Equal(t, []string{"watch", "deal", "sit_out", "leave"}, movesOf(bobSat.Offers))

	_, err = s.rawMove("alice", session.TableMoveDeal)
	require.NoError(t, err)
	s.playTheTableOn()
	dealt := s.lastNudge
	require.Contains(t, movesOf(dealt.Offers), "roll", "alice holds the turn: the game's own list leads")
	bobAfter := s.tables("bob").Offers[messHall]
	require.NotContains(t, movesOf(bobAfter), "roll", "bob does not hold the turn, and is not offered alice's roll")
	require.Equal(t, s.tables("bob").Tables[0].Offered, bobAfter.Moves)
}

func TestAViewerWhoMayMakeNoMoveIsToldSoApartFromNotBuilt(t *testing.T) {
	s := newTableScene(t)
	s.move("alice", session.TableMoveSit)
	s.move("bob", session.TableMoveSit)
	closed := s.sess.byID["sess"].Tables[0]
	closed.Closed = true
	s.sess.byID["sess"].Tables[0] = closed

	// A closed table offers an unseated member nothing.
	_, err := s.rawMove("bob", session.TableMoveLeave)
	require.NoError(t, err)
	read := s.tables("bob")
	require.Nil(t, read.Tables[0].Offered, "a view's own list cannot tell none from not built: it is nil in both")
	require.NotNil(t, read.Offers[messHall], "the answer says it BUILT the list")
	require.Empty(t, read.Offers[messHall].Moves, "and that the viewer may make no move")

	// POSITIVE FIRST for the same table, the same moment: the one still seated
	// has moves, so the empty answer above is about the viewer.
	require.NotEmpty(t, s.tables("alice").Offers[messHall].Moves)

	// A move's own answer says it the same way: alice leaves the closed table.
	left, err := s.rawMove("alice", session.TableMoveLeave)
	require.NoError(t, err)
	require.Nil(t, left.Table.Offered)
	require.NotNil(t, left.Offers)
	require.Empty(t, left.Offers.Moves)

	// A host that was handed nothing sees nil: not built, never "no move".
	require.Nil(t, (&session.TableMoveOutput{}).Offers)
	require.Nil(t, (&session.TablesOutput{}).Offers[messHall])
}

// TestEachViewersOffersAreTheirOwnAtEveryTable is the widening test: every
// member reads every table they see, and each answer's offers equal that
// viewer's own list and differ from the other viewer's wherever the two are in
// different places at the table.
func TestEachViewersOffersAreTheirOwnAtEveryTable(t *testing.T) {
	s := newTableScene(t)
	s.script(handScript()...)
	s.move("alice", session.TableMoveSit)

	members := []string{"alice", "bob"}
	reads := map[string]*session.TablesOutput{}
	for _, who := range members {
		reads[who] = s.tables(who)
		require.NotEmpty(t, reads[who].Tables, "positive first: %s sees a table", who)
		require.Len(t, reads[who].Offers, len(reads[who].Tables), "a key for every table listed")
		for _, view := range reads[who].Tables {
			offers, ok := reads[who].Offers[view.ID]
			require.True(t, ok, "%s: table %s", who, view.ID)
			own, err := tableplay.ViewFor(s.sitting(), who, session.ReadHostForTest())
			require.NoError(t, err)
			if view.ID == own.ID {
				require.Equal(t, own.Offered, offers.Moves, "%s's own list at %s", who, view.ID)
			}
			require.Equal(t, view.Offered, offers.Moves, "the answer's list is the viewer's view's list")
		}
	}
	require.NotEqual(t, movesOf(reads["alice"].Offers[messHall]), movesOf(reads["bob"].Offers[messHall]),
		"alice (seated) and bob (not) are not offered the same moves")
	require.Equal(t, []string{"sit"}, movesOf(reads["bob"].Offers[messHall]), "nothing of the seated player's")
}

// recordCapture keeps every beat the record stream is handed.
type recordCapture struct {
	mu     sync.Mutex
	events []session.RecordEvent
}

func (c *recordCapture) PublishRecord(_ context.Context, events []session.RecordEvent) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.events = append(c.events, events...)

	return nil
}

func TestNoStepCarriesOffers(t *testing.T) {
	s := newTableScene(t)
	acts, record := &actCapture{}, &recordCapture{}
	s.captureStreams(acts, record)
	s.script(handScript()...)

	for _, step := range []struct {
		who   string
		kind  session.TableMoveKind
		picks []int
	}{
		{"alice", session.TableMoveSit, nil}, {"bob", session.TableMoveSit, nil},
		{"alice", session.TableMoveDeal, nil}, {"alice", session.TableMovePlayOn, nil}, {"alice", session.TableMovePlayOn, nil},
		{"alice", session.TableMoveRoll, nil}, {"alice", session.TableMoveShow, nil},
		{"alice", session.TableMoveKeep, []int{0, 1, 2, 3, 4}},
		{"bob", session.TableMoveRoll, nil}, {"bob", session.TableMoveShow, nil},
		{"bob", session.TableMoveKeep, []int{0, 1, 2, 3, 4}},
	} {
		out, err := s.rawMove(step.who, step.kind, step.picks...)
		require.NoError(t, err)
		// POSITIVE FIRST: the viewer's own answer to the same move carries offers.
		require.NotNil(t, out.Offers, "%s %s", step.who, step.kind)
		require.NotEmpty(t, out.Offers.Moves, "%s %s", step.who, step.kind)
	}

	// Every act the run emitted, to every recipient, live and read back.
	seen := 0
	for _, who := range []string{"alice", "bob"} {
		for _, act := range acts.of(who) {
			if body, ok := act.Body.(session.TableStepAct); ok {
				seen++
				require.Nil(t, body.Step.View.Offered, "a step's table is shared by its audience: %s %s", who, body.Step.Kind)
			}
			raw, err := json.Marshal(act)
			require.NoError(t, err)
			require.NotContains(t, string(raw), `"offered"`, "an act of %s", who)
		}
		for _, body := range tableActs(t, s.mgr, who) {
			seen++
			require.Nil(t, body.Step.View.Offered, "read back: %s %s", who, body.Step.Kind)
		}
	}
	require.NotZero(t, seen, "the hand told table steps, so the check looked at some")

	// Every beat of the record, whoever it was told to.
	beats := 0
	for _, event := range record.events {
		if event.Beat == "table_step" {
			beats++
		}
		require.False(t, strings.Contains(string(event.Fields), `"offered"`), "the record's beat %s", event.Beat)
	}
	require.NotZero(t, beats)
	for _, step := range recordSteps(t, s) {
		require.Nil(t, step.View.Offered, "recorded step %s", step.Kind)
	}
}

// captureStreams restarts the host over the scene's stores with streams that
// keep what they are handed.
func (s *tableScene) captureStreams(acts session.ActStream, record session.RecordStream) {
	s.t.Helper()
	var err error
	s.mgr, err = session.NewManager(&session.Config{StatusesLive: s.statusesLive,
		Record: record, Acts: session.Told(acts), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: s.dice,
		TurnDriver: s.turnDriver(), Sessions: s.sess, Encounters: s.encs, Characters: s.chars,
	})
	require.NoError(s.t, err)
}
