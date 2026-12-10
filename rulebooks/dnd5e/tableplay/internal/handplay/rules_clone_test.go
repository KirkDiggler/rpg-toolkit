// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package handplay_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// fill gives every slice, map and pointer reachable from v one non-empty entry, so
// a copy that forgets one shows. A reflection walk, in the test only: a field
// added to Rules later is filled, scribbled on and compared without an edit here.
func fill(v reflect.Value, depth int) {
	switch v.Kind() {
	case reflect.Slice:
		if depth > 3 { // steps hold steps: the walk goes three deep, and no deeper
			return
		}
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(v.Index(0), depth+1)
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		k, e := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		fill(k, depth+1)
		fill(e, depth+1)
		m.SetMapIndex(k, e)
		v.Set(m)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), depth+1)
	case reflect.String:
		v.SetString("s")
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(1)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanSet() {
				fill(v.Field(i), depth)
			}
		}
	}
}

// scribble changes every value reachable from v through a slice, map or pointer.
func scribble(v reflect.Value) {
	switch v.Kind() {
	case reflect.Slice:
		for i := range v.Len() {
			scribble(v.Index(i))
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			e := reflect.New(v.Type().Elem()).Elem()
			e.Set(v.MapIndex(k))
			scribble(e)
			v.SetMapIndex(k, e)
		}
	case reflect.Pointer:
		if !v.IsNil() {
			scribble(v.Elem())
		}
	case reflect.String:
		v.SetString(v.String() + "!")
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(v.Int() + 1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(v.Uint() + 1)
	case reflect.Bool:
		v.SetBool(!v.Bool())
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanSet() {
				scribble(v.Field(i))
			}
		}
	}
}

func filled() handplay.Rules {
	var r handplay.Rules
	fill(reflect.ValueOf(&r).Elem(), 0)

	return r
}

// A clone shares nothing with the rules it was made from: whatever is written
// through the clone's slices, maps and pointers, the original reads as it was.
func TestACloneSharesNothingWithTheRulesItCameFrom(t *testing.T) {
	original := filled()
	require.NotEmpty(t, original.Verbs, "positive first: the walk filled the verbs")
	require.NotEmpty(t, original.Verbs[0].Faces, "and the faces of a turn")
	require.NotEmpty(t, original.Verbs[0].From)
	require.NotEmpty(t, original.Pieces.Sources[0].Faces[0].Marks)
	require.NotEmpty(t, original.Play.Moves[0].Ask.Body)

	clone := original.Clone()
	require.Equal(t, filled(), clone, "positive first: the clone equals what it was made from")
	scribble(reflect.ValueOf(&clone).Elem())
	require.NotEqual(t, filled(), clone, "the scribble reached the clone")
	require.Equal(t, filled(), original, "and none of it reached the rules the clone was made from")
}
