// Package resources provides D&D 5e resource key constants and helpers.
package resources

import (
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
)

// HitDiceResourceConfig contains configuration for creating a hit dice resource
type HitDiceResourceConfig struct {
	// CharacterID is the ID of the character this resource belongs to
	CharacterID string

	// Level is the character's total level (determines maximum hit dice)
	Level int
}

// NewHitDiceResource creates a RecoverableResource configured for hit dice:
// one die per level, filled by a long rest with half the maximum, at least
// one (combat.RefillHalfAtLeastOne; PHB p.186). Nothing else about hit dice
// differs from any other pool.
func NewHitDiceResource(config HitDiceResourceConfig) *combat.RecoverableResource {
	return combat.NewRecoverableResource(combat.RecoverableResourceConfig{
		ID:          string(HitDice),
		Maximum:     config.Level,
		CharacterID: config.CharacterID,
		ResetType:   coreResources.ResetLongRest,
		Refill:      combat.RefillHalfAtLeastOne,
	})
}
