// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// member_has.go is THE SESSION TELLS THE SCENE WHAT A MEMBER HAS
// (rpg-project#1448, step 3). A line may require a carried thing or a sum; the
// encounter compares keys and never works one out, because it knows no sheet
// and no coin's worth. The sheet knows what a character owns, so the session
// reads it and tells the scene, at every door that weighs a line, which of the
// run's `has` requirements this member meets. Nothing about what a member has
// is stored in the run: the keys are worked out per call, so a thing given
// earlier in the same verb is seen and a thing handed away is not.

// hasKeys is the keys of the run's `has` requirements member meets, read off
// their sheet through sheets, or nil.
//
// WHICH KEYS TO ANSWER is the running encounter's to say
// ([encounter.Encounter.HasRequirements]); a run whose lines require nothing
// reads no sheet at all. An item key is met when the sheet holds an authored
// thing copied from THIS site with that id (siteKey, as loot and a give stamp
// it), never one of another site with the same id and never a bare name. A
// coins key is met when the wallet holds at least that amount, parsed by the
// rules' own parser, so `500 cp` meets `5 gp`; an amount the rules cannot read
// is met by nobody.
//
// A member the store holds no sheet for who is not a player (a creature, a
// world NPC) meets nothing. A PLAYER whose sheet cannot be read is an error:
// the verb is refused, naming whose sheet, rather than quietly offering them
// fewer lines for a reason nobody is told.
func hasKeys(
	ctx context.Context, sheets sheetStore, enc *encounter.Encounter, siteKey, member string, game *status.Game,
) ([]encounter.HasKey, error) {
	required := enc.HasRequirements()
	if len(required) == 0 {
		return nil, nil
	}
	holder, err := readMemberSheet(ctx, sheets, enc, member, game)
	if err != nil || holder.sheet == nil {
		return nil, err
	}
	var met []encounter.HasKey
	for _, r := range required {
		switch {
		case r.Item != "":
			held, err := holder.holdsAuthored(siteKey, r.Item)
			if err != nil {
				return nil, err
			}
			if held {
				met = append(met, r.Key)
			}
		case r.Coins != "":
			cost, err := currency.ParseCost(r.Coins)
			if err == nil && holder.data.Wallet.Copper >= cost.Copper {
				met = append(met, r.Key)
			}
		}
	}
	return met, nil
}

// memberSheet is one member's sheet, read once for the questions the session
// asks of it: what they hold (a line's `has`, a lock's key).
type memberSheet struct {
	member string
	data   *character.Data
	sheet  *character.Character
}

// readMemberSheet loads member's sheet through sheets, or a value with no
// sheet in it (a member who holds nothing) when the member has none by design: the store holds no sheet for them and they are not a
// player (a creature, a world NPC). A player whose sheet cannot be read is an
// error naming whose, never a quiet "holds nothing". THE ONE READ every
// question about what a member carries goes through, so a line's `has` and a
// lock's key cannot disagree about who holds a thing.
func readMemberSheet(
	ctx context.Context, sheets sheetStore, enc *encounter.Encounter, member string, game *status.Game,
) (memberSheet, error) {
	data, err := sheets.load(ctx, "member", member)
	if err != nil {
		if errors.Is(err, ErrNoCharacter) && !isPlayerMember(enc, member) {
			return memberSheet{member: member}, nil
		}
		return memberSheet{}, fmt.Errorf("what %q has cannot be read: %w", member, err)
	}
	sheet, err := playCharacter(ctx, data, game)
	if err != nil {
		return memberSheet{}, fmt.Errorf("what %q has cannot be read: %w: %v", member, ErrBadCharacter, err)
	}
	return memberSheet{member: member, data: data, sheet: sheet}, nil
}

// holdsAuthored is whether the sheet holds an authored thing copied from this
// site's item: the stamp is matched, never a bare name or an id alone.
func (r memberSheet) holdsAuthored(siteKey, item string) (bool, error) {
	if r.sheet == nil {
		return false, nil
	}
	held, err := r.sheet.HoldsAuthoredItem(&character.HoldsAuthoredItemInput{Site: siteKey, Item: item})
	if err != nil {
		return false, fmt.Errorf("what %q has cannot be read: %w: %v", r.member, ErrBadCharacter, err)
	}
	return held.Holds, nil
}

// holdsRulebookItem asks the sheet for at least one of this catalogue entry,
// matched by type and id, never by an authored item's name.
func (r memberSheet) holdsRulebookItem(entry equipment.Equipment) (bool, error) {
	if r.sheet == nil {
		return false, nil
	}
	held, err := r.sheet.HasRulebookItem(&character.HasRulebookItemInput{
		Type: entry.EquipmentType(), ID: entry.EquipmentID(), AtLeast: 1,
	})
	if err != nil {
		return false, fmt.Errorf("what %q has cannot be read: %w: %v", r.member, ErrBadCharacter, err)
	}
	return held.Has, nil
}

// copyOf is the instance id of the first authored row the sheet holds that was
// copied from this site's item: THE ONE PLACE the stamp is matched on a row
// (the name of the copy and a take both read it), beside [memberSheet.holdsAuthored]
// which asks the rules the same question of the whole sheet.
func (r memberSheet) copyOf(siteKey, item string) (string, bool) {
	if r.data == nil {
		return "", false
	}
	for _, row := range r.data.Inventory {
		if row.Authored != nil && row.Authored.From.Site == siteKey && row.Authored.From.Item == item {
			return row.Authored.ID, true
		}
	}
	return "", false
}

// copyName is the name on the member's own copy of this site's item, or the
// item's id when the sheet's row names none.
func (r memberSheet) copyName(siteKey, item string) string {
	if id, ok := r.copyOf(siteKey, item); ok {
		for _, row := range r.data.Inventory {
			if row.Authored != nil && row.Authored.ID == id && row.Authored.Description.Name != "" {
				return row.Authored.Description.Name
			}
		}
	}
	return item
}

// isPlayerMember reports whether member is a player of the run, whose sheet
// must therefore be readable.
func isPlayerMember(enc *encounter.Encounter, member string) bool {
	roster, err := enc.Members()
	if err != nil {
		return true
	}
	for _, m := range roster {
		if string(m.ID) == member {
			return m.Kind == encounter.KindPlayer
		}
	}
	return false
}

// scopeHasKeys is [hasKeys] for a verb: read through the verb's own sheet
// store, so a thing given earlier in the same verb is seen.
func (m *Manager) scopeHasKeys(ctx context.Context, scope *writeScope, member string) ([]encounter.HasKey, error) {
	game, err := scope.game()
	if err != nil {
		return nil, err
	}
	return hasKeys(ctx, m.sheetsFor(scope), scope.enc, scope.data.Dungeon, member, game)
}
