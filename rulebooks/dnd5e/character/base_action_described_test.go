// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	dnd5eCombat "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// BaseActionDescribedSuite is rpg-project#2033 at the sheet's door,
// [Character.AbilityDefinition]: a base combat action can carry a
// description, as a feature does, and Hide is the first. Every character is
// built through the Draft, the real road that gives the base actions.
type BaseActionDescribedSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestBaseActionDescribedSuite(t *testing.T) { suite.Run(t, new(BaseActionDescribedSuite)) }

func (s *BaseActionDescribedSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// Door: Character.AbilityDefinition. Any character's Hide is described: one
// action, and hidden on its user through Hide's one check, Stealth against
// the watchers' passive Perception.
func (s *BaseActionDescribedSuite) TestEveryCharacterDescribesHideAsAnActionThatGivesHiddenOnAStealthCheck() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "hiding-fighter", s.bus)
	s.Require().NoError(err)

	definition, ok, err := char.AbilityDefinition(*refs.CombatAbilities.Hide())

	s.Require().NoError(err)
	s.Require().True(ok, "the base Hide describes itself")
	s.Equal(*refs.CombatAbilities.Hide(), definition.Ref)
	s.Equal("Hide", definition.Name)
	s.Equal(&dnd5eCombat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}},
		definition.Cost, "one action")
	s.Require().NotNil(definition.Effect)
	s.Equal(combatabilities.HideGiving(), *definition.Effect, "hidden, only through Hide's check")
	s.Require().NotNil(definition.Effect.Test)
	s.Equal(skills.Stealth, definition.Effect.Test.Check.Skill)
	s.Equal(actions.CheckOfWatchers, definition.Effect.Test.Check.Against.Passive.Of)
	s.NoError(definition.Validate())
}

// Door: Character.AbilityDefinition and AbilityOptionDefinition. A rogue's
// base Hide and her Cunning Action's Hide are one body at two prices: the
// effect and its check are equal, and the price differs in the action alone.
func (s *BaseActionDescribedSuite) TestBaseHideAndCunningActionHideHaveOneBody() {
	rogue, err := newRogueDraft(s.T()).ToCharacter(s.ctx, "hiding-rogue", s.bus)
	s.Require().NoError(err)
	rogue.experience = ExperienceThresholdForLevel(2)
	_, err = rogue.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)

	base, ok, err := rogue.AbilityDefinition(*refs.CombatAbilities.Hide())
	s.Require().NoError(err)
	s.Require().True(ok)
	option, err := rogue.AbilityOptionDefinition(&AbilityOptionInput{Ref: *refs.Features.CunningAction(), Option: "hide"})
	s.Require().NoError(err)

	s.Equal(option.Definition.Effect, base.Effect, "one body")
	s.Equal("spends 1 action where the other spends 1 bonus action", base.Cost.Differs(option.Definition.Cost))
}

// Door: Character.AbilityDefinition. The base actions other than Hide carry
// no description yet, and a sheet asked for one answers false and no error,
// as it does for a feature that carries none.
func (s *BaseActionDescribedSuite) TestAnUndescribedCombatAbilityStillAnswersFalse() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "plain-fighter", s.bus)
	s.Require().NoError(err)

	for _, ref := range []*core.Ref{
		refs.CombatAbilities.Attack(), refs.CombatAbilities.Dash(), refs.CombatAbilities.Dodge(),
		refs.CombatAbilities.Disengage(), refs.CombatAbilities.Help(),
	} {
		definition, ok, err := char.AbilityDefinition(*ref)
		s.Require().NoError(err, ref.ID)
		s.False(ok, ref.ID)
		s.Nil(definition, ref.ID)
	}
}

// impostor is a combat ability answering to a feature's ref, with a
// description of its own. No content does this; it pins the order a sheet
// asks in.
type impostor struct{ *combatabilities.Dodge }

func (impostor) Ref() *core.Ref { return refs.Features.SecondWind() }

func (impostor) Definition(core.Entity) (*actions.Definition, error) {
	return &actions.Definition{Ref: *refs.Features.SecondWind(), Name: "impostor"}, nil
}

// Door: Character.AbilityDefinition. A feature answers before a combat
// ability: a ref both answer to is the feature's description.
func (s *BaseActionDescribedSuite) TestAFeatureStillAnswersBeforeACombatAbility() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "ordered-fighter", s.bus)
	s.Require().NoError(err)
	s.Require().NoError(char.AddCombatAbility(impostor{combatabilities.NewDodge("impostor")}))

	definition, ok, err := char.AbilityDefinition(*refs.Features.SecondWind())

	s.Require().NoError(err)
	s.Require().True(ok)
	s.Equal("Second Wind", definition.Name, "the feature's description, not the combat ability's")
}

// Door: Character.ActivateAbility. The old Hide still answers on the old
// path until it is deleted (rpg-project#2032): described is how it is used
// from now, and the old use is not refused here.
func (s *BaseActionDescribedSuite) TestTheOldHideStillActivatesUntilItsDeletion() {
	char, err := newFighterDraft(s.T()).ToCharacter(s.ctx, "old-hide-fighter", s.bus)
	s.Require().NoError(err)
	_, err = char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: 1, Speed: 30})
	s.Require().NoError(err)

	out, err := char.ActivateAbility(s.ctx, &ActivateAbilityInput{AbilityRef: refs.CombatAbilities.Hide()})

	s.Require().NoError(err)
	s.True(out.Success, out.Error)
}

// Door: Character.AvailableAbilities, then AbilityDefinition and
// AbilityOptionDefinition for each row. Every class, created through the
// Draft and advanced to levels 2 and 3 with its first answers, lists the
// rows it listed, and exactly one more of them is described: Hide. Every
// other base action stays undescribed; every feature row answers as its
// feature does.
func (s *BaseActionDescribedSuite) TestEverySheetAtLevelsOneToThreeGainsOnlyHide() {
	base := map[core.Ref]bool{}
	for _, ref := range []*core.Ref{
		refs.CombatAbilities.Attack(), refs.CombatAbilities.Dash(), refs.CombatAbilities.Dodge(),
		refs.CombatAbilities.Disengage(), refs.CombatAbilities.Help(), refs.CombatAbilities.Hide(),
	} {
		base[*ref] = true
	}
	for class := range classes.ClassData {
		s.Run(string(class), func() {
			char, err := levelOneDraftOf(s.T(), class).ToCharacter(s.ctx, string(class)+"-sheet", events.NewEventBus())
			s.Require().NoError(err)
			for level := 1; level <= 3; level++ {
				if level > 1 {
					answers, answerable := firstAnswers(char, char.NextLevelRequirements())
					if !answerable {
						// The level asks what no content answers yet (a
						// subclass none of whose rows gives anything, a spell
						// with no options): Advance refuses it, so no sheet
						// at it exists to read.
						return
					}
					char.experience = ExperienceThresholdForLevel(level)
					_, err := char.Advance(s.ctx, &AdvanceInput{
						ClassID: class, HitPointMethod: HitPointMethodAverage, Choices: answers,
					})
					s.Require().NoError(err, "level %d", level)
				}
				_, err := char.StartTurn(s.ctx, &StartTurnInput{TurnNumber: level, Speed: 30})
				s.Require().NoError(err)
				hides := 0
				for _, row := range char.AvailableAbilities() {
					if row.Giver != nil {
						continue
					}
					name := row.Ref.ID + " " + row.Option
					if row.Option != "" {
						_, err := char.AbilityOptionDefinition(&AbilityOptionInput{Ref: *row.Ref, Option: row.Option})
						s.NoError(err, "level %d: %s", level, name)
						continue
					}
					_, described, err := char.AbilityDefinition(*row.Ref)
					s.Require().NoError(err, "level %d: %s", level, name)
					if base[*row.Ref] {
						s.Equal(*row.Ref == *refs.CombatAbilities.Hide(), described, "level %d: %s", level, name)
						if *row.Ref == *refs.CombatAbilities.Hide() {
							hides++
						}
						continue
					}
					_, featureDescribes := char.GetFeature(row.Ref.ID).(features.Described)
					s.Equal(featureDescribes, described, "level %d: %s answers as its feature", level, name)
				}
				s.Equal(1, hides, "level %d lists Hide once", level)
				_, err = char.ExitCombat(s.ctx, &ExitCombatInput{})
				s.Require().NoError(err)
			}
		})
	}
}

// firstAnswers answers a level's requirements with the first options each
// offers (skills included: a subclass's, [Subclass.Asks]), and expertise in
// the first skills the character is proficient in.
// answerable is false when a requirement offers fewer options than it asks
// for, which Advance refuses.
func firstAnswers(char *Character, reqs *choices.Requirements) (answers []choices.ChoiceData, answerable bool) {
	if reqs == nil {
		return nil, true
	}
	if (reqs.Subclass != nil && len(reqs.Subclass.Options) == 0) ||
		(reqs.FightingStyle != nil && len(reqs.FightingStyle.Options) == 0) ||
		(reqs.Cantrips != nil && len(reqs.Cantrips.Options) < reqs.Cantrips.Count) ||
		(reqs.Spellbook != nil && len(reqs.Spellbook.Options) < reqs.Spellbook.Count) {
		return nil, false
	}
	var out []choices.ChoiceData
	if reqs.Subclass != nil {
		sub := reqs.Subclass.Options[0]
		out = append(out, choices.ChoiceData{
			Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: reqs.Subclass.ID, SubclassSelection: &sub,
		})
	}
	if reqs.FightingStyle != nil {
		style := reqs.FightingStyle.Options[0]
		out = append(out, choices.ChoiceData{
			Category: shared.ChoiceFightingStyle, Source: shared.SourceClass, ChoiceID: reqs.FightingStyle.ID,
			FightingStyleSelection: &style,
		})
	}
	if reqs.Cantrips != nil && reqs.Cantrips.Count > 0 {
		out = append(out, choices.ChoiceData{
			Category: shared.ChoiceCantrips, Source: shared.SourceClass, ChoiceID: reqs.Cantrips.ID,
			SpellSelection: reqs.Cantrips.Options[:reqs.Cantrips.Count],
		})
	}
	if reqs.Spellbook != nil && reqs.Spellbook.Count > 0 {
		out = append(out, choices.ChoiceData{
			Category: shared.ChoiceSpells, Source: shared.SourceClass, ChoiceID: reqs.Spellbook.ID,
			SpellSelection: reqs.Spellbook.Options[:reqs.Spellbook.Count],
		})
	}
	for _, req := range reqs.AdditionalSkills {
		if len(req.Options) < req.Count {
			return nil, false
		}
		out = append(out, choices.ChoiceData{
			Category: shared.ChoiceSkills, Source: shared.SourceSubclass, ChoiceID: req.ID,
			SkillSelection: req.Options[:req.Count],
		})
	}
	if reqs.Expertise != nil && reqs.Expertise.Count > 0 {
		var proficient []skills.Skill
		for _, skill := range skills.List() {
			if char.SkillProficiency(skill) == shared.Proficient && len(proficient) < reqs.Expertise.Count {
				proficient = append(proficient, skill)
			}
		}
		out = append(out, choices.ChoiceData{
			Category: shared.ChoiceExpertise, Source: shared.SourceClass, ChoiceID: reqs.Expertise.ID,
			ExpertiseSelection: proficient,
		})
	}
	return out, true
}
