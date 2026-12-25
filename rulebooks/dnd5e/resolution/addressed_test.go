// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"reflect"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// addressed_test.go is the guard that every member-addressed ending or
// removal an output carries names a participant: encounter refuses a
// removal addressed to "no such member", and a place is no member (its
// endings are [PlaceEnded]).

// conditionAddressType is the member address every ending and removal
// carries.
var conditionAddressType = reflect.TypeOf(encounter.ConditionAddress{})

// strangersAddressed is every member-addressed ending or removal on out
// (any output: its outcome, its acts, its concentration breaks' Removed,
// a boundary's or a walk's or a sequence's lists) whose member is not one
// of cast, each named by its path. The sheets written back are skipped.
func strangersAddressed(out any, cast []Participant) []string {
	members := map[string]bool{}
	for _, p := range cast {
		members[p.ID()] = true
	}
	v := reflect.ValueOf(out)
	if v.Kind() != reflect.Pointer || v.IsNil() {
		return nil
	}
	v = v.Elem()
	var problems []string
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		switch f.Name {
		case "World", "DirtyCharacter", "DirtyCharacters", "DirtyMonsters", "DirtyPlaces", "Character":
			continue
		}
		if f.IsExported() {
			walkAddressed(v.Field(i), v.Type().Name()+"."+f.Name, members, map[uintptr]bool{}, &problems)
		}
	}
	return problems
}

// walkAddressed checks v at path and everything it holds.
func walkAddressed(v reflect.Value, path string, members map[string]bool, seen map[uintptr]bool, problems *[]string) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		walkAddressed(v.Elem(), path, members, seen, problems)
	case reflect.Interface:
		if !v.IsNil() {
			walkAddressed(v.Elem(), path, members, seen, problems)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walkAddressed(v.Index(i), fmt.Sprintf("%s[%d]", path, i), members, seen, problems)
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			walkAddressed(iter.Value(), fmt.Sprintf("%s[%v]", path, iter.Key()), members, seen, problems)
		}
	case reflect.Struct:
		if v.Type() == conditionAddressType {
			if id := string(v.Interface().(encounter.ConditionAddress).MemberID); id != "" && !members[id] {
				*problems = append(*problems, fmt.Sprintf("%s: addressed to %q, who is no participant", path, id))
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				walkAddressed(v.Field(i), path+"."+v.Type().Field(i).Name, members, seen, problems)
			}
		}
	}
}
