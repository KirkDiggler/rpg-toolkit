// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package capacity_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/capacity"
)

// CapacitySuite holds the vocabulary: which capacities exist, which are spent
// as part of an action, and their words.
type CapacitySuite struct{ suite.Suite }

func TestCapacitySuite(t *testing.T) { suite.Run(t, new(CapacitySuite)) }

// The bonus melee attack is a capacity, spent as part of a bonus action, so a
// holder who cannot act has none to spend and a status may grant it.
func (s *CapacitySuite) TestTheBonusMeleeAttackIsSpentAsPartOfAnAction() {
	s.True(capacity.Is(capacity.BonusMeleeAttack))
	s.Contains(capacity.Types(), capacity.BonusMeleeAttack)
	s.True(capacity.IsActionBanked(capacity.BonusMeleeAttack))
}

// The turn's own capacities, which a seed gives, are not banked by an action.
func (s *CapacitySuite) TestTheTurnsOwnCapacitiesAreNotActionBanked() {
	for _, key := range []capacity.Type{capacity.Movement, capacity.ObjectInteraction, capacity.DeathSave} {
		s.True(capacity.Is(key), key)
		s.False(capacity.IsActionBanked(key), key)
	}
}

// None and an unknown key are no capacity, and have no words.
func (s *CapacitySuite) TestNoneAndAnUnknownKeyAreNoCapacity() {
	for _, key := range []capacity.Type{capacity.None, "superiority_die"} {
		s.False(capacity.Is(key), key)
		s.False(capacity.IsActionBanked(key), key)
		s.Empty(capacity.Words(key, 1), key)
	}
	s.NotContains(capacity.Types(), capacity.None)
}

// Words count one and several, feet for movement, and nothing for none.
func (s *CapacitySuite) TestWords() {
	s.Equal("1 bonus melee attack", capacity.Words(capacity.BonusMeleeAttack, 1))
	s.Equal("2 bonus melee attacks", capacity.Words(capacity.BonusMeleeAttack, 2))
	s.Equal("30 feet of movement", capacity.Words(capacity.Movement, 30))
	s.Empty(capacity.Words(capacity.Attack, 0))
}

// Every capacity has words, so a price or a status that names it can be said.
func (s *CapacitySuite) TestEveryCapacityHasWords() {
	for _, key := range capacity.Types() {
		s.NotEmpty(capacity.Words(key, 1), key)
	}
}

// Nouns is the pair Words counts with, and nothing for no capacity.
func (s *CapacitySuite) TestNouns() {
	s.Equal([2]string{"bonus melee attack", "bonus melee attacks"}, capacity.Nouns(capacity.BonusMeleeAttack))
	s.Equal([2]string{"foot of movement", "feet of movement"}, capacity.Nouns(capacity.Movement))
	s.Equal([2]string{}, capacity.Nouns("superiority_die"))
}
