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

// Nothing is shared: changing the clone's maps and slices, all the way down
// what filled the holes, leaves the original as it was.
func (s *DataCloneSuite) TestTheCloneSharesNothing() {
	d := s.everyFieldSet()
	c := d.Clone()
	for _, v := range c.With {
		v.(map[string]any)["inner"].([]any)[0] = "changed"
	}
	c.With["new"] = 1
	for k := range c.Have {
		c.Have[k] = 99
	}
	c.Marks[0] = "changed"

	s.Equal(s.everyFieldSet(), d)
}

// CloneAll copies each, and an empty list comes back nil.
func (s *DataCloneSuite) TestCloneAllCopiesEachAndEmptyIsNil() {
	d := s.everyFieldSet()
	out := CloneAll([]Data{d, {ID: "plain"}})
	s.Equal([]Data{d, {ID: "plain"}}, out)
	s.Nil(CloneAll(nil))
	s.Nil(CloneAll([]Data{}))
}
