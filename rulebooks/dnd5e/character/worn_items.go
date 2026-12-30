// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"maps"
	"slices"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GrantedAbilityInput names one grant of one item the character owns.
type GrantedAbilityInput struct {
	ItemID string
	Grant  string
}

// GrantedAbilityOutput is what the gate needs: the description to run. Its
// cost names the item's pool by [ItemPoolKey], which the character's own
// ledger answers while the item's abilities are in play ([Character.abilitiesInPlay]).
type GrantedAbilityOutput struct {
	Definition *actions.Definition
}

// ItemPoolKey is the key of a pool an owned item keeps, as a cost names it
// and as the character's ledger answers it. It is compared whole, never
// parsed back.
func ItemPoolKey(itemID, pool string) coreResources.ResourceKey {
	return coreResources.ResourceKey("item:" + itemID + "/" + pool)
}

// GrantedAbility answers for one grant of one item whose abilities are in
// play, a worn item or a thing used from the pack ([Character.abilitiesInPlay]):
// the description the gate runs, asked of the rulebook's named ability like a
// class feature's. Its
// cost names the item's pool, so one call pays the slot and the item's use:
//
//	combat.Pay(character, out.Definition.Cost)
//
// An item not owned, an item that has a slot and is not worn and a grant the
// item does not have are refused, each naming the item, and so is a description that puts a status on
// its user while she holds it ("already raging"). [Character.AbilityDefinition] is untouched:
// it answers for the character's own features only.
func (c *Character) GrantedAbility(in *GrantedAbilityInput) (*GrantedAbilityOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "granted ability input is required")
	}
	item, ok := c.ownedItem(in.ItemID)
	if !ok {
		return nil, rpgerr.Newf(rpgerr.CodeNotFound, "item %q is not owned", in.ItemID)
	}
	if !c.abilitiesInPlay(item) {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidState, "item %q (%s) is not equipped", item.ID, item.Description.Name)
	}
	definition, err := itemDefinition(item, in.Grant, c.gameOfStatuses())
	if err != nil {
		return nil, err
	}
	if err := features.RefuseHeldStatus(&features.RefuseHeldStatusInput{Definition: definition, Holder: c, Game: c.gameOfStatuses()}); err != nil {
		return nil, err
	}
	return &GrantedAbilityOutput{Definition: definition}, nil
}

// isWorn reports whether an item's id is in an equipment slot.
func (c *Character) isWorn(id string) bool {
	for _, held := range c.equipmentSlots {
		if held == id {
			return true
		}
	}
	return false
}

// abilitiesInPlay says whether an owned item's abilities and counts are in
// play for this character: offered, found by their pool key, spent and shown.
// It is true when the item is worn, and when it has no slot and has grants, a
// thing used from the pack. An item that is only carried has no grants, and an
// item with a slot that is not worn is in neither case.
func (c *Character) abilitiesInPlay(item magicitems.Data) bool {
	if c.isWorn(item.ID) {
		return true
	}
	return len(item.Description.Slots) == 0 && len(item.Description.Grants) > 0
}

// itemDefinition is the description of one grant, asked of the rulebook's
// named ability with the item as the giver and the grant's pool as its cost.
func itemDefinition(item magicitems.Data, grantName string, statuses *status.Game) (*actions.Definition, error) {
	grant, ok := item.Description.Grants[grantName]
	if !ok {
		return nil, rpgerr.Newf(rpgerr.CodeNotFound, "item %q (%s) has no grant %q", item.ID, item.Description.Name, grantName)
	}
	ref := item.Description.Ref
	in := &features.DescribeFromRefInput{
		Ref:        grant.Ability,
		Parameters: slices.Clone(grant.Parameters),
		Statuses:   statuses,
		Giver: dnd5eEvents.RollSource{
			Ref:      &ref,
			Name:     item.Description.Name,
			Label:    item.Description.Name,
			SourceID: item.ID,
		},
	}
	if grant.Pool != "" {
		in.Pools = map[coreResources.ResourceKey]int{ItemPoolKey(item.ID, grant.Pool): grant.Uses}
	}
	definition, err := features.DescribeFromRef(in)
	if err != nil {
		return nil, rpgerr.Wrapf(err, "item %q (%s) grant %q", item.ID, item.Description.Name, grantName)
	}
	return definition, nil
}

// itemPool finds the live record behind an item pool key: the index of an
// owned item whose abilities are in play ([Character.abilitiesInPlay]) and the
// pool's name. ok is false for any other key.
func (c *Character) itemPool(key coreResources.ResourceKey) (index int, pool string, ok bool) {
	for i := range c.items {
		for name := range c.items[i].Description.Pools {
			if ItemPoolKey(c.items[i].ID, name) != key {
				continue
			}
			if !c.abilitiesInPlay(c.items[i]) {
				return 0, "", false
			}
			return i, name, true
		}
	}
	return 0, "", false
}

// wornItemAbilities lists one entry for each grant of each item whose abilities
// are in play, worn or used from the pack, in item id then grant name order.
func (c *Character) wornItemAbilities() []AvailableAbility {
	var out []AvailableAbility
	for _, item := range slices.SortedFunc(slices.Values(c.items), func(a, b magicitems.Data) int {
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		}
		return 0
	}) {
		if !c.abilitiesInPlay(item) {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(item.Description.Grants)) {
			out = append(out, c.grantedEntry(item, name))
		}
	}
	return out
}

func (c *Character) grantedEntry(item magicitems.Data, grantName string) AvailableAbility {
	grant := item.Description.Grants[grantName]
	ref := grant.Ability
	entry := AvailableAbility{
		Ref:        &ref,
		Name:       item.Description.Name,
		TargetKind: targetKindForRef(&ref),
		Giver:      &AbilityGiver{ItemID: item.ID, ItemName: item.Description.Name, Grant: grantName},
	}
	fail := func(err error) AvailableAbility {
		entry.Reason, entry.Err = err.Error(), err
		return entry
	}

	definition, err := itemDefinition(item, grantName, c.gameOfStatuses())
	if err != nil {
		return fail(err)
	}
	entry.Name = definition.Name
	entry.Description = definition.Description

	// The cost decides the row: no slot charged is a free action, one slot is
	// that slot's action, more than one is not an action a row can name.
	slot := coreCombat.ActionFree
	if definition.Cost != nil {
		if len(definition.Cost.Slots) > 1 {
			return fail(rpgerr.Newf(rpgerr.CodeInvalidState,
				"item %q (%s) grant %q must cost at most one slot", item.ID, item.Description.Name, grantName))
		}
		for s := range definition.Cost.Slots {
			slot = s
		}
	}
	entry.ActionType = slot
	entry.EconomySlot = economySlotForActionType(slot)

	// The reasons keep the barbarian's own row's order, so a player never
	// reads one fact told two ways: the slot's, then a status she already
	// holds, then the item's count. The count is shown whatever the reason is.
	canUse := c.canUseAbilityByActionType(slot)
	reason := c.actionReason(canUse, slot)
	var refusal error
	if grant.Pool != "" {
		entry.ResourceCurrent = item.Left[grant.Pool]
		entry.ResourceMax = item.Description.Pools[grant.Pool].Maximum
	}
	if canUse {
		if err := features.RefuseHeldStatus(&features.RefuseHeldStatusInput{Definition: definition, Holder: c, Game: c.gameOfStatuses()}); err != nil {
			canUse = false
			reason, refusal = err.Error(), err
		}
	}
	if canUse && grant.Pool != "" && entry.ResourceCurrent < grant.Uses {
		canUse = false
		reason = "the " + item.Description.Name + " has no " + grant.Pool + " left"
	}
	entry.CanUse = canUse
	entry.Reason, entry.Err = reason, refusal
	return entry
}

// itemRestCovers reports whether a rest of one kind refills an item pool
// whose restore_on lists reset: like for like, and a long rest also refills
// what resets on a short one (PHB p.186). It is the item pools' rule alone:
// a class pool fills by its own refill lines, one per event, and never calls
// this. It goes when item pools become the engine's pool
// (mechanics/effects/pools).
func itemRestCovers(rest, reset coreResources.ResetType) bool {
	return reset == rest || (rest == coreResources.ResetLongRest && reset == coreResources.ResetShortRest)
}

// restoreItemPools refills, for every item the character owns, worn or not,
// each pool whose restore_on lists a reset the rest satisfies.
func (c *Character) restoreItemPools(rest coreResources.ResetType) {
	for i := range c.items {
		for name, pool := range c.items[i].Description.Pools {
			if slices.ContainsFunc(pool.RestoreOn, func(reset coreResources.ResetType) bool {
				return itemRestCovers(rest, reset)
			}) {
				c.items[i].Left[name] = pool.Maximum
			}
		}
	}
}

// useUpItem removes the item at index i when a spend has used it up: it has no
// slot, every pool of it is at zero and no pool of it refills. A worn item is
// never used up, and neither is one whose grants cost no pool, since it has no
// pool to run out. The item is recorded for [Character.UsedUpItems].
func (c *Character) useUpItem(i int) {
	item := c.items[i]
	if len(item.Description.Slots) != 0 || len(item.Description.Pools) == 0 {
		return
	}
	for name, pool := range item.Description.Pools {
		if len(pool.RestoreOn) > 0 || item.Left[name] > 0 {
			return
		}
	}
	c.usedUp = append(c.usedUp, UsedUpItem{ID: item.ID, Name: item.Description.Name})
	c.items = slices.Delete(slices.Clone(c.items), i, i+1)
}
