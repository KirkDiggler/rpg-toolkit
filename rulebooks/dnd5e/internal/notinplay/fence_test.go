// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package notinplay_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// importPath is this package's import path.
const importPath = "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/internal/notinplay"

// allowed are the non-test files that may import this package: the
// not-in-play list, which asks [notinplay.Unlisted]. Nothing else in
// production may, so an unlisting cannot be wired outside a test.
var allowed = map[string]bool{"features/not_in_play.go": true}

// The fence read from the files themselves: no non-test file anywhere
// under rulebooks/dnd5e (resolution, session and encounter included,
// though they are modules of their own: Go's internal rule is by path)
// imports this package, except the not-in-play list.
//
// What it does not do: it runs only when this module's tests run, and CI
// tests only the modules a PR touches (scripts/ci-modules.sh). A
// resolution-only or session-only PR that imports this package outside a
// test merges green, and the NEXT rulebook PR fails here. Unlist's panic
// does not cover that either: a nested module's tests run inside a test
// binary.
func TestOnlyTheListImportsThisPackageOutsideTests(t *testing.T) {
	root, err := filepath.Abs("../..")
	require.NoError(t, err)
	var found []string
	walked := map[string]bool{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if name := d.Name(); name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if rel, err := filepath.Rel(root, path); err == nil {
			walked[strings.SplitN(filepath.ToSlash(rel), "/", 2)[0]] = true
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			if p, _ := strconv.Unquote(spec.Path.Value); p == importPath {
				rel, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				found = append(found, filepath.ToSlash(rel))
			}
		}
		return nil
	})
	require.NoError(t, err)

	require.NotEmpty(t, found, "the not-in-play list imports this package: the walk saw it")
	for _, nested := range []string{"resolution", "session", "encounter"} {
		require.True(t, walked[nested], "the walk reads %s, a module of its own", nested)
	}
	for _, rel := range found {
		require.True(t, allowed[rel], "%s imports internal/notinplay outside a test: only a test may unlist a feature", rel)
	}
}
