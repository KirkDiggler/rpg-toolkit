// Package features provides D&D 5e class features implementation
package features

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// FlurryOfBlows represents the monk's Flurry of Blows feature.
// It implements core.Action[FeatureInput] for activation.
// When activated, consumes 1 Ki point and banks two flurry-strike capacity.
type FlurryOfBlows struct {
	id          string
	name        string
	characterID string // Character this feature belongs to
}

// FlurryOfBlowsData is the JSON structure for persisting Flurry of Blows state
type FlurryOfBlowsData struct {
	Ref         *core.Ref `json:"ref"`
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	CharacterID string    `json:"character_id"`
}

// Ref returns the unique ref for the Flurry of Blows feature.
func (f *FlurryOfBlows) Ref() *core.Ref { return refs.Features.FlurryOfBlows() }

// Status reports the monk's character-owned Ki pool through the non-mutating
// status surface, without serializing ToJSON. Flurry of Blows shares the Ki
// pool with every other monk Ki feature, so a non-nil [StatusInput.Owner] that
// carries Ki is required; the key reported is the single shared resources.Ki.
func (f *FlurryOfBlows) Status(in *StatusInput) (*StatusOutput, error) {
	return reportKiStatus(in, refs.Features.FlurryOfBlows(), f.name, "Flurry of Blows")
}

// Name returns the display name for the Flurry of Blows feature.
func (f *FlurryOfBlows) Name() string { return f.name }

// Description returns what activating this feature does, in the player's
// voice. No action can make the flurry strikes yet (rpg-project#2060), so
// the words say it is not in play and its press is refused ([NotInPlay]);
// the "Not yet implemented." sentence goes when it leaves the list.
func (f *FlurryOfBlows) Description() string {
	return "Not yet implemented. Will let you spend 1 ki point right after you take the Attack action " +
		"to make two unarmed strikes as a bonus action."
}

// GetID implements core.Entity
func (f *FlurryOfBlows) GetID() string {
	return f.id
}

// GetType implements core.Entity
func (f *FlurryOfBlows) GetType() core.EntityType {
	return EntityTypeFeature
}

// CanActivate implements core.Action[FeatureInput]. Flurry of Blows is not
// in play ([NotInPlay]): its strikes cannot be made until resolution's half
// of rpg-project#2060 lands, so the press is refused and nothing is spent.
// Behind that refusal is [FlurryOfBlows.canPress], the press's own check.
func (f *FlurryOfBlows) CanActivate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if err := refuseNotInPlay(f.Ref(), "Flurry of Blows"); err != nil {
		return err
	}
	return f.canPress(ctx, owner, input)
}

// errFlurryBeforeAttack is the words the press is refused in before the
// Attack action this turn.
const errFlurryBeforeAttack = "Flurry of Blows comes right after you take the Attack action this turn"

// canPress is the press's own check: a monk with ki who has taken the
// Attack action this turn (2014: "immediately after you take the Attack
// action").
//
// WHAT IT READS FOR THE ATTACK ACTION is the ledger's own evidence: the
// Martial Arts bonus attack that [character.CostOfAttack] banks when a monk
// takes the Attack action. Not the attack capacity itself, which is zero
// once the swings are spent, so a level-2 monk who has attacked would be
// refused. Where it falls short of 2014: a monk who attacks with a weapon
// that is not a monk weapon, or in armour or with a shield, banks no Martial
// Arts bonus attack and is refused here, though the rule allows the flurry.
// The Attack action recording itself (the bank side as data) is the tool
// that closes it.
func (f *FlurryOfBlows) canPress(_ context.Context, owner core.Entity, _ FeatureInput) error {
	accessor, ok := owner.(coreResources.ResourceAccessor)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner does not implement ResourceAccessor")
	}
	if !accessor.IsResourceAvailable(resources.Ki) {
		return rpgerr.New(rpgerr.CodeResourceExhausted, "no ki points remaining")
	}
	ledger, ok := owner.(interface {
		CapacityLeft(combat.CapacityType) int
	})
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner cannot say what it has banked this turn")
	}
	if ledger.CapacityLeft(combat.CapacityMartialArtsBonusAttack) <= 0 {
		return rpgerr.New(rpgerr.CodePrerequisiteNotMet, errFlurryBeforeAttack)
	}
	return nil
}

type flurryOwner interface {
	coreResources.ResourceAccessor
	BankCapacity(combat.CapacityType, int)
}

// Activate implements core.Action[FeatureInput]: refused while Flurry of
// Blows is not in play ([NotInPlay]), and otherwise [FlurryOfBlows.press].
func (f *FlurryOfBlows) Activate(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if err := refuseNotInPlay(f.Ref(), "Flurry of Blows"); err != nil {
		return err
	}
	return f.press(ctx, owner, input)
}

// press spends 1 ki and banks two flurry strikes for this turn: each is
// made from the capacity table's flurry strike entry
// ([character.AssembleFlurryStrike]). The bonus action is the press's slot
// ([FlurryOfBlows.ActionType]), taken by whoever pays the press. The bank is
// the turn's: the turn's end empties it.
func (f *FlurryOfBlows) press(ctx context.Context, owner core.Entity, input FeatureInput) error {
	if err := f.canPress(ctx, owner, input); err != nil {
		return err
	}

	monk, ok := owner.(flurryOwner)
	if !ok {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "owner cannot bank flurry strike capacity")
	}
	if err := monk.UseResource(resources.Ki, 1); err != nil {
		return rpgerr.Wrapf(err, "failed to use ki for flurry of blows")
	}
	monk.BankCapacity(combat.CapacityFlurryStrike, 2)
	return nil
}

// loadJSON loads Flurry of Blows state from JSON
func (f *FlurryOfBlows) loadJSON(data json.RawMessage) error {
	var flurryData FlurryOfBlowsData
	if err := json.Unmarshal(data, &flurryData); err != nil {
		return fmt.Errorf("failed to unmarshal flurry of blows data: %w", err)
	}

	f.id = flurryData.ID
	f.name = flurryData.Name
	f.characterID = flurryData.CharacterID

	return nil
}

// ToJSON converts Flurry of Blows to JSON for persistence
func (f *FlurryOfBlows) ToJSON() (json.RawMessage, error) {
	data := FlurryOfBlowsData{
		Ref:         refs.Features.FlurryOfBlows(),
		ID:          f.id,
		Name:        f.name,
		CharacterID: f.characterID,
	}

	bytes, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal flurry of blows data: %w", err)
	}

	return bytes, nil
}

// ActionType returns the action economy cost to activate flurry of blows (bonus action)
func (f *FlurryOfBlows) ActionType() coreCombat.ActionType {
	return coreCombat.ActionBonus
}
