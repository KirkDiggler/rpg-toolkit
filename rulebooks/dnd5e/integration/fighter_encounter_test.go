// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package integration provides comprehensive encounter-level integration tests
// that demonstrate how each class's features work in combat scenarios.
// These tests serve as both verification AND documentation for toolkit integrators.
package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	mock_dice "github.com/KirkDiggler/rpg-toolkit/dice/mock"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ============================================================================
// FIGHTER ENCOUNTER TEST SUITE
// Level 1 Fighter Features:
//   - Second Wind (bonus action, heal 1d10 + level, once per short/long rest)
//   - Fighting Style (Defense: +1 AC with armor, Dueling: +2 damage one-handed, etc.)
//   - Proficiencies (all armor, shields, simple/martial weapons)
// ============================================================================

type FighterEncounterSuite struct {
	suite.Suite
	ctrl       *gomock.Controller
	ctx        context.Context
	bus        events.EventBus
	mockRoller *mock_dice.MockRoller
	room       spatial.Room

	fighter *mockFighterCharacter
	goblin  *monster.Monster
}

// mockFighterCharacter implements the interfaces needed for fighter testing
type mockFighterCharacter struct {
	id               string
	name             string
	level            int
	abilityScores    shared.AbilityScores
	proficiencyBonus int
	hitPoints        int
	maxHitPoints     int
	armorClass       int
	conditions       []dnd5eEvents.ConditionBehavior

	// hasShield and reactions are what Protection reads off this sheet,
	// through the cast, in place of the owner handle it used to be given.
	hasShield bool
	reactions int

	// pool is the sheet's shared resource pools, as the Character holds them:
	// Second Wind's uses are counted here.
	pool map[coreResources.ResourceKey]int
}

// IsResourceAvailable implements coreResources.ResourceAccessor.
func (m *mockFighterCharacter) IsResourceAvailable(key coreResources.ResourceKey) bool {
	return m.pool[key] > 0
}

// UseResource implements coreResources.ResourceAccessor.
func (m *mockFighterCharacter) UseResource(key coreResources.ResourceKey, amount int) error {
	if m.pool[key] < amount {
		return rpgerr.Newf(rpgerr.CodeResourceExhausted, "resource %s exhausted", key)
	}
	m.pool[key] -= amount
	return nil
}

func (m *mockFighterCharacter) GetID() string            { return m.id }
func (m *mockFighterCharacter) GetType() core.EntityType { return "character" }
func (m *mockFighterCharacter) GetName() string          { return m.name }
func (m *mockFighterCharacter) GetLevel() int            { return m.level }

// ClassLevel answers the named class-level question: the mock is a fighter of
// its level and holds no other class.
func (m *mockFighterCharacter) ClassLevel(class classes.Class) int {
	if class == classes.Fighter {
		return m.level
	}
	return 0
}
func (m *mockFighterCharacter) AbilityScores() shared.AbilityScores            { return m.abilityScores }
func (m *mockFighterCharacter) ProficiencyBonus() int                          { return m.proficiencyBonus }
func (m *mockFighterCharacter) GetHitPoints() int                              { return m.hitPoints }
func (m *mockFighterCharacter) GetMaxHitPoints() int                           { return m.maxHitPoints }
func (m *mockFighterCharacter) AC() int                                        { return m.armorClass }
func (m *mockFighterCharacter) IsDirty() bool                                  { return false }
func (m *mockFighterCharacter) PassivePerception() int                         { return 10 }
func (m *mockFighterCharacter) GetConditions() []dnd5eEvents.ConditionBehavior { return m.conditions }
func (m *mockFighterCharacter) HasShieldEquipped() bool                        { return m.hasShield }
func (m *mockFighterCharacter) CanReact() bool                                 { return m.reactions > 0 }

func (m *mockFighterCharacter) ApplyDamage(_ context.Context, input *combat.ApplyDamageInput) *combat.ApplyDamageResult {
	if input == nil {
		return &combat.ApplyDamageResult{CurrentHP: m.hitPoints, PreviousHP: m.hitPoints}
	}
	previousHP := m.hitPoints
	totalDamage := 0
	for _, instance := range input.Instances {
		totalDamage += instance.Amount
	}
	m.hitPoints -= totalDamage
	if m.hitPoints < 0 {
		m.hitPoints = 0
	}
	return &combat.ApplyDamageResult{TotalDamage: totalDamage, CurrentHP: m.hitPoints, PreviousHP: previousHP}
}

func (m *mockFighterCharacter) ApplyHealing(_ context.Context, amount int) int {
	previousHP := m.hitPoints
	m.hitPoints += amount
	if m.hitPoints > m.maxHitPoints {
		m.hitPoints = m.maxHitPoints
	}
	return m.hitPoints - previousHP
}

func TestFighterEncounterSuite(t *testing.T) {
	suite.Run(t, new(FighterEncounterSuite))
}

func (s *FighterEncounterSuite) SetupTest() {
	s.ctrl = gomock.NewController(s.T())
	s.bus = events.NewEventBus()
	s.mockRoller = mock_dice.NewMockRoller(s.ctrl)
	s.ctx = context.Background()

	grid := spatial.NewSquareGrid(spatial.SquareGridConfig{Width: 10, Height: 10})
	s.room = spatial.NewBasicRoom(spatial.BasicRoomConfig{ID: "combat-room", Type: "combat", Grid: grid})
}

func (s *FighterEncounterSuite) SetupSubTest() {
	s.bus = events.NewEventBus()

	s.fighter = s.createLevel1Fighter()
	s.goblin = s.createGoblin()

	s.ctx = context.Background()
	s.ctx = gamectx.WithRoom(s.ctx, s.room)

	_ = s.room.PlaceEntity(s.fighter, spatial.Position{X: 2, Y: 2})
	_ = s.room.PlaceEntity(s.goblin, spatial.Position{X: 3, Y: 2})
}

func (s *FighterEncounterSuite) TearDownSubTest() {
	_ = s.room.RemoveEntity(s.fighter.GetID())
	_ = s.room.RemoveEntity(s.goblin.GetID())
}

func (s *FighterEncounterSuite) TearDownTest() {
	s.ctrl.Finish()
}

// =============================================================================
// CHARACTER CREATION HELPERS
// =============================================================================

func (s *FighterEncounterSuite) createLevel1Fighter() *mockFighterCharacter {
	return &mockFighterCharacter{
		id: "fighter-1", name: "Sir Aldric", level: 1, proficiencyBonus: 2,
		hitPoints: 12, maxHitPoints: 12, armorClass: 16, // Chain mail + shield
		abilityScores: shared.AbilityScores{
			abilities.STR: 16, abilities.DEX: 14, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 10,
		},
		conditions: []dnd5eEvents.ConditionBehavior{},
		pool:       map[coreResources.ResourceKey]int{resources.SecondWind: 1},
	}
}

func (s *FighterEncounterSuite) createGoblin() *monster.Monster {
	return monster.New(monster.Config{
		ID: "goblin-1", Name: "Goblin", AC: 15, HP: 7,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 8, abilities.DEX: 14, abilities.CON: 10,
			abilities.INT: 10, abilities.WIS: 8, abilities.CHA: 8,
		},
	})
}

// createSecondWind creates a Second Wind feature for testing. It takes no
// level: activation asks the owner its fighter level.
func (s *FighterEncounterSuite) createSecondWind(characterID string) *features.SecondWind {
	output, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref:         refs.Features.SecondWind().String(),
		CharacterID: characterID,
	})
	s.Require().NoError(err)
	secondWind, ok := output.Feature.(*features.SecondWind)
	s.Require().True(ok, "Expected SecondWind feature")
	return secondWind
}

// =============================================================================
// SECOND WIND TESTS
// =============================================================================

func (s *FighterEncounterSuite) TestSecondWind_HealsCharacter() {
	s.Run("Second Wind heals 1d10 + fighter level", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  FIGHTER SECOND WIND: Basic Healing                              ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")

		secondWind := s.createSecondWind(s.fighter.GetID())

		// Used from its description: the cost is paid at the gate and the
		// healing declaration resolves to 1d10 + fighter level.
		calculation, err := useSecondWindFromItsDescription(
			s.ctx, s.T(), secondWind, s.fighter, &fixedD10Roller{face: 6})
		s.Require().NoError(err)

		s.Equal(6+1, calculation.Total, "a face of 6 plus fighter level 1")
		s.Require().Len(calculation.Components, 2)
		trace := calculation.Components[0].Dice
		s.Require().NotNil(trace)
		s.Equal("1d10", trace.Notation)
		s.Require().NotNil(calculation.Components[1].Modifier)
		s.Equal(1, *calculation.Components[1].Modifier, "Modifier should be fighter level (1)")

		s.T().Logf("✓ Second Wind heals %d (rolled %d + 1 level)", calculation.Total, trace.Subtotal)
	})
}

func (s *FighterEncounterSuite) TestSecondWind_OncePerShortRest() {
	s.Run("Second Wind can only be used once per short rest", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  FIGHTER SECOND WIND: Once Per Short Rest                        ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")

		secondWind := s.createSecondWind(s.fighter.GetID())

		// First use should succeed
		_, err := useSecondWindFromItsDescription(s.ctx, s.T(), secondWind, s.fighter, &fixedD10Roller{face: 6})
		s.Require().NoError(err)

		// Second use should fail at the gate
		_, err = useSecondWindFromItsDescription(s.ctx, s.T(), secondWind, s.fighter, &fixedD10Roller{face: 6})
		s.Require().Error(err)
		s.Equal(0, s.fighter.pool[resources.SecondWind], "the refused payment spends nothing more")

		s.T().Log("✓ Second Wind correctly limited to once per short rest")
	})
}

func (s *FighterEncounterSuite) TestSecondWind_ResetsOnShortRest() {
	s.Run("Second Wind resets on short rest", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  FIGHTER SECOND WIND: Resets on Short Rest                       ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")

		secondWind := s.createSecondWind(s.fighter.GetID())

		// Use Second Wind
		_, err := useSecondWindFromItsDescription(s.ctx, s.T(), secondWind, s.fighter, &fixedD10Roller{face: 6})
		s.Require().NoError(err)

		// Verify it's exhausted
		err = secondWind.CanActivate(s.ctx, s.fighter, features.FeatureInput{})
		s.Require().Error(err)

		// A short rest refills the sheet's shared pool (the Character's own
		// rest verb does this; the mock sheet stands in for it).
		s.fighter.pool[resources.SecondWind] = 1

		// Should be able to use again
		err = secondWind.CanActivate(s.ctx, s.fighter, features.FeatureInput{})
		s.NoError(err, "Second Wind should be available after short rest")

		s.T().Log("✓ Second Wind correctly resets on short rest")
	})
}

func (s *FighterEncounterSuite) TestSecondWind_ScalesWithLevel() {
	s.Run("Second Wind healing scales with fighter level", func() {
		s.T().Log("╔══════════════════════════════════════════════════════════════════╗")
		s.T().Log("║  FIGHTER SECOND WIND: Level Scaling                              ║")
		s.T().Log("╚══════════════════════════════════════════════════════════════════╝")

		// The level is asked of the fighter when the description is built: the
		// same fighter advanced to 5 heals 1d10 + 5, with nothing rewritten.
		s.fighter.level = 5
		secondWind := s.createSecondWind(s.fighter.GetID())

		calculation, err := useSecondWindFromItsDescription(
			s.ctx, s.T(), secondWind, s.fighter, &fixedD10Roller{face: 6})
		s.Require().NoError(err)

		s.Require().Len(calculation.Components, 2)
		s.Require().NotNil(calculation.Components[1].Modifier)
		s.Equal(5, *calculation.Components[1].Modifier, "Modifier should be fighter level (5)")
		s.Equal(6+5, calculation.Total, "Total should be 1d10 + 5")

		s.T().Logf("✓ Second Wind at level 5 heals %d", calculation.Total)
	})
}

// =============================================================================
// FIGHTING STYLE: DEFENSE TESTS
// =============================================================================

// =============================================================================
// FIGHTING STYLE: DUELING TESTS
// =============================================================================

// =============================================================================
// FIGHTING STYLE: ARCHERY TESTS
// =============================================================================

// =============================================================================
// FIGHTING STYLE: GREAT WEAPON FIGHTING TESTS
// =============================================================================

// =============================================================================
// FIGHTING STYLE: TWO-WEAPON FIGHTING TESTS
// =============================================================================

// =============================================================================
// FIGHTING STYLE: PROTECTION TESTS
// =============================================================================
