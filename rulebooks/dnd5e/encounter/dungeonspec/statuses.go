// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"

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
//	    again: ignored
//	    kept_by: giver
//
// A status writes `name`, and `changes`, `when_given`, both, or neither with
// an end (a mark: rpg-project#1653).
//
//   - With `changes` written, it holds something: `changes` and `maintenance`
//     are non-empty lists, `again` is written, and `when_given`, when written,
//     is a non-empty list (what it does once, when first given: a heal, say).
//     `kept_by` may be left out; when written, it is one word.
//   - Without `changes`, it holds nothing and is only what it does when given:
//     `when_given` is a non-empty list; `maintenance`, `again` and `kept_by`
//     are refused, since nothing ends it, every giving does its `when_given`,
//     and there is nothing to keep up. An entry of `when_given` may be a bare
//     word (`- fade_out`), carried as the string it is.
//   - Without `changes` or `when_given`, it is only a name and an end — a mark
//     a guard (`status:<name>`) or a row's condition reads, held until its
//     `maintenance` ends it: `maintenance` is a non-empty list, `again` may
//     be written, and `kept_by` is refused.
//
// THIS FILE JUDGES THE SHAPE, NOT THE WORDS INSIDE IT. The top-level words
// are settled; what may stand inside `changes`, `maintenance` and `when_given`,
// and which word `kept_by` accepts, is the rules' own table, which this module
// may not import (C1). A status is carried as canonical JSON in the author's
// words; the session compiles it with the rules when it launches and when a
// row gives it.

// StatusSpec is one authored status, kept in the author's words. The loader
// judges the top-level keys and their shape, not the values the rules accept.
type StatusSpec map[string]any

// The words a status is written with, in the order a refusal lists them.
const (
	statusName        = "name"
	statusChanges     = "changes"
	statusMaintenance = "maintenance"
	statusAgain       = "again"
	statusWhenGiven   = "when_given"
	statusKeptBy      = "kept_by"
)

var statusWords = []string{statusName, statusChanges, statusMaintenance, statusAgain, statusWhenGiven, statusKeptBy}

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
// and not again at every row that names it.
func statusesDeclared(statuses map[string]StatusSpec, names ConditionNames, add errSink) map[string]bool {
	declared := make(map[string]bool, len(statuses))
	for _, id := range sortedStatusIDs(statuses) {
		at := "statuses." + id
		declared[id] = true
		if _, clash := names[id]; clash {
			// One id would read as two things: with the rulebook's names
			// given, a site's own status may not take a condition's id.
			add(at, fmt.Sprintf("`%s` is a condition of the rules; a site's own status needs another id", id))
		}
		if strings.TrimSpace(id) == "" {
			add("statuses", "a status has an empty id")
			continue
		}
		st := statuses[id]
		if st == nil {
			add(at, "a status is written with "+strings.Join(statusWords, ", "))
			continue
		}
		for _, key := range sortedKeys(st) {
			if !containsWord(statusWords, key) {
				add(at+"."+key, fmt.Sprintf("%q is not a word of a status: a status is written with %s",
					key, strings.Join(statusWords, ", ")))
			}
		}
		if name, ok := st[statusName].(string); !ok || strings.TrimSpace(name) == "" {
			add(at+"."+statusName, "a status needs a name: the words a player sees")
		}
		_, changesWritten := st[statusChanges]
		_, whenGivenWritten := st[statusWhenGiven]
		_, maintenanceWritten := st[statusMaintenance]
		_, againWritten := st[statusAgain]
		switch {
		case changesWritten:
			for _, list := range []string{statusChanges, statusMaintenance} {
				items, ok := st[list].([]any)
				if !ok || len(items) == 0 {
					what := "what the status changes"
					if list == statusMaintenance {
						what = "what ends the status"
					}
					add(at+"."+list, fmt.Sprintf("a status needs %s as a non-empty list: %s", list, what))
				}
			}
			if !againWritten {
				add(at+"."+statusAgain, "a status says what a second giving does: write again")
			}
		case !whenGivenWritten:
			// Only a name and an end (rpg-project#1653, rulings 34-36): a mark
			// held until its end, read by a guard or a row's condition.
			if !maintenanceWritten {
				add(at+"."+statusMaintenance, "a status that changes nothing needs an end: write maintenance, what ends it")
			} else if items, ok := st[statusMaintenance].([]any); !ok || len(items) == 0 {
				add(at+"."+statusMaintenance, "a status needs maintenance as a non-empty list: what ends the status")
			}
		default:
			// It holds nothing: nothing ends it, and every giving does its
			// when_given.
			if maintenanceWritten {
				add(at+"."+statusMaintenance, "a status with no changes holds nothing, so nothing ends it: remove maintenance")
			}
			if againWritten {
				add(at+"."+statusAgain, "a status with no changes holds nothing, so every giving does its when_given: remove again")
			}
		}
		if whenGivenWritten {
			if items, ok := st[statusWhenGiven].([]any); !ok || len(items) == 0 {
				add(at+"."+statusWhenGiven, "when_given, when written, is a non-empty list: what the status does once, when it is first given")
			}
		}
		if keptBy, written := st[statusKeptBy]; written {
			word, ok := keptBy.(string)
			switch {
			case !changesWritten:
				add(at+"."+statusKeptBy, "a status with no changes holds nothing, so there is nothing to keep up: remove kept_by")
			case !ok || word == "" || strings.IndexFunc(word, unicode.IsSpace) >= 0:
				add(at+"."+statusKeptBy, "kept_by, when written, is one word")
			}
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
// id, the status's canonical JSON and who receives it.
//
// NEVER NIL FOR A NAMED STATUS: a status the site does not carry (refused by
// the grammar first) still compiles to a grant, with no block, and the
// encounter refuses that grant when it is built ("whose authored block is
// not a JSON object") — so a row that names a status can never compile
// quietly without its grant.
func statusGrantOf(a ApplyStatusSpec, statuses map[string]json.RawMessage) *encounter.StatusGrant {
	grant := &encounter.StatusGrant{ID: a.Status, Status: append(json.RawMessage(nil), statuses[a.Status]...), To: a.To}
	if a.Until != nil {
		grant.Until = &encounter.StatusUntil{Rounds: a.Until.Rounds}
	}
	return grant
}

// ConditionNames is the rulebook's conditions an author may READ by the
// `status:` word (rpg-project#1654, ruling 37 on rpg-project#851): each id and
// the name players see. It reaches this module as an input, as senders do,
// because the rulebook is not imported here. Nil is today: no condition is
// readable, and every sentence is what it was. It never widens what a row may
// GIVE: `apply_status` and a thing's `give` name only the site's own statuses.
type ConditionNames map[string]string

// ToolNames is the rulebook's tools a rolled way's `tool:` may name
// (rpg-project#1821): each tool's own id and the name players see, such as
// `thieves-tools` to `Thieves' Tools`. It reaches this module as an input, as
// [ConditionNames] does, because the rulebook is not imported here. Nil judges
// nothing: a tool that is not a custom item of the site is accepted as written.
type ToolNames map[string]string

// ItemNames is the rulebook's items a placed thing may BE (rpg-project#1825):
// each item's own id and the name players see, such as `longsword` to
// `Longsword`. It reaches this module as an input, as [ToolNames] does,
// because the rulebook is not imported here. Nil is today: no rulebook item is
// known, and `item:` names only a custom item of the site.
type ItemNames map[string]string

// readableStatus reports whether `status:<id>` can be read: the site declares
// it, or the rulebook names it.
func readableStatus(declared map[string]bool, names ConditionNames, id string) bool {
	if declared[id] {
		return true
	}
	_, ok := names[id]
	return ok
}

// nearestConditionsSuffix is what a refusal adds, when the rulebook's names
// were given, to the sentence about an unreadable status: the conditions of
// the rules nearest to the id by edit distance, at most three. Empty with no
// names, so a load without them says what it always said.
func nearestConditionsSuffix(names ConditionNames, id string) string {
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
		return "; the conditions of the rules are readable too, by their ids"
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
	return "; the nearest conditions of the rules are " + strings.Join(ids, ", ")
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
