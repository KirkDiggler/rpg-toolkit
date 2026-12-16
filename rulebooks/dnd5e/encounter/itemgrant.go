// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// ItemGrant identifies a rulebook item or carries a custom item as its author
// wrote it. The encounter neither looks up the ref nor reads inside the block.
type ItemGrant struct {
	// ID is the full toolkit ref for a rulebook item, or the plain id under
	// the site's customItems for a custom item.
	ID string `json:"id"`

	// Name is the display name from the handed-in table or the authored block.
	Name string `json:"name,omitempty"`

	// Item is the custom item's authored block as canonical JSON. A rulebook
	// item has no block.
	Item json.RawMessage `json:"item,omitempty"`

	// Count is how many of it there are; zero means one. Only a rulebook
	// thing is counted.
	Count int `json:"count,omitzero"`
}

// Ref returns the parsed rulebook reference, or nil and false for a custom item.
func (g ItemGrant) Ref() (*core.Ref, bool) {
	ref, err := core.ParseString(g.ID)
	return ref, err == nil
}

// validateItemGrant checks the grant's shape: a ref has no authored block and
// a nonnegative count; a plain id has a JSON object and no count.
func validateItemGrant(what string, g ItemGrant) error {
	if g.ID == "" {
		return fmt.Errorf("%s has an item with no id", what)
	}
	if _, rulebook := g.Ref(); rulebook {
		if len(bytes.TrimSpace(g.Item)) != 0 {
			return fmt.Errorf("%s has the rulebook item %q with an authored block: a rulebook item is written by ref", what, g.ID)
		}
		if g.Count < 0 {
			return fmt.Errorf("%s has the rulebook item %q with a count of %d", what, g.ID, g.Count)
		}

		return nil
	}
	if g.Count != 0 {
		return fmt.Errorf("%s has item %q with a count: only a rulebook item is counted", what, g.ID)
	}
	trimmed := bytes.TrimSpace(g.Item)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return fmt.Errorf("%s has item %q, whose authored block is not a JSON object", what, g.ID)
	}
	return nil
}

// validateEquipment refuses a member's equipment when any grant is
// malformed ([validateItemGrant]) or one id is named twice: an item is
// equipped once.
func validateEquipment(what string, equipment []ItemGrant) error {
	seen := make(map[string]bool, len(equipment))
	for _, g := range equipment {
		if err := validateItemGrant(what, g); err != nil {
			return err
		}
		if seen[g.ID] {
			return fmt.Errorf("%s has item %q equipped twice", what, g.ID)
		}
		seen[g.ID] = true
	}
	return nil
}

// cloneItemGrant is a grant whose block no caller's slice can reach.
func cloneItemGrant(g ItemGrant) ItemGrant {
	g.Item = bytes.Clone(g.Item)
	return g
}

// cloneEquipment is a deep copy of a member's equipment; nil stays nil, so a
// member with none writes nothing.
func cloneEquipment(equipment []ItemGrant) []ItemGrant {
	if len(equipment) == 0 {
		return nil
	}
	out := make([]ItemGrant, len(equipment))
	for i, g := range equipment {
		out[i] = cloneItemGrant(g)
	}
	return out
}

// cloneItem is a deep copy of a prop's item; nil stays nil.
func cloneItem(g *ItemGrant) *ItemGrant {
	if g == nil {
		return nil
	}
	c := cloneItemGrant(*g)
	return &c
}
