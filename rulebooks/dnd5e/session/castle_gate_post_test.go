// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_gate_post_test.go is THE GUARD HOLDS THE GATE at the session
// (rpg-project#836 S1, B6): on the castle the api serves, gate-1 is posted on
// the gate's one crossing and his body holds it while he is posted. A player's
// walk into him stops one cell short, the Move answers `stopped`, and its
// stop reason names him. Once he has watched the captain stand aside he is
// cowed, and the crossing is walked.
//
// The captain is cowed by alice's own line on a die the test sets, the one
// door the castle has to `gate-cowed`: the composition teaches a fact only
// through an answer, a record or a door.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// world is the session's encounter as a read composes it.
func (c *freeRoamCastle) world(t *testing.T) *encounter.Encounter {
	t.Helper()
	enc, err := c.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(t, err)
	return enc
}

// memberOf is the roster row for id.
func memberOf(t *testing.T, enc *encounter.Encounter, id encounter.MemberID) encounter.Member {
	t.Helper()
	members, err := enc.Members()
	require.NoError(t, err)
	for _, m := range members {
		if m.ID == id {
			return m
		}
	}
	require.FailNowf(t, "not in the run", "%s", id)
	return encounter.Member{}
}

// stateOf is a member's machine state as the record holds it, the recipe's
// initial state written as empty.
func stateOf(t *testing.T, enc *encounter.Encounter, id encounter.MemberID) string {
	t.Helper()
	for _, m := range enc.ToData().Members {
		if m.ID == id {
			require.NotNil(t, m.Behaviors)
			for _, instance := range m.Behaviors.Progress.Instances {
				if instance.ID == m.Behaviors.BodyInstance {
					return instance.Blob.State
				}
			}
			require.FailNow(t, "designated body instance exists")
		}
	}
	require.FailNowf(t, "not in the run", "%s", id)
	return ""
}

// walkInto is alice's route toward cell, ending on it.
func (c *freeRoamCastle) walkInto(t *testing.T, cell spatial.Position) []spatial.Position {
	t.Helper()
	route, err := c.world(t).Route(encounter.RouteInput{Mover: "alice", Policy: encounter.MoveToward, Anchor: cell, Budget: 200})
	require.NoError(t, err)
	path := route.Path
	if len(path) == 0 || path[len(path)-1] != cell {
		path = append(path, cell)
	}
	return path
}

// move is alice's walk along path, walked on through a hail ([walkOn]).
func (c *freeRoamCastle) move(t *testing.T, path []spatial.Position) *session.MoveOutput {
	t.Helper()
	out, err := walkOn(context.Background(), c.mgr, &session.MoveInput{Session: "sess", Member: "alice", Path: path})
	require.NoError(t, err)
	return out
}

func (c *freeRoamCastle) where(t *testing.T, member string) spatial.Position {
	t.Helper()
	out, err := c.mgr.Where(context.Background(), &session.WhereInput{Session: "sess", Member: member})
	require.NoError(t, err)
	return out.Position
}
