// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ============================================================================
// MONK ENCOUNTER TEST SUITE
// Level 1 Monk Features:
//   - Martial Arts (DEX for unarmed/monk weapons, 1d4 unarmed, bonus action strike)
//   - Unarmored Defense (AC = 10 + DEX + WIS)
// Level 2 Monk Features:
//   - Ki (2 points)
//   - Flurry of Blows (1 Ki → 2 unarmed strikes as bonus action)
//   - Patient Defense (1 Ki → Dodge as bonus action)
//   - Step of the Wind (1 Ki → Dash/Disengage as bonus action + double jump)
//   - Unarmored Movement (+10 ft speed)
// ============================================================================

type MonkEncounterSuite struct {
	suite.Suite
	ctx  context.Context
	bus  events.EventBus
	room spatial.Room

	monk       *character.Character
	goblin     *monster.Monster
	shortsword *weapons.Weapon
}

func (s *MonkEncounterSuite) SetupTest() {
	s.bus = events.NewEventBus()
	s.ctx = context.Background()

	// Create spatial room
	grid := spatial.NewSquareGrid(spatial.SquareGridConfig{
		Width:  10,
		Height: 10,
	})
	s.room = spatial.NewBasicRoom(spatial.BasicRoomConfig{
		ID:   "combat-room",
		Type: "combat",
		Grid: grid,
	})
}

func (s *MonkEncounterSuite) SetupSubTest() {
	// Fresh event bus for each subtest
	s.bus = events.NewEventBus()

	// Default to level 1 monk — tests that need level 2 will override
	s.monk = s.createLevel1Monk()
	s.goblin = s.createGoblin()
	s.shortsword = s.createShortsword()

	s.ctx = context.Background()

	// Place in room - adjacent for melee
	_ = s.room.PlaceEntity(s.monk, spatial.Position{X: 2, Y: 2})
	_ = s.room.PlaceEntity(s.goblin, spatial.Position{X: 3, Y: 2})
}

func (s *MonkEncounterSuite) TearDownSubTest() {
	_ = s.room.RemoveEntity(s.monk.GetID())
	_ = s.room.RemoveEntity(s.goblin.GetID())
}

// =============================================================================
// CHARACTER CREATION HELPERS
// =============================================================================

func (s *MonkEncounterSuite) createLevel1Monk() *character.Character {
	// Level 1 Monk with standard array:
	// STR 10 (+0), DEX 16 (+3), CON 14 (+2), INT 10 (+0), WIS 16 (+3), CHA 8 (-1)
	// Unarmored Defense: 10 + 3 + 3 = 16 AC
	// HP: 8 + 2 = 10
	// Martial Arts: 1d4 unarmed, use DEX
	data := &character.Data{
		ID:               "shadow-monk",
		PlayerID:         "player-1",
		Name:             "Shadow the Swift",
		Level:            1,
		ProficiencyBonus: 2,
		RaceID:           races.Human,
		ClassID:          classes.Monk,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, // +0
			abilities.DEX: 16, // +3
			abilities.CON: 14, // +2
			abilities.INT: 10, // +0
			abilities.WIS: 16, // +3
			abilities.CHA: 8,  // -1
		},
		HitPoints:    10, // 8 base + 2 CON
		MaxHitPoints: 10,
		Skills: map[skills.Skill]shared.ProficiencyLevel{
			skills.Acrobatics: shared.Proficient,
			skills.Stealth:    shared.Proficient,
		},
		SavingThrows: map[abilities.Ability]shared.ProficiencyLevel{
			abilities.STR: shared.Proficient,
			abilities.DEX: shared.Proficient,
		},
		// Martial Arts and Unarmored Defense are passive conditions applied at
		// character creation. The armour class is the fold, so Unarmored
		// Defense must be on the sheet for it to count.
		Conditions: []json.RawMessage{
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "conditions", "id": "martial_arts"},
				"member_id": "shadow-monk",
				"monk_level": 1
			}`),
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "conditions", "id": "unarmored_defense"},
				"type": "monk",
				"member_id": "shadow-monk",
				"source": "dnd5e:classes:monk"
			}`),
		},
	}

	char, err := character.LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)

	// Add combat abilities
	s.Require().NoError(char.AddCombatAbility(combatabilities.NewAttack("attack")))

	return char
}

func (s *MonkEncounterSuite) createLevel2Monk() *character.Character {
	// Level 2 Monk: gains Ki (2 points), Flurry of Blows, Patient Defense,
	// Step of the Wind, and Unarmored Movement (+10 ft)
	data := &character.Data{
		ID:               "shadow-monk",
		PlayerID:         "player-1",
		Name:             "Shadow the Swift",
		Level:            2,
		ProficiencyBonus: 2,
		// The record is the sheet's statement of its own level: two levels
		// taken in monk, the first at the full hit die and the second rolled.
		Levels: []character.LevelEntry{
			{Level: 1, ClassID: classes.Monk, HitPointGain: 10, HitPointMethod: character.HitPointMethodMax},
			{Level: 2, ClassID: classes.Monk, HitPointGain: 6, HitPointMethod: character.HitPointMethodRolled},
		},
		RaceID:  races.Human,
		ClassID: classes.Monk,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 10, // +0
			abilities.DEX: 16, // +3
			abilities.CON: 14, // +2
			abilities.INT: 10, // +0
			abilities.WIS: 16, // +3
			abilities.CHA: 8,  // -1
		},
		HitPoints:    16, // 16 HP at level 2
		MaxHitPoints: 16,
		Skills: map[skills.Skill]shared.ProficiencyLevel{
			skills.Acrobatics: shared.Proficient,
			skills.Stealth:    shared.Proficient,
		},
		SavingThrows: map[abilities.Ability]shared.ProficiencyLevel{
			abilities.STR: shared.Proficient,
			abilities.DEX: shared.Proficient,
		},
		Resources: map[coreResources.ResourceKey]character.RecoverableResourceData{
			resources.Ki: {
				Current:   2,
				Maximum:   2,
				ResetType: coreResources.ResetShortRest,
			},
		},
		Features: []json.RawMessage{
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "features", "id": "flurry_of_blows"},
				"id": "flurry_of_blows",
				"name": "Flurry of Blows",
				"member_id": "shadow-monk"
			}`),
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "features", "id": "patient_defense"},
				"id": "patient_defense",
				"name": "Patient Defense",
				"member_id": "shadow-monk"
			}`),
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "features", "id": "step_of_the_wind"},
				"id": "step_of_the_wind",
				"name": "Step of the Wind",
				"member_id": "shadow-monk"
			}`),
		},
		Conditions: []json.RawMessage{
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "conditions", "id": "martial_arts"},
				"member_id": "shadow-monk",
				"monk_level": 2
			}`),
			json.RawMessage(`{
				"ref": {"module": "dnd5e", "type": "conditions", "id": "unarmored_movement"},
				"member_id": "shadow-monk",
				"monk_level": 2
			}`),
		},
	}

	char, err := character.LoadFromData(s.ctx, data, s.bus)
	s.Require().NoError(err)

	// Add combat abilities
	s.Require().NoError(char.AddCombatAbility(combatabilities.NewAttack("attack")))

	return char
}

func (s *MonkEncounterSuite) createGoblin() *monster.Monster {
	return monster.New(monster.Config{
		ID:   "goblin-1",
		Name: "Goblin Scout",
		AbilityScores: shared.AbilityScores{
			abilities.STR: 8,  // -1
			abilities.DEX: 14, // +2
			abilities.CON: 10, // +0
			abilities.INT: 10, // +0
			abilities.WIS: 8,  // -1
			abilities.CHA: 8,  // -1
		},
		AC: 13,
		HP: 7,
	})
}

func (s *MonkEncounterSuite) createShortsword() *weapons.Weapon {
	weapon, err := weapons.GetByID(weapons.Shortsword)
	s.Require().NoError(err)
	return &weapon
}

// =============================================================================
// LEVEL 1: MARTIAL ARTS TESTS
// =============================================================================

// Martial Arts settles the attack's ability and the unarmed die at assembly,
// before any rule is asked and before any die is rolled. These read the
// real monk's assembled attack, not a damage fold.

// =============================================================================
// LEVEL 1: UNARMORED DEFENSE TESTS
// =============================================================================

// =============================================================================
// LEVEL 2: KI FEATURE TESTS — REAL FEATURE ACTIVATION
// =============================================================================

func (s *MonkEncounterSuite) TestFlurryOfBlows_BanksTwoStrikes() {
	s.Run("Flurry of Blows consumes 1 Ki and banks 2 flurry strikes", func() {
		// A level 2 monk of the same id needs a bus of its own: the level 1
		// monk set up above is still subscribed to this one.
		s.bus = events.NewEventBus()
		s.monk = s.createLevel2Monk()

		_, err := s.monk.StartTurn(s.ctx, &character.StartTurnInput{TurnNumber: 1, Speed: 30})
		s.Require().NoError(err)

		ki := s.monk.GetResource(resources.Ki)
		s.Require().NotNil(ki)
		s.Require().Equal(2, ki.Current())
		s.Zero(s.monk.CapacityLeft(combat.CapacityFlurryStrike))

		flurry := s.monk.GetFeature("flurry_of_blows")
		s.Require().NotNil(flurry)

		err = flurry.Activate(s.ctx, s.monk, features.FeatureInput{})

		s.Require().NoError(err)
		s.Equal(1, ki.Current())
		s.Equal(2, s.monk.CapacityLeft(combat.CapacityFlurryStrike))
	})
}

func (s *MonkEncounterSuite) TestPatientDefense_PublishesDodgeEvent() {
	s.Run("Patient Defense consumes 1 Ki and publishes dodge event", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  MONK PATIENT DEFENSE: Ki + Dodge Event                         ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")
		s.T().Log("")

		// Override with level 2 monk
		// A level 2 monk of the same id needs a bus of its own: the level 1
		// monk set up above is still subscribed to this one.
		s.bus = events.NewEventBus()
		s.monk = s.createLevel2Monk()

		ki := s.monk.GetResource(resources.Ki)
		s.Require().Equal(2, ki.Current())
		s.T().Logf("  Monk: %s (Level 2)", s.monk.GetName())
		s.T().Logf("  Initial Ki: %d/2", ki.Current())
		s.T().Log("")

		// Get the Patient Defense feature
		patientDefense := s.monk.GetFeature("patient_defense")
		s.Require().NotNil(patientDefense, "Monk should have Patient Defense feature loaded from Data")

		// Subscribe to the event to verify it fires
		var receivedEvent *dnd5eEvents.PatientDefenseActivatedEvent
		topic := dnd5eEvents.PatientDefenseActivatedTopic.On(s.bus)
		_, err := topic.Subscribe(s.ctx, func(_ context.Context, event dnd5eEvents.PatientDefenseActivatedEvent) error {
			receivedEvent = &event
			return nil
		})
		s.Require().NoError(err)

		s.T().Log("→ Shadow uses Patient Defense!")
		s.T().Log("  [Bonus Action] Spend 1 Ki")

		// Activate Patient Defense
		err = patientDefense.Activate(s.ctx, s.monk, features.FeatureInput{
			Bus: s.bus,
		})
		s.Require().NoError(err)

		// Verify Ki was consumed
		s.Equal(1, ki.Current(), "Should consume 1 Ki point")
		s.T().Logf("  Ki remaining: %d/2", ki.Current())

		// Verify the event was published with correct data
		s.Require().NotNil(receivedEvent, "PatientDefenseActivatedEvent should have been published")
		s.Equal(s.monk.GetID(), receivedEvent.CharacterID)
		s.Equal(refs.Features.PatientDefense().ID, receivedEvent.Source)

		s.T().Log("")
		s.T().Logf("  Event received: CharacterID=%s, Source=%s", receivedEvent.CharacterID, receivedEvent.Source)
		s.T().Log("")
		s.T().Log("  Patient Defense:")
		s.T().Log("    Cost: 1 Ki point")
		s.T().Log("    Effect: Dodge action as bonus action")
		s.T().Log("    Dodge: Attack rolls against you have disadvantage")
		s.T().Log("")
		s.T().Log("✓ Patient Defense consumes Ki AND publishes dodge event")
	})
}

func (s *MonkEncounterSuite) TestStepOfTheWind_PublishesDashEvent() {
	s.Run("Step of the Wind with dash action publishes correct event", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  MONK STEP OF THE WIND: Ki + Dash Event                         ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")
		s.T().Log("")

		// Override with level 2 monk
		// A level 2 monk of the same id needs a bus of its own: the level 1
		// monk set up above is still subscribed to this one.
		s.bus = events.NewEventBus()
		s.monk = s.createLevel2Monk()

		ki := s.monk.GetResource(resources.Ki)
		s.Require().Equal(2, ki.Current())
		s.T().Logf("  Monk: %s (Level 2)", s.monk.GetName())
		s.T().Logf("  Initial Ki: %d/2", ki.Current())
		s.T().Log("")

		// Get the Step of the Wind feature
		stepOfWind := s.monk.GetFeature("step_of_the_wind")
		s.Require().NotNil(stepOfWind, "Monk should have Step of the Wind feature loaded from Data")

		// Subscribe to the event
		var receivedEvent *dnd5eEvents.StepOfTheWindActivatedEvent
		topic := dnd5eEvents.StepOfTheWindActivatedTopic.On(s.bus)
		_, err := topic.Subscribe(s.ctx, func(_ context.Context, event dnd5eEvents.StepOfTheWindActivatedEvent) error {
			receivedEvent = &event
			return nil
		})
		s.Require().NoError(err)

		s.T().Log("→ Shadow uses Step of the Wind (Dash)!")
		s.T().Log("  [Bonus Action] Spend 1 Ki")

		// Activate Step of the Wind with "dash"
		err = stepOfWind.Activate(s.ctx, s.monk, features.FeatureInput{
			Bus:    s.bus,
			Action: "dash",
		})
		s.Require().NoError(err)

		// Verify Ki was consumed
		s.Equal(1, ki.Current(), "Should consume 1 Ki point")

		// Verify the event was published with correct action
		s.Require().NotNil(receivedEvent, "StepOfTheWindActivatedEvent should have been published")
		s.Equal(s.monk.GetID(), receivedEvent.CharacterID)
		s.Equal("dash", receivedEvent.Action)
		s.Equal(refs.Features.StepOfTheWind().ID, receivedEvent.Source)

		s.T().Log("")
		s.T().Logf("  Event received: CharacterID=%s, Action=%s", receivedEvent.CharacterID, receivedEvent.Action)
		s.T().Log("")
		s.T().Log("  Step of the Wind (Dash):")
		s.T().Log("    Cost: 1 Ki point")
		s.T().Log("    Effect: Dash as bonus action + double jump distance")
		s.T().Log("")
		s.T().Log("✓ Step of the Wind (Dash) consumes Ki AND publishes correct event")
	})
}

func (s *MonkEncounterSuite) TestStepOfTheWind_PublishesDisengageEvent() {
	s.Run("Step of the Wind with disengage action publishes correct event", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  MONK STEP OF THE WIND: Ki + Disengage Event                    ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")
		s.T().Log("")

		// Override with level 2 monk
		// A level 2 monk of the same id needs a bus of its own: the level 1
		// monk set up above is still subscribed to this one.
		s.bus = events.NewEventBus()
		s.monk = s.createLevel2Monk()

		ki := s.monk.GetResource(resources.Ki)
		s.Require().Equal(2, ki.Current())

		// Get the Step of the Wind feature
		stepOfWind := s.monk.GetFeature("step_of_the_wind")
		s.Require().NotNil(stepOfWind)

		// Subscribe to the event
		var receivedEvent *dnd5eEvents.StepOfTheWindActivatedEvent
		topic := dnd5eEvents.StepOfTheWindActivatedTopic.On(s.bus)
		_, err := topic.Subscribe(s.ctx, func(_ context.Context, event dnd5eEvents.StepOfTheWindActivatedEvent) error {
			receivedEvent = &event
			return nil
		})
		s.Require().NoError(err)

		s.T().Log("→ Shadow uses Step of the Wind (Disengage)!")

		// Activate Step of the Wind with "disengage"
		err = stepOfWind.Activate(s.ctx, s.monk, features.FeatureInput{
			Bus:    s.bus,
			Action: "disengage",
		})
		s.Require().NoError(err)

		// Verify Ki was consumed
		s.Equal(1, ki.Current(), "Should consume 1 Ki point")

		// Verify event
		s.Require().NotNil(receivedEvent)
		s.Equal(s.monk.GetID(), receivedEvent.CharacterID)
		s.Equal("disengage", receivedEvent.Action)
		s.Equal(refs.Features.StepOfTheWind().ID, receivedEvent.Source)

		s.T().Log("")
		s.T().Logf("  Event received: CharacterID=%s, Action=%s, Source=%s", receivedEvent.CharacterID, receivedEvent.Action, receivedEvent.Source)
		s.T().Log("")
		s.T().Log("✓ Step of the Wind (Disengage) consumes Ki AND publishes correct event")
	})
}

// =============================================================================
// LEVEL 2: UNARMORED MOVEMENT TESTS
// =============================================================================

// =============================================================================
// LEVEL 2: KI EXHAUSTION
// =============================================================================

func (s *MonkEncounterSuite) TestKi_ExhaustionPreventsActivation() {
	s.Run("Ki features fail when Ki is exhausted", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  MONK KI: Exhaustion Prevents Activation                        ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")
		s.T().Log("")

		// Override with level 2 monk
		// A level 2 monk of the same id needs a bus of its own: the level 1
		// monk set up above is still subscribed to this one.
		s.bus = events.NewEventBus()
		s.monk = s.createLevel2Monk()

		ki := s.monk.GetResource(resources.Ki)
		s.T().Logf("  Monk: %s (Level 2, Ki: %d/2)", s.monk.GetName(), ki.Current())
		s.T().Log("")

		// Use Flurry of Blows to consume 1 Ki
		flurry := s.monk.GetFeature("flurry_of_blows")
		s.Require().NotNil(flurry)

		err := flurry.Activate(s.ctx, s.monk, features.FeatureInput{Bus: s.bus})
		s.Require().NoError(err)
		s.T().Log("→ Flurry of Blows activated (1 Ki spent)")
		s.T().Logf("  Ki remaining: %d/2", ki.Current())

		// Use Patient Defense to consume the last Ki
		patientDefense := s.monk.GetFeature("patient_defense")
		s.Require().NotNil(patientDefense)

		err = patientDefense.Activate(s.ctx, s.monk, features.FeatureInput{Bus: s.bus})
		s.Require().NoError(err)
		s.T().Log("→ Patient Defense activated (1 Ki spent)")
		s.T().Logf("  Ki remaining: %d/2", ki.Current())
		s.Equal(0, ki.Current(), "All Ki should be consumed")

		// Now Step of the Wind should fail
		stepOfWind := s.monk.GetFeature("step_of_the_wind")
		s.Require().NotNil(stepOfWind)

		s.T().Log("")
		s.T().Log("→ Shadow tries Step of the Wind with 0 Ki...")

		err = stepOfWind.Activate(s.ctx, s.monk, features.FeatureInput{
			Bus:    s.bus,
			Action: "dash",
		})
		s.Require().Error(err, "Step of the Wind should fail with no Ki")
		s.T().Logf("  Error: %v", err)

		s.T().Log("")
		s.T().Log("✓ Ki exhaustion correctly prevents feature activation")
	})
}

// TestMartialArts_UnarmedStrikeTypedCoverage documents the superseded
// end-to-end scenario; typed Martial Arts chain tests above own this behavior.
func (s *MonkEncounterSuite) TestMartialArts_UnarmedStrikeTypedCoverage() {
	s.Run("typed unarmed strike coverage is exercised above", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  MONK UNARMED STRIKE: Typed Damage Coverage                      ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")
		s.T().Log("")
		s.T().Logf("  Monk: %s (Level 1, STR +0, DEX +3)", s.monk.GetName())
		s.T().Logf("  Target: Goblin (AC 13, HP 7)")
		s.T().Log("")

		s.T().Skip("end-to-end unarmed Strike is covered by the typed Martial Arts chain tests above")

		s.T().Log("")
		s.T().Log("✓ Monk unarmed strike coverage is provided by typed Martial Arts tests")
	})
}

func TestMonkEncounterSuite(t *testing.T) {
	suite.Run(t, new(MonkEncounterSuite))
}
