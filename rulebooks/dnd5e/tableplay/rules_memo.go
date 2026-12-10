// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"hash/maphash"
	"math"
	"math/bits"
	"reflect"
	"sync"
	"sync/atomic"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// RULES, BUILT ONCE PER GAME (rpg-project#1701). A written game is saved in every
// sitting and read back from JSON on every verb, and the table used to rebuild its
// rules (copy, check, refuse what cannot be played) on every call, dozens of times
// a verb. The build is the same for the same game, so it is remembered.
//
// THE KEY IS THE GAME'S CONTENT, never its address: a sitting is loaded afresh on
// every verb and so holds a new copy each time, and a game edited in place (a test,
// a studio) must not be given the rules of what it was. Two sittings that hold
// equal games share one build, and two that differ never do. NOTHING IS SAVED: the
// memo is this process's, a sitting's bytes and hashes do not move, and a cold
// process or a changed game simply builds again.
//
// What is remembered is a copy no caller holds; every caller is handed its own
// copy of it, so none can change what the next one reads. The memo is safe for
// concurrent use.

// rulesMemoMax is the most games remembered; a full memo is emptied, not grown.
// A site holds a handful of games, so this is generous (a placeholder).
const rulesMemoMax = 256

// rulesBuilds counts the builds the memo has made: a test reads it to see a game
// built once, never anything else.
var rulesBuilds atomic.Int64

type rulesKey struct{ a, b uint64 }

type rulesBuilt struct {
	rules handplay.Rules
	err   error
}

var rulesMemo = struct {
	sync.Mutex
	built map[rulesKey]rulesBuilt
}{built: map[rulesKey]rulesBuilt{}}

// memoSeed seeds the string hash: this process's own, never saved.
var memoSeed = maphash.MakeSeed()

// rulesFor is build's answer for the game, remembered by the game's content. mode
// says which build it is (the cup rules or the game's own steps).
func rulesFor(mode string, g Game, build func() (handplay.Rules, error)) (handplay.Rules, error) {
	key := keyOf(mode, g)
	rulesMemo.Lock()
	hit, ok := rulesMemo.built[key]
	rulesMemo.Unlock()
	if !ok {
		rulesBuilds.Add(1)
		hit.rules, hit.err = build()
		if hit.err == nil {
			hit.rules = hit.rules.Clone() // the memo's own copy: nothing handed out is it
		}
		rulesMemo.Lock()
		if len(rulesMemo.built) >= rulesMemoMax {
			clear(rulesMemo.built)
		}
		rulesMemo.built[key] = hit
		rulesMemo.Unlock()
	}
	if hit.err != nil {
		return handplay.Rules{}, hit.err
	}

	return hit.rules.Clone(), nil
}

// keyOf is the content key of a game under a build: every field of the game the
// builds read (its id, whether it is a cup game, and the whole written rules),
// walked by reflection so a field added later is in the key without a word here.
func keyOf(mode string, g Game) rulesKey {
	h := newContentHash()
	h.str(mode)
	h.str(g.ID)
	if g.Cup {
		h.word(1)
	} else {
		h.word(0)
	}
	if g.Authored == nil {
		h.word(0)
	} else {
		h.word(1)
		h.value(reflect.ValueOf(g.Authored).Elem())
	}

	return rulesKey(h)
}

// contentHash is two independent 64-bit mixes of the same words, a 128-bit key.
type contentHash struct{ a, b uint64 }

func newContentHash() contentHash { return contentHash{a: 0xcbf29ce484222325, b: 0x9e3779b97f4a7c15} }

func (h *contentHash) word(x uint64) {
	h.a = (h.a ^ x) * 0x100000001b3
	h.a ^= h.a >> 29
	h.b = bits.RotateLeft64(h.b+x*0xff51afd7ed558ccd, 31) * 0xc4ceb9fe1a85ec53
}

func (h *contentHash) str(s string) {
	h.word(uint64(len(s)))
	h.word(maphash.String(memoSeed, s))
}

// value writes the value's content into the hash: every field, slice element and
// map entry (a map in no order, so two equal maps hash equal), with lengths and
// markers so that two different values cannot write the same words.
func (h *contentHash) value(v reflect.Value) {
	switch v.Kind() {
	case reflect.Bool:
		if v.Bool() {
			h.word(1)
		} else {
			h.word(0)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		h.word(uint64(v.Int()))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		h.word(v.Uint())
	case reflect.Float32, reflect.Float64:
		h.word(math.Float64bits(v.Float()))
	case reflect.String:
		h.str(v.String())
	case reflect.Slice:
		if v.IsNil() {
			h.word(math.MaxUint64) // a nil slice and an empty one are different values
			return
		}
		h.word(uint64(v.Len()))
		if v.Type().Elem().Kind() == reflect.Uint8 {
			h.word(maphash.Bytes(memoSeed, v.Bytes()))
			return
		}
		for i := range v.Len() {
			h.value(v.Index(i))
		}
	case reflect.Array:
		for i := range v.Len() {
			h.value(v.Index(i))
		}
	case reflect.Map:
		if v.IsNil() {
			h.word(math.MaxUint64)
			return
		}
		h.word(uint64(v.Len()))
		var sumA, sumB uint64 // a sum, so the order the map is walked in changes nothing
		for it := v.MapRange(); it.Next(); {
			e := newContentHash()
			e.value(it.Key())
			e.value(it.Value())
			sumA += e.a
			sumB += e.b
		}
		h.word(sumA)
		h.word(sumB)
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			h.word(math.MaxUint64)
			return
		}
		h.word(1)
		h.value(v.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			h.value(v.Field(i))
		}
	default:
		// A kind no rule holds (a func, a channel): not part of any game, never
		// reached by the rules' own types; it adds nothing.
	}
}
