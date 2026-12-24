// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// casterTurnEnds crosses n of the cleric's turn ends through the
// boundaries door, from the party out wrote back.
func (s *CastStatusTestSuite) casterTurnEnds(out *Output, n int) *Output {
	for range n {
		machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.TurnEnded, courierClericID)}})
		s.Require().NoError(err)
		next, err := s.scenes.resolve(machine, s.party(out)...)
		s.Require().NoError(err)
		out = mergeWritten(out, next)
	}
	return out
}

// mergeWritten is before's written-back characters with after's over them,
// so a party read from it holds what each call last wrote.
func mergeWritten(before, after *Output) *Output {
	merged := *after
	seen := map[string]bool{}
	for _, ch := range after.DirtyCharacters {
		seen[ch.ID] = true
	}
	for _, ch := range before.DirtyCharacters {
		if !seen[ch.ID] {
			merged.DirtyCharacters = append(merged.DirtyCharacters, ch)
		}
	}
	return &merged
}

func (s *CastStatusTestSuite) TestAConcentrationCastLastsItsCastersTurnEndsAndThenEndsItsTargets() {
	const turnEnds = 10 // bless, as the rulebook's giving names it
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID, allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.Equal("bless-1", links(statusesOf(out, courierClericID))[status.ConcentratingID])

	// The casting turn's own end, then all but the last.
	held := s.casterTurnEnds(out, turnEnds)
	for _, member := range []string{heroID, allyID} {
		s.Equal("bless-1", links(statusesOf(held, member))["blessed"], "%s is still blessed after %d turn ends", member, turnEnds-1)
	}
	s.Equal("bless-1", links(statusesOf(held, courierClericID))[status.ConcentratingID])

	gone := s.casterTurnEnds(held, 1)
	for _, member := range []string{heroID, allyID} {
		s.NotContains(links(statusesOf(gone, member)), "blessed", "%s's blessing ends with the duration", member)
	}
	s.NotContains(links(statusesOf(gone, courierClericID)), status.ConcentratingID)
	s.Contains(boundaryEnded(gone), [3]string{courierClericID, status.RefOf(status.ConcentratingID).String(), string(status.ReasonExpired)})
}
