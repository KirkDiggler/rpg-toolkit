// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// A level's answers are judged together (rpg-project#1949, call 20a): an
// answer may rest on what another answer of the same level gives. At bard
// 3, Expertise may name a skill the College of Lore gives in the same
// answers. These live on BardLevelsSuite for its bard at 2.

// loreLevel is bard level 3's answers: Expertise in expert, the College of
// Lore, and Lore's three skills.
func loreLevel(expert []skills.Skill, loreSkills ...skills.Skill) []choices.ChoiceData {
	lore := classes.Lore
	return []choices.ChoiceData{
		{Category: shared.ChoiceExpertise, Source: shared.SourceClass, ChoiceID: choices.BardExpertise3, ExpertiseSelection: expert},
		{Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: choices.BardCollege, SubclassSelection: &lore},
		collegeOfLoreSkills(loreSkills...),
	}
}

// (1) Expertise names a skill Lore gives in the same answers: taken, and
// the skill is expert on the sheet and after save and load.
func (s *BardLevelsSuite) TestExpertiseMayNameASkillLoreGivesAtTheSameLevel() {
	s.withoutTheSecondLevelSpell()
	char := s.bardAtTwo()
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
		Choices: loreLevel([]skills.Skill{skills.Performance, skills.Arcana}, skills.Arcana, skills.History, skills.Stealth)})
	s.Require().NoError(err)
	s.Equal(shared.Expert, char.skills[skills.Arcana], "a skill gained and made expert at one level")
	s.Equal(shared.Expert, char.skills[skills.Performance])
	s.Equal(shared.Proficient, char.skills[skills.History])

	data, err := char.ToData()
	s.Require().NoError(err)
	back, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(shared.Expert, back.skills[skills.Arcana])
}

// (2), (3), (7) What the level's answers together still cannot give is
// refused in words, and the level is not taken: a skill she neither had
// nor gains (even when the only thing naming it is the expertise itself:
// an answer cannot rest on itself), and one skill named twice, where the
// second rests on a skill gained the same level.
func (s *BardLevelsSuite) TestWhatTheLevelDoesNotGiveIsStillRefused() {
	s.withoutTheSecondLevelSpell()
	for name, c := range map[string]struct {
		answers []choices.ChoiceData
		words   string
	}{
		"neither had nor gained": {loreLevel([]skills.Skill{skills.Performance, skills.Nature}, skills.Arcana, skills.History, skills.Stealth),
			choices.ExpertiseNotProficient(skills.Nature)},
		"named twice, gained this level": {loreLevel([]skills.Skill{skills.Arcana, skills.Arcana}, skills.Arcana, skills.History, skills.Stealth),
			"Arcana is chosen for expertise twice"},
		"expertise alone names it": {loreLevel([]skills.Skill{skills.Performance, skills.Survival}, skills.Arcana, skills.History, skills.Stealth),
			choices.ExpertiseNotProficient(skills.Survival)},
		"Lore's skills not answered": {loreLevel([]skills.Skill{skills.Performance, skills.Arcana})[:2],
			choices.ExpertiseNotProficient(skills.Arcana)},
	} {
		char := s.bardAtTwo()
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage, Choices: c.answers})
		s.Require().Error(err, name)
		s.Contains(err.Error(), c.words, name)
		s.Equal(2, char.GetLevel(), "%s: the level is not taken", name)
		s.NotContains(char.skills, skills.Arcana, "%s: nothing changed", name)
		s.Equal(shared.Proficient, char.skills[skills.Performance], "%s: nothing changed", name)
	}
}

// (4) Lore's three skills naming one she already has is refused as before,
// whatever Expertise names.
func (s *BardLevelsSuite) TestLoreNamingASkillSheHasIsStillRefused() {
	s.withoutTheSecondLevelSpell()
	char := s.bardAtTwo()
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
		Choices: loreLevel([]skills.Skill{skills.Performance, skills.Medicine}, skills.Arcana, skills.History, skills.Medicine)})
	s.Require().Error(err)
	s.Contains(err.Error(), "already proficient in Medicine")
	s.Equal(2, char.GetLevel())
}

// (5) Order does not matter: the same answers in either order give the
// same sheet.
func (s *BardLevelsSuite) TestTheOrderOfALevelsAnswersDoesNotMatter() {
	s.withoutTheSecondLevelSpell()
	answers := loreLevel([]skills.Skill{skills.Stealth, skills.Persuasion}, skills.Arcana, skills.History, skills.Stealth)
	reversed := []choices.ChoiceData{answers[2], answers[1], answers[0]}
	var sheets []*Data
	for _, order := range [][]choices.ChoiceData{answers, reversed} {
		char := s.bardAtTwo()
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage, Choices: order})
		s.Require().NoError(err)
		s.Equal(shared.Expert, char.skills[skills.Stealth])
		data, err := char.ToData()
		s.Require().NoError(err)
		data.Levels[len(data.Levels)-1].Choices = nil // the record keeps the order given
		sheets = append(sheets, data)
	}
	sheets[1].UpdatedAt = sheets[0].UpdatedAt
	sheets[1].CreatedAt = sheets[0].CreatedAt
	s.Equal(sheets[0].Skills, sheets[1].Skills)
	s.Equal(sheets[0], sheets[1])
}

// (6) Creation is level 1 by the same methods, and was already judged
// together: a rogue's Expertise at 1 may name a skill her race's own
// choice gives (or her background gives), whichever step was set first;
// one named twice is refused in the words a level uses.
func (s *BardLevelsSuite) TestCreationJudgesExpertiseWithTheWholeDraft() {
	rogue := func(expert ...skills.Skill) *Draft {
		d, err := NewDraft(&DraftConfig{ID: "together", PlayerID: "p"})
		s.Require().NoError(err)
		s.Require().NoError(d.SetName(&SetNameInput{Name: "Together"}))
		s.Require().NoError(d.SetClass(&SetClassInput{ClassID: classes.Rogue, Choices: ClassChoices{
			Skills:    []skills.Skill{skills.Investigation, skills.Perception, skills.SleightOfHand, skills.Insight},
			Expertise: expert,
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.RogueWeaponsPrimary, OptionID: choices.RogueWeaponRapier},
				{ChoiceID: choices.RogueWeaponsSecondary, OptionID: choices.RogueSecondaryShortbow},
				{ChoiceID: choices.RoguePack, OptionID: choices.RoguePackBurglar},
			},
		}}))
		s.Require().NoError(d.SetRace(&SetRaceInput{RaceID: races.HalfElf, Choices: RaceChoices{
			Languages: []languages.Language{languages.Dwarvish},
			Skills:    []skills.Skill{skills.Arcana, skills.Persuasion},
		}}))
		s.Require().NoError(d.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Criminal,
			Choices: BackgroundChoices{Tools: []shared.SelectionID{"dice-set"}}}))
		s.Require().NoError(d.SetAbilityScores(&SetAbilityScoresInput{Method: "standard", Scores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 16, abilities.CON: 12, abilities.INT: 14, abilities.WIS: 10, abilities.CHA: 14}}))
		return d
	}
	char, err := rogue(skills.Arcana, skills.Stealth).ToCharacter(context.Background(), "together", events.NewEventBus())
	s.Require().NoError(err, "the race's chosen skill and the background's")
	s.Equal(shared.Expert, char.skills[skills.Arcana])
	s.Equal(shared.Expert, char.skills[skills.Stealth])

	_, err = rogue(skills.Arcana, skills.Arcana).ToCharacter(context.Background(), "together", events.NewEventBus())
	s.Require().Error(err)
	s.Contains(err.Error(), "Arcana is chosen for expertise twice")
}

// What the level's rows grant outright counts as the level's too: a skill
// the class's row or the chosen subclass's row gives at the level may take
// the level's expertise. No row gives a skill at bard 3, so the rows are
// stood in for.
func (s *BardLevelsSuite) TestExpertiseMayNameASkillTheLevelsRowsGrant() {
	s.withoutTheSecondLevelSpell()
	real := levelRows
	for name, c := range map[string]struct {
		class, sub []classes.Grant
	}{
		"the class's row":    {class: []classes.Grant{{SkillProficiencies: []skills.Skill{skills.Nature}}}},
		"the subclass's row": {sub: []classes.Grant{{SkillProficiencies: []skills.Skill{skills.Nature}}}},
	} {
		levelRows.grants = func(class classes.Class, level int) []classes.Grant {
			rows := real.grants(class, level)
			if class == classes.Bard && level == 3 {
				rows = append(rows, c.class...)
			}
			return rows
		}
		levelRows.subclassGrants = func(sub classes.Subclass, level int) []classes.Grant {
			rows := real.subclassGrants(sub, level)
			if sub == classes.Lore && level == 3 {
				rows = append(rows, c.sub...)
			}
			return rows
		}
		char := s.bardAtTwo()
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Bard, HitPointMethod: HitPointMethodAverage,
			Choices: loreLevel([]skills.Skill{skills.Performance, skills.Nature}, skills.Arcana, skills.History, skills.Stealth)})
		s.Require().NoError(err, name)
		s.Equal(shared.Expert, char.skills[skills.Nature], name)
	}
}
