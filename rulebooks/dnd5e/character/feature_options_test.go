// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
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

// stepOfTheWindKeys is Step of the Wind's options, in the order it lists them.
var stepOfTheWindKeys = []string{"dash", "disengage"}

// optionKeys is the rows' option keys, in order.
func optionKeys(rows []AvailableAbility) []string {
	keys := make([]string, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, row.Option)
	}
	return keys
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

// brokenOptions is a test feature whose options cannot be described.
type brokenOptions struct {
	features.Feature
	err error
}

func (b *brokenOptions) Options(_ core.Entity) ([]features.Option, error) {
	return nil, b.err
}

// swapFeature puts replace on the sheet in place of the feature with this id.
func (s *FeatureOptionsSuite) swapFeature(char *Character, id string, replace func(features.Feature) features.Feature) {
	held := char.GetFeature(id)
	s.Require().NotNil(held)
	for i, f := range char.features {
		if f == held {
			char.features[i] = replace(held)
		}
	}
}

func (s *FeatureOptionsSuite) TestAFeatureWhoseOptionsCannotBeDescribedIsOneUnusableRow() {
	char := s.monkAtTwoOnATurn()
	broken := errors.New("the options could not be described")
	s.swapFeature(char, refs.Features.FlurryOfBlows().ID, func(f features.Feature) features.Feature {
		return &brokenOptions{Feature: f, err: broken}
	})

	rows := rowsFor(char.AvailableAbilities(), refs.Features.FlurryOfBlows())

	s.Require().Len(rows, 1, "the feature stays on the sheet, never silently dropped")
	s.False(rows[0].CanUse)
	s.Empty(rows[0].Option)
	s.Equal(broken.Error(), rows[0].Reason)
	s.ErrorIs(rows[0].Err, broken)
}

func (s *FeatureOptionsSuite) TestAFeatureWithOptionsListsARowPerOption() {
	char := s.monkAtTwoOnATurn()
	s.swapFeature(char, refs.Features.FlurryOfBlows().ID, func(f features.Feature) features.Feature {
		return &twoOptions{Feature: f}
	})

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

	s.Require().Equal(stepOfTheWindKeys, optionKeys(rows))
	for _, row := range rows {
		s.False(row.CanUse, "no ki, no %s", row.Name)
		s.Equal("no ki points remaining", row.Reason)
	}
	s.Equal(1, char.actionEconomy.BonusActionsRemaining, "the slot is there; the pool is what is short")
}

func (s *FeatureOptionsSuite) TestAnOptionRowNamesTheSlotWhenTheSlotIsShort() {
	char := s.monkAtTwoOnATurn()
	char.SpendSlots(coreCombat.ActionBonus, 1)

	rows := rowsFor(char.AvailableAbilities(), refs.Features.StepOfTheWind())

	s.Require().Equal(stepOfTheWindKeys, optionKeys(rows))
	for _, row := range rows {
		s.False(row.CanUse)
		s.Equal("no bonus action remaining", row.Reason)
	}
}

func (s *FeatureOptionsSuite) TestStepOfTheWindListsItsDashAndDisengageRows() {
	char := s.monkAtTwoOnATurn()

	rows := rowsFor(char.AvailableAbilities(), refs.Features.StepOfTheWind())

	s.Require().Equal(stepOfTheWindKeys, optionKeys(rows))
	for i, name := range []string{"Step of the Wind: Dash", "Step of the Wind: Disengage"} {
		row := rows[i]
		s.Equal(name, row.Name)
		s.Equal(coreCombat.ActionBonus, row.ActionType)
		s.Equal(EconomySlotBonusAction, row.EconomySlot)
		s.True(row.CanUse, row.Reason)
		s.Equal(2, row.ResourceCurrent)
		s.Equal(2, row.ResourceMax)
	}
}

// Each row's text says its own option and never the other's: the player
// reads what the row does.
func (s *FeatureOptionsSuite) TestEachStepOfTheWindRowSaysItsOwnOption() {
	char := s.monkAtTwoOnATurn()

	rows := rowsFor(char.AvailableAbilities(), refs.Features.StepOfTheWind())

	s.Require().Equal(stepOfTheWindKeys, optionKeys(rows))
	for _, x := range []struct {
		row         AvailableAbility
		says, never string
	}{
		{rows[0], "Dash", "Disengage"},
		{rows[1], "Disengage", "Dash"},
	} {
		s.Contains(x.row.Description, x.says, x.row.Name)
		s.NotContains(x.row.Description, x.never, x.row.Name)
	}
}

// payOption compiles Step of the Wind's option under key on char and pays
// its cost at the gate.
func (s *FeatureOptionsSuite) payOption(char *Character, key string) {
	out, err := char.AbilityOptionDefinition(&AbilityOptionInput{Ref: *refs.Features.StepOfTheWind(), Option: key})
	s.Require().NoError(err)
	s.Require().NoError(combat.Pay(char, out.Definition.Cost))
}

func (s *FeatureOptionsSuite) TestStepOfTheWindDashBanksHerSpeedForOneKiAndABonusAction() {
	char := s.monkAtTwoOnATurn()
	s.Require().Equal(30, char.GetSpeed())
	before := char.actionEconomy.MovementRemaining

	s.payOption(char, "dash")

	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(1, current, "one ki is spent: 2 to 1")
	s.Equal(0, char.actionEconomy.BonusActionsRemaining, "and the bonus action")
	s.Equal(before+30, char.actionEconomy.MovementRemaining, "her speed is banked in movement")
}

// The reviewer's use: after Dash a 60-foot move is affordable; after
// Disengage it is not.
func (s *FeatureOptionsSuite) TestAfterDashASixtyFootMoveIsAffordableAndAfterDisengageItIsNot() {
	sixtyFeet := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityMovement: 60}}

	dashed := s.monkAtTwoOnATurn()
	s.payOption(dashed, "dash")
	s.True(combat.CanPay(dashed, sixtyFeet), "30 feet of speed and 30 banked")

	disengaged := s.monkAtTwoOnATurn()
	s.payOption(disengaged, "disengage")
	s.False(combat.CanPay(disengaged, sixtyFeet), "only her 30 feet of speed")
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

	for _, key := range []string{"Dash", "nope", ""} {
		out, err := char.AbilityOptionDefinition(&AbilityOptionInput{
			Ref: *refs.Features.StepOfTheWind(), Option: key,
		})
		s.Error(err, "option %q is refused, never a fallback to another option", key)
		s.Nil(out)
	}
}

func (s *FeatureOptionsSuite) TestAFeatureWithoutOptionsIsRefusedAnOption() {
	barbarian, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "options-barbarian", events.NewEventBus())
	s.Require().NoError(err)

	out, err := barbarian.AbilityOptionDefinition(&AbilityOptionInput{Ref: *refs.Features.Rage(), Option: "rage"})

	s.Nil(out)
	s.Require().Error(err)
	s.Equal("Rage has no options", err.Error())
	s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
}

func (s *FeatureOptionsSuite) TestAnUnheldFeatureIsRefusedAnOption() {
	barbarian, err := newBarbarianDraft(s.T()).ToCharacter(s.ctx, "options-barbarian", events.NewEventBus())
	s.Require().NoError(err)

	out, err := barbarian.AbilityOptionDefinition(&AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "disengage",
	})

	s.Nil(out)
	s.Require().Error(err)
	s.Equal("no feature dnd5e:features:step_of_the_wind on this character", err.Error())
	s.Equal(rpgerr.CodeNotFound, rpgerr.GetCode(err))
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
	char.dirty = false

	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.Features.StepOfTheWind()})

	s.Require().NoError(err)
	s.False(out.Success)
	s.Equal(features.ErrUsedFromItsDescription.Error(), out.Error)
	current, _, _ := char.ResourceStatus(resources.Ki)
	s.Equal(2, current, "no ki is spent")
	s.Equal(1, char.actionEconomy.BonusActionsRemaining, "and the turn is not touched")
	s.False(char.IsDirty(), "refused before the turn is touched: a clean sheet stays clean")
}

func (s *FeatureOptionsSuite) TestStepOfTheWindSurvivesSaveAndLoadWithItsOption() {
	char := s.monkAtTwoOnATurn()
	spent, err := char.AbilityOptionDefinition(&AbilityOptionInput{
		Ref: *refs.Features.StepOfTheWind(), Option: "disengage",
	})
	s.Require().NoError(err)
	s.Require().NoError(combat.Pay(char, spent.Definition.Cost), "one ki spent before the save")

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

	// The reloaded sheet's one ki pool: 1 left, read by the row, paid by the
	// gate, and then short in the row's words.
	_, err = loaded.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 2, Speed: 30})
	s.Require().NoError(err)
	rows := rowsFor(loaded.AvailableAbilities(), refs.Features.StepOfTheWind())
	s.Require().Equal(stepOfTheWindKeys, optionKeys(rows))
	for _, row := range rows {
		s.True(row.CanUse, row.Reason)
		s.Equal(1, row.ResourceCurrent, "the ki spent before the save stays spent")
	}
	s.Require().NoError(combat.Pay(loaded, out.Definition.Cost))
	current, _, _ := loaded.ResourceStatus(resources.Ki)
	s.Equal(0, current)
	loaded.GrantSlots(coreCombat.ActionBonus, 1)
	rows = rowsFor(loaded.AvailableAbilities(), refs.Features.StepOfTheWind())
	s.Require().Equal(stepOfTheWindKeys, optionKeys(rows))
	for _, row := range rows {
		s.False(row.CanUse)
		s.Equal("no ki points remaining", row.Reason)
		s.Equal(0, row.ResourceCurrent)
	}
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

// --- Cunning Action (rpg-project#1987) ---

// rogueAtTwoOnATurn is a rogue advanced to level 2 the way a player does,
// on her first turn of a fight at speed 30.
func (s *FeatureOptionsSuite) rogueAtTwoOnATurn() *Character {
	char, err := newRogueDraft(s.T()).ToCharacter(s.ctx, "options-rogue", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(2)
	_, err = char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	return char
}

// payCunningAction compiles Cunning Action's option under key and pays it.
func (s *FeatureOptionsSuite) payCunningAction(char *Character, key string) {
	out, err := char.AbilityOptionDefinition(&AbilityOptionInput{Ref: *refs.Features.CunningAction(), Option: key})
	s.Require().NoError(err)
	s.Require().NoError(combat.Pay(char, out.Definition.Cost))
}

func (s *FeatureOptionsSuite) TestCunningActionDashBanksHerSpeedForABonusAction() {
	char := s.rogueAtTwoOnATurn()
	s.Require().Equal(30, char.GetSpeed())
	before := char.actionEconomy.MovementRemaining
	resourcesBefore := mustToData(s.T(), char).Resources

	s.payCunningAction(char, "dash")

	s.Equal(0, char.actionEconomy.BonusActionsRemaining, "the bonus slot is spent")
	s.Equal(1, char.actionEconomy.ActionsRemaining, "and the action is left for Attack")
	s.Equal(before+30, char.actionEconomy.MovementRemaining, "her speed is banked in movement")
	s.Equal(resourcesBefore, mustToData(s.T(), char).Resources, "no resource changes")
}

func (s *FeatureOptionsSuite) TestCunningActionCanBeUsedOncePerTurnBecauseTheBonusSlotIs() {
	char := s.rogueAtTwoOnATurn()

	s.payCunningAction(char, "dash")

	rows := rowsFor(char.AvailableAbilities(), refs.Features.CunningAction())
	s.Require().Equal([]string{"dash", "disengage", "hide"}, optionKeys(rows))
	for _, row := range rows {
		s.False(row.CanUse, row.Name)
		s.Equal("no bonus action remaining", row.Reason, "the bonus slot's reason, not a feature's")
	}
}

// The three rows as a player reads them: each names its own option.
func (s *FeatureOptionsSuite) TestCunningActionListsItsDashDisengageAndHideRows() {
	char := s.rogueAtTwoOnATurn()

	rows := rowsFor(char.AvailableAbilities(), refs.Features.CunningAction())

	s.Require().Equal([]string{"dash", "disengage", "hide"}, optionKeys(rows))
	for i, want := range []struct{ name, says, never string }{
		{"Cunning Action: Dash", "Dash", "Disengage"},
		{"Cunning Action: Disengage", "Disengage", "Dash"},
		{"Cunning Action: Hide", "Hide", "Dash"},
	} {
		row := rows[i]
		s.Equal(want.name, row.Name)
		s.Equal(coreCombat.ActionBonus, row.ActionType)
		s.True(row.CanUse, row.Reason)
		s.Contains(row.Description, want.says)
		s.NotContains(row.Description, want.never)
	}
}

// Door: Character.AbilityOptionDefinition, on a rogue taken to level 2 the
// way a player does. Her Hide is a bonus action that gives hidden only
// through Hide's check, the Hide action's own (rpg-project#2027).
func (s *FeatureOptionsSuite) TestCunningActionHideIsHidesCheckForABonusAction() {
	char := s.rogueAtTwoOnATurn()

	out, err := char.AbilityOptionDefinition(&AbilityOptionInput{Ref: *refs.Features.CunningAction(), Option: "hide"})
	s.Require().NoError(err)

	s.Equal("Cunning Action: Hide", out.Definition.Name)
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, out.Definition.Cost.Slots)
	s.Require().NotNil(out.Definition.Effect)
	s.Equal(combatabilities.HideGiving(), *out.Definition.Effect)
	s.Require().NoError(combat.Pay(char, out.Definition.Cost))
	s.Equal(0, char.actionEconomy.BonusActionsRemaining, "the bonus slot is spent")
	s.Equal(1, char.actionEconomy.ActionsRemaining, "the action is left")
}

func (s *FeatureOptionsSuite) TestCunningActionSurvivesSaveAndLoad() {
	char := s.rogueAtTwoOnATurn()
	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))

	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	s.NotNil(loaded.GetFeature(refs.Features.CunningAction().ID))
	out, err := loaded.AbilityOptionDefinition(&AbilityOptionInput{Ref: *refs.Features.CunningAction(), Option: "dash"})
	s.Require().NoError(err)
	s.Equal("Cunning Action: Dash", out.Definition.Name)
}
