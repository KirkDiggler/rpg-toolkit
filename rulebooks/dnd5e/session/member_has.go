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
	ctx context.Context, sheets sheetStore, enc *encounter.Encounter, siteKey, member string,
) ([]encounter.HasKey, error) {
	required := enc.HasRequirements()
	if len(required) == 0 {
		return nil, nil
	}
	data, err := sheets.load(ctx, "member", member)
	if err != nil {
		if errors.Is(err, ErrNoCharacter) && !isPlayerMember(enc, member) {
			return nil, nil
		}
		return nil, fmt.Errorf("what %q has cannot be read: %w", member, err)
	}
	sheet, err := character.Load(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("what %q has cannot be read: %w: %v", member, ErrBadCharacter, err)
	}
	var met []encounter.HasKey
	for _, r := range required {
		switch {
		case r.Item != "":
			held, err := sheet.HoldsAuthoredItem(&character.HoldsAuthoredItemInput{Site: siteKey, Item: r.Item})
			if err != nil {
				return nil, fmt.Errorf("what %q has cannot be read: %w: %v", member, ErrBadCharacter, err)
			}
			if held.Holds {
				met = append(met, r.Key)
			}
		case r.Coins != "":
			cost, err := currency.ParseCost(r.Coins)
			if err == nil && data.Wallet.Copper >= cost.Copper {
				met = append(met, r.Key)
			}
		}
	}
	return met, nil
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
	return hasKeys(ctx, m.sheetsFor(scope), scope.enc, scope.data.Dungeon, member)
}
