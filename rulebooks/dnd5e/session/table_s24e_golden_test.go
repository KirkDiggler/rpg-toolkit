// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// THE SESSION'S TABLES ARE THE SAME AFTER S24e (rpg-project#1682): a differential,
// through the real session, against session v0.276.13 (the tree before the dice settings
// went). The goldens below were recorded from that tree (UPDATE_S24E_GOLDEN=1) and this
// tree reproduces them byte for byte: every move's return, every viewer's whole table
// read, the acts they are told, the coin, the purses and the saved sitting, for written
// Lady's Favor (a watch, a palm, a show, a keep, a newcomer's mark, a leave) and the
// written contest (three rounds, a blessed seat, two guards).
//
// WHAT IS LEFT OUT, by name: the game definition (a `game` holding an `id`: a view's game
// and the saved sitting's settings.game, whose form is the written one, no longer carrying
// the dice settings beside it) and the view's new `facts`. The saved hand's own `game`
// (the pot and scores under `play`) is compared. Nothing else is stripped.
const s24eGolden = "testdata/s24e-session.golden.json"

// aside is the document with the game DEFINITION and the view's `facts` removed, at any
// depth. A `game` is the definition only when it holds an `id` (a view's game, the saved
// sitting's settings.game); the saved hand's own `game` (its pot and scores, under `play`)
// holds none, is kept, and so is compared.
func aside(v any) any {
	switch x := v.(type) {
	case map[string]any:
		delete(x, "facts")
		if def, ok := x["game"].(map[string]any); ok {
			if _, named := def["id"]; named {
				delete(x, "game")
			}
		}
		for k, inner := range x {
			x[k] = aside(inner)
		}
	case []any:
		for i := range x {
			x[i] = aside(x[i])
		}
	}

	return v
}

type s24eRecorder struct {
	t    *testing.T
	s    *tableScene
	out  map[string]string
	seen map[string]int
}

func (r *s24eRecorder) hash(name string, v any) {
	r.t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(r.t, err)
	var doc any
	require.NoError(r.t, json.Unmarshal(raw, &doc))
	normal, err := json.Marshal(aside(doc))
	require.NoError(r.t, err)
	text := orderingKey.ReplaceAllStringFunc(string(normal), func(id string) string {
		if _, ok := r.seen[id]; !ok {
			r.seen[id] = len(r.seen) + 1
		}

		return fmt.Sprintf("ID#%d", r.seen[id])
	})
	r.out[name] = fmt.Sprintf("%x", sha256.Sum256([]byte(text)))
}

// step records what a move returned (or its refusal) and the whole state after it.
func (r *s24eRecorder) step(name string, out *session.TableMoveOutput, err error) {
	r.t.Helper()
	if err != nil {
		r.hash(name+" error", err.Error())
	} else {
		r.hash(name+" returned", out)
	}
	r.hash(name+" coins", r.s.coinsOf())
	r.hash(name+" purses", r.s.purses())
	r.hash(name+" sitting", r.s.sitting())
	for _, who := range []string{"alice", "bob", "carol"} {
		read, err := r.s.mgr.Tables(context.Background(), &session.TablesInput{Session: "sess", Member: who})
		require.NoError(r.t, err)
		r.hash(name+" tables "+who, read)
		r.hash(name+" acts "+who, tableActs(r.t, r.s.mgr, who))
	}
}

func checkS24eGolden(t *testing.T, scene string, got map[string]string) {
	t.Helper()
	all := map[string]map[string]string{}
	if raw, err := os.ReadFile(s24eGolden); err == nil {
		require.NoError(t, json.Unmarshal(raw, &all))
	}
	if os.Getenv("UPDATE_S24E_GOLDEN") != "" {
		all[scene] = got
		raw, err := json.MarshalIndent(all, "", " ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(s24eGolden, append(raw, '\n'), 0o644))

		return
	}
	want, ok := all[scene]
	require.True(t, ok, "positive first: the golden holds the scene %q; run once with UPDATE_S24E_GOLDEN=1 on the tree before the change", scene)
	require.NotEmpty(t, want)
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		require.Equal(t, want[k], got[k], "%s: %s", scene, k)
	}
	require.Len(t, got, len(want))
}

func TestWrittenLadysFavorThroughTheSessionIsAsBeforeS24e(t *testing.T) {
	s := aHand(t, cheatTable, []int{20, 10})
	r := &s24eRecorder{t: t, s: s, out: map[string]string{}, seen: map[string]int{}}
	r.step("dealt and rolled", nil, nil)
	move := func(name, who string, kind session.TableMoveKind, picks ...int) {
		out, err := s.rawMove(who, kind, picks...)
		r.step(name, out, err)
	}
	out, err := s.watch("bob")
	r.step("bob watches", out, err)
	out, err = s.turn("alice", 0, 5)
	r.step("alice palms", out, err)
	move("alice shows", "alice", session.TableMoveShow)
	move("alice keeps", "alice", session.TableMoveKeep, 0, 1, 2, 3, 4)
	move("the table plays on", "alice", session.TableMovePlayOn)
	move("carol marks the next hand", "carol", session.TableMoveWatch)
	move("alice deals again", "alice", session.TableMoveDeal)
	move("alice rolls", "alice", session.TableMoveRoll)
	move("bob leaves", "bob", session.TableMoveLeave)
	move("carol sits out", "carol", session.TableMoveSitOut)
	checkS24eGolden(t, "ladys-favor", r.out)
}

func TestWrittenContestThroughTheSessionIsAsBeforeS24e(t *testing.T) {
	s := newContestSceneWith(t, writtenContestSeats())
	r := &s24eRecorder{t: t, s: s, out: map[string]string{}, seen: map[string]int{}}
	r.step("dealt", nil, nil)
	for i, round := range [][]struct {
		member string
		faces  []int
	}{
		{{"alice", []int{15}}, {"bob", []int{8, 4, 12, 5}}},
		{{"alice", []int{15}}, {"bob", []int{8, 4, 12}}},
		{{"alice", []int{15}}, {"bob", []int{1, 1}}},
	} {
		for _, turn := range round {
			out, err := s.play(turn.member, contestMove, turn.faces...)
			r.step(fmt.Sprintf("round %d %s drinks", i+1, turn.member), out, err)
		}
	}
	checkS24eGolden(t, "contest", r.out)
}
