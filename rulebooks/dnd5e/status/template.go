// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// template is a status as a game has it written, read once when the game
// gets it (built, joined a shape, or compiled a world entry) and shared by
// every giving and load: the keys a giving may carry ([withKeys]); when
// nothing in it is a hole, the status itself, decoded; and when something
// is, where each hole sits in the text, so a giving writes its values in
// place rather than reading the whole text into a tree and writing it out
// again. A game never changes what it has written, so nothing here changes
// either: a giving copies what is its own ([copyStatus]) and shares the
// rest.
type template struct {
	// name is the id the status is given under; [Decode] names it so.
	name string
	// text is the status as written, holes and all.
	text json.RawMessage
	// keys is [withKeys] of text, and keysErr what it refused. Never
	// written after templateOf.
	keys    map[string]bool
	keysErr error
	// holes is the name, without the "$", of every hole in text, found by
	// the walk a giving fills them with ([walkHoles]); holesErr is why
	// text could not be walked. Never written after templateOf.
	holes    map[string]bool
	holesErr error
	// plain is text decoded, when text has no hole and decodes; nil
	// otherwise, and each giving fills and decodes text afresh.
	plain *Status
	// cuts is where each hole sits in text, in order, when text has holes
	// and writing values over them in place reads the same as filling the
	// text read as a tree; nil otherwise.
	cuts []cut
	// quiet is whether text declares [ToldNever], and asks every id its
	// whens ask the target holds ([declarations]). Never written after
	// templateOf.
	quiet bool
	asks  []string
	// whoms is the name, without the "$", of each hole a compelled do's
	// by is written as, other than the giver's ([compelledWhoms]): whom it
	// answers, a value its giving names. Never written after templateOf.
	whoms []string
	// authored is whether text is a world entry compiled from an author's
	// words ([world.compile]) rather than a status handed in as a shape: a
	// refusal speaks the form the status was written in.
	authored bool
}

// compelledWhoms is the name of each hole, in order and once, that a
// compelled do in tree, a status's text read as a tree, answers ("by"),
// but for the giver's: every giving carries [GiverHole], and a value
// named otherwise is one an author wrote as "given <name>".
func compelledWhoms(tree any) []string {
	top, _ := tree.(map[string]any)
	effects, _ := top["effects"].([]any)
	var whoms []string
	for _, e := range effects {
		e, _ := e.(map[string]any)
		dos, _ := e["do"].([]any)
		for _, d := range dos {
			d, _ := d.(map[string]any)
			by, _ := d["by"].(string)
			name, isHole := strings.CutPrefix(by, "$")
			if d["kind"] == "compelled" && isHole && name != GiverHole && !slices.Contains(whoms, name) {
				whoms = append(whoms, name)
			}
		}
	}
	return whoms
}

// cut is one hole in a template's text: the bytes from start to end are
// the hole's quoted "$name", and name is its name without the "$".
type cut struct {
	start, end int
	name       string
}

// templateOf reads text once for every giving of it.
func templateOf(name string, text json.RawMessage) *template {
	t := &template{name: name, text: text}
	t.quiet, t.asks = declarations(text)
	t.keys, t.keysErr = withKeys(text)
	var tree any
	if err := json.Unmarshal(text, &tree); err != nil {
		t.holesErr = fmt.Errorf("decode status: %w", err)
		return t
	}
	t.whoms = compelledWhoms(tree)
	holed := false
	t.holes = map[string]bool{}
	if _, err := walkHoles(tree, func(name string) (any, bool) { holed = true; t.holes[name] = true; return nil, true }); err != nil {
		t.holes, t.holesErr = nil, err
		return t
	}
	if !holed {
		if st, err := Decode(t.name, text); err == nil {
			t.plain = &st
		}
		return t
	}
	t.cuts = cutsOf(text)
	return t
}

// cutsOf finds the holes of text, a status written with holes, as places
// in the text: each quoted "$name" that is a value, not a key. It keeps
// them only when writing a stand-in over each reads, as a tree, the same
// as filling the text read as a tree ([fillHoles]) with the same
// stand-ins: so a hole the pattern misses (one written with an escape) or
// a match that is no hole (inside a longer text) leaves cuts nil, and
// every giving of the status fills its tree as before.
func cutsOf(text []byte) []cut {
	var cuts []cut
	for _, m := range hole.FindAllSubmatchIndex(text, -1) {
		if next := bytes.TrimLeft(text[m[1]:], " \t\r\n"); len(next) > 0 && next[0] == ':' {
			continue
		}
		cuts = append(cuts, cut{start: m[0], end: m[1], name: string(text[m[2]:m[3]])})
	}
	stand := map[string]any{}
	for _, c := range cuts {
		stand[c.name] = "\x00hole " + c.name
	}
	var tree, cutTree any
	if json.Unmarshal(text, &tree) != nil {
		return nil
	}
	filled, err := fillHoles(tree, stand)
	if err != nil {
		return nil
	}
	written, ok := cutsFill(text, cuts, stand)
	if !ok || json.Unmarshal(written, &cutTree) != nil || !reflect.DeepEqual(filled, cutTree) {
		return nil
	}
	return cuts
}

// cutsFill is text with each cut's hole written over by its value in
// with, as JSON. ok is false when with has no value for a hole or a value
// does not write as JSON: the caller then fills the tree, which says why.
func cutsFill(text []byte, cuts []cut, with map[string]any) ([]byte, bool) {
	out := make([]byte, 0, len(text)+16*len(cuts))
	at := 0
	for _, c := range cuts {
		v, ok := with[c.name]
		if !ok {
			return nil, false
		}
		value, err := json.Marshal(v)
		if err != nil {
			return nil, false
		}
		out = append(append(out, text[at:c.start]...), value...)
		at = c.end
	}
	return append(out, text[at:]...), true
}

// copyStatus is a giving's own copy of a status shared by a [template]: its
// resources (sized and spent per copy) and its marks are its own, and its
// lists are clipped, so an append to one copies rather than writing into
// what every copy shares. What the status says (its effects, endings and
// their steps) is shared and never written.
func copyStatus(st Status) Status {
	st.Resources = maps.Clone(st.Resources)
	st.Marks = maps.Clone(st.Marks)
	st.Ends = slices.Clip(st.Ends)
	st.Effects = slices.Clip(st.Effects)
	st.EndsWhenEmpty = slices.Clip(st.EndsWhenEmpty)
	return st
}
