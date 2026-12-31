// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// OpenHandRowTestSuite holds the monk's Monastic Tradition and the Way of
// the Open Hand's row (rpg-project#2056).
type OpenHandRowTestSuite struct {
	suite.Suite
}

func TestOpenHandRowSuite(t *testing.T) {
	suite.Run(t, new(OpenHandRowTestSuite))
}

// The monk chooses a Monastic Tradition at monk 3 from the three 2014
// traditions.
func (s *OpenHandRowTestSuite) TestTheMonkChoosesATraditionAtThree() {
	monk := GetData(Monk)

	s.Equal(3, monk.SubclassLevel)
	s.Equal("Monastic Tradition", monk.SubclassLabel)
	s.Equal("monk-tradition", monk.SubclassChoiceID)
	s.Equal([]Subclass{OpenHand, Shadow, FourElements}, monk.Subclasses)
}

// The Open Hand's one row gives open_hand_technique at monk 3, with
// nothing to fill; Shadow and Four Elements have none.
func (s *OpenHandRowTestSuite) TestTheOpenHandRowGivesTheTechniqueAtThree() {
	s.Equal([]Grant{{Level: 3, Statuses: []StatusRef{{ID: refs.Statuses.OpenHandTechnique().ID}}}},
		GetSubclassGrants(OpenHand))
	s.Nil(GetSubclassGrants(Shadow))
	s.Nil(GetSubclassGrants(FourElements))
}
