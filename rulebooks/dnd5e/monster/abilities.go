// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
)

// AbilitiesOfInput names the monster's stored sheet.
type AbilitiesOfInput struct {
	// Sheet is the monster's stored sheet. Required.
	Sheet *Data
}

// Ability is one thing a stored sheet lets its creature use.
type Ability struct {
	// Word is the ability as an author writes it, on a stat block's `lets`
	// and in a behaviour's row: "second wind".
	Word string
	// Grant is the name the sheet's kit files it under: "second-wind".
	Grant string
	// Name is how a story names it: "Second Wind".
	Name string
	// Payable is whether the sheet can pay the ability's whole price right
	// now: every slot and every count it costs. It is the gate's own answer
	// ([combat.CanPay]) for Definition.Cost, and is not changed by Refused.
	// "Can it be used right now" is Payable and Refused == "".
	Payable bool
	// Refused is why the creature may not use it right now even if it can
	// pay: "already raging" for a Rage while the sheet holds the raging
	// status. Empty when nothing refuses. See Payable for the pair.
	Refused string
	// Definition is the description the gate runs, as [Monster.GrantedAbility]
	// gives it: its cost names the creature's own pool by [PoolKey].
	Definition *actions.Definition
}

// AbilitiesOfOutput is what the sheet lets its creature use, sorted by Grant.
// A sheet with no kit has none.
type AbilitiesOfOutput struct {
	Abilities []Ability
}

// AbilitiesOf reads what a stored sheet lets its creature use, with whether it
// can pay for each right now. It reads the sheet without loading it, needs no
// event bus and no context, and changes nothing: not the sheet, and not its
// absent account, which stays absent.
//
// Each description is built by the same code [Monster.GrantedAbility] uses, from
// the sheet's kit, name, ref and id. Payable is [combat.CanPay] over a read-only
// ledger that answers from the sheet by the code the loaded creature answers
// from, so the sheet and the creature cannot say different things about the
// same turn.
//
// Word is the one in [features.NamedAbilities] whose ref is the grant's. A grant
// whose ability has no word is refused by name: no stat block can compile one
// today, so a sheet that holds one was not made by the rules.
//
// Refuses a nil input or a nil Sheet with [rpgerr.CodeNil].
func AbilitiesOf(in *AbilitiesOfInput) (*AbilitiesOfOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no input to read a monster's abilities for")
	}
	if in.Sheet == nil {
		return nil, rpgerr.New(rpgerr.CodeNil, "no monster sheet to read abilities from")
	}
	sheet := in.Sheet
	if sheet.Kit == nil {
		return &AbilitiesOfOutput{}, nil
	}

	ledger := &sheetLedger{sheet: sheet}
	abilities := make([]Ability, 0, len(sheet.Kit.Grants))
	for _, grantName := range slices.Sorted(maps.Keys(sheet.Kit.Grants)) {
		grant := sheet.Kit.Grants[grantName]

		word, ok := wordOf(grant.Ability)
		if !ok {
			return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"stat block %q grant %q names %s, which the rules have no word for",
				sheet.Name, grantName, grant.Ability.String())
		}
		definition, err := describeGrant(sheet.Name, sheet.Ref, sheet.ID, grantName, grant)
		if err != nil {
			return nil, err
		}

		refused := ""
		if err := refuseHeld(sheet, definition); err != nil {
			refused = err.Error()
		}

		abilities = append(abilities, Ability{
			Word:       word,
			Grant:      grantName,
			Name:       definition.Name,
			Payable:    combat.CanPay(ledger, definition.Cost),
			Refused:    refused,
			Definition: definition,
		})
	}

	return &AbilitiesOfOutput{Abilities: abilities}, nil
}

// refuseHeld asks whether the sheet's creature already holds what
// definition gives it, of the one system the sheet holds: its statuses
// ([features.RefuseHeldStatuses]) when it holds no condition, its stored
// conditions ([features.RefuseHeldStatusStored]) otherwise.
func refuseHeld(sheet *Data, definition *actions.Definition) error {
	if len(sheet.Conditions) == 0 {
		return features.RefuseHeldStatuses(&features.RefuseHeldStatusesInput{
			Definition: definition, Statuses: sheet.Statuses,
		})
	}
	return features.RefuseHeldStatusStored(&features.RefuseHeldStatusStoredInput{
		Definition: definition, Stored: sheet.Conditions,
	})
}

// wordOf is the rules' own word for an ability: the one name in
// [features.NamedAbilities] whose ref is this. It is never made from a grant's
// name.
func wordOf(ref core.Ref) (string, bool) {
	for _, word := range features.NamedAbilities() {
		if named, ok := features.NamedAbility(word); ok && named == ref {
			return word, true
		}
	}

	return "", false
}

// sheetLedger is a stored sheet read as a [combat.Ledger], for [combat.CanPay]
// and nothing else. Its reads are the loaded creature's own, through
// [Data.SlotsLeft], [Data.CapacityLeft] and [poolLeftIn]. Its spends do nothing: CanPay
// never calls them, and a sheet that is read here is never charged here.
type sheetLedger struct {
	sheet *Data
}

var _ combat.Ledger = (*sheetLedger)(nil)

// InCombat is always true, as a loaded creature's is.
func (l *sheetLedger) InCombat() bool { return true }

// SlotsLeft uses the saved sheet's answer, including zero if it cannot act
// or its held conditions cannot be read.
func (l *sheetLedger) SlotsLeft(slot coreCombat.ActionType) int {
	return l.sheet.SlotsLeft(slot)
}

// CapacityLeft uses the saved sheet's answer, including zero for action-banked
// capacity if the holder cannot act or its held conditions cannot be read.
func (l *sheetLedger) CapacityLeft(key combat.CapacityType) int {
	return l.sheet.CapacityLeft(key)
}

// PoolLeft answers what the sheet holds under the key, as the loaded creature
// does: through [poolLeftIn].
func (l *sheetLedger) PoolLeft(key coreResources.ResourceKey) int {
	return poolLeftIn(l.sheet.Kit, l.sheet.Left, l.sheet.Wallet, key)
}

// SpendSlots does nothing: this ledger is read.
func (l *sheetLedger) SpendSlots(coreCombat.ActionType, int) {}

// SpendCapacity does nothing: this ledger is read.
func (l *sheetLedger) SpendCapacity(combat.CapacityType, int) {}

// SpendPool does nothing: this ledger is read.
func (l *sheetLedger) SpendPool(coreResources.ResourceKey, int) {}

// BankCapacity does nothing: this ledger is read.
func (l *sheetLedger) BankCapacity(combat.CapacityType, int) {}

// GrantSlots does nothing: this ledger is read.
func (l *sheetLedger) GrantSlots(coreCombat.ActionType, int) {}
