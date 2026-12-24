package features_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Example demonstrates how rage works with the event system
func Example() {
	// Create event bus for game communication
	bus := events.NewEventBus()
	ctx := context.Background()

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
	// gives the status and pays the cost
	given, err := rageFromItsDescription(ctx, feature, barbarian, bus)
	if err != nil {
		fmt.Printf("Failed to rage: %v\n", err)
		return
	}
	if given.ID == "raging" {
		fmt.Printf("%s is now raging!\n", barbarian.GetID())
	}

	// Output: conan is now raging!
}

type mockCharacter struct {
	id             string
	barbarianLevel int
	resources      map[coreResources.ResourceKey]int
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

// GetConditions reports what the character holds: nothing, so Rage may start.
func (m *mockCharacter) GetConditions() []dnd5eEvents.ConditionBehavior { return nil }

// Statuses reports what the character holds: nothing, so Rage may start.
func (m *mockCharacter) Statuses() []status.Data { return nil }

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
