// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
)

// MonsterNumbersSuite pins task M2 for a monster: its stat block's numbers.
type MonsterNumbersSuite struct{ suite.Suite }

func TestMonsterNumbersSuite(t *testing.T) { suite.Run(t, new(MonsterNumbersSuite)) }

// A skeleton: STR 10, DEX 14, CON 15, INT 6, WIS 8, CHA 5, proficiency 2.
func (s *MonsterNumbersSuite) TestASkeletonsNumbersAreItsStatBlocks() {
	s.Equal(map[string]int{
		"str_mod": 0, "dex_mod": 2, "con_mod": 2, "int_mod": -2, "wis_mod": -1, "cha_mod": -3,
		"proficiency": 2, "half_proficiency": 1,
	}, monsters.NewSkeleton("s-1").Numbers(), "no level of any kind: a stat block has none")
}
