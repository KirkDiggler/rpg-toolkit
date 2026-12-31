// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// notAsked is every function of this module that gives a status
// ([status.Game.Give]) without asking whether its holder can hold it
// ([status.Holdable], [status.AnyoneCanHold]), and why it need not: each
// is not a giving to a creature, or gives what its holder holds by
// construction, pinned by a sweep.
var notAsked = map[string]string{
	"status.(*Game).load": "a load, not a giving: a saved status is read back as it was given, " +
		"and a read that cannot answer it is the reader's to refuse",
	"character.giveStatuses": "a class, subclass, race or fighting-style row, given to a character of that row: " +
		"TestEveryRowsStatusIsHoldableByTheCharacterItIsGivenTo sweeps every row at every level",
	"monsters.mustGive": "the monster catalog, code given to its own monsters: " +
		"TestEveryCatalogMonsterCanHoldWhatItHolds sweeps every monster",
}

// Door: every status giving in this module (rpg-project#2072). A status a
// holder cannot answer, given, refuses every read of the question it
// answers for as long as it is held (a speed: every turn crossing of its
// holder's fight). So every function that calls Game.Give asks Holdable
// or AnyoneCanHold, or is in notAsked with its reason. A new giving that
// asks neither turns this red; so does a notAsked entry no giving needs.
func TestEveryGivingAsksWhetherItsHolderCanHoldIt(t *testing.T) {
	root, err := filepath.Abs("..")
	require.NoError(t, err)
	found := map[string]bool{}
	var unasked []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root {
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir // another module, with its own guard
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			gives, asks := false, false
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch name := calledName(call); name {
				case "Holdable", "AnyoneCanHold":
					asks = true
				case "Give":
					gives = gives || givesAStatus(call)
				}
				return true
			})
			if !gives {
				continue
			}
			name := file.Name.Name + "." + funcName(fn)
			found[name] = true
			if _, excused := notAsked[name]; !asks && !excused {
				rel, _ := filepath.Rel(root, path)
				unasked = append(unasked, name+" ("+rel+")")
			}
		}
		return nil
	})
	require.NoError(t, err)
	require.Empty(t, unasked, "each gives a status without asking Holdable or AnyoneCanHold, and is not in notAsked")
	for name := range notAsked {
		require.True(t, found[name], "notAsked names %s, which gives no status", name)
	}
}

// calledName is the name a call calls: f for f(), x.f() alike.
func calledName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}

// givesAStatus is whether a call to some Give passes a GiveInput: a status
// giving, not another type's Give.
func givesAStatus(call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	unary, ok := call.Args[0].(*ast.UnaryExpr)
	if !ok {
		return false
	}
	lit, ok := unary.X.(*ast.CompositeLit)
	if !ok {
		return false
	}
	switch typ := lit.Type.(type) {
	case *ast.Ident:
		return typ.Name == "GiveInput"
	case *ast.SelectorExpr:
		return typ.Sel.Name == "GiveInput"
	}
	return false
}

// funcName is fn as notAsked names it: "f", or "(*T).f" for a method.
func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	switch typ := fn.Recv.List[0].Type.(type) {
	case *ast.StarExpr:
		if id, ok := typ.X.(*ast.Ident); ok {
			return "(*" + id.Name + ")." + fn.Name.Name
		}
	case *ast.Ident:
		return "(" + typ.Name + ")." + fn.Name.Name
	}
	return fn.Name.Name
}
