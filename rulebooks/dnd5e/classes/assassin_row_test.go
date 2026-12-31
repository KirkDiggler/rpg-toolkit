// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// AssassinRowTestSuite holds the rogue's Roguish Archetype and the
// Assassin's row (rpg-project#2065).
type AssassinRowTestSuite struct {
	suite.Suite
}

func TestAssassinRowSuite(t *testing.T) {
	suite.Run(t, new(AssassinRowTestSuite))
}

// The rogue chooses a Roguish Archetype at rogue 3 from the three 2014
// archetypes.
func (s *AssassinRowTestSuite) TestTheRogueChoosesAnArchetypeAtThree() {
	rogue := GetData(Rogue)

	s.Equal(3, rogue.SubclassLevel)
	s.Equal("Roguish Archetype", rogue.SubclassLabel)
	s.Equal("rogue-archetype", rogue.SubclassChoiceID)
	s.Equal([]Subclass{Thief, Assassin, ArcaneTrickster}, rogue.Subclasses)
}

// The Assassin's one row gives its two level-3 features at rogue 3, each a
// status with nothing to fill, and no proficiencies: advancement cannot
// apply them yet (rpg-project#2068). The Thief and the Arcane Trickster
// have none.
func (s *AssassinRowTestSuite) TestTheAssassinRowGivesItsFeaturesAtThree() {
	s.Equal([]Grant{{Level: 3, Statuses: []StatusRef{
		{ID: refs.Statuses.AssassinBonusProficiencies().ID},
		{ID: refs.Statuses.Assassinate().ID},
	}}}, GetSubclassGrants(Assassin))
	s.Nil(GetSubclassGrants(Thief))
	s.Nil(GetSubclassGrants(ArcaneTrickster))
}
