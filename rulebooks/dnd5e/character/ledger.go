// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
)

// A sheet is a [combat.Ledger].
//
// The gate spends from characters and monsters through one surface and is not
// allowed to learn which it has — a monster's sheet satisfies the same
// interface from the monster package (rpg-project#1131, 2026-11-26; before
// that a monster's economy was built for a turn and discarded). What differs
// is below this line: a character's account is absent outside a fight, while
// every write here has to reach storage, which means every write here has to
// MARK (#1087). A spend that does not dirty the sheet serializes perfectly and is
// then dropped by the write-back.
var _ combat.Ledger = (*Character)(nil)

// grantedKey is the key the sheet files a capacity under: its own name.
// There was a translation table here ("attack" filed as "attacks",
// "flurry_strike" as "flurry_strikes"), and a caller keying the saved
// economy by the capacity read nothing (the session's flurry proof). A
// capacity the rulebook does not declare yet is filed the same way, so the
// worst a new one can do is nothing.
func grantedKey(key combat.CapacityType) GrantedActionKey {
	return GrantedActionKey(key)
}

// SlotsLeft reports the per-turn slots remaining. It answers zero without
// spending when the holder cannot act or its held statuses cannot be read.
//
// Only the three slots the sheet keeps can answer. Free and movement report
// zero — free because a free action costs no slot and so can have no slot cost,
// movement because the gate spends it as keyed capacity.
//
// Implements [combat.Ledger].
func (c *Character) SlotsLeft(slot coreCombat.ActionType) int {
	if c.actionEconomy == nil {
		return 0
	}

	var left int
	switch slot {
	case coreCombat.ActionStandard:
		left = c.actionEconomy.ActionsRemaining
	case coreCombat.ActionBonus:
		left = c.actionEconomy.BonusActionsRemaining
	case coreCombat.ActionReaction:
		left = c.actionEconomy.ReactionsRemaining
	case coreCombat.ActionFree, coreCombat.ActionMovement:
		return 0
	default:
		return 0
	}
	cannot, err := c.CannotAct()
	if err != nil || cannot.CannotAct {
		return 0
	}
	return left
}

// CanReact reports whether this character has a reaction left to spend.
//
// The gate every reacting rule asks before it publishes its trigger, phrased
// as the question rather than as the arithmetic, so a rule does not need a
// ledger handle to ask it. Implements [combat.Member].
func (c *Character) CanReact() bool {
	return c.SlotsLeft(coreCombat.ActionReaction) > 0
}

// SpendSlots debits per-turn slots and marks the sheet.
//
// The gate checks affordability in full before calling this, which is what
// makes a multi-currency payment atomic — see [combat.Pay].
//
// Implements [combat.Ledger].
func (c *Character) SpendSlots(slot coreCombat.ActionType, n int) {
	if c.actionEconomy == nil {
		return
	}

	switch slot {
	case coreCombat.ActionStandard:
		c.actionEconomy.ActionsRemaining -= n
	case coreCombat.ActionBonus:
		c.actionEconomy.BonusActionsRemaining -= n
	case coreCombat.ActionReaction:
		// FLOORED, unlike its siblings, and the floor is load-bearing. The
		// opportunity attack used to keep a once-per-turn flag that also
		// stopped a duplicate reaction-taken event from billing twice; that
		// flag is gone (Kirk, 2026-09-11), so the meter itself is the guard. A
		// sheet driven to -1 would read as owing a reaction and refuse one
		// through the turn that reseeds it.
		c.actionEconomy.ReactionsRemaining = max(0, c.actionEconomy.ReactionsRemaining-n)
	case coreCombat.ActionFree, coreCombat.ActionMovement:
		return
	default:
		return
	}

	c.economyChanged()
}

// CapacityLeft reports how much of a keyed capacity remains. For a capacity
// only an action or bonus action banks, it answers zero without spending when
// the holder cannot act or its held statuses cannot be read.
//
// Movement is read from MovementRemaining; other counts come from Granted.
//
// Implements [combat.Ledger].
func (c *Character) CapacityLeft(key combat.CapacityType) int {
	if c.actionEconomy == nil || key == combat.CapacityNone {
		return 0
	}
	if key == combat.CapacityMovement {
		return c.actionEconomy.MovementRemaining
	}

	left := c.actionEconomy.Granted[grantedKey(key)]
	if left != 0 && combat.IsActionBankedCapacity(key) {
		cannot, err := c.CannotAct()
		if err != nil || cannot.CannotAct {
			return 0
		}
	}
	return left
}

// SpendCapacity debits keyed capacity and marks the sheet.
//
// Implements [combat.Ledger].
func (c *Character) SpendCapacity(key combat.CapacityType, n int) {
	c.BankCapacity(key, -n)
}

// BankCapacity adds keyed capacity and marks the sheet.
//
// Adding rather than assigning is what lets an action taken twice in one turn
// bank twice — the same reason [Character.GrantCapacity], which features spend
// through, adds. The two write the same state: what a feature banked, the gate
// can spend, and the other way round.
//
// Implements [combat.Ledger].
func (c *Character) BankCapacity(key combat.CapacityType, n int) {
	if c.actionEconomy == nil || key == combat.CapacityNone {
		return
	}

	if key == combat.CapacityMovement {
		c.actionEconomy.MovementRemaining += n
		c.economyChanged()

		return
	}

	if c.actionEconomy.Granted == nil {
		c.actionEconomy.Granted = make(map[GrantedActionKey]int)
	}
	c.actionEconomy.Granted[grantedKey(key)] += n
	c.economyChanged()
}

// PoolLeft reports the points remaining in a keyed pool.
//
// A pool the sheet does not have reports zero rather than erroring, because
// zero is the answer that REFUSES a cost in it. A character with no ki must not
// be able to pay for Flurry of Blows by not paying.
//
// [combat.CoinPool] is the wallet, in copper, and is answered before any other
// lookup: coin is never a resource or an item's pool.
//
// A key that is the [ItemPoolKey] of a pool of an item the character owns is
// answered from the item's live record while its abilities are in play (it is
// worn, or it has no slot and has grants), and reads zero when they are not. The character's own pools are looked up first.
//
// Implements [combat.Ledger].
func (c *Character) PoolLeft(key coreResources.ResourceKey) int {
	if key == combat.CoinPool {
		return c.wallet.Copper
	}
	left, _, own := c.ResourceStatus(key)
	if !own {
		if i, name, ok := c.itemPool(key); ok {
			return c.items[i].Left[name]
		}
	}
	return left
}

// SpendPool debits a keyed pool.
//
// It spends through UseResource — the choke point every feature already spends
// through, and the one that marks the sheet — rather than reaching into the
// pool directly. UseResource can refuse, but not here: the gate checked
// [Character.PoolLeft] for every pool in the profile before anything moved, so
// by this point the points are known to be there. The same precedent sits in
// the monster's turn loop, which ignores the error from an economy it has
// already checked.
//
// Implements [combat.Ledger].
func (c *Character) SpendPool(key coreResources.ResourceKey, n int) {
	if key == combat.CoinPool {
		// The gate checked PoolLeft first, so the wallet covers n; a Sub that
		// refuses leaves the wallet as it was rather than going negative.
		if left, err := c.wallet.Sub(currency.FromCopper(n)); err == nil && n > 0 {
			c.wallet = left
			c.poolChanged()
		}
		return
	}
	if _, _, own := c.ResourceStatus(key); !own {
		if i, name, ok := c.itemPool(key); ok {
			if n > 0 {
				c.items[i].Left[name] = max(0, c.items[i].Left[name]-n)
				c.useUpItem(i)
				c.poolChanged()
			}
			return
		}
	}
	_ = c.UseResource(key, n)
}

// GrantSlots adds per-turn slots and marks the sheet.
//
// It writes the slot the way [Character.SpendSlots] does, onto the sheet's own
// economy, and does nothing when the sheet is not in combat.
//
// Implements [combat.Ledger].
func (c *Character) GrantSlots(slot coreCombat.ActionType, n int) {
	if c.actionEconomy == nil {
		return
	}

	switch slot {
	case coreCombat.ActionStandard:
		c.actionEconomy.ActionsRemaining += n
	case coreCombat.ActionBonus:
		c.actionEconomy.BonusActionsRemaining += n
	case coreCombat.ActionReaction:
		c.actionEconomy.ReactionsRemaining += n
	case coreCombat.ActionFree, coreCombat.ActionMovement:
		return
	default:
		return
	}

	c.economyChanged()
}
