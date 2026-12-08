// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/game"
	"github.com/KirkDiggler/rpg-toolkit/play/pieces"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

func TestLadysFavorRulesCheck(t *testing.T) {
	// the positive first: the rules the table plays pass, so each refusal below
	// is the one change it makes and nothing else.
	require.NoError(t, ladysFavor().Check())

	tests := []struct {
		name   string
		break_ func(r *handplay.Rules)
		field  string
	}{
		{"a MoveVerbs naming no move", func(r *handplay.Rules) {
			r.Verbs[0].Move = "sprint"
		}, "Verbs[0].Move"},
		{"a From place the pieces lack", func(r *handplay.Rules) {
			r.Verbs[0].From = []string{"pocket"}
		}, "Verbs[0].From"},
		{"a To place the pieces lack", func(r *handplay.Rules) {
			r.Verbs[1].To = "table"
		}, "Verbs[1].To"},
		{"a Rest place the pieces lack", func(r *handplay.Rules) {
			r.Verbs[2].Rest = "discard"
		}, "Verbs[2].Rest"},
		{"an empty Kept", func(r *handplay.Rules) {
			r.Kept = ""
		}, "Kept"},
		{"a Kept place the pieces lack", func(r *handplay.Rules) {
			r.Kept = "purse"
		}, "Kept"},
		{"a move of a turns step with no verbs and no ask", func(r *handplay.Rules) {
			r.Verbs = r.Verbs[:1] // show, keep and palm lose theirs
		}, "show"},
		{"a verb the table does not know", func(r *handplay.Rules) {
			r.Verbs[0].Verb = "shuffle"
		}, "Verbs[0].Verb"},
		{"a move given two sets of verbs", func(r *handplay.Rules) {
			r.Verbs = append(r.Verbs, r.Verbs[0])
		}, "Verbs[4].Move"},
		{"a roll with no place to roll into", func(r *handplay.Rules) {
			r.Verbs[0].To = ""
		}, "Verbs[0].To"},
		{"a turn naming two places", func(r *handplay.Rules) {
			r.Verbs[3].From = []string{"cup", "showing"}
		}, "Verbs[3].From"},
		{"a negative AtLeast", func(r *handplay.Rules) {
			r.Verbs[2].AtLeast = -1
		}, "Verbs[2].AtLeast"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := ladysFavor() // fresh rules each time
			tc.break_(&r)
			err := r.Check()
			require.Error(t, err)
			assert.ErrorIs(t, err, handplay.ErrBadRules)
			assert.Contains(t, err.Error(), tc.field, "the refusal names the field")
		})
	}

	t.Run("the game's own refusal stays reachable", func(t *testing.T) {
		r := ladysFavor()
		r.Play.Winner = ""
		err := r.Check()
		require.Error(t, err)
		assert.ErrorIs(t, err, handplay.ErrBadRules)
		assert.ErrorIs(t, err, game.ErrBadDefinition)
	})

	t.Run("the pieces' own refusal stays reachable", func(t *testing.T) {
		r := ladysFavor()
		r.Pieces.Places[0].ID = ""
		err := r.Check()
		require.Error(t, err)
		assert.ErrorIs(t, err, handplay.ErrBadRules)
		assert.ErrorIs(t, err, pieces.ErrBadRules)
	})

	t.Run("New and Load check the rules", func(t *testing.T) {
		r := ladysFavor()
		r.Kept = ""
		_, err := handplay.New(&handplay.NewInput{Rules: r})
		assert.ErrorIs(t, err, handplay.ErrBadRules)
		_, err = handplay.Load(handplay.Data{}, r)
		assert.ErrorIs(t, err, handplay.ErrBadRules)
	})
}

func TestTheModuleImportsNoRulebookRoll(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	imported := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		parsed, err := parser.ParseFile(token.NewFileSet(), f, src, parser.ImportsOnly)
		require.NoError(t, err)
		for _, imp := range parsed.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			require.NoError(t, err)
			imported++
			for _, seg := range strings.Split(path, "/") {
				assert.NotContains(t, []string{"resolution", "checks", "character"}, seg, "%s imports %s", f, path)
			}
		}
	}
	assert.Positive(t, imported, "the files import something, so the scan read them")
}
