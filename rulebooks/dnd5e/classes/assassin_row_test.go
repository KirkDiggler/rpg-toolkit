// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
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

// The Assassin's one row gives its two level-3 features at rogue 3: Bonus
// Proficiencies as the disguise kit and the poisoner's kit, which Advance
// applies (rpg-project#2068), and Assassinate as a status with nothing to
// fill. The Thief and the Arcane Trickster have none.
func (s *AssassinRowTestSuite) TestTheAssassinRowGivesItsFeaturesAtThree() {
	s.Equal([]Grant{{
		Level:             3,
		ToolProficiencies: []proficiencies.Tool{proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner},
		Statuses:          []StatusRef{{ID: refs.Statuses.Assassinate().ID}},
	}}, GetSubclassGrants(Assassin))
	s.Nil(GetSubclassGrants(Thief))
	s.Nil(GetSubclassGrants(ArcaneTrickster))
}
