// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// table_playon_test.go is Base game S18b (rpg-project#1638; ruling 33 on
// rpg-project#851): a guard's roll waits under his cup, and any seated player
// may send the nudge that plays the table on.

import (
	"testing"

	"github.com/stretchr/testify/require"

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
