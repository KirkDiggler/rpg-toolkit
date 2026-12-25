// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReachSuite is a spell remembering who it reached (rpg-project#1932): the
// mark on the giver's hold, and the holders a sheet's statuses name.
type ReachSuite struct{ suite.Suite }

func TestReachSuite(t *testing.T) { suite.Run(t, new(ReachSuite)) }

var (
	goblin = status.OriginOfMember("goblin-1")
	fog    = status.OriginOfPlace("fog-cloud-3")
	cleric = status.OriginOfMember("cleric-1")
)

// The mark is the prefix and the holder's origin text; adding and dropping
// make new marks and leave the old alone.
func (s *ReachSuite) TestAddAndDropArePure() {
	before := map[string]bool{"once ward": true}
	marks, err := status.AddReach(before, goblin)
	s.Require().NoError(err)
	marks, err = status.AddReach(marks, fog)
	s.Require().NoError(err)
	s.Equal(map[string]bool{"once ward": true, "reach member:goblin-1": true, "reach place:fog-cloud-3": true}, marks)
	s.Equal(map[string]bool{"once ward": true}, before, "the marks given are left alone")

	again, err := status.AddReach(marks, goblin)
	s.Require().NoError(err)
	s.Equal(marks, again, "a holder already marked changes nothing")

	dropped := status.DropReach(marks, goblin)
	s.Equal(map[string]bool{"once ward": true, "reach place:fog-cloud-3": true}, dropped)
	s.Contains(marks, "reach member:goblin-1", "the marks given are left alone")
	s.Nil(status.DropReach(map[string]bool{"reach member:goblin-1": true}, goblin), "nothing left is nil")
	s.Nil(status.DropReach(nil, goblin))
}

// A spell reaches a member or a place, never content or a prop.
func (s *ReachSuite) TestOnlyAMemberOrAPlaceIsReached() {
	_, err := status.AddReach(nil, status.OriginOfProp("the-mad-king/cooks-ledger"))
	s.ErrorContains(err, `not a "prop"`)
	_, err = status.AddReach(nil, status.OriginOfMember(""))
	s.ErrorContains(err, "has no id")
}

// ReachOf reads the marks back as origins; another mark, and a reach mark
// that is no member's or place's, are not a reach.
func (s *ReachSuite) TestReachOfReadsTheMarks() {
	st := status.Status{Name: status.ConcentratingID, Marks: map[string]bool{
		"reach member:goblin-1": true, "reach place:fog-cloud-3": true, "kept attacks": true,
		"reach ref:dnd5e:spells:bless": true, "reach nonsense": true,
	}}
	s.Equal([]status.Origin{goblin, fog}, status.ReachOf(st))
	s.Empty(status.ReachOf(status.Status{Name: status.ConcentratingID}))
}

// The mark rides on concentrating as every mark does: saved, loaded, and
// kept through hearing.
func (s *ReachSuite) TestTheMarkIsSavedAndKept() {
	game := status.RulebookGame()
	given, err := game.Give(&status.GiveInput{ID: status.ConcentratingID, With: map[string]any{
		status.LinkHole: "bless#1", status.AbilityHole: "con", status.GiverHole: "cleric-1",
		status.ConcentratingSpellRef: "dnd5e:spells:bless", status.ConcentratingSpellName: "Bless"}})
	s.Require().NoError(err)
	hold := given.Status
	hold.Link = "bless#1"
	hold.Marks, err = status.AddReach(hold.Marks, goblin)
	s.Require().NoError(err)

	saved, err := status.ToData(hold)
	s.Require().NoError(err)
	held, err := game.LoadHeld([]status.Data{saved})
	s.Require().NoError(err)
	s.Require().Len(held, 1)
	s.Equal([]status.Origin{goblin}, status.ReachOf(held[0]))

	_, after, gone := held.Hear(effects.Event{Subject: status.TurnStart})
	s.Require().Empty(gone)
	s.Equal([]status.Origin{goblin}, status.ReachOf(after[0]), "hearing keeps it")
}

// A giver's hold names its reach; a receiver's copy names its giver, a
// member, or the place it came from; a status with no link names no one;
// and no one names the holder.
func (s *ReachSuite) TestHoldersNamed() {
	hold := status.Data{ID: status.ConcentratingID, Link: "bless#1", With: map[string]any{status.GiverHole: "cleric-1"},
		Marks: []string{"reach member:goblin-1", "reach member:cleric-1", "reach place:fog-cloud-3"}}
	s.Equal([]status.Origin{goblin, fog}, status.HoldersNamed(cleric, []status.Data{hold}), "the caster's hold, read on the caster")

	copied := status.Data{ID: "blessed", Link: "bless#1", With: map[string]any{status.GiverHole: "cleric-1", status.FromHole: "ref:dnd5e:spells:bless"}}
	s.Equal([]status.Origin{cleric}, status.HoldersNamed(goblin, []status.Data{copied}), "the target's copy names its caster")

	occupant := status.Data{ID: "obscured", Link: "fog#1", With: map[string]any{status.GiverHole: "fog-cloud-3", status.FromHole: "place:fog-cloud-3"}}
	s.Equal([]status.Origin{fog}, status.HoldersNamed(goblin, []status.Data{occupant}), "an occupant's copy names its place")

	unlinked := status.Data{ID: "raging", With: map[string]any{status.GiverHole: "cleric-1"}}
	s.Empty(status.HoldersNamed(goblin, []status.Data{unlinked}), "a status with no link names no one")

	s.Equal([]status.Origin{cleric, fog}, status.HoldersNamed(goblin, []status.Data{copied, unlinked, occupant, copied}),
		"each named once, in the order first named")
}
