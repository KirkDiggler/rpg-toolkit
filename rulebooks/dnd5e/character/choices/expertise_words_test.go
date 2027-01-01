// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
)

// ExpertiseWordsSuite holds an expertise question to what its answer can
// hold: skills ([ChoiceData.ExpertiseSelection] is skills only), so no
// label or refusal promises a tool (review 6579937229).
type ExpertiseWordsSuite struct{ suite.Suite }

func TestExpertiseWordsSuite(t *testing.T) { suite.Run(t, new(ExpertiseWordsSuite)) }

// Every class level that asks expertise labels it as skills, never a tool.
func (s *ExpertiseWordsSuite) TestNoExpertiseLabelPromisesATool() {
	asked := 0
	for class := range classes.ClassData {
		for level := 1; level <= 20; level++ {
			reqs := GetClassRequirementsGainedAtLevel(class, level)
			if reqs == nil || reqs.Expertise == nil {
				continue
			}
			asked++
			s.NotContains(strings.ToLower(reqs.Expertise.Label), "tool", "%s %d: %q", class, level, reqs.Expertise.Label)
		}
	}
	s.Positive(asked, "some level asks expertise")
	s.Equal("Choose 2 skills for expertise", GetClassRequirementsGainedAtLevel(classes.Rogue, 1).Expertise.Label)
}

// An unanswered expertise question is refused in words that ask for
// skills, not "skills or tools".
func (s *ExpertiseWordsSuite) TestAMissingExpertiseAsksForSkills() {
	reqs := &Requirements{Expertise: &ExpertiseRequirement{ID: BardExpertise3, Count: 2, Label: "Choose 2 skills for expertise"}}
	result := NewValidator().Validate(reqs, SubmissionsFrom(nil))
	s.Require().False(result.Valid)
	s.Require().NotEmpty(result.Errors)
	s.Equal("Choose 2 skills for expertise: Must choose 2 skills for expertise", result.Errors[0].Message)
}
