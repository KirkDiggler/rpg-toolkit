// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// statuses.go is A STATUS A SITE NAMES (rpg-project#1932): a site names the
// statuses it uses by id and nothing more. A status's words live once, in
// the world's list (Kirk, 2026-12-26: "the site will just reference the
// world list"), so a site file cannot write them: the root `statuses:` is
// refused by name ([statusesAreTheWorlds]).
//
// A SITE NAMES A STATUS IN SIX PLACES, and each is collected with its path
// into [Compiled.Statuses]:
//
//   - a line's row, `apply_status: { status: <id>, to, until, with }`;
//   - a machine's state, `apply_status:` the same;
//   - a thing's `give: { status: <id> }` in its `lets`;
//   - a written game's effect, `give: { status: <id>, with }`;
//   - an area, `holds: <id>`, with its `with`;
//   - a read: `status: <id>` in a row's `when` or a guard, and a step's
//     `on: status_given:<id>` or `status_ended:<id>`.
//
// THIS MODULE CANNOT KNOW WHICH IDS EXIST. The world's list is the host's,
// and the compiler takes no copy of it: the session checks every named id
// against the world's list, once, where it checks a site's content and where
// it launches one. Here only a blank id is refused. A misspelt id compiles,
// and the host's check refuses it at its path.
//
// A GIVING SUPPLIES WHAT IS THE GIVING'S. A status's words are the world's,
// so they cannot name anything of one site. A relocating status sets its
// holder down at the place its giving names: a line's or a state's
// `apply_status` writes `place: <region>`, which this package checks is a
// region of the site and the encounter carries as the giving's `with`
// ({place: <region>}, [encounter.StatusGrant.With]) unread. Whether a status
// NEEDS a place is the status's words, so a giving of a relocating status
// with no place is refused by the host's check and by the rules, not here.
// A written game's give takes no `place` (a game's place is its own word),
// and a thing's `give` is the item's words, which the rules read.

// NamedStatus is one status id a site names, with every path it is named at,
// sorted: what a host checks against the world's list before a launch.
type NamedStatus struct {
	// ID is the status's id, as the site writes it: the world's or the
	// rulebook's, which the host tells apart.
	ID string `json:"id"`
	// At is every path the site names it at, sorted.
	At []string `json:"at"`
}

// statusNamer gathers the statuses a site names, each path once.
type statusNamer map[string]map[string]bool

// name records that the site names id at at. A blank id is the judge's to
// refuse and is not recorded.
func (n statusNamer) name(at, id string) {
	if n == nil || id == "" {
		return
	}
	if n[id] == nil {
		n[id] = map[string]bool{}
	}
	n[id][at] = true
}

// named is the gathered statuses, in id order, each with its paths sorted;
// nil for none.
func (n statusNamer) named() []NamedStatus {
	if len(n) == 0 {
		return nil
	}
	out := make([]NamedStatus, 0, len(n))
	for _, id := range sortedKeys(n) {
		at := sortedKeys(n[id])
		out = append(out, NamedStatus{ID: id, At: at})
	}
	return out
}

// nameSink is where a judge records a status it reads a site naming
// ([statusNamer.name]); nil records nothing.
type nameSink func(at, id string)

// name records id at at, when the sink is set.
func (n nameSink) name(at, id string) {
	if n != nil {
		n(at, id)
	}
}

// statusGrantOf is a row's `apply_status:` as the encounter carries it: the
// id, who receives it, for how long, and what the giving fills in. It
// carries nothing of the status: its words are the world's.
func statusGrantOf(a ApplyStatusSpec) *encounter.StatusGrant {
	grant := &encounter.StatusGrant{ID: a.Status, To: a.To, With: placeWith(a.Place)}
	if a.Until != nil {
		grant.Until = &encounter.StatusUntil{Rounds: a.Until.Rounds}
	}
	return grant
}

// placeHole is the hole of a status a giving's `place` fills: word for word
// the rules' own name for it (the root's status.PlaceHole), which this module
// may not import (C1).
const placeHole = "place"

// placeWith is a giving's `place` as the encounter carries it: the giving's
// `with`, {place: <region>}; nil when the giving names no place.
func placeWith(place string) map[string]any {
	if place == "" {
		return nil
	}
	return map[string]any{placeHole: place}
}

// placeDefects judges a giving's `place`, at its path: written, it names a
// region of this site, and a region that is not one is refused naming the
// site's nearest regions. regions nil judges no region (a dialect that has
// none refuses the giving itself).
func placeDefects(at string, a ApplyStatusSpec, regions map[string]bool, add errSink) {
	switch {
	case a.blankPlace:
		add(at, "a giving's `place` names the region its holder is set down in: write place: <region>, a region of this site")
	case a.Place == "" || regions == nil || regions[a.Place]:
	default:
		add(at, fmt.Sprintf("%q is not a region of this site%s", a.Place, nearestRegions(regions, a.Place)))
	}
}

// nearestRegions is what a refusal of a region adds: the site's regions
// nearest to id by edit distance, at most three, or every region when none
// is near; empty for a site with none.
func nearestRegions(regions map[string]bool, id string) string {
	type near struct {
		id string
		d  int
	}
	found := make([]near, 0, len(regions))
	for r := range regions {
		found = append(found, near{r, editDistance(id, r)})
	}
	if len(found) == 0 {
		return ""
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].d != found[j].d {
			return found[i].d < found[j].d
		}
		return found[i].id < found[j].id
	})
	close := found[:0:0]
	for _, f := range found {
		if f.d <= 3 {
			close = append(close, f)
		}
	}
	lead := "the nearest regions are "
	if len(close) == 0 {
		close, lead = found, "its regions are "
	} else if len(close) > 3 {
		close = close[:3]
	}
	ids := make([]string, len(close))
	for i, f := range close {
		ids[i] = f.id
	}
	return ": " + lead + strings.Join(ids, ", ")
}

// editDistance is the Levenshtein distance between a and b.
func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

// RulebookStatusNames is the rulebook's statuses, each id and the name
// players see (rpg-project#1654): what a read-back says a rulebook status by
// ([readback.OfInput]). It reaches this module as an input, as senders do,
// because the rulebook is not imported here. The compiler takes none: which
// ids exist is the host's to check.
type RulebookStatusNames map[string]string

// ToolNames maps full rulebook tool refs to display names, for example
// `dnd5e:tools:thieves-tools` to `Thieves' Tools`. Nil skips the name lookup
// but still requires a tool ref or a plain custom item id.
type ToolNames map[string]string

// ItemNames maps full rulebook item refs to display names, for example
// `dnd5e:weapons:longsword` to `Longsword`. Nil knows no rulebook items, so
// `item:` can only name a custom item of the site.
type ItemNames map[string]string

// unwritable finds the first value that JSON cannot write — a YAML `.nan` or
// `.inf`, or a key that is not text — and says where it is, relative to the
// value it was asked of, and what it is.
func unwritable(v any, where string) (string, string, bool) {
	switch x := v.(type) {
	case nil, bool, string, int, int64, uint64:
		return "", "", false
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return where, fmt.Sprint(x), true
		}
		return "", "", false
	case map[string]any:
		for _, k := range sortedKeys(x) {
			if w, val, bad := unwritable(x[k], joinPath(where, k)); bad {
				return w, val, true
			}
		}
		return "", "", false
	case []any:
		for i, item := range x {
			if w, val, bad := unwritable(item, fmt.Sprintf("%s[%d]", where, i)); bad {
				return w, val, true
			}
		}
		return "", "", false
	default:
		return where, fmt.Sprintf("%v", x), true
	}
}

func joinPath(where, key string) string {
	if where == "" {
		return key
	}
	return where + "." + key
}

// containsWord reports whether words holds w.
func containsWord(words []string, w string) bool {
	for _, x := range words {
		if x == w {
			return true
		}
	}
	return false
}
