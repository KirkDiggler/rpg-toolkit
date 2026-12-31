// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// CreationOfferNotesSuite pins what rpg-toolkit#3251 left (rpg-project#2077):
// an earlier step's offer says which of its options a later step already
// picked, the race and background doors judge in their offer's words, and
// the trim never changes a question it was handed.
type CreationOfferNotesSuite struct {
	suite.Suite
	draft *Draft
	real  rowSource
}

func TestCreationOfferNotesSuite(t *testing.T) {
	suite.Run(t, new(CreationOfferNotesSuite))
}

// TearDownTest puts back the rulebook's level rows a test replaced.
func (s *CreationOfferNotesSuite) TearDownTest() { levelRows = s.real }

func (s *CreationOfferNotesSuite) SetupTest() {
	s.real = levelRows
	d, err := NewDraft(&DraftConfig{ID: "notes", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.draft = d
}

// bard sets the Bard, answered from its offer, and returns the instruments
// it picked.
func (s *CreationOfferNotesSuite) bard() []shared.SelectionID {
	in := classFromOffer(s.draft, classes.Bard, "")
	s.Require().NoError(s.draft.SetClass(in))
	s.Require().NotEmpty(in.Choices.Tools, "control: the Bard picks instruments")
	return in.Choices.Tools
}

// TestTheBackgroundSaysTheBardAlreadyPickedItsInstrument is the case on
// rpg-project#2077: Bard first, then Outlander. The bagpipes stay offered
// (a duplicate is the later step's to change, so the background may take
// them), and the offer says whose pick they already are.
func (s *CreationOfferNotesSuite) TestTheBackgroundSaysTheBardAlreadyPickedItsInstrument() {
	picked := s.bard()
	s.Require().Contains(picked, shared.SelectionID("bagpipes"), "control: the bagpipes are the Bard's first pick")
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Outlander}))

	tools := s.draft.BackgroundRequirements().Tools
	s.Require().NotNil(tools)
	s.Contains(tools.Options, "bagpipes", "still offered: the Bard is the step to change")
	s.Equal(1, tools.Count)
	s.Equal("Choose a musical instrument proficiency ("+
		joinAnd(namesOf(shared.ChoiceToolProficiency, toolIDs(picked), func(string) bool { return true }))+
		" are your Bard picks)", tools.Label)
	s.Contains(tools.Label, "Bagpipes")
}

// TestTheBackgroundDoorSpeaksItsOffer: ValidateChoices judges the
// background by its offer, so its words are the offer's label, note and
// all.
func (s *CreationOfferNotesSuite) TestTheBackgroundDoorSpeaksItsOffer() {
	s.bard()
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Outlander}))
	label := s.draft.BackgroundRequirements().Tools.Label

	err := s.draft.ValidateChoices()
	s.Require().Error(err)
	s.Contains(err.Error(), label)
	s.Contains(err.Error(), "your Bard picks")
	s.False(s.draft.IsBackgroundComplete())
}

// TestTheRaceSaysWhatIsHeldAndWhatALaterStepPicked: a Half-Elf beside an
// Acolyte (Insight and Religion given) and a Rogue who already chose
// Stealth. The race's offer leaves out what is given, says so, and names
// the Rogue's pick it still offers, in one parenthesis.
func (s *CreationOfferNotesSuite) TestTheRaceSaysWhatIsHeldAndWhatALaterStepPicked() {
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.HalfElf}))
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Acolyte}))
	in := &SetClassInput{ClassID: classes.Rogue}
	in.Choices.Skills = []skills.Skill{skills.Stealth, skills.Acrobatics, skills.Athletics, skills.Deception}
	in.Choices.Expertise = []skills.Skill{skills.Stealth, skills.Acrobatics}
	in.Choices.Equipment = firstEquipment(s.draft.classRequirementsFor(classes.Rogue, "").Equipment)
	s.Require().NoError(s.draft.SetClass(in))

	var label string
	for _, r := range s.draft.RaceRequirements() {
		if r.Skills != nil {
			label = r.Skills.Label
			s.Contains(r.Skills.Options, skills.Stealth, "still offered: the Rogue is the step to change")
			s.NotContains(r.Skills.Options, skills.Insight, "given by the Acolyte: not offered")
		}
	}
	s.Equal("Choose 2 skills (Insight and Religion are already yours; "+
		"Acrobatics, Athletics, Deception and Stealth are your Rogue picks)", label)

	err := s.draft.ValidateChoices()
	s.Require().Error(err)
	s.Contains(err.Error(), label, "the race door speaks its offer")
}

// TestALevelNotesNoLaterStep: a sheet's level has no later step, so its
// offer says only what is held.
func (s *CreationOfferNotesSuite) TestALevelNotesNoLaterStep() {
	reqs := &choices.Requirements{Skills: &choices.SkillRequirement{
		ID: "x", Count: 1, Options: []skills.Skill{skills.Stealth, skills.Arcana}, Label: "Choose a skill",
	}}
	offerHeld(reqs, heldNow{
		skill:    func(sk skills.Skill) bool { return sk == skills.Stealth },
		tool:     func(string) bool { return false },
		language: func(languages.Language) bool { return false },
	})
	s.Equal("Choose a skill (Stealth is already yours)", reqs.Skills.Label)
}

// TestTheTrimChangesNoQuestionItWasHanded: offerHeld writes its trims and
// notes to copies; the questions it was handed (some are the rulebook's
// own) are as they were.
func (s *CreationOfferNotesSuite) TestTheTrimChangesNoQuestionItWasHanded() {
	sk := &choices.SkillRequirement{ID: "s", Count: 1, Options: []skills.Skill{skills.Stealth, skills.Arcana}, Label: "Choose a skill"}
	extra := &choices.SkillRequirement{ID: "e", Count: 1, Options: []skills.Skill{skills.Stealth, skills.Arcana}, Label: "Choose another"}
	tool := &choices.ToolRequirement{ID: "t", Count: 1, Options: []string{"bagpipes", "drum"}, Label: "Choose a tool"}
	lang := &choices.LanguageRequirement{ID: "l", Count: 1, Options: []languages.Language{languages.Elvish, languages.Dwarvish}, Label: "Choose a language"}
	instrument := &choices.EquipmentRequirement{ID: choices.EntertainerInstrument, Choose: 1, Label: "Choose your musical instrument",
		GivesToolProficiency: true,
		Options: []choices.EquipmentOption{{ID: "instrument", CategoryChoices: []choices.EquipmentCategoryChoice{{
			Choose: 1, Options: []choices.EquipmentItem{{ID: "bagpipes"}, {ID: "drum"}, {ID: "lute"}},
		}}}}}
	items := func(eq *choices.EquipmentRequirement) []shared.EquipmentID {
		var out []shared.EquipmentID
		for _, o := range eq.Options {
			for _, c := range o.CategoryChoices {
				for _, item := range c.Options {
					out = append(out, item.ID)
				}
			}
		}
		return out
	}
	keep := func() []any {
		return []any{*sk, *extra, *tool, *lang, *instrument, sk.Options[0], tool.Options[0], lang.Options[0], items(instrument)}
	}
	before := keep()
	reqs := &choices.Requirements{
		Skills: sk, AdditionalSkills: []*choices.SkillRequirement{extra},
		Tools: tool, Languages: []*choices.LanguageRequirement{lang},
		Equipment: []*choices.EquipmentRequirement{instrument},
	}
	// The bagpipes are held and a later step picked them too: held, so not
	// offered, so not named as the later step's.
	later := map[string]string{"arcana": "Wizard", "drum": "Bard", "dwarvish": "Bard", "bagpipes": "Bard"}
	handed := reqs.Equipment
	offerHeld(reqs, heldNow{
		skill:    func(x skills.Skill) bool { return x == skills.Stealth },
		tool:     func(x string) bool { return x == "bagpipes" },
		language: func(x languages.Language) bool { return x == languages.Elvish },
		later:    func(_ shared.ChoiceCategory, id string) string { return later[id] },
	})
	s.Equal(before, keep(), "the handed questions are untouched")
	s.NotSame(sk, reqs.Skills)
	s.NotSame(extra, reqs.AdditionalSkills[0])
	s.NotSame(tool, reqs.Tools)
	s.NotSame(lang, reqs.Languages[0])
	s.NotSame(instrument, reqs.Equipment[0])
	s.Same(instrument, handed[0], "the handed list still holds the handed question")
	s.Equal("Choose your musical instrument (you already have the Bagpipes proficiency; Drum is your Bard pick)", reqs.Equipment[0].Label)
	s.Equal([]shared.EquipmentID{"bagpipes", "drum", "lute"}, items(reqs.Equipment[0]),
		"the held instrument is still offered: the pick is the item too")
	s.Equal("Choose a tool (Bagpipes is already yours; Drum is your Bard pick)", reqs.Tools.Label)
}

// fighterGrants makes the Fighter's first level give every tool of
// options as well as what it gives.
func (s *CreationOfferNotesSuite) fighterGrants(options []string) {
	real := s.real
	levelRows.grants = func(class classes.Class, level int) []classes.Grant {
		out := real.grants(class, level)
		if class == classes.Fighter && level == 1 {
			g := classes.Grant{Level: 1}
			for _, o := range options {
				g.ToolProficiencies = append(g.ToolProficiencies, proficiencies.Tool(o))
			}
			out = append(out, g)
		}
		return out
	}
}

// TestARaceQuestionAGrantAnswersWholeIsNotAskedAtAnyDoor: with the Fighter
// giving every tool the Dwarf's question offers, the question is not asked,
// and the race doors judge by that offer: the race is complete with no tool
// picked, and ValidateChoices accepts it. A door reading the race's raw rows
// would still ask for the tool no answer can give.
func (s *CreationOfferNotesSuite) TestARaceQuestionAGrantAnswersWholeIsNotAskedAtAnyDoor() {
	options := choices.GetRaceRequirements(races.Dwarf).Tools.Options
	s.fighterGrants(options)
	s.Require().NoError(s.draft.SetName(&SetNameInput{Name: "Notes"}))
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.Dwarf, SubraceID: races.HillDwarf}))
	s.Require().NoError(s.draft.SetBackground(backgroundFromOffer(s.draft, backgrounds.Acolyte)))
	s.Require().NoError(s.draft.SetClass(classFromOffer(s.draft, classes.Fighter, "")))

	for _, r := range s.draft.RaceRequirements() {
		s.Nil(r.Tools, "every tool the question offers is the Fighter's: it is not asked")
	}
	s.True(s.draft.IsRaceComplete())
	s.NoError(s.draft.ValidateChoices())
}

// TestABackgroundQuestionAGrantAnswersWholeIsNotAskedAtAnyDoor is the same
// for the Outlander's instrument.
func (s *CreationOfferNotesSuite) TestABackgroundQuestionAGrantAnswersWholeIsNotAskedAtAnyDoor() {
	s.fighterGrants(choices.GetBackgroundRequirements(backgrounds.Outlander).Tools.Options)
	s.Require().NoError(s.draft.SetName(&SetNameInput{Name: "Notes"}))
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.Human,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}}}))
	s.Require().NoError(s.draft.SetClass(classFromOffer(s.draft, classes.Fighter, "")))
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Outlander}))

	s.Nil(s.draft.BackgroundRequirements().Tools, "every instrument is the Fighter's: it is not asked")
	s.True(s.draft.IsBackgroundComplete())
	s.NoError(s.draft.ValidateChoices())
}

// TestABackgroundEquipmentQuestionWhoseEveryToolIsHeldIsAskedForTheItem: the
// Guild Artisan's tools are equipment that also give the tool's
// proficiency. With every artisan's tool the Fighter's, the question is
// still asked, every tool still offered, for the pick is the ITEM too
// (Kirk, rpg-project#2077: she keeps the item, the proficiency is not
// doubled); the label says every proficiency is already hers. No content
// reaches this today; the Fighter's row is the test's.
func (s *CreationOfferNotesSuite) TestABackgroundEquipmentQuestionWhoseEveryToolIsHeldIsAskedForTheItem() {
	var artisan []string
	for _, eq := range choices.GetBackgroundRequirements(backgrounds.GuildArtisan).Equipment {
		if !eq.GivesToolProficiency {
			continue
		}
		for _, o := range eq.Options {
			for _, c := range o.CategoryChoices {
				for _, item := range c.Options {
					artisan = append(artisan, string(item.ID))
				}
			}
		}
	}
	s.Require().NotEmpty(artisan)
	s.fighterGrants(artisan)
	s.Require().NoError(s.draft.SetName(&SetNameInput{Name: "Notes"}))
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.Human,
		Choices: RaceChoices{Languages: []languages.Language{languages.Dwarvish}}}))
	s.Require().NoError(s.draft.SetClass(classFromOffer(s.draft, classes.Fighter, "")))
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.GuildArtisan}))

	var asked *choices.EquipmentRequirement
	for _, eq := range s.draft.BackgroundRequirements().Equipment {
		if eq.ID == choices.GuildArtisanTools {
			asked = eq
		}
	}
	s.Require().NotNil(asked, "the question is asked for the item")
	s.Equal("Choose your artisan's tools (you already have every one of these proficiencies)", asked.Label)
	s.Len(asked.Options[0].CategoryChoices[0].Options, len(artisan), "every tool is still offered")
	s.False(s.draft.IsBackgroundComplete(), "the item is asked, so it must be answered")
}

// TestALanguageQuestionSaysALaterStepsPick: a Human's extra language,
// asked beside a Knowledge cleric who already chose Dwarvish and Elvish,
// still offers them and says whose picks they are, with nothing held.
func (s *CreationOfferNotesSuite) TestALanguageQuestionSaysALaterStepsPick() {
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.Human}))
	in := classFromOffer(s.draft, classes.Cleric, classes.KnowledgeDomain)
	for i, sub := range in.Choices.SubclassChoices {
		if sub.Category == shared.ChoiceLanguages {
			in.Choices.SubclassChoices[i].Values = []shared.SelectionID{"dwarvish", "elvish"}
		}
	}
	s.Require().NoError(s.draft.SetClass(in))

	var lang *choices.LanguageRequirement
	for _, r := range s.draft.RaceRequirements() {
		for _, l := range r.Languages {
			lang = l
		}
	}
	s.Require().NotNil(lang)
	s.Contains(languageOptions(lang), languages.Dwarvish, "still offered: the domain is the step to change")
	s.Equal("Choose 1 language (Dwarvish and Elvish are your Knowledge Domain picks)", lang.Label)
}

// TestASkillQuestionSaysALaterStepsPickWithNothingHeld: a Half-Elf with no
// background yet beside a Rogue's picks: nothing is left out, and the
// race's skills still name the Rogue's.
func (s *CreationOfferNotesSuite) TestASkillQuestionSaysALaterStepsPickWithNothingHeld() {
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.HalfElf}))
	s.rogue(skills.Stealth, skills.Acrobatics, skills.Athletics, skills.Deception)

	for _, r := range s.draft.RaceRequirements() {
		if r.Skills != nil {
			s.Nil(r.Skills.Options, "nothing held: any skill, as the rulebook writes it")
			s.Equal("Choose 2 skills (Acrobatics, Athletics, Deception and Stealth are your Rogue picks)", r.Skills.Label)
			return
		}
	}
	s.Fail("the Half-Elf asks for skills")
}

// TestALaterPickAlreadyHeldIsNotNamedAsOffered: an Acolyte gives Insight,
// and a Rogue chose it too. Insight is not offered to the Half-Elf (held),
// so the note names only the Rogue's picks the offer still offers.
func (s *CreationOfferNotesSuite) TestALaterPickAlreadyHeldIsNotNamedAsOffered() {
	s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.HalfElf}))
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Acolyte}))
	s.rogue(skills.Insight, skills.Acrobatics, skills.Athletics, skills.Deception)

	for _, r := range s.draft.RaceRequirements() {
		if r.Skills != nil {
			s.Equal("Choose 2 skills (Insight and Religion are already yours; "+
				"Acrobatics, Athletics and Deception are your Rogue picks)", r.Skills.Label)
			return
		}
	}
	s.Fail("the Half-Elf asks for skills")
}

// TestABackgroundsInstrumentEquipmentSaysTheBardsPicks: the Entertainer's
// instrument is an equipment question whose pick is a tool proficiency,
// the one requirement the background's offer and its judge read; it says
// the Bard's picks as the Outlander's tool question does.
func (s *CreationOfferNotesSuite) TestABackgroundsInstrumentEquipmentSaysTheBardsPicks() {
	picked := s.bard()
	s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Entertainer}))

	var label string
	for _, eq := range s.draft.BackgroundRequirements().Equipment {
		if eq.ID == choices.EntertainerInstrument {
			label = eq.Label
		}
	}
	s.Equal("Choose your musical instrument ("+
		joinAnd(namesOf(shared.ChoiceToolProficiency, toolIDs(picked), func(string) bool { return true }))+
		" are your Bard picks)", label)
	s.Equal("Choose your musical instrument",
		choices.GetBackgroundRequirements(backgrounds.Entertainer).Equipment[0].Label, "the rulebook's question is untouched")
}

// TestABackgroundsArtisanToolsOfferTheRacesPickForTheItem: a Dwarf who
// picked Smith's Tools is still offered them by the Guild Artisan and the
// Folk Hero, and may take them: she keeps the item, and the proficiency is
// held once, not refused as chosen twice (Kirk, rpg-project#2077). The
// label says the proficiency is already hers.
func (s *CreationOfferNotesSuite) TestABackgroundsArtisanToolsOfferTheRacesPickForTheItem() {
	for _, c := range []struct {
		background backgrounds.Background
		question   choices.ChoiceID
	}{{backgrounds.GuildArtisan, choices.GuildArtisanTools}, {backgrounds.FolkHero, choices.FolkHeroArtisanTools}} {
		s.Run(string(c.background), func() {
			s.SetupTest()
			s.Require().NoError(s.draft.SetName(&SetNameInput{Name: "Smith"}))
			s.Require().NoError(s.draft.SetRace(&SetRaceInput{RaceID: races.Dwarf, SubraceID: races.HillDwarf,
				Choices: RaceChoices{Tools: []shared.SelectionID{"smith-tools"}}}))
			s.Require().NoError(s.draft.SetBackground(&SetBackgroundInput{BackgroundID: c.background}))

			var asked *choices.EquipmentRequirement
			for _, eq := range s.draft.BackgroundRequirements().Equipment {
				if eq.ID == c.question {
					asked = eq
				}
			}
			s.Require().NotNil(asked)
			s.Equal("Choose your artisan's tools (you already have the Smith's Tools proficiency)", asked.Label)
			var offered []shared.EquipmentID
			for _, item := range asked.Options[0].CategoryChoices[0].Options {
				offered = append(offered, item.ID)
			}
			s.Contains(offered, shared.EquipmentID("smith-tools"), "the held tool is still offered, for the item")

			in := backgroundFromOffer(s.draft, c.background)
			for i := range in.Choices.Equipment {
				if in.Choices.Equipment[i].ChoiceID == c.question {
					in.Choices.Equipment[i].CategorySelections = []shared.EquipmentID{"smith-tools"}
				}
			}
			s.Require().NoError(s.draft.SetBackground(in))
			s.Require().NoError(s.draft.SetClass(classFromOffer(s.draft, classes.Fighter, "")))
			s.Require().NoError(s.draft.SetAbilityScores(&SetAbilityScoresInput{Scores: shared.AbilityScores{
				abilities.STR: 14, abilities.DEX: 14, abilities.CON: 14, abilities.INT: 14, abilities.WIS: 14, abilities.CHA: 14,
			}, Method: "standard-array"}))
			s.Require().NoError(s.draft.ValidateChoices(), "the repeated tool is not refused: the pick is the item")
			char, err := s.draft.ToCharacter(context.Background(), "smith", events.NewEventBus())
			s.Require().NoError(err)
			data := mustToData(s.T(), char)
			carried := 0
			for _, item := range data.Inventory {
				if item.ID == "smith-tools" {
					carried += item.Quantity
				}
			}
			s.Equal(1, carried, "she keeps the item")
			held := 0
			for _, t := range data.ToolProficiencies {
				if t == "smith-tools" {
					held++
				}
			}
			s.Equal(1, held, "the proficiency is held once")
		})
	}
}

// rogue sets the Rogue with picked as its skills, the first two its
// expertise.
func (s *CreationOfferNotesSuite) rogue(picked ...skills.Skill) {
	in := &SetClassInput{ClassID: classes.Rogue}
	in.Choices.Skills = picked
	in.Choices.Expertise = picked[:2]
	in.Choices.Equipment = firstEquipment(s.draft.classRequirementsFor(classes.Rogue, "").Equipment)
	s.Require().NoError(s.draft.SetClass(in))
}

func toolIDs(ids []shared.SelectionID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}
