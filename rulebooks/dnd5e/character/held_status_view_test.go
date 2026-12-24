// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HeldStatusViewSuite pins task M3: the statuses' rows beside the old
// condition rows, making the old view's claims (status_view_test,
// cleric_finalize_test, sheet_owned_items_test) on status refs.
type HeldStatusViewSuite struct{ suite.Suite }

func TestHeldStatusViewSuite(t *testing.T) { suite.Run(t, new(HeldStatusViewSuite)) }

func (s *HeldStatusViewSuite) view(c *Character) *HeldStatusViewOutput {
	out, err := c.HeldStatusView(&HeldStatusViewInput{})
	s.Require().NoError(err)
	s.Require().NotNil(out)
	return out
}

// give appends the rulebook statuses to c's sheet as a giving would.
func (s *HeldStatusViewSuite) give(c *Character, givings ...classes.StatusRef) {
	given, err := giveStatuses(givings)
	s.Require().NoError(err)
	c.statuses = append(c.statuses, given...)
}

func (s *HeldStatusViewSuite) created() map[string]*Character {
	return map[string]*Character{
		"fighter":   newLevel3Fighter(s.T()),
		"rogue":     newLevel3Rogue(s.T()),
		"monk":      newLevel3Monk(s.T()),
		"barbarian": newLevel3Barbarian(s.T()),
	}
}

// One row per held status, in the order held, each named by its status ref.
func (s *HeldStatusViewSuite) TestEveryRowCarriesTheStatusRef() {
	for class, char := range s.created() {
		rows := s.view(char).Statuses
		s.Require().Len(rows, len(char.statuses), class)
		for i, row := range rows {
			s.Equal(status.RefOf(char.statuses[i].ID), row.Ref, class)
			s.Equal("statuses", row.Ref.Type, class)
		}
	}
	fighterRows := s.view(newLevel3Fighter(s.T())).Statuses
	ids := make([]string, len(fighterRows))
	for i, row := range fighterRows {
		ids[i] = row.Ref.ID
	}
	s.ElementsMatch([]string{"fighting_style_defense", "opportunity_attack"}, ids)
}

// Each class's row shows the old condition's name and detail: a status id
// equals its old condition's id.
func (s *HeldStatusViewSuite) TestTitlesEqualTheOldNames() {
	for class, char := range s.created() {
		for _, row := range s.view(char).Statuses {
			display, known := conditions.DisplayFor(core.Ref{Module: refs.Module, Type: refs.TypeConditions, ID: row.Ref.ID})
			s.Require().True(known, "%s %s has an old display", class, row.Ref.ID)
			s.Equal(display.Name, row.Title, "%s %s", class, row.Ref.ID)
			s.Equal(display.Detail, row.Detail, "%s %s", class, row.Ref.ID)
			s.Empty(row.Giver, "%s %s: a granted status has no giver", class, row.Ref.ID)
		}
	}
}

// Sneak Attack is a row with its old name and a detail.
func (s *HeldStatusViewSuite) TestARoguesSneakAttackRow() {
	found := false
	for _, row := range s.view(newLevel3Rogue(s.T())).Statuses {
		if row.Ref.ID == "sneak_attack" {
			found = true
			s.Equal("Sneak Attack", row.Title)
			s.NotEmpty(row.Detail)
		}
	}
	s.True(found, "Sneak Attack must be a row")
}

// A status given by another member names that member; reading the view,
// twice, changes nothing persisted.
func (s *HeldStatusViewSuite) TestTheGiverIsTheSource() {
	char, err := newBarbarianDraft(s.T()).ToCharacter(context.Background(), "status-rows-barbarian", events.NewEventBus())
	s.Require().NoError(err)
	s.give(char, classes.StatusRef{ID: "blessed", With: map[string]any{status.GiverHole: "cleric-ally"}})
	beforeData := mustToData(s.T(), char)
	before, err := json.Marshal(beforeData)
	s.Require().NoError(err)

	for range 2 {
		givers := map[string]string{}
		for _, row := range s.view(char).Statuses {
			givers[row.Ref.ID] = row.Giver
		}
		s.Equal("cleric-ally", givers["blessed"])
		afterData := mustToData(s.T(), char)
		afterData.UpdatedAt = beforeData.UpdatedAt
		after, err := json.Marshal(afterData)
		s.Require().NoError(err)
		s.Equal(before, after, "reading the view must not change the sheet")
	}
}

// Two blesses and a bane keep their givers through a save and a reload.
func (s *HeldStatusViewSuite) TestGiversSurviveAReload() {
	char := newLevel3Fighter(s.T())
	s.give(char,
		classes.StatusRef{ID: "blessed", With: map[string]any{status.GiverHole: "caster-a"}},
		classes.StatusRef{ID: "blessed", With: map[string]any{status.GiverHole: "caster-b"}},
		classes.StatusRef{ID: "baned", With: map[string]any{status.GiverHole: "caster-c"}},
	)
	encoded, err := json.Marshal(mustToData(s.T(), char))
	s.Require().NoError(err)
	var stored Data
	s.Require().NoError(json.Unmarshal(encoded, &stored))
	loaded, err := LoadFromData(context.Background(), &stored, events.NewEventBus())
	s.Require().NoError(err)

	sources := map[string][]string{}
	for _, row := range s.view(loaded).Statuses {
		if row.Giver != "" {
			sources[row.Ref.ID] = append(sources[row.Ref.ID], row.Giver)
		}
	}
	s.Equal([]string{"caster-a", "caster-b"}, sources["blessed"])
	s.Equal([]string{"caster-c"}, sources["baned"])
}

// The armor class the held statuses read off the sheet's facts is the
// number the legacy chain gave: the sheet's own where no status adds to it,
// and 10 + Dexterity + Constitution (barbarian) or Wisdom (monk) under
// Unarmored Defense, unarmored as created.
func (s *HeldStatusViewSuite) TestTheArmorClassAgreesWithTheLegacyChain() {
	for class, char := range s.created() {
		numbers := char.SheetFacts().Numbers
		want := char.SheetFacts().Sheet
		switch class {
		case "barbarian":
			want = 10 + numbers["dex_mod"] + numbers["con_mod"]
		case "monk":
			want = 10 + numbers["dex_mod"] + numbers["wis_mod"]
		default:
			legacy, err := char.EffectiveAC(castOf(context.Background(), char))
			s.Require().NoError(err, class)
			s.Equal(legacy.Total, want, "%s: no status adds to its armor class", class)
		}

		s.Equal(want, s.view(char).Sheet.ArmorClass, class)
	}
	monk := newLevel3Monk(s.T())
	s.Greater(s.view(monk).Sheet.ArmorClass, monk.SheetFacts().Sheet,
		"unarmored defense adds Wisdom: the statuses, not the sheet, give it")
}

// A held status the rulebook does not have fails the whole view, naming it.
func (s *HeldStatusViewSuite) TestAStatusNotTheRulebooksFailsTheView() {
	char := newLevel3Fighter(s.T())
	char.statuses = append(char.statuses, status.Data{ID: "marched-to-the-cells"})

	out, err := char.HeldStatusView(&HeldStatusViewInput{})

	s.Require().Error(err)
	s.Nil(out)
	s.Contains(err.Error(), "marched-to-the-cells")
}

// A character holding nothing has no rows.
func (s *HeldStatusViewSuite) TestHoldingNothingIsNoRows() {
	out := s.view(&Character{id: "bare", equipmentSlots: make(EquipmentSlots)})

	s.Empty(out.Statuses)
}
