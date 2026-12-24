package features_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Example demonstrates how rage is used: from its description, which gives
// the barbarian the rulebook's raging status with her level's damage bonus.
func Example() {
	// Mock level 5 barbarian with rage charges resource
	barbarian := &mockCharacter{
		id:             "conan",
		barbarianLevel: 5,
		resources: map[coreResources.ResourceKey]int{
			resources.RageCharges: 3, // Level 5 barbarian has 3 rage uses
		},
	}

	// Server has stored feature JSON (resource state is owned by character, not feature)
	featureJSON := json.RawMessage(`{
		"ref": {"module": "dnd5e", "type": "features", "id": "rage"},
		"id": "rage",
		"name": "Rage"
	}`)

	// Load the feature
	feature, _ := features.LoadJSON(featureJSON)

	// Player activates rage: it is used from its description, so the door
	// gives the status, pays the cost and puts it among her statuses
	if err := rageFromItsDescription(feature, barbarian); err != nil {
		fmt.Printf("Failed to rage: %v\n", err)
		return
	}

	for _, held := range barbarian.statuses {
		fmt.Printf("%s holds %s with damage bonus %v\n", barbarian.id, held.ID, held.With["damage_bonus"])
	}

	// Output: conan holds raging with damage bonus 2
}

type mockCharacter struct {
	id             string
	barbarianLevel int
	resources      map[coreResources.ResourceKey]int
	statuses       []status.Data
}

// ClassLevel answers the named class-level question: the mock holds only
// barbarian levels.
func (m *mockCharacter) ClassLevel(class classes.Class) int {
	if class == classes.Barbarian {
		return m.barbarianLevel
	}
	return 0
}

func (m *mockCharacter) GetID() string            { return m.id }
func (m *mockCharacter) GetType() core.EntityType { return "character" }

// Statuses reports what the character holds: nothing at first, so Rage may
// start.
func (m *mockCharacter) Statuses() []status.Data { return m.statuses }

// IsResourceAvailable implements coreResources.ResourceAccessor
func (m *mockCharacter) IsResourceAvailable(key coreResources.ResourceKey) bool {
	if m.resources == nil {
		return false
	}
	current, ok := m.resources[key]
	return ok && current > 0
}

// UseResource implements coreResources.ResourceAccessor
func (m *mockCharacter) UseResource(key coreResources.ResourceKey, amount int) error {
	if m.resources == nil {
		return fmt.Errorf("resource %s not found", key)
	}
	if current, ok := m.resources[key]; ok {
		m.resources[key] = current - amount
	}
	return nil
}
