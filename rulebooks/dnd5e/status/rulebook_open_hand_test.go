// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OpenHandSuite holds open_hand_technique, the Way of the Open Hand monk's
// level 3 feature (rpg-project#2056).
type OpenHandSuite struct{ suite.Suite }

func TestOpenHandSuite(t *testing.T) { suite.Run(t, new(OpenHandSuite)) }

// It is a mark: a title and a detail, no effect and no ending. Its effects
// ride the hits of Flurry of Blows, and no attack can say yet that it came
// from a flurry, so it plays nothing; it is still not read as inert, and a
// giving needs nothing.
func (s *OpenHandSuite) TestOpenHandTechniqueIsAMark() {
	st := rulebookFamily(s.T(), []string{refs.Statuses.OpenHandTechnique().ID})[0]

	s.Require().NoError(st.Check())
	s.Equal("Open Hand Technique", st.Title)
	s.Contains(st.Detail, "Flurry of Blows")
	s.Equal(effects.Ignore, st.Again)
	s.Empty(st.Effects, "it rides a flurry strike, which no attack names yet")
	s.Empty(st.Ends)
	_, inert := status.InertOf(st)
	s.False(inert, "a mark is not an inert load")

	g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{st}})
	s.Require().NoError(err)
	_, err = g.Give(&status.GiveInput{ID: st.Name})
	s.NoError(err)
}
