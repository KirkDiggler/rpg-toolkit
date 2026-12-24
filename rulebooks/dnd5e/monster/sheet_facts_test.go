// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MonsterSheetFactsSuite pins task M1 for a monster: what its stat block
// offers its held statuses.
type MonsterSheetFactsSuite struct{ suite.Suite }

func TestMonsterSheetFactsSuite(t *testing.T) { suite.Run(t, new(MonsterSheetFactsSuite)) }

// A skeleton: its written AC 13 and its stat block's numbers; no armor and
// no shield for a status to add for, since both are inside the 13.
func (s *MonsterSheetFactsSuite) TestASkeletonsFactsAreItsStatBlocks() {
	skeleton := monsters.NewSkeleton("s-1")

	s.Equal(status.SheetFacts{Sheet: 13, Numbers: skeleton.Numbers()}, skeleton.SheetFacts())
}

// The skeleton's held statuses read with its facts: the armor class is
// still the stat block's.
func (s *MonsterSheetFactsSuite) TestItsStatusesReadItsArmorClass() {
	skeleton := monsters.NewSkeleton("s-1")

	read, _, err := status.RulebookSheet(skeleton.Statuses(), skeleton.SheetFacts())

	s.Require().NoError(err)
	s.Equal(13, read.ArmorClass)
}

func (s *MonsterSheetFactsSuite) TestNumbersAreTheCallersToChange() {
	skeleton := monsters.NewSkeleton("s-1")
	facts := skeleton.SheetFacts()
	facts.Numbers["str_mod"] = 9

	s.Equal(0, skeleton.SheetFacts().Numbers["str_mod"])
}
