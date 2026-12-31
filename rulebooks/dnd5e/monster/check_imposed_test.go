// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/checks"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// CheckImposedSuite: a monster's sheet answers what its gear imposes on a
// check, as a character's does (rpg-project#2043): nothing, because a stat
// block's gear is already inside its authored numbers.
type CheckImposedSuite struct {
	suite.Suite
}

func TestCheckImposedSuite(t *testing.T) {
	suite.Run(t, new(CheckImposedSuite))
}

// Door: Monster.CheckImposed.
func (s *CheckImposedSuite) TestAMonsterSheetImposesNothing() {
	m := New(Config{ID: "goblin-1", Name: "Goblin"})
	for _, skill := range skills.List() {
		s.Empty(m.CheckImposed(checks.Check{Ability: skills.Ability(skill), Skill: skill}), skill)
	}
}
