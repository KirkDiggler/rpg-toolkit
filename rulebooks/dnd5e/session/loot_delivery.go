// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// loot_delivery.go is the session's half of "a looted item lands in the
// looter's inventory". The encounter hands back [encounter.TakenItem] from
// a body or placed thing without interpreting the grant. A rulebook grant
// becomes a catalogue stack; a custom grant becomes a stamped authored item.
// Nothing is equipped by looting.

// siteItemID is the id a site's custom item has on a character's sheet: the
// author's item id, a '-', and the first eight hex digits of a SHA-256 of the
// site key and the author's id, joined by a NUL, which neither can hold.
//
// It is the same for every session and every body of one site, differs for
// another site's item of the same id and for another item, and is made only
// of letters, digits, '-' and '_' (the rules' own rule for an item id). That
// is what lets a character own at most one of a custom item: a second one
// has the id of the first, so the sheet can tell it is the same item
// (rpg-project#850, #1177). An empty site key is allowed and is its own site.
//
// Only an item whose author says `unique: true` is given this id
// (rpg-project#1182); any other is given [takenItemID].
//
// NOTHING IS MIGRATED. A sheet that holds an item under the id this function
// used to make, from a run and a body, keeps it: it is simply another item.
func siteItemID(siteKey, itemID string) string {
	sum := sha256.Sum256([]byte(siteKey + "\x00" + itemID))
	return itemID + "-" + hex.EncodeToString(sum[:])[:8]
}

// takenItemID is the id of a taken item whose author did not say it is
// unique: the author's item id, a '-', and the first eight hex digits of a
// SHA-256 of the session id, the body and the author's id, joined by NULs,
// which none of them can hold.
//
// It is the same when asked twice, differs for another session, another body
// and another item, and is made only of letters, digits, '-' and '_' (the
// rules' own rule for an item id). So a character who loots two bodies that
// wore the same ring, or the same body in two runs, owns two rings, each its
// own item with its own charges (rpg-project#1182).
func takenItemID(sessionID, body, itemID string) string {
	sum := sha256.Sum256([]byte(sessionID + "\x00" + body + "\x00" + itemID))
	return itemID + "-" + hex.EncodeToString(sum[:])[:8]
}

// leaveFor is the ids of the site items the looter already owns, read from
// the sheet alone (the authored rows of its one inventory): every owned item whose description names a site item
// ("site", "items", <x>) and whose id is [siteItemID] of this site and <x>.
// Those are the items the looter leaves on the body, and the sheet is all it
// takes to know them, with no knowledge of the body. A nil sheet owns nothing.
//
// It does NOT read the description's Unique: only a unique item is given the
// site's id now, so only a unique item is left, and a sheet saved under
// session v0.214.0 holds items under the site's id with no `unique` on their
// copied description, which must still be left so a later loot is not refused.
func leaveFor(siteKey string, sheet *character.Data) []string {
	if sheet == nil {
		return nil
	}
	var leave []string
	for _, row := range sheet.Inventory {
		item := row.Authored
		if item == nil {
			continue
		}
		ref := item.Description.Ref
		if ref.Module != "site" || ref.Type != "items" {
			continue
		}
		if item.ID == siteItemID(siteKey, ref.ID) {
			leave = append(leave, ref.ID)
		}
	}
	return leave
}

// deliverTaken puts every taken item on the looter's sheet, in the order the
// encounter gave them. It changes the sheet in memory and nothing else: when
// any item cannot be delivered it returns an error naming that item and the
// caller saves nothing.
//
// Errors: [ErrUnknownContent] when the rules refuse the ref or authored block,
// or the rulebook's own error when an item cannot be made or added.
//
// Each custom copy is STAMPED with where it was copied from (rpg-project#1448): the
// site's key, the item's id in that site, and siteVersion, the content hash
// of the compiled site the run was launched from, so a deliberate repair is
// possible later and an author's edit never reaches a copy by accident.
//
// game is the run's game: a custom item's `give` names a status of it by id
// ([magicitems.CompileInput].Statuses).
func deliverTaken(
	sessionID, siteKey, siteVersion, target string, sheet *character.Data, taken []encounter.TakenItem, game *status.Game,
) error {
	for _, t := range taken {
		if _, rulebook := t.Grant.Ref(); rulebook {
			entry, err := rulebookItemByRef(t.Grant.ID)
			if err != nil {
				return fmt.Errorf("item %q taken from %q: %w", t.Grant.ID, target, err)
			}
			quantity := t.Grant.Count
			if quantity == 0 {
				quantity = 1
			}
			if err := character.AddInventoryItem(sheet, character.InventoryItemData{
				Type: entry.EquipmentType(), ID: entry.EquipmentID(), Quantity: quantity,
			}); err != nil {
				return fmt.Errorf("item %q taken from %q: %w", t.Grant.ID, target, err)
			}
			continue
		}
		compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: t.Grant.ID, Authored: t.Grant.Item, Statuses: game})
		if err != nil {
			return fmt.Errorf("item %q taken from %q: %w: %v", t.Grant.ID, target, ErrUnknownContent, err)
		}
		id := takenItemID(sessionID, target, t.Grant.ID)
		if compiled.Description.Unique {
			id = siteItemID(siteKey, t.Grant.ID)
		}
		item, err := magicitems.New(id, compiled.Description, magicitems.Stamp{
			Site: siteKey, Item: t.Grant.ID, Version: siteVersion,
		})
		if err != nil {
			return fmt.Errorf("item %q taken from %q: %w", t.Grant.ID, target, err)
		}
		if err := character.AddItem(sheet, item); err != nil {
			return fmt.Errorf("item %q taken from %q: %w", t.Grant.ID, target, err)
		}
	}
	return nil
}
