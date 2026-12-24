// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
)

// GivenKey is what a status was given with, as one text two hosts can
// compare: an observer's sighting carries it, the session fills it,
// resolution reads it back with encoding/json and gives the status with
// it, and the encounter carries it without reading it.
//
// It is "" for a nil or empty with. Otherwise it is the canonical JSON of
// with: keys sorted at every level, no whitespace, no HTML escaping, and
// numbers in their shortest form, so 2 and 2.0 (an int given in Go and the
// float64 a JSON reading gives back) write the same "2". Two withs equal up
// to key order give one key (a Go struct value sorts as the map a JSON
// reading makes of it), and a status given with the key read back
// keeps, in its saved [Data] With, a with whose key is the same text.
//
// [LinkHole] is left out: the sighting carries the link as the status's
// source, and a key holding it would make two givings that differ only by
// link read as two different things given. A with that holds only a link
// is "". [GiverHole] stays in: statuses read "$giver" (blade ward's and
// the clocks' "whose turn ends", command's Compelled By, sanctuary's
// FacetGiver), so what a status does as an observer sees it depends on
// who gave it.
//
// It fails on a value encoding/json cannot write (a channel, a function,
// NaN or an infinity).
func GivenKey(with map[string]any) (string, error) {
	if len(with) == 0 {
		return "", nil
	}
	given := maps.Clone(with)
	delete(given, LinkHole)
	if len(given) == 0 {
		return "", nil
	}
	// Written once and read back as plain JSON values, so a Go struct
	// among the values (its fields in declaration order) sorts as the map
	// a JSON reading makes of it; json.Number keeps each number as the
	// first writing put it, its shortest form.
	first, err := canonicalJSON(given)
	if err != nil {
		return "", err
	}
	dec := json.NewDecoder(bytes.NewReader(first))
	dec.UseNumber()
	var plain any
	if err := dec.Decode(&plain); err != nil {
		return "", fmt.Errorf("status: given key: %w", err)
	}
	out, err := canonicalJSON(plain)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// canonicalJSON writes v with map keys sorted, no whitespace and no HTML
// escaping.
func canonicalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("status: given key: %w", err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}
