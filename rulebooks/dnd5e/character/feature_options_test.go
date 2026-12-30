// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// FeatureOptionsSuite is about a feature that describes several options: the
// sheet lists a row per option and compiles the one named, and a feature with
// one description is listed exactly as before.
type FeatureOptionsSuite struct {
	suite.Suite
	ctx context.Context
}

func TestFeatureOptionsSuite(t *testing.T) {
	suite.Run(t, new(FeatureOptionsSuite))
}

func (s *FeatureOptionsSuite) SetupTest() {
	s.ctx = context.Background()
}

// monkAtTwoOnATurn is a level-1 monk taken to monk level 2 the way a player
// does, on her first turn.
func (s *FeatureOptionsSuite) monkAtTwoOnATurn() *Character {
	char, err := newMonkDraft(s.T()).ToCharacter(s.ctx, "options-monk", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	return char
}

// rowsFor returns the sheet's rows with this ref, in order.
func rowsFor(abilities []AvailableAbility, ref *core.Ref) []AvailableAbility {
	var rows []AvailableAbility
	for _, ability := range abilities {
		if ability.Ref != nil && *ability.Ref == *ref {
			rows = append(rows, ability)
		}
	}
	return rows
}

// twoOptions is a test feature that describes two options: a bonus-action one
// that costs a ki point and a reaction one that costs nothing more. It borrows
// the rest of a feature from the one it wraps.
type twoOptions struct {
	features.Feature
}

func (t *twoOptions) Options(_ core.Entity) ([]features.Option, error) {
	ref := *t.Ref()
	return []features.Option{
		{Key: "first", Name: "Test: First", Definition: &actions.Definition{
			Ref: ref, Name: "Test: First",
			Cost: &combat.SpendProfile{
				Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
				Pools: map[coreResources.ResourceKey]int{resources.Ki: 1},
			},
			Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: "dodging"}},
		}},
		{Key: "second", Name: "Test: Second", Definition: &actions.Definition{
			Ref: ref, Name: "Test: Second",
			Cost: &combat.SpendProfile{
				Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1},
			},
			Effect: &actions.EffectProfile{To: actions.EffectSelf, Status: &actions.StatusGiving{ID: "disengaging"}},
		}},
	}, nil
}

func (s *FeatureOptionsSuite) TestAFeatureWithOptionsListsARowPerOption() {
	char := s.monkAtTwoOnATurn()
	flurry := char.GetFeature(refs.Features.FlurryOfBlows().ID)
	s.Require().NotNil(flurry)
	for i, f := range char.features {
		if f == flurry {
			char.features[i] = &twoOptions{Feature: flurry}
		}
	}

	rows := rowsFor(char.AvailableAbilities(), refs.Features.FlurryOfBlows())

	s.Require().Len(rows, 2, "one row per option, under the one feature ref")
	s.Equal("first", rows[0].Option)
	s.Equal("Test: First", rows[0].Name)
	s.Equal(coreCombat.ActionBonus, rows[0].ActionType)
	s.Equal(EconomySlotBonusAction, rows[0].EconomySlot)
	s.True(rows[0].CanUse, rows[0].Reason)
	s.Equal("second", rows[1].Option)
	s.Equal("Test: Second", rows[1].Name)
	s.Equal(coreCombat.ActionReaction, rows[1].ActionType)
	s.Equal(EconomySlotReaction, rows[1].EconomySlot)
	s.True(rows[1].CanUse, rows[1].Reason)
}

func (s *FeatureOptionsSuite) TestAnOptionRowCannotBeUsedWhenItsPoolIsEmpty() {
	char := s.monkAtTwoOnATurn()
	s.Require().NoError(char.UseResource(resources.Ki, 2))

	rows := rowsFor(char.AvailableAbilities(), refs.Features.StepOfTheWind())

	s.Require().Len(rows, 1, "Step of the Wind has one option today")
	s.Equal("disengage", rows[0].Option)
	s.Equal("Step of the Wind: Disengage", rows[0].Name)
	s.False(rows[0].CanUse, "no ki, no Step of the Wind")
	s.Equal("no ki points remaining", rows[0].Reason)
	s.Equal(1, char.actionEconomy.BonusActionsRemaining, "the slot is there; the pool is what is short")
}

func (s *FeatureOptionsSuite) TestAnOptionRowNamesTheSlotWhenTheSlotIsShort() {
	char := s.monkAtTwoOnATurn()
	char.SpendSlots(coreCombat.ActionBonus, 1)

	rows := rowsFor(char.AvailableAbilities(), refs.Features.StepOfTheWind())

	s.Require().Len(rows, 1)
	s.False(rows[0].CanUse)
	s.Equal("no bonus action remaining", rows[0].Reason)
}

func (s *FeatureOptionsSuite) TestStepOfTheWindListsItsDisengageRow() {
	char := s.monkAtTwoOnATurn()

	rows := rowsFor(char.AvailableAbilities(), refs.Features.StepOfTheWind())

	s.Require().Len(rows, 1)
	row := rows[0]
	s.Equal("disengage", row.Option)
	s.Equal("Step of the Wind: Disengage", row.Name)
	s.Equal(coreCombat.ActionBonus, row.ActionType)
	s.Equal(EconomySlotBonusAction, row.EconomySlot)
	s.True(row.CanUse, row.Reason)
	s.Equal(2, row.ResourceCurrent)
	s.Equal(2, row.ResourceMax)
}

func (s *FeatureOptionsSuite) TestTheDisengageOptionIsPaidAtTheGate() {
	char := s.monkAtTwoOnATurn()

	out, err := char.AbilityOptionDefinition(&AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "disengage",
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Definition)
	status, onUser := out.Definition.StatusOnUser()
	s.True(onUser)
	s.Equal("disengaging", status)

	s.Require().NoError(combat.Pay(char, out.Definition.Cost))
	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(1, current, "one ki is spent: 2 to 1")
	s.Equal(0, char.actionEconomy.BonusActionsRemaining, "and the bonus action")
}

func (s *FeatureOptionsSuite) TestAnUnknownOptionIsRefused() {
	char := s.monkAtTwoOnATurn()

	for _, key := range []string{"dash", "nope", ""} {
		out, err := char.AbilityOptionDefinition(&AbilityOptionInput{
			Ref: *refs.Features.StepOfTheWind(), Option: key,
		})
		s.Error(err, "option %q is refused, never a fallback to disengage", key)
		s.Nil(out)
	}
}

func (s *FeatureOptionsSuite) TestAFeatureWithOptionsHasNoSingleDescription() {
	char := s.monkAtTwoOnATurn()

	definition, ok, err := char.AbilityDefinition(*refs.Features.StepOfTheWind())

	s.Require().NoError(err)
	s.False(ok, "a caller that names no option cannot run one by accident")
	s.Nil(definition)
}

func (s *FeatureOptionsSuite) TestTheSheetDoesNotActivateAFeatureWithOptions() {
	char := s.monkAtTwoOnATurn()

	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.StepOfTheWind()})

	s.Require().NoError(err)
	s.False(out.Success)
	s.Equal(features.ErrUsedFromItsDescription.Error(), out.Error)
	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(2, current, "no ki is spent")
	s.Equal(1, char.actionEconomy.BonusActionsRemaining, "and the turn is not touched")
}

func (s *FeatureOptionsSuite) TestStepOfTheWindSurvivesSaveAndLoadWithItsOption() {
	char := s.monkAtTwoOnATurn()
	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	out, err := loaded.AbilityOptionDefinition(&AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "disengage",
	})
	s.Require().NoError(err)
	s.Equal("Step of the Wind: Disengage", out.Definition.Name)
}

// TestFeaturesWithOneDescriptionAreUnchanged pins the rows of the features
// that carry one description, as main listed them before options existed.
func (s *FeatureOptionsSuite) TestFeaturesWithOneDescriptionAreUnchanged() {
	fighter := newLevelTwoFighter(s.ctx, s.T(), "unchanged-fighter", events.NewEventBus())
	barbarian, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "unchanged-barbarian", events.NewEventBus())
	s.Require().NoError(err)
	for _, char := range []*Character{fighter, barbarian} {
		_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
		s.Require().NoError(err)
	}

	want := []struct {
		char *Character
		row  AvailableAbility
	}{
		{fighter, AvailableAbility{
			Ref: refs.Features.SecondWind(), Name: "Second Wind",
			Description: "Spend a use to regain 1d10 hit points plus your fighter level.",
			ActionType:  coreCombat.ActionBonus, EconomySlot: EconomySlotBonusAction, TargetKind: TargetKindSelf,
			CanUse: true, ResourceCurrent: 1, ResourceMax: 1,
		}},
		{fighter, AvailableAbility{
			Ref: refs.Features.ActionSurge(), Name: "Action Surge",
			Description: "Spend a use to take one additional action this turn.",
			ActionType:  coreCombat.ActionFree, EconomySlot: EconomySlotFree,
			CanUse: true, ResourceCurrent: 1, ResourceMax: 1,
		}},
		{barbarian, AvailableAbility{
			Ref: refs.Features.Rage(), Name: "Rage",
			Description: "Spend a rage charge to enter a rage. While raging you add bonus damage to Strength melee weapon attacks, " +
				"have advantage on Strength checks and saving throws, and resist bludgeoning, piercing and slashing damage.",
			ActionType: coreCombat.ActionBonus, EconomySlot: EconomySlotBonusAction, TargetKind: TargetKindSelf,
			CanUse: true, ResourceCurrent: 2, ResourceMax: 2,
		}},
	}
	for _, tc := range want {
		rows := rowsFor(tc.char.AvailableAbilities(), tc.row.Ref)
		s.Require().Len(rows, 1, "%s keeps one row", tc.row.Name)
		s.Equal(tc.row, rows[0], "%s's row is today's row", tc.row.Name)

		definition, ok, err := tc.char.AbilityDefinition(*tc.row.Ref)
		s.Require().NoError(err)
		s.True(ok, "%s still answers with its one description", tc.row.Name)
		s.Require().NotNil(definition)
	}

	// Short a bonus action: the reason is the same words as before.
	barbarian.SpendSlots(coreCombat.ActionBonus, 1)
	rows := rowsFor(barbarian.AvailableAbilities(), refs.Features.Rage())
	s.Require().Len(rows, 1)
	s.False(rows[0].CanUse)
	s.Equal("no bonus action remaining", rows[0].Reason)
}
