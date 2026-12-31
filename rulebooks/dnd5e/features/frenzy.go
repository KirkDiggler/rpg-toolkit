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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// Frenzy is the Berserker's level 3 feature (Path of the Berserker,
// rpg-project#2014): a rage entered in a frenzy. It is its own button beside
// Rage, priced as Rage is (a bonus action and a rage charge), and its
// description gives the frenzied status, which gives raging under the same
// link and grants the bonus melee attack each later turn; when the rage ends
// the frenzy ends with it and gives a level of exhaustion. All of that is the
// status's data (status.martialFrenzied); this type only describes the press
// with the owner's numbers, as [Rage] does, and refuses what Rage refuses.
//
// It is used from its description ([Frenzy.Definition]); [Frenzy.Activate]
// refuses. Like Rage it stores no level and owns no pool: the owner answers
// both.
type Frenzy struct {
	id   string
	name string
}

// FrenzyData is the JSON structure Frenzy saves: its ref, id and name. Its
// charges are the owner's rage charges, saved with the owner.
type FrenzyData struct {
	Ref  *core.Ref `json:"ref"`
	ID   string    `json:"id"`
	Name string    `json:"name"`
}

// frenziedStatus is the frenzied status's id.
const frenziedStatus = "frenzied"

// createFrenzy is the factory's Frenzy.
func createFrenzy() *Frenzy {
	return &Frenzy{id: refs.Features.Frenzy().ID, name: "Frenzy"}
}

// Ref returns the unique ref for the Frenzy feature.
func (f *Frenzy) Ref() *core.Ref { return refs.Features.Frenzy() }

// Status reports Frenzy by name. It owns no resource: the rage charges it
// spends are reported by Rage.
func (f *Frenzy) Status(*StatusInput) (*StatusOutput, error) {
	return &StatusOutput{Status: &Status{Ref: *refs.Features.Frenzy(), Name: f.displayName()}}, nil
}

// displayName is the name, or "Frenzy" when none was saved.
func (f *Frenzy) displayName() string {
	if f.name == "" {
		return "Frenzy"
	}
	return f.name
}

// Name returns the display name for the Frenzy feature.
func (f *Frenzy) Name() string { return f.name }

// Description returns what activating this feature does, in the player's voice.
func (f *Frenzy) Description() string {
	return "Enter a rage and go into a frenzy. While frenzied you can make a single melee weapon attack as a bonus action " +
		"on each of your turns after this one. When the rage ends, you suffer one level of exhaustion."
}

// GetID implements core.Entity.
func (f *Frenzy) GetID() string { return f.id }

// GetType implements core.Entity.
func (f *Frenzy) GetType() core.EntityType { return EntityTypeFeature }

// refuseOwner refuses what Frenzy asks of WHO the owner is and WHAT she
// holds, and returns her barbarian level: she cannot frenzy while raging (the
// frenzy is chosen as the rage begins) nor while frenzied, nor with no
// barbarian level, nor when her statuses cannot be read. Both
// [Frenzy.Definition] and [Frenzy.CanActivate] ask it.
func (f *Frenzy) refuseOwner(owner core.Entity) (int, error) {
	for _, held := range []string{ragingStatus, frenziedStatus} {
		if err := refuseWhileHolding(&refuseWhileHoldingInput{Owner: owner, Status: held}); err != nil {
			return 0, err
		}
	}
	return ownerClassLevel(owner, classes.Barbarian, "frenzy")
}

// Definition describes Frenzy as data, with this owner's numbers: a bonus
// action and one rage charge (none at barbarian 20), to put frenzied on its
// user with her rage bonus from the barbarian table, which frenzied passes on
// to the raging it gives. It is not a named ability: no stat block or item
// writes "frenzy", so the description is built here, not by DescribeFromRef. It refuses as [Frenzy.CanActivate] does, except for
// an empty pool, which the gate refuses.
func (f *Frenzy) Definition(owner core.Entity) (*actions.Definition, error) {
	level, err := f.refuseOwner(owner)
	if err != nil {
		return nil, err
	}
	var pools map[coreResources.ResourceKey]int
	if level < unlimitedRageLevel {
		pools = map[coreResources.ResourceKey]int{resources.RageCharges: 1}
	}
	definition := &actions.Definition{
		Ref:         *refs.Features.Frenzy(),
		Name:        f.displayName(),
		Description: f.Description(),
		Cost: &dnd5eCombat.SpendProfile{
			Slots: map[combat.ActionType]int{combat.ActionBonus: 1},
			Pools: pools,
		},
		Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: frenziedGiving(rageDamageBonus(level))},
	}
	if err := definition.Validate(); err != nil {
		return nil, rpgerr.Wrapf(err, "frenzy description is invalid")
	}
	return definition, nil
}

// CanActivate implements core.Action[FeatureInput]: it refuses what
// [Frenzy.Definition] refuses and, below barbarian 20, an owner with no rage
// charge left.
func (f *Frenzy) CanActivate(_ context.Context, owner core.Entity, _ FeatureInput) error {
	level, err := f.refuseOwner(owner)
	if err != nil {
		return err
	}
	if level >= unlimitedRageLevel {
		return nil
	}
	accessor, ok := owner.(coreResources.ResourceAccessor)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not implement ResourceAccessor")
	}
	if !accessor.IsResourceAvailable(resources.RageCharges) {
		return rpgerr.New(rpgerr.CodeResourceExhausted, "no rage uses remaining")
	}
	return nil
}

// Activate implements core.Action[FeatureInput] by refusing: Frenzy is used
// from its description.
func (f *Frenzy) Activate(_ context.Context, _ core.Entity, _ FeatureInput) error {
	return rpgerr.Wrapf(ErrUsedFromItsDescription, "frenzy")
}

// loadJSON loads Frenzy's id and name.
func (f *Frenzy) loadJSON(data json.RawMessage) error {
	var saved FrenzyData
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("failed to unmarshal frenzy data: %w", err)
	}
	f.id = saved.ID
	f.name = saved.Name
	return nil
}

// ToJSON saves Frenzy's ref, id and name.
func (f *Frenzy) ToJSON() (json.RawMessage, error) {
	bytes, err := json.Marshal(FrenzyData{Ref: refs.Features.Frenzy(), ID: f.id, Name: f.name})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal frenzy data: %w", err)
	}
	return bytes, nil
}

// frenziedGiving is the frenzied status with the rage bonus it passes on to
// the raging it gives.
func frenziedGiving(bonus int) *actions.StatusGiving {
	return &actions.StatusGiving{ID: frenziedStatus, With: map[string]any{ragingDamageBonus: bonus}}
}

// needsATurn marks Frenzy as meaning something only on a turn ([NeedsATurn]):
// its rage ends on its holder's turn end and its bonus attack is a turn's.
func (f *Frenzy) needsATurn() {}

// ActionType returns the action economy cost to frenzy: a bonus action.
func (f *Frenzy) ActionType() combat.ActionType { return combat.ActionBonus }
