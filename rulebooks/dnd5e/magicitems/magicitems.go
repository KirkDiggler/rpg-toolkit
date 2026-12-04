// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package magicitems is the data of an item a character owns and keeps its
// own counts for: a description copied onto the character with the item, and
// the item's own record of what is left in each pool it carries.
//
// An item holds a [kits.Kit], the counts and what they let its wearer use, and
// keeps its own fields for them so that its saved shape is what it always was.
//
// It is a leaf. It knows the rulebook's kit (which knows the named abilities)
// and nothing of the sheet that holds an item, the slots a sheet reads as
// weapons and armour, or any gate that asks an item to pay.
package magicitems

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/kits"
)

// Description is the whole of what an item is, as an author writes it.
type Description struct {
	// Ref is which item this is a copy of.
	Ref core.Ref `json:"ref"`
	// Name is what a player sees, "Lieutenant's cloak".
	Name string `json:"name"`
	// Slots are where it may be worn, as sheet slot names. None, with no
	// grants and no pools, is an item that is only carried ([Description.Carried]);
	// none, with grants, is a thing used from the pack: its grants are offered
	// while the character owns it, and nothing is worn.
	Slots []string `json:"slots"`
	// Unique says a character owns at most one of this item. Absent reads as
	// false: an item owned in number.
	Unique bool `json:"unique,omitempty"`
	// Pools are its own counts, by name.
	Pools map[string]Pool `json:"pools,omitempty"`
	// Grants are what it grants, by name: while it is worn when it names a
	// slot, while it is owned when it names none.
	Grants map[string]Grant `json:"grants"`
	// Worth is what the author stamped it as worth, in coin, when it was
	// copied. Absent is no stamped worth.
	Worth *currency.Money `json:"worth,omitempty"`
}

// FormatCurrent is the number of the shape of a copy built here.
const FormatCurrent = 1

// Stamp is where a copy came from. The host that lands a thing on a sheet
// supplies it: this package knows no sites.
type Stamp struct {
	// Site is the site's key.
	Site string `json:"site"`
	// Item is the item's id in that site.
	Item string `json:"item"`
	// Version is the site's version when the copy was made.
	Version string `json:"version"`
}

// Pool is one count the item keeps for itself. It is the kit's.
type Pool = kits.Pool

// Grant is one ability the item grants, with the values the item supplies. It
// is the kit's.
type Grant = kits.Grant

// Data is one item a character owns: its description and its own record.
type Data struct {
	// ID is this item, not its kind.
	ID string `json:"id"`
	// Description is copied onto the character with the item.
	Description Description `json:"description"`
	// Left is what is left in each pool.
	Left map[string]int `json:"left,omitempty"`
	// From is where the copy came from.
	From Stamp `json:"from"`
	// Format is the number of the shape of this record, [FormatCurrent].
	Format int `json:"format"`
}

// New returns an item with every pool full, stamped with where it was copied
// from and the current format. The description is copied.
func New(id string, description Description, from Stamp) (Data, error) {
	d := Data{ID: id, Description: description.Clone(), From: from, Format: FormatCurrent}
	if len(d.Description.Pools) > 0 {
		d.Left = make(map[string]int, len(d.Description.Pools))
		for name, pool := range d.Description.Pools {
			d.Left[name] = pool.Maximum
		}
	}
	if err := d.Validate(); err != nil {
		return Data{}, err
	}
	return d, nil
}

// Kit returns the item's counts and what they let its wearer use, as a copy:
// changing it changes nothing in the description.
func (d Description) Kit() kits.Kit {
	return kits.Kit{Pools: d.Pools, Grants: d.Grants}.Clone()
}

// Clone returns a copy that shares no map, slice or byte with the original.
func (d Description) Clone() Description {
	out := d
	out.Slots = slices.Clone(d.Slots)
	k := d.Kit()
	out.Pools = k.Pools
	out.Grants = k.Grants
	if d.Worth != nil {
		worth := *d.Worth
		out.Worth = &worth
	}
	return out
}

// Clone returns a copy that shares no map, slice or byte with the original.
func (d Data) Clone() Data {
	out := d
	out.Description = d.Description.Clone()
	out.Left = maps.Clone(d.Left)
	return out
}

// Carried says the item is only carried: it names no slot, grants nothing and
// keeps no pool. Nothing says "carried" in the saved form; it is these three
// absences together. An item with no slot that has grants is not only carried:
// it is used from the pack. A pool with no grant to spend it on is refused
// ([Description.Validate]).
func (d Description) Carried() bool {
	return len(d.Slots) == 0 && len(d.Grants) == 0 && len(d.Pools) == 0
}

// Validate refuses a description the rulebook cannot run, naming the thing. An
// item that is only carried ([Description.Carried]) is valid, and so is one
// with no slot that has grants.
func (d Description) Validate() error {
	if err := d.Ref.IsValid(); err != nil {
		return fmt.Errorf("item ref %q is invalid: %w", d.Ref.String(), err)
	}
	if d.Name == "" {
		return fmt.Errorf("item %s has an empty name", d.Ref.String())
	}
	if d.Worth != nil && d.Worth.Copper < 0 {
		return fmt.Errorf("item %q has a negative worth", d.Name)
	}
	if len(d.Slots) == 0 {
		// No slot is an item that is only carried, or one used from the pack:
		// what it lets its carrier do is offered while it is owned.
		if d.Carried() {
			return nil
		}
		if len(d.Grants) == 0 {
			return fmt.Errorf("item %q keeps charges that nothing can spend: it names no grant to spend them on", d.Name)
		}
		return kits.Kit{Pools: d.Pools, Grants: d.Grants}.Validate(itemHolder(d.Name))
	}
	seen := make(map[string]struct{}, len(d.Slots))
	for _, slot := range d.Slots {
		if slot == "" {
			return fmt.Errorf("item %q names an empty slot", d.Name)
		}
		if _, dup := seen[slot]; dup {
			return fmt.Errorf("item %q names slot %q more than once", d.Name, slot)
		}
		seen[slot] = struct{}{}
	}
	if len(d.Grants) == 0 {
		return fmt.Errorf("item %q grants nothing: it names no grant", d.Name)
	}
	return kits.Kit{Pools: d.Pools, Grants: d.Grants}.Validate(itemHolder(d.Name))
}

// Validate refuses an item whose description or record cannot stand.
func (d Data) Validate() error {
	if d.ID == "" {
		return fmt.Errorf("item id is empty")
	}
	if err := d.Description.Validate(); err != nil {
		return fmt.Errorf("item %q: %w", d.ID, err)
	}
	if d.From.Site == "" || d.From.Item == "" || d.From.Version == "" {
		return fmt.Errorf("item %q has no record of where it was copied from: it needs the site, the item and the site's version", d.ID)
	}
	if d.Format != FormatCurrent {
		return fmt.Errorf("item %q is a copy in format %d, and this rulebook reads only format %d: a copy records where it was copied from and the format it was written in",
			d.ID, d.Format, FormatCurrent)
	}
	for name := range d.Left {
		if _, ok := d.Description.Pools[name]; !ok {
			return fmt.Errorf("item %q keeps a count for pool %q, which its description does not declare", d.ID, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(d.Description.Pools)) {
		left, ok := d.Left[name]
		if !ok {
			return fmt.Errorf("item %q keeps no count for pool %q", d.ID, name)
		}
		if limit := d.Description.Pools[name].Maximum; left < 0 || left > limit {
			return fmt.Errorf("item %q pool %q holds %d, outside 0 to %d", d.ID, name, left, limit)
		}
	}
	return nil
}

func validName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

// itemHolder is how a kit speaks of an item: `item "Lieutenant's cloak"`, then
// "the item".
func itemHolder(name string) kits.Holder {
	return kits.Holder{Named: fmt.Sprintf("item %q", name), Noun: "the item"}
}
