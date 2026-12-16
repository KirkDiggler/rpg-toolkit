// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// custom_items.go is A CUSTOM ITEM AN AUTHOR WROTE (rpg-project#850,
// rpg-project#1166): the root's `customItems:`, a creature's `equipment:` and
// a prop's `item:`.
//
//	customItems:
//	  lieutenants-cloak:
//	    name: Lieutenant's cloak
//	    slot: cloak
//	    unique: true
//	    charges: { max: 1, refills: { on: [short rest, long rest] } }
//	    lets:
//	      - use: second wind
//	        with: { level: 1 }
//	        cost: { charges: 1 }
//
// THIS FILE JUDGES THE SHAPE, NOT THE WORDS INSIDE IT, as statuses.go does.
// The five top-level words are settled; which slots exist, what `charges`
// holds and which abilities `lets` may name are the rules' own table, which
// this module may not import. So an item is refused here for a missing or
// misspelt top-level word and for an empty list, and carried as canonical JSON
// in the author's words; the rules judge what is inside when a run starts.
// A RUN TAKES THEM BY [encounter.Encounter.Loot]: a body's equipment, and a
// placed prop that is an item (rpg-project#1825). A prop's `item:` may also name
// an item of the rulebook by full ref ([ItemNames]), with an optional `count:`.
//
// THE ONE THING INSIDE `lets` THIS FILE READS is a `give` that names a status
// (rpg-project#1551): `give: { status: <id>, until: { rounds: N } }`. A thing
// is carried out of the run it was given in, so it cannot look the status up
// in a site's table; the compiler copies the named status's block into the
// item's compiled block, beside the name, under `defined`:
//
//	give: { status: bulls-strength, until: { rounds: 10 }, defined: { name: ..., changes: ... } }
//
// It is the SAME bytes a line's `apply_status` carries for that status
// ([statusesOf]), copied unread. Three words of a `give` are known here
// (`status`, `until`, `defined`); nothing else inside `lets` is, and a `give`
// with no `status` (a heal) compiles as it always did.

// CustomItemSpec is one authored custom item, kept in the author's words:
// `name` and the optional `slot`, `lets`, `unique` and `charges`. Only those
// keys and their shape are judged here.
type CustomItemSpec map[string]any

// The words an item is written with, in the order a refusal lists them.
const (
	itemName    = "name"
	itemSlot    = "slot"
	itemUnique  = "unique"
	itemCharges = "charges"
	itemLets    = "lets"
)

var itemWords = []string{itemName, itemSlot, itemUnique, itemCharges, itemLets}

// plainItem is an item with every map in it a plain map[string]any. YAML
// decodes the maps nested inside a named map type as that same named type, and
// [unwritable] knows only the plain one and a status's; an item is read here as
// the plain shape it is.
func plainItem(it CustomItemSpec) map[string]any {
	out, _ := plainValue(map[string]any(it)).(map[string]any)
	return out
}

// plainValue copies v with every [CustomItemSpec] in it as a map[string]any.
func plainValue(v any) any {
	switch x := v.(type) {
	case CustomItemSpec:
		return plainValue(map[string]any(x))
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = plainValue(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = plainValue(val)
		}
		return out
	default:
		return v
	}
}

// sortedItemIDs is every declared item id, in order.
func sortedItemIDs(items map[string]CustomItemSpec) []string {
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// itemIDsOf is every declared item id, a misshapen one included.
func itemIDsOf(items map[string]CustomItemSpec) map[string]bool {
	out := make(map[string]bool, len(items))
	for id := range items {
		out[id] = true
	}
	return out
}

// itemIDWritable reports whether an id is non-empty and made of letters,
// digits, `-` and `_`.
func itemIDWritable(id string) bool {
	if id == "" {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// customItemsDeclared judges the shape of every item under `customItems:` at
// its path and returns the ids a creature's `equipment:` and a prop's `item:`
// may name: every declared one, a refused one included, so a misshapen item is
// reported once, at itself, and not again at everything that names it.
// statusIDs is the site's declared statuses, which a thing's `give` may name.
func customItemsDeclared(items map[string]CustomItemSpec, statusIDs map[string]bool, add errSink) map[string]bool {
	declared := make(map[string]bool, len(items))
	for _, id := range sortedItemIDs(items) {
		at := "customItems." + id
		declared[id] = true
		if _, err := core.ParseString(id); err == nil {
			add(at, fmt.Sprintf("%q is a ref: write a plain id for a custom item", id))
			continue
		}
		if !itemIDWritable(id) {
			add(at, fmt.Sprintf("%q is not a custom item id: write letters, digits, - and _", id))
			continue
		}
		if items[id] == nil {
			add(at, "a custom item is written with "+strings.Join(itemWords, ", "))
			continue
		}
		it := plainItem(items[id])
		for _, key := range sortedKeys(it) {
			if !containsWord(itemWords, key) {
				add(at+"."+key, fmt.Sprintf("%q is not a word of a custom item: a custom item is written with %s",
					key, strings.Join(itemWords, ", ")))
			}
		}
		if name, ok := it[itemName].(string); !ok || strings.TrimSpace(name) == "" {
			add(at+"."+itemName, "a custom item needs a name: the words a player sees")
		}
		// THREE KINDS OF ITEM (rpg-project#1451, #1521). No `slot`, no `lets` and
		// no `charges` is an item that is only carried: a key, a toy, a letter.
		// `lets` with no `slot` is a thing used from the pack: carried, and used
		// without being worn. `lets` with a `slot` is a worn one. `slot` and
		// `charges` each stand only beside `lets`: a slot is where what it lets
		// its holder do is worn, and charges are spent by it.
		slot, slotWritten := it[itemSlot]
		_, letsWritten := it[itemLets]
		_, chargesWritten := it[itemCharges]
		if slotWritten {
			if s, ok := slot.(string); !ok || strings.TrimSpace(s) == "" {
				add(at+"."+itemSlot, "a custom item's slot, when written, is text that is not empty, and names where it is worn")
			}
		}
		if slotWritten || letsWritten || chargesWritten {
			if lets, ok := it[itemLets].([]any); !ok || len(lets) == 0 {
				add(at+"."+itemLets, "a custom item needs lets as a non-empty list: what it lets its holder do, "+
					"which is what its charges are spent by and what a slot is for")
			}
		}
		if lets, ok := it[itemLets].([]any); ok {
			thingsNameStatuses(at, id, lets, statusIDs, add)
		}
		if unique, written := it[itemUnique]; written {
			if _, ok := unique.(bool); !ok {
				add(at+"."+itemUnique, `"unique" is true or false: true means a character owns at most one of this item`)
			}
		}
		if charges, written := it[itemCharges]; written {
			if _, ok := charges.(map[string]any); !ok {
				add(at+"."+itemCharges, "charges, when written, is a mapping: how many uses the item has and when they come back")
			}
		}
		if where, value, bad := unwritable(it, ""); bad {
			add(at, fmt.Sprintf("the value %s at %s cannot be written: a custom item holds only text, whole numbers, "+
				"yes/no, and lists and maps of those", value, where))
		}
	}
	return declared
}

// The words of a `give` this file knows (rpg-project#1551).
const (
	giveWord    = "give"
	giveStatus  = "status"
	giveUntil   = "until"
	giveDefined = "defined"
)

// thingsNameStatuses judges every `give` in an item's `lets` that names a
// status: the name is text and a status of this site; `until`, when written,
// is judged by [untilDefects], the judge of a line's `apply_status.until`;
// `defined` is the compiler's to write and is refused when an author does.
// A `give` with no `status` is not read.
func thingsNameStatuses(at, id string, lets []any, statusIDs map[string]bool, add errSink) {
	for i, entry := range lets {
		e, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		give, ok := e[giveWord].(map[string]any)
		if !ok {
			continue
		}
		where := fmt.Sprintf("%s.lets[%d].%s", at, i, giveWord)
		if _, written := give[giveDefined]; written {
			add(where+"."+giveDefined, fmt.Sprintf("the item %q writes defined in lets[%d]: a site's thing names a status "+
				"of statuses: and the compiler carries it, so remove defined", id, i))
		}
		status, named := give[giveStatus]
		if !named {
			continue
		}
		name, isText := status.(string)
		switch {
		case !isText:
			add(where+"."+giveStatus, fmt.Sprintf("the item %q gives a status in lets[%d] and writes it as something other than text: "+
				"write give: { status: <id> } naming a status of this site (%s)", id, i, declaredStatusList(statusIDs)))
		case !statusIDs[name]:
			add(where+"."+giveStatus, fmt.Sprintf("the item %q gives the status %q in lets[%d], and no status of this site has that id (%s)",
				id, name, i, declaredStatusList(statusIDs)))
		}
		if until, written := give[giveUntil]; written {
			untilDefects(where+"."+giveUntil, statusUntilOf(until), add)
		}
	}
}

// statusUntilOf reads a thing's `until` as the spec a line's `until` decodes
// to, so [untilDefects] judges both: the same shapes, kept for the same
// sentences.
func statusUntilOf(v any) *StatusUntilSpec {
	u := &StatusUntilSpec{}
	if v == nil {
		u.empty = true
		return u
	}
	m, ok := v.(map[string]any)
	switch {
	case !ok:
		u.notMapping = true
		return u
	case len(m) == 0:
		u.empty = true
		return u
	}
	for _, key := range sortedKeys(m) {
		if key != "rounds" {
			u.others = append(u.others, key)
			continue
		}
		switch n := m[key].(type) {
		case int:
			u.Rounds = n
		case int64:
			u.Rounds = int(n)
		case uint64:
			u.Rounds = math.MaxInt32
		default:
			u.notNumber = true
		}
	}
	return u
}

// carryStatuses copies, into every `give` of the item that names a status,
// the status's compiled block under `defined`: the SAME bytes a line's grant
// carries for it. A name the site does not carry is an error, never a thing
// quietly left without its status.
func carryStatuses(it map[string]any, statuses map[string]json.RawMessage) (string, bool) {
	lets, _ := it[itemLets].([]any)
	for i, entry := range lets {
		e, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		give, ok := e[giveWord].(map[string]any)
		if !ok {
			continue
		}
		name, ok := give[giveStatus].(string)
		if !ok {
			continue
		}
		block, ok := statuses[name]
		if !ok {
			return fmt.Sprintf("lets[%d] gives the status %q, and no status of this site has that id", i, name), false
		}
		give[giveDefined] = append(json.RawMessage(nil), block...)
	}
	return "", true
}

// customItemsOf compiles every declared item to canonical JSON — keys sorted
// at every depth — so an item hashes the same however its YAML was laid out.
// Empty when the site declares none.
//
// EVERY PLACE A CUSTOM ITEM IS CARRIED goes through this one output
// ([itemGrantOf]), so the status a thing names is copied in here once
// ([carryStatuses]), from the site's compiled statuses.
//
// FAILS CLOSED: an item that cannot be written is an error naming it, never an
// item quietly dropped.
func customItemsOf(items map[string]CustomItemSpec, statuses map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	out := make(map[string]json.RawMessage, len(items))
	for _, id := range sortedItemIDs(items) {
		it := plainItem(items[id])
		if where, value, bad := unwritable(it, ""); bad {
			return nil, &itemError{id: id, message: fmt.Sprintf("the value %s at %s cannot be written", value, where)}
		}
		if message, ok := carryStatuses(it, statuses); !ok {
			return nil, &itemError{id: id, message: message}
		}
		raw, err := json.Marshal(it)
		if err != nil {
			return nil, &itemError{id: id, message: "it cannot be written: " + err.Error()}
		}
		out[id] = raw
	}
	return out, nil
}

// itemError is a declared item the compiler cannot carry, at its path.
type itemError struct{ id, message string }

func (e *itemError) Error() string { return "customItems." + e.id + ": " + e.message }

// itemGrantOf is one item as the encounter carries it: the id and the item's
// canonical JSON, copied so no two holders share bytes.
//
// NEVER NIL FOR A NAMED ITEM: an item the site does not carry (refused by the
// grammar first) still compiles to a grant with no block, and the encounter
// refuses that grant when it is built.
func itemGrantOf(id string, items map[string]json.RawMessage) encounter.ItemGrant {
	return encounter.ItemGrant{ID: id, Name: nameOfItem(items[id]), Item: append(json.RawMessage(nil), items[id]...)}
}

// nameOfItem is the `name` word of a compiled item block, copied beside the
// block so the encounter can say what was taken without reading inside it. The
// format already refused an item whose name is not non-empty text, so a block
// with none (no such item) gives an empty name.
func nameOfItem(block json.RawMessage) string {
	var named struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(block, &named); err != nil {
		return ""
	}
	return named.Name
}

// equipmentOf is the grants a creature's `equipment:` names, in the author's
// order. Nil when it names none, so a creature with none compiles as it did
// before this word.
func equipmentOf(ids []string, items map[string]json.RawMessage) []encounter.ItemGrant {
	if len(ids) == 0 {
		return nil
	}
	out := make([]encounter.ItemGrant, len(ids))
	for i, id := range ids {
		out[i] = itemGrantOf(id, items)
	}
	return out
}

// declaredItemList is the declared ids as a refusal lists them.
func declaredItemList(declared map[string]bool) string {
	if len(declared) == 0 {
		return "this site declares no custom items"
	}
	ids := make([]string, 0, len(declared))
	for id := range declared {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return "the custom items declared are " + strings.Join(ids, ", ")
}

// bindingEquipment refuses a creature that has an item equipped this site does
// not declare, or one twice — [bindingHolds]' shape for the item an
// `equipment:` entry names, at the entry's own path.
func bindingEquipment(g *grammar, path, id string, equipment []string, declared map[string]bool) {
	seen := make(map[string]bool, len(equipment))
	for j, item := range equipment {
		at := fmt.Sprintf("%s.equipment[%d]", path, j)
		switch {
		case !declared[item]:
			g.fail(at, "%q has the item %q equipped, and no custom item in this site has that id (%s)",
				id, item, declaredItemList(declared))
		case seen[item]:
			g.fail(at, "%q has the item %q equipped twice: an item is equipped once", id, item)
		}
		seen[item] = true
	}
}

// bindingItem judges an item's identity and count, and refuses item props
// that are also holdable or hold intel.
func bindingItem(g *grammar, path, id string, b RoomPropBinding, declared map[string]bool) {
	if b.Item == "" {
		if b.Count != 0 {
			g.fail(path+".count", "%q has a count and is no item: a count says how many of an item there are: "+
				"write item with count, or drop the count", id)
		}
		return
	}
	ref, err := core.ParseString(b.Item)
	custom := err != nil && declared[b.Item]
	g.propItemWord(path+".item", b.Item, ref, custom)
	if b.Count < 0 {
		g.fail(path+".count", "%q has a count of %d: %s", id, b.Count, errCountBelowOne)
	}
	if b.Count != 0 && custom {
		g.fail(path+".count", "%q is the custom item %q and has a count: only an item of the rulebook is counted",
			id, b.Item)
	}
	if b.Holdable {
		g.fail(path+".holdable", "%q is an item and is holdable: a thing is held in the hands or taken as an item, "+
			"not both: write item or holdable", id)
	}
	if len(b.Holds) > 0 {
		g.fail(path+".holds", "%q is an item and holds intel: what an item teaches is not built: write item or holds", id)
	}
}

// propItemWord judges the full ref against the handed-in item table, or
// accepts the site's own plain id. A nil table knows no rulebook items.
func (g *grammar) propItemWord(at, id string, ref *core.Ref, custom bool) {
	const form = "dnd5e:<weapons|armor|tools|equipment>:<id>"
	if ref == nil {
		if !custom {
			g.fail(at, "%q: an item is a rulebook item written %s, or an item this site declares under customItems", id, form)
		}
		return
	}
	if ref.Module != moduleDND5e || !isItemRefType(ref.Type) {
		g.fail(at, "%q is not a dnd5e item ref: write %s", id, form)
		return
	}
	if _, known := g.itemNames[id]; !known {
		g.fail(at, "%q is not a known rulebook item: write a %s from the rulebook", id, form)
	}
}

// isItemRefType reports whether a rulebook ref type can name a placed item.
func isItemRefType(typ core.Type) bool {
	switch typ {
	case typeWeapons, typeArmor, typeTools, typeEquipment:
		return true
	default:
		return false
	}
}

// HasRequirement is one `has` requirement a compiled site's lines ask, for a
// host to answer (rpg-project#1448): the encounter's own type, so the compiled
// site and a running encounter say it in one shape.
type HasRequirement = encounter.HasRequirement

// HasRequirements is every distinct `has` requirement the site's lines ask,
// sorted by key, once each however many lines ask it: the creatures' lines,
// the props' and the placed props' (a `has` is a line's alone). It is what a
// host must answer: for each, whether a member meets it, read off the sheet
// and handed to the doors that weigh a line ([encounter.SpeakInput.Has],
// [encounter.Encounter.OptionsForHaving]). It is read off the compiled lines
// and is not a field, so a site that asks nothing hashes as it always did.
func (c *Compiled) HasRequirements() []HasRequirement {
	lines := make([][]encounter.Option, 0, len(c.Monsters)+len(c.Field.Props)+len(c.Field.Placed))
	for _, m := range c.Monsters {
		lines = append(lines, m.Options)
	}
	for _, p := range c.Field.Props {
		lines = append(lines, p.Options)
	}
	for _, p := range c.Field.Placed {
		lines = append(lines, p.Options)
	}

	return encounter.HasRequirementsIn(lines...)
}
