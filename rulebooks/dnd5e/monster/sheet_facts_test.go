// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
)

// MonsterSheetFactsSuite pins what a stat block answers through SheetFacts,
// and what it leaves unknown.
type MonsterSheetFactsSuite struct{ suite.Suite }

func TestMonsterSheetFactsSuite(t *testing.T) { suite.Run(t, new(MonsterSheetFactsSuite)) }

// A skeleton: AC 13, 13 hit points, its stat block's numbers.
func (s *MonsterSheetFactsSuite) TestASkeletonsFactsAreItsStatBlocks() {
	skeleton := monsters.NewSkeleton("s-1")

	facts := skeleton.SheetFacts()

	s.Equal(13, facts.ArmorClass)
	s.Equal(skeleton.SheetAC().Total, facts.ArmorClass)
	s.Equal(skeleton.Numbers(), facts.Numbers)
	s.Equal(skeleton.GetHitPoints(), facts.HitPoints)
	s.Equal(skeleton.GetMaxHitPoints(), facts.MaxHitPoints)
	s.Zero(facts.SpellSaveDC, "nothing in a stat block casts")
	shield, known := facts.Shield.Get()
	s.True(known, "a stat block's no-shield is an answer")
	s.False(shield)
}

// A stat block names a number, not a loadout: armor and hands are unknown,
// never a definite no.
func (s *MonsterSheetFactsSuite) TestArmorAndHandsAreUnknown() {
	facts := monsters.NewSkeleton("s-1").SheetFacts()

	s.Equal(contributions.Unknown[bool](), facts.Armored)
	s.Equal(contributions.Unknown[contributions.Hand](), facts.MainHand)
	s.Equal(contributions.Unknown[contributions.Hand](), facts.OffHand)
	s.Equal(contributions.Unknown[string](), facts.MainHandItem)
	s.Equal(contributions.Unknown[string](), facts.OffHandItem)
}

func (s *MonsterSheetFactsSuite) TestNumbersAreTheCallersToChange() {
	skeleton := monsters.NewSkeleton("s-1")
	facts := skeleton.SheetFacts()
	facts.Numbers["str_mod"] = 9

	s.Equal(0, skeleton.SheetFacts().Numbers["str_mod"])
}
