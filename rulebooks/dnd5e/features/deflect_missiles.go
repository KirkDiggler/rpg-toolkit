// Package features provides D&D 5e class features implementation
package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// DeflectMissilesThrow is the [FeatureInput.Action] that activates the
// catch-and-throw instead of the deflection.
const DeflectMissilesThrow = "throw"

// DeflectMissiles represents the monk's Deflect Missiles feature: a reaction
// that reduces a ranged weapon attack's damage by 1d10 + Dexterity modifier +
// monk level, and an optional catch-and-throw. It implements
// core.Action[FeatureInput]; both halves are activated by the monk.
//
// It stores no monk level and no Dexterity modifier. The deflection asks its
// owner for both at the moment it is activated.
type DeflectMissiles struct {
	id          string
	name        string
	characterID string
}

// DeflectMissilesData is the JSON structure for persisting Deflect Missiles
// state. A blob saved with the old "monk_level" or "dex_modifier" keys loads
// and the copies are ignored.
type DeflectMissilesData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref returns the unique ref for the Deflect Missiles feature.
func (d *DeflectMissiles) Ref() *core.Ref { return refs.Features.DeflectMissiles() }

// Status reports the feature's non-mutating status surface, without
// serializing ToJSON. Deflect Missiles owns no resource pool — the optional
// 1-Ki catch-and-throw is paid by the owner at activation, not tracked here —
// so Resource is nil.
func (d *DeflectMissiles) Status(*StatusInput) (*StatusOutput, error) {
	name := d.name
	if name == "" {
		name = "Deflect Missiles"
	}
	return &StatusOutput{Status: &Status{
		Ref:  *refs.Features.DeflectMissiles(),
		Name: name,
	}}, nil
}

// Name returns the display name for the Deflect Missiles feature.
func (d *DeflectMissiles) Name() string { return d.name }

// Description says the feature is not in play. Its press would publish the
// reduction and throw events, but nothing consumes them, so no damage would
// be reduced (toolkit#1992): the press is refused ([NotInPlay]) and the card
// says so, in the rulebook's one convention for it. The "Not yet
// implemented." sentence goes when it leaves the list.
func (d *DeflectMissiles) Description() string {
	return "Not yet implemented. Will let you use your reaction to reduce the damage of a ranged weapon attack " +
		"that hits you by 1d10 + your Dexterity modifier + your monk level, and catch and throw the missile " +
		"for 1 ki point when that reduces it to 0."
}

// GetID implements core.Entity
func (d *DeflectMissiles) GetID() string {
	return d.id
}

// GetType implements core.Entity
func (d *DeflectMissiles) GetType() core.EntityType {
	return EntityTypeFeature
}

// CanActivate implements core.Action[FeatureInput]. The deflection is refused
// for an owner that cannot answer its monk level and ability scores, or holds
// no monk levels. The catch-and-throw is not gated here: the game server
// tracks whether the damage reached zero and spends the Ki.
//
// Deflect Missiles is not in play ([NotInPlay], toolkit#1992), so it is
// refused first, and the reaction is kept; [DeflectMissiles.canPress] is
// the check behind it.
func (d *DeflectMissiles) CanActivate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if err := refuseNotInPlay(d.Ref(), "Deflect Missiles"); err != nil {
		return err
	}
	return d.canPress(ctx, owner, input)
}

// canPress is the deflection's own check, as described on
// [DeflectMissiles.CanActivate].
func (d *DeflectMissiles) canPress(_ context.Context, owner core.Entity, input FeatureInput) error {
	if input.Action == DeflectMissilesThrow {
		return nil
	}
	_, err := deflectionBonus(owner)
	return err
}

// Activate implements core.Action[FeatureInput].
//
// With no action it is the deflection: it asks the owner its monk level and
// Dexterity modifier, rolls 1d10 with the input's roller, and publishes the
// reduction. With [DeflectMissilesThrow] it publishes the catch-and-throw,
// which the game server resolves (Ki, attack roll, damage).
//
// It is refused while Deflect Missiles is not in play ([NotInPlay]);
// [DeflectMissiles.press] is the act behind it.
func (d *DeflectMissiles) Activate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if err := refuseNotInPlay(d.Ref(), "Deflect Missiles"); err != nil {
		return err
	}
	return d.press(ctx, owner, input)
}

// press is the deflection or the catch-and-throw, as described on
// [DeflectMissiles.Activate].
func (d *DeflectMissiles) press(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if err := d.canPress(ctx, owner, input); err != nil {
		return err
	}
	if input.Action == DeflectMissilesThrow {
		return d.publishThrow(ctx, owner, input)
	}
	bonus, err := deflectionBonus(owner)
	if err != nil {
		return err
	}
	roller := input.Roller
	if roller == nil {
		roller = dice.NewRoller()
	}
	roll, err := roller.Roll(ctx, 10)
	if err != nil {
		return rpgerr.Wrap(err, "failed to roll deflect missiles reduction")
	}
	if input.Bus != nil {
		topic := dnd5eEvents.DeflectMissilesTriggerTopic.On(input.Bus)
		err := topic.Publish(ctx, dnd5eEvents.DeflectMissilesTriggerEvent{
			CharacterID: owner.GetID(),
			Reduction:   roll + bonus,
			Source:      refs.Features.DeflectMissiles().ID,
		})
		if err != nil {
			return rpgerr.Wrap(err, "failed to publish deflect missiles trigger event")
		}
	}
	return nil
}

// publishThrow publishes the catch-and-throw for the game server to resolve.
func (d *DeflectMissiles) publishThrow(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if input.Bus == nil {
		return nil
	}
	topic := dnd5eEvents.DeflectMissilesThrowTopic.On(input.Bus)
	if err := topic.Publish(ctx, dnd5eEvents.DeflectMissilesThrowEvent{
		CharacterID: owner.GetID(),
		Source:      refs.Features.DeflectMissiles().ID,
	}); err != nil {
		return rpgerr.Wrap(err, "failed to publish deflect missiles throw event")
	}
	return nil
}

// deflectionBonus is the fixed part of the reduction — Dexterity modifier
// plus monk level — asked of the owner at activation. An owner that cannot
// answer either, or holds no monk levels, is refused.
func deflectionBonus(owner core.Entity) (int, error) {
	level, err := ownerClassLevel(owner, classes.Monk, "deflect missiles")
	if err != nil {
		return 0, err
	}
	scores, ok := owner.(interface{ AbilityScores() shared.AbilityScores })
	if !ok {
		return 0, rpgerr.New(rpgerr.CodeInvalidArgument, "deflect missiles: owner cannot answer its ability scores")
	}
	return scores.AbilityScores().Modifier(abilities.DEX) + level, nil
}

// loadJSON loads Deflect Missiles state from JSON
func (d *DeflectMissiles) loadJSON(data json.RawMessage) error {
	var deflectData DeflectMissilesData
	if err := json.Unmarshal(data, &deflectData); err != nil {
		return fmt.Errorf("failed to unmarshal deflect missiles data: %w", err)
	}

	d.id = deflectData.ID
	d.name = deflectData.Name
	d.characterID = deflectData.CharacterID

	return nil
}

// ToJSON converts Deflect Missiles to JSON for persistence
func (d *DeflectMissiles) ToJSON() (json.RawMessage, error) {
	data := DeflectMissilesData{
		Ref:         refs.Features.DeflectMissiles(),
		ID:          d.id,
		Name:        d.name,
		CharacterID: d.characterID,
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal deflect missiles data: %w", err)
	}

	return bytes, nil
}

// ActionType returns the action economy cost to activate deflect missiles (reaction)
func (d *DeflectMissiles) ActionType() combat.ActionType {
	return combat.ActionReaction
}
