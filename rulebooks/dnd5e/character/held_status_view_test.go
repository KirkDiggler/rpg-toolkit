// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// HeldStatusViewSuite makes the old condition rows' claims (status_view_test,
// cleric_finalize_test, sheet_owned_items_test) on the statuses' new rows:
// each row named by status.RefOf, its title and detail the status's own, its
// source member the status's giver.
type HeldStatusViewSuite struct{ suite.Suite }

func TestHeldStatusViewSuite(t *testing.T) { suite.Run(t, new(HeldStatusViewSuite)) }

func (s *HeldStatusViewSuite) rows(c *Character) []HeldStatusView {
	out, err := c.HeldStatusView(&HeldStatusViewInput{})
	s.Require().NoError(err)
	s.Require().NotNil(out)
	return out.Statuses
}

// give appends the rulebook statuses to c's sheet as a giving would.
func (s *HeldStatusViewSuite) give(c *Character, givings ...classes.StatusRef) {
	given, err := giveStatuses(givings)
	s.Require().NoError(err)
	c.statuses = append(c.statuses, given...)
}

func statusRefString(id string) string { return status.RefOf(id).String() }

func rowRefs(rows []HeldStatusView) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = row.Ref.String()
	}
	return out
}

// A created fighter's rows: its fighting style and the free opportunity
// attack, sorted by ref, neither with a source member (the baseline fighter
// of sheet_owned_items_test, on statuses).
func (s *HeldStatusViewSuite) TestACreatedFightersRows() {
	fighter := newLevel3Fighter(s.T())

	rows := s.rows(fighter)

	s.Equal([]string{statusRefString("fighting_style_defense"), statusRefString("opportunity_attack")}, rowRefs(rows))
	s.Equal("Defense", rows[0].Name)
	s.Equal("Opportunity Attack", rows[1].Name)
	reaction, known := conditions.DisplayFor(*refs.Conditions.OpportunityAttack())
	s.Require().True(known)
	s.Equal(reaction.Detail, rows[1].Detail, "the status's detail is the old display's")
	for _, row := range rows {
		s.Nil(row.SourceMember, "a granted status has no giver")
	}
}

// Sneak Attack is a row named by its status ref, with the old display's name
// and detail and no source member.
func (s *HeldStatusViewSuite) TestARoguesSneakAttackRow() {
	rogue := newLevel3Rogue(s.T())

	found := false
	for _, row := range s.rows(rogue) {
		if row.Ref.String() != statusRefString("sneak_attack") {
			continue
		}
		found = true
		display, known := conditions.DisplayFor(*refs.Conditions.SneakAttack())
		s.Require().True(known)
		s.Equal("Sneak Attack", row.Name)
		s.NotEmpty(row.Detail)
		s.Equal(display.Detail, row.Detail)
		s.Nil(row.SourceMember)
	}
	s.True(found, "Sneak Attack must be a row")
}

// A status given by another member names that member; reading the rows,
// twice, changes nothing persisted.
func (s *HeldStatusViewSuite) TestAGiverIsTheSourceMemberAndReadingChangesNothing() {
	char, err := newBarbarianDraft(s.T()).ToCharacter(context.Background(), "status-rows-barbarian", events.NewEventBus())
	s.Require().NoError(err)
	s.give(char, classes.StatusRef{ID: "blessed", With: map[string]any{status.GiverHole: "cleric-ally"}})
	beforeData := mustToData(s.T(), char)
	before, err := json.Marshal(beforeData)
	s.Require().NoError(err)

	for range 2 {
		found := false
		for _, row := range s.rows(char) {
			if row.Ref.String() != statusRefString("blessed") {
				s.Nil(row.SourceMember, row.Ref.String())
				continue
			}
			found = true
			display, known := conditions.DisplayFor(*refs.Conditions.Blessed())
			s.Require().True(known)
			s.Equal(display.Name, row.Name)
			s.Equal(display.Detail, row.Detail)
			s.Require().NotNil(row.SourceMember)
			s.Equal("cleric-ally", *row.SourceMember)
		}
		s.True(found, "blessed must be a row")
		afterData := mustToData(s.T(), char)
		afterData.UpdatedAt = beforeData.UpdatedAt
		after, err := json.Marshal(afterData)
		s.Require().NoError(err)
		s.Equal(before, after, "reading the rows must not change the sheet")
	}
}

// Two blesses from two casters and a bane survive a save and a reload, each
// row naming its own giver, and a returned row is detached from the sheet.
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

	rows := s.rows(loaded)

	sources := map[string][]string{}
	for _, row := range rows {
		if row.SourceMember != nil {
			sources[row.Ref.String()] = append(sources[row.Ref.String()], *row.SourceMember)
		}
	}
	s.ElementsMatch([]string{"caster-a", "caster-b"}, sources[statusRefString("blessed")])
	s.Equal([]string{"caster-c"}, sources[statusRefString("baned")])
	s.Equal(sortedCopy(rowRefs(rows)), rowRefs(rows), "rows sorted by ref string")

	*rows[0].SourceMember = "changed"
	s.NotEqual("changed", *s.rows(loaded)[0].SourceMember, "a row is detached from the sheet")
}

// A held status the rulebook does not know fails the whole view.
func (s *HeldStatusViewSuite) TestAnUnknownStatusFailsTheView() {
	char := newLevel3Fighter(s.T())
	char.statuses = append(char.statuses, status.Data{ID: "totally_unknown"})

	out, err := char.HeldStatusView(&HeldStatusViewInput{})

	s.Require().Error(err)
	s.Nil(out)
	s.Contains(err.Error(), "totally_unknown")
}

// A giver that is not a member id fails the whole view.
func (s *HeldStatusViewSuite) TestAGiverThatIsNotAnIDFailsTheView() {
	char := newLevel3Fighter(s.T())
	s.give(char, classes.StatusRef{ID: "blessed", With: map[string]any{status.GiverHole: "x"}})
	char.statuses[len(char.statuses)-1].With[status.GiverHole] = 7

	out, err := char.HeldStatusView(&HeldStatusViewInput{})

	s.Require().Error(err)
	s.Nil(out)
}

// A character holding nothing has no rows, and an empty list rather than nil.
func (s *HeldStatusViewSuite) TestHoldingNothingIsNoRows() {
	rows := s.rows(&Character{id: "bare"})

	s.NotNil(rows)
	s.Empty(rows)
}
