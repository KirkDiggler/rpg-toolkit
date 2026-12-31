// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// MonsterSheetFactsSuite pins task M1 for a monster: what its stat block
// offers its held statuses.
type MonsterSheetFactsSuite struct{ suite.Suite }

func TestMonsterSheetFactsSuite(t *testing.T) { suite.Run(t, new(MonsterSheetFactsSuite)) }

// A skeleton: its written AC 13, its walking speed 30 and its stat block's numbers; whether
// armor is inside the 13 is unsaid, and it holds no shield.
func (s *MonsterSheetFactsSuite) TestASkeletonsFactsAreItsStatBlocks() {
	skeleton := monsters.NewSkeleton("s-1")

	s.Equal(status.SheetFacts{Armored: status.Unsaid, Shield: status.SaysNo, Sheet: 13, Speed: 30, Numbers: skeleton.Numbers()}, skeleton.SheetFacts())
}

// A monster holding unarmored defense is refused by name: its stat block
// does not say whether armor is inside its armor class, so the status
// depends rather than adding to armor already counted.
func (s *MonsterSheetFactsSuite) TestUnarmoredDefenseOnAMonsterIsRefused() {
	skeleton := monsters.NewSkeleton("s-1")
	held := append(skeleton.Statuses(), status.Data{ID: "unarmored_defense", With: map[string]any{"mod": "con_mod", "with_shield": "yes"}})

	_, _, err := status.RulebookSheet(held, skeleton.SheetFacts())

	s.EqualError(err, `status: "unarmored_defense" cannot be read on the sheet: its "unarmored" on armor_class depends: armored is missing`)
}

// A status that sets a base still reads on a monster: the higher of the
// written armor class and the base, plus bonuses.
func (s *MonsterSheetFactsSuite) TestABaseSettingStatusStillReads() {
	skeleton := monsters.NewSkeleton("s-1")
	facts := skeleton.SheetFacts()
	barkskin := status.Status{Name: "barkskin", Again: effects.Replace, Effects: []status.Effect{
		{Name: "bark", On: []effects.Subject{status.ArmorClass}, Do: []status.Do{status.Base{Amount: 16}}}}}
	game, err := status.NewGame(&status.GameInput{Rulebook: append(status.Rulebook(), barkskin)})
	s.Require().NoError(err)
	held, err := game.LoadHeld(append(skeleton.Statuses(), status.Data{ID: "barkskin"}, status.Data{ID: "shield_of_faith"}))
	s.Require().NoError(err)

	read, err := status.ReadSheet(held, facts)

	s.Require().NoError(err)
	s.Equal(16+2, read.ArmorClass, "the base over the written 13, plus shield of faith")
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
