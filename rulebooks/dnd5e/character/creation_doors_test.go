// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// Every creation door asks one judge of a proficiency chosen twice
// ([Draft.duplicate]), as Advance's doors ask one. A door a future check
// skips is caught here: the doors are walked for one duplicate draft, in
// every order the steps can be set, and must agree.

// stealthTwice is a human rogue choosing Stealth: the Criminal background
// gives it too.
var stealthTwice = []skills.Skill{skills.Stealth, skills.Perception, skills.Investigation, skills.Acrobatics}

// doorsSay is what each creation door says of draft: the words it refuses
// with, or "" when it accepts.
func (s *ProficiencyTwiceSuite) doorsSay(draft *Draft) map[string]string {
	said := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}
	words := ""
	if dup := draft.duplicate(); dup != nil {
		words = dup.err.Error()
	}
	complete := func(done bool) string {
		if done {
			return ""
		}
		return words
	}
	_, finalized := draft.ToCharacter(s.ctx, "doors", events.NewEventBus())
	return map[string]string{
		"ValidateChoices": said(draft.ValidateChoices()),
		"IsClassComplete": complete(draft.IsClassComplete()),
		"Progress":        complete(draft.Progress().Has(ProgressClass)),
		"ToCharacter":     said(finalized),
	}
}

// agreeOn is the doors all saying words.
func agreeOn(words string) map[string]string {
	return map[string]string{"ValidateChoices": words, "IsClassComplete": words, "Progress": words, "ToCharacter": words}
}

// TestEveryCreationDoorAgreesOnADuplicateInEveryOrder walks the doors for
// the class's Stealth beside a Criminal background:
//   - background, then class: the class's offer already leaves Stealth
//     out and says why; a class set with it anyway is recorded, and every
//     door refuses in the same words;
//   - class, then background: the class was complete; the background makes
//     it incomplete, in the same words, never a silent drop;
//   - the background changed again: the duplicate is gone and every door
//     accepts.
//
// No setter refuses for a duplicate, in either order: the step the answer
// belongs to is what goes incomplete, so the order the steps were set in
// never changes what the player is told.
func (s *ProficiencyTwiceSuite) TestEveryCreationDoorAgreesOnADuplicateInEveryOrder() {
	words := "Stealth is already yours from Criminal; choose another"

	backgroundFirst := rogueOf(s.T(), criminal, stealthTwice)
	s.Equal(agreeOn(words), s.doorsSay(backgroundFirst), "background, then class")

	classFirst := rogueOf(s.T(), hermit, stealthTwice)
	s.Equal(agreeOn(""), s.doorsSay(classFirst), "precondition: a Hermit gives no Stealth")
	s.Require().NoError(classFirst.SetBackground(criminal), "a background is never refused for the class's pick")
	s.Equal(agreeOn(words), s.doorsSay(classFirst), "class, then background")

	s.Require().NoError(classFirst.SetBackground(hermit))
	s.Equal(agreeOn(""), s.doorsSay(classFirst), "the background changed again")
}

// TestTheClassOfferLeavesOutWhatTheDraftHas: asked with a Criminal
// background, the class's skill offer leaves Stealth out and says why; its
// count stays, for enough are left. Asked before any background, it is the
// class's whole list.
func (s *ProficiencyTwiceSuite) TestTheClassOfferLeavesOutWhatTheDraftHas() {
	draft, err := NewDraft(&DraftConfig{ID: "offer", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetClass(&SetClassInput{ClassID: classes.Rogue, Choices: ClassChoices{Skills: freeFour}}))
	whole := choices.GetClassRequirements(classes.Rogue).Skills
	s.Equal(whole, draft.ClassRequirements().Skills, "no background yet: the whole list")

	s.Require().NoError(draft.SetBackground(criminal))
	offered := draft.ClassRequirements().Skills
	s.NotContains(offered.Options, skills.Stealth)
	s.NotContains(offered.Options, skills.Deception)
	s.Len(offered.Options, len(whole.Options)-2)
	s.Equal(whole.Count, offered.Count)
	s.Equal(whole.Label+" (Deception and Stealth are already yours)", offered.Label)
}

// TestTheRaceOfferLeavesOutWhatTheBackgroundGives: a half-elf's two free
// skills, asked beside a Criminal background, leave out its two.
func (s *ProficiencyTwiceSuite) TestTheRaceOfferLeavesOutWhatTheBackgroundGives() {
	draft, err := NewDraft(&DraftConfig{ID: "offer", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(draft.SetRace(&SetRaceInput{RaceID: races.HalfElf, Choices: RaceChoices{
		Skills: []skills.Skill{skills.Athletics, skills.Insight}, Languages: []languages.Language{languages.Dwarvish},
	}}))
	s.Require().NoError(draft.SetBackground(criminal))
	var asked *choices.SkillRequirement
	for _, reqs := range draft.RaceRequirements() {
		if reqs.Skills != nil {
			asked = reqs.Skills
		}
	}
	s.Require().NotNil(asked)
	s.NotContains(asked.Options, skills.Stealth)
	s.NotContains(asked.Options, skills.Deception)
	s.Contains(asked.Label, "(Deception and Stealth are already yours)")
}

// TestTheBackgroundOfferLeavesOutWhatTheClassChose: an Outlander's
// instrument, asked of a bard who chose a lute, a flute and a drum, leaves
// those three out and says why; a Criminal's gaming set, which nothing
// else chose, is offered whole.
func (s *ProficiencyTwiceSuite) TestTheBackgroundOfferLeavesOutWhatTheClassChose() {
	bard := newBardDraft(s.T(), 16)
	s.Require().NoError(bard.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.Outlander}))
	asked := bard.BackgroundRequirements().Tools
	for _, chosen := range []shared.SelectionID{"lute", "flute", "drum"} {
		s.NotContains(asked.Options, chosen)
	}
	s.Contains(asked.Label, "(Drum, Flute and Lute are already yours)")

	draft := rogueOf(s.T(), criminal, freeFour)
	whole := choices.GetBackgroundRequirements(backgrounds.Criminal).Tools
	s.Equal(whole, draft.BackgroundRequirements().Tools, "nothing else chose a gaming set")
	s.Nil((&Draft{}).BackgroundRequirements())
	s.Nil((&Draft{}).ClassRequirements())
	s.Nil((&Draft{}).RaceRequirements())
}

// An Entertainer's, Folk Hero's or Guild Artisan's equipment pick makes a
// tool proficiency, so it counts as chosen: a monk choosing the same tool
// is refused, naming both. Each of the three is pinned (the Entertainer in
// TestAnInstrumentPickedTwiceIsRefused).
func (s *ProficiencyTwiceSuite) TestAnArtisansToolPickedTwiceIsRefused() {
	for name, pick := range map[string]*SetBackgroundInput{
		"Folk Hero": {BackgroundID: backgrounds.FolkHero, Choices: BackgroundChoices{Equipment: []EquipmentChoiceSelection{{
			ChoiceID: choices.FolkHeroArtisanTools, OptionID: choices.FolkHeroToolsChoice, CategorySelections: []shared.EquipmentID{"brewer-supplies"},
		}}}},
		"Guild Artisan": {BackgroundID: backgrounds.GuildArtisan, Choices: BackgroundChoices{Equipment: []EquipmentChoiceSelection{{
			ChoiceID: choices.GuildArtisanTools, OptionID: choices.GuildArtisanToolsChoice, CategorySelections: []shared.EquipmentID{"brewer-supplies"},
		}}}},
	} {
		draft := newMonkDraft(s.T())
		s.Require().NoError(draft.SetBackground(pick))
		s.EqualError(draft.ValidateChoices(), "Brewer's Supplies is chosen twice ("+name+" and Monk); choose another", name)
	}
}

// When every option a level offers is held, the level asks nothing of that
// kind: two of {Athletics, History} from a fighter holding both is no
// question at all, and the level is taken with no answer for it.
func (s *ProficiencyTwiceSuite) TestALevelWhoseEveryOptionIsHeldAsksNothing() {
	s.fighterTwoAsks(func() *choices.Requirements {
		return &choices.Requirements{Skills: &choices.SkillRequirement{
			ID: "test-two", Count: 2, Options: []skills.Skill{skills.Athletics, skills.History}, Label: "Choose 2 skills",
		}}
	})
	char := s.finalized(newFighterDraft(s.T()))

	s.Nil(char.NextLevelRequirements().Skills, "nothing left to choose is not asked")
	_, err := char.Advance(s.ctx, &AdvanceInput{ClassID: classes.Fighter, HitPointMethod: HitPointMethodAverage})
	s.Require().NoError(err)
	s.Equal(2, char.GetLevel())
}

// The step that owns a duplicate is the one that goes incomplete, whatever
// was set last: a half-elf's own pick of Stealth beside a Criminal
// background leaves the race incomplete; a Folk Hero's smith's tools pick
// beside a dwarf's own leaves the background incomplete. The other steps
// stay complete, and every door says the same words.
func (s *ProficiencyTwiceSuite) TestTheStepThatOwnsADuplicateIsTheOneIncomplete() {
	halfElf := rogueOf(s.T(), criminal, freeFour)
	s.Require().NoError(halfElf.SetRace(&SetRaceInput{RaceID: races.HalfElf, Choices: RaceChoices{
		Skills: []skills.Skill{skills.Stealth, skills.Athletics}, Languages: []languages.Language{languages.Dwarvish},
	}}))
	s.False(halfElf.IsRaceComplete())
	s.False(halfElf.Progress().Has(ProgressRace))
	s.True(halfElf.IsClassComplete())
	s.True(halfElf.IsBackgroundComplete())
	s.EqualError(halfElf.ValidateChoices(), "Stealth is already yours from Criminal; choose another")

	dwarf := rogueOf(s.T(), hermit, freeFour)
	s.Require().NoError(dwarf.SetRace(&SetRaceInput{RaceID: races.Dwarf, SubraceID: races.HillDwarf, Choices: RaceChoices{
		Tools: []shared.SelectionID{"smith-tools"},
	}}))
	s.Require().NoError(dwarf.SetBackground(&SetBackgroundInput{BackgroundID: backgrounds.FolkHero, Choices: BackgroundChoices{
		Equipment: []EquipmentChoiceSelection{{
			ChoiceID: choices.FolkHeroArtisanTools, OptionID: choices.FolkHeroToolsChoice, CategorySelections: []shared.EquipmentID{"smith-tools"},
		}},
	}}))
	s.False(dwarf.IsBackgroundComplete())
	s.False(dwarf.Progress().Has(ProgressBackground))
	s.True(dwarf.IsRaceComplete())
	s.True(dwarf.IsClassComplete())
	s.EqualError(dwarf.ValidateChoices(), "Smith's Tools is chosen twice (Dwarf and Folk Hero); choose another")
}

// A domain's language pick of one the race speaks is refused by the one
// judge, naming the race: a human Knowledge cleric picking Common.
func (s *ProficiencyTwiceSuite) TestADomainLanguageTheRaceSpeaksIsRefused() {
	draft := clericOf(s.T(), classes.KnowledgeDomain, []choices.Submission{
		{Category: shared.ChoiceSkills, ChoiceID: "cleric-knowledge-skills", Values: []shared.SelectionID{skills.Arcana, skills.History}},
		{Category: shared.ChoiceLanguages, ChoiceID: "cleric-knowledge-languages", Values: []shared.SelectionID{languages.Common, languages.Gnomish}},
	})
	s.EqualError(draft.ValidateChoices(), "Common is already yours from Human; choose another")
	s.False(draft.IsClassComplete())
}
