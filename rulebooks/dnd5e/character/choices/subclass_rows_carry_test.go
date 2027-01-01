// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// SubclassRowsCarrySuite holds a subclass's row to what its readers apply
// (rpg-project#1949): a row is a whole Requirements, so a field the merge
// does not carry would be dropped at creation without a word. Every field
// is carried or refused, in words, in one place.
type SubclassRowsCarrySuite struct{ suite.Suite }

func TestSubclassRowsCarrySuite(t *testing.T) { suite.Run(t, new(SubclassRowsCarrySuite)) }

// Every field of Requirements is carried or refused, never both and never
// neither: a field added to Requirements fails here until someone says
// which.
func (s *SubclassRowsCarrySuite) TestEveryRequirementsFieldIsCarriedOrRefused() {
	t := reflect.TypeOf(Requirements{})
	seen := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		name := t.Field(i).Name
		seen[name] = true
		_, refused := subclassRefused[name]
		s.True(subclassCarried[name] != refused, "%s is carried or refused by a subclass row, exactly one", name)
	}
	for name := range subclassCarried {
		s.True(seen[name], "carried %s is a field of Requirements", name)
	}
	for name := range subclassRefused {
		s.True(seen[name], "refused %s is a field of Requirements", name)
	}
}

// Every rulebook subclass row carries only what its readers apply.
func (s *SubclassRowsCarrySuite) TestEverySubclassRowCarriesOnlyWhatItsReadersApply() {
	for class := range classes.ClassData {
		for _, sub := range classes.Subclasses(class) {
			for _, row := range subclassRows(sub) {
				s.NoError(checkSubclassRow(sub, row))
			}
		}
	}
}

// A row asking in a field no reader applies is refused in words naming the
// subclass, the level and the field.
func (s *SubclassRowsCarrySuite) TestARowAskingWhatNoReaderAppliesIsRefused() {
	for field, row := range map[string]Requirements{
		"Expertise":     {Expertise: &ExpertiseRequirement{ID: "x", Count: 1}},
		"Tools":         {Tools: &ToolRequirement{ID: "x", Count: 1}},
		"Skills":        {Skills: &SkillRequirement{ID: "x", Count: 1}},
		"FightingStyle": {FightingStyle: &FightingStyleRequirement{ID: "x"}},
		"Equipment":     {Equipment: []*EquipmentRequirement{{ID: "x"}}},
	} {
		err := checkSubclassRow(classes.Lore, SubclassLevelRequirements{LevelRequirements: LevelRequirements{Level: 3, Requirements: row}})
		s.Require().Error(err, field)
		s.Contains(err.Error(), "lore's row at level 3 asks "+field+", which a subclass row cannot carry", field)
	}
}

// What a row may carry, the merge carries: every carried field set on a row
// arrives on its class's questions.
func (s *SubclassRowsCarrySuite) TestEveryCarriedFieldIsMerged() {
	asked := &Requirements{
		AdditionalCantrips: []*CantripRequirement{{ID: "c", Count: 1, Options: []spells.Spell{spells.Light}}},
		AdditionalSkills:   []*SkillRequirement{{ID: "s", Count: 1, Options: []skills.Skill{skills.Arcana}}},
		Languages:          []*LanguageRequirement{{ID: "l", Count: 1, Options: []languages.Language{languages.Elvish}}},
	}
	got := &Requirements{}
	addSubclassQuestions(got, asked)
	v, want := reflect.ValueOf(*got), reflect.ValueOf(*asked)
	for name := range subclassCarried {
		s.False(want.FieldByName(name).IsZero(), "the test sets %s", name)
		s.Equal(want.FieldByName(name).Interface(), v.FieldByName(name).Interface(), "%s is merged", name)
	}
}
