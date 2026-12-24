// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package fightingstyles_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// FightingStylesSuite is what each fighting style gives: a rulebook status.
type FightingStylesSuite struct{ suite.Suite }

func TestFightingStylesSuite(t *testing.T) { suite.Run(t, new(FightingStylesSuite)) }

// Every style names a status the rulebook has; no style chosen, or a word
// that is no style, names none.
func (s *FightingStylesSuite) TestEveryStyleNamesARulebookStatus() {
	for _, style := range fightingstyles.All() {
		id, ok := fightingstyles.StatusID(style)
		s.Require().True(ok, style)
		s.True(status.RulebookGame().Has(id), "%s names %q", style, id)
	}

	_, ok := fightingstyles.StatusID(fightingstyles.Unspecified)
	s.False(ok, "no style chosen names no status")
	_, ok = fightingstyles.StatusID("not_a_style")
	s.False(ok)
}
