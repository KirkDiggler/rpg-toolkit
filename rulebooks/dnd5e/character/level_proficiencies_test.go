// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// LevelProficienciesSuite holds a level's proficiencies applied by Advance
// through the applier creation uses (rpg-project#2068): granted outright
// by a row (the Assassin's two kits at rogue 3) and chosen by an answer
// (College of Lore's three skills of your choice). No real row past level
// 1 grants or asks a proficiency yet, so each test puts a test-only row in
// [levelRows] and the teardown puts the rulebook's back.
type LevelProficienciesSuite struct {
	suite.Suite
	ctx  context.Context
	real rowSource
}

func TestLevelProficienciesSuite(t *testing.T) { suite.Run(t, new(LevelProficienciesSuite)) }

func (s *LevelProficienciesSuite) SetupTest()    { s.ctx, s.real = context.Background(), levelRows }
func (s *LevelProficienciesSuite) TearDownTest() { levelRows = s.real }

const loreSkills choices.ChoiceID = "test-lore-skills"

// at is a finalized character of draft, entitled to every level and
// advanced (with no answers) to level.
func (s *LevelProficienciesSuite) at(draft *Draft, level int) *Character {
	char, err := draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	for char.GetLevel() < level {
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: char.classID, HitPointMethod: HitPointMethodAverage})
		s.Require().NoError(err)
	}
	return char
}

// assassinRow is rogue 3 with a test-only row granting the Assassin's two
// kits, plus any extra tools. The real Assassin row is rpg-toolkit#3241's,
// and no archetype plays on this base, so rogue 3 asks nothing: the row is
// the class's, which is the path a subclass row takes too
// ([TestASubclassRowsProficienciesAreApplied]).
func (s *LevelProficienciesSuite) assassinRow(extra ...proficiencies.Tool) {
	real := s.real
	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		if class == classes.Rogue && level == 3 {
			return append(real.grants(class, level), classes.Grant{Level: 3, ToolProficiencies: append(
				[]proficiencies.Tool{proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner}, extra...)})
		}
		return real.grants(class, level)
	}
}

// takeRogueThree is char taking rogue 3, which asks nothing on this base.
func (s *LevelProficienciesSuite) takeRogueThree(char *Character) error {
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
	return err
}

// A subclass's row is applied the same way: the Way of the Open Hand at
// monk 3 with a test-only tool added to its real rows.
func (s *LevelProficienciesSuite) TestASubclassRowsProficienciesAreApplied() {
	real := s.real
	levelRows.subclassGrants = func(sub classes.Subclass, level int) []classes.Grant {
		rows := real.subclassGrants(sub, level)
		if sub == classes.OpenHand && level == 3 {
			rows = append(rows, classes.Grant{Level: 3, ToolProficiencies: []proficiencies.Tool{proficiencies.ToolPoisoner}})
		}
		return rows
	}
	char := s.at(newMonkDraft(s.T()), 2)
	sub := classes.OpenHand
	reqs := char.NextLevelRequirements()
	s.Require().NotNil(reqs.Subclass)

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{
			Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: reqs.Subclass.ID, SubclassSelection: &sub,
		}},
	})
	s.Require().NoError(err)
	s.Contains(char.toolProficiencies, proficiencies.ToolPoisoner)
	s.Contains(s.reloaded(char).ToolProficiencies, proficiencies.ToolPoisoner)
}

// reloaded is char saved and loaded again.
func (s *LevelProficienciesSuite) reloaded(char *Character) *Data {
	data, err := char.ToData()
	s.Require().NoError(err)
	back, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	again, err := back.ToData()
	s.Require().NoError(err)
	return again
}

// The Assassin's row grants its two kits at rogue 3: on the sheet beside
// what creation gave, and through a save and a load.
func (s *LevelProficienciesSuite) TestARowsToolsAreAppliedSavedAndLoaded() {
	s.assassinRow()
	char := s.at(newRogueDraft(s.T()), 2)
	before := slices.Clone(char.toolProficiencies)

	s.Require().NoError(s.takeRogueThree(char))

	want := append(before, proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner)
	s.Equal(want, char.toolProficiencies)
	s.Equal(want, s.reloaded(char).ToolProficiencies)
}

// A tool the row grants that the sheet already holds is held once: the
// rogue's thieves' tools from level 1.
func (s *LevelProficienciesSuite) TestAGrantAlreadyHeldIsHeldOnce() {
	s.assassinRow(proficiencies.ToolThieves)
	char := s.at(newRogueDraft(s.T()), 2)
	s.Require().Contains(char.toolProficiencies, proficiencies.ToolThieves)
	before := slices.Clone(char.toolProficiencies)

	s.Require().NoError(s.takeRogueThree(char))

	s.Equal(append(before, proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner), char.toolProficiencies)
}

// A row's armor, weapons, skills and languages are applied the same way.
func (s *LevelProficienciesSuite) TestEveryKindARowGrantsIsApplied() {
	real := s.real
	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		if class == classes.Fighter && level == 2 {
			return append(real.grants(class, level), classes.Grant{
				Level:               2,
				ArmorProficiencies:  []proficiencies.Armor{proficiencies.ArmorHeavy},
				WeaponProficiencies: []proficiencies.Weapon{proficiencies.Weapon(weapons.Longbow)},
				SkillProficiencies:  []skills.Skill{skills.Survival},
				Languages:           []string{"elvish"},
			})
		}
		return real.grants(class, level)
	}
	char := s.at(newFighterDraft(s.T()), 2)

	s.Contains(char.armorProficiencies, proficiencies.ArmorHeavy)
	s.Contains(char.weaponProficiencies, proficiencies.Weapon(weapons.Longbow))
	s.Equal(shared.Proficient, char.skills[skills.Survival])
	s.Contains(char.languages, "elvish")
}

// loreLevel is fighter 2 asking three skills of your choice (College of
// Lore's shape), and nothing else.
func (s *LevelProficienciesSuite) loreLevel() {
	real := s.real
	levelRows.requirements = func(class classes.Class, level int) *choices.Requirements {
		if class == classes.Fighter && level == 2 {
			return &choices.Requirements{Skills: &choices.SkillRequirement{ID: loreSkills, Count: 3, Label: "Choose 3 skills"}}
		}
		return real.requirements(class, level)
	}
}

func lore(picked ...skills.Skill) []choices.ChoiceData {
	return []choices.ChoiceData{{
		Category: shared.ChoiceSkills, Source: shared.SourceClass, ChoiceID: loreSkills, SkillSelection: picked,
	}}
}

// Three skills of your choice: judged by the validator creation uses,
// applied, recorded on the level, saved and loaded.
func (s *LevelProficienciesSuite) TestChosenSkillsAreJudgedAppliedSavedAndLoaded() {
	s.loreLevel()
	char := s.at(newFighterDraft(s.T()), 1)

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: lore(skills.Arcana, skills.Nature, skills.Insight),
	})
	s.Require().NoError(err)

	data := s.reloaded(char)
	for _, skill := range []skills.Skill{skills.Arcana, skills.Nature, skills.Insight} {
		s.Equal(shared.Proficient, char.skills[skill], skill)
		s.Equal(shared.Proficient, data.Skills[skill], skill)
	}
	s.Equal(lore(skills.Arcana, skills.Nature, skills.Insight), data.Levels[1].Choices)
}

// Two skills where three are asked is refused by the validator, and the
// sheet is left as it was.
func (s *LevelProficienciesSuite) TestTooFewChosenSkillsAreRefused() {
	s.loreLevel()
	char := s.at(newFighterDraft(s.T()), 1)

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: lore(skills.Arcana, skills.Nature),
	})
	s.Require().Error(err)
	s.Equal(1, char.GetLevel())
	s.NotContains(char.skills, skills.Arcana)
}

// A skill already held is not offered, and an answer naming one is refused
// in words, leaving the sheet as it was.
func (s *LevelProficienciesSuite) TestAChosenSkillAlreadyHeldIsNotOfferedAndIsRefused() {
	s.loreLevel()
	char := s.at(newFighterDraft(s.T()), 1)
	s.Require().Contains(char.skills, skills.History)

	offered := char.NextLevelRequirements().Skills
	s.Equal(3, offered.Count, "the count is the class's")
	s.NotContains(offered.Options, skills.History)
	s.Contains(offered.Options, skills.Arcana)
	s.Len(offered.Options, len(skills.All)-len(char.skills))

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: lore(skills.Arcana, skills.Nature, skills.History),
	})
	s.Require().Error(err)
	s.Contains(err.Error(), "already proficient in History")
	s.Equal(1, char.GetLevel())
	s.NotContains(char.skills, skills.Arcana)
}

// A skill answer at a level that asks none is refused: the record is
// append-only.
func (s *LevelProficienciesSuite) TestASkillNobodyAskedForIsRefused() {
	char := s.at(newFighterDraft(s.T()), 1)

	_, err := char.Advance(s.ctx, &AdvanceInput{
		ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: lore(skills.Arcana, skills.Nature, skills.Insight),
	})
	s.Require().Error(err)
	s.Equal(1, char.GetLevel())
	s.NotContains(char.skills, skills.Arcana)
}

// What advancement still cannot apply is refused, as before: expertise and
// a ranked skill asked at a level, and a row's equipment.
func (s *LevelProficienciesSuite) TestWhatIsNotAppliedIsStillRefused() {
	real := s.real
	for name, reqs := range map[string]*choices.Requirements{
		"expertise": {Expertise: &choices.ExpertiseRequirement{ID: "test-expertise", Count: 2}},
		"skills at a rank": {AdditionalSkills: []*choices.SkillRequirement{
			{ID: "test-ranked", Count: 1, Proficiency: shared.Expert}}},
	} {
		levelRows.requirements = func(class classes.Class, level int) *choices.Requirements {
			if class == classes.Fighter && level == 2 {
				return reqs
			}
			return real.requirements(class, level)
		}
		char := s.at(newFighterDraft(s.T()), 1)
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage})
		s.Require().Error(err, name)
		s.Contains(err.Error(), "requires choosing "+name, name)
		levelRows = real
	}

	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		if class == classes.Fighter && level == 2 {
			return []classes.Grant{{Level: 2, Equipment: []classes.EquipmentItem{{ID: weapons.Dagger, Quantity: 1}}}}
		}
		return real.grants(class, level)
	}
	char := s.at(newFighterDraft(s.T()), 1)
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage})
	s.Require().Error(err)
	s.Contains(err.Error(), "grants equipment")
}

// A skill a row grants that the sheet holds as an expert stays expert: a
// grant never lowers a rank.
func (s *LevelProficienciesSuite) TestAGrantedSkillHeldAsExpertStaysExpert() {
	real := s.real
	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		if class == classes.Rogue && level == 3 {
			return append(real.grants(class, level), classes.Grant{Level: 3, SkillProficiencies: []skills.Skill{skills.Stealth, skills.Arcana}})
		}
		return real.grants(class, level)
	}
	char := s.at(newRogueDraft(s.T()), 2)
	s.Require().Equal(shared.Expert, char.skills[skills.Stealth])

	s.Require().NoError(s.takeRogueThree(char))

	s.Equal(shared.Expert, char.skills[skills.Stealth])
	s.Equal(shared.Proficient, char.skills[skills.Arcana])
}
