// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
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
// takeStatus landing anything it does not ask about (the same expression
// passed to Holdable and to Take).
//
// The walk is every call in every function body, closures and calls nested
// in other calls' arguments included, so a landing cannot hide in either.
// What it cannot see:
//
//   - a Take or Give reached through a method value (f := held.Take);
//   - a status written onto a holder without either call: an append to a
//     held list, or a sheet's statuses set directly (status.Data written
//     back by a door that is not a giving). It watches calls, not writes.
//
// Game.Give called with anything but a GiveInput literal reads as a
// landing: a false red.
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
	asked, landed := map[string]bool{}, map[string]bool{}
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
				case sel.Sel.Name == "Holdable" && name == landing && len(call.Args) > 0:
					asked[types.ExprString(call.Args[0])] = true
				case landsAStatus(sel.Sel.Name, call):
					if name == landing {
						landed[types.ExprString(call.Args[0])] = true
					} else {
						elsewhere = append(elsewhere, path+": "+name+" calls "+sel.Sel.Name)
					}
				}
				return true
			})
		}
	}
	require.Empty(t, elsewhere, "a status lands outside %s", landing)
	require.NotEmpty(t, landed, "%s lands no status", landing)
	for what := range landed {
		require.True(t, asked[what], "%s lands %s without asking status.Holdable about it", landing, what)
	}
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
