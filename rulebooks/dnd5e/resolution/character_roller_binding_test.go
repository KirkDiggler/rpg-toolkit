// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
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

func persistedGWFCharacter(t *testing.T) *character.Data {
	t.Helper()

	blob, err := (&conditions.FightingStyleGreatWeaponFightingCondition{MemberID: heroID}).ToJSON()
	require.NoError(t, err)

	hero := actionHero()
	hero.Conditions = []json.RawMessage{blob}
	return hero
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

func foldMarkedWeaponDamage(t *testing.T, bus events.EventBus) *dnd5eEvents.DiceTrace {
	t.Helper()

	event := &dnd5eEvents.DamageChainEvent{
		AttackerID: heroID,
		TargetID:   wolfID,
		Components: []dnd5eEvents.DamageComponent{{
			Source:     dnd5eEvents.DamageSourceWeapon,
			Properties: []damage.Property{damage.AddsAttackAbilityModifier},
			Roll: dnd5eEvents.RollComponent{
				Source: dnd5eEvents.RollSource{Ref: refs.Weapons.Greatsword(), Name: "Greatsword"},
				Dice: &dnd5eEvents.DiceTrace{
					Notation:      "2d6",
					DieSize:       6,
					OriginalRolls: []int{1, 5},
					FinalRolls:    []int{1, 5},
					Subtotal:      6,
				},
			},
			DamageType: damage.Slashing,
		}},
		// The greatsword's frame: a melee weapon attack held in both hands.
		Frame: contributions.Frame{
			Actor:  heroID,
			Target: contributions.Known(wolfID),
			Action: contributions.ActionFacts{
				Roll:         contributions.Known(contributions.RollKindAttack),
				Melee:        contributions.Known(true),
				WeaponPool:   contributions.Known(true),
				TwoHanded:    contributions.Known(true),
				Weapon:       contributions.Known(refs.Weapons.Greatsword().String()),
				RangedWeapon: contributions.Known(false),
			},
			Complete: true,
		},
	}

	staged := events.NewStagedChain[*dnd5eEvents.DamageChainEvent](combat.ModifierStages)
	modified, err := dnd5eEvents.DamageChain.On(bus).PublishWithChain(context.Background(), event, staged)
	require.NoError(t, err)
	final, err := modified.Execute(context.Background(), event)
	require.NoError(t, err)
	require.Len(t, final.Components, 1)
	require.NotNil(t, final.Components[0].Roll.Dice)
	return final.Components[0].Roll.Dice
}
