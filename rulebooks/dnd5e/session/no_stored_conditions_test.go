// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// storedConditionsOwners are the sheet types whose Conditions field held
// condition blobs before every sheet held statuses. The root refuses a sheet
// that holds one (a strict load's ErrHoldsCondition) and drops it on a
// lenient load, so the field is to go.
var storedConditionsOwners = map[string]bool{
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character.Data": true,
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster.Data":   true,
}

const sessionPackage = "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"

// TestNoFileNamesTheStoredConditionsField is the guard beside
// TestNoSheetIsReadByConditions: no file of this module, test files
// included, names character.Data.Conditions or monster.Data.Conditions,
// read or written. A fixture that set it would build a sheet the root
// refuses or silently empties; a reader of it would read nothing.
//
// Matched by TYPE, not by name: the package is type-checked (over the build's
// own export data, `go list -export`), so encounter.ConditionSet.Conditions
// and every other field called Conditions pass, and an alias or a pointer
// cannot hide the field.
func TestNoFileNamesTheStoredConditionsField(t *testing.T) {
	exports, internal, external := sessionBuild(t)

	named := storedConditionsUses(t, exports, "session", internal)
	exports[sessionPackage] = exports[sessionPackage+" [test]"]
	named = append(named, storedConditionsUses(t, exports, "session_test", external)...)

	require.Empty(t, named,
		"a file names a sheet's stored Conditions; every sheet holds statuses, and the root refuses or drops conditions")
}

// TestTheStoredConditionsEscapeIsCaught runs the guard over the shapes it
// refuses (a read, a write, a composite literal, through a pointer and an
// alias) and over a file naming another Conditions field.
func TestTheStoredConditionsEscapeIsCaught(t *testing.T) {
	exports, _, _ := sessionBuild(t)
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
		return path
	}
	caught := write("caught.go", `package probe

import (
	held "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
)

func probe(sheet *held.Data) int {
	sheet.Conditions = nil
	block := monster.Data{Conditions: nil}
	return len(sheet.Conditions) + len(block.Conditions)
}
`)
	require.Len(t, storedConditionsUses(t, exports, "probe", []string{caught}), 4,
		"a write, a literal key and two reads are each caught")

	clean := write("clean.go", `package probe

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"

func probe(set encounter.ConditionSet) int { return len(set.Conditions) }
`)
	require.Empty(t, storedConditionsUses(t, exports, "probe", []string{clean}),
		"another type's Conditions field passes")
}

// sessionBuild lists this package's build: the export data of every
// dependency by import path (the package's own test variant under
// sessionPackage+" [test]"), and the files of the internal and external
// test packages.
func sessionBuild(t *testing.T) (exports map[string]string, internal, external []string) {
	t.Helper()
	out, err := exec.Command("go", "list", "-deps", "-export", "-test", "-json", ".").Output()
	require.NoError(t, err)
	exports = map[string]string{}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for {
		var p struct {
			ImportPath string
			Dir        string
			Export     string
			GoFiles    []string
		}
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			break
		} else {
			require.NoError(t, err)
		}
		files := make([]string, 0, len(p.GoFiles))
		for _, f := range p.GoFiles {
			files = append(files, filepath.Join(p.Dir, f))
		}
		switch path, variant, _ := strings.Cut(p.ImportPath, " ["); {
		case variant != "" && path == sessionPackage:
			exports[sessionPackage+" [test]"] = p.Export
			internal = files
		case variant != "" && path == sessionPackage+"_test":
			external = files
		case variant == "":
			if _, seen := exports[path]; !seen {
				exports[path] = p.Export
			}
		}
	}
	require.NotEmpty(t, internal, "the internal test package is listed")
	require.NotEmpty(t, external, "the external test package is listed")
	return exports, internal, external
}

// storedConditionsUses type-checks files as one package over exports and
// reports, by position, every selector of and composite-literal key on a
// stored Conditions field ([storedConditionsOwners]).
func storedConditionsUses(t *testing.T, exports map[string]string, name string, files []string) []string {
	t.Helper()
	fset := token.NewFileSet()
	parsed := make([]*ast.File, 0, len(files))
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, 0)
		require.NoError(t, err)
		parsed = append(parsed, file)
	}
	info := &types.Info{
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Types:      map[ast.Expr]types.TypeAndValue{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		export, ok := exports[path]
		if !ok || export == "" {
			return nil, errors.New("no export data for " + path)
		}
		return os.Open(export)
	})}
	_, err := conf.Check(name, fset, parsed, info)
	require.NoError(t, err, "the package type-checks")

	owned := func(typ types.Type) bool {
		if ptr, ok := typ.(*types.Pointer); ok {
			typ = ptr.Elem()
		}
		named, ok := typ.(*types.Named)
		return ok && named.Obj().Pkg() != nil && storedConditionsOwners[named.Obj().Pkg().Path()+"."+named.Obj().Name()]
	}
	var uses []string
	for _, file := range parsed {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.SelectorExpr:
				if sel, ok := info.Selections[n]; ok && n.Sel.Name == "Conditions" && owned(sel.Recv()) {
					uses = append(uses, fset.Position(n.Sel.Pos()).String())
				}
			case *ast.CompositeLit:
				if tv, ok := info.Types[n]; ok && owned(tv.Type) {
					for _, elt := range n.Elts {
						if kv, ok := elt.(*ast.KeyValueExpr); ok {
							if key, ok := kv.Key.(*ast.Ident); ok && key.Name == "Conditions" {
								uses = append(uses, fset.Position(key.Pos()).String())
							}
						}
					}
				}
			}
			return true
		})
	}
	return uses
}
