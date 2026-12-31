// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// --- rpg-project#2014: a barbarian takes level 3 as a Berserker ---

// barbarianPath is the level-3 choice naming sub as the barbarian's Primal
// Path.
func barbarianPath(sub classes.Subclass) choices.ChoiceData {
	return choices.ChoiceData{
		Category:          shared.ChoiceSubclass,
		Source:            shared.SourceClass,
		ChoiceID:          choices.ChoiceID(classes.GetData(classes.Barbarian).SubclassChoiceID),
		SubclassSelection: &sub,
	}
}

// berserker is a barbarian created new and advanced to level 3 as a
// Berserker, by the methods a player uses: the draft takes level 1, and
// Advance takes 2 and 3.
func (s *AdvanceTestSuite) berserker() (*Character, *AdvanceOutput) {
	char := s.barbarianAtTwo()
	char.experience = ExperienceThresholdForLevel(3)
	out, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID:        classes.Barbarian,
		HitPointMethod: HitPointMethodAverage,
		Choices:        []choices.ChoiceData{barbarianPath(classes.Berserker)},
	})
	s.Require().NoError(err)
	return char, out
}

// Door: NextLevelRequirements. A barbarian at 2 is asked for a Primal Path,
// and the Berserker is offered: its row gives something.
func (s *AdvanceTestSuite) TestABarbarianAtTwoIsOfferedTheBerserker() {
	reqs := s.barbarianAtTwo().NextLevelRequirements()

	s.Require().NotNil(reqs.Subclass, "barbarian 3 asks for a Primal Path")
	s.Contains(reqs.Subclass.Options, classes.Berserker)
}

// Door: Advance. Level 3 as a Berserker brings Frenzy and the third rage
// charge, and the sheet names the path.
func (s *AdvanceTestSuite) TestABarbarianTakesLevelThreeAsABerserker() {
	char, out := s.berserker()

	s.Equal(3, char.GetLevel())
	s.Equal(classes.Berserker, char.Subclass())
	s.Equal(classes.Berserker, mustToData(s.T(), char).SubclassID)
	s.True(s.hasFeature(char, refs.Features.Frenzy().ID), "a Berserker holds Frenzy")
	s.True(s.hasFeature(char, refs.Features.Rage().ID), "and still Rage")
	gained := make([]string, 0, len(out.Gained.Features))
	for _, feature := range out.Gained.Features {
		gained = append(gained, feature.ID)
	}
	s.Contains(gained, refs.Features.Frenzy().ID)
	_, maximum, ok := char.ResourceStatus(resources.RageCharges)
	s.Require().True(ok)
	s.Equal(3, maximum, "barbarian 3 has three rages")
}

// Door: the sheet's AbilityDefinition. A Berserker's sheet describes Frenzy
// with her numbers: a bonus action and a rage charge for frenzied with her
// rage bonus.
func (s *AdvanceTestSuite) TestABerserkersSheetDescribesFrenzy() {
	char, _ := s.berserker()

	definition, ok, err := char.AbilityDefinition(*refs.Features.Frenzy())

	s.Require().NoError(err)
	s.Require().True(ok, "the sheet carries Frenzy's description")
	s.Equal(map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}, definition.Cost.Slots)
	s.Equal(map[coreResources.ResourceKey]int{resources.RageCharges: 1}, definition.Cost.Pools)
	s.Require().NotNil(definition.Effect)
	s.Require().NotNil(definition.Effect.Status)
	s.Equal(refs.Statuses.Frenzied().ID, definition.Effect.Status.ID)
	s.Equal(map[string]any{"damage_bonus": 2}, definition.Effect.Status.With)
}

// Doors: save and load, then the sheet's AbilityDefinition and StatusView.
// Frenzy and the path survive the record, and the reloaded private sheet
// lists Frenzy.
func (s *AdvanceTestSuite) TestABerserkerSurvivesSaveAndLoad() {
	char, _ := s.berserker()

	raw, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var data Data
	s.Require().NoError(json.Unmarshal(raw, &data))
	loaded, err := LoadFromData(s.ctx, &data, events.NewEventBus())
	s.Require().NoError(err)

	s.Equal(classes.Berserker, loaded.Subclass())
	s.True(s.hasFeature(loaded, refs.Features.Frenzy().ID))
	_, ok, err := loaded.AbilityDefinition(*refs.Features.Frenzy())
	s.Require().NoError(err)
	s.True(ok)

	view, err := loaded.StatusView(&StatusViewInput{})
	s.Require().NoError(err, "the reloaded private sheet projects")
	var frenzy *FeatureView
	for i := range view.View.Features {
		if view.View.Features[i].Ref == *refs.Features.Frenzy() {
			frenzy = &view.View.Features[i]
		}
	}
	s.Require().NotNil(frenzy, "the private sheet lists Frenzy")
	s.Equal("Frenzy", frenzy.Name)
	s.Nil(frenzy.ResourceKey, "its charges are Rage's row")
}

// Doors: the sheet's AbilityDefinition, the game's Give, the status's
// Held.Hear, the sheet's GrantFromStatus. The frenzied a Berserker's Frenzy
// gives grants, at her turn's start, one bonus melee attack her sheet holds.
func (s *AdvanceTestSuite) TestFrenziedsGrantIsBankedOnTheBerserkersSheet() {
	char, _ := s.berserker()
	definition, _, err := char.AbilityDefinition(*refs.Features.Frenzy())
	s.Require().NoError(err)
	with := map[string]any{"link": "act-frenzy-1"}
	for k, v := range definition.Effect.Status.With {
		with[k] = v
	}
	given, err := status.RulebookGame().Give(&status.GiveInput{ID: definition.Effect.Status.ID, With: with})
	s.Require().NoError(err)
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 2, Speed: 30})
	s.Require().NoError(err)
	s.Require().Equal(0, char.CapacityLeft(capacity.BonusMeleeAttack))

	dos, _, _ := status.Held{given.Status}.Hear(effects.Event{Subject: status.TurnStart})
	for _, grant := range status.Of[status.Grant](dos) {
		s.Require().NoError(char.GrantFromStatus(grant))
	}

	s.Equal(1, char.CapacityLeft(capacity.BonusMeleeAttack))
}

// frenzyRow is the Berserker's Frenzy row on her turn menu.
func (s *AdvanceTestSuite) frenzyRow(char *Character) AvailableAbility {
	for _, row := range char.AvailableAbilities() {
		if row.Ref != nil && row.Ref.ID == refs.Features.Frenzy().ID {
			return row
		}
	}
	s.FailNow("no Frenzy row on the turn menu")
	return AvailableAbility{}
}

// Door: AvailableAbilities. On her turn the Berserker's menu has a Frenzy
// row: a bonus action on herself, showing the rage charges it spends, which
// are Rage's (the same row method the Ki features use for the Ki they spend).
func (s *AdvanceTestSuite) TestFrenzysRowIsABonusActionShowingTheRageCharges() {
	char, _ := s.berserker()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)

	row := s.frenzyRow(char)

	s.Equal("Frenzy", row.Name)
	s.Equal(coreCombat.ActionBonus, row.ActionType)
	s.Equal(EconomySlotBonusAction, row.EconomySlot)
	s.Equal(TargetKindSelf, row.TargetKind)
	s.True(row.CanUse, row.Reason)
	s.Equal(3, row.ResourceCurrent)
	s.Equal(3, row.ResourceMax)
}

// Door: AvailableAbilities. With no rage charge left, Frenzy's row is
// unavailable and says why; so it is while she rages.
func (s *AdvanceTestSuite) TestFrenzysRowSaysWhyItIsUnavailable() {
	char, _ := s.berserker()
	_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	s.Require().NoError(char.UseResource(resources.RageCharges, 3))

	row := s.frenzyRow(char)
	s.False(row.CanUse)
	s.Equal("no rage uses remaining", row.Reason)
	s.Equal(0, row.ResourceCurrent)

	char, _ = s.berserker()
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)
	rage, _, err := char.AbilityDefinition(*refs.Features.Rage())
	s.Require().NoError(err)
	char.SetStatuses(append(char.Statuses(), giveStatus(s.T(), rage.Effect.Status)))
	row = s.frenzyRow(char)
	s.False(row.CanUse)
	s.Equal("already raging", row.Reason)
}
