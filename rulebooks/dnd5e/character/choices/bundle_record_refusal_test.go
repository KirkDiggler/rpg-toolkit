// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// BundleRecordRefusalSuite holds the one judge of a whole equipment record
// (rpg-project#2052): the option's items in the option's order, then its
// picks. A bundle as it is answered and a bundle as it was saved are both
// this record, so a record judged here is judged the same at either door.
type BundleRecordRefusalSuite struct {
	suite.Suite
}

func TestBundleRecordRefusalSuite(t *testing.T) {
	suite.Run(t, new(BundleRecordRefusalSuite))
}

// fighterOption is the fighter's level-1 equipment option with id.
func (s *BundleRecordRefusalSuite) fighterOption(id OptionID) *EquipmentOption {
	for _, req := range GetClassRequirements(classes.Fighter).Equipment {
		for i := range req.Options {
			if req.Options[i].ID == id {
				return &req.Options[i]
			}
		}
	}
	s.FailNow("the fighter has no option " + id)
	return nil
}

func (s *BundleRecordRefusalSuite) judged(id OptionID, record ...shared.EquipmentID) string {
	refusal, err := BundleRecordRefusal(s.fighterOption(id), record)
	s.Require().NoError(err)
	return refusal
}

// A kit with no picks is its items and nothing else: a record short of
// them, with one swapped, or with ids after them, is refused, the kit
// named against what the record holds.
func (s *BundleRecordRefusalSuite) TestAKitWithoutPicksIsExactlyItsItems() {
	s.Empty(s.judged(FighterArmorChainMail, "chain-mail"))
	s.Equal("Chain mail is Chain Mail, and this choice holds Chain Mail, Plate Armor, Plate Armor",
		s.judged(FighterArmorChainMail, "chain-mail", "plate", "plate"))
	s.Equal("Chain mail is Chain Mail, and this choice holds Plate Armor",
		s.judged(FighterArmorChainMail, "plate"))
	s.Equal("Chain mail is Chain Mail, and this choice holds nothing",
		s.judged(FighterArmorChainMail))
	s.Equal("Leather armor, longbow, and 20 arrows is Leather Armor, Longbow, Arrows (20), "+
		"and this choice holds Leather Armor, Longbow",
		s.judged(FighterArmorLeather, "leather", "longbow"))
}

// An item the kit holds more than one of is counted; the record holds its
// id once.
func (s *BundleRecordRefusalSuite) TestAKitItemOfSeveralIsCounted() {
	s.Empty(s.judged(FighterRangedHandaxes, "handaxe"))
	s.Equal("Two handaxes is Handaxe x2, and this choice holds Handaxe, Handaxe",
		s.judged(FighterRangedHandaxes, "handaxe", "handaxe"))
}

// An id no catalogue knows is quoted as saved.
func (s *BundleRecordRefusalSuite) TestAnUnknownIdIsQuoted() {
	s.Equal(`Chain mail is Chain Mail, and this choice holds "zz-item"`,
		s.judged(FighterArmorChainMail, "zz-item"))
}

// A kit with picks starts with its items; what follows them is judged as
// picks, in the words a pick is refused in as it is answered.
func (s *BundleRecordRefusalSuite) TestAKitWithPicksIsItsItemsThenItsPicks() {
	s.Empty(s.judged(FighterWeaponMartialShield, "shield", "longsword"))
	s.Equal("A martial weapon and a shield starts with Shield, and this choice holds Longsword",
		s.judged(FighterWeaponMartialShield, "longsword"))
	s.Equal("A martial weapon and a shield asks you to choose 1, and 0 were chosen",
		s.judged(FighterWeaponMartialShield, "shield"))
	s.Equal("A martial weapon and a shield asks you to choose 1, and 2 were chosen",
		s.judged(FighterWeaponMartialShield, "shield", "longsword", "club"))
	s.Equal("Club is not offered", s.judged(FighterWeaponMartialShield, "shield", "club"))
	s.Equal("Two martial weapons asks you to choose 2, and 0 were chosen", s.judged(FighterWeaponTwoMartial))
}
