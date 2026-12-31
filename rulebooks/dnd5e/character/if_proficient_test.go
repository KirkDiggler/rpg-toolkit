// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
)

// IfProficientSuite holds an equipment option that needs a proficiency
// (rpg-project#2077, ruled by Kirk): the offer shows it, marked unavailable
// with why in a player's words, when the draft does not hold the
// proficiency, whatever would have given it; the judge refuses a pick of
// it in the same words.
type IfProficientSuite struct {
	suite.Suite
}

func TestIfProficientSuite(t *testing.T) { suite.Run(t, new(IfProficientSuite)) }

// cleric is a draft of race (and subrace) with the Acolyte background and
// the cleric's domain, its other answers from the offers.
func (s *IfProficientSuite) cleric(race races.Race, subrace races.Subrace, domain classes.Subclass) *Draft {
	d, err := NewDraft(&DraftConfig{ID: "if-proficient", PlayerID: "player-1"})
	s.Require().NoError(err)
	s.Require().NoError(d.SetName(&SetNameInput{Name: "Pell"}))
	choicesFor := RaceChoices{}
	if race == races.Human {
		choicesFor.Languages = []languages.Language{languages.Dwarvish}
	}
	s.Require().NoError(d.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace, Choices: choicesFor}))
	s.Require().NoError(d.SetRace(&SetRaceInput{RaceID: race, SubraceID: subrace, Choices: raceAnswered(answerFirst, d, choicesFor)}))
	s.Require().NoError(d.SetBackground(backgroundFromOffer(d, backgrounds.Acolyte)))
	s.Require().NoError(d.SetClass(classFromOffer(d, classes.Cleric, domain)))
	return d
}

// option is the offered option id of the class's equipment question id.
func option(reqs *choices.Requirements, id choices.ChoiceID, option choices.OptionID) *choices.EquipmentOption {
	for _, eq := range reqs.Equipment {
		if eq.ID != id {
			continue
		}
		for i := range eq.Options {
			if eq.Options[i].ID == option {
				return &eq.Options[i]
			}
		}
	}
	return nil
}

// A Trickery cleric holds neither martial weapons nor heavy armour: the
// warhammer and the chain mail are offered, named plainly, unavailable,
// each saying what it needs; the mace and the other armour are available.
func (s *IfProficientSuite) TestATrickeryClericSeesTheWarhammerAndChainMailUnavailable() {
	reqs := s.cleric(races.Human, "", classes.TrickeryDomain).ClassRequirements()
	warhammer := option(reqs, choices.ClericWeapons, choices.ClericWeaponWarhammer)
	s.Require().NotNil(warhammer, "the warhammer is offered, not left out")
	s.Equal("Warhammer", warhammer.Label)
	s.Equal("needs Martial Weapons proficiency", warhammer.Unavailable)
	chain := option(reqs, choices.ClericArmor, choices.ClericArmorChainMail)
	s.Require().NotNil(chain)
	s.Equal("Chain mail", chain.Label)
	s.Equal("needs Heavy Armor proficiency", chain.Unavailable)
	s.Empty(option(reqs, choices.ClericWeapons, choices.ClericWeaponMace).Unavailable)
	s.Empty(option(reqs, choices.ClericArmor, choices.ClericArmorScale).Unavailable)
	for _, eq := range reqs.Equipment {
		s.NotContains(eq.Label, "needs", "the reason is on the option, not the question: %q", eq.Label)
	}
}

// A Life cleric holds heavy armour and not martial weapons: the chain
// mail is available and offered once; the warhammer is not.
func (s *IfProficientSuite) TestALifeClericMayTakeChainMailAndNotTheWarhammer() {
	reqs := s.cleric(races.Human, "", classes.LifeDomain).ClassRequirements()
	s.Equal("needs Martial Weapons proficiency", option(reqs, choices.ClericWeapons, choices.ClericWeaponWarhammer).Unavailable)
	s.Empty(option(reqs, choices.ClericArmor, choices.ClericArmorChainMail).Unavailable)
	chainMails := 0
	for _, eq := range reqs.Equipment {
		if eq.ID != choices.ClericArmor {
			continue
		}
		for _, o := range eq.Options {
			for _, item := range o.Items {
				if item.ID == "chain-mail" {
					chainMails++
				}
			}
		}
	}
	s.Equal(1, chainMails, "chain mail is offered once")
}

// Whether she is proficient is asked of what the draft holds, whatever
// gave it: a Dwarf's combat training gives warhammers, so a Dwarf
// Trickery cleric may take the warhammer, which a Human one may not.
func (s *IfProficientSuite) TestADwarfTrickeryClericMayTakeTheWarhammerFromItsTraining() {
	d := s.cleric(races.Dwarf, races.HillDwarf, classes.TrickeryDomain)
	s.Empty(option(d.ClassRequirements(), choices.ClericWeapons, choices.ClericWeaponWarhammer).Unavailable)
	s.Require().NoError(d.SetClass(s.withOption(d, classes.TrickeryDomain, choices.ClericWeapons, choices.ClericWeaponWarhammer)))
	s.NoError(d.ValidateChoices())
	s.True(d.IsClassComplete())
}

// A pick of an unavailable option is refused in the option's words, at
// ValidateChoices and in the class's completeness.
func (s *IfProficientSuite) TestAPickOfAnUnavailableOptionIsRefusedInItsWords() {
	for _, pick := range []struct {
		choice choices.ChoiceID
		option choices.OptionID
		words  string
	}{
		{choices.ClericWeapons, choices.ClericWeaponWarhammer, "Warhammer needs Martial Weapons proficiency"},
		{choices.ClericArmor, choices.ClericArmorChainMail, "Chain mail needs Heavy Armor proficiency"},
	} {
		d := s.cleric(races.Human, "", classes.TrickeryDomain)
		s.Require().NoError(d.SetClass(s.withOption(d, classes.TrickeryDomain, pick.choice, pick.option)))
		err := d.ValidateChoices()
		s.Require().Error(err)
		s.Contains(err.Error(), pick.words)
		s.False(d.IsClassComplete())
	}
}

// withOption is the class answered from the offer, with option taken for
// the equipment question choice.
func (s *IfProficientSuite) withOption(d *Draft, domain classes.Subclass, choice choices.ChoiceID, opt choices.OptionID) *SetClassInput {
	in := classFromOffer(d, classes.Cleric, domain)
	for i := range in.Choices.Equipment {
		if in.Choices.Equipment[i].ChoiceID == choice {
			in.Choices.Equipment[i].OptionID = opt
		}
	}
	return in
}
