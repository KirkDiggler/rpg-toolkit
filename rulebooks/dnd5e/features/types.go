// Package features provides D&D 5e class features implementation
package features

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
)

// Type is the content type for features within the dnd5e module
// NOTE: Prefer using refs.TypeFeatures for consistency with the refs package
const Type core.Type = "features"

// EntityTypeFeature is the entity type for features
const EntityTypeFeature core.EntityType = "feature"

// Grant represents a feature granted to a character (e.g., from a class level)
type Grant struct {
	ID core.ID
}

// FeatureInput provides input data for feature activation.
// Most features need no input (rage, second wind, etc).
// Some features will need choices (wild shape forms, channel divinity options).
type FeatureInput struct {
	// Bus is provided by the character/owner during activation
	Bus events.EventBus `json:"-"`

	// Action is a feature's own activation word, read by Deflect Missiles
	// alone (DeflectMissilesThrow). It never chooses a feature's option: a
	// feature with options ([DescribesOptions]) is used from the option its
	// key names, compiled by the sheet.
	Action string `json:"action,omitempty"`

	// TargetID is who the feature lands on, for a feature that grants across
	// entities rather than to its own owner. Bardic Inspiration is the first;
	// every other feature in this package leaves it empty and never reads it.
	//
	// It mirrors combatabilities.CombatAbilityInput.TargetID rather than
	// inventing a second way to name somebody.
	TargetID string `json:"-"`

	// Roller is the interaction-scoped dice roller for features that roll
	// (e.g., Second Wind's healing d10). Nil retains the production default
	// roller; resolution supplies the interaction's roller so exact traces
	// never depend on process-global randomness.
	Roller dice.Roller `json:"-"`
}
