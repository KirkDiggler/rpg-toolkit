// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/kits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Data represents the serializable form of a monster.
// This is what gets stored in the database - pure JSON, no logic.
type Data struct {
	// CreatureType is the creature family. Older catalogue sheets derive it from Ref.
	CreatureType string `json:"creature_type,omitempty"`
	// Identity
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Ref  *core.Ref `json:"ref,omitempty"` // Type reference (e.g., refs.Monsters.Skeleton())

	// Core stats
	HitPoints        int                  `json:"hit_points"`
	MaxHitPoints     int                  `json:"max_hit_points"`
	ArmorClass       int                  `json:"armor_class"`
	AbilityScores    shared.AbilityScores `json:"ability_scores"`
	ProficiencyBonus int                  `json:"proficiency_bonus,omitempty"` // CR-based proficiency bonus

	// Experience is what this monster is worth in experience points, authored
	// on the stat block: the 2014 SRD value for the challenge rating the block
	// claims. It is divided among the party on the monster's fall.
	//
	// Zero is honest rather than absent-and-guessed: a monster nobody gave a
	// worth is worth nothing, and the party gets nothing for killing it. No
	// challenge rating is stored anywhere and no CR table exists here — the
	// number the table would produce is the number that is authored.
	Experience int `json:"experience,omitempty"`

	// Movement
	Speed SpeedData `json:"speed"`

	// Senses (for perception/targeting)
	Senses SensesData `json:"senses"`

	// Actions this monster can take
	Actions []combatActions.Definition `json:"actions"`

	// Features (special abilities like Nimble Escape)
	Features []json.RawMessage `json:"features,omitempty"`

	// savedConditions is the "conditions" key of a decoded sheet saved
	// before monsters held statuses ([Data.UnmarshalJSON]): runtime only,
	// never written.
	savedConditions []json.RawMessage

	// Statuses are the statuses this monster holds, as they are saved:
	// which status each one is and where it has got to (see [status.Data]).
	// The sheet carries them from load to save, and reads them for its own
	// limits (can it act, move, notice, speak; its maximum hit points) over
	// the game the host gives it ([Monster.ReadStatusesIn]). Whoever holds
	// the game's statuses reads the rest through
	// [Monster.Statuses] and writes them back with [Monster.SetStatuses].
	Statuses []status.Data `json:"statuses,omitempty"`

	// statusGame is the game a host gave this saved sheet to read its
	// statuses in ([Data.ReadStatusesIn]): runtime only, never in JSON.
	statusGame *status.Game

	// Inventory (potions, items)
	Inventory []InventoryItemData `json:"inventory,omitempty"`

	// Proficiencies (for skill checks like Stealth)
	Proficiencies []ProficiencyData `json:"proficiencies,omitempty"`

	// AI behavior
	Targeting TargetingStrategy `json:"targeting,omitempty"`

	// Economy is what is left of this monster's turn: its action, its bonus
	// action, its reaction, and any capacity an action banked. NIL IS A FULL
	// TURN (one action, one bonus action, one reaction): a monster that has
	// spent nothing saves nothing here.
	//
	// It replaced ReactionSpent (2026-11-26, rpg-project#1131): the reaction is
	// one of the three slots, and two records of it would be two truths. A blob
	// saved before that, carrying "reaction_spent": true, loads as a full turn;
	// saved sessions do not outlive a server build today.
	Economy *combat.ActionEconomy `json:"economy,omitempty"`

	// Kit is what this creature can use and the counts it keeps for itself,
	// written on its stat block (`lets`). Nil is a creature with none, and a
	// creature with none saves nothing here.
	Kit *kits.Kit `json:"kit,omitempty"`
	// Left is what is left in each of the kit's pools. It names every pool the
	// kit declares and no other, each from 0 to the pool's maximum.
	Left map[string]int `json:"left,omitempty"`

	// Wallet is the coin this creature carries, in copper (see
	// [combat.CoinPool]). The zero value is a creature with no coin, and such a
	// creature saves nothing here. The tag is omitzero because omitempty does
	// not omit a struct.
	Wallet currency.Money `json:"wallet,omitzero"`
}

// UnmarshalJSON decodes a saved sheet: encoding/json's own decode, in one
// pass, plus one key no field holds. "conditions" is the list a sheet was
// saved with before monsters held statuses; it is kept unexported, so only a
// decoded sheet can carry it, and [Load] refuses a sheet carrying it,
// by name, while [LoadFromData] drops it ([ErrHoldsCondition]). Nothing writes
// the key back. The error is the decode's.
func (d *Data) UnmarshalJSON(b []byte) error {
	type plain Data
	wire := struct {
		*plain
		Conditions []json.RawMessage `json:"conditions"`
	}{plain: (*plain)(d)}
	if err := json.Unmarshal(b, &wire); err != nil {
		return err
	}
	d.savedConditions = wire.Conditions
	return nil
}

// SpeedData represents monster movement speeds in feet
type SpeedData struct {
	Walk   int `json:"walk"`
	Fly    int `json:"fly,omitempty"`
	Swim   int `json:"swim,omitempty"`
	Climb  int `json:"climb,omitempty"`
	Burrow int `json:"burrow,omitempty"`
}

// SensesData is the stat block's passive Perception. The senses a block
// lists (darkvision, blindsight, truesight) are statuses the monster holds
// (status.DarkvisionID and its kin, given with their feet), so the host
// reads them with every other status: status.ReadVeils, and
// status.SheetRead.SightFeet over [Monster.SightFeet].
type SensesData struct {
	PassivePerception int `json:"passive_perception"`
}

// InventoryItemData represents a serializable inventory item
type InventoryItemData struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

// ProficiencyData represents a serializable proficiency
type ProficiencyData struct {
	Skill string `json:"skill"`
	Bonus int    `json:"bonus"`
}

// SlotsLeft reports how many of a turn's slots this saved sheet has left,
// answering from Economy, or from a full turn when Economy is nil. It answers
// zero when the holder cannot act, its held statuses cannot be
// read (a site's status with no game set: [Data.ReadStatusesIn]), or the
// slot is not one of the three turn slots. The sheet is not changed.
func (d *Data) SlotsLeft(slot coreCombat.ActionType) int {
	left := accountOf(d.Economy).SlotsLeft(slot)
	if left == 0 {
		return 0
	}
	if d.cannotActSaved() {
		return 0
	}
	return left
}

// CapacityLeft reports the saved account's remaining keyed capacity, or a full
// turn's when Economy is nil. It answers zero for action-banked capacity if
// the holder cannot act or its held statuses cannot be read. The sheet is not
// changed.
func (d *Data) CapacityLeft(key combat.CapacityType) int {
	left := accountOf(d.Economy).CapacityLeft(key)
	if left != 0 && combat.IsActionBankedCapacity(key) {
		if d.cannotActSaved() {
			return 0
		}
	}
	return left
}

// statBlockHolder is how a kit speaks of a creature: `stat block "Guard"`, then
// "the stat block".
func statBlockHolder(name string) kits.Holder {
	return kits.Holder{Named: fmt.Sprintf("stat block %q", name), Noun: "the stat block"}
}

// validateKit refuses a saved kit and counts that cannot stand: a kit the
// rulebook cannot run, a count for a pool the kit does not declare, no count
// for a pool it does, or a count outside 0 to the pool's maximum. A sheet with
// no kit must carry no counts.
func (d *Data) validateKit() error {
	holder := statBlockHolder(d.Name)
	var pools map[string]kits.Pool
	if d.Kit != nil {
		if err := d.Kit.Validate(holder); err != nil {
			return err
		}
		pools = d.Kit.Pools
	}
	for _, name := range slices.Sorted(maps.Keys(d.Left)) {
		if _, ok := pools[name]; !ok {
			return fmt.Errorf("%s keeps a count for pool %q, which %s does not declare", holder.Named, name, holder.Noun)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(pools)) {
		left, ok := d.Left[name]
		if !ok {
			return fmt.Errorf("%s keeps no count for pool %q", holder.Named, name)
		}
		if limit := pools[name].Maximum; left < 0 || left > limit {
			return fmt.Errorf("%s pool %q holds %d, outside 0 to %d", holder.Named, name, left, limit)
		}
	}
	return nil
}
