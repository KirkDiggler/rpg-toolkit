// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ReachPrefix starts the mark a giver's hold keeps for each holder the
// spell it keeps reached (rpg-project#1932): the prefix, then the holder as
// an [Origin]'s text form. A creature is "reach member:goblin-1"; a place
// the spell made or filled (Fog Cloud's) is "reach place:fog-cloud-3", the
// place's id verbatim. The holds that keep it are the statuses the giver
// holds under the spell's link: [ConcentratingID], [SpellLastingID] and a
// kept record ([KeptSuffix]). The courier writes the mark with [AddReach]
// as a linked status lands on another holder, takes it away with
// [DropReach] when that holder's status is gone, and reads it with
// [ReachOf] to count and end over the reach. No effect reads it, and the
// leaf keeps it as it keeps every mark: saved in [Data.Marks], untouched by
// hearing.
const ReachPrefix = "reach "

// ReachOf is every holder st's marks say the spell it keeps reached, in
// the marks' sorted order: each a member or a place ([ReachPrefix]). A
// mark with the prefix that is not a member's or a place's origin is not
// a reach and is left out.
func ReachOf(st Status) []Origin {
	return reachOf(slices.Sorted(maps.Keys(st.Marks)), func(mark string) bool { return st.Marks[mark] })
}

// reachOf is the holders the marks in order name, keeping those set says
// are set.
func reachOf(marks []string, set func(string) bool) []Origin {
	var out []Origin
	for _, mark := range marks {
		text, ok := strings.CutPrefix(mark, ReachPrefix)
		if !ok || !set(mark) {
			continue
		}
		o, err := ParseOrigin(text)
		if err != nil || !reachable(o) {
			continue
		}
		out = append(out, o)
	}
	return out
}

// reachable is whether o is a kind a spell reaches: a member or a place.
func reachable(o Origin) bool { return o.Kind == OriginMember || o.Kind == OriginPlace }

// AddReach is marks with the mark that the spell reached holder
// ([ReachPrefix]), as a new map; marks is left alone. A holder already
// marked changes nothing. It refuses a holder that is not a member or a
// place, or whose origin does not check ([Origin.Check]).
func AddReach(marks map[string]bool, holder Origin) (map[string]bool, error) {
	if err := holder.Check(); err != nil {
		return nil, fmt.Errorf("reach: %w", err)
	}
	if !reachable(holder) {
		return nil, fmt.Errorf("reach: a spell reaches a %q or a %q, not a %q", OriginMember, OriginPlace, holder.Kind)
	}
	out := maps.Clone(marks)
	if out == nil {
		out = map[string]bool{}
	}
	out[ReachPrefix+holder.String()] = true
	return out, nil
}

// DropReach is marks without the mark that the spell reached holder, as a
// new map, nil when nothing is left; marks is left alone. A holder not
// marked changes nothing.
func DropReach(marks map[string]bool, holder Origin) map[string]bool {
	out := maps.Clone(marks)
	delete(out, ReachPrefix+holder.String())
	if len(out) == 0 {
		return nil
	}
	return out
}

// HoldersNamed is every holder other than holder (a member, or a place)
// that the saved statuses it holds, held, point at, in the order first named, each once: an address read,
// like [FromOf], with no rule in it. A host loads whoever is named and not
// yet loaded, and asks again of what it loaded, until nothing new is named.
//
//   - A giver's hold names its reach ([ReachOf]): the members and places
//     the spell it keeps reached.
//   - A receiver's copy, a status with a link given by someone else, names
//     its giver ([GiverHole]): the place it came from when its [FromHole]
//     is a place whose id is the giver, and otherwise the member the giver
//     is.
//
// A status with no link names no one, and nothing names holder itself.
func HoldersNamed(holder Origin, held []Data) []Origin {
	var out []Origin
	name := func(o Origin) {
		if o == holder || slices.Contains(out, o) {
			return
		}
		out = append(out, o)
	}
	for _, d := range held {
		if d.Link == "" {
			continue
		}
		for _, o := range reachOf(slices.Sorted(slices.Values(d.Marks)), func(string) bool { return true }) {
			name(o)
		}
		giver, _ := d.With[GiverHole].(string)
		if giver == "" {
			continue
		}
		if from, _, err := FromOf(d); err == nil && from.Kind == OriginPlace && from.ID == giver {
			name(from)
			continue
		}
		name(OriginOfMember(giver))
	}
	return out
}
