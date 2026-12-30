package character

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// LongRestTestSuite tests the Character.LongRest() functionality
type LongRestTestSuite struct {
	suite.Suite
	ctx       context.Context
	bus       events.EventBus
	character *Character
}

func (s *LongRestTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.createFreshCharacter()
}

func (s *LongRestTestSuite) SetupSubTest() {
	// Reset to fresh state for each subtest
	s.bus = events.NewEventBus()
	s.createFreshCharacter()
}

func (s *LongRestTestSuite) createFreshCharacter() {
	// Create a level 4 Barbarian with 14 CON
	s.character = &Character{
		id:           "test-barbarian",
		classID:      classes.Barbarian,
		levels:       syntheticLevels(classes.Barbarian, 4),
		hitDice:      12, // d12
		hitPoints:    20, // Half HP (40 max)
		maxHitPoints: 40,
		abilityScores: shared.AbilityScores{
			abilities.CON: 14, // +2 modifier
		},
		bus:       s.bus,
		resources: pools.Pool{},
	}

	// Subscribe to events
	err := s.character.subscribeToEvents(s.ctx)
	s.Require().NoError(err)
}

func (s *LongRestTestSuite) TestLongRest() {
	s.Run("restores HP to maximum", func() {
		// Arrange: Character is at half HP
		s.character.hitPoints = 20
		s.character.maxHitPoints = 40

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Require().NoError(err)
		s.Equal(40, s.character.GetHitPoints(), "HP should be restored to maximum")
	})

	s.Run("clears death save state", func() {
		// Arrange: Character has death save failures
		s.character.deathSaveState = &saves.DeathSaveState{
			Successes: 1,
			Failures:  2,
		}

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Require().NoError(err)
		state := s.character.GetDeathSaveState()
		s.Equal(0, state.Successes, "successes should be cleared")
		s.Equal(0, state.Failures, "failures should be cleared")
	})

	s.Run("refills a long-rest pool it tells of the rest", func() {
		// Arrange: a rage pool with 0 uses remaining and a long rest line
		givePool(s.character, "rage", pools.Resource{Max: 3, Have: 0, Refills: fillsOnLongRest()})

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Require().NoError(err)
		s.Equal(3, heldPool(s.character, "rage").Have, "the pool fills by its line when the long rest is raised")
	})

	s.Run("recovers hit dice (half level, minimum 1)", func() {
		// Arrange: the hit dice pool from its row, every die spent. Its line
		// fills half the character level.
		hitDiceResource := hitDicePool(s.T(), 4) // Level 4 character
		hitDiceResource.Have = 0
		givePool(s.character, resources.HitDice, hitDiceResource)

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Require().NoError(err)
		// Should recover 2 hit dice (half of 4)
		s.Equal(2, heldPool(s.character, resources.HitDice).Have, "hit dice should recover half (2 of 4)")
	})

	s.Run("returns error when bus is nil", func() {
		// Arrange: Character with no bus
		s.character.bus = nil

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Error(err)
		s.Contains(err.Error(), "no event bus")
	})

	s.Run("works when character is already at full HP", func() {
		// Arrange: Character already at full HP
		s.character.hitPoints = 40
		s.character.maxHitPoints = 40

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Require().NoError(err)
		s.Equal(40, s.character.GetHitPoints(), "HP should remain at maximum")
	})

	s.Run("works when death save state is nil", func() {
		// Arrange: No death save state
		s.character.deathSaveState = nil

		// Act
		_, err := s.character.LongRest(s.ctx)

		// Assert
		s.Require().NoError(err)
		// Should not panic, state should be cleared (or nil is fine)
	})
}

func TestLongRestSuite(t *testing.T) {
	suite.Run(t, new(LongRestTestSuite))
}

// TestLongRestRestoresTheLevelOneSpellSlotResource catches spell slots being
// special-cased outside the canonical recoverable-resource path.
func TestLongRestRestoresTheLevelOneSpellSlotResource(t *testing.T) {
	ctx := context.Background()
	data := longRestEconomyTestData(nil)
	// A level 1 bard: its progression table gives two 1st-level slots and
	// their long rest line, so the saved slot pool is the rulebook's.
	data.ClassID = classes.Bard
	data.Levels = syntheticLevels(classes.Bard, 1)
	data.Level = 1
	data.Resources = map[coreResources.ResourceKey]RecoverableResourceData{
		resources.SpellSlotLevel1: {
			Current: 1, Maximum: 2,
		},
	}
	char, err := Load(ctx, data)
	require.NoError(t, err)
	bus := events.NewEventBus()
	require.NoError(t, Attach(ctx, char, bus))

	require.NoError(t, restErr(char.LongRest(ctx)))
	require.Equal(t, 2, heldPool(char, resources.SpellSlotLevel1).Have)
	require.Equal(t, 2, mustToData(t, char).Resources[resources.SpellSlotLevel1].Current)
}

func TestLongRestClearsPersistedActionEconomy(t *testing.T) {
	ctx := context.Background()
	data := longRestEconomyTestData(&ActionEconomyData{
		TurnNumber:            1,
		ActionsRemaining:      0,
		BonusActionsRemaining: 0,
		ReactionsRemaining:    0,
		MovementRemaining:     0,
		Granted: map[GrantedActionKey]int{
			GrantedAttacks:       0,
			GrantedFlurryStrikes: 0,
		},
	})

	char, err := Load(ctx, data)
	require.NoError(t, err)
	bus := events.NewEventBus()
	require.NoError(t, Attach(ctx, char, bus))

	require.NoError(t, restErr(char.LongRest(ctx)))
	got := mustToData(t, char)
	require.Nil(t, got.ActionEconomy, "a completed long rest must not persist a prior combat turn")
	require.False(t, char.InCombat())
	require.True(t, char.IsDirty(), "clearing persisted combat state must be saved")

	_, err = char.StartTurn(ctx, &StartTurnInput{TurnNumber: 1, Speed: 35})
	require.NoError(t, err)
	fresh := mustToData(t, char).ActionEconomy
	require.NotNil(t, fresh)
	require.Equal(t, 1, fresh.TurnNumber)
	require.Equal(t, 1, fresh.ActionsRemaining)
	require.Equal(t, 1, fresh.BonusActionsRemaining)
	require.Equal(t, 1, fresh.ReactionsRemaining)
	require.Equal(t, 35, fresh.MovementRemaining)
	require.Equal(t, 1, fresh.Granted[GrantedObjectInteractions], "a fresh turn holds its object interaction")
	require.NotContains(t, fresh.Granted, GrantedAttacks, "nothing banked in the old turn survives")
	require.NotContains(t, fresh.Granted, GrantedFlurryStrikes, "nothing banked in the old turn survives")
}

func TestLongRestRetainsCombatEconomyWhenRestEventPublicationFails(t *testing.T) {
	ctx := context.Background()
	char, err := Load(ctx, longRestEconomyTestData(&ActionEconomyData{
		TurnNumber:            1,
		ActionsRemaining:      0,
		BonusActionsRemaining: 0,
		ReactionsRemaining:    0,
		MovementRemaining:     0,
		Granted: map[GrantedActionKey]int{
			GrantedAttacks:       0,
			GrantedFlurryStrikes: 0,
		},
	}))
	require.NoError(t, err)

	bus := events.NewEventBus()
	publicationFailure := errors.New("rest publication refused")
	_, err = dnd5eEvents.RestTopic.On(bus).Subscribe(ctx,
		func(_ context.Context, _ dnd5eEvents.RestEvent) error {
			return publicationFailure
		})
	require.NoError(t, err)

	// Install the failing observer before Attach so the real bus returns its
	// error before any character-owned rest observer can react.
	require.NoError(t, Attach(ctx, char, bus))
	before := mustToData(t, char).ActionEconomy
	require.NotNil(t, before)

	_, err = char.LongRest(ctx)
	require.EqualError(t, err, "failed to publish rest event: rest publication refused")
	require.ErrorIs(t, err, publicationFailure)
	require.True(t, char.InCombat(), "a failed rest publication must not exit combat")

	after := mustToData(t, char).ActionEconomy
	require.NotNil(t, after)
	require.Equal(t, before, after, "ExitCombat must run only after successful rest publication")
}

func TestLongRestKeepsAbsentActionEconomyAbsent(t *testing.T) {
	ctx := context.Background()
	char, err := Load(ctx, longRestEconomyTestData(nil))
	require.NoError(t, err)
	bus := events.NewEventBus()
	require.NoError(t, Attach(ctx, char, bus))

	require.NoError(t, restErr(char.LongRest(ctx)))
	require.NoError(t, restErr(char.LongRest(ctx)))
	require.Nil(t, mustToData(t, char).ActionEconomy)
	require.False(t, char.InCombat())
}

func TestShortRestRetainsPersistedActionEconomy(t *testing.T) {
	ctx := context.Background()
	char, err := Load(ctx, longRestEconomyTestData(&ActionEconomyData{
		TurnNumber:            1,
		ActionsRemaining:      0,
		BonusActionsRemaining: 0,
		ReactionsRemaining:    0,
		MovementRemaining:     0,
		Granted: map[GrantedActionKey]int{
			GrantedAttacks:       0,
			GrantedFlurryStrikes: 0,
		},
	}))
	require.NoError(t, err)
	bus := events.NewEventBus()
	require.NoError(t, Attach(ctx, char, bus))

	_, err = char.ShortRest(ctx, &ShortRestInput{})
	require.NoError(t, err)
	got := mustToData(t, char).ActionEconomy
	require.NotNil(t, got, "a short rest must not leave combat")
	require.True(t, char.InCombat())
	require.Equal(t, 1, got.TurnNumber)
	require.Equal(t, 0, got.ActionsRemaining)
	require.Equal(t, 0, got.BonusActionsRemaining)
	require.Equal(t, 0, got.ReactionsRemaining)
	require.Equal(t, 0, got.MovementRemaining)
	require.Equal(t, map[GrantedActionKey]int{
		GrantedAttacks:       0,
		GrantedFlurryStrikes: 0,
	}, got.Granted)
}

func longRestEconomyTestData(actionEconomy *ActionEconomyData) *Data {
	return &Data{Levels: syntheticLevels(classes.Fighter, 4),
		ID:               "rest-economy-fighter",
		PlayerID:         "rest-economy-player",
		Name:             "Rest Economy Fighter",
		Level:            4,
		ProficiencyBonus: 2,
		RaceID:           races.Human,
		ClassID:          classes.Fighter,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16,
			abilities.DEX: 14,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
		HitPoints:     20,
		MaxHitPoints:  36,
		ActionEconomy: actionEconomy,
	}
}

func TestLongRestPersistsCompleteRecoveryOnAttachedSheet(t *testing.T) {
	ctx := context.Background()
	secondWind, err := json.Marshal(features.SecondWindData{
		Ref:         refs.Features.SecondWind(),
		ID:          "second-wind-rest",
		Name:        "Second Wind",
		CharacterID: "rest-fighter",
	})
	require.NoError(t, err)

	shortRestPool := coreResources.ResourceKey("test-short-rest-pool")
	data := &Data{Levels: syntheticLevels(classes.Fighter, 4),
		ID:               "rest-fighter",
		PlayerID:         "rest-player",
		Name:             "Rest Fighter",
		Level:            4,
		ProficiencyBonus: 2,
		RaceID:           races.Human,
		ClassID:          classes.Fighter,
		AbilityScores: shared.AbilityScores{
			abilities.STR: 16,
			abilities.DEX: 14,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 12,
			abilities.CHA: 8,
		},
		HitPoints:      11,
		MaxHitPoints:   36,
		DeathSaveState: &saves.DeathSaveState{Successes: 1, Failures: 2},
		Resources: map[coreResources.ResourceKey]RecoverableResourceData{
			shortRestPool:        {Current: 0, Maximum: 2},
			resources.HitDice:    {Current: 0, Maximum: 4},
			resources.SecondWind: {Current: 0, Maximum: 1},
		},
		Features: []json.RawMessage{secondWind},
	}

	char, err := Load(ctx, data)
	require.NoError(t, err)
	// No row gives this pool and the save carries nothing that fills it, so
	// it is given its lines here, at its saved count: a short rest and a long
	// rest each fill it, written out.
	givePool(char, shortRestPool, pools.Resource{Max: 2, Have: 0, Refills: fillsOnBothRests()})
	bus := events.NewEventBus()
	require.NoError(t, Attach(ctx, char, bus))

	require.NoError(t, restErr(char.LongRest(ctx)))
	got := mustToData(t, char)
	require.Equal(t, 36, got.HitPoints)
	require.Equal(t, 36, got.MaxHitPoints)
	if got.DeathSaveState != nil {
		require.Zero(t, got.DeathSaveState.Successes)
		require.Zero(t, got.DeathSaveState.Failures)
	}
	require.Equal(t, 2, got.Resources[shortRestPool].Current)
	require.Equal(t, 2, got.Resources[resources.HitDice].Current,
		"a level-four character recovers half its hit dice, not all four")

	require.Equal(t, 1, got.Resources[resources.SecondWind].Current, "the shared Second Wind pool refills")
	require.Equal(t, 1, got.Resources[resources.SecondWind].Maximum)

}

// restErr drops a long rest's report, for tests that only ask whether it
// succeeded.
func restErr(_ *LongRestOutput, err error) error { return err }
