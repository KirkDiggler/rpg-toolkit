// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combat

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
)

// populate makes one field non-empty whatever its kind: a map gets an entry, a
// slice an element, anything else its nonzero value of that type.
func populate(t *testing.T, f reflect.Value) {
	t.Helper()

	switch f.Kind() {
	case reflect.Map:
		f.Set(reflect.MakeMap(f.Type()))
		f.SetMapIndex(reflect.Zero(f.Type().Key()), reflect.ValueOf(1).Convert(f.Type().Elem()))
	case reflect.Slice:
		f.Set(reflect.MakeSlice(f.Type(), 1, 1))
	case reflect.Bool:
		f.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		f.SetInt(1)
	case reflect.String:
		f.SetString("x")
	case reflect.Pointer:
		f.Set(reflect.New(f.Type().Elem()))
	default:
		t.Fatalf("populate does not know how to fill a %s; teach it", f.Kind())
	}
}

// Every field of SpendProfile other than Pools touches the turn. The test walks
// the struct, so a field added tomorrow is covered the day it is added: it is
// treated as touching the turn, and a cost that names it with a pool is not
// payable out of a fight.
func TestEveryFieldOfASpendProfileButPoolsTouchesTheTurn(t *testing.T) {
	typ := reflect.TypeOf(SpendProfile{})

	pools := &SpendProfile{Pools: map[coreResources.ResourceKey]int{"coin": 1}}
	require.True(t, pools.namesOnlyPools(), "pools alone name only pools")
	require.False(t, (&SpendProfile{}).namesOnlyPools(), "a free cost names no pool")

	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		if name == "Pools" {
			continue
		}

		p := &SpendProfile{Pools: map[coreResources.ResourceKey]int{"coin": 1}}
		populate(t, reflect.ValueOf(p).Elem().Field(i))

		require.Falsef(t, p.namesOnlyPools(), "%s next to a pool touches the turn", name)
	}
}

// The rule is closed, not listed: whatever field a profile grows, the check
// reads it. onlyFieldSet is the whole predicate, shown here over a struct that
// has fields the real one does not.
func TestAFieldNobodyClassifiedIsTreatedAsTouchingTheTurn(t *testing.T) {
	type grown struct {
		Pools   map[string]int
		Slots   map[string]int
		Mystery map[string]int
		Flag    bool
		Names   []string
	}
	named := func(g grown) bool { return onlyFieldSet(reflect.ValueOf(g), "Pools") }

	require.True(t, named(grown{Pools: map[string]int{"coin": 1}}))
	require.True(t, named(grown{Pools: map[string]int{"coin": 1}, Slots: map[string]int{}}),
		"an empty map is nothing")

	require.False(t, named(grown{}), "no pool, nothing to pay")
	require.False(t, named(grown{Pools: map[string]int{"coin": 1}, Slots: map[string]int{"a": 1}}))
	require.False(t, named(grown{Pools: map[string]int{"coin": 1}, Mystery: map[string]int{"a": 1}}),
		"a field the rule never heard of")
	require.False(t, named(grown{Pools: map[string]int{"coin": 1}, Flag: true}), "a field of another kind")
	require.False(t, named(grown{Pools: map[string]int{"coin": 1}, Names: []string{"a"}}))
}

// A field nobody classified, set ALONE, is not a free cost: free is every field
// empty, not "every field I know about is empty". noFieldSet is the rule.
func TestAFieldNobodyClassifiedSetAloneIsNotFree(t *testing.T) {
	type grown struct {
		Pools   map[string]int
		Slots   map[string]int
		Mystery map[string]int
		Flag    bool
	}

	require.True(t, noFieldSet(reflect.ValueOf(grown{})), "nothing set is free")
	require.True(t, noFieldSet(reflect.ValueOf(grown{Slots: map[string]int{}})), "an empty map is nothing")
	require.False(t, noFieldSet(reflect.ValueOf(grown{Mystery: map[string]int{"a": 1}})))
	require.False(t, noFieldSet(reflect.ValueOf(grown{Flag: true})))
	require.False(t, noFieldSet(reflect.ValueOf(grown{Pools: map[string]int{"coin": 1}})))
}

// Every field of SpendProfile set alone is a cost: never free, and only Pools
// names pools only.
func TestEveryFieldOfASpendProfileSetAloneIsNotFree(t *testing.T) {
	typ := reflect.TypeOf(SpendProfile{})
	require.True(t, (&SpendProfile{}).movesNothing())

	for i := 0; i < typ.NumField(); i++ {
		p := &SpendProfile{}
		populate(t, reflect.ValueOf(p).Elem().Field(i))

		name := typ.Field(i).Name
		require.Falsef(t, p.movesNothing(), "%s alone is a cost, not a free action", name)
		require.Equalf(t, name == "Pools", p.namesOnlyPools(), "%s alone", name)
	}
}
