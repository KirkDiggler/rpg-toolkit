// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// BardicInspiration is the bard's level-1 feature: a bonus action and one use
// that gives another creature the rulebook's inspired status with its die.
// It is used from its description ([BardicInspiration.Definition]), not from
// its own code: the description's effect lands on another creature
// ([actions.EffectOther]), named when it is used, and the courier fills who
// gave it.
//
// # What it does not do is decide whether the ally is reachable
//
// Range, line of sight, whether the ally is standing, and whether they already
// hold a die are all questions about the BOARD, and only the session holds
// positions and sight. The candidate universe upstream is where a target 65
// feet away, or the bard herself (RAW: "a creature other than you"), is
// refused, with a reason a player can read.
type BardicInspiration struct {
	id   string
	name string
}

// BardicInspirationData is the JSON structure for persisting the feature.
// The uses pool is owned by the Character, not by the feature.
type BardicInspirationData struct {
	Ref  *core.Ref `json:"ref"`
	ID   string    `json:"id"`
	Name string    `json:"name"`
}

// inspiredStatus is the id of the rulebook status Bardic Inspiration gives
// (status.Rulebook's inspired), and inspiredDie the hole its die fills.
const (
	inspiredStatus = "inspired"
	inspiredDie    = "die"
)

// InspirationDie is the die a level-1 bard's inspiration gives: a d6 until the
// die grows with the bard's level.
const InspirationDie = "1d6"

// InspirationName is what the die is called wherever a player is shown it.
const InspirationName = "Bardic Inspiration"

// NewBardicInspiration creates the feature. It holds no character id because
// it owns no state about one: the uses are a Character resource and the die
// lands on whoever is targeted, so there is nothing here to key by owner.
func NewBardicInspiration() *BardicInspiration {
	return &BardicInspiration{
		id:   refs.Features.BardicInspiration().ID,
		name: InspirationName,
	}
}

// Ref returns the unique ref for the Bardic Inspiration feature.
func (b *BardicInspiration) Ref() *core.Ref { return refs.Features.BardicInspiration() }

// Name returns the display name.
func (b *BardicInspiration) Name() string { return b.name }

// Description returns what activating this feature does, in the player's voice.
func (b *BardicInspiration) Description() string {
	return "Spend a use to give another creature a Bardic Inspiration die. After seeing an attack roll, they may add the die to it."
}

// GetID implements core.Entity.
func (b *BardicInspiration) GetID() string { return b.id }

// GetType implements core.Entity.
func (b *BardicInspiration) GetType() core.EntityType { return EntityTypeFeature }

// ActionType is a bonus action — RAW, and the shape the panel draws.
func (b *BardicInspiration) ActionType() combat.ActionType { return combat.ActionBonus }

// Status reports the character-owned inspiration pool. The feature does not own
// it — the Character does, the way Rage does not own its charges — so an owner
// that cannot report the pool is a malformed sheet and says so.
func (b *BardicInspiration) Status(in *StatusInput) (*StatusOutput, error) {
	if in == nil || in.Owner == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument,
			"bardic inspiration status requires an owner resource reader")
	}
	current, maximum, ok := in.Owner.ResourceStatus(resources.Inspiration)
	if !ok {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not carry inspiration")
	}
	if err := validateResourceBounds("bardic inspiration", current, maximum); err != nil {
		return nil, err
	}
	name := b.name
	if name == "" {
		name = InspirationName
	}
	return &StatusOutput{Status: &Status{
		Ref:  *refs.Features.BardicInspiration(),
		Name: name,
		Resource: &ResourceStatus{
			Key:     resources.Inspiration,
			Name:    InspirationName,
			Current: current,
			Maximum: maximum,
		},
	}}, nil
}

// CanActivate refuses when the pool is empty, and says nothing about the
// target.
//
// The target is deliberately not checked here: this runs on every Afford to
// decide whether the row is available, and it runs with an empty FeatureInput
// (character.buildAvailableAbilities). A target check would report every bard
// as unable to inspire anyone, always. Whether a target was named is enforced
// upstream, off the ability's own TargetKind, before anything is spent.
func (b *BardicInspiration) CanActivate(_ context.Context, owner core.Entity, _ FeatureInput) error {
	accessor, ok := owner.(coreResources.ResourceAccessor)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not implement ResourceAccessor")
	}
	if !accessor.IsResourceAvailable(resources.Inspiration) {
		return rpgerr.New(rpgerr.CodeResourceExhausted, "no bardic inspiration uses remaining")
	}
	return nil
}

// Definition describes Bardic Inspiration as data: a bonus action and one
// inspiration use, to give another creature the inspired status with the die
// [InspirationDie]. This is the one way to use it: the resolver pays the cost
// at the gate and gives the status to the creature named, and
// [BardicInspiration.Activate] refuses. An empty pool is not refused here;
// the gate refuses that payment.
func (b *BardicInspiration) Definition(_ core.Entity) (*actions.Definition, error) {
	name := b.name
	if name == "" {
		name = InspirationName
	}
	definition := &actions.Definition{
		Ref:         *refs.Features.BardicInspiration(),
		Name:        name,
		Description: b.Description(),
		Cost: &dnd5eCombat.SpendProfile{
			Slots: map[combat.ActionType]int{combat.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.Inspiration: 1},
		},
		Effect: &actions.EffectProfile{
			To: actions.EffectOther,
			Status: &actions.StatusGiving{
				ID: inspiredStatus, With: map[string]any{inspiredDie: InspirationDie},
			},
		},
	}
	if err := definition.Validate(); err != nil {
		return nil, rpgerr.Wrapf(err, "bardic inspiration description is invalid")
	}
	return definition, nil
}

// Activate implements core.Action[FeatureInput] by refusing: Bardic
// Inspiration is used from its description. Build the action with
// [BardicInspiration.Definition]; the resolver pays its cost and gives the
// status. Nothing here spends, gives or publishes.
func (b *BardicInspiration) Activate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return rpgerr.Wrapf(ErrUsedFromItsDescription, "bardic inspiration")
}

// ToJSON converts the feature to JSON for persistence.
func (b *BardicInspiration) ToJSON() (json.RawMessage, error) {
	data := BardicInspirationData{Ref: b.Ref(), ID: b.id, Name: b.name}
	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal bardic inspiration data: %w", err)
	}
	return bytes, nil
}

// loadJSON loads the feature back from JSON.
func (b *BardicInspiration) loadJSON(data json.RawMessage) error {
	var stored BardicInspirationData
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("failed to unmarshal bardic inspiration data: %w", err)
	}
	b.id = stored.ID
	if b.id == "" {
		b.id = refs.Features.BardicInspiration().ID
	}
	b.name = stored.Name
	if b.name == "" {
		b.name = InspirationName
	}
	return nil
}
