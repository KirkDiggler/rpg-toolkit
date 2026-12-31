// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
)

// The law (rpg-project#2015): every giving a call makes is told once in
// what the call returns. TestMain sets [tellingWitness] for the whole
// suite, so every Resolve, long rest and short rest any test runs is held
// to it, and a door that forgets to tell a giving, or tells one twice,
// fails the suite by name.
//
// What is counted: each giving the courier recorded that anyone is told
// ([givenRecord.untold] false), against every status-given telling
// ([ImposedStatusGiven], [EffectStatusGiven]) anywhere in the output,
// matched by holder, status and the held copy's link.
//
// What is not, and why:
//   - a cast's keeper ([givenRecord.Keeper]): told as the cast's
//     concentration and lasting, never as a status given;
//   - a giving to a place: its area's to tell, never a member's.
//     GiveStatusOutcome.Effects tells one today (ARCHITECTURE.md names
//     it); the law does not count it either way;
//   - World, Hooks and AtStake: the world as stored, the bus's
//     registrations and a contest's stake are no tellings;
//   - the KNOWN mirrors, tellings older than this law that repeat a giving
//     in a nested view (knownMirror). Each is named in ARCHITECTURE.md
//     ("Every giving is told once") and filed under rpg-project#1949; a
//     new mirror is not on the list and fails.
//
// A paused call is held to "told at most once": a door that told a giving
// into an outcome that froze with the pause tells it in the resumed call,
// from the frozen outcome, and the resumed call's courier did not make it,
// so neither call can count it as told. Every other call is held to told
// exactly once.

// knownMirror is a path suffix whose tellings repeat a giving another
// slot of the same output tells: a cast's failed save beside its target's
// Applied, a strike's rider contest beside its Imposed.
var knownMirror = []string{".Save.Imposed", ".Contest.Imposed"}

// skipField are output fields that hold no telling.
var skipField = map[string]bool{"World": true, "Hooks": true, "AtStake": true}

// lawBroken is every call the witness saw break the law, by its words.
var (
	lawMu     sync.Mutex
	lawBroken []string
)

func TestMain(m *testing.M) {
	tellingWitness = holdToldOnce
	code := m.Run()
	tellingWitness = nil
	if len(lawBroken) > 0 {
		fmt.Fprintf(os.Stderr, "told-once law broken in %d call(s):\n  %s\n", len(lawBroken), strings.Join(lawBroken, "\n  "))
		code = 1
	}
	os.Exit(code)
}

// tellingKey names a giving by its holder, status and the held copy's
// link, as a telling's address does.
type tellingKey struct{ holder, status, link string }

// holdToldOnce compares c's givings with out's tellings and records any
// giving told other than once.
func holdToldOnce(c *courier, out any) {
	if c == nil {
		return
	}
	want := map[tellingKey]int{}
	for _, g := range c.given {
		if g.untold() || g.Keeper || c.isPlace(g.Holder) {
			continue
		}
		want[tellingKey{g.Holder, g.Status, g.heldLink()}]++
	}
	if len(want) == 0 {
		return
	}
	got := map[tellingKey]int{}
	walkTellings(reflect.ValueOf(out), fmt.Sprintf("%T", out), map[uintptr]bool{}, got)
	posed := false
	if o, ok := out.(*Output); ok {
		posed = o.Posed != nil
	}
	var broken []string
	for k, n := range want {
		if got[k] > n || (!posed && got[k] != n) {
			broken = append(broken, fmt.Sprintf("%s's %s (link %q) given %d, told %d", k.holder, k.status, k.link, n, got[k]))
		}
	}
	if len(broken) == 0 {
		return
	}
	sort.Strings(broken)
	lawMu.Lock()
	defer lawMu.Unlock()
	lawBroken = append(lawBroken, fmt.Sprintf("%T: %s", out, strings.Join(broken, "; ")))
}

var (
	imposedType    = reflect.TypeOf(ImposedEffect{})
	activationType = reflect.TypeOf(ActivationEffect{})
)

// walkTellings counts into got every status-given telling under v, path
// naming where v sits, passing over skipField and knownMirror.
func walkTellings(v reflect.Value, path string, seen map[uintptr]bool, got map[tellingKey]int) {
	for _, mirror := range knownMirror {
		if strings.HasSuffix(path, mirror) {
			return
		}
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		walkTellings(v.Elem(), path, seen, got)
	case reflect.Interface:
		if !v.IsNil() {
			walkTellings(v.Elem(), path, seen, got)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walkTellings(v.Index(i), path, seen, got)
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			walkTellings(v.MapIndex(k), path, seen, got)
		}
	case reflect.Struct:
		switch v.Type() {
		case imposedType:
			if ImposedEffectKind(v.FieldByName("Kind").String()) == ImposedStatusGiven {
				got[addressKey(v.FieldByName("Address"))]++
			}
			return
		case activationType:
			if ActivationEffectKind(v.FieldByName("Kind").String()) == EffectStatusGiven {
				got[addressKey(v.FieldByName("Address"))]++
			}
			return
		}
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			if skipField[name] {
				continue
			}
			walkTellings(v.Field(i), path+"."+name, seen, got)
		}
	}
}

// addressKey is a telling's [status.Address] as a tellingKey.
func addressKey(address reflect.Value) tellingKey {
	return tellingKey{
		holder: address.FieldByName("Holder").String(),
		status: address.FieldByName("Status").String(),
		link:   address.FieldByName("Link").String(),
	}
}

// TestTheWitnessCountsATellingAndAMirror pins the witness itself: a giving
// told once passes, one told in a known mirror only is not counted, and
// one told twice is caught.
func TestTheWitnessCountsATellingAndAMirror(t *testing.T) {
	told := ImposedEffect{Kind: ImposedStatusGiven}
	told.Address.Holder, told.Address.Status = "hero", "bound"
	key := tellingKey{"hero", "bound", ""}

	type contest struct{ Imposed []ImposedEffect }
	type target struct {
		Applied []ImposedEffect
		Contest contest
	}
	got := map[tellingKey]int{}
	walkTellings(reflect.ValueOf(target{Applied: []ImposedEffect{told}, Contest: contest{Imposed: []ImposedEffect{told}}}), "target", map[uintptr]bool{}, got)
	if got[key] != 1 {
		t.Fatalf("a known mirror is counted: told %d", got[key])
	}
	got = map[tellingKey]int{}
	walkTellings(reflect.ValueOf(target{Applied: []ImposedEffect{told, told}}), "target", map[uintptr]bool{}, got)
	if got[key] != 2 {
		t.Fatalf("a double telling is missed: told %d", got[key])
	}
}
