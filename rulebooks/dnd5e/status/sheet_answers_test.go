// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

type SheetAnswersSuite struct{ suite.Suite }

func TestSheetAnswersSuite(t *testing.T) { suite.Run(t, new(SheetAnswersSuite)) }

// Initiative is the Dexterity rule first, then each status's bonus by its
// ref and title, and their total.
func (s *SheetAnswersSuite) TestInitiativeIsTheRuleThenTheStatuses() {
	out, err := status.InitiativeOf(&status.InitiativeInput{MemberID: "m",
		Scores: shared.AbilityScores{abilities.DEX: 14},
		Limits: status.Limits{Initiative: []status.Sourced{{Status: "alert", Title: "Alert", Amount: 5}}}})
	s.Require().NoError(err)
	s.Equal([]status.InitiativeContribution{
		{Ref: &core.Ref{Module: "dnd5e", Type: "rules", ID: "dexterity-initiative"}, Source: "Dexterity", Amount: 2},
		{Ref: status.RefOf("alert"), Source: "Alert", Amount: 5},
	}, out.Contributions)
	s.Equal(7, out.Total)

	_, err = status.InitiativeOf(&status.InitiativeInput{MemberID: " "})
	s.Error(err)
}

// A Cannot… answer names the statuses that take it away by their titles,
// in order, and is false when none does.
func (s *SheetAnswersSuite) TestCannotNamesTheTitles() {
	limits := status.Limits{
		Cannot: map[effects.Value][]string{status.CanMove: {"grappled", "restrained"}},
		Titles: map[string]string{"grappled": "Grappled", "restrained": "Restrained"},
	}
	s.Equal(&status.CannotMoveOutput{CannotMove: true, Sources: []string{"Grappled", "Restrained"}}, status.CannotMoveOf(limits))
	s.Equal(&status.CannotActOutput{}, status.CannotActOf(limits))
	s.Equal(&status.CannotNoticeOutput{}, status.CannotNoticeOf(limits))
	s.Equal(&status.CannotSpeakOutput{}, status.CannotSpeakOf(limits))
}
