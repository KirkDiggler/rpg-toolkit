// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// RefusalOrderSuite holds a refusal that could name one of several wrong
// picks to the first one given, every time (rpg-project#2052). Go ranges
// a map in a fresh order each run, so a refusal read off a map names a
// different pick from run to run; each test asks many times, so that a
// map-order loop fails it rather than passing by luck.
type RefusalOrderSuite struct {
	suite.Suite
}

func TestRefusalOrderSuite(t *testing.T) {
	suite.Run(t, new(RefusalOrderSuite))
}

// asked is how many times each test asks: a map of three ranges in one
// of its orders often enough that 200 runs never all start on one key.
const asked = 200

// refusalsOf is every refusal the requirements gave over asked runs of
// the one answer, counted by its words.
func refusalsOf(req *Requirements, answer Submission) map[string]int {
	seen := map[string]int{}
	for range asked {
		subs := NewSubmissions()
		subs.Add(answer)
		result := NewValidator().Validate(req, subs)
		words := "accepted"
		if len(result.Errors) > 0 {
			words = result.Errors[0].Message
		}
		seen[words]++
	}
	return seen
}

// Two tools the choice does not list: the first given is named.
func (s *RefusalOrderSuite) TestAToolRefusalNamesTheFirstPickNotListed() {
	req := &Requirements{Tools: &ToolRequirement{
		ID: "zz-tools", Count: 3, Label: "Choose an instrument",
		Options: []shared.SelectionID{"lute", "flute", "drum"},
	}}
	seen := refusalsOf(req, Submission{
		Category: shared.ChoiceToolProficiency, Source: shared.SourceClass, ChoiceID: "zz-tools",
		Values: []shared.SelectionID{"lute", "smith-tools", "dice-set"},
	})
	s.Equal(map[string]int{"Smith's Tools is not offered": asked}, seen)
}

// Two skills the choice does not list: the first given is named
// (rpg-project#2046 fixed it; this holds the fix).
func (s *RefusalOrderSuite) TestASkillRefusalNamesTheFirstPickNotListed() {
	req := &Requirements{Skills: &SkillRequirement{
		ID: "zz-skills", Count: 3,
		Options: []skills.Skill{skills.Arcana, skills.History, skills.Insight},
	}}
	seen := refusalsOf(req, Submission{
		Category: shared.ChoiceSkills, Source: shared.SourceClass, ChoiceID: "zz-skills",
		Values: []shared.SelectionID{"arcana", "stealth", "athletics"},
	})
	s.Equal(map[string]int{"Stealth is not offered": asked}, seen)
}
