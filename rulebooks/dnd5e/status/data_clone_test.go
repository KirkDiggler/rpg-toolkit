// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"
)

// DataCloneSuite holds the one copy of a saved status ([Data.Clone]) to
// every field Data has, now and later: a field added to Data that the clone
// does not copy turns this suite red, rather than going missing from every
// sheet that keeps statuses (rpg-project#2073).
type DataCloneSuite struct{ suite.Suite }

func TestDataCloneSuite(t *testing.T) { suite.Run(t, new(DataCloneSuite)) }

// everyFieldSet is a Data with every field set to something not zero, by
// reflection, so a field nobody listed here is still set. A field of a kind
// this does not know how to fill fails the test, naming it.
func (s *DataCloneSuite) everyFieldSet() Data {
	var d Data
	v := reflect.ValueOf(&d).Elem()
	for i := range v.NumField() {
		f, name := v.Field(i), v.Type().Field(i).Name
		switch f.Kind() {
		case reflect.String:
			f.SetString("set-" + name)
		case reflect.Map:
			m := reflect.MakeMap(f.Type())
			key := reflect.ValueOf("k-" + name)
			var val reflect.Value
			switch f.Type().Elem().Kind() {
			case reflect.Int:
				val = reflect.ValueOf(3)
			case reflect.Interface:
				val = reflect.ValueOf(map[string]any{"inner": []any{"deep"}})
			default:
				s.FailNowf("unfilled field", "Data.%s: map of %s; teach this test to fill it", name, f.Type().Elem())
			}
			m.SetMapIndex(key, val)
			f.Set(m)
		case reflect.Slice:
			if f.Type().Elem().Kind() != reflect.String {
				s.FailNowf("unfilled field", "Data.%s: slice of %s; teach this test to fill it", name, f.Type().Elem())
			}
			f.Set(reflect.ValueOf([]string{"m-" + name}))
		default:
			s.FailNowf("unfilled field", "Data.%s: kind %s; teach this test to fill it", name, f.Kind())
		}
		s.Require().False(f.IsZero(), "Data.%s is set", name)
	}
	return d
}

// Every field is copied: the clone equals the original, field by field.
func (s *DataCloneSuite) TestTheCloneCopiesEveryField() {
	d := s.everyFieldSet()
	c := d.Clone()
	dv, cv := reflect.ValueOf(d), reflect.ValueOf(c)
	for i := range dv.NumField() {
		s.Equal(dv.Field(i).Interface(), cv.Field(i).Interface(), "Data.%s", dv.Type().Field(i).Name)
	}
}

// Nothing is shared: changing every map and slice of the clone, found by
// reflection and all the way down what they hold, leaves the original as
// it was. A map or slice field added to Data that the clone shares turns
// this red without anyone listing it here.
func (s *DataCloneSuite) TestTheCloneSharesNothing() {
	d := s.everyFieldSet()
	c := d.Clone()
	v := reflect.ValueOf(&c).Elem()
	for i := range v.NumField() {
		mutateInPlace(v.Field(i))
	}

	s.Equal(s.everyFieldSet(), d)
}

// mutateInPlace changes what v's maps and slices hold, in place, all the
// way down, so a container shared with another value changes there too.
// A map also gains a key. Strings and numbers held directly are left: they
// are copied, not shared.
func mutateInPlace(v reflect.Value) {
	if v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Map:
		for _, key := range v.MapKeys() {
			held := v.MapIndex(key)
			inner := held
			if inner.Kind() == reflect.Interface {
				inner = inner.Elem()
			}
			if inner.Kind() == reflect.Map || inner.Kind() == reflect.Slice {
				mutateInPlace(inner)
				continue
			}
			v.SetMapIndex(key, changed(held.Type(), inner))
		}
		v.SetMapIndex(reflect.ValueOf("added").Convert(v.Type().Key()), reflect.Zero(v.Type().Elem()))
	case reflect.Slice:
		for i := range v.Len() {
			el := v.Index(i)
			inner := el
			if inner.Kind() == reflect.Interface {
				inner = inner.Elem()
			}
			if inner.Kind() == reflect.Map || inner.Kind() == reflect.Slice {
				mutateInPlace(inner)
				continue
			}
			el.Set(changed(el.Type(), inner))
		}
	}
}

// changed is a value of type typ unlike inner: a string or a number
// changed, anything else its zero.
func changed(typ reflect.Type, inner reflect.Value) reflect.Value {
	switch inner.Kind() {
	case reflect.String:
		return reflect.ValueOf(inner.String() + "-changed").Convert(typ)
	case reflect.Int:
		return reflect.ValueOf(int(inner.Int()) + 96).Convert(typ)
	default:
		return reflect.Zero(typ)
	}
}

// CloneAll copies each, and an empty list comes back nil.
func (s *DataCloneSuite) TestCloneAllCopiesEachAndEmptyIsNil() {
	d := s.everyFieldSet()
	out := CloneAll([]Data{d, {ID: "plain"}})
	s.Equal([]Data{d, {ID: "plain"}}, out)
	s.Nil(CloneAll(nil))
	s.Nil(CloneAll([]Data{}))
}
