// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// subclass_plays_test.go: the subclass choice offers exactly the subclasses
// that play (rpg-project#2062), derived from the rulebook's data, never from
// a second hand list.
type SubclassPlaysTestSuite struct {
	suite.Suite
}

func TestSubclassPlaysSuite(t *testing.T) {
	suite.Run(t, new(SubclassPlaysTestSuite))
}

// everyClassThatChooses is each class that asks for a subclass, and the
// level that asks.
func everyClassThatChooses() map[classes.Class]int {
	out := map[classes.Class]int{}
	for id, data := range classes.ClassData {
		if data.SubclassLevel > 0 {
			out[id] = data.SubclassLevel
		}
	}
	return out
}

// TestTheChoiceOffersExactlyTheSubclassesThatPlay: for every class, the
// level that asks offers each of the class's subclasses that has
// something to give then (a row at that level, or, for a choice made at
// creation, what creation gives it) and holds back each that has nothing.
// Read from the data itself, so a subclass that gains a row is offered and
// one that loses its last is held back, with no list here to edit.
func (s *SubclassPlaysTestSuite) TestTheChoiceOffersExactlyTheSubclassesThatPlay() {
	for class, level := range everyClassThatChooses() {
		var gives, nothing []classes.Subclass
		for _, sub := range classes.ClassData[class].Subclasses {
			rows := len(classes.GetSubclassGrantsGainedAtLevel(sub, level)) > 0
			atCreation := level == 1 && GetSubclassModifications(sub) != nil
			if rows || atCreation {
				gives = append(gives, sub)
			} else {
				nothing = append(nothing, sub)
			}
		}
		req := GetClassRequirementsGainedAtLevel(class, level).Subclass
		s.Require().NotNil(req, "%s level %d still names its choice", class, level)
		s.ElementsMatch(gives, req.Options, "%s level %d offers what plays", class, level)
		s.ElementsMatch(nothing, req.HeldBack, "%s level %d holds back what does not", class, level)
	}
}

// TestTodaysOfferedSubclasses is the table the data gives today, so a
// change to what is offered is seen as one: the baseline of one 2014
// subclass per class, every cleric domain (each gives at creation), the
// one sorcerous origin, and none for the bard, druid, rogue and wizard.
func (s *SubclassPlaysTestSuite) TestTodaysOfferedSubclasses() {
	want := map[classes.Class][]classes.Subclass{
		classes.Fighter:   {classes.Champion},
		classes.Barbarian: {classes.Berserker},
		classes.Monk:      {classes.OpenHand},
		classes.Sorcerer:  {classes.DraconicBloodline},
		classes.Cleric: {
			classes.LifeDomain, classes.LightDomain, classes.NatureDomain, classes.TempestDomain,
			classes.TrickeryDomain, classes.WarDomain, classes.KnowledgeDomain,
		},
		classes.Bard:   nil,
		classes.Druid:  nil,
		classes.Rogue:  nil,
		classes.Wizard: nil,
	}
	for class, level := range everyClassThatChooses() {
		offered := GetClassRequirementsGainedAtLevel(class, level).Subclass.Options
		s.ElementsMatch(want[class], offered, "%s", class)
	}
	s.Len(everyClassThatChooses(), len(want), "every class that chooses is in the table")
}

// TestAClassWithNothingOfferedIsNotAsked: the bard, druid, rogue and
// wizard have no subclass that plays. The level is not asked a subclass
// (its choice ids leave it out) and the requirement says so in one line.
func (s *SubclassPlaysTestSuite) TestAClassWithNothingOfferedIsNotAsked() {
	for class, words := range map[classes.Class]string{
		classes.Bard:   "Choosing your Bard College is not available yet.",
		classes.Druid:  "Choosing your Druid Circle is not available yet.",
		classes.Rogue:  "Choosing your Roguish Archetype is not available yet.",
		classes.Wizard: "Choosing your Arcane Tradition is not available yet.",
	} {
		data := classes.ClassData[class]
		reqs := GetClassRequirementsGainedAtLevel(class, data.SubclassLevel)
		s.Require().NotNil(reqs.Subclass, "%s", class)
		s.Empty(reqs.Subclass.Options, "%s", class)
		s.NotContains(reqs.ChoiceIDs(), ChoiceID(data.SubclassChoiceID), "%s: not asked", class)
		s.Equal(words, reqs.Subclass.NotAvailable, "%s", class)
		s.Equal(words, SubclassNotAvailable(class), "%s: one function says it", class)
	}
	for _, class := range []classes.Class{classes.Fighter, classes.Cleric, classes.Monk} {
		reqs := GetClassRequirementsGainedAtLevel(class, classes.ClassData[class].SubclassLevel)
		s.Contains(reqs.ChoiceIDs(), ChoiceID(classes.ClassData[class].SubclassChoiceID), "%s: asked", class)
		s.Empty(reqs.Subclass.NotAvailable, "%s", class)
		s.Empty(SubclassNotAvailable(class), "%s", class)
	}
}

// subclassAnswer is an answer to class's subclass choice naming sub.
func subclassAnswer(class classes.Class, sub classes.Subclass) *Submissions {
	return SubmissionsFrom([]ChoiceData{{
		Category: shared.ChoiceSubclass, Source: shared.SourceClass,
		ChoiceID: ChoiceID(classes.ClassData[class].SubclassChoiceID), SubclassSelection: &sub,
	}})
}

// TestAHeldBackSubclassIsNotAvailableYet: the judge that refuses an answer
// the choice did not offer refuses a held-back subclass of this class in
// player words, whether the class offers others (monk) or none (wizard),
// and still says "not offered" of another class's subclass.
func (s *SubclassPlaysTestSuite) TestAHeldBackSubclassIsNotAvailableYet() {
	cases := []struct {
		class classes.Class
		sub   classes.Subclass
		words string
	}{
		{classes.Monk, classes.Shadow, "Way of Shadow is not available yet"},
		{classes.Fighter, classes.BattleMaster, "Battle Master is not available yet"},
		{classes.Wizard, classes.Evocation, "School of Evocation is not available yet"},
		{classes.Monk, classes.Champion, "Champion is not offered"},
		{classes.Wizard, classes.Champion, "Champion is not offered"},
	}
	for _, c := range cases {
		reqs := GetClassRequirementsGainedAtLevel(c.class, classes.ClassData[c.class].SubclassLevel)
		reqs = &Requirements{Subclass: reqs.Subclass}
		result := NewValidator().Validate(reqs, subclassAnswer(c.class, c.sub))
		s.Require().False(result.Valid, "%s %s", c.class, c.sub)
		s.Require().NotEmpty(result.Errors)
		s.Equal(c.words, result.Errors[0].Message, "%s %s", c.class, c.sub)
	}
}

// TestNoAnswerIsOwedWhereNothingIsOffered: a wizard's level 2 with no
// tradition answer is valid; nothing is asked.
func (s *SubclassPlaysTestSuite) TestNoAnswerIsOwedWhereNothingIsOffered() {
	reqs := GetClassRequirementsGainedAtLevel(classes.Wizard, 2)
	result := NewValidator().Validate(&Requirements{Subclass: reqs.Subclass}, SubmissionsFrom(nil))
	s.True(result.Valid, "%v", result.Errors)
}

// TestTheClassTableIsNotEdited: narrowing copies; the class's own list
// still names every subclass it has.
func (s *SubclassPlaysTestSuite) TestTheClassTableIsNotEdited() {
	_ = GetClassRequirementsGainedAtLevel(classes.Monk, 3)
	s.True(slices.Contains(classes.ClassData[classes.Monk].Subclasses, classes.Shadow))
}
