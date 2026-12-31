// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// landing is the one function of this package that puts a status on a
// holder: status.Held's Take, and its Give (rpg-project#2072).
const landing = "(*courier).takeStatus"

// Door: every landing of a status on a holder in this package. A creature
// given a status it cannot answer refuses every read of that question for
// as long as it holds it (a speed: every turn crossing of its holder's
// fight). So status.Held's Take and Give are called in one function,
// courier.takeStatus, and it asks status.Holdable before it lands
// anything: a new call to either anywhere else turns this red, and so does
// takeStatus no longer asking.
//
// Game.Give is not a landing: every call here builds a copy to read (a
// preview, a title, a check before a giving), and what is given lands
// through courier.give and takeStatus. Loading saved statuses
// (loadCourier) is not a giving either: a saved status is read back as it
// was given, and a read that cannot answer it is refused by the reader.
func TestEveryLandingAsksWhetherItsHolderCanHoldIt(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	var elsewhere []string
	landingAsks, landingFound := false, false
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		require.NoError(t, err)
		file, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
		require.NoError(t, err)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			name := landingFuncName(fn)
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := call.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				switch {
				case sel.Sel.Name == "Holdable" && name == landing:
					landingAsks = true
				case landsAStatus(sel.Sel.Name, call):
					if name == landing {
						landingFound = true
					} else {
						elsewhere = append(elsewhere, path+": "+name+" calls "+sel.Sel.Name)
					}
				}
				return true
			})
		}
	}
	require.Empty(t, elsewhere, "a status lands outside %s", landing)
	require.True(t, landingFound, "%s lands no status", landing)
	require.True(t, landingAsks, "%s does not ask status.Holdable", landing)
}

// landsAStatus is whether a call to name is status.Held's Take or Give: one
// argument, and for Give not a GiveInput (which is Game.Give, a copy to
// read).
func landsAStatus(name string, call *ast.CallExpr) bool {
	if len(call.Args) != 1 {
		return false
	}
	switch name {
	case "Take":
		return true
	case "Give":
		unary, ok := call.Args[0].(*ast.UnaryExpr)
		if !ok {
			return true
		}
		lit, ok := unary.X.(*ast.CompositeLit)
		if !ok {
			return true
		}
		sel, ok := lit.Type.(*ast.SelectorExpr)
		return !ok || sel.Sel.Name != "GiveInput"
	}
	return false
}

// landingFuncName is fn as landing names it: "f", or "(*T).f" for a method.
func landingFuncName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	if star, ok := fn.Recv.List[0].Type.(*ast.StarExpr); ok {
		if id, ok := star.X.(*ast.Ident); ok {
			return "(*" + id.Name + ")." + fn.Name.Name
		}
	}
	if id, ok := fn.Recv.List[0].Type.(*ast.Ident); ok {
		return "(" + id.Name + ")." + fn.Name.Name
	}
	return fn.Name.Name
}
