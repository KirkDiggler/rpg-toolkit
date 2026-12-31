// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MonsterGrantSuite holds a held status's grant on a monster. Its door is the
// monster sheet's GrantFromStatus, read back through the monster's ledger.
type MonsterGrantSuite struct{ suite.Suite }

func TestMonsterGrantSuite(t *testing.T) { suite.Run(t, new(MonsterGrantSuite)) }

// Door: GrantFromStatus on a monster. A monster's turn holds no capacity a
// status grants yet (rpg-project#2012 G1), so it is refused in words and
// nothing is banked.
func (s *MonsterGrantSuite) TestAGrantToAMonsterIsRefusedInWords() {
	m := monster.New(monster.Config{ID: "goblin-1", Name: "Goblin", HP: 7, AC: 15})
	err := m.GrantFromStatus(status.Grant{Capacity: map[capacity.Type]int{capacity.BonusMeleeAttack: 1}})
	s.EqualError(err, "Goblin's turn holds no capacity a status grants: only a character's does, so 1 bonus melee attack is not banked")
	s.Equal(0, m.CapacityLeft(combat.CapacityBonusMeleeAttack))
	s.False(m.IsDirty())
}
