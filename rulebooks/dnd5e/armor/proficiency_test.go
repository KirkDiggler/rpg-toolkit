// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package armor_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
)

// ArmorCoverageSuite holds armor.Armor.CoveredBy: each armour is covered by
// its own category's grant and by no other.
type ArmorCoverageSuite struct {
	suite.Suite
}

func TestArmorCoverageSuite(t *testing.T) { suite.Run(t, new(ArmorCoverageSuite)) }

func (s *ArmorCoverageSuite) TestEachArmourIsCoveredByItsCategoryAlone() {
	grants := []proficiencies.Armor{
		proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorHeavy, proficiencies.ArmorShields,
	}
	for id, want := range map[armor.ArmorID]proficiencies.Armor{
		armor.Leather:   proficiencies.ArmorLight,
		armor.ScaleMail: proficiencies.ArmorMedium,
		armor.ChainMail: proficiencies.ArmorHeavy,
		armor.Shield:    proficiencies.ArmorShields,
	} {
		a, err := armor.GetByID(id)
		s.Require().NoError(err)
		for _, grant := range grants {
			s.Equal(grant == want, a.CoveredBy(grant), "%s covered by %s", id, grant)
		}
	}
}
