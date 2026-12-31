// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// BundlePickWordsSuite: an equipment pick a choice does not offer is
// refused in player words (rpg-project#2022), through the same sentence
// every other refused answer uses: a known item named, an unknown one
// quoted.
type BundlePickWordsSuite struct {
	suite.Suite
}

func TestBundlePickWordsSuite(t *testing.T) {
	suite.Run(t, new(BundlePickWordsSuite))
}

// fighterPicking is SetClass for a fighter whose martial-weapon-and-shield
// bundle picks pick from its category.
func (s *BundlePickWordsSuite) fighterPicking(pick shared.EquipmentID) error {
	draft, err := NewDraft(&DraftConfig{ID: "bundle-pick", PlayerID: "player-1"})
	s.Require().NoError(err)
	return draft.SetClass(&SetClassInput{
		ClassID: classes.Fighter,
		Choices: ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Perception},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{pick},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackExplorer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
}

// Door: SetClass (rpg-api's UpdateClass), a category pick inside a bundle.
func (s *BundlePickWordsSuite) TestABundlePickNotOfferedIsNamed() {
	s.Require().NoError(s.fighterPicking(weapons.Longsword), "a martial weapon is offered")

	err := s.fighterPicking(weapons.Club)
	s.Require().Error(err)
	s.Contains(err.Error(), "Club is not offered")
	s.NotContains(err.Error(), "'club'")

	err = s.fighterPicking("not-a-thing")
	s.Require().Error(err)
	s.Contains(err.Error(), `There is no equipment called "not-a-thing"`)
}

// Door: recordEquipmentChoice, a top-level category pick. No class offers
// one today, so the requirement is built here.
func (s *BundlePickWordsSuite) TestATopLevelCategoryPickOfNoItemIsQuoted() {
	draft, err := NewDraft(&DraftConfig{ID: "category-pick", PlayerID: "player-1"})
	s.Require().NoError(err)
	reqs := &choices.Requirements{EquipmentCategories: []*choices.EquipmentCategoryRequirement{{
		ID: "instrument", Choose: 1, Type: shared.EquipmentTypeTool,
		Categories: []shared.EquipmentCategory{equipment.CategoryMusicalInstruments},
	}}}

	err = draft.recordEquipmentChoice(EquipmentChoiceSelection{
		ChoiceID: "instrument", CategorySelections: []shared.EquipmentID{"not-a-thing"},
	}, reqs, shared.SourceClass)

	s.Require().Error(err)
	s.Contains(err.Error(), `There is no equipment called "not-a-thing"`)
}
