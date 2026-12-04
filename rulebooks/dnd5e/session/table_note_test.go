// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/intel"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// The note fixtures are test copies of the small site: the table writes a
// caught topic, and guard-1 has a machine that wakes on it. Nothing on the keep
// or any authored site writes either.
const (
	noteTable        = "    stake: \"2 sp\"\n    cheats: [palm]\n    caughtTopic: cheated\n"
	noteGuard        = "      guard-1:\n        faction: garrison\n        options:\n          - use: the-gifts\n"
	noteGuardMachine = "      guard-1:\n        faction: garrison\n        behaviors:\n          - id: policy\n            use: alert-on-cheat\n        behaviorState: policy\n        options:\n          - use: the-gifts\n"
	noteHead         = "\ncustomItems:\n"
	noteMachine      = "\nbehaviorDefinitions:\n  alert-on-cheat:\n    recipe:\n      ref: site:behaviors:alert-on-cheat\n      initial: calm\n      states:\n        calm:\n          transitions:\n            - on: \"topic:cheated\"\n              to: alert\n              reason: he saw the cheat\n        alert:\n          transitions:\n            - on: time\n              to: calm\n              reason: it is over\n" + noteHead
)

// noteHand is a hand on the note site: bob watches (a 20), alice turns with a
// cheat roll of cheat. Guards stand at 9 and carol at 11, so a cheat roll of 5
// (a total of 7) is beaten by every seat, and one of 10 (12) by bob alone.
func noteHand(t *testing.T, tableLines string, cheat int, pairs ...string) *tableScene {
	t.Helper()
	all := append([]string{noteGuard, noteGuardMachine, noteHead, noteMachine}, pairs...)

	return bobWatchesAliceTurns(t, tableLines, cheat, all...)
}

// decisions is every behaviour decision the record holds, whoever was told.
func decisions(t *testing.T, s *tableScene) []string {
	t.Helper()
	enc, err := s.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	var out []string
	for _, entry := range all.Entries {
		if beatOf(entry.Payload) == encounter.BeatBehaviorDecision {
			out = append(out, string(entry.Payload))
		}
	}

	return out
}

// noteHeld is whether holder holds the topic about subject, and on what
// channel, as the run stored it.
func noteHeld(t *testing.T, s *tableScene, holder, subject, topic string) (string, bool) {
	t.Helper()
	holding, ok := s.encs.byID["sess"].Perception.Intel.Holdings[core.EntityID("member|"+holder)][intel.Subject("member|"+subject)][intel.Topic(topic)]
	if !ok {
		return "", false
	}

	return string(holding.Channel), true
}

// guardState is a guard's machine state as the run stored it.
func guardState(t *testing.T, s *tableScene, guard string) string {
	t.Helper()
	for _, m := range s.encs.byID["sess"].Members {
		if string(m.ID) != guard || m.Behaviors == nil {
			continue
		}
		raw, err := json.Marshal(m.Behaviors.Progress)
		require.NoError(t, err)
		var progress struct {
			Instances []struct {
				Blob struct {
					State string `json:"state"`
				} `json:"blob"`
			} `json:"instances"`
		}
		require.NoError(t, json.Unmarshal(raw, &progress))
		require.Len(t, progress.Instances, 1)

		return progress.Instances[0].Blob.State
	}
	t.Fatalf("no machine on %s", guard)

	return ""
}

// aStepAway is alice taking one step: the next world action, which is when a
// creature's woken machine acts.
func aStepAway(t *testing.T, s *tableScene) {
	t.Helper()
	at := aliceAt(context.Background(), t, s.mgr)
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: "alice", Path: []spatial.Position{{X: at.X + 1, Y: at.Y}},
	})
	require.NoError(t, err)
}

// A cheat roll of 5 totals 7: both guards (9), bob (21) and carol (11) beat it.
// One of 10 totals 12: bob alone does.
const (
	everySeatBeatsIt = 5
	bobAloneBeatsIt  = 10
	nobodyBeatsIt    = 20
)

func TestASeatThatBeatTheCheatHoldsTheNote(t *testing.T) {
	s := noteHand(t, noteTable, bobAloneBeatsIt)
	channel, ok := noteHeld(t, s, "bob", "alice", "cheated")
	require.True(t, ok, "the player who beat the cheat holds it about the turner")
	require.Equal(t, "sight", channel)
}

func TestASeatThatDidNotBeatItHoldsNothing(t *testing.T) {
	s := noteHand(t, noteTable, bobAloneBeatsIt)
	_, ok := noteHeld(t, s, "bob", "alice", "cheated")
	require.True(t, ok, "precondition: the seat that beat it holds the note")
	for _, who := range []string{"carol", "guard-1", "guard-2", "alice"} {
		_, held := noteHeld(t, s, who, "alice", "cheated")
		require.False(t, held, "%s did not beat the cheat and holds nothing", who)
	}
}

func TestAGuardThatBeatItHoldsTheNoteBySight(t *testing.T) {
	s := noteHand(t, noteTable, everySeatBeatsIt)
	channel, ok := noteHeld(t, s, "guard-1", "alice", "cheated")
	require.True(t, ok, "a guard whose passive beat the cheat holds it")
	require.Equal(t, "sight", channel)
}

func TestTheGuardsMachineTurnsAfterACaughtTurn(t *testing.T) {
	s := noteHand(t, noteTable, everySeatBeatsIt)
	require.Equal(t, "calm", guardState(t, s, "guard-1"), "precondition: calm")
	aStepAway(t, s)
	require.Equal(t, "alert", guardState(t, s, "guard-1"), "the note woke the guard waiting for topic:cheated")
}

func TestTheGuardsMachineStaysAfterAnUncaughtTurn(t *testing.T) {
	caught := noteHand(t, noteTable, everySeatBeatsIt)
	aStepAway(t, caught)
	require.Equal(t, "alert", guardState(t, caught, "guard-1"), "precondition: a caught turn turns it")

	uncaught := noteHand(t, noteTable, nobodyBeatsIt)
	aStepAway(t, uncaught)
	require.Equal(t, "calm", guardState(t, uncaught, "guard-1"))
}

// everythingASeatCanRead is every surface a seat reads: its acts, its table read,
// the table a move returned to it, and the lines offered to it.
func everythingASeatCanRead(t *testing.T, s *tableScene, member string, moveReturn *session.TableMoveOutput) string {
	t.Helper()
	var acts []string
	for _, act := range actsOf(t, s.mgr, member, "").Acts {
		line := act.Verb + " " + fmt.Sprintf("%T", act.Body) + " " + act.Recipient
		if step, ok := act.Body.(session.TableStepAct); ok {
			line += " " + string(step.Step.Kind) + " " + step.Step.Seat
		}
		acts = append(acts, line)
	}
	read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: member})
	require.NoError(t, err)
	afford, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	require.NoError(t, err)
	var revisions []string
	for _, d := range afford.Declarations {
		revisions = append(revisions, fmt.Sprintf("%s %v", d.Verb, d.Options))
	}
	status, err := s.mgr.Status(context.Background(), &session.StatusInput{Session: "sess"})
	require.NoError(t, err)

	return asJSON(t, map[string]any{
		"acts": acts, "read": read, "return": moveReturn, "revisions": revisions, "status": status.Open,
	})
}

// TestTheNoteLeavesNothingAnySeatCanRead: the turner and every other seat read
// the same with the caught topic written (with a machine that reacts, and with
// none) as with it unwritten. Positive first: the note is held, so the turn
// really did leave one.
func TestTheNoteLeavesNothingAnySeatCanRead(t *testing.T) {
	read := func(tableLines string, pairs ...string) map[string]string {
		s := aHand(t, tableLines, []int{20, everySeatBeatsIt}, pairs...)
		_, err := s.watch("bob")
		require.NoError(t, err)
		turned, err := s.turn("alice", 0, 5)
		require.NoError(t, err)
		shown, err := s.rawMove("alice", session.TableMoveShow)
		require.NoError(t, err)
		_ = shown
		out := map[string]string{}
		for _, who := range []string{"alice", "bob", "carol"} {
			var ret *session.TableMoveOutput
			if who == "alice" {
				ret = turned
			}
			out[who] = everythingASeatCanRead(t, s, who, ret)
		}
		if tableLines == noteTable {
			_, ok := noteHeld(t, s, "guard-1", "alice", "cheated")
			require.True(t, ok, "precondition: the note was left")
		}

		return out
	}
	unwritten := read(cheatTable)
	withMachine := read(noteTable, noteGuard, noteGuardMachine, noteHead, noteMachine)
	noMachine := read(noteTable)
	for _, who := range []string{"alice", "bob", "carol"} {
		require.Equal(t, unwritten[who], withMachine[who], "%s reads the same with the word written and a machine to react", who)
		require.Equal(t, unwritten[who], noMachine[who], "%s reads the same with the word written and no machine", who)
	}
}

func beatOf(payload []byte) string {
	var peek struct {
		Beat string `json:"beat"`
	}
	_ = json.Unmarshal(payload, &peek)

	return peek.Beat
}
