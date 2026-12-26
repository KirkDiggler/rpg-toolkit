// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

type interactionRoll struct {
	count int
	sides int
	faces []int
}

type interactionRoller struct {
	script []interactionRoll
	calls  []string
}

func (r *interactionRoller) Roll(_ context.Context, sides int) (int, error) {
	faces, err := r.next(1, sides, fmt.Sprintf("Roll(d%d)", sides))
	if err != nil {
		return 0, err
	}
	return faces[0], nil
}

func (r *interactionRoller) RollN(_ context.Context, count, sides int) ([]int, error) {
	return r.next(count, sides, fmt.Sprintf("RollN(%d,d%d)", count, sides))
}

func (r *interactionRoller) next(count, sides int, call string) ([]int, error) {
	r.calls = append(r.calls, call)
	if len(r.script) == 0 {
		return nil, errors.New("interaction roller: script exhausted")
	}

	next := r.script[0]
	r.script = r.script[1:]
	if next.count != count || next.sides != sides || len(next.faces) != count {
		return nil, fmt.Errorf("interaction roller: got %dd%d, scripted %dd%d with %d faces",
			count, sides, next.count, next.sides, len(next.faces))
	}
	return append([]int(nil), next.faces...), nil
}

func greatswordDefinition() combatActions.Definition {
	greatsword := *refs.Weapons.Greatsword()
	return combatActions.Definition{
		Ref:  greatsword,
		Name: "Greatsword",
		Attack: &combatActions.AttackProfile{
			Category:    combatActions.AttackCategoryWeapon,
			Delivery:    combatActions.AttackDelivery{Melee: &combatActions.MeleeDelivery{ReachFeet: 5}},
			AttackBonus: 4,
			Ability:     &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 3},
			Weapon:      &combatActions.WeaponContext{Ref: &greatsword, Slot: "main_hand", TwoHanded: true},
			Damage: []damage.Damage{{
				Dice:       "2d6",
				Type:       damage.Slashing,
				Properties: []damage.Property{damage.AddsAttackAbilityModifier},
			}},
		},
	}
}
