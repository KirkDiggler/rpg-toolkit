// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// table_another_table_test.go is the cheater who sits down at another table
// (rpg-project#1583, S6c-3): a guard who was told about her watches for her when
// she sits at his table, and one who was not does not.

const (
	satWatcherRoutine = `behaviorDefinitions:
  sat-watcher:
    recipe:
      ref: site:behaviors:sat-watcher
      initial: calm
      states:
        calm:
          transitions:
            - on: sat
              when:
                fact:
                  name: "noted:cheated"
                  op: eq
                  value: true
              to: wary
              reason: she is known to cheat
        wary:
          transitions:
            - on: dealt
              do:
                - pick: watch-hand
    table:
      watch-hand:
        from: table
        rows:
          - { watch: true }
`
	rumourLine = `  the-rumours:
    lines:
      - id: vouch
        say: They say I turn dice.
        success:
          - say: Do they.
            give:
              - { topic: cheated, to: spoken_to, about: speaker }
`
)

// twoTablesOfGuards is the small site with its second table seating guard-2, who stands
// beside the party, and a machine on both guards: guard-1 at the mess hall,
// guard-2 at the other table.
func twoTablesOfGuards(t *testing.T) *tableScene {
	t.Helper()
	bind := func(own string) string {
		return own + "        behaviors: [ { id: policy, use: sat-watcher } ]\n"
	}

	return machineSite(t,
		"conversations:\n  the-gifts:\n", "conversations:\n"+rumourLine+"  the-gifts:\n",
		"games:\n  ladys-favor:", satWatcherRoutine+"games:\n  ladys-favor:",
		guard1Own, bind(guard1Own),
		guard2Own, bind(guard2Own+"          - use: the-rumours\n"),
		"      - npc: guard-2\n        purse: \"3 gp\"\n  - id: far-table", "  - id: far-table",
		"npc: guard-far", "npc: guard-2",
	)
}

func (s *tableScene) sitAt(table, member string) {
	s.t.Helper()
	_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: table, Kind: session.TableMoveSit, At: s.now,
	})
	require.NoError(s.t, err)
}

func (s *tableScene) dealAt(table, member string) {
	s.t.Helper()
	_, err := s.mgr.TableMove(context.Background(), &session.TableMoveInput{
		Session: "sess", Member: member, Table: table, Kind: session.TableMoveDeal, At: s.now,
	})
	require.NoError(s.t, err)
}

// A guard who was told she cheats watches for her when she sits at his table.
// THE CARRIER IS THE PLAYER HERSELF: "someone who saw it tells someone" can be a
// player, here a line alice says to guard-2 that gives him the topic about her
// (a line's `give` about the speaker). The scene is about what the note does when
// she sits down: `sat` lands naming her, a step guarded by `noted:` moves him, and
// at the deal his row watches. The guard who was not told knows nothing of her.
func TestAGuardAtAnotherTableWhoWasToldWatchesForHerWhenSheSitsDown(t *testing.T) {
	s := twoTablesOfGuards(t)
	_, err := speakAsOffered(context.Background(), s.mgr, &session.SpeakInput{
		Session: "sess", Member: "alice", Target: "guard-2", OptionID: "vouch",
	})
	require.NoError(t, err)
	require.Equal(t, "calm", s.guardState("guard-2"), "being told does not move him: nobody has sat")

	// the guard who was not told: she sits at his table, and nothing moves him.
	s.sitAt(messHall, "alice")
	require.Equal(t, "calm", s.guardState("guard-1"), "`sat` landed on him naming her, and he knows nothing of her")
	require.Equal(t, "calm", s.guardState("guard-2"), "`sat` lands on the guards of HER table only: his is another table's, and he waits")

	s.sitAt("far-table", "alice")
	require.Equal(t, "wary", s.guardState("guard-2"), "`sat` landed naming her, and his noted: guard moved him")
	s.sitAt("far-table", "bob")
	s.dealAt("far-table", "alice")
	require.Equal(t, 1, watchedBy(t, s, "guard-2"), "at the deal he watches")
	require.Zero(t, watchedBy(t, s, "guard-1"), "the guard who was not told does not")
}

// THE CATCH LEAVES THE NOTE WITH THOSE WHO SAW IT: a guard whose own watch beat
// the cheat holds the table's caught topic about the turner, by sight, though
// nobody told him. Positive first against the control: when no seat beat it, he
// holds nothing.
func TestAGuardWhoSawTheCatchHoldsTheNoteWithoutBeingTold(t *testing.T) {
	quiet := aCaughtHand(t, watcherRoutine, 20, cheatTable, noteTable)
	_, held := noteHeld(t, quiet, "guard-1", "alice", "cheated")
	require.False(t, held, "nobody beat the cheat: he holds nothing")

	s := aCaughtHand(t, watcherRoutine, 5, cheatTable, noteTable)
	channel, held := noteHeld(t, s, "guard-1", "alice", "cheated")
	require.True(t, held, "he beat the cheat and holds it about her")
	require.Equal(t, "sight", channel, "by sight, not by a line")
}

// A STATE ENTERED ON `caught` CAN CARRY AN OUTCOME ABOUT THE ONE NAMED, written
// in the authored file: when `caught` lands naming her and moves him to wary, he
// notes her as a cheater himself (`give: { topic, to: itself, about:
// the_one_named }`). Told to no one. Positive first against the control where he
// was told nothing.
func TestAStateEnteredOnCaughtNotesHerForTheCatcherHimself(t *testing.T) {
	routine := strings.Replace(watcherRoutine, "    table:\n",
		"    outcomes:\n      wary:\n        - give: { topic: cheater, to: itself, about: the_one_named }\n    table:\n", 1)
	require.NotEqual(t, watcherRoutine, routine)

	quiet := aCaughtHand(t, routine, 20)
	_, held := noteHeld(t, quiet, "guard-1", "alice", "cheater")
	require.False(t, held, "he was told nothing: he notes nothing")

	s := aCaughtHand(t, routine, 5)
	require.Equal(t, "wary", s.guardState("guard-1"))
	_, held = noteHeld(t, s, "guard-1", "alice", "cheater")
	require.True(t, held, "the state he entered noted her as a cheater, for him")
	// what he noted is in the record, as a `recognized` beat, and told to no one.
	events, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	recognized := 0
	for _, ev := range events.Events {
		if ev.Beat == "recognized" && strings.Contains(string(ev.Fields), `"topic":"cheater"`) {
			recognized++
			require.Contains(t, string(ev.Fields), `"holder":"guard-1"`)
			require.Empty(t, ev.Audience, "the note he gave himself is told to no one: %s", ev.Fields)
		}
	}
	require.Equal(t, 1, recognized, "positive first: the note is in the record")
}
