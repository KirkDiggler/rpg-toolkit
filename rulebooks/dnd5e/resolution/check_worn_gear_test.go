// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// check_worn_gear_test.go: the plain check door joins what the checker's
// worn gear imposes ([character.Character.CheckImposed], rpg-project#2043)
// beside the situation's disadvantage: plate on a Stealth check.

// CheckWornGearTestSuite drives the hero's check through MakeCheck, in
// plate or not.
type CheckWornGearTestSuite struct {
	suite.Suite

	h *CourierTestSuite
}

func TestCheckWornGearSuite(t *testing.T) {
	suite.Run(t, new(CheckWornGearTestSuite))
}

func (s *CheckWornGearTestSuite) SetupTest() {
	s.h = statusSuite(s.T())
}

// check is the hero's check through approaches on the faces 15 then 4,
// wearing worn when it is set, the situation granting granted.
func (s *CheckWornGearTestSuite) check(worn armor.ArmorID, granted []dnd5eEvents.CheckModifierSource,
	approaches ...encounter.CheckApproach,
) *CheckOutput {
	hero := s.h.member(heroID).Character
	if worn != "" {
		armorWearing(hero, worn)
	}
	out, err := MakeCheck(s.h.ctx, &CheckInput{
		Character: hero, Others: []Participant{s.h.member(allyID)}, Approaches: approaches,
		Roller: &d20Script{d20s: []int{15, 4}, other: 1}, Game: s.h.game, Granted: granted,
	})
	s.Require().NoError(err)
	s.Require().NotNil(out.Result)
	return out
}

// TestStealthInPlateIsAtDisadvantageNamingTheArmour: the hero in plate
// rolls Stealth with two d20s and keeps the lower, the plate named as what
// imposed it. Catches: the sheet's answer not asked at the plain door.
func (s *CheckWornGearTestSuite) TestStealthInPlateIsAtDisadvantageNamingTheArmour() {
	out := s.check(armor.Plate, nil, route(skills.Stealth, 10))

	s.Equal(4, out.Result.Roll, "the lower of 15 and 4")
	keep := keepOf(s.T(), out.Calculation)
	s.Require().NotNil(keep)
	s.Equal(dnd5eEvents.KeepDisadvantage, keep.Rule)
	s.Require().Len(keep.Imposed, 1)
	s.Equal("Plate Armor", keep.Imposed[0].Name)
	s.Equal(heroID, keep.Imposed[0].SourceID)
}

// TestPlateImposesNothingOffStealth: the same plate on Athletics, and on a
// bare Dexterity check (no skill at all), rolls one die. Catches: the
// check built from the approach naming a skill it does not have.
func (s *CheckWornGearTestSuite) TestPlateImposesNothingOffStealth() {
	for _, a := range []encounter.CheckApproach{route(skills.Athletics, 10), route("dex", 10)} {
		out := s.check(armor.Plate, nil, a)
		s.Equal(15, out.Result.Roll, a.Ability)
		s.Nil(keepOf(s.T(), out.Calculation), a.Ability)
	}
}

// TestAdvantageFromElsewhereCancelsThePlate: the situation grants
// advantage on the same Stealth check; one source each way rolls one die.
func (s *CheckWornGearTestSuite) TestAdvantageFromElsewhereCancelsThePlate() {
	out := s.check(armor.Plate, []dnd5eEvents.CheckModifierSource{{Name: "Shadows", SourceType: "situation", SourceRef: &core.Ref{Module: "site", Type: "situations", ID: "shadows"}, EntityID: allyID}},
		route(skills.Stealth, 10))

	s.Equal(15, out.Result.Roll, "advantage and disadvantage cancel: one die")
}

// TestAnEqualRouteFreeOfTheArmourIsPicked: Stealth and Acrobatics at the
// same modifier and DC. Out of armour the tie goes to the authored order
// (Stealth); in plate, Stealth is at disadvantage, so Acrobatics is picked
// and rolled straight. Catches: routes ranked by modifier alone, which
// picks Stealth and rolls it at disadvantage.
func (s *CheckWornGearTestSuite) TestAnEqualRouteFreeOfTheArmourIsPicked() {
	hero := s.h.member(heroID).Character
	s.Require().Equal(hero.AbilityScores[skills.Ability(skills.Stealth)], hero.AbilityScores[skills.Ability(skills.Acrobatics)])
	approaches := []encounter.CheckApproach{route(skills.Stealth, 10), route(skills.Acrobatics, 10)}

	plain := s.check("", nil, approaches...)
	s.Equal(string(skills.Stealth), plain.Applied.Ability, "a tie goes to the authored order")

	plated := s.check(armor.Plate, nil, approaches...)
	s.Equal(string(skills.Acrobatics), plated.Applied.Ability, "the route the armour does not hinder")
	s.Equal(15, plated.Result.Roll, "rolled straight")
}
