// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// AssassinSuite holds the Assassin's level-3 features (rpg-project#2065):
// Assassinate and Bonus Proficiencies, each a mark until its tools exist.
type AssassinSuite struct{ suite.Suite }

func TestAssassinSuite(t *testing.T) { suite.Run(t, new(AssassinSuite)) }

// Each is a mark: a title and words saying it is not in play yet, no
// effect and no ending; not read as inert, and given with nothing.
func (s *AssassinSuite) TestEachIsAMarkThatSaysItDoesNotPlay() {
	for _, tc := range []struct {
		id, title string
		names     []string
	}{
		{refs.Statuses.Assassinate().ID, "Assassinate", []string{"has not taken a turn", "surprised", "critical hit"}},
		{refs.Statuses.AssassinBonusProficiencies().ID, "Bonus Proficiencies", []string{"disguise kit", "poisoner's kit"}},
	} {
		st := rulebookFamily(s.T(), []string{tc.id})[0]

		s.Require().NoError(st.Check(), tc.id)
		s.Equal(tc.title, st.Title)
		s.True(strings.HasPrefix(st.Detail, "Not yet implemented. Will "), "%s: %q", tc.id, st.Detail)
		for _, name := range tc.names {
			s.Contains(st.Detail, name, tc.id)
		}
		s.Equal(effects.Ignore, st.Again)
		s.Empty(st.Effects, tc.id)
		s.Empty(st.Ends, tc.id)
		_, inert := status.InertOf(st)
		s.False(inert, "%s: a mark is not an inert load", tc.id)

		g, err := status.NewGame(&status.GameInput{Rulebook: []status.Status{st}})
		s.Require().NoError(err)
		_, err = g.Give(&status.GiveInput{ID: st.Name})
		s.NoError(err, tc.id)
	}
}
