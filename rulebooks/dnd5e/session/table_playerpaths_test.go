// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// goldenPlayerPaths holds the SHA-256 of the player paths of one hand, with the
// record's ordering keys (ULIDs, which carry the clock) numbered in the order
// they first appear.
const goldenPlayerPaths = "testdata/player_paths_cup_watch_turn_spot.sha256"

var orderingKey = regexp.MustCompile(`\b01[0-9A-Z]{24}\b`)

// TestThePlayerPathsOfAHandAreByteIdentical pins what a player is returned for
// a hand with a cup, a watch, a turn and a spot: every move's return, every
// member's acts and every member's table read. The golden file was written
// before the record read gained its audience and its typed step, so a change
// to any player path shows here as a diff. Only the record read gained fields.
//
// For rpg-project#1841 the normalized paths add one `lootable: false` per
// placed shape in the cell reveals: 135 keys. Removing just those keys
// restores the previous normalized bytes exactly; nothing else changes.
//
// THE GOLDEN WAS RE-RECORDED FOR S24e (rpg-project#1682) from session v0.276.13, with
// the `game` and `facts` keys left out (see table_s24e_golden_test.go): a view's game is
// the written form alone now, and its `facts` are new. The hand's steps, audiences, faces,
// totals, coin and offers are byte for byte what that tree returned.
//
// THE GOLDEN MOVED A THIRD TIME, WITH THE NUDGE (S18b, rpg-project#1638): the
// hand's steps are the same, in the same order, with the same faces, totals and
// audiences, but a guard's go now falls in a nudge, so the acts' ids and
// segments (which move each step belongs to) differ, and the ids numbered from
// them shift: 160 changed lines, every one an `Act`, `Segment` or `ID` line.
//
// THE GOLDEN MOVED A SECOND TIME, WITH THE BUMP TO rulebooks/dnd5e v0.283.9
// (S8a, rpg-project#1616), for the added `offered` lists alone: six blocks, all
// in a view built for one viewer (a move's own Table, and each member's Tables
// read), none in an act or a step. With `offered` removed the paths equal the
// ones before it byte for byte.
//
// THE GOLDEN MOVED ONCE, WITH THE BUMP TO rulebooks/dnd5e v0.283 (S6c), and for
// that reason alone: from the first hand on, every guard's roll goes under the
// cup and is shown (a cupped and a shown step a player's paths hold), which the
// pinned tag before it did not do. The table's telling of its guards adds
// nothing to a player's paths: the same sum comes out with the teller taken
// away (checked when it was rewritten), and TestTheLandingsTellNobodyElse pins
// that no landing is told to anyone.
func TestThePlayerPathsOfAHandAreByteIdentical(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 10})
	paths := map[string]json.RawMessage{}
	capture := func(name string, v any) {
		raw, err := json.Marshal(v)
		require.NoError(t, err)
		paths[name] = raw
	}

	watched, err := s.watch("bob")
	require.NoError(t, err)
	capture("move: bob watches", watched)
	turned, err := s.turn("alice", 0, 5)
	require.NoError(t, err)
	capture("move: alice turns", turned)
	shown, err := s.rawMove("alice", session.TableMoveShow)
	require.NoError(t, err)
	capture("move: alice shows", shown)

	for _, who := range []string{"alice", "bob", "carol"} {
		acts, err := s.mgr.Acts(context.Background(), &session.ActsInput{Session: "sess", Member: who})
		require.NoError(t, err)
		capture("acts: "+who, acts)
		read, err := s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: who})
		require.NoError(t, err)
		capture("tables: "+who, read)
	}
	// the game of a view or a saved sitting (written beside the dice settings before S24e,
	// the written form alone after) and the view's `facts` are left out, and nothing else:
	// the golden was recorded from the tree before the dice settings went
	var doc any
	whole, err := json.Marshal(paths)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(whole, &doc))
	text, err := json.MarshalIndent(aside(doc), "", "  ")
	require.NoError(t, err)
	seen := map[string]int{}
	normal := orderingKey.ReplaceAllStringFunc(string(text), func(id string) string {
		if _, ok := seen[id]; !ok {
			seen[id] = len(seen) + 1
		}
		return fmt.Sprintf("ID#%d", seen[id])
	})
	require.NotEmpty(t, seen, "the paths carry ordering keys, so the normalising did something")
	sum := fmt.Sprintf("%x\n", sha256.Sum256([]byte(normal)))

	if os.Getenv("UPDATE_GOLDEN") != "" {
		require.NoError(t, os.WriteFile(goldenPlayerPaths, []byte(sum), 0o644))
	}
	want, err := os.ReadFile(goldenPlayerPaths)
	require.NoError(t, err, "run once with UPDATE_GOLDEN=1 on the code before the change")
	require.Equal(t, string(want), sum, "a player path changed: %d bytes now", len(normal))
}
