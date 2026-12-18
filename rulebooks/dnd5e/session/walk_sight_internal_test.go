// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

// Output parity alone cannot tell if reuse is missing, reset on every step,
// or held across a pace commit. The defer belongs outside the loop in walk,
// which returns at both a pace split and a reaction pause.
func TestWalkSightScope(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "move.go", nil, 0)
	require.NoError(t, err)
	var owners []string
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "BeginWalkSight" {
				owners = append(owners, fn.Name.Name)
				first, ok := fn.Body.List[0].(*ast.DeferStmt)
				require.True(t, ok, "open and defer cleanup before any early return")
				start, ok := first.Call.Fun.(*ast.CallExpr)
				require.True(t, ok, "defer the cleanup, not the start")
				require.Same(t, sel, start.Fun)
			}
			return true
		})
	}
	require.Equal(t, []string{"walk"}, owners)
}
