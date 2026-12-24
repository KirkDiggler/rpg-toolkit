// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// RageParameters are the values Rage takes. DamageBonus is a whole number of
// at least 1: an item or a stat block writes its fixed number, and the
// barbarian's own feature writes the number its level table gives
// ([rageDamageBonus]). The raging status is given with it, so the bonus is
// known when the rage starts and never read again at the strike.
type RageParameters struct {
	DamageBonus json.RawMessage `json:"damage_bonus"`
}

// rageMinDamageBonus is the least a written damage bonus is. The entry's
// check enforces it and its values report it, so the two cannot drift.
const rageMinDamageBonus = 1

// ragingStatus is the id of the rulebook status a rage gives its user
// (status.Rulebook's raging). It holds a hole for the bonus, "damage_bonus".
const ragingStatus = "raging"

// ragingDamageBonus is the hole the raging status reads its damage bonus
// from.
const ragingDamageBonus = "damage_bonus"

// rageDamageBonus is the barbarian's rage damage table: +2 from 1st level,
// +3 from 9th and +4 from 16th. A level below 1 is not a barbarian's and is
// refused before this is asked.
func rageDamageBonus(level int) int {
	switch {
	case level >= 16:
		return 4
	case level >= 9:
		return 3
	default:
		return 2
	}
}

// rageAbility is Rage's entry in the table of named abilities. It charges a
// bonus action, so it is not counted.
var rageAbility = namedAbility{
	word:  "rage",
	ref:   func() core.Ref { return *refs.Features.Rage() },
	label: "Rage",
	// Rage's status ends on its holder's turn end, so off a turn it never would.
	needsTurn: true,
	values: []AbilityValue{{
		Word:     "damage_bonus",
		Required: true,
		Min:      rageMinDamageBonus,
		NoMax:    true,
		Label:    "adds {value} to the damage of each melee weapon hit made with strength",
	}},
	check: func(raw json.RawMessage) error {
		_, err := decodeRageParameters(raw)
		return err
	},
	describe: describeRage,
}

// decodeRageParameters judges Rage's values strictly and returns the damage
// bonus the raging status is given with.
func decodeRageParameters(raw json.RawMessage) (int, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return 0, fmt.Errorf("rage requires parameters, for example {\"damage_bonus\": 2}")
	}
	var params RageParameters
	if err := jsonv2.Unmarshal(raw, &params, jsonv2.RejectUnknownMembers(true)); err != nil {
		return 0, fmt.Errorf("rage takes only damage_bonus: %w", err)
	}
	written := bytes.TrimSpace(params.DamageBonus)
	if len(written) == 0 {
		return 0, fmt.Errorf("rage requires damage_bonus, for example {\"damage_bonus\": 2}")
	}
	if written[0] == '"' {
		// A word: the old by-level form, or any other. The bonus is a number
		// worked out where the level is known, so no word is taken.
		return 0, fmt.Errorf("rage damage_bonus is %s; it is a whole number of at least %d", written, rageMinDamageBonus)
	}
	var amount int
	if err := jsonv2.Unmarshal(written, &amount); err != nil || amount < rageMinDamageBonus {
		return 0, fmt.Errorf("rage damage_bonus %s must be at least %d (a whole number)", written, rageMinDamageBonus)
	}
	return amount, nil
}

// describeRage is a bonus action, paid from the giver's pools, that gives its
// user the rulebook's raging status with the damage bonus written.
func describeRage(in *describeInput) (*actions.Definition, error) {
	bonus, err := decodeRageParameters(in.parameters)
	if err != nil {
		return nil, err
	}
	return &actions.Definition{
		Ref:  *refs.Features.Rage(),
		Name: "Rage",
		Description: fmt.Sprintf("Enter a rage. While raging you add %d to the damage of melee weapon hits made with Strength, "+
			"have advantage on Strength checks and saving throws, and resist bludgeoning, piercing and slashing damage.", bonus),
		Cost: &dnd5eCombat.SpendProfile{
			Slots: map[combat.ActionType]int{combat.ActionBonus: 1},
			Pools: in.pools,
		},
		Effect: &actions.EffectProfile{
			To:     actions.EffectSelf,
			Status: &actions.StatusGiving{ID: ragingStatus, With: map[string]any{ragingDamageBonus: bonus}},
		},
	}, nil
}
