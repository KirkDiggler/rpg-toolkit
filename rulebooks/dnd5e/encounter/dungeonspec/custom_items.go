// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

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
// NOTHING IN A RUN USES THE WORDS YET: looting a body for its equipment and
// taking an item prop are the next slice.

// CustomItemSpec is one authored custom item, kept in the author's words:
// `name`, `slot`, `lets` and the optional `unique` and `charges`. Only those keys and their
// shape are judged here.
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
func customItemsDeclared(items map[string]CustomItemSpec, add errSink) map[string]bool {
	declared := make(map[string]bool, len(items))
	for _, id := range sortedItemIDs(items) {
		at := "customItems." + id
		declared[id] = true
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
		// A CARRIED ITEM (rpg-project#1451): a key, a toy, a letter. No `slot`, no
		// `lets` and no `charges` is an item that is only carried; any of them
		// makes it a worn one, which needs both `slot` and `lets`.
		_, slotWritten := it[itemSlot]
		_, letsWritten := it[itemLets]
		_, chargesWritten := it[itemCharges]
		if slotWritten || letsWritten || chargesWritten {
			if slot, ok := it[itemSlot].(string); !ok || strings.TrimSpace(slot) == "" {
				add(at+"."+itemSlot, "a custom item needs a slot: where it is worn")
			}
			if lets, ok := it[itemLets].([]any); !ok || len(lets) == 0 {
				add(at+"."+itemLets, "a custom item needs lets as a non-empty list: what it lets its wearer do")
			}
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

// customItemsOf compiles every declared item to canonical JSON — keys sorted
// at every depth — so an item hashes the same however its YAML was laid out.
// Empty when the site declares none.
//
// FAILS CLOSED: an item that cannot be written is an error naming it, never an
// item quietly dropped.
func customItemsOf(items map[string]CustomItemSpec) (map[string]json.RawMessage, error) {
	out := make(map[string]json.RawMessage, len(items))
	for _, id := range sortedItemIDs(items) {
		it := plainItem(items[id])
		if where, value, bad := unwritable(it, ""); bad {
			return nil, &itemError{id: id, message: fmt.Sprintf("the value %s at %s cannot be written", value, where)}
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

// bindingItem refuses a prop that is an item this site does not declare, and
// one that is also holdable or holds intel: a thing is held in the hands or
// taken as an item, not both, and what an item teaches is not built.
func bindingItem(g *grammar, path, id string, b RoomPropBinding, declared map[string]bool) {
	if b.Item == "" {
		return
	}
	if !declared[b.Item] {
		g.fail(path+".item", "%q is the item %q, and no custom item in this site has that id (%s)",
			id, b.Item, declaredItemList(declared))
	}
	if b.Holdable {
		g.fail(path+".holdable", "%q is an item and is holdable: a thing is held in the hands or taken as an item, "+
			"not both: write item or holdable", id)
	}
	if len(b.Holds) > 0 {
		g.fail(path+".holds", "%q is an item and holds intel: what an item teaches is not built: write item or holds", id)
	}
}

// HasRequirement is one `has` requirement a compiled site's lines ask, for a
// host to answer (rpg-project#1448): what the host reads off the sheet.
type HasRequirement struct {
	// Key is what the host hands back, among the keys it meets, to a door
	// that weighs a line ([encounter.SpeakInput.Has]).
	Key encounter.HasKey

	// Item is the item's id, for a requirement of an item; empty for a sum.
	Item string

	// Coins is the amount as written, "5 gp", for a requirement of a sum; the
	// host reads the unit and refuses one it does not know. Empty for an item.
	Coins string
}

// HasRequirements is every distinct `has` requirement the site's lines ask,
// sorted by key, once each however many lines ask it: the creatures' lines,
// the props' and the placed props' (a `has` is a line's alone). It is what a
// host must answer: for each, whether a member meets it, read off the sheet
// and handed to the doors that weigh a line ([encounter.SpeakInput.Has],
// [encounter.Encounter.OptionsForHaving]). It is read off the compiled lines
// and is not a field, so a site that asks nothing hashes as it always did.
func (c *Compiled) HasRequirements() []HasRequirement {
	seen := map[encounter.HasKey]bool{}
	var out []HasRequirement
	var visit func(t encounter.Trigger)
	visit = func(t encounter.Trigger) {
		switch v := t.(type) {
		case encounter.TriggerNot:
			visit(v.Inner)
		case encounter.TriggerHas:
			if seen[v.Key] {
				return
			}
			seen[v.Key] = true
			// A sum has a space in it (`5 gp`), and an id has none: the
			// compiler refused any other shape of either.
			if strings.Contains(string(v.Key), " ") {
				out = append(out, HasRequirement{Key: v.Key, Coins: string(v.Key)})
			} else {
				out = append(out, HasRequirement{Key: v.Key, Item: string(v.Key)})
			}
		}
	}
	lines := func(options []encounter.Option) {
		for _, o := range options {
			for _, r := range o.Requires {
				visit(r)
			}
		}
	}
	for _, m := range c.Monsters {
		lines(m.Options)
	}
	for _, p := range c.Field.Props {
		lines(p.Options)
	}
	for _, p := range c.Field.Placed {
		lines(p.Options)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })

	return out
}
