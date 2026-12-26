// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// statuses.go is A STATUS AN AUTHOR WROTE (rpg-project#1024): the root's
// `statuses:` — each a named piece that changes what its holder can do, with
// rules for how long it stays — and a line's row
// `apply_status: { status: <id>, to: <who> }`, which gives one to whom its
// `to` names (rpg-project#990, [ApplyStatusSpec]).
//
//	statuses:
//	  feasted:
//	    name: Feasted
//	    changes:
//	      - max_hit_points: 2
//	    when_given:
//	      - heal: 2
//	    maintenance:
//	      - ends_on: run
//	    again: refused
//	    kept_by: giver
//
// THIS FILE JUDGES ONLY THE SITE'S OWN BUSINESS, NOT A WORD INSIDE A STATUS.
// Every word of a status, its top level included, and which words go together
// are the rules' own table, which this module may not import (C1); a second
// list of those words here would be a second judge that drifts from the first.
// The loader judges that a status has an id, is a map, holds only values JSON
// can write, and (with the rulebook's names given) does not take a
// rulebook status's id. The status is carried once, as canonical JSON in the
// author's words, on [Compiled].Statuses; the session compiles it with the
// rules when it checks a site's content and when it launches, and reports a
// refused one at `statuses.<id>`.

// StatusSpec is one authored status, kept in the author's words. The loader
// judges only that it is a map of writable values; the rules judge its words.
type StatusSpec map[string]any

// sortedStatusIDs is every declared status id, in order.
func sortedStatusIDs(statuses map[string]StatusSpec) []string {
	ids := make([]string, 0, len(statuses))
	for id := range statuses {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// statusesDeclared judges every status under `statuses:` at its path and
// returns the ids a row's `apply_status:` may name: every declared one, a
// refused one included, so a misshapen status is reported once, at itself,
// and not again at every row that names it. It judges the site's own
// business only: an empty id, a status that is no map, a value JSON cannot
// write, and a condition's id taken by a site's own status.
func statusesDeclared(statuses map[string]StatusSpec, names RulebookStatusNames, add errSink) map[string]bool {
	declared := make(map[string]bool, len(statuses))
	for _, id := range sortedStatusIDs(statuses) {
		at := "statuses." + id
		declared[id] = true
		if _, clash := names[id]; clash {
			// One id would read as two things: with the rulebook's names
			// given, a site's own status may not take a rulebook status's id.
			add(at, fmt.Sprintf("`%s` is one of the rulebook's statuses; a site's own status needs another id", id))
		}
		if strings.TrimSpace(id) == "" {
			add("statuses", "a status has an empty id")
			continue
		}
		st := statuses[id]
		if st == nil {
			add(at, "a status is written as a map of its words, which the rules judge")
			continue
		}
		if where, value, bad := unwritable(map[string]any(st), ""); bad {
			add(at, unwritableMessage(where, value))
		}
	}
	return declared
}

// unwritable finds the first value in a status that JSON cannot write — a
// YAML `.nan` or `.inf`, or a key that is not text — and says where it is,
// relative to the status, and what it is.
func unwritable(v any, where string) (string, string, bool) {
	switch x := v.(type) {
	case nil, bool, string, int, int64, uint64:
		return "", "", false
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return where, fmt.Sprint(x), true
		}
		return "", "", false
	case StatusSpec:
		return unwritable(map[string]any(x), where)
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

// unwritableMessage is the refusal of a status holding a value it cannot
// carry.
func unwritableMessage(where, value string) string {
	return fmt.Sprintf("the value %s at %s cannot be written: a status holds only text, whole numbers, yes/no, "+
		"and lists and maps of those", value, where)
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

// statusesOf compiles every declared status to canonical JSON — keys sorted
// at every depth — so a status hashes the same however its YAML was laid out.
// Empty when the site declares none.
//
// FAILS CLOSED: a status that cannot be written is an error naming it, never
// a status quietly dropped — a dropped one would leave every row that gives
// it compiling with no grant.
func statusesOf(statuses map[string]StatusSpec) (map[string]json.RawMessage, error) {
	out := make(map[string]json.RawMessage, len(statuses))
	for _, id := range sortedStatusIDs(statuses) {
		st := statuses[id]
		if where, value, bad := unwritable(map[string]any(st), ""); bad {
			return nil, &statusError{id: id, message: unwritableMessage(where, value)}
		}
		raw, err := json.Marshal(map[string]any(st))
		if err != nil {
			return nil, &statusError{id: id, message: "it cannot be written: " + err.Error()}
		}
		out[id] = raw
	}
	return out, nil
}

// statusError is a declared status the compiler cannot carry, at its path.
type statusError struct{ id, message string }

func (e *statusError) Error() string { return "statuses." + e.id + ": " + e.message }

// statusGrantOf is a row's `apply_status:` as the encounter carries it: the
// id, who receives it and for how long. It carries nothing of the status: the
// one copy is [Compiled.Statuses], and the grammar has refused a row naming
// an id the site does not list, at the row's path.
func statusGrantOf(a ApplyStatusSpec) *encounter.StatusGrant {
	grant := &encounter.StatusGrant{ID: a.Status, To: a.To}
	if a.Until != nil {
		grant.Until = &encounter.StatusUntil{Rounds: a.Until.Rounds}
	}
	return grant
}

// listedStatuses is the compiled statuses as [Compiled.Statuses] carries them:
// a copy that shares no bytes with the compile's own, nil for none.
func listedStatuses(statuses map[string]json.RawMessage) map[string]json.RawMessage {
	if len(statuses) == 0 {
		return nil
	}
	out := make(map[string]json.RawMessage, len(statuses))
	for id, block := range statuses {
		out[id] = append(json.RawMessage(nil), block...)
	}
	return out
}

// RulebookStatusNames is the rulebook's statuses an author may READ by the
// `status:` word (rpg-project#1654, ruling 37 on rpg-project#851): each id and
// the name players see. It reaches this module as an input, as senders do,
// because the rulebook is not imported here. Nil is today: no rulebook status is
// readable, and every sentence is what it was. It never widens what a row may
// GIVE: `apply_status` and a thing's `give` name only the site's own statuses.
type RulebookStatusNames map[string]string

// ToolNames maps full rulebook tool refs to display names, for example
// `dnd5e:tools:thieves-tools` to `Thieves' Tools`. Nil skips the name lookup
// but still requires a tool ref or a plain custom item id.
type ToolNames map[string]string

// ItemNames maps full rulebook item refs to display names, for example
// `dnd5e:weapons:longsword` to `Longsword`. Nil knows no rulebook items, so
// `item:` can only name a custom item of the site.
type ItemNames map[string]string

// readableStatus reports whether `status:<id>` can be read: the site declares
// it, or the rulebook names it.
func readableStatus(declared map[string]bool, names RulebookStatusNames, id string) bool {
	if declared[id] {
		return true
	}
	_, ok := names[id]
	return ok
}

// nearestRulebookStatusesSuffix is what a refusal adds, when the rulebook's names
// were given, to the sentence about an unreadable status: the rulebook's
// statuses nearest to the id by edit distance, at most three. Empty with no
// names, so a load without them says what it always said.
func nearestRulebookStatusesSuffix(names RulebookStatusNames, id string) string {
	if len(names) == 0 {
		return ""
	}
	type near struct {
		id string
		d  int
	}
	var found []near
	for name := range names {
		if d := editDistance(id, name); d <= 2 {
			found = append(found, near{name, d})
		}
	}
	if len(found) == 0 {
		return "; the rulebook's statuses are readable too, by their ids"
	}
	sort.Slice(found, func(i, j int) bool {
		if found[i].d != found[j].d {
			return found[i].d < found[j].d
		}
		return found[i].id < found[j].id
	})
	if len(found) > 3 {
		found = found[:3]
	}
	ids := make([]string, len(found))
	for i, f := range found {
		ids[i] = f.id
	}
	return "; the nearest of the rulebook's statuses are " + strings.Join(ids, ", ")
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

// declaredStatusList is the declared ids as a refusal lists them.
func declaredStatusList(declared map[string]bool) string {
	if len(declared) == 0 {
		return "this site declares no statuses"
	}
	ids := make([]string, 0, len(declared))
	for id := range declared {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return "the statuses declared are " + strings.Join(ids, ", ")
}
