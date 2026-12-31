// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// fighterWithPrimary is SetClass for a fighter whose primary weapons
// choice is answered by primary, every other choice answered as asked.
func (s *BundlePickWordsSuite) fighterWithPrimary(primary EquipmentChoiceSelection) error {
	draft, err := NewDraft(&DraftConfig{ID: "class-answer-words", PlayerID: "player-1"})
	s.Require().NoError(err)
	return draft.SetClass(&SetClassInput{
		ClassID: classes.Fighter,
		Choices: ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Perception},
			Equipment: []EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				primary,
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackExplorer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
}

// Door: SetClass (rpg-api's UpdateClass). Every refusal of an equipment
// answer says what was wrong in a player's words (rpg-project#2038).
func (s *BundlePickWordsSuite) TestEveryEquipmentAnswerRefusalSpeaksPlayerWords() {
	for _, tc := range []struct {
		name    string
		primary EquipmentChoiceSelection
		says    string
	}{
		{"an equipment choice nothing asks",
			EquipmentChoiceSelection{ChoiceID: "zz-choice", OptionID: choices.FighterWeaponMartialShield},
			`There is no equipment choice called "zz-choice"`},
		{"an option the bundle does not hold",
			EquipmentChoiceSelection{ChoiceID: choices.FighterWeaponsPrimary, OptionID: "zz-option"},
			`There is no option "zz-option" in this choice`},
		{"a bundle with no pick",
			EquipmentChoiceSelection{ChoiceID: choices.FighterWeaponsPrimary, OptionID: choices.FighterWeaponMartialShield},
			"A martial weapon and a shield asks you to choose 1, and 0 were chosen"},
		{"a bundle with too many picks",
			EquipmentChoiceSelection{
				ChoiceID: choices.FighterWeaponsPrimary, OptionID: choices.FighterWeaponMartialShield,
				CategorySelections: []shared.EquipmentID{weapons.Longsword, weapons.Warhammer},
			},
			"A martial weapon and a shield asks you to choose 1, and 2 were chosen"},
	} {
		s.Run(tc.name, func() {
			err := s.fighterWithPrimary(tc.primary)
			s.Require().Error(err)
			s.Equal(tc.says, err.Error())
		})
	}
}

// Door: SetClass, a subclass's own choices. A choice the subclass does not
// declare is refused in the words creation gives any answer nothing asked
// for, and one answered twice is said to be.
func (s *BundlePickWordsSuite) TestASubclassChoiceItDoesNotDeclareSpeaksPlayerWords() {
	knowledge := func(subs ...choices.Submission) error {
		draft, err := NewDraft(&DraftConfig{ID: "knowledge-words", PlayerID: "player-1"})
		s.Require().NoError(err)
		return draft.SetClass(&SetClassInput{
			ClassID: classes.Cleric, SubclassID: classes.KnowledgeDomain,
			Choices: ClassChoices{
				Skills:          []skills.Skill{skills.Medicine, skills.Religion},
				Cantrips:        []spells.Spell{spells.SacredFlame, spells.Guidance, spells.Light},
				SubclassChoices: subs,
			},
		})
	}

	err := knowledge(choices.Submission{Category: shared.ChoiceCantrips, ChoiceID: "zz-sub", Values: []shared.SelectionID{spells.FireBolt}})
	s.Require().Error(err)
	s.Equal("Your subclass does not ask you to choose a cantrip", err.Error())

	skillsAnswer := choices.Submission{Category: shared.ChoiceSkills, ChoiceID: "cleric-knowledge-skills",
		Values: []shared.SelectionID{skills.Arcana, skills.History}}
	err = knowledge(skillsAnswer, skillsAnswer)
	s.Require().Error(err)
	s.Equal("Your subclass's choice of a skill is answered twice", err.Error())
}
