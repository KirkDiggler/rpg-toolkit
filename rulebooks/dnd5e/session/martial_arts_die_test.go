// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// martial_arts_die_test.go is the monk's Martial Arts die through the
// session's doors (rpg-project#2036, #2053; rulebook v0.337.22 with
// resolution v0.117.14): the die the Attack row's facts name is the die the
// strike rolls, and it is the Martial Arts die where that is higher than the
// weapon's own.
//
// The row half holds for the level-1 dagger alone. Every Attack row is
// described from the status-blind assembled swing, so today a level-1 monk's
// unarmed row reads "1d1 + STR" while the strike rolls a d4 off DEX, and a
// level-5 dagger's row reads 1d4 while it rolls a d6. rpg-project#2061:
// resolution exports one door that wields a definition the way a strike
// will, and every row is described from it; the other row cases join then.

// monkWielding is the quarterstaff monk at level, holding weapon in the main
// hand, or nothing ("") for an unarmed one.
func monkWielding(t *testing.T, level int, weapon weapons.WeaponID) *character.Data {
	t.Helper()
	monk := quarterstaffMonk(t, "alice")
	setLevel(monk, level)
	monk.Inventory, monk.EquipmentSlots = nil, character.EquipmentSlots{}
	if weapon != "" {
		monk.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeWeapon, ID: string(weapon), Quantity: 1}}
		monk.EquipmentSlots[character.SlotMainHand] = string(weapon)
	}
	return monk
}

// rowDieAndStruckDie is the base damage the main Attack row's facts name, and
// the size of the weapon die the swing rolled as the struck beat tells it.
// The scripted d20 (15) hits the skeleton.
func rowDieAndStruckDie(t *testing.T, monk *character.Data) (string, int) {
	t.Helper()
	mgr, _, _, _ := aFight(t, monk, []int{15, 3})
	main := attackDeclarationForSlot(t, affordOffHandFight(t, mgr).Declarations, session.SlotAction)
	require.NotNil(t, main.Information)
	var base string
	for _, d := range main.Information.Details {
		if d.Label == "Base damage" {
			base = d.Value
		}
	}
	out, err := mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", Target: "skeleton", DeclarationID: main.ID,
	})
	require.NoError(t, err)
	require.True(t, out.Hit, "the scripted 15 hits")
	for _, beat := range storyBeats(t, mgr, "sess", "alice") {
		if beat.Beat != "struck" {
			continue
		}
		var struck struct {
			Components []struct {
				Source string `json:"source"`
				Roll   struct {
					Dice *struct {
						DieSize int `json:"die_size"`
					} `json:"dice"`
				} `json:"roll"`
			} `json:"damage_components"`
		}
		require.NoError(t, json.Unmarshal(beat.Payload, &struck))
		for _, c := range struck.Components {
			if c.Source == "weapon" && c.Roll.Dice != nil {
				return base, c.Roll.Dice.DieSize
			}
		}
	}
	t.Fatal("no struck beat carries a weapon die")
	return "", 0
}

// TestAMonksStrikeRollsTheMartialArtsDie: a level-1 monk's unarmed strike
// and dagger roll the Martial Arts d4. The unarmed strike tells the die from
// the weapon's own (a flat 1 without it); a level-1 dagger's own die is a d4
// too, so the level-5 dagger (Martial Arts d6) is the case that tells the
// higher die from the weapon's.
func TestAMonksStrikeRollsTheMartialArtsDie(t *testing.T) {
	for _, tc := range []struct {
		name   string
		level  int
		weapon weapons.WeaponID
		die    int
	}{
		{"level 1, unarmed", 1, "", 4},
		{"level 1, dagger", 1, weapons.Dagger, 4},
		{"level 5, dagger", 5, weapons.Dagger, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, rolled := rowDieAndStruckDie(t, monkWielding(t, tc.level, tc.weapon))
			require.Equal(t, tc.die, rolled, "the strike rolls the Martial Arts die")
		})
	}
}

// TestALevelOneMonksDaggerRowNamesTheDieItRolls: the Attack row's base
// damage names the die the strike rolls, for the one case where the row
// agrees today. The level-1 unarmed row ("1d1 + STR") and the level-5
// dagger row ("1d4") do not: the row is described from the status-blind
// assembled swing, not the wielded one (rpg-project#2061).
func TestALevelOneMonksDaggerRowNamesTheDieItRolls(t *testing.T) {
	base, rolled := rowDieAndStruckDie(t, monkWielding(t, 1, weapons.Dagger))
	require.Equal(t, 4, rolled)
	require.True(t, strings.HasPrefix(base, fmt.Sprintf("1d%d ", rolled)),
		"the row names the die the strike rolls: %q", base)
}
