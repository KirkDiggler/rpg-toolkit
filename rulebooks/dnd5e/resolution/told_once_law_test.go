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
// suite, so every Resolve, long rest, short rest, check and resumed check
// any test runs is held
// to it, and a door that forgets to tell a giving, or tells one twice,
// fails the suite by name.
//
// What is counted: each giving the courier recorded that anyone is told
// ([givenRecord.untold] false), against every status-given telling
// ([ImposedStatusGiven], [EffectStatusGiven]) anywhere in the output,
// matched by holder, status and the held copy's link. A telling of a key
// the call is not owed is counted too: told more than given, a phantom.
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
//     in a nested view ([knownMirror]): each is one field of one output
//     type, named in ARCHITECTURE.md ("Every giving is told once") and
//     filed under rpg-project#1949; the same field anywhere else, and a
//     new mirror, is counted.
//
// Across a pause: a door that told a giving into an outcome that froze
// with the pause tells it in the resumed call, from the frozen outcome,
// and the resumed call's courier did not make it. So a paused call is held
// to "told at most once" and leaves what it has not told owed under its
// frozen bytes; [Resume] shows the witness which pause a machine takes up
// ([resumeWitness]), and the resumed call owes what it made plus what its
// pause left. A call that does not pause is held to told exactly once.

// knownMirror is a field of an output type whose tellings repeat a giving
// another slot of the same output tells: a cast target's failed save
// beside its Applied, a strike's rider contest beside its Imposed.
var knownMirror = map[reflect.Type]string{
	reflect.TypeOf(CastTargetOutcome{}):  "Save",
	reflect.TypeOf(OnHitStatusOutcome{}): "Contest",
}

// skipField are output fields that hold no telling.
var skipField = map[string]bool{"World": true, "Hooks": true, "AtStake": true}

// lawBroken is every call the witness saw break the law, by its words;
// owed is what each paused call left untold, by its frozen bytes; resumed
// is the pause each resumed machine takes up.
var (
	lawMu     sync.Mutex
	lawBroken []string
	owed      = map[string]map[tellingKey]int{}
	resumed   = map[any]string{}
)

func TestMain(m *testing.M) {
	tellingWitness = holdToldOnce
	resumeWitness = noteResume
	checkWitness = holdCheckToldOnce
	code := m.Run()
	tellingWitness, resumeWitness, checkWitness = nil, nil, nil
	if len(lawBroken) > 0 {
		fmt.Fprintf(os.Stderr, "told-once law broken in %d call(s):\n  %s\n", len(lawBroken), strings.Join(lawBroken, "\n  "))
		code = 1
	}
	os.Exit(code)
}

// noteResume records that m takes up the pause frozen.
func noteResume(frozen []byte, m Machine) {
	if m == nil || !reflect.TypeOf(m).Comparable() {
		return
	}
	lawMu.Lock()
	defer lawMu.Unlock()
	resumed[m] = string(frozen)
}

// owedFrom is what the pause ran takes up left untold; nil for a machine
// that resumes none.
func owedFrom(ran Machine) map[tellingKey]int {
	if ran == nil || !reflect.TypeOf(ran).Comparable() {
		return nil
	}
	lawMu.Lock()
	defer lawMu.Unlock()
	frozen, ok := resumed[ran]
	if !ok {
		return nil
	}
	return owed[frozen]
}

// tellingKey names a giving by its holder, status and the held copy's
// link, as a telling's address does.
type tellingKey struct{ holder, status, link string }

// holdToldOnce is [holdToldOwing] for a call that ran ran, owing what
// the pause ran takes up left untold.
func holdToldOnce(c *courier, ran Machine, out any) {
	var posed *Pause
	if o, ok := out.(*Output); ok {
		posed = o.Posed
	}
	holdToldOwing(c, owedFrom(ran), posed, out)
}

// holdCheckToldOnce is [holdToldOwing] for a check: owing what the pause
// it took up (frozen, nil for none) left untold.
func holdCheckToldOnce(c *courier, frozen []byte, out *CheckOutput) {
	var left map[tellingKey]int
	if frozen != nil {
		lawMu.Lock()
		left = owed[string(frozen)]
		lawMu.Unlock()
	}
	var posed *Pause
	if out != nil {
		posed = out.Posed
	}
	holdToldOwing(c, left, posed, out)
}

// holdToldOwing compares what c's call owes (its givings, and left: what
// the pause it took up left untold) with out's tellings, and records any
// giving told other than once. A call that paused (posed) is held to told
// at most once and leaves the rest owed under its frozen bytes.
func holdToldOwing(c *courier, left map[tellingKey]int, posed *Pause, out any) {
	if c == nil {
		return
	}
	due, exempt := map[tellingKey]int{}, map[tellingKey]bool{}
	for _, g := range c.given {
		k := tellingKey{g.Holder, g.Status, g.heldLink()}
		if g.Keeper || c.isPlace(g.Holder) {
			exempt[k] = true
			continue
		}
		if !g.untold() {
			due[k]++
		}
	}
	for k, n := range left {
		due[k] += n
	}
	got := map[tellingKey]int{}
	walkTellings(reflect.ValueOf(out), map[uintptr]bool{}, got)
	stillOwed := map[tellingKey]int{}
	var broken []string
	for _, k := range keysOf(due, got) {
		n, told := due[k], got[k]
		switch {
		case exempt[k]:
		case told > n || (posed == nil && told != n):
			broken = append(broken, fmt.Sprintf("%s's %s (link %q) owed %d, told %d", k.holder, k.status, k.link, n, told))
		case posed != nil && told < n:
			stillOwed[k] = n - told
		}
	}
	lawMu.Lock()
	defer lawMu.Unlock()
	if posed != nil {
		owed[string(posed.Frozen)] = stillOwed
	}
	if len(broken) > 0 {
		lawBroken = append(lawBroken, fmt.Sprintf("%T: %s", out, strings.Join(broken, "; ")))
	}
}

// keysOf is every key of due and got, sorted.
func keysOf(due, got map[tellingKey]int) []tellingKey {
	var keys []tellingKey
	for k := range due {
		keys = append(keys, k)
	}
	for k := range got {
		if _, ok := due[k]; !ok {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		return a.holder+"\x00"+a.status+"\x00"+a.link < b.holder+"\x00"+b.status+"\x00"+b.link
	})
	return keys
}

var (
	imposedType    = reflect.TypeOf(ImposedEffect{})
	activationType = reflect.TypeOf(ActivationEffect{})
)

// walkTellings counts into got every status-given telling under v,
// passing over skipField and each [knownMirror] field of its own type.
func walkTellings(v reflect.Value, seen map[uintptr]bool, got map[tellingKey]int) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() || seen[v.Pointer()] {
			return
		}
		seen[v.Pointer()] = true
		walkTellings(v.Elem(), seen, got)
	case reflect.Interface:
		if !v.IsNil() {
			walkTellings(v.Elem(), seen, got)
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walkTellings(v.Index(i), seen, got)
		}
	case reflect.Map:
		for _, k := range v.MapKeys() {
			walkTellings(v.MapIndex(k), seen, got)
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
		mirror := knownMirror[v.Type()]
		for i := 0; i < v.NumField(); i++ {
			name := v.Type().Field(i).Name
			if skipField[name] || name == mirror {
				continue
			}
			walkTellings(v.Field(i), seen, got)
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

// bound is a telling of hero's bound, held under no link.
func bound() ImposedEffect {
	told := ImposedEffect{Kind: ImposedStatusGiven}
	told.Address.Holder, told.Address.Status = "hero", "bound"
	return told
}

// TestTheWitnessCountsATellingAndAMirror pins the walk: a giving told once
// is counted once, a known mirror (a cast target's save) is not counted,
// the same field on another type is, and a double is counted twice.
func TestTheWitnessCountsATellingAndAMirror(t *testing.T) {
	key := tellingKey{"hero", "bound", ""}
	count := func(v any) int {
		got := map[tellingKey]int{}
		walkTellings(reflect.ValueOf(v), map[uintptr]bool{}, got)
		return got[key]
	}
	if n := count(CastTargetOutcome{Applied: []ImposedEffect{bound()}, Save: &ContestOutcome{Imposed: []ImposedEffect{bound()}}}); n != 1 {
		t.Fatalf("a cast target's save mirror is counted: told %d", n)
	}
	if n := count(OnHitStatusOutcome{Imposed: []ImposedEffect{bound()}, Contest: &ContestOutcome{Imposed: []ImposedEffect{bound()}}}); n != 1 {
		t.Fatalf("a rider's contest mirror is counted: told %d", n)
	}
	type other struct{ Save *ContestOutcome }
	if n := count(other{Save: &ContestOutcome{Imposed: []ImposedEffect{bound()}}}); n != 1 {
		t.Fatalf("a Save field on another type is passed over: told %d", n)
	}
	if n := count(ContestOutcome{Imposed: []ImposedEffect{bound(), bound()}}); n != 2 {
		t.Fatalf("a double telling is missed: told %d", n)
	}
}

// witnessed runs the law on one call and returns what it found broken,
// leaving the suite's record as it was.
func witnessed(c *courier, ran Machine, out any) []string {
	lawMu.Lock()
	mark := len(lawBroken)
	lawMu.Unlock()
	holdToldOnce(c, ran, out)
	lawMu.Lock()
	defer lawMu.Unlock()
	found := append([]string(nil), lawBroken[mark:]...)
	lawBroken = lawBroken[:mark]
	return found
}

// TestTheWitnessHoldsAPauseAndItsResume pins the law across calls: a
// telling nobody gave is caught; a paused call that told nothing leaves
// its giving owed, and its resume is held to telling it exactly once,
// neither twice nor not at all.
func TestTheWitnessHoldsAPauseAndItsResume(t *testing.T) {
	gave := &courier{given: []givenRecord{{Holder: "hero", Status: "bound"}}}
	none := &courier{}
	told := &Output{Given: []ImposedEffect{bound()}}

	if found := witnessed(none, nil, told); len(found) != 1 {
		t.Fatalf("a telling nobody gave is missed: %v", found)
	}

	frozen := []byte(`{"v":"witness-pause"}`)
	if found := witnessed(gave, nil, &Output{Posed: &Pause{Frozen: frozen}}); len(found) != 0 {
		t.Fatalf("a paused call that has not told yet is broken: %v", found)
	}
	resume := &courierProbe{}
	noteResume(frozen, resume)
	t.Cleanup(func() {
		lawMu.Lock()
		defer lawMu.Unlock()
		delete(resumed, Machine(resume))
		delete(owed, string(frozen))
	})
	if found := witnessed(none, resume, told); len(found) != 0 {
		t.Fatalf("a resume telling what its pause owed is broken: %v", found)
	}
	if found := witnessed(none, resume, &Output{}); len(found) != 1 {
		t.Fatalf("a giving told neither before nor after the pause is missed: %v", found)
	}
	if found := witnessed(none, resume, &Output{Given: []ImposedEffect{bound(), bound()}}); len(found) != 1 {
		t.Fatalf("a resume telling twice is missed: %v", found)
	}
}
