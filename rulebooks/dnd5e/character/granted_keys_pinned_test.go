// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestEveryGrantedKeyIsItsCapacitysKey pins every GrantedActionKey
// constant in this package to a capacity's own key: each is written
// GrantedActionKey(combat.CapacityX), never a string, and no two name the
// same capacity. The constants are what the ability bridge reads and
// writes (action_economy.go), and the ledger files a capacity under its own
// name (TestEveryCapacityIsFiledUnderItsOwnName): a constant respelled to a
// string of its own would be a drawer nothing banks into (rpg-toolkit#3258's
// review). It reads the package's files, so a constant added later is held
// too, not only the ones named here.
func TestEveryGrantedKeyIsItsCapacitysKey(t *testing.T) {
	files, err := filepath.Glob("*.go")
	require.NoError(t, err)

	capacities := map[string]string{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		require.NoError(t, err)
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				value := spec.(*ast.ValueSpec)
				for i, name := range value.Names {
					if !keyedAsGranted(value, i) {
						continue
					}
					capacity := capacityConverted(value, i)
					require.NotEmpty(t, capacity,
						"%s (%s) is written GrantedActionKey(combat.CapacityX), a capacity's own key", name.Name, file)
					for other, held := range capacities {
						require.NotEqual(t, held, capacity, "%s and %s both name %s", name.Name, other, capacity)
					}
					capacities[name.Name] = capacity
				}
			}
		}
	}
	require.Contains(t, capacities, "GrantedFlurryStrikes", "the walk read the package's Granted keys")
	for name, capacity := range capacities {
		said, named := grantedNames[name]
		require.True(t, named, "%s is a new Granted key: say here which capacity its name says", name)
		require.Equal(t, said, capacity, "%s converts the capacity its name says", name)
	}
}

// grantedNames is the capacity each Granted key's NAME says: a key that
// converts another capacity (off-hand and flurry swapped) passes every
// ledger round trip and files the bridge's count in the wrong drawer
// (rpg-toolkit#3261's review).
var grantedNames = map[string]string{
	"GrantedAttacks":            "CapacityAttack",
	"GrantedOffHandStrikes":     "CapacityOffHandAttack",
	"GrantedFlurryStrikes":      "CapacityFlurryStrike",
	"GrantedMartialArtsBonus":   "CapacityMartialArtsBonusAttack",
	"GrantedDeathSaves":         "CapacityDeathSave",
	"GrantedObjectInteractions": "CapacityObjectInteraction",
}

// keyedAsGranted reports whether the i-th name in spec is a GrantedActionKey
// constant: typed so, or converted to it.
func keyedAsGranted(spec *ast.ValueSpec, i int) bool {
	if ident, ok := spec.Type.(*ast.Ident); ok && ident.Name == "GrantedActionKey" {
		return true
	}
	if i >= len(spec.Values) {
		return false
	}
	call, ok := spec.Values[i].(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, ok := call.Fun.(*ast.Ident)
	return ok && fn.Name == "GrantedActionKey"
}

// capacityConverted is the combat.CapacityX the i-th value converts, or
// empty when it is written any other way.
func capacityConverted(spec *ast.ValueSpec, i int) string {
	if spec.Type != nil || i >= len(spec.Values) {
		return ""
	}
	call, ok := spec.Values[i].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return ""
	}
	sel, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "combat" || !strings.HasPrefix(sel.Sel.Name, "Capacity") {
		return ""
	}
	return sel.Sel.Name
}
