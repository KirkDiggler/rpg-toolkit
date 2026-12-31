// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// --- rpg-project#2052, review 6571184550: a record is asked by its OWN source ---

// resaved is draft through the JSON storage seam with every recorded
// choice that match picks re-saved under source to, and edit, when given,
// applied to it too.
func (s *SavedEquipmentRecordSuite) resaved(
	draft *Draft, match func(choices.ChoiceData) bool, to shared.ChoiceSource, edit func(*choices.ChoiceData),
) *Draft {
	data := draft.ToData()
	found := false
	for i := range data.Choices {
		if match(data.Choices[i]) {
			data.Choices[i].Source = to
			if edit != nil {
				edit(&data.Choices[i])
			}
			found = true
		}
	}
	s.Require().True(found, "the draft records the choice")
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	var persisted DraftData
	s.Require().NoError(json.Unmarshal(raw, &persisted))
	return LoadDraftFromData(&persisted)
}

// byID matches the recorded choice called id.
func byID(id choices.ChoiceID) func(choices.ChoiceData) bool {
	return func(c choices.ChoiceData) bool { return c.ChoiceID == id }
}

// byCategory matches every recorded choice of category from source.
func byCategory(source shared.ChoiceSource, category shared.ChoiceCategory) func(choices.ChoiceData) bool {
	return func(c choices.ChoiceData) bool { return c.Source == source && c.Category == category }
}

// Doors: ValidateChoices and ToCharacter. A fighter's armor record re-saved
// under the background was never judged, and finalized with no armor; on
// main it gave the record's items unjudged. Its background asks for no
// such choice, and it is refused in those words.
func (s *SavedEquipmentRecordSuite) TestAClassRecordSavedUnderTheBackgroundIsRefused() {
	eq, option := s.fighterOption(choices.FighterArmorChainMail)
	as := s.resaved(s.taking(classes.Fighter, eq, option), byID(eq), shared.SourceBackground, nil)
	s.refusedAtBothDoors(as, "Your background does not ask you to choose equipment: Chain Mail")

	extra := s.resaved(s.taking(classes.Fighter, eq, option), byID(eq), shared.SourceBackground, func(c *choices.ChoiceData) {
		c.EquipmentSelection = append(c.EquipmentSelection, "plate", "plate")
	})
	s.refusedAtBothDoors(extra, "Your background does not ask you to choose equipment: Chain Mail, Plate Armor, Plate Armor")
}

// Doors: ValidateChoices and ToCharacter. The other way: a Folk Hero's
// artisan's tools re-saved under the class lost the tools and the tool
// proficiency they give.
func (s *SavedEquipmentRecordSuite) TestABackgroundRecordSavedUnderTheClassIsRefused() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	s.Require().NoError(draft.SetBackground(&SetBackgroundInput{
		BackgroundID: backgrounds.FolkHero,
		Choices: BackgroundChoices{Equipment: []EquipmentChoiceSelection{{
			ChoiceID: choices.FolkHeroArtisanTools, OptionID: shared.SelectionID(choices.FolkHeroToolsChoice),
			CategorySelections: []shared.EquipmentID{"smith-tools"},
		}}},
	}))

	s.refusedAtBothDoors(s.resaved(draft, byID(choices.FolkHeroArtisanTools), shared.SourceClass, nil),
		"Your class does not ask you to choose equipment: Smith's Tools")
}

// Doors: ValidateChoices and ToCharacter. A Knowledge cleric's domain
// skills re-saved under the class were accepted and lost their expertise:
// only a subclass's skill record doubles.
func (s *SavedEquipmentRecordSuite) TestASubclassRecordSavedUnderTheClassIsRefused() {
	draft := levelOneDraftAs(s.T(), classes.Cleric, func([]classes.Subclass) classes.Subclass { return "" })
	input := levelOneClassInput(s.T(), classes.Cleric, func([]classes.Subclass) classes.Subclass { return classes.KnowledgeDomain })
	input.Choices.SubclassChoices = knowledgeChoices()
	s.Require().NoError(draft.SetClass(input))

	s.refusedAtBothDoors(s.resaved(draft, byID("cleric-knowledge-skills"), shared.SourceClass, nil),
		"Your class does not ask you to choose a skill: Arcana, History")
}

// Doors: ValidateChoices and ToCharacter. Every other kind re-saved under
// a source that does not ask for it was accepted and changed nothing on the
// character: still a record its own source never asked, and refused the
// same way.
func (s *SavedEquipmentRecordSuite) TestEveryKindIsAskedByItsOwnSource() {
	rogue := func() *Draft { return newRogueDraft(s.T()) }
	outlander := func() *Draft {
		draft := levelOneDraftOf(s.T(), classes.Fighter)
		s.Require().NoError(draft.SetBackground(&SetBackgroundInput{
			BackgroundID: backgrounds.Outlander,
			Choices:      BackgroundChoices{Tools: []shared.SelectionID{"lute"}},
		}))
		return draft
	}
	for _, tc := range []struct {
		name  string
		draft func() *Draft
		match func(choices.ChoiceData) bool
		to    shared.ChoiceSource
		says  string
	}{
		{"skills, class to background", func() *Draft { return levelOneDraftOf(s.T(), classes.Fighter) },
			byCategory(shared.SourceClass, shared.ChoiceSkills), shared.SourceBackground,
			"Your background does not ask you to choose a skill: Acrobatics, Animal Handling"},
		{"fighting style, class to race", func() *Draft { return levelOneDraftOf(s.T(), classes.Fighter) },
			byCategory(shared.SourceClass, shared.ChoiceFightingStyle), shared.SourceRace,
			"Your race does not ask you to choose a fighting style: Archery"},
		{"language, race to class", func() *Draft { return levelOneDraftOf(s.T(), classes.Fighter) },
			byCategory(shared.SourceRace, shared.ChoiceLanguages), shared.SourceClass,
			"Your class does not ask you to choose a language: Dwarvish"},
		{"tool, background to class", outlander,
			byCategory(shared.SourceBackground, shared.ChoiceToolProficiency), shared.SourceClass,
			"Your class does not ask you to choose a tool: Lute"},
		{"expertise, class to subclass", rogue,
			byCategory(shared.SourceClass, shared.ChoiceExpertise), shared.SourceSubclass,
			"Your subclass does not ask you to choose expertise: Stealth, Perception"},
		{"cantrips, class to background", func() *Draft { return levelOneDraftOf(s.T(), classes.Wizard) },
			byCategory(shared.SourceClass, shared.ChoiceCantrips), shared.SourceBackground,
			"Your background does not ask you to choose a cantrip: Fire Bolt, Ray of Frost, Shocking Grasp"},
		{"skills, class to no source", func() *Draft { return levelOneDraftOf(s.T(), classes.Fighter) },
			byCategory(shared.SourceClass, shared.ChoiceSkills), "",
			"Nothing here does not ask you to choose a skill: Acrobatics, Animal Handling"},
	} {
		s.refusedAtBothDoors(s.resaved(tc.draft(), tc.match, tc.to, nil), tc.says, tc.name)
	}
}

// Doors: ValidateChoices and ToCharacter. The race and its subrace ask
// together: the toolkit records the High Elf's language under the race, so
// a race answer saved under the subrace, or a subrace's under the race, is
// still asked.
func (s *SavedEquipmentRecordSuite) TestTheRaceAndItsSubraceAskTogether() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.Elf, SubraceID: races.HighElf, Choices: RaceChoices{
		Languages: []languages.Language{languages.Dwarvish},
	}}))
	as := s.resaved(draft, byCategory(shared.SourceRace, shared.ChoiceLanguages), shared.SourceSubrace, nil)

	s.Require().NoError(as.ValidateChoices())
	_, err := as.ToCharacter(context.Background(), "high-elf", events.NewEventBus())
	s.Require().NoError(err)
}

// Door: compileInventory. A record no equipment requirement of its source
// asks is the refusal ValidateChoices gives, returned, never skipped: the
// fighter's armor under the background, and an armor record carrying the
// class's skills choice id, which the class asks for, but not as equipment.
func (s *SavedEquipmentRecordSuite) TestInventoryRefusesARecordItsSourceDoesNotAsk() {
	eq, option := s.fighterOption(choices.FighterArmorChainMail)
	skillsID := choices.GetClassRequirements(classes.Fighter).Skills.ID
	for _, tc := range []struct {
		name string
		edit func(*choices.ChoiceData)
		says string
	}{
		{"under the background", func(c *choices.ChoiceData) { c.Source = shared.SourceBackground },
			"Your background does not ask you to choose equipment: Chain Mail"},
		{"under a skills choice's id", func(c *choices.ChoiceData) { c.ChoiceID = skillsID },
			"Your class does not ask you to choose equipment: Chain Mail"},
	} {
		draft := s.taking(classes.Fighter, eq, option)
		for i := range draft.choices {
			if draft.choices[i].ChoiceID == eq {
				tc.edit(&draft.choices[i])
			}
		}
		s.Require().NotPanics(func() {
			_, err := draft.compileInventory(nil)
			s.Require().Error(err, tc.name)
			s.Equal(tc.says, err.Error(), tc.name)
			s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err), tc.name)
		}, tc.name)

		err := draft.ValidateChoices()
		s.Require().Error(err, tc.name)
		s.Equal(tc.says, err.Error(), tc.name)
	}
}
