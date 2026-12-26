// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"math"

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
// so they cannot name anything of one site; what a giving fills in (a
// relocating status's `place`, Command's word) is written on the giving as `with`
// ([encounter.StatusGrant.With]), carried unread, and checked by the host
// with the status. A thing's `give` carries its `with`, like every other
// word of it, in the item's own block, which the rules read.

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
	grant := &encounter.StatusGrant{ID: a.Status, To: a.To, With: plainWith(a.With)}
	if a.Until != nil {
		grant.Until = &encounter.StatusUntil{Rounds: a.Until.Rounds}
	}
	return grant
}

// withDefects judges a giving's `with`, at its path: every name not blank
// and every value one JSON can write ([encounter.StatusWithRefusal], the
// encounter's own judge, so an author and a host read one sentence).
func withDefects(at string, with map[string]any, add errSink) {
	if with == nil {
		return
	}
	if where, value, bad := unwritable(with, ""); bad {
		add(at+"."+where, fmt.Sprintf("the value %s cannot be written: `with` holds only text, whole numbers, yes/no, "+
			"and lists and maps of those", value))
		return
	}
	if why := encounter.StatusWithRefusal(with); why != "" {
		add(at, why)
	}
}

// plainWith is a `with` as the encounter carries it: a copy whose maps are
// plain maps, sharing nothing with the spec; nil stays nil.
func plainWith(with map[string]any) map[string]any {
	if with == nil {
		return nil
	}
	out, _ := plainValue(with).(map[string]any)
	return out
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
