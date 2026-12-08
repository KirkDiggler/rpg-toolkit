// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package game_test

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/game"
)

func TestRoundTrip(t *testing.T) {
	g := withPot(t, ladys(), 25, ana, bo, cy)
	_, err := apply(g, ana, "palm")
	require.NoError(t, err)
	_, err = apply(g, ana, "watch")
	require.NoError(t, err) // an ask is open, and ana has made watch
	_, err = g.Fold(&game.FoldInput{Player: cy})
	require.NoError(t, err)

	raw, err := json.Marshal(g.ToData())
	require.NoError(t, err)
	var data game.GameData
	require.NoError(t, json.Unmarshal(raw, &data))
	back, err := game.Load(data, ladys())
	require.NoError(t, err)
	require.Equal(t, g.ToData(), back.ToData())

	_, err = apply(back, bo, "watch")
	require.ErrorIs(t, err, game.ErrWaiting, "the open ask survives")
	_, err = back.Answer(&game.AnswerInput{Key: "perception", Player: ana, Result: 6})
	require.NoError(t, err)
	require.NotContains(t, offered(t, back, ana, empty), "watch", "made-once survives")
	require.Equal(t, 2, score(t, back, "palm-uses", ana))
	_, err = back.Fold(&game.FoldInput{Player: cy})
	require.ErrorIs(t, err, game.ErrNotInGame, "the fold survives")
}

func TestLoadRefusesStateNoVerbCanProduce(t *testing.T) {
	fresh := func() game.GameData { return newGame(t, ladys(), ana, bo).ToData() }
	waiting := func() game.GameData {
		g := newGame(t, ladys(), ana, bo)
		_, err := apply(g, ana, "watch")
		require.NoError(t, err)
		return g.ToData()
	}
	cases := map[string]func(*game.GameData){
		"no players":        func(d *game.GameData) { d.Players = nil },
		"zero player":       func(d *game.GameData) { d.Players[0] = "" },
		"repeated player":   func(d *game.GameData) { d.Players[1] = d.Players[0] },
		"folded stranger":   func(d *game.GameData) { d.Folded = []core.EntityID{cy} },
		"folded twice":      func(d *game.GameData) { d.Folded = []core.EntityID{bo, bo} },
		"unknown score":     func(d *game.GameData) { d.Shared["nope"] = 1 },
		"missing shared":    func(d *game.GameData) { delete(d.Shared, "pot") },
		"shared per player": func(d *game.GameData) { d.Shared["watch"] = 1 },
		"missing player":    func(d *game.GameData) { delete(d.PerPlayer["watch"], bo) },
		"stranger's score":  func(d *game.GameData) { d.PerPlayer["watch"][cy] = 1 },
		"per-player shared": func(d *game.GameData) { d.PerPlayer["pot"] = map[core.EntityID]int{ana: 1, bo: 1} },
		"made unknown":      func(d *game.GameData) { d.Made = []MadeData{{Player: ana, Move: "nope"}} },
		"made not once":     func(d *game.GameData) { d.Made = []MadeData{{Player: ana, Move: "roll"}} },
		"made stranger":     func(d *game.GameData) { d.Made = []MadeData{{Player: cy, Move: "watch"}} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			d := fresh()
			mutate(&d)
			_, err := game.Load(d, ladys())
			require.ErrorIs(t, err, game.ErrInvalidData)
		})
	}
	asks := map[string]func(*game.GameData){
		"ask unknown move": func(d *game.GameData) { d.Ask.Move = "nope" },
		"ask wrong key":    func(d *game.GameData) { d.Ask.Key = "other" },
		"ask stranger":     func(d *game.GameData) { d.Ask.Player = cy },
		"ask not made":     func(d *game.GameData) { d.Made = nil },
		"ask folded":       func(d *game.GameData) { d.Folded = []core.EntityID{ana} },
	}
	for name, mutate := range asks {
		t.Run(name, func(t *testing.T) {
			d := waiting()
			require.NotNil(t, d.Ask, "positive first: the data holds an ask")
			mutate(&d)
			_, err := game.Load(d, ladys())
			require.ErrorIs(t, err, game.ErrInvalidData)
		})
	}

	_, err := game.Load(fresh(), game.Definition{Steps: []game.Step{{Word: "loop"}}})
	require.ErrorIs(t, err, game.ErrUnknownWord, "Load runs Check")
	_, err = game.Load(fresh(), ladys())
	require.NoError(t, err, "positive first")
}

func TestToDataIsACopy(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	d := g.ToData()
	d.Players[0] = "zed"
	d.PerPlayer["palm-uses"][ana] = 99
	d.Shared["pot"] = 99
	require.Equal(t, 3, score(t, g, "palm-uses", ana))
	require.Equal(t, 0, score(t, g, "pot", ana))
	require.Equal(t, []core.EntityID{ana, bo}, g.ToData().Players)
}

// MadeData is spelled out here so the cases above read as data.
type MadeData = game.MadeData

func TestVerbsAreAtomic(t *testing.T) {
	cases := []struct {
		name string
		call func(*game.Game) error
		want error
	}{
		{"Apply not offered", func(g *game.Game) error { _, e := apply(g, bo, "roll"); return e }, game.ErrNotOffered},
		{"Apply short of a count", func(g *game.Game) error {
			_, e := g.Apply(&game.ApplyInput{Player: ana, Active: ana, Move: "roll"})
			return e
		}, game.ErrInvalidData},
		{"Apply stranger", func(g *game.Game) error { _, e := apply(g, cy, "palm"); return e }, game.ErrNotInGame},
		{"Answer nothing open", func(g *game.Game) error {
			_, e := g.Answer(&game.AnswerInput{Key: "perception", Player: ana})
			return e
		}, game.ErrNoAsk},
		{"Add unknown", func(g *game.Game) error {
			_, e := g.Add(&game.AddInput{Score: "nope", Player: ana, Amount: 1})
			return e
		}, game.ErrBadDefinition},
		{"Fold stranger", func(g *game.Game) error { _, e := g.Fold(&game.FoldInput{Player: cy}); return e }, game.ErrNotInGame},
		{"Settle short of a total", func(g *game.Game) error {
			_, e := g.Settle(&game.SettleInput{Totals: map[core.EntityID]int{ana: 1}})
			return e
		}, game.ErrInvalidData},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := withPot(t, ladys(), 25, ana, bo)
			_, err := apply(g, ana, "palm") // something to lose if a refusal edits it
			require.NoError(t, err)
			before := g.ToData()
			require.ErrorIs(t, tc.call(g), tc.want)
			require.Equal(t, before, g.ToData())
		})
	}
}

func TestNilInputs(t *testing.T) {
	g := newGame(t, ladys(), ana, bo)
	before := g.ToData()
	cases := map[string]func() error{
		"Check":   func() error { return game.Check(nil) },
		"New":     func() error { _, e := game.New(nil); return e },
		"Offered": func() error { _, e := g.Offered(nil); return e },
		"Apply":   func() error { _, e := g.Apply(nil); return e },
		"Answer":  func() error { _, e := g.Answer(nil); return e },
		"Add":     func() error { _, e := g.Add(nil); return e },
		"Done":    func() error { _, e := g.Done(nil); return e },
		"Fold":    func() error { _, e := g.Fold(nil); return e },
		"Score":   func() error { _, e := g.Score(nil); return e },
		"Settle":  func() error { _, e := g.Settle(nil); return e },
	}
	for name, call := range cases {
		t.Run(name, func(t *testing.T) {
			require.ErrorIs(t, call(), game.ErrNilInput)
		})
	}
	require.Equal(t, before, g.ToData())
}

func TestTheModuleRequiresOnlyCore(t *testing.T) {
	// go.mod: core, the test library and its indirects, and nothing else.
	allowed := map[string]bool{
		"github.com/KirkDiggler/rpg-toolkit/core": true,
		"github.com/stretchr/testify":             true,
		"github.com/davecgh/go-spew":              true,
		"github.com/pmezard/go-difflib":           true,
		"gopkg.in/yaml.v3":                        true,
	}
	raw, err := os.ReadFile("go.mod")
	require.NoError(t, err)
	required := map[string]bool{}
	inBlock := false
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "require (":
			inBlock = true
			continue
		case line == ")":
			inBlock = false
			continue
		case strings.HasPrefix(line, "require "):
			line = strings.TrimPrefix(line, "require ")
		case !inBlock:
			continue
		}
		if f := strings.Fields(line); len(f) >= 2 {
			required[f[0]] = true
			require.True(t, allowed[f[0]], "play/game may require only core and the test library, go.mod has %q", f[0])
		}
	}
	require.True(t, required["github.com/KirkDiggler/rpg-toolkit/core"], "core is required")
	require.NotContains(t, string(raw), "replace")

	// non-test files: the standard library and core only.
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
		require.NoError(t, err)
		for _, imp := range parsed.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			first, _, _ := strings.Cut(path, "/")
			if !strings.Contains(first, ".") {
				continue // standard library
			}
			require.Equal(t, "github.com/KirkDiggler/rpg-toolkit/core", path, "%s imports %s", f, path)
		}
	}
}
