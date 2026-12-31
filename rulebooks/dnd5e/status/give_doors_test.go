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
			gives, blind := givingsIn(fn.Body)
			if !gives {
				continue
			}
			name := file.Name.Name + "." + funcName(fn)
			found[name] = true
			if _, excused := notAsked[name]; blind && !excused {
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

// givingsIn is whether body gives a status, and whether any giving in it
// goes unasked. It walks every call in body, closures and calls nested in
// other calls' arguments included, the way resolution's landing guard
// walks.
//
// A giving is any call to a method Give with one argument, whatever that
// argument is (a literal GiveInput, a variable, a helper's result): in this
// module only Game.Give is called so. It is asked when its result is
// assigned straight to a name and, after it and before that name is next
// given to, Holdable or AnyoneCanHold is called on a value read from that
// name (given.Status) with its answer kept: an ask that is a statement of
// its own, or assigned only to _, is no ask. Every other giving is unasked:
// dropped, nested in another call, asked about through another name, or
// asked about before it was given.
//
// What it cannot see: Game.Give called through a method or function value
// (give := g.Give; give(in)), which is no call to a method Give.
// An ask through the giving's result copied to another name first reads
// as unasked: a false red.
func givingsIn(body *ast.BlockStmt) (gives, unasked bool) {
	discarded := map[*ast.CallExpr]bool{}
	direct := map[*ast.CallExpr]string{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ExprStmt:
			if call, ok := n.X.(*ast.CallExpr); ok {
				discarded[call] = true
			}
		case *ast.AssignStmt:
			blank := true
			for _, lhs := range n.Lhs {
				if id, ok := lhs.(*ast.Ident); !ok || id.Name != "_" {
					blank = false
				}
			}
			for _, rhs := range n.Rhs {
				call, ok := rhs.(*ast.CallExpr)
				if !ok {
					continue
				}
				if blank {
					discarded[call] = true
				}
				if id, ok := n.Lhs[0].(*ast.Ident); ok && id.Name != "_" && len(n.Rhs) == 1 && isGiving(call) {
					direct[call] = id.Name
				}
			}
		}
		return true
	})
	asks := map[string][]token.Pos{}
	givenTo := map[string][]token.Pos{}
	var givings []*ast.CallExpr
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name := calledName(call); (name == "Holdable" || name == "AnyoneCanHold") && len(call.Args) > 0 && !discarded[call] {
			if root := rootName(call.Args[0]); root != "" {
				asks[root] = append(asks[root], call.Pos())
			}
		}
		if isGiving(call) {
			givings = append(givings, call)
			if name, ok := direct[call]; ok {
				givenTo[name] = append(givenTo[name], call.Pos())
			}
		}
		return true
	})
	for _, call := range givings {
		gives = true
		name, ok := direct[call]
		if !ok || !askedBetween(asks[name], call.Pos(), nextAfter(givenTo[name], call.Pos())) {
			unasked = true
		}
	}
	return gives, unasked
}

// nextAfter is the first of at after pos, or token.NoPos for none.
func nextAfter(at []token.Pos, pos token.Pos) token.Pos {
	next := token.NoPos
	for _, p := range at {
		if p > pos && (next == token.NoPos || p < next) {
			next = p
		}
	}
	return next
}

// askedBetween is whether any of asks lies after from and, when until is
// set, before it.
func askedBetween(asks []token.Pos, from, until token.Pos) bool {
	for _, p := range asks {
		if p > from && (until == token.NoPos || p < until) {
			return true
		}
	}
	return false
}

// isGiving is whether call is a method Give with one argument.
func isGiving(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Give" && len(call.Args) == 1
}

// rootName is the name an expression reads from: given for given.Status,
// st for st; "" for anything else.
func rootName(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return ""
		}
	}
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
