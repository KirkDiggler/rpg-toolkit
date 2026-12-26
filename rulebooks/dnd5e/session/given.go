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

// landGiven lands what a row took and then what it gave on the members'
// sheets and tells each member, alone, what they handed over and what they
// received. source is the creature or prop whose row it was and option the
// line's id.
//
// THE TAKE LANDS FIRST (rpg-project#1448): a trade hands the toy over, then
// receives the key, and both are changes to one pending copy of the sheet, so
// a row that takes from and gives to one member saves their record once. What
// was handed over is the encounter's to say, and was asked of the door with
// the member's keys in the same verb, so a take that cannot land is a fault:
// the verb fails with a sentence naming the member and the thing, and nothing
// is saved by this function (the sheets are saved only after every take and
// give resolved).
//
// A one-per-character item the receiver already holds is not given again and
// is no error. Errors: [ErrUnknownContent] when the rules refuse an item's
// block or a sum's unit, [ErrNoCharacter] for a receiver with no sheet, or a
// save's own error.
func (m *Manager) landGiven(
	ctx context.Context, scope *writeScope, source, option string,
	handed []encounter.HandedOverThing, given []encounter.GivenThing,
) error {
	if len(handed) == 0 && len(given) == 0 {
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
	for _, thing := range handed {
		record, err := changed.load(ctx, sheets, "member", string(thing.Member))
		if err != nil {
			return err
		}
		words, cause, err := m.takeOff(ctx, scope, record, source, thing)
		if err != nil {
			return err
		}
		told = append(told, received{member: thing.Member, words: words, cause: cause})
		changed.hold(record)
	}
	for _, thing := range given {
		record, err := changed.load(ctx, sheets, "receiver", string(thing.Member))
		if err != nil {
			return err
		}
		switch {
		case thing.Item != nil:
			item := thing.Item
			// The item's `give` names a status of the run's game by id.
			game, err := scope.game()
			if err != nil {
				return err
			}
			compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: item.ID, Authored: item.Item, Statuses: game})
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

// takeOff takes one handed-over thing off a member's pending sheet: the first
// copy of this site's item, found by the one read a line's `has` and a lock's
// key use ([memberSheet]), removed with the sheet's own door so a slot wearing
// it is cleared; or the sum, parsed by the rules, off the wallet's copper. It
// answers the words the member alone is shown. The removed copy is gone.
func (m *Manager) takeOff(
	ctx context.Context, scope *writeScope, record *character.Data, source string, thing encounter.HandedOverThing,
) (string, core.Ref, error) {
	if thing.Item != nil {
		loaded, err := scope.playCharacter(ctx, record)
		if err != nil {
			return "", core.Ref{}, fmt.Errorf("what %q has cannot be read: %w: %v", thing.Member, ErrBadCharacter, err)
		}
		holder := memberSheet{member: string(thing.Member), data: record, sheet: loaded}
		site := scope.data.Dungeon
		held, err := holder.holdsAuthored(site, thing.Item.ID)
		if err != nil {
			return "", core.Ref{}, err
		}
		id, found := holder.copyOf(site, thing.Item.ID)
		if !held || !found {
			return "", core.Ref{}, fmt.Errorf("%q handed over by %q to %q is not on their sheet: %w",
				thing.Item.ID, thing.Member, source, ErrInvalidWorld)
		}
		name := holder.copyName(site, thing.Item.ID)
		if _, err := character.RemoveItem(record, id); err != nil {
			return "", core.Ref{}, fmt.Errorf("%q handed over by %q to %q: %w", thing.Item.ID, thing.Member, source, err)
		}
		return "You hand over: " + name + ".", core.Ref{Module: "site", Type: "items", ID: thing.Item.ID}, nil
	}
	money, err := currency.ParseCost(thing.Coins)
	if err != nil {
		return "", core.Ref{}, fmt.Errorf("coins %q handed over by %q to %q: %w: %v", thing.Coins, thing.Member, source, ErrUnknownContent, err)
	}
	left, err := record.Wallet.Sub(money)
	if err != nil {
		return "", core.Ref{}, fmt.Errorf("%q has not the %q they were to hand over to %q: %w",
			thing.Member, thing.Coins, source, ErrInvalidWorld)
	}
	record.Wallet = left
	return "You hand over: " + thing.Coins + ".", core.Ref{Module: "site", Type: "coins", ID: source}, nil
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
