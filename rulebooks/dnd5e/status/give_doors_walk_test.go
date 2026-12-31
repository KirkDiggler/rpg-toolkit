// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

// Door: givingsIn, the walk TestEveryGivingAsksWhetherItsHolderCanHoldIt
// reads every function with. Each body below is a shape a giving can take;
// the walk sees every giving in it, wherever it sits, and counts it asked
// only when its own result is asked about, after it, by an ask whose answer
// is kept.
func TestTheGivingWalkSeesEveryGiving(t *testing.T) {
	for _, c := range []struct {
		name, body   string
		gives, blind bool
	}{
		{name: "asked", body: `given, err := g.Give(&status.GiveInput{ID: "x"})
			if err != nil { return err }
			if err := status.AnyoneCanHold(given.Status); err != nil { return err }`, gives: true},
		{name: "asked by Holdable", body: `given, _ := g.Give(in)
			return status.Holdable(given.Status, facts)`, gives: true},
		{name: "dropped", body: `_, _ = g.Give(&status.GiveInput{ID: "x"})`, gives: true, blind: true},
		{name: "a statement", body: `g.Give(in)`, gives: true, blind: true},
		{name: "a variable input", body: `in := &status.GiveInput{ID: "x"}
			_, _ = g.Give(in)`, gives: true, blind: true},
		{name: "an ask about another status", body: `given, _ := g.Give(in)
			_ = given
			return status.Holdable(other, facts)`, gives: true, blind: true},
		{name: "in an assigned closure", body: `f := func() { g.Give(in) }
			f()`, gives: true, blind: true},
		{name: "asked in a closure, given outside it", body: `given, _ := g.Give(in)
			f := func() error { return status.Holdable(given.Status, facts) }
			return f()`, gives: true},
		{name: "nested in another call on an assignment", body: `err := wrap(g.Give(in))
			return err`, gives: true, blind: true},
		{name: "an ask whose answer is thrown away", body: `given, _ := g.Give(in)
			_ = status.AnyoneCanHold(given.Status)`, gives: true, blind: true},
		{name: "an ask as a statement", body: `given, _ := g.Give(in)
			status.AnyoneCanHold(given.Status)`, gives: true, blind: true},
		{name: "a name reused after its ask", body: `given, _ := g.Give(a)
			if err := status.AnyoneCanHold(given.Status); err != nil { return err }
			given, _ = g.Give(b)
			return nil`, gives: true, blind: true},
		{name: "a name given again before it is asked", body: `given, _ := g.Give(a)
			given, _ = g.Give(b)
			return status.AnyoneCanHold(given.Status)`, gives: true, blind: true},
		{name: "an ask before its giving", body: `var given *status.GiveOutput
			if err := status.AnyoneCanHold(given.Status); err != nil { return err }
			given, _ = g.Give(b)
			return nil`, gives: true, blind: true},
		{name: "no giving", body: `return status.AnyoneCanHold(st)`},
	} {
		t.Run(c.name, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "walk.go", "package p\nfunc f() error {\n"+c.body+"\n}\n", 0)
			require.NoError(t, err)
			gives, blind := givingsIn(file.Decls[0].(*ast.FuncDecl).Body)
			require.Equal(t, c.gives, gives, "gives")
			require.Equal(t, c.blind, blind, "unasked")
		})
	}
}
