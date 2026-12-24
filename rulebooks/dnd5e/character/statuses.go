// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"maps"
	"reflect"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Statuses returns a copy of the statuses this character holds, as they are
// saved (see [Data.Statuses]). Changing the copy does not change the sheet;
// write a changed list back with [Character.SetStatuses]. A character that holds
// none returns nil.
func (c *Character) Statuses() []status.Data {
	return cloneStatuses(c.statuses)
}

// SetStatuses replaces the statuses this character holds with a copy of
// statuses, so the caller may keep changing its own list afterwards. The
// sheet does not check them against any game's statuses: it only carries
// them to [Character.ToData]. It marks the sheet dirty when the new list differs
// from the old one, so a write-back that changed nothing does not make the
// sheet save itself; nil and an empty list are the same.
func (c *Character) SetStatuses(statuses []status.Data) {
	next := cloneStatuses(statuses)
	if reflect.DeepEqual(c.statuses, next) {
		return
	}
	c.statuses = next
	c.dirty = true
}

// cloneStatuses deep-copies saved statuses, so a sheet and its callers never
// share a map or slice. An empty list comes back nil, which [Data.Statuses]
// leaves out of the JSON.
func cloneStatuses(in []status.Data) []status.Data {
	if len(in) == 0 {
		return nil
	}
	out := make([]status.Data, len(in))
	for i, d := range in {
		out[i] = status.Data{
			ID:    d.ID,
			Link:  d.Link,
			With:  cloneWith(d.With),
			Have:  maps.Clone(d.Have),
			Marks: slices.Clone(d.Marks),
		}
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
