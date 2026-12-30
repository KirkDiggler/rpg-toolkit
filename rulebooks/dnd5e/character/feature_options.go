// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
)

// AbilityOptionInput names one option of a feature this character has.
type AbilityOptionInput struct {
	// Ref is the feature's ref, e.g. Step of the Wind's.
	Ref core.Ref
	// Option is the option's key, e.g. "disengage".
	Option string
}

// AbilityOptionOutput is the named option, compiled.
type AbilityOptionOutput struct {
	// Definition is the option's description with the character's numbers:
	// its price and its effect, under the feature's ref.
	Definition *actions.Definition
}

// AbilityOptionDefinition compiles one option of a feature this character
// has, with the character's own numbers. It is an error when the input is
// nil, when the character has no feature with the ref, when that feature
// describes no options, and when it has no option with the key: an unknown
// option is refused, never answered with another.
func (c *Character) AbilityOptionDefinition(in *AbilityOptionInput) (*AbilityOptionOutput, error) {
	if in == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "no ability option to describe")
	}
	for _, feature := range c.features {
		held := feature.Ref()
		if held == nil || *held != in.Ref {
			continue
		}
		described, ok := feature.(features.DescribesOptions)
		if !ok {
			return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s has no options", feature.Name())
		}
		options, err := described.Options(c)
		if err != nil {
			return nil, err
		}
		for _, option := range options {
			if option.Key == in.Option {
				return &AbilityOptionOutput{Definition: option.Definition}, nil
			}
		}
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s has no option %q", feature.Name(), in.Option)
	}
	return nil, rpgerr.Newf(rpgerr.CodeNotFound, "no feature %s on this character", in.Ref.String())
}

// optionRows lists one row per option of a feature that describes options,
// each under the feature's ref with the option's key and name. A row's slot
// is the one its option's cost charges, and it can be used when the cost can
// be paid now ([combat.CanPay]). A feature whose options cannot be described
// is one unusable row naming why.
func (c *Character) optionRows(f features.Feature, described features.DescribesOptions) []AvailableAbility {
	current, maximum := c.featureResourceInfo(f)
	options, err := described.Options(c)
	if err != nil {
		return []AvailableAbility{{
			Ref:             f.Ref(),
			Name:            f.Name(),
			Description:     f.Description(),
			ActionType:      f.ActionType(),
			EconomySlot:     economySlotForActionType(f.ActionType()),
			TargetKind:      targetKindForRef(f.Ref()),
			Reason:          err.Error(),
			Err:             err,
			ResourceCurrent: current,
			ResourceMax:     maximum,
		}}
	}
	rows := make([]AvailableAbility, 0, len(options))
	for _, option := range options {
		actionType := optionActionType(option.Definition.Cost)
		canUse := combat.CanPay(c, option.Definition.Cost)
		rows = append(rows, AvailableAbility{
			Ref:             f.Ref(),
			Name:            option.Name,
			Option:          option.Key,
			Description:     option.Definition.Description,
			ActionType:      actionType,
			EconomySlot:     economySlotForActionType(actionType),
			TargetKind:      targetKindForRef(f.Ref()),
			CanUse:          canUse,
			Reason:          c.optionReason(canUse, actionType, option.Definition.Cost),
			ResourceCurrent: current,
			ResourceMax:     maximum,
		})
	}
	return rows
}

// optionActionType is the slot an option's cost charges: the action, the
// bonus action or the reaction, asked in that order. A cost that charges none
// is a free action.
func optionActionType(cost *combat.SpendProfile) coreCombat.ActionType {
	if cost != nil {
		for _, slot := range []coreCombat.ActionType{
			coreCombat.ActionStandard, coreCombat.ActionBonus, coreCombat.ActionReaction,
		} {
			if cost.Slots[slot] > 0 {
				return slot
			}
		}
	}
	return coreCombat.ActionFree
}

// optionReason says why an option's row cannot be used: the slot's words
// when a slot is short (or the character cannot act), else the pool's words
// ("no ki points remaining") when a pool is short, else the slot's words.
// It is empty when the row can be used.
func (c *Character) optionReason(canUse bool, actionType coreCombat.ActionType, cost *combat.SpendProfile) string {
	if canUse {
		return ""
	}
	if cost != nil {
		for slot, amount := range cost.Slots {
			if c.SlotsLeft(slot) < amount {
				return c.actionTypeExhaustedReason(slot)
			}
		}
		keys := make([]string, 0, len(cost.Pools))
		for key := range cost.Pools {
			keys = append(keys, string(key))
		}
		slices.Sort(keys)
		for _, key := range keys {
			if c.PoolLeft(coreResources.ResourceKey(key)) < cost.Pools[coreResources.ResourceKey(key)] {
				return fmt.Sprintf("no %s points remaining", key)
			}
		}
	}
	return c.actionTypeExhaustedReason(actionType)
}
