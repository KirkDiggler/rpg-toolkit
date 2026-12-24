// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// RulebookSuite holds the six families together as the rulebook's one
// set, and against the old conditions registry they replace.
type RulebookSuite struct{ suite.Suite }

func TestRulebookSuite(t *testing.T) { suite.Run(t, new(RulebookSuite)) }

// rulebookExceptions are the old registry's ids that have no status of the
// same bare id, each with why.
var rulebookExceptions = map[string]string{
	// The carrier every site status and every linked giving landed as
	// (conditions/linked_condition.go): a coordinator record and one record
	// per recipient, not a condition. A site status is now its own status by
	// its own id, and a giving to several creatures shares a link (law 13,
	// Apply.Link and End.Link), so nothing takes its place here.
	"linked-effects": "machinery: the linked-record carrier, replaced by statuses with links",
}

func (s *RulebookSuite) TestTheSetIsSound() {
	g, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook()})
	s.Require().NoError(err)
	s.Empty(g.Check())
}

func (s *RulebookSuite) TestIdsAreUnique() {
	seen := map[string]bool{}
	for _, st := range status.Rulebook() {
		s.False(seen[st.Name], "%q is declared twice", st.Name)
		seen[st.Name] = true
	}
}

func (s *RulebookSuite) TestEveryOldConditionHasAStatus() {
	ids := map[string]bool{}
	for _, st := range status.Rulebook() {
		ids[st.Name] = true
	}
	for _, text := range conditions.RegisteredRefs() {
		ref, err := core.ParseString(text)
		s.Require().NoError(err)
		if _, excepted := rulebookExceptions[ref.ID]; excepted {
			s.False(ids[ref.ID], "%s is excepted but has a status: drop the exception", ref.ID)
			continue
		}
		s.True(ids[ref.ID], "%s (%s) has no status and no exception", ref.ID, text)
	}
}
