// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"fmt"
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

// hasSpeed is an owner that knows its speed in feet: the character sheet.
type hasSpeed interface{ GetSpeed() int }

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
//   - "dash": a bonus action and the pools, banking the owner's speed in
//     movement. It has no profile; its whole effect is its price
//     ([actions.Definition.OnlyItsPrice]).
//   - "disengage": a bonus action and the pools, giving its user disengaging.
//
// Dash banks the owner's BASE speed (GetSpeed, the race's), not its speed
// after modifiers, as the 2014 Dash does. Every turn's movement is seeded
// from the same base today, so the game agrees with itself, but a turn
// seeded at 40 plus this Dash gives 70. Modifiers are the movement owner's
// to apply.
//
// Errors: an owner that has no speed to read, or a speed of 0 or less, is
// refused (CodeInvalidArgument). Dash never banks 0 feet, and Disengage is
// not listed without it. A description that does not validate is an error.
// The refusal takes the WHOLE feature: the pair needs speed, but an option
// that needs none (Cunning Action's Hide) is built apart from this pair.
// Cunning Action still refuses every option when the pair refuses, Hide
// with them, a departure its own doc names.
func (d dashAndDisengage) options(owner core.Entity) ([]Option, error) {
	speed := 0
	if walker, ok := owner.(hasSpeed); ok {
		speed = walker.GetSpeed()
	}
	if speed <= 0 {
		who := "there is no owner"
		if owner != nil {
			who = fmt.Sprintf("%s has none", owner.GetID())
		}
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument, "%s: dash needs its owner's speed, and %s", d.lower(), who)
	}
	price := func(grants map[dnd5eCombat.CapacityType]int) *dnd5eCombat.SpendProfile {
		return &dnd5eCombat.SpendProfile{
			Slots:  map[combat.ActionType]int{combat.ActionBonus: 1},
			Pools:  maps.Clone(d.pools),
			Grants: grants,
		}
	}
	options := []Option{
		{Key: optionDash, Name: d.title + ": Dash", Definition: &actions.Definition{
			Description: d.dashWords,
			Cost:        price(map[dnd5eCombat.CapacityType]int{dnd5eCombat.CapacityMovement: speed}),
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
