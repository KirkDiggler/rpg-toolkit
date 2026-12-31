// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"maps"
	"slices"
)

// Clone is a deep copy of d: every field, with no map or slice shared, so
// whoever holds the copy may change it without changing d. This is the one
// copy of a saved status: a sheet that keeps statuses (a character, a monster)
// copies them with [CloneAll], never field by field, so a field [Data] gains
// is copied everywhere the day it is added.
func (d Data) Clone() Data {
	out := d
	out.With = cloneWith(d.With)
	out.Have = maps.Clone(d.Have)
	out.Marks = slices.Clone(d.Marks)
	return out
}

// CloneAll is a deep copy of each of in ([Data.Clone]). An empty list comes
// back nil, which a sheet's saved statuses leave out of the JSON.
func CloneAll(in []Data) []Data {
	if len(in) == 0 {
		return nil
	}
	out := make([]Data, len(in))
	for i, d := range in {
		out[i] = d.Clone()
	}
	return out
}

// cloneWith deep-copies what filled a status's holes. The values are what
// JSON decodes into, so maps and lists are copied all the way down.
func cloneWith(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return cloneWith(t)
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = cloneValue(e)
		}
		return out
	default:
		return v
	}
}
