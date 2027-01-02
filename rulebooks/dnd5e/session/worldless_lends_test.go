// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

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

// worldlessRolls are resolution's inputs for a roll made outside Resolve,
// each of which takes the verb's encounter as Live (rpg-toolkit#3329), and
// the short rest, which reads it to know who is the singer's ally (Kirk's
// call 27a x1, rpg-toolkit#3333): lent nothing, the song reaches the singer
// alone.
var worldlessRolls = map[string]bool{
	"CheckInput": true, "CheckResumeInput": true, "SkillRollInput": true,
	"SaveRollInput": true, "DeathSaveInput": true, "ShortRestInput": true,
}

// TestEveryWorldlessRollIsLentTheEncounter: every place this package builds
// one of resolution's worldless roll inputs sets its Live field in the
// literal to liveWorld(...), so a roll staged without the encounter cannot be added quietly:
// lent nothing, the rules do not know who is whose ally, and an ally's roll
// tells a bystander's status a false refusal (the Cutting Words false
// alarm). It reads the package's own source, as the seam guards do; each
// site lends [liveWorld] of its scope. It also fails if no site is found, so
// a rename of the inputs cannot pass it by finding nothing.
func TestEveryWorldlessRollIsLentTheEncounter(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)
	fset := token.NewFileSet()
	var sites, missing []string
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		require.NoError(t, err)
		file, err := parser.ParseFile(fset, name, src, 0)
		require.NoError(t, err)
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			sel, ok := lit.Type.(*ast.SelectorExpr)
			if !ok || !worldlessRolls[sel.Sel.Name] {
				return true
			}
			if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "resolution" {
				return true
			}
			site := fset.Position(lit.Pos()).String() + " " + sel.Sel.Name
			sites = append(sites, site)
			lent := false
			for _, elt := range lit.Elts {
				if kv, ok := elt.(*ast.KeyValueExpr); ok {
					key, ok := kv.Key.(*ast.Ident)
					if !ok || key.Name != "Live" {
						continue
					}
					// Lent through the one helper that never lends a typed nil.
					if call, ok := kv.Value.(*ast.CallExpr); ok {
						if fn, ok := call.Fun.(*ast.Ident); ok && fn.Name == "liveWorld" {
							lent = true
						}
					}
				}
			}
			if !lent {
				missing = append(missing, site)
			}
			return true
		})
	}
	require.NotEmpty(t, sites, "no worldless roll found: the inputs were renamed and this guard reads nothing")
	require.Empty(t, missing, "a worldless roll staged without its encounter (Live): %v", missing)
}
