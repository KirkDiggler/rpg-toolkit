// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// legacyHoldingPaths are the packages a sheet's held facts were read from
// before every sheet was read through its statuses: the conditions package
// and the monster traits package. Matched by import PATH, so an alias cannot
// walk one in under another name.
var legacyHoldingPaths = map[string]bool{
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions":    true,
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monstertraits": true,
}

// TestNoSheetIsReadByConditions is the condition-read audit, kept as a pin:
// every sheet this module reads, it reads through its statuses over the
// verb's game, so no non-test file imports either package a held fact used
// to be read from. A file that grew one back would be a second reading of a
// member beside the statuses one, which is the split the flip closed.
//
// Non-test files only, for the reason TestSessionConstructsNoCheck gives:
// fixtures may still build stored conditions to prove they are ignored.
func TestNoSheetIsReadByConditions(t *testing.T) {
	var reached []string
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "testdata") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		reached = append(reached, legacyHoldingImportsOf(t, path)...)
		return nil
	})
	require.NoError(t, err)
	require.Empty(t, reached,
		"a non-test file imports a package a sheet's held facts used to be read from. "+
			"Every member is read through its statuses over the verb's game")
}

// TestTheConditionReadEscapeIsCaught runs the pin over the shape it refuses,
// through an alias, and over a file that imports neither package.
func TestTheConditionReadEscapeIsCaught(t *testing.T) {
	dir := t.TempDir()
	for path := range legacyHoldingPaths {
		aliased := filepath.Join(dir, "aliased.go")
		require.NoError(t, os.WriteFile(aliased, []byte("package session\n\nimport held "+strconv.Quote(path)+"\n\nvar _ = held.X\n"), 0o600))
		require.NotEmpty(t, legacyHoldingImportsOf(t, aliased), "%s through an alias is caught", path)
	}
	clean := filepath.Join(dir, "clean.go")
	require.NoError(t, os.WriteFile(clean, []byte("package session\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n"), 0o600))
	require.Empty(t, legacyHoldingImportsOf(t, clean), "a file importing neither passes")
}

// legacyHoldingImportsOf reports each import in path of a package in
// legacyHoldingPaths, by position.
func legacyHoldingImportsOf(t *testing.T, path string) []string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	require.NoError(t, err)
	var reached []string
	for _, spec := range file.Imports {
		imported, err := strconv.Unquote(spec.Path.Value)
		require.NoError(t, err)
		if legacyHoldingPaths[imported] {
			reached = append(reached, fset.Position(spec.Pos()).String()+": "+imported)
		}
	}
	return reached
}
