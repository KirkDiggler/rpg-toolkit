// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// castle_gate_hail_test.go is THE GUARD OPENS THE CONVERSATION at the session
// (rpg-project#923, Gate S3 of #769): a carrier of the front gate who sees a
// character come inside its approach distance hails her. The session drops
// the rest of her walk, puts the address on her own Speak row and nobody
// else's, and the hail reaches whoever witnesses it as the guard's answer.
//
// The castle the encounter module ships carries the hail: the front gate's
// `approach: { within: 2 }`, and an `on: approached` row and line for the
// captain, gate-1 and gate-2. The captain is the gate's nearest carrier to a
// party walking up the road, so he is the one who hails.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// The hail on the road to the gate: the cell alice is hailed on walking up
// from the party start toward the gate, and the cells back down the road,
// the last of them beyond Speak reach of the captain.
var (
	theHailCell = spatial.Position{X: -6, Y: 10}
	// besideTheHailCell is a cell beside where the hail stops alice, in the
	// room she stands in.
	besideTheHailCell = spatial.Position{X: -7, Y: 11}
)

// captainParty is the captain as an act names him.
var captainParty = session.Party{Kind: session.PartyMember, ID: "captain"}

// walkUpToTheGate is alice's walk from the party start to the cell beside
// the gate, played.
func (c *freeRoamCastle) walkUpToTheGate(t *testing.T) ([]spatial.Position, *session.MoveOutput, beat) {
	t.Helper()
	path := c.walkInto(t, besideTheCastleGate)
	require.Contains(t, path, theHailCell, "precondition: the road passes the hail cell")
	var out *session.MoveOutput
	played := c.play(t, "alice walks up to the gate", func() error {
		var err error
		out, err = c.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", Path: path})
		return err
	})
	return path, out, played
}

// TestCastleACompanionBesideHerHearsEveryWord (rpg-project#933): the cleric
// stands beside alice when she greets the captain, in the same room, so she
// reads alice's line whole — whom it was said to included — and the
// captain's answer to it with its words, as alice does.
func TestCastleACompanionBesideHerHearsEveryWord(t *testing.T) {
	c := openTheCastleFor(t, []*character.Data{armedFighter("alice"), healingCleric()}, 18)
	c.placeInTheRecord(t, "cleric", besideTheHailCell)
	c.walkUpToTheGate(t)
	greeted := c.play(t, "alice greets the captain", func() error {
		_, err := speakAsOffered(context.Background(), c.mgr, &session.SpeakInput{Session: "sess", Member: "alice", Target: "captain", OptionID: "greet"})
		return err
	})
	for _, who := range []string{"alice", "cleric"} {
		lines := saidBy(greeted.to(who), aliceParty)
		require.Len(t, lines, 1, "%s reads alice's line", who)
		line := lines[0].body
		require.Equal(t, captainParty, line.SpokenTo, "%s sees whom it was said to", who)
		require.Equal(t, "greet", line.Option, "%s is told which line it was", who)
		require.NotEmpty(t, *line.Words)
		require.Nil(t, line.Roll, "a plain line rolls nothing")
		answers := saidBy(greeted.to(who), captainParty)
		require.Len(t, answers, 1, "%s reads the captain's answer", who)
		require.NotEmpty(t, *answers[0].body.Words, "%s caught his words", who)
		require.Equal(t, aliceParty, answers[0].body.SpokenTo, "said to alice")
		require.Equal(t, lines[0].act.Act, answers[0].act.Act, "under her line's act")
	}
}

// walkOn is a walk clicked again each time a hail stops it short
// (rpg-project#923): the castle's gate hails a party walking up the road, and
// a test about anything else walks on through it, as a player does. A walk
// already addressed draws no second hail, so the walk on completes or stops
// for its own reason. The answer is the last Move's, with every step taken.
func walkOn(ctx context.Context, mgr *session.Manager, in *session.MoveInput) (*session.MoveOutput, error) {
	var steps []session.Step
	path := in.Path
	for {
		out, err := mgr.Move(ctx, &session.MoveInput{Session: in.Session, Member: in.Member, DeclarationID: in.DeclarationID, Path: path})
		if err != nil {
			return nil, err
		}
		steps = append(steps, out.Steps...)
		if out.Addressed == nil || out.Status != session.MovementStopped || len(out.Steps) == 0 {
			out.Steps = steps
			return out, nil
		}
		path = path[len(out.Steps):]
	}
}
