// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// ProficiencyTwiceSuite holds a proficiency that comes from two sources
// (rpg-project#2077). Chosen when a grant already gives it, or chosen twice:
// refused at creation as Advance refuses it, in words. Granted by two
// sources: held once and said on the sheet ([Character.GrantedTwice]),
// since the replacement choice 2014 gives is not offered yet. Tests that
// need a row the rulebook does not have put one in [levelRows], and the
// teardown puts the rulebook's back.
type ProficiencyTwiceSuite struct {
	suite.Suite
	ctx  context.Context
	real rowSource
}

func TestProficiencyTwiceSuite(t *testing.T) { suite.Run(t, new(ProficiencyTwiceSuite)) }

func (s *ProficiencyTwiceSuite) SetupTest()    { s.ctx, s.real = context.Background(), levelRows }
func (s *ProficiencyTwiceSuite) TearDownTest() { levelRows = s.real }

// rogueOf is a human rogue draft with background and its answers, choosing
// picked as its four skills (expertise in the first two) and tools.
func rogueOf(t *testing.T, background *SetBackgroundInput, picked []skills.Skill) *Draft {
	t.Helper()
	draft, err := NewDraft(&DraftConfig{ID: "rogue-draft", PlayerID: "player-1"})
	require.NoError(t, err)
	require.NoError(t, draft.SetName(&SetNameInput{Name: "Vex"}))
	require.NoError(t, draft.SetRace(&SetRaceInput{
		RaceID: races.Human, Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	require.NoError(t, draft.SetBackground(background))
	require.NoError(t, draft.SetClass(&SetClassInput{
		ClassID: classes.Rogue,
		Choices: ClassChoices{
			Skills:    picked,
			Expertise: picked[:2],
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.RogueWeaponsPrimary, OptionID: choices.RogueWeaponRapier},
				{ChoiceID: choices.RogueWeaponsSecondary, OptionID: choices.RogueSecondaryShortbow},
				{ChoiceID: choices.RoguePack, OptionID: choices.RoguePackBurglar},
			},
		},
	}))
	require.NoError(t, draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 8, abilities.DEX: 16, abilities.CON: 14,
			abilities.INT: 12, abilities.WIS: 14, abilities.CHA: 10,
		},
		Method: "standard-array",
	}))
	return draft
}

var (
	criminal  = &SetBackgroundInput{BackgroundID: backgrounds.Criminal, Choices: BackgroundChoices{Tools: []shared.SelectionID{"dice-set"}}}
	charlatan = &SetBackgroundInput{BackgroundID: backgrounds.Charlatan, Choices: BackgroundChoices{Equipment: []EquipmentChoiceSelection{
		{ChoiceID: choices.CharlatanToolsOfTheCon, OptionID: choices.CharlatanConDice},
	}}}
	hermit   = &SetBackgroundInput{BackgroundID: backgrounds.Hermit}
	freeFour = []skills.Skill{skills.Perception, skills.Investigation, skills.Acrobatics, skills.Insight}
)

// finalized is draft made a character, entitled to every level.
func (s *ProficiencyTwiceSuite) finalized(draft *Draft) *Character {
	char, err := draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().NoError(err)
	char.experience = ExperienceThresholdForLevel(MaxCharacterLevel)
	return char
}

// Creation refuses a class skill the background already grants, naming the
// skill and the source, whichever was set first.
func (s *ProficiencyTwiceSuite) TestAChosenSkillAGrantGivesIsRefusedAtCreation() {
	picked := []skills.Skill{skills.Perception, skills.Investigation, skills.Acrobatics, skills.Stealth}
	_, err := rogueOf(s.T(), criminal, picked).ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().Error(err)
	s.Equal("Stealth is already yours from Criminal; choose another", err.Error())

	draft := rogueOf(s.T(), hermit, picked)
	s.Require().NoError(draft.SetBackground(criminal), "the background set after the class")
	_, err = draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().Error(err)
	s.Equal("Stealth is already yours from Criminal; choose another", err.Error())
}

// Creation refuses a chosen tool the background grants, by the tool's
// title: a monk taking the disguise kit beside Charlatan.
func (s *ProficiencyTwiceSuite) TestAChosenToolAGrantGivesIsRefusedByTitle() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetBackground(charlatan))
	s.Require().NoError(draft.SetClass(&SetClassInput{
		ClassID: classes.Monk,
		Choices: ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Insight},
			Tools:  []shared.SelectionID{shared.SelectionID(proficiencies.ToolDisguiseKit)},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
		},
	}))
	_, err := draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().Error(err)
	s.Equal("Disguise Kit is already yours from Charlatan; choose another", err.Error())
}

// Creation refuses a skill chosen in two places: a half-elf's own two and
// the rogue's four both naming Perception.
func (s *ProficiencyTwiceSuite) TestASkillChosenTwiceIsRefused() {
	draft := rogueOf(s.T(), hermit, freeFour)
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.HalfElf, Choices: RaceChoices{
		Languages: []languages.Language{languages.Dwarvish}, Skills: []skills.Skill{skills.Athletics, skills.Perception},
	}}))
	_, err := draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().Error(err)
	s.Equal("Perception is chosen twice (Half-Elf and Rogue); choose another", err.Error())
}

// A character with nothing granted twice says nothing.
func (s *ProficiencyTwiceSuite) TestNothingGrantedTwiceSaysNothing() {
	s.Empty(s.finalized(rogueOf(s.T(), hermit, freeFour)).GrantedTwice())
}

// A Criminal rogue holds thieves' tools once, and the sheet says both
// sources granted it and that another tool is owed: through a save and a
// load too, since it is read from what the sheet is, never stored.
func (s *ProficiencyTwiceSuite) TestAToolGrantedTwiceIsHeldOnceAndSaid() {
	char := s.finalized(rogueOf(s.T(), criminal, freeFour))
	want := []GrantedTwice{{
		Kind: shared.ChoiceToolProficiency, ID: string(proficiencies.ToolThieves), Name: "Thieves' Tools",
		Sources: []string{"Criminal", "Rogue"},
		Words:   "Thieves' Tools: granted by Criminal and by Rogue; another tool may be taken in its place, which is not offered yet",
	}}
	s.Equal(want, char.GrantedTwice())
	s.Equal(1, timesHeld(char.toolProficiencies, proficiencies.ToolThieves))

	data, err := char.ToData()
	s.Require().NoError(err)
	back, err := LoadFromData(s.ctx, data, events.NewEventBus())
	s.Require().NoError(err)
	s.Equal(want, back.GrantedTwice())
}

// A skill granted by the race and the background is said the same way: a
// half-orc soldier's Intimidation.
func (s *ProficiencyTwiceSuite) TestASkillGrantedTwiceIsSaid() {
	draft := newFighterDraft(s.T())
	s.Require().NoError(draft.SetClass(fighterChoosing(skills.History, skills.Perception)))
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.HalfOrc}))
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Soldier, Choices: BackgroundChoices{
		Tools: []shared.SelectionID{"dice-set"},
		Equipment: []EquipmentChoiceSelection{
			{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
		},
	}}))
	s.Equal([]GrantedTwice{{
		Kind: shared.ChoiceSkills, ID: string(skills.Intimidation), Name: "Intimidation",
		Sources: []string{"Half-Orc", "Soldier"},
		Words:   "Intimidation: granted by Half-Orc and by Soldier; another skill may be taken in its place, which is not offered yet",
	}}, s.finalized(draft).GrantedTwice())
}

// A row taken at Advance that grants what the background gave is said too:
// the Charlatan Assassin's disguise kit, through a test-only rogue-3 row.
func (s *ProficiencyTwiceSuite) TestARowGrantingWhatTheSheetHoldsIsSaid() {
	real := s.real
	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		if class == classes.Rogue && level == 3 {
			return append(real.grants(class, level), classes.Grant{Level: 3,
				ToolProficiencies: []proficiencies.Tool{proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner}})
		}
		return real.grants(class, level)
	}
	char := s.finalized(rogueOf(s.T(), charlatan, freeFour))
	s.Empty(char.GrantedTwice(), "at level 1, nothing yet")
	char.experience = ExperienceThresholdForLevel(3)
	for char.GetLevel() < 3 {
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
		s.Require().NoError(err)
	}

	s.Equal(1, timesHeld(char.toolProficiencies, proficiencies.ToolDisguiseKit))
	s.Equal([]GrantedTwice{{
		Kind: shared.ChoiceToolProficiency, ID: string(proficiencies.ToolDisguiseKit), Name: "Disguise Kit",
		Sources: []string{"Charlatan", "Rogue"},
		Words:   "Disguise Kit: granted by Charlatan and by Rogue; another tool may be taken in its place, which is not offered yet",
	}}, char.GrantedTwice())
}

// Creation reads a subclass's level-1 rows through [levelRows]: a
// test-only poisoner's kit (no source of the fixture gives one) on the Life domain's first level is on the new sheet.
func (s *ProficiencyTwiceSuite) TestCreationReadsTheSubclassesFirstRows() {
	real := s.real
	levelRows.subclassGrants = func(sub classes.Subclass, level int) []classes.Grant {
		if sub == classes.LifeDomain && level == 1 {
			return append(real.subclassGrants(sub, level), classes.Grant{Level: 1,
				ToolProficiencies: []proficiencies.Tool{proficiencies.ToolPoisoner}})
		}
		return real.subclassGrants(sub, level)
	}
	char := s.finalized(newLifeClericDraft(s.T()))
	s.Contains(char.toolProficiencies, proficiencies.ToolPoisoner)
}

// A tool an Entertainer's instrument pick makes counts as chosen: a monk
// choosing the same flute is refused, naming both sources.
func (s *ProficiencyTwiceSuite) TestAnInstrumentPickedTwiceIsRefused() {
	draft := newMonkDraft(s.T())
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Entertainer, Choices: BackgroundChoices{
		Equipment: []EquipmentChoiceSelection{{
			ChoiceID: choices.EntertainerInstrument, OptionID: choices.EntertainerInstrumentChoice,
			CategorySelections: []shared.EquipmentID{"flute"},
		}},
	}}))
	s.Require().NoError(draft.SetClass(&SetClassInput{
		ClassID: classes.Monk,
		Choices: ClassChoices{
			Skills: []skills.Skill{skills.Insight, skills.Stealth},
			Tools:  []shared.SelectionID{"flute"},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
		},
	}))
	_, err := draft.ToCharacter(s.ctx, "holder", events.NewEventBus())
	s.Require().Error(err)
	s.Equal("Flute is chosen twice (Entertainer and Monk); choose another", err.Error())
}

// A skill chosen at a rank is not judged: the Knowledge domain's Religion,
// which the hermit already holds, is taken for its doubled bonus.
func (s *ProficiencyTwiceSuite) TestASkillChosenAtARankIsNotJudged() {
	draft := clericOf(s.T(), classes.KnowledgeDomain, []choices.Submission{
		{Category: shared.ChoiceSkills, ChoiceID: "cleric-knowledge-skills", Values: []shared.SelectionID{skills.Arcana, skills.Religion}},
		{Category: shared.ChoiceLanguages, ChoiceID: "cleric-knowledge-languages", Values: []shared.SelectionID{languages.Elvish, languages.Gnomish}},
	})
	char := s.finalized(draft)
	s.Equal(shared.Expert, char.skills[skills.Religion])
}

// A subclass's row granting what the background gave is said, named by the
// subclass: the Way of the Open Hand at monk 3 with a test-only herbalism
// kit, beside the hermit's.
func (s *ProficiencyTwiceSuite) TestASubclassRowGrantingWhatTheSheetHoldsIsSaid() {
	real := s.real
	levelRows.subclassGrants = func(sub classes.Subclass, level int) []classes.Grant {
		rows := real.subclassGrants(sub, level)
		if sub == classes.OpenHand && level == 3 {
			rows = append(rows, classes.Grant{Level: 3, ToolProficiencies: []proficiencies.Tool{proficiencies.ToolHerbalism}})
		}
		return rows
	}
	char := s.finalized(newMonkDraft(s.T()))
	for char.GetLevel() < 2 {
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage})
		s.Require().NoError(err)
	}
	sub := classes.OpenHand
	reqs := char.NextLevelRequirements()
	s.Require().NotNil(reqs.Subclass)
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Monk, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{Category: shared.ChoiceSubclass, Source: shared.SourceClass, ChoiceID: reqs.Subclass.ID, SubclassSelection: &sub}}})
	s.Require().NoError(err)

	twice := char.GrantedTwice()
	s.Require().Len(twice, 1)
	s.Equal([]string{"Hermit", "Way of the Open Hand"}, twice[0].Sources)
}

// One source granting a proficiency again, and a language granted twice,
// owe nothing: a rogue-3 row granting the rogue's own thieves' tools and
// the Common the race speaks.
func (s *ProficiencyTwiceSuite) TestOneSourceAgainAndALanguageOweNothing() {
	real := s.real
	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		if class == classes.Rogue && level == 3 {
			return append(real.grants(class, level), classes.Grant{Level: 3,
				ToolProficiencies: []proficiencies.Tool{proficiencies.ToolThieves}, Languages: []string{string(languages.Common)}})
		}
		return real.grants(class, level)
	}
	char := s.finalized(rogueOf(s.T(), hermit, freeFour))
	for char.GetLevel() < 3 {
		_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Rogue, HitPointMethod: HitPointMethodAverage})
		s.Require().NoError(err)
	}
	s.Empty(char.GrantedTwice())
}

// fighterTwoAsks is fighter 2 asking what reqs builds, fresh per call as
// the rulebook's rows are, and nothing else.
func (s *ProficiencyTwiceSuite) fighterTwoAsks(reqs func() *choices.Requirements) {
	real := s.real
	levelRows.requirements = func(class classes.Class, level int) *choices.Requirements {
		if class == classes.Fighter && level == 2 {
			return reqs()
		}
		return real.requirements(class, level)
	}
}

// An offer never asks for more than it offers: two of {History, Arcana}
// from a sheet holding History asks one, and the label says why.
func (s *ProficiencyTwiceSuite) TestAShortOfferAsksOnlyWhatItOffers() {
	s.fighterTwoAsks(func() *choices.Requirements {
		return &choices.Requirements{Skills: &choices.SkillRequirement{
			ID: "test-two", Count: 2, Options: []skills.Skill{skills.History, skills.Arcana}, Label: "Choose 2 skills",
		}}
	})
	char := s.finalized(newFighterDraft(s.T()))
	s.Require().Contains(char.skills, skills.History)

	asked := char.NextLevelRequirements().Skills
	s.Equal([]skills.Skill{skills.Arcana}, asked.Options)
	s.Equal(1, asked.Count)
	s.Equal("Choose 2 skills (History is already yours)", asked.Label)

	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{Category: shared.ChoiceSkills, Source: shared.SourceClass, ChoiceID: "test-two",
			SkillSelection: []skills.Skill{skills.Arcana}}}})
	s.Require().NoError(err, "the level is answered with what is offered")
	s.Contains(char.skills, skills.Arcana)
}

// A tool already held is not offered, and an answer naming one is refused
// by the tool's title; the sheet is left as it was.
func (s *ProficiencyTwiceSuite) TestAChosenToolAlreadyHeldIsNotOfferedAndIsRefused() {
	s.fighterTwoAsks(func() *choices.Requirements {
		return &choices.Requirements{Tools: &choices.ToolRequirement{
			ID: "test-tool", Count: 1, Options: []string{string(proficiencies.ToolHerbalism), string(proficiencies.ToolDisguiseKit)},
		}}
	})
	char := s.finalized(newFighterDraft(s.T()))
	s.Require().Contains(char.toolProficiencies, proficiencies.ToolHerbalism, "the hermit's kit")

	s.Equal([]string{string(proficiencies.ToolDisguiseKit)}, char.NextLevelRequirements().Tools.Options)

	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{Category: shared.ChoiceToolProficiency, Source: shared.SourceClass, ChoiceID: "test-tool",
			ToolSelection: []proficiencies.Tool{proficiencies.ToolHerbalism}}}})
	s.Require().Error(err)
	s.Contains(err.Error(), "already proficient in Herbalism Kit")
	s.Equal(1, char.GetLevel())
}

// A language already spoken is not offered, and an answer naming one is
// refused by its name; the sheet is left as it was.
func (s *ProficiencyTwiceSuite) TestAChosenLanguageAlreadySpokenIsNotOfferedAndIsRefused() {
	s.fighterTwoAsks(func() *choices.Requirements {
		return &choices.Requirements{Languages: []*choices.LanguageRequirement{{
			ID: "test-language", Count: 1, Options: []languages.Language{languages.Dwarvish, languages.Elvish},
		}}}
	})
	char := s.finalized(newFighterDraft(s.T()))
	s.Require().Contains(char.languages, languages.Dwarvish)

	s.Equal([]languages.Language{languages.Elvish}, char.NextLevelRequirements().Languages[0].Options)

	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage,
		Choices: []choices.ChoiceData{{Category: shared.ChoiceLanguages, Source: shared.SourceClass, ChoiceID: "test-language",
			LanguageSelection: []languages.Language{languages.Dwarvish}}}})
	s.Require().Error(err)
	s.Contains(err.Error(), "already proficient in Dwarvish")
	s.Equal(1, char.GetLevel())
}

// timesHeld is how many times v is in xs.
func timesHeld[T ~string](xs []T, v T) int {
	n := 0
	for _, x := range xs {
		if x == v {
			n++
		}
	}
	return n
}

// clericOf is a human cleric of domain who speaks Dwarvish, a hermit,
// answering the domain's own questions with extra.
func clericOf(t *testing.T, domain classes.Subclass, extra []choices.Submission) *Draft {
	t.Helper()
	draft, err := NewDraft(&DraftConfig{ID: "cleric-draft", PlayerID: "player-1"})
	require.NoError(t, err)
	require.NoError(t, draft.SetName(&SetNameInput{Name: "Mercy"}))
	require.NoError(t, draft.SetRace(&SetRaceInput{
		RaceID: races.Human, Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}},
	}))
	spellList := []spells.Spell{spells.Bane, spells.Command, spells.HealingWord, spells.Sanctuary}
	if domain == classes.KnowledgeDomain {
		spellList = []spells.Spell{spells.Bane, spells.HealingWord, spells.Sanctuary, spells.GuidingBolt}
	}
	require.NoError(t, draft.SetClass(&SetClassInput{
		ClassID: classes.Cleric, SubclassID: domain,
		Choices: ClassChoices{
			Skills:          []skills.Skill{skills.Insight, skills.Persuasion},
			Cantrips:        []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Light},
			Spells:          spellList,
			SubclassChoices: extra,
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.ClericWeapons, OptionID: choices.ClericWeaponMace},
				{ChoiceID: choices.ClericArmor, OptionID: choices.ClericArmorChainMail},
				{ChoiceID: choices.ClericSecondaryWeapon, OptionID: choices.ClericSecondaryShortbow},
				{ChoiceID: choices.ClericPack, OptionID: choices.ClericPackExplorer},
				{ChoiceID: choices.ClericHolySymbol, OptionID: choices.ClericHolyAmulet},
			},
		},
	}))
	require.NoError(t, draft.SetBackground(hermit))
	require.NoError(t, draft.SetAbilityScores(&SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 10, abilities.CON: 13,
			abilities.INT: 8, abilities.WIS: 15, abilities.CHA: 12,
		}, Method: "standard-array",
	}))
	return draft
}

// newLifeClericDraft is a Life domain cleric, which asks nothing of its own.
func newLifeClericDraft(t *testing.T) *Draft { return clericOf(t, classes.LifeDomain, nil) }

// fighterChoosing is [newFighterDraft]'s class answers with picked as its
// two skills.
func fighterChoosing(picked ...skills.Skill) *SetClassInput {
	return &SetClassInput{
		ClassID: classes.Fighter,
		Choices: ClassChoices{
			Skills: picked,
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	}
}
