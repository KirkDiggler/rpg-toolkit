// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// SubclassLevelRequirements is what a subclass ADDS to its class's
// questions at one class level: the subclass's own row, level-tagged, the
// same shape a class level's row is ([LevelRequirements]), read at creation
// and at a level-up alike (rpg-project#1949). What a subclass GIVES
// outright (a proficiency, a feature, a status, a domain's spells) is its
// grant row's ([classes.GetSubclassGrants]); what it ASKS is this row. The
// two are the subclass's whole account; there is no third place.
type SubclassLevelRequirements struct {
	LevelRequirements

	// EquipmentOptions are options the subclass adds to its class's
	// equipment questions at this level, by the question's id: the Tempest
	// and War domains' martial weapon and chain mail.
	EquipmentOptions map[ChoiceID][]EquipmentOption
}

// subclassRows is every subclass's rows. A subclass with none asks nothing.
func subclassRows(sub classes.Subclass) []SubclassLevelRequirements {
	switch sub {
	case classes.NatureDomain:
		return []SubclassLevelRequirements{{LevelRequirements: LevelRequirements{Level: 1, Requirements: Requirements{
			AdditionalCantrips: []*CantripRequirement{{
				ID: ClericNatureCantrip, Count: 1,
				Options: spells.Selectable(classCantripOptions[classes.Druid]),
				Label:   "Choose 1 druid cantrip (Nature Domain)",
			}},
			AdditionalSkills: []*SkillRequirement{{
				ID: ClericNatureSkill, Count: 1,
				Options: []skills.Skill{skills.AnimalHandling, skills.Nature, skills.Survival},
				Label:   "Choose 1 Nature Domain skill",
			}},
		}}}}
	case classes.TempestDomain:
		return martialDomainRows("Tempest")
	case classes.WarDomain:
		return martialDomainRows("War")
	case classes.KnowledgeDomain:
		return []SubclassLevelRequirements{{LevelRequirements: LevelRequirements{Level: 1, Requirements: Requirements{
			AdditionalSkills: []*SkillRequirement{{
				ID:          ChoiceID("cleric-knowledge-skills"),
				Proficiency: shared.Expert,
				Count:       2,
				Options:     []skills.Skill{skills.Arcana, skills.History, skills.Nature, skills.Religion},
				Label:       "Choose 2 Knowledge Domain skills (your proficiency bonus is doubled for them)",
			}},
			Languages: []*LanguageRequirement{{
				ID:      ChoiceID("cleric-knowledge-languages"),
				Count:   2,
				Options: languages.Pickable(),
				Label:   "Choose 2 languages (Knowledge Domain)",
			}},
		}}}}
	case classes.Lore:
		// Bonus Proficiencies: any three skills, asked when the college is
		// chosen (rpg-project#1949). Every skill is written out, as the
		// bard's own three are ([bardLevelRequirements]).
		return []SubclassLevelRequirements{{LevelRequirements: LevelRequirements{Level: 3, Requirements: Requirements{
			AdditionalSkills: []*SkillRequirement{{
				ID: BardLoreSkills, Count: 3, Options: skills.List(),
				Label: "Choose 3 skills (College of Lore)",
			}},
		}}}}
	default:
		return nil
	}
}

// martialDomainRows is the Tempest or War domain's row at 1: a martial
// weapon offered beside the cleric's weapons, and chain mail beside its
// armour.
func martialDomainRows(domainName string) []SubclassLevelRequirements {
	domainLabel := strings.ToLower(domainName)
	return []SubclassLevelRequirements{{
		LevelRequirements: LevelRequirements{Level: 1},
		EquipmentOptions: map[ChoiceID][]EquipmentOption{
			ClericWeapons: {{
				ID:    fmt.Sprintf("cleric-weapon-%s", domainLabel),
				Label: fmt.Sprintf("martial weapon (%s Domain)", domainName),
				CategoryChoices: []EquipmentCategoryChoice{{
					Categories: []shared.EquipmentCategory{weapons.CategoryMartialMelee, weapons.CategoryMartialRanged},
					Type:       shared.EquipmentTypeWeapon,
					Choose:     1,
					Label:      "Choose a martial weapon",
				}},
			}},
			ClericArmor: {{
				ID:    fmt.Sprintf("cleric-armor-%s", domainLabel),
				Label: fmt.Sprintf("chain mail (%s Domain)", domainName),
				Items: []EquipmentItem{{ID: armor.ChainMail, Quantity: 1}},
			}},
		},
	}}
}

// subclassRowAt is sub's row at classLevel, or nil.
func subclassRowAt(sub classes.Subclass, classLevel int) *SubclassLevelRequirements {
	for _, row := range subclassRows(sub) {
		if row.Level == classLevel {
			return &row
		}
	}
	return nil
}

// GetSubclassRequirementsGainedAtLevel is what sub asks AT classLevel, its
// row's questions, built fresh so a caller may trim them; nil when the
// subclass asks nothing then. classLevel is the level in the subclass's
// class.
func GetSubclassRequirementsGainedAtLevel(sub classes.Subclass, classLevel int) *Requirements {
	row := subclassRowAt(sub, classLevel)
	if row == nil || len(row.ChoiceIDs()) == 0 {
		return nil
	}
	out := &Requirements{}
	addSubclassQuestions(out, &row.Requirements)
	return out
}

// ApplySubclassRequirements adds what sub asks at classLevel to reqs, its
// class's questions at that level: its own questions after the class's, and
// the options it adds to the class's equipment questions. Everything is
// copied, so the rows are never edited through reqs.
func ApplySubclassRequirements(reqs *Requirements, sub classes.Subclass, classLevel int) {
	row := subclassRowAt(sub, classLevel)
	if reqs == nil || row == nil {
		return
	}
	addSubclassQuestions(reqs, &row.Requirements)
	for reqID, options := range row.EquipmentOptions {
		for i, eq := range reqs.Equipment {
			if eq.ID == reqID {
				reqs.Equipment[i].Options = append(reqs.Equipment[i].Options, cloneEquipmentOptions(options)...)
				break
			}
		}
	}
}

// addSubclassQuestions appends copies of asked's questions to reqs: its
// cantrips, skills, languages, and tools when reqs asks none.
func addSubclassQuestions(reqs, asked *Requirements) {
	for _, req := range asked.AdditionalCantrips {
		clone := *req
		clone.Options = slices.Clone(req.Options)
		reqs.AdditionalCantrips = append(reqs.AdditionalCantrips, &clone)
	}
	for _, req := range asked.AdditionalSkills {
		clone := *req
		clone.Options = slices.Clone(req.Options)
		reqs.AdditionalSkills = append(reqs.AdditionalSkills, &clone)
	}
	for _, req := range asked.Languages {
		clone := *req
		clone.Options = slices.Clone(req.Options)
		reqs.Languages = append(reqs.Languages, &clone)
	}
	if asked.Tools != nil && reqs.Tools == nil {
		clone := *asked.Tools
		reqs.Tools = &clone
	}
}

// cloneEquipmentOptions prevents a requirement-enrichment pass from mutating
// the shared subclass definition used to construct later character choices.
func cloneEquipmentOptions(options []EquipmentOption) []EquipmentOption {
	cloned := make([]EquipmentOption, len(options))
	for i, option := range options {
		cloned[i] = option
		cloned[i].Items = append([]EquipmentItem(nil), option.Items...)
		cloned[i].CategoryChoices = make([]EquipmentCategoryChoice, len(option.CategoryChoices))
		for j, choice := range option.CategoryChoices {
			cloned[i].CategoryChoices[j] = choice
			cloned[i].CategoryChoices[j].Categories = append([]shared.EquipmentCategory(nil), choice.Categories...)
			cloned[i].CategoryChoices[j].Options = append([]EquipmentItem(nil), choice.Options...)
		}
	}
	return cloned
}

// GrantedSpells is every leveled spell sub's grant rows give outright up to
// classLevel, in row order: a cleric domain's spells, always prepared. It
// returns a fresh list.
func GrantedSpells(sub classes.Subclass, classLevel int) []spells.Spell {
	return grantedSpellsOf(sub, classLevel, false)
}

// GrantedCantrips is every cantrip sub's grant rows give outright up to
// classLevel, in row order: the Light domain's light.
func GrantedCantrips(sub classes.Subclass, classLevel int) []spells.Spell {
	return grantedSpellsOf(sub, classLevel, true)
}

// grantedSpellsOf is the spells sub's rows give up to classLevel, the
// cantrips or the leveled spells.
func grantedSpellsOf(sub classes.Subclass, classLevel int, cantrips bool) []spells.Spell {
	var out []spells.Spell
	for _, grant := range classes.GetSubclassGrants(sub) {
		if grant.Level > classLevel {
			continue
		}
		for _, sp := range grant.Spells {
			if (sp.SpellLevel == 0) == cantrips {
				out = append(out, spells.Spell(spellIDOf(sp.Ref)))
			}
		}
	}
	return out
}

// ExcludeGrantedSpellChoices keeps what sub's rows grant outright up to
// classLevel out of the paid spell and cantrip choices in reqs.
func ExcludeGrantedSpellChoices(reqs *Requirements, sub classes.Subclass, classLevel int) {
	if reqs.Spellbook != nil {
		reqs.Spellbook.Options = withoutSpells(reqs.Spellbook.Options, GrantedSpells(sub, classLevel))
	}
	if reqs.Cantrips != nil {
		reqs.Cantrips.Options = withoutSpells(reqs.Cantrips.Options, GrantedCantrips(sub, classLevel))
	}
}

// withoutSpells is options without any of granted, in order, as a new list.
func withoutSpells(options, granted []spells.Spell) []spells.Spell {
	out := make([]spells.Spell, 0, len(options))
	for _, option := range options {
		if !slices.Contains(granted, option) {
			out = append(out, option)
		}
	}
	return out
}
