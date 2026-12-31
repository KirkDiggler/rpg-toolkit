// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package actions_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// The clones walk every field (rpg-project#2072, review 6576947869): a
// field a clone forgets is a price that reaches its door changed with no
// error. A Dash's cost cloned without GrantsInSpeeds charges its ki and
// bonus action and banks nothing. These tests fill every exported field
// of the type by reflection, so a field added tomorrow is covered the day
// it is added: the clone must equal what it copied, and changing every
// field of the clone must leave the original as it was.

// fillDepth bounds the walk: a type that holds itself (a sequence of
// definitions) is filled this deep and no deeper.
const fillDepth = 12

// fill makes every settable field of v non-empty, recursively: a pointer
// gets a value, a slice one element, a map one entry, a struct each field,
// a scalar its nonzero value.
func fill(t *testing.T, v reflect.Value, depth int) {
	t.Helper()
	if depth > fillDepth || !v.CanSet() {
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(t, v.Elem(), depth+1)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			fill(t, v.Field(i), depth+1)
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(t, v.Index(0), depth+1)
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		key := reflect.New(v.Type().Key()).Elem()
		fill(t, key, depth+1)
		value := reflect.New(v.Type().Elem()).Elem()
		fill(t, value, depth+1)
		v.SetMapIndex(key, value)
	case reflect.Interface:
		if reflect.TypeOf(1).Implements(v.Type()) {
			v.Set(reflect.ValueOf(1))
		}
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1)
	case reflect.String:
		v.SetString("x")
	default:
		t.Fatalf("fill does not know how to fill a %s (%s); teach it", v.Kind(), v.Type())
	}
}

// change changes every value reachable through v in place: what a clone
// shares with its original, the original sees.
func change(t *testing.T, v reflect.Value) {
	t.Helper()
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			change(t, v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).CanSet() {
				change(t, v.Field(i))
			}
		}
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			change(t, v.Index(i))
		}
	case reflect.Map:
		for _, key := range v.MapKeys() {
			value := reflect.New(v.Type().Elem()).Elem()
			value.Set(v.MapIndex(key))
			change(t, value)
			v.SetMapIndex(key, value)
		}
	case reflect.Interface:
		if !v.IsNil() && reflect.TypeOf(2).Implements(v.Type()) && v.CanSet() {
			v.Set(reflect.ValueOf(2))
		}
	case reflect.Bool:
		if v.CanSet() {
			v.SetBool(!v.Bool())
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.CanSet() {
			v.SetInt(v.Int() + 1)
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.CanSet() {
			v.SetUint(v.Uint() + 1)
		}
	case reflect.Float32, reflect.Float64:
		if v.CanSet() {
			v.SetFloat(v.Float() + 1)
		}
	case reflect.String:
		if v.CanSet() {
			v.SetString(v.String() + "!")
		}
	}
}

// filled is a T with every field filled.
func filled[T any](t *testing.T) T {
	t.Helper()
	var out T
	fill(t, reflect.ValueOf(&out).Elem(), 0)
	return out
}

// Door: CloneSpendProfile. A price with every field filled clones equal,
// and changing every field of the clone leaves the original as it was.
func TestCloneSpendProfileCarriesEveryField(t *testing.T) {
	original := filled[combat.SpendProfile](t)
	again := filled[combat.SpendProfile](t)

	clone := combatActions.CloneSpendProfile(&original)

	require.Equal(t, &original, clone, "the clone carries every field")
	change(t, reflect.ValueOf(clone).Elem())
	require.Equal(t, again, original, "the clone shares nothing with the original")
	require.Nil(t, combatActions.CloneSpendProfile(nil))
}

// Door: Definition.Clone. A definition with every field filled, down
// through its cost, attack, cast, effect and sequence, clones equal, and
// changing every field of the clone leaves the original as it was.
func TestDefinitionCloneCarriesEveryField(t *testing.T) {
	original := filled[combatActions.Definition](t)
	again := filled[combatActions.Definition](t)

	clone := original.Clone()

	require.Equal(t, original, clone, "the clone carries every field")
	change(t, reflect.ValueOf(&clone).Elem())
	require.Equal(t, again, original, "the clone shares nothing with the original")
}
