package character

import (
	"context"
	"encoding/json"
	"testing"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// CharacterResourceTestSuite tests resource storage functionality
type CharacterResourceTestSuite struct {
	suite.Suite
	character *Character
	bus       events.EventBus
	ctx       context.Context
}

func (s *CharacterResourceTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.character = &Character{
		id:        "test-char",
		resources: pools.Pool{},
	}
}

func (s *CharacterResourceTestSuite) TestResourceStatusReadsAHeldPool() {
	givePool(s.character, "rage", pools.Resource{Max: 2, Have: 1})

	have, maximum, ok := s.character.ResourceStatus("rage")
	s.Require().True(ok)
	s.Equal(1, have)
	s.Equal(2, maximum)
}

func (s *CharacterResourceTestSuite) TestResourceStatusTellsAMissingPoolFromAnEmptyOne() {
	givePool(s.character, "ki", pools.Resource{Max: 3, Have: 0})

	_, _, ok := s.character.ResourceStatus("nonexistent")
	s.False(ok, "a key the sheet does not hold")
	have, maximum, ok := s.character.ResourceStatus("ki")
	s.True(ok, "an empty pool is still held")
	s.Equal(0, have)
	s.Equal(3, maximum)

	_, _, ok = (&Character{id: "test-char"}).ResourceStatus("anything")
	s.False(ok, "a sheet with no pools holds none")
}

func (s *CharacterResourceTestSuite) TestUseResourceDrainsExactlyOrNothing() {
	givePool(s.character, "ki", pools.Resource{Max: 5, Have: 3})

	s.Require().NoError(s.character.UseResource("ki", 2))
	s.Equal(1, heldPool(s.character, "ki").Have)
	s.True(s.character.IsDirty(), "a spend marks the sheet")

	err := s.character.UseResource("ki", 2)
	s.Require().Error(err)
	s.Contains(err.Error(), "insufficient ki: have 1, need 2")
	s.Equal(1, heldPool(s.character, "ki").Have, "a refused spend takes nothing")

	s.Error(s.character.UseResource("ki", -1), "a negative spend is refused")
	s.Equal(1, heldPool(s.character, "ki").Have)

	err = s.character.UseResource("nonexistent", 1)
	s.Require().Error(err)
	s.Equal(rpgerr.CodeNotFound, rpgerr.GetCode(err))
}

func (s *CharacterResourceTestSuite) TestGetResourceDataReturnsCorrectValues() {
	givePool(s.character, "rage", pools.Resource{Max: 2, Have: 2, Refills: fillsOnLongRest()})
	givePool(s.character, "ki", pools.Resource{Max: 5, Have: 3, Refills: fillsOnBothRests()})

	data := s.character.GetResourceData()
	s.Require().NotNil(data)
	s.Equal(map[coreResources.ResourceKey]RecoverableResourceData{
		"rage": {Current: 2, Maximum: 2},
		"ki":   {Current: 3, Maximum: 5},
	}, data, "a count and a size; what fills a pool is not saved")
}

func (s *CharacterResourceTestSuite) TestGetResourceDataReturnsNilWhenResourcesNil() {
	char := &Character{
		id:        "test-char",
		resources: nil,
	}
	data := char.GetResourceData()
	s.Assert().Nil(data)
}

// LoadResourceData puts pools back at their saved counts with no refill
// line: what fills a pool comes from the rulebook, never from the save, so
// a pool put back this way fills on no rest and hears no raw event.
func (s *CharacterResourceTestSuite) TestLoadResourceDataPoolsFillOnNoRest() {
	data := map[coreResources.ResourceKey]RecoverableResourceData{
		"rage": {Current: 1, Maximum: 2},
		"ki":   {Current: 3, Maximum: 5},
	}

	s.character.LoadResourceData(s.ctx, s.bus, data)
	s.Require().Equal(pools.Resource{Max: 2, Have: 1}, heldPool(s.character, "rage"))
	s.Require().Equal(pools.Resource{Max: 5, Have: 3}, heldPool(s.character, "ki"))

	otherBus := events.NewEventBus()
	for _, bus := range []events.EventBus{otherBus, s.bus} {
		err := dnd5eEvents.RestTopic.On(bus).Publish(s.ctx, dnd5eEvents.RestEvent{
			RestType: coreResources.ResetLongRest, CharacterID: s.character.GetID(),
		})
		s.Require().NoError(err)
		s.Require().Equal(1, heldPool(s.character, "rage").Have)
		s.Require().Equal(3, heldPool(s.character, "ki").Have)
	}

	s.character.bus = s.bus
	_, err := s.character.ShortRest(s.ctx, &ShortRestInput{})
	s.Require().NoError(err)
	s.Require().NoError(restErr(s.character.LongRest(s.ctx)))
	s.Equal(1, heldPool(s.character, "rage").Have)
	s.Equal(3, heldPool(s.character, "ki").Have)
}

func (s *CharacterResourceTestSuite) TestLoadResourceDataWithFullResources() {
	data := map[coreResources.ResourceKey]RecoverableResourceData{
		"rage": {Current: 2, Maximum: 2},
	}

	s.character.LoadResourceData(s.ctx, s.bus, data)

	rage := heldPool(s.character, "rage")
	s.Assert().Equal(2, rage.Have)
	s.Assert().Equal(2, rage.Max)
}

func (s *CharacterResourceTestSuite) TestLoadResourceDataHandlesNilData() {
	s.character.LoadResourceData(s.ctx, s.bus, nil)
	// Should not panic, resources should remain as initialized
	s.Assert().NotNil(s.character.resources)
	s.Assert().Empty(s.character.resources)
}

func (s *CharacterResourceTestSuite) TestLoadResourceDataInitializesMapIfNil() {
	char := &Character{
		id:        "test-char",
		resources: nil,
	}

	data := map[coreResources.ResourceKey]RecoverableResourceData{
		"rage": {Current: 2, Maximum: 2},
	}

	char.LoadResourceData(s.ctx, s.bus, data)

	s.Assert().NotNil(char.resources)
	s.Assert().Contains(char.resources, "rage")
}

func (s *CharacterResourceTestSuite) TestRoundTripSerialization() {
	givePool(s.character, "rage", pools.Resource{Max: 2, Have: 1})
	givePool(s.character, "ki", pools.Resource{Max: 5, Have: 5})

	data := s.character.GetResourceData()

	newChar := &Character{
		id:        "test-char",
		resources: pools.Pool{},
	}
	newChar.LoadResourceData(s.ctx, s.bus, data)

	rage := heldPool(newChar, "rage")
	s.Assert().Equal(1, rage.Have)
	s.Assert().Equal(2, rage.Max)

	ki := heldPool(newChar, "ki")
	s.Assert().Equal(5, ki.Have)
	s.Assert().Equal(5, ki.Max)
}

func TestCharacterResourceSuite(t *testing.T) {
	suite.Run(t, new(CharacterResourceTestSuite))
}

// CharacterSavingThrowTestSuite tests saving throw functionality
type CharacterSavingThrowTestSuite struct {
	suite.Suite
	ctx context.Context
}

func (s *CharacterSavingThrowTestSuite) SetupTest() {
	s.ctx = context.Background()
}

func (s *CharacterSavingThrowTestSuite) createTestCharacter(
	abilityScores map[string]int, proficientSaves []string,
) *Character {
	// Build ability scores
	scores := make(shared.AbilityScores)
	for ability, score := range abilityScores {
		switch ability {
		case "str":
			scores[abilities.STR] = score
		case "dex":
			scores[abilities.DEX] = score
		case "con":
			scores[abilities.CON] = score
		case "int":
			scores[abilities.INT] = score
		case "wis":
			scores[abilities.WIS] = score
		case "cha":
			scores[abilities.CHA] = score
		}
	}

	// Build saving throw proficiencies
	savingThrows := make(map[abilities.Ability]shared.ProficiencyLevel)
	for _, save := range proficientSaves {
		switch save {
		case "str":
			savingThrows[abilities.STR] = shared.Proficient
		case "dex":
			savingThrows[abilities.DEX] = shared.Proficient
		case "con":
			savingThrows[abilities.CON] = shared.Proficient
		case "int":
			savingThrows[abilities.INT] = shared.Proficient
		case "wis":
			savingThrows[abilities.WIS] = shared.Proficient
		case "cha":
			savingThrows[abilities.CHA] = shared.Proficient
		}
	}

	return &Character{
		id:            "test-char",
		classID:       classes.Fighter,
		levels:        syntheticLevels(classes.Fighter, 1),
		abilityScores: scores,
		savingThrows:  savingThrows,
	}
}

func (s *CharacterSavingThrowTestSuite) TestSavingThrowModifierAddsProficiencyWhenProficient() {
	// Create a character with 14 CON (+2 modifier) and proficiency in CON saves
	char := s.createTestCharacter(
		map[string]int{"con": 14},
		[]string{"con"},
	)

	// Make a saving throw - the character calculates modifier automatically
	// We're not mocking the roller, so we just verify the modifier was applied correctly
	// by checking GetSavingThrowModifier
	modifier := char.GetSavingThrowModifier(abilities.CON)
	s.Equal(4, modifier, "should be +2 (ability) + 2 (proficiency) = +4")
}

func (s *CharacterSavingThrowTestSuite) TestSavingThrowModifierIsAbilityOnlyWhenNotProficient() {
	// Create a character with 14 DEX (+2 modifier) but NOT proficient in DEX saves
	char := s.createTestCharacter(
		map[string]int{"dex": 14},
		[]string{}, // No proficiencies
	)

	modifier := char.GetSavingThrowModifier(abilities.DEX)
	s.Equal(2, modifier, "should be +2 (ability only, no proficiency)")
}

func (s *CharacterSavingThrowTestSuite) TestSavingThrowModifierIsNegativeForLowScore() {
	// Create a character with 8 INT (-1 modifier)
	char := s.createTestCharacter(
		map[string]int{"int": 8},
		[]string{},
	)

	modifier := char.GetSavingThrowModifier(abilities.INT)
	s.Equal(-1, modifier, "should be -1 (8 INT = -1 modifier)")
}

func TestCharacterSavingThrowSuite(t *testing.T) {
	suite.Run(t, new(CharacterSavingThrowTestSuite))
}

// Death save operation coverage lives in death_save_test.go, where every roll uses
// a Dying-turn capacity fixture rather than the superseded no-economy contract.

// mockHitDiceRoller allows controlled rolls for hit dice tests
type mockHitDiceRoller struct {
	rolls []int // Sequence of rolls to return
	index int   // Current position in sequence
	calls int
}

func (m *mockHitDiceRoller) Roll(_ context.Context, _ int) (int, error) {
	m.calls++
	if m.index >= len(m.rolls) {
		m.index = 0 // Loop back
	}
	result := m.rolls[m.index]
	m.index++
	return result, nil
}

func (m *mockHitDiceRoller) RollN(_ context.Context, n, _ int) ([]int, error) {
	m.calls++
	result := make([]int, n)
	for i := range result {
		if m.index >= len(m.rolls) {
			m.index = 0
		}
		result[i] = m.rolls[m.index]
		m.index++
	}
	return result, nil
}

// CharacterHitDiceTestSuite tests hit dice spending functionality
type CharacterHitDiceTestSuite struct {
	suite.Suite
	ctx       context.Context
	bus       events.EventBus
	character *Character
}

func (s *CharacterHitDiceTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.createFreshCharacter()
}

func (s *CharacterHitDiceTestSuite) SetupSubTest() {
	// Reset to fresh state for each subtest
	s.bus = events.NewEventBus()
	s.createFreshCharacter()
}

func (s *CharacterHitDiceTestSuite) createFreshCharacter() {
	// Create a level 4 Fighter (d10 hit dice, +2 CON modifier from 14 CON)
	s.character = &Character{
		id:           "test-fighter",
		classID:      classes.Fighter,
		levels:       syntheticLevels(classes.Fighter, 4),
		hitDice:      10, // d10
		hitPoints:    15,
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

// hitDicePool puts four hit dice on the sheet, spent of them used, with no
// refill line, and returns a reader of what is left.
func (s *CharacterHitDiceTestSuite) hitDicePool(spent int) hitDiceLeft {
	givePool(s.character, resources.HitDice, pools.Resource{Max: 4, Have: 4 - spent})
	return hitDiceLeft{s.character}
}

// hitDiceLeft reads the hit dice the sheet has left.
type hitDiceLeft struct{ c *Character }

// Current is the hit dice the sheet has left now.
func (h hitDiceLeft) Current() int { return heldPool(h.c, resources.HitDice).Have }

func (s *CharacterHitDiceTestSuite) TestShortRestHitDice() {
	s.Run("dead character is rejected before rolling or spending", func() {
		pool := s.hitDicePool(0)
		s.character.hitPoints = 0
		s.character.deathSaveState = &saves.DeathSaveState{Failures: 3, Dead: true}
		markSaved(s.character)
		roller := &mockHitDiceRoller{rolls: []int{10, 10}}

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{HitDice: 2, Roller: roller})

		s.Require().Error(err)
		s.Equal(rpgerr.CodeInvalidState, rpgerr.GetCode(err))
		s.Nil(result)
		s.Zero(roller.calls)
		s.Equal(4, pool.Current())
		s.Zero(s.character.GetHitPoints())
		s.Equal(&saves.DeathSaveState{Failures: 3, Dead: true}, s.character.GetDeathSaveState())
		s.False(s.character.IsDirty())
	})

	s.Run("spends hit dice and heals character", func() {
		s.hitDicePool(0)
		roller := &mockHitDiceRoller{rolls: []int{6, 6}}

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{HitDice: 2, Roller: roller})

		s.Require().NoError(err)
		s.Require().NotNil(result)
		s.Equal(2, result.HitDiceSpent)
		s.Equal(16, result.Healed, "2 * (6 + 2) = 16")
		s.Equal(2, result.HitDiceRemaining, "4 - 2 = 2 remaining")
		s.Equal(31, s.character.GetHitPoints(), "15 + 16")
		s.Equal(2, heldPool(s.character, resources.HitDice).Have)
	})

	s.Run("caps healing at max HP", func() {
		s.character.hitPoints = 35
		s.hitDicePool(0)

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
			HitDice: 1, Roller: &mockHitDiceRoller{rolls: []int{10}},
		})

		s.Require().NoError(err)
		s.Equal(12, result.Requested, "10 + 2 requested")
		s.Equal(5, result.Healed, "35 to 40 is what landed")
		s.Equal(40, s.character.GetHitPoints(), "should cap at max HP")
	})

	s.Run("more dice than remain spends nothing and rolls nothing", func() {
		pool := s.hitDicePool(3)
		markSaved(s.character)
		roller := &mockHitDiceRoller{rolls: []int{5}}

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{HitDice: 2, Roller: roller})

		s.Require().Error(err)
		s.Equal(rpgerr.CodeResourceExhausted, rpgerr.GetCode(err))
		s.Nil(result)
		s.Zero(roller.calls)
		s.Equal(1, pool.Current())
		s.Equal(15, s.character.GetHitPoints())
		s.False(s.character.IsDirty())
	})

	s.Run("a negative count is refused", func() {
		s.hitDicePool(0)

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
			HitDice: -1, Roller: &mockHitDiceRoller{rolls: []int{5}},
		})

		s.Require().Error(err)
		s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
		s.Nil(result)
	})

	s.Run("dice with no roller are refused", func() {
		pool := s.hitDicePool(0)

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{HitDice: 1})

		s.Require().Error(err)
		s.Nil(result)
		s.Equal(4, pool.Current())
	})

	s.Run("dice asked of a character with no hit dice pool are refused", func() {
		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
			HitDice: 1, Roller: &mockHitDiceRoller{rolls: []int{5}},
		})

		s.Require().Error(err)
		s.Equal(rpgerr.CodeNotFound, rpgerr.GetCode(err))
		s.Nil(result)
	})

	s.Run("nil input is refused", func() {
		result, err := s.character.ShortRest(s.ctx, nil)

		s.Require().Error(err)
		s.Nil(result)
	})

	// The operation it replaced dereferenced the bus to publish its healing
	// after the die was already spent. A sheet with no bus is refused first.
	s.Run("a sheet with no bus is refused before anything moves", func() {
		pool := s.hitDicePool(0)
		s.character.bus = nil
		roller := &mockHitDiceRoller{rolls: []int{6}}

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{HitDice: 1, Roller: roller})

		s.Require().Error(err)
		s.Nil(result)
		s.Zero(roller.calls)
		s.Equal(4, pool.Current())
	})

	s.Run("handles negative CON modifier correctly", func() {
		s.character.abilityScores[abilities.CON] = 6
		s.hitDicePool(0)

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
			HitDice: 2, Roller: &mockHitDiceRoller{rolls: []int{3, 3}},
		})

		s.Require().NoError(err)
		s.Equal(2, result.Healed, "2 * (3 + -2) = 2")
		s.Equal(17, s.character.GetHitPoints(), "15 + 2 = 17")
	})

	s.Run("each die floors at zero on its own, and the floor is in the trace", func() {
		s.character.abilityScores[abilities.CON] = 6 // -2
		pool := s.hitDicePool(0)

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
			HitDice: 2, Roller: &mockHitDiceRoller{rolls: []int{1, 6}},
		})

		s.Require().NoError(err)
		// Per die: max(1-2, 0) + max(6-2, 0) = 0 + 4. A per-rest floor
		// would heal 3.
		s.Equal(4, result.Requested)
		s.Equal(4, result.Healed)
		s.Equal(4, result.Healing.Total)
		s.Equal(19, s.character.GetHitPoints())
		s.Equal(2, pool.Current(), "the dice are spent whatever they rolled")
		s.Require().NoError(dnd5eEvents.ValidateRollCalculation(result.Healing))

		var floors []int
		for _, component := range result.Healing.Components {
			if component.Source.Ref != nil && component.Source.Ref.Equals(refs.Rules.HitDieFloor()) {
				s.Require().NotNil(component.Modifier)
				floors = append(floors, *component.Modifier)
			}
		}
		s.Equal([]int{1}, floors, "one floor line, for the die that rolled 1, lifting it by 1")
	})

	s.Run("a rest whose every die floors heals nothing and never goes negative", func() {
		s.character.abilityScores[abilities.CON] = 4 // -3
		pool := s.hitDicePool(0)

		result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
			HitDice: 2, Roller: &mockHitDiceRoller{rolls: []int{1, 1}},
		})

		s.Require().NoError(err)
		s.Equal(0, result.Healing.Total)
		s.Equal(0, result.Healed)
		s.Equal(15, s.character.GetHitPoints())
		s.Equal(2, pool.Current())
	})
}

// Every hit die names the resting character as the entity that threw it, and
// the sheet hears the heal as that sourced calculation.
func (s *CharacterHitDiceTestSuite) TestHitDiceKnowWhoseTheyAre() {
	s.hitDicePool(0)

	var got *dnd5eEvents.HealingAppliedEvent
	_, err := dnd5eEvents.HealingAppliedTopic.On(s.bus).Subscribe(
		s.ctx, func(_ context.Context, event dnd5eEvents.HealingAppliedEvent) error {
			got = &event
			return nil
		})
	s.Require().NoError(err)

	result, err := s.character.ShortRest(s.ctx, &ShortRestInput{
		HitDice: 2, Roller: &mockHitDiceRoller{rolls: []int{4, 7}},
	})
	s.Require().NoError(err)

	s.Require().NotNil(result.Healing)
	s.Require().NoError(dnd5eEvents.ValidateRollCalculation(result.Healing))
	var dice []int
	for _, component := range result.Healing.Components {
		if component.Dice == nil {
			continue
		}
		s.Equal("test-fighter", component.Source.SourceID, "every die is the resting character's")
		s.Equal(10, component.Dice.DieSize)
		dice = append(dice, component.Dice.FinalRolls...)
	}
	s.ElementsMatch([]int{4, 7}, dice)
	s.Equal(15, result.Healing.Total, "4 + 7 + 2*2")

	s.Require().NotNil(got, "the sheet publishes the applied heal")
	s.Require().NotNil(got.Calculation, "the heal lands as the sourced roll, not as scalars")
	s.Equal(15, got.Requested)
	s.Equal(15, got.Applied)
	s.Zero(got.Roll)
	s.Zero(got.Modifier)
}

func TestCharacterHitDiceSuite(t *testing.T) {
	suite.Run(t, new(CharacterHitDiceTestSuite))
}

// TestLegacySpellSlotsAreNotReadOrWritten catches the retired JSON shape
// surviving as hidden mutable state at the character persistence boundary.
func TestLegacySpellSlotsAreNotReadOrWritten(t *testing.T) {
	var data Data
	require.NoError(t, json.Unmarshal([]byte(`{"id":"legacy","spell_slots":{"1":{"max":2,"used":1}}}`), &data))

	raw, err := json.Marshal(&data)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "spell_slots")
}

// CharacterLoadFromDataRoundTripSuite verifies that LoadFromData reads the
// legacy class-resource field and current character data that ToData writes.
type CharacterLoadFromDataRoundTripSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

// SetupTest is run before each test function to establish fresh bus + context.
func (s *CharacterLoadFromDataRoundTripSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// TestAppearanceSurvivesRoundTrip verifies that the complete character data
// round-trip carries the provider-neutral appearance state.
func (s *CharacterLoadFromDataRoundTripSuite) TestAppearanceSurvivesRoundTrip() {
	in := s.minimalSpellcasterData()
	expected := customization.CloneAppearance(in.Appearance)

	char, err := LoadFromData(s.ctx, in, s.bus)
	s.Require().NoError(err)
	s.Require().NotNil(char)

	out := mustToData(s.T(), char)
	s.Require().Equal(expected, out.Appearance)
}

// A record written before class_resources was deleted still loads, and the
// module never writes the field again: it was round-tripped and never read.
func (s *CharacterLoadFromDataRoundTripSuite) TestARecordCarryingClassResourcesLoadsAndDropsIt() {
	raw, err := json.Marshal(s.minimalSpellcasterData())
	s.Require().NoError(err)
	var record map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal(raw, &record))
	record["class_resources"] = json.RawMessage(`{"1":{"name":"Rage","max":2,"current":2,"resets":"long_rest"}}`)
	legacy, err := json.Marshal(record)
	s.Require().NoError(err)

	var in Data
	s.Require().NoError(json.Unmarshal(legacy, &in))
	char, err := LoadFromData(s.ctx, &in, s.bus)
	s.Require().NoError(err)

	written, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	s.NotContains(string(written), "class_resources")
}

// minimalSpellcasterData builds the smallest valid Data shape the test needs.
// LoadFromData has minimal required fields beyond ID + bus; this fixture
// covers the constructor's expected fields without bringing in equipment or
// feature complexity.
func (s *CharacterLoadFromDataRoundTripSuite) minimalSpellcasterData() *Data {
	zero := uint32(0)
	return &Data{
		RaceID: "human",
		ID:     "wendy-test",
		Appearance: &customization.Appearance{
			Hair: &customization.HairCustomization{ColorSRGB: &zero},
			Outfit: &customization.OutfitCustomization{
				PrimaryColorSRGB: &zero,
			},
		},
		Name:             "Wendy",
		Level:            1,
		ProficiencyBonus: 2,
		HitPoints:        8,
		MaxHitPoints:     8,
		AbilityScores: shared.AbilityScores{
			abilities.INT: 16,
		},
	}
}

// TestCharacterLoadFromDataRoundTripSuite runs the round-trip regression suite.
func TestCharacterLoadFromDataRoundTripSuite(t *testing.T) {
	suite.Run(t, new(CharacterLoadFromDataRoundTripSuite))
}
