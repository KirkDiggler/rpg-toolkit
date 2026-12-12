// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

var saveReaders = [...]string{"alice", "bob", "carol"}

func (s *statusScene) readSaveActs(member, after string) []session.Act {
	s.t.Helper()
	out, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: s.run, Member: member, AfterID: after})
	require.NoError(s.t, err)
	return out.Acts
}

func (s *statusScene) saveActMarks() map[string]string {
	s.t.Helper()
	marks := make(map[string]string, len(saveReaders))
	for _, member := range saveReaders {
		acts := s.readSaveActs(member, "")
		require.NotEmpty(s.t, acts, "%s has a baseline of act rows", member)
		marks[member] = acts[len(acts)-1].ID
	}
	return marks
}

func saveLine(saver, ability, source string, roll *session.Roll) string {
	if roll == nil || roll.Against == nil || roll.Beaten == nil {
		return fmt.Sprintf("save %s %s %s without verdict", saver, ability, source)
	}
	return fmt.Sprintf("save %s %s dice=%v total=%d dc=%d beaten=%t %s",
		saver, ability, roll.Dice, roll.Total, *roll.Against, *roll.Beaten, source)
}

// saveActLines selects the rows about the save, its cause and its consequences.
// A baseline and the exact ordered lists pin the audience as well as the order.
func saveActLines(acts []session.Act, boundary bool) []string {
	lines := []string{}
	for _, a := range acts {
		switch body := any(a.Body).(type) {
		case session.AttackAct:
			lines = append(lines, fmt.Sprintf("%s %s->%s", body.Outcome, body.By.ID, body.To.ID))
		case session.ClockEntry:
			if boundary && body.Mark == session.ClockTurnEnded && body.Turn.Member.ID == "alice" {
				lines = append(lines, "turn_ended alice")
			}
		case session.CastAct:
			// The telling commit still folds standalone saves as pseudo-casts.
			if body.By.ID == "" {
				for _, result := range body.Results {
					lines = append(lines, saveLine(result.Target.ID, result.Ability, body.Spell.Name, result.Save))
				}
			}
		case session.SaveResult:
			lines = append(lines, saveLine(body.Saver.ID, body.Ability, body.Source.Name, &body.Roll))
		case session.StateChange:
			if body.Change == session.StateConditionRemoved {
				lines = append(lines, fmt.Sprintf("removed %s %s %s", body.Party.ID, body.Condition.Name, body.Condition.Reason))
			}
			if body.Change == session.StateConcentrationEnded {
				lines = append(lines, fmt.Sprintf("concentration_ended %s %s %s", body.Party.ID,
					body.Concentration.Spell.Name, body.Concentration.Reason))
			}
		}
	}
	return lines
}

func (s *statusScene) saveLinesByReader(marks map[string]string, boundary bool) map[string][]string {
	s.t.Helper()
	lines := make(map[string][]string, len(saveReaders))
	for _, member := range saveReaders {
		lines[member] = saveActLines(s.readSaveActs(member, marks[member]), boundary)
	}
	return lines
}

func TestTurnEndSaveRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		die  int
		held int
		seen []string
	}{
		{"failed save is told without an ending", 1, 1, []string{
			"turn_ended alice", "save alice wis dice=[1] total=2 dc=13 beaten=false Frightened",
		}},
		{"passed save is told before the ending", 20, 0, []string{
			"turn_ended alice", "save alice wis dice=[20] total=21 dc=13 beaten=true Frightened", "removed alice Frightened saved",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := frightenedInAFight(t)
			marks := s.saveActMarks()
			drawn := s.d20.drawn
			s.d20.next(tc.die)

			s.endTurn("alice")

			require.Equal(t, drawn+1, s.d20.drawn, "only one die was rolled")
			require.Equal(t, tc.held, s.holds("alice", frightenedName))
			require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": tc.seen},
				s.saveLinesByReader(marks, true), "shared view also brings Carol Alice's rows behind the wall")
		})
		t.Run(tc.name+" in own view", func(t *testing.T) {
			s := frightenedInAFightSharing(t, encounter.SharingOwn)
			marks := s.saveActMarks()
			s.d20.next(tc.die)

			s.endTurn("alice")

			require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": {"turn_ended alice"}},
				s.saveLinesByReader(marks, true), "own view brings Carol the clock but neither the save nor an ending")
		})
	}
}

func TestDamageSaveRows(t *testing.T) {
	for _, tc := range []struct {
		name string
		die  int
		seen []string
	}{
		{"failed save is between the hit and ending", 1, []string{
			"hit sparrer->alice", "save alice con dice=[1] total=3 dc=10 beaten=false Dazed", "removed alice Dazed save_failed",
		}},
		{"passed save follows the hit without an ending", 20, []string{
			"hit sparrer->alice", "save alice con dice=[20] total=22 dc=10 beaten=true Dazed",
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := dazedInAFight(t)
			marks := s.saveActMarks()
			s.d20.next(20, tc.die)

			s.passTurnsAround("alice")

			require.Equal(t, map[string][]string{"alice": tc.seen, "bob": tc.seen, "carol": tc.seen},
				s.saveLinesByReader(marks, false), "shared view also brings Carol Alice's rows behind the wall")
		})
	}
}
