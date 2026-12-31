// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"maps"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// The keys of a bonus-action Dash and Disengage option pair.
const (
	optionDash      = "dash"
	optionDisengage = "disengage"
	// optionHide is the Hide action as an option (Cunning Action's).
	optionHide = "hide"
)

// dashAndDisengage is the pair of options a feature describes when it lets
// its holder Dash or Disengage as a bonus action: the monk's Step of the
// Wind (for 1 ki) and the rogue's Cunning Action (for nothing more). One copy
// builds both features' options, so the two cannot drift apart.
type dashAndDisengage struct {
	// ref is the feature's ref; every option is described under it.
	ref *core.Ref
	// title is the feature's name, which names the options
	// ("Step of the Wind: Dash").
	title string
	// pools is what each option spends beside the bonus action (the monk's
	// ki); nil for none.
	pools map[coreResources.ResourceKey]int
	// dashWords and disengageWords are each option's description, in the
	// player's voice. Each says its own option and never the other.
	dashWords, disengageWords string
}

// options describes the pair, in this order:
//
//   - "dash": a bonus action and the pools, banking one of its payer's speed
//     in movement ([dnd5eCombat.SpendProfile.GrantsInSpeeds]). It has no
//     profile; its whole effect is its price
//     ([actions.Definition.OnlyItsPrice]).
//   - "disengage": a bonus action and the pools, giving its user disengaging.
//
// The 2014 Dash's increase "equals your speed, after applying any
// modifiers": the speed its payer's statuses give when it pays (a monk's
// Unarmored Movement, an exhaustion's halving), which the price cannot know
// when it is described. So Dash's grant is measured in speeds, and whoever
// prices the spend fills it ([dnd5eCombat.SpendProfile.AtSpeed]): the same
// speed a fresh turn's movement is seeded from (rpg-project#2072). A speed
// of 0 banks nothing, and the price is still paid. The owner is not read.
//
// Errors: a description that does not validate.
func (d dashAndDisengage) options(_ core.Entity) ([]Option, error) {
	price := func(grantsInSpeeds map[dnd5eCombat.CapacityType]int) *dnd5eCombat.SpendProfile {
		return &dnd5eCombat.SpendProfile{
			Slots:          map[combat.ActionType]int{combat.ActionBonus: 1},
			Pools:          maps.Clone(d.pools),
			GrantsInSpeeds: grantsInSpeeds,
		}
	}
	options := []Option{
		{Key: optionDash, Name: d.title + ": Dash", Definition: &actions.Definition{
			Description: d.dashWords,
			Cost:        price(map[dnd5eCombat.CapacityType]int{dnd5eCombat.CapacityMovement: 1}),
		}},
		{Key: optionDisengage, Name: d.title + ": Disengage", Definition: &actions.Definition{
			Description: d.disengageWords,
			Cost:        price(nil),
			Effect:      &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: disengagingStatus}},
		}},
	}
	for _, option := range options {
		option.Definition.Ref = *d.ref
		option.Definition.Name = option.Name
		if err := option.Definition.Validate(); err != nil {
			return nil, rpgerr.Wrapf(err, "%s's %s description is invalid", d.lower(), option.Key)
		}
	}
	return options, nil
}

// lower is the feature's name in lower case, for an error's words.
func (d dashAndDisengage) lower() string { return strings.ToLower(d.title) }
