// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"sort"
	"strings"

	"context"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

// given.go is the session's half of "a row gives an item or coins"
// (rpg-project#1448, step 3). The encounter returns what a landed row gave
// ([encounter.GivenThing]) once per member per run and touches no sheet; this
// lands it, as loot's delivery lands a taken item.
//
// IT LANDS INSIDE THE VERB'S ONE COMMIT, never after: the encounter's mark
// that a thing was given is saved only by that commit, so a give that cannot
// land fails the verb, the mark is not kept, and the line can be said again.
// Every give of a row is resolved in memory first (the items compiled, the
// sums parsed, the sheets changed as copies); only when all resolved are the
// sheets saved.

// givenItemID is the id a given item that is not unique has on a character's
// sheet: the author's item id, a '-', and the first eight hex digits of a
// SHA-256 of the session, the receiver, the creature or prop that gave it, the
// line and the author's id, joined by NULs, which none of them can hold. A
// different receiver, giver, line or item makes a different id, so two gives
// are two rows; a unique item has [siteItemID] instead, the same as loot's.
func givenItemID(sessionID, receiver, source, option, itemID string) string {
	sum := sha256.Sum256([]byte(sessionID + "\x00" + receiver + "\x00" + source + "\x00" + option + "\x00" + itemID))
	return itemID + "-" + hex.EncodeToString(sum[:])[:8]
}

// landGiven lands what a row gave on the receivers' sheets and tells each
// receiver, alone, what they received. source is the creature or prop whose
// row it was and option the line's id.
//
// A one-per-character item the receiver already holds is not given again and
// is no error. Errors: [ErrUnknownContent] when the rules refuse an item's
// block or a sum's unit, [ErrNoCharacter] for a receiver with no sheet, or a
// save's own error.
func (m *Manager) landGiven(
	ctx context.Context, scope *writeScope, source, option string, given []encounter.GivenThing,
) error {
	if len(given) == 0 {
		return nil
	}
	version := ""
	if site := scope.enc.Site(); site != nil {
		version = string(site.Hash())
	}
	sheets := m.sheetsFor(scope)
	changed := &pendingSheets{}
	type received struct {
		member encounter.MemberID
		words  string
		cause  core.Ref
	}
	var told []received
	for _, thing := range given {
		record, err := changed.load(ctx, sheets, "receiver", string(thing.Member))
		if err != nil {
			return err
		}
		switch {
		case thing.Item != nil:
			item := thing.Item
			compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: item.ID, Authored: item.Item})
			if err != nil {
				return fmt.Errorf("item %q given by %q: %w: %v", item.ID, source, ErrUnknownContent, err)
			}
			id := givenItemID(scope.session, string(thing.Member), source, option, item.ID)
			if compiled.Description.Unique {
				id = siteItemID(scope.data.Dungeon, item.ID)
			}
			if holdsInstance(record, id) {
				continue // given already, in this run or by loot: nothing more
			}
			made, err := magicitems.New(id, compiled.Description, magicitems.Stamp{
				Site: scope.data.Dungeon, Item: item.ID, Version: version,
			})
			if err != nil {
				return fmt.Errorf("item %q given by %q: %w", item.ID, source, err)
			}
			if err := character.AddItem(record, made); err != nil {
				return fmt.Errorf("item %q given by %q: %w", item.ID, source, err)
			}
			told = append(told, received{member: thing.Member, words: "You receive: " + compiled.Description.Name + ".",
				cause: core.Ref{Module: "site", Type: "items", ID: item.ID}})
		default:
			money, err := currency.ParseCost(thing.Coins)
			if err != nil {
				return fmt.Errorf("coins %q given by %q: %w: %v", thing.Coins, source, ErrUnknownContent, err)
			}
			record.Wallet = record.Wallet.Add(money)
			told = append(told, received{member: thing.Member, words: "You receive: " + thing.Coins + ".",
				cause: core.Ref{Module: "site", Type: "coins", ID: source}})
		}
		changed.hold(record)
	}
	for _, t := range told {
		if _, err := scope.enc.Show(&encounter.ShowInput{
			Member: t.member, Show: encounter.ShowWords, Words: t.words, Cause: t.cause,
		}); err != nil {
			return translate(err)
		}
	}
	for _, record := range changed.ordered() {
		if err := sheets.save(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

// holdsInstance reports whether a sheet already holds an authored row with
// this INSTANCE id (the once-per-character rule of a give). It is not the
// stamp question, whether the sheet holds a copy of a site's item, which is
// [memberSheet.holdsAuthored].
func holdsInstance(sheet *character.Data, id string) bool {
	for _, row := range sheet.Inventory {
		if row.Authored != nil && row.Authored.ID == id {
			return true
		}
	}
	return false
}

// siteCoinRefusals is every sum of coins a row of the compiled site gives
// whose unit the rules do not know, once per line and amount, in line order.
// A row is found by walking each option for the consequences inside it.
func siteCoinRefusals(dungeon *dungeonspec.Compiled) []CoinsRefusal {
	seen := map[string]bool{}
	var out []CoinsRefusal
	walkCompiled(dungeon, reflect.TypeOf(encounter.Option{}), func(v reflect.Value) {
		option := v.Interface().(encounter.Option)
		// A SUM A LINE REQUIRES (rpg-project#1448) is read by the same rules as a
		// sum a row gives: a unit that is no coin is refused here, naming the
		// line and the amount. A key without a space is an item's id, which the
		// compiler already holds to a declared item.
		var visit func(t encounter.Trigger)
		visit = func(t encounter.Trigger) {
			switch r := t.(type) {
			case encounter.TriggerNot:
				visit(r.Inner)
			case encounter.TriggerHas:
				amount := string(r.Key)
				if !strings.Contains(amount, " ") {
					return
				}
				_, err := currency.ParseCost(amount)
				key := option.ID + "\x00" + amount
				if err == nil || seen[key] {
					return
				}
				seen[key] = true
				out = append(out, CoinsRefusal{
					OptionID: option.ID, Amount: amount,
					Message: fmt.Sprintf("line %q requires %q, which is not an amount of coins: %v", option.ID, amount, err),
				})
			}
		}
		for _, required := range option.Requires {
			visit(required)
		}
		walkValue(v, reflect.TypeOf(encounter.Consequence{}), func(c reflect.Value) {
			coins := c.Interface().(encounter.Consequence).Coins
			if coins == "" {
				return
			}
			if _, err := currency.ParseCost(coins); err == nil {
				return
			}
			key := option.ID + "\x00" + coins
			if seen[key] {
				return
			}
			seen[key] = true
			_, err := currency.ParseCost(coins)
			out = append(out, CoinsRefusal{
				OptionID: option.ID, Amount: coins,
				Message: fmt.Sprintf("line %q gives %q, which is not an amount of coins: %v", option.ID, coins, err),
			})
		})
	})
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].OptionID != out[j].OptionID {
			return out[i].OptionID < out[j].OptionID
		}
		return out[i].Amount < out[j].Amount
	})
	return out
}
