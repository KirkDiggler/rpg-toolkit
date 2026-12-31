// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// SavedEquipmentRecordSuite holds a SAVED equipment record to the judge an
// answered one meets (rpg-project#2052): the option's items, exactly, then
// its picks. A record that is not is refused in a player's words, at
// ValidateChoices and again at ToCharacter, and never panics: a panic on
// saved data is a defect of its own.
type SavedEquipmentRecordSuite struct {
	suite.Suite
}

func TestSavedEquipmentRecordSuite(t *testing.T) {
	suite.Run(t, new(SavedEquipmentRecordSuite))
}

// firstSubclass picks the first subclass offered, none when none is.
func firstSubclass(offered []classes.Subclass) classes.Subclass {
	if len(offered) == 0 {
		return ""
	}
	return offered[0]
}

// taking is a whole level-1 draft of class that answered equipment choice
// eq with option, its first picks if it has any.
func (s *SavedEquipmentRecordSuite) taking(class classes.Class, eq choices.ChoiceID, option *choices.EquipmentOption) *Draft {
	draft := levelOneDraftOf(s.T(), class)
	input := levelOneClassInput(s.T(), class, firstSubclass)
	found := false
	for i := range input.Choices.Equipment {
		answer := &input.Choices.Equipment[i]
		if answer.ChoiceID != eq {
			continue
		}
		found = true
		answer.OptionID = option.ID
		answer.CategorySelections = nil
		for _, category := range option.CategoryChoices {
			for _, item := range category.Options[:category.Choose] {
				answer.CategorySelections = append(answer.CategorySelections, item.ID)
			}
		}
	}
	s.Require().True(found, "%s answers %s", class, eq)
	s.Require().NoError(draft.SetClass(input), "%s takes %s", class, option.ID)
	return draft
}

// saved is draft through the JSON storage seam with choice eq's record
// replaced by edit's answer to the record draft holds.
func (s *SavedEquipmentRecordSuite) saved(
	draft *Draft, eq choices.ChoiceID, edit func([]shared.EquipmentID) []shared.EquipmentID,
) *Draft {
	data := draft.ToData()
	found := false
	for i := range data.Choices {
		if data.Choices[i].Category == shared.ChoiceEquipment && data.Choices[i].ChoiceID == eq {
			data.Choices[i].EquipmentSelection = edit(slices.Clone(data.Choices[i].EquipmentSelection))
			found = true
		}
	}
	s.Require().True(found, "the draft records %s", eq)
	raw, err := json.Marshal(data)
	s.Require().NoError(err)
	var persisted DraftData
	s.Require().NoError(json.Unmarshal(raw, &persisted))
	return LoadDraftFromData(&persisted)
}

// refusedAtBothDoors is that draft's ValidateChoices and ToCharacter both
// refuse it in says, neither panicking.
func (s *SavedEquipmentRecordSuite) refusedAtBothDoors(draft *Draft, says string, msgAndArgs ...any) {
	s.Require().NotPanics(func() {
		err := draft.ValidateChoices()
		s.Require().Error(err, msgAndArgs...)
		s.Equal(says, err.Error(), msgAndArgs...)
		s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err), msgAndArgs...)
	}, msgAndArgs...)
	s.Require().NotPanics(func() {
		char, err := draft.ToCharacter(context.Background(), "saved-record", events.NewEventBus())
		s.Require().Error(err, msgAndArgs...)
		s.Equal(says, err.Error(), msgAndArgs...)
		s.Nil(char, msgAndArgs...)
	}, msgAndArgs...)
}

func (s *SavedEquipmentRecordSuite) fighterOption(id choices.OptionID) (choices.ChoiceID, *choices.EquipmentOption) {
	for _, req := range choices.GetClassRequirements(classes.Fighter).Equipment {
		for i := range req.Options {
			if req.Options[i].ID == id {
				return req.ID, &req.Options[i]
			}
		}
	}
	s.FailNow("the fighter has no option " + id)
	return "", nil
}

// Door: ValidateChoices and ToCharacter. A fighter saved as
// [chain-mail, plate, plate] once finalized holding two plate.
func (s *SavedEquipmentRecordSuite) TestExtraIdsAfterAKitWithoutPicksAreRefused() {
	eq, option := s.fighterOption(choices.FighterArmorChainMail)
	draft := s.saved(s.taking(classes.Fighter, eq, option), eq, func(r []shared.EquipmentID) []shared.EquipmentID {
		return append(r, "plate", "plate")
	})
	s.refusedAtBothDoors(draft, "Chain mail is Chain Mail, and this choice holds Chain Mail, Plate Armor, Plate Armor")
}

// Door: ValidateChoices and ToCharacter. A record one item short of its
// kit once passed ValidateChoices and panicked in ToCharacter.
func (s *SavedEquipmentRecordSuite) TestARecordShortOfItsKitIsRefused() {
	eq, option := s.fighterOption(choices.FighterArmorLeather)
	draft := s.saved(s.taking(classes.Fighter, eq, option), eq, func(r []shared.EquipmentID) []shared.EquipmentID {
		return r[:len(r)-1]
	})
	s.refusedAtBothDoors(draft,
		"Leather armor, longbow, and 20 arrows is Leather Armor, Longbow, Arrows (20), and this choice holds Leather Armor, Longbow")
}

// Door: SetClass. An answered bundle is the same record, judged by the
// same judge: picks sent with a kit that takes none are refused in the
// words a saved one is, not dropped.
func (s *SavedEquipmentRecordSuite) TestPicksWithAKitThatTakesNoneAreRefusedAsTheyAreAnswered() {
	draft := levelOneDraftOf(s.T(), classes.Fighter)
	input := levelOneClassInput(s.T(), classes.Fighter, firstSubclass)
	for i := range input.Choices.Equipment {
		if input.Choices.Equipment[i].ChoiceID == choices.FighterArmor {
			input.Choices.Equipment[i].OptionID = choices.FighterArmorChainMail
			input.Choices.Equipment[i].CategorySelections = []shared.EquipmentID{"plate"}
		}
	}
	err := draft.SetClass(input)
	s.Require().Error(err)
	s.Equal("Chain mail is Chain Mail, and this choice holds Chain Mail, Plate Armor", err.Error())
	s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(err))
}

// Door: ValidateChoices and ToCharacter, every class's every kit. The
// record as answered finalizes; one short of it, one longer, and one
// with its first item swapped are each refused, and none panics.
func (s *SavedEquipmentRecordSuite) TestEveryKitIsJudgedWhole() {
	for class := range classes.ClassData {
		reqs := choices.GetClassRequirements(class)
		if reqs.Subclass != nil && len(reqs.Subclass.Options) > 0 {
			reqs = choices.GetClassRequirementsWithSubclass(class, 1, reqs.Subclass.Options[0])
		}
		for _, req := range reqs.Equipment {
			for i := range req.Options {
				option := &req.Options[i]
				if option.ID == choices.ClericWeaponWarhammer {
					// A warhammer needs a proficiency the first domain
					// does not give; that refusal is not the record's.
					continue
				}
				good := s.taking(class, req.ID, option)
				s.Require().NotPanics(func() {
					_, err := good.ToCharacter(context.Background(), "good", events.NewEventBus())
					s.Require().NoError(err, "%s %s as answered", class, option.ID)
				})

				edits := map[string]func([]shared.EquipmentID) []shared.EquipmentID{
					"one short":  func(r []shared.EquipmentID) []shared.EquipmentID { return r[:len(r)-1] },
					"one longer": func(r []shared.EquipmentID) []shared.EquipmentID { return append(r, "dagger") },
				}
				if len(option.Items) > 0 {
					edits["first item swapped"] = func(r []shared.EquipmentID) []shared.EquipmentID {
						r[0] = "plate"
						return r
					}
				}
				for name, edit := range edits {
					draft := s.saved(s.taking(class, req.ID, option), req.ID, edit)
					s.Require().NotPanics(func() {
						verr := draft.ValidateChoices()
						s.Require().Error(verr, "%s %s %s", class, option.ID, name)
						s.Equal(rpgerr.CodeInvalidArgument, rpgerr.GetCode(verr), "%s %s %s", class, option.ID, name)
						_, err := draft.ToCharacter(context.Background(), "saved", events.NewEventBus())
						s.Require().Error(err, "%s %s %s", class, option.ID, name)
						s.Equal(verr.Error(), err.Error(), "%s %s %s", class, option.ID, name)
					}, "%s %s %s", class, option.ID, name)
				}
			}
		}
	}
}

// Door: compileInventory, the line that materializes a record. It does not
// trust that ValidateChoices ran: a record it cannot materialize is an
// error, never a panic.
func (s *SavedEquipmentRecordSuite) TestInventoryRefusesARecordItCannotMaterialize() {
	eq, option := s.fighterOption(choices.FighterArmorLeather)
	for _, tc := range []struct {
		name string
		edit func(*choices.ChoiceData)
		says string
	}{
		{"short of its kit", func(c *choices.ChoiceData) { c.EquipmentSelection = c.EquipmentSelection[:1] },
			"Leather armor, longbow, and 20 arrows is Leather Armor, Longbow, Arrows (20), and this choice holds Leather Armor"},
		{"an id nobody knows", func(c *choices.ChoiceData) { c.EquipmentSelection[2] = "zz-item" },
			`Leather armor, longbow, and 20 arrows is Leather Armor, Longbow, Arrows (20), and this choice holds Leather Armor, Longbow, "zz-item"`},
		{"an option the choice does not hold", func(c *choices.ChoiceData) { c.OptionID = "zz-option" },
			`There is no option "zz-option" in this choice`},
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
	}
}

// Door: materializeEquipmentOption, handed picks no judge has seen. A pick
// no catalogue resolves is an error, never a panic or a silent gap.
func (s *SavedEquipmentRecordSuite) TestMaterializingAnUnknownPickIsAnError() {
	_, option := s.fighterOption(choices.FighterWeaponMartialShield)
	s.Require().NotPanics(func() {
		items, err := materializeEquipmentOption(option, []shared.EquipmentID{"zz-item"})
		s.Require().Error(err)
		s.Equal("invalid equipment ID in stored choices: zz-item", err.Error())
		s.Equal(rpgerr.CodeNotFound, rpgerr.GetCode(err))
		s.Nil(items)
	})
}
