// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// cunningHide is the rulebook's own "Cunning Action: Hide" for sheet: the
// option Cunning Action describes (rpg-project#2027), not a hand-built
// description.
func (s *CheckGateTestSuite) cunningHide(sheet *character.Data) *combatActions.Definition {
	created, err := features.CreateFromRef(&features.CreateFromRefInput{
		Ref: refs.Features.CunningAction().String(), Config: json.RawMessage(`{}`), CharacterID: sheet.ID,
	})
	s.Require().NoError(err)
	owner, err := character.LoadFromData(s.ctx, sheet, events.NewEventBus())
	s.Require().NoError(err)
	options, err := created.Feature.(features.DescribesOptions).Options(owner)
	s.Require().NoError(err)
	for _, option := range options {
		if option.Key == "hide" {
			return option.Definition
		}
	}
	s.FailNow("Cunning Action offers no hide option")
	return nil
}

// Door: Resolve with the rulebook's "Cunning Action: Hide". It makes the
// real check, Stealth against the watchers' passive Perception: 12 + 2 = 14
// misses the cleric's 15, gives nothing and still spends the bonus action;
// 15 + 2 = 17 beats both and gives hidden.
func (s *CheckGateTestSuite) TestCunningActionHideMakesTheRealCheck() {
	for _, row := range []struct {
		face   int
		passed bool
	}{{12, false}, {15, true}} {
		cast := s.watched()
		hide := s.cunningHide(cast[0].Character)

		out, err := s.use(hide, allyID, []int{row.face}, nil, cast...)

		s.Require().NoError(err)
		m := s.made(out)
		s.Equal(skills.Stealth, m.Skill)
		s.Equal(row.passed, m.Passed, "face %d", row.face)
		if row.passed {
			s.Contains(heldIDs(out, allyID), "hidden")
		} else {
			s.NotContains(heldIDs(out, allyID), "hidden", "a failed check gives nothing")
		}
		s.Equal(0, sheetOf(out, allyID).ActionEconomy.BonusActionsRemaining, "the bonus action is spent either way")
		s.Equal(1, sheetOf(out, allyID).ActionEconomy.ActionsRemaining, "the action is not")
	}
}

// baseHide is the rulebook's own description of the base Hide, as sheet's
// character answers it (rpg-project#2033): the sheet describes it, not
// this test.
func (s *CheckGateTestSuite) baseHide(sheet *character.Data) *combatActions.Definition {
	owner, err := character.LoadFromData(s.ctx, sheet, events.NewEventBus())
	s.Require().NoError(err)
	hide, described, err := owner.AbilityDefinition(*refs.CombatAbilities.Hide())
	s.Require().NoError(err)
	s.Require().True(described, "the sheet describes its base Hide")
	return hide
}

// Door: Resolve with the base Hide as the sheet describes it. It is the
// path that replaces the activation path's refusal
// (TestTheBaseHideIsRefusedOnTheActivationPath): the same real check as
// Cunning Action's, paid with the action instead of the bonus action.
func (s *CheckGateTestSuite) TestTheDescribedBaseHideMakesTheRealCheck() {
	for _, row := range []struct {
		face   int
		passed bool
	}{{12, false}, {15, true}} {
		cast := s.watched()
		hide := s.baseHide(cast[0].Character)

		out, err := s.use(hide, allyID, []int{row.face}, nil, cast...)

		s.Require().NoError(err)
		m := s.made(out)
		s.Equal(skills.Stealth, m.Skill)
		s.Equal(row.passed, m.Passed, "face %d", row.face)
		if row.passed {
			s.Contains(heldIDs(out, allyID), "hidden")
		} else {
			s.NotContains(heldIDs(out, allyID), "hidden", "a failed check gives nothing")
		}
		s.Equal(0, sheetOf(out, allyID).ActionEconomy.ActionsRemaining, "the action is spent either way")
		s.Equal(1, sheetOf(out, allyID).ActionEconomy.BonusActionsRemaining, "the bonus action is not")
	}
}
