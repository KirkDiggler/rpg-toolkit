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

// castBless casts bless on the hero and the ally under bless-1, and checks
// what keeps it up is held.
func (s *CastStatusTestSuite) castBless() *Output {
	out, err := s.castIn(spells.Bless, "bless-1", []string{heroID, allyID}, "", dice.NewRoller(), s.party(nil)...)
	s.Require().NoError(err)
	s.blessHeld(out, true, "as cast")
	return out
}

// blessHeld checks that every status under bless-1 is held (or, when held
// is false, that none is): the targets' blessings, the cleric's
// concentrating and spell_lasting.
func (s *CastStatusTestSuite) blessHeld(out *Output, held bool, when string) {
	for member, names := range map[string][]string{
		heroID: {"blessed"}, allyID: {"blessed"},
		courierClericID: {status.ConcentratingID, status.SpellLastingID},
	} {
		for _, name := range names {
			link, ok := links(statusesOf(out, member))[name]
			if held {
				s.Equal("bless-1", link, "%s holds %s %s", member, name, when)
			} else {
				s.False(ok, "%s no longer holds %s %s", member, name, when)
			}
		}
	}
}

// blessLapse is the cleric's lasting count of bless-1 running out, as
// the host names it back on a boundary.
var blessLapse = Lapse{Member: courierClericID, ApplicationID: "bless-1", CountName: "lasting"}

// lapsed crosses lapse through the boundaries door, from the party out
// wrote back.
func (s *CastStatusTestSuite) lapsed(out *Output, lapse Lapse) *Output {
	machine, err := NewBoundary(&BoundaryInput{Lapses: []Lapse{lapse}})
	s.Require().NoError(err)
	next, err := s.scenes.resolve(machine, s.party(out)...)
	s.Require().NoError(err)
	return next
}

// TestABlessAsksTheHostForItsCastersLastingCount: the cast door's output
// owes the host the cleric's count of rounds, under the cast's link, the
// rounds the rulebook gives Bless (rpg-project#1932: a count ticks on its
// holder's clock). Catches: a cast whose lasting starts no count the host
// can arm.
func (s *CastStatusTestSuite) TestABlessAsksTheHostForItsCastersLastingCount() {
	out := s.castBless()
	s.Contains(out.StatusRoundCountChanges, StatusRoundCountChange{
		Member: courierClericID, ApplicationID: "bless-1", CountName: "lasting", Rounds: 10,
	})
}

// TestABlessEndsWhenItsCastersLastingCountLapses: the cleric's turn ends
// no longer run a Bless down; its lasting count lapsing ends the lasting,
// which ends everything under its link, told as the break.
func (s *CastStatusTestSuite) TestABlessEndsWhenItsCastersLastingCountLapses() {
	held := s.casterTurnEnds(s.castBless(), 11)
	s.blessHeld(held, true, "after eleven of the caster's turn ends")

	gone := s.lapsed(held, blessLapse)
	s.blessHeld(mergeWritten(held, gone), false, "after its lasting count lapsed")
	s.heldToldAsItsBreak(gone, string(status.ReasonExpired))
	s.blessingsEnded(gone, string(status.ReasonExpired), string(status.ReasonExpired), "the spell's lasting ended, its count run out, and took its targets' blessings with it")
}

// TestTheFightsEndKeepsABless: a fight ending is no longer the spell's
// end; its count carries onto the clock its caster joins.
func (s *CastStatusTestSuite) TestTheFightsEndKeepsABless() {
	out := s.castBless()
	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{turn(encounter.CombatEnded, courierClericID)}})
	s.Require().NoError(err)
	ended, err := s.scenes.resolve(machine, s.party(out)...)
	s.Require().NoError(err)
	s.blessHeld(mergeWritten(out, ended), true, "after the fight's end")
	s.Empty(ended.ConcentrationBreaks, "nothing broke")
}

// blessingsEnded asserts the hold's break says word, and the hero's and
// the ally's blessings ended in out, told under the break with their own
// reason why (the status's ending, never the break's word) and nowhere
// else (a removal is told once).
func (s *CastStatusTestSuite) blessingsEnded(out *Output, word, why, msg string) {
	s.T().Helper()
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal(word, out.ConcentrationBreaks[0].Reason, "the break says why the spell ended")
	for _, member := range []string{heroID, allyID} {
		s.Contains(breakRemoved(out), [3]string{member, ref("blessed"), why}, msg)
		for _, e := range boundaryEnded(out) {
			s.False(e[0] == member && e[1] == ref("blessed"), "told once, under the break")
		}
	}
}

// heldToldAsItsBreak asserts the cleric's hold on Bless ended in out and is
// told once, as its break: neither the spell's lasting nor the cleric's
// concentrating is a row of the boundary's Ended as well.
func (s *CastStatusTestSuite) heldToldAsItsBreak(out *Output, why string) {
	s.T().Helper()
	s.Require().Len(out.ConcentrationBreaks, 1)
	s.Equal(encounter.MemberID(courierClericID), out.ConcentrationBreaks[0].Caster)
	for _, id := range []string{status.SpellLastingID, status.ConcentratingID} {
		s.NotContains(boundaryEnded(out), [3]string{courierClericID, status.RefOf(id).String(), why},
			"the hold is told by its break, not as an ending as well")
	}
}
