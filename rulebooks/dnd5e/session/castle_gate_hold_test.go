// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_gate_hold_test.go is A POST HOLDS A PASSAGE at the session
// (rpg-project#852, S1b of the guard holds the gate, R5): the castle gate is a
// two-cell opening, and gate-1's `posted` and `alert` states hold the gate
// door's opening from either gatehouse-side cell of it. On the castle the api
// serves, the launch seats gate-1 with his post; a walk through the opening's
// other cell stops at it with his name, the door standing open; the viewer's
// sighting of him says which door he holds; once he is cowed the walk
// crosses.
//
// The captain is cowed by alice's own line on a die the test sets, as
// castle_gate_post_test.go does it.

import (
	"context"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// The castle gate as the session's map names it: its door, the cell gate-1
// is posted on, the opening's other gatehouse-side cell, and the door's own
// cell past them. The gate's two crossings are (beside, past) and (past,
// beneath), as the atlas test below pins.
const castleGateDoor = "the-mad-king/gate-wall-door"

var (
	beneathTheCastleGate = spatial.Position{X: -3, Y: 7}
	besideTheCastleGate  = spatial.Position{X: -4, Y: 7}
	pastTheCastleGate    = spatial.Position{X: -3, Y: 6}
)

// sightingOf is viewer's sighting of subject, failing when it holds none.
func (c *freeRoamCastle) sightingOf(t *testing.T, viewer, subject string) session.Sighting {
	t.Helper()
	view, err := c.mgr.View(context.Background(), &session.ViewInput{Session: "sess", Member: viewer})
	require.NoError(t, err)
	for _, s := range view.Sightings {
		if s.Subject == subject {
			return s
		}
	}
	require.FailNowf(t, "no sighting", "%s holds no sighting of %s", viewer, subject)
	return session.Sighting{}
}

// setTheGateInTheRecord stands the gate door in state in the stored world,
// with lock when it is locked.
func (c *freeRoamCastle) setTheGateInTheRecord(t *testing.T, state string, lock *encounter.LockData) {
	t.Helper()
	data, ok := c.encounters.byID["sess"]
	require.True(t, ok, "the launch saved the world")
	found := false
	for i := range data.Doors {
		if data.Doors[i].ID == castleGateDoor {
			data.Doors[i].State, data.Doors[i].Lock, found = state, lock, true
		}
	}
	require.True(t, found, "precondition: the record holds the gate door")
}

// openTheGate pushes the gate door open, alice beside it.
func (c *freeRoamCastle) openTheGate(t *testing.T) {
	t.Helper()
	out, err := c.mgr.OpenDoor(context.Background(), &session.OpenDoorInput{Session: "sess", Member: "alice", Door: castleGateDoor})
	require.NoError(t, err)
	require.Equal(t, "open", out.Door.State, "precondition: the gate stands open")
}

// TestCastleTheLaunchSeatsTheGatePost: the post the author wrote on gate-1's
// `posted` and `alert` states crosses the launch beside his blocking states.
// A launch that dropped it would seat a guard who holds one cell, and the
// party steps through beside him (the S1 walk, rpg-project#841).
func TestCastleTheLaunchSeatsTheGatePost(t *testing.T) {
	c := openTheCastleForTwo(t, 18)
	// With its settings (rpg-project#857, R6; #928): it checks arrivals, and
	// its pass is recognition — he lets through whom he recognises as
	// admitted. The dungeonspec compiles them into the post itself, so the
	// launch carries them by carrying the post.
	recognized := []encounter.TriggerData{{Kind: "recognized", Topic: "admitted"}}
	post := encounter.PostData{
		Door: castleGateDoor, Cells: []spatial.Position{beneathTheCastleGate, besideTheCastleGate},
		Against: encounter.PostEntering, Pass: recognized,
	}
	posted := map[encounter.MemberID]bool{}
	for _, m := range c.world(t).ToData().Members {
		switch m.ID {
		case "gate-1":
			require.Equal(t, map[string]encounter.PostData{"posted": post, "alert": post, "challenged": post}, m.Posts,
				"gate-1 is seated with the post the author wrote")
		case "gate-2", "captain":
			// Every gate guard holds the gate (rpg-project#928), in `ready`.
			require.Contains(t, m.Posts, "ready", "%s is seated with a post", m.ID)
			require.Equal(t, castleGateDoor, string(m.Posts["ready"].Door))
			require.Equal(t, recognized, m.Posts["ready"].Pass)
		default:
			continue
		}
		posted[m.ID] = true
	}
	for _, id := range []encounter.MemberID{"gate-1", "gate-2", "captain"} {
		require.True(t, posted[id], "%s is seated", id)
	}
}

// TestCastleAMemoryOfTheGateGuardHoldsNoDoor: what a viewer remembers of a
// holder says nothing about what he holds now. The hold is a state at a
// place, read while she sees him, never carried into a memory.
func TestCastleAMemoryOfTheGateGuardHoldsNoDoor(t *testing.T) {
	c := openTheGateWithGateOneAlone(t, 18)
	start := c.where(t, "alice")
	c.move(t, c.walkInto(t, besideTheCastleGate))
	require.Equal(t, castleGateDoor, c.sightingOf(t, "alice", "gate-1").HoldsDoor, "precondition: seen on his post, he holds the gate")
	// Whatever state gate-1 is in by now: the captain's spoken hail no
	// longer alerts him, guards answer shouts (rpg-project#933).
	before := stateOrPosted(stateOf(t, c.world(t), "gate-1"))

	away := c.move(t, c.walkInto(t, start))
	require.Equal(t, session.MovementCompleted, away.Status, "precondition: alice walks back out: %s", away.StopReason)
	memory := c.sightingOf(t, "alice", "gate-1")
	require.Empty(t, memory.CurrentVia, "precondition: she remembers him rather than sees him")
	require.Empty(t, memory.HoldsDoor, "a memory names no door")
	require.Equal(t, before, stateOrPosted(stateOf(t, c.world(t), "gate-1")), "and walking away leaves him as he was")
}

// stateOrPosted reads the castle guard's empty recorded state as its
// initial one.
func stateOrPosted(state string) string {
	if state == "" {
		return "posted"
	}
	return state
}

// slicesIndex is the index of door id in doors, failing the caller's
// precondition with -1 when absent.
func slicesIndex(doors []session.Door, id string) int {
	for i, d := range doors {
		if d.ID == id {
			return i
		}
	}
	return -1
}

// worldGateState is the gate door's state in the world as a read composes
// it.
func worldGateState(t *testing.T, c *freeRoamCastle) string {
	t.Helper()
	for _, d := range c.world(t).ToData().Doors {
		if d.ID == castleGateDoor {
			return d.State
		}
	}
	require.FailNow(t, "the world holds no gate door")
	return ""
}

// TestCastleAHeldDoorOutOfReachIsOutOfReach (rpg-project#852, R7): the
// verbs' order holds at the session too. Alice sees the held, locked gate
// from cells away: her Unlock is out of reach, not barred, and no die is
// thrown.
func TestCastleAHeldDoorOutOfReachIsOutOfReach(t *testing.T) {
	c := openTheGateWithGateOneAlone(t, 18)
	lock := &encounter.LockData{Approaches: []encounter.CheckApproachData{{Ability: "dex", DC: 15}}}
	c.setTheGateInTheRecord(t, "locked", lock)
	path := c.walkInto(t, besideTheCastleGate)
	require.GreaterOrEqual(t, len(path), 4, "precondition: the walk to the gate is long enough to stop short")
	short := c.move(t, path[:len(path)-3])
	require.Equal(t, session.MovementCompleted, short.Status, "precondition: alice stops short: %s", short.StopReason)
	known, err := c.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.GreaterOrEqual(t, slicesIndex(known.Doors, castleGateDoor), 0, "precondition: she knows the gate")

	before := c.dice.rolls
	_, err = c.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: castleGateDoor})
	require.ErrorIs(t, err, session.ErrOutOfRange, "a lock across the gatehouse is out of reach first")
	require.NotErrorIs(t, err, session.ErrDoorHeld, "and not barred, which she would only learn at the door")
	require.Equal(t, before, c.dice.rolls, "no die is thrown")
}

// gateOneAlonePosts is the castle's posts on gate-2 and the captain
// (rpg-project#928), which [openTheGateWithGateOneAlone] strikes: each
// whole `posts:` block, the captain's `back-to-gate` post (rpg-project#1000)
// with its `ready` one, so no post is left without its key.
var gateOneAlonePosts = regexp.MustCompile(`\n        posts:\n          ready:\n(?:          .*\n)+`)

// openTheGateWithGateOneAlone is [openTheCastleForTwo] with gate-1 the gate's
// only holder: a TEST FIXTURE for the routes about one post's mechanics. In
// the file every gate guard holds the gate (rpg-project#928), and the
// captain, standing nearest, would name every stop these routes read as
// gate-1's; the three holders together are castle_gate_recognition_test.go's.
func openTheGateWithGateOneAlone(t *testing.T, d20s ...int) *freeRoamCastle {
	t.Helper()
	source := castleSource(t)
	stripped := gateOneAlonePosts.ReplaceAll(source, []byte("\n"))
	require.Equal(t, 2, len(gateOneAlonePosts.FindAll(source, -1)), "precondition: gate-2 and the captain each carry a ready post")
	alice := armedFighter("alice")
	alice.AbilityScores[abilities.CHA] = 16
	return openTheCastleFrom(t, stripped, []*character.Data{alice, healingCleric()}, d20s...)
}
