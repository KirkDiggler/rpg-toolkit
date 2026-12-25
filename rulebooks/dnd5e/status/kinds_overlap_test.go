// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// OverlapSuite is the bench's overlap_test.go: two clerics bless one
// fighter; the oldest blessing counts until it ends.
type OverlapSuite struct{ suite.Suite }

func TestOverlapSuite(t *testing.T) { suite.Run(t, new(OverlapSuite)) }

func (s *OverlapSuite) TestTheOldestCounts() {
	g, err := gameOfShapes(map[string]json.RawMessage{"blessed": json.RawMessage(`{"again": "overlap", "effects": [
	  {"on": ["attack", "save"], "do": [{"kind": "bonus", "dice": "1d4"}]}]}`)})
	s.Require().NoError(err)
	var fighter status.Held
	for _, link := range []string{"bless#1", "bless#2"} {
		blessed := given(s.T(), g, "blessed", nil)
		blessed.Link = link
		_, fighter, _ = took(s.T(), fighter, blessed)
	}
	attack := effects.Event{Subject: status.Attack}

	s.Equal([]status.Row{
		{ID: "fighter:blessed@bless#1:#0", Who: "fighter", Status: "blessed", Title: "blessed", State: effects.Applies, Does: "+1d4", To: "to the attack roll", Takes: status.TakesNow},
		{ID: "fighter:blessed@bless#2:#0", Who: "fighter", Status: "blessed", Title: "blessed", State: effects.DoesNotApply, Does: "+1d4", To: "to the attack roll", Takes: status.TakesNow,
			Why: "Another one already applies to you"},
	}, rowsAt("fighter", fighter, attack), "blessed by two clerics")
	s.Equal([]string{"1d4"}, bonusDice(asked(fighter, attack)))

	_, fighter = fighter.End(func(held status.Status) bool { return held.Link == "bless#1" })
	s.Equal([]status.Row{
		{ID: "fighter:blessed@bless#2:#0", Who: "fighter", Status: "blessed", Title: "blessed", State: effects.Applies, Does: "+1d4", To: "to the attack roll", Takes: status.TakesNow},
	}, rowsAt("fighter", fighter, attack), "the first cleric loses concentration")
	s.Equal([]string{"1d4"}, bonusDice(asked(fighter, attack)))
}
