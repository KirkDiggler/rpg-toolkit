// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ReachOfSuite pins reachOf: who a door lists as not handed in.
type ReachOfSuite struct {
	suite.Suite
}

func TestReachOfSuite(t *testing.T) { suite.Run(t, new(ReachOfSuite)) }

// blessCopy is the bless copy zed gave holder under link.
func blessCopy(link, giver string) status.Data {
	return status.Data{ID: "blessed", Link: link, With: map[string]any{status.GiverHole: giver}}
}

// concentrating is giver's hold under link, reaching each of reached.
func (s *ReachOfSuite) concentrating(link string, reached ...status.Origin) status.Data {
	var marks map[string]bool
	for _, o := range reached {
		var err error
		marks, err = status.AddReach(marks, o)
		s.Require().NoError(err)
	}
	return status.Data{ID: status.ConcentratingID, Link: link, Marks: slices.Sorted(maps.Keys(marks))}
}

var (
	alice = status.OriginOfMember("alice")
	bob   = status.OriginOfMember("bob")
	zed   = status.OriginOfMember("zed")
	fog   = status.OriginOfPlace("fog-1")
)

// TestAPassedOverGiverIsListedWithItsReason: alice holds bob's bless copy;
// bob's sheet is absent, so bob is listed once as no_sheet.
func (s *ReachOfSuite) TestAPassedOverGiverIsListedWithItsReason() {
	got := reachOf([]heldBy{{holder: alice, held: []status.Data{blessCopy("bless-1", "bob"), blessCopy("bless-2", "bob")}}},
		map[status.Origin]resolution.NotHandedInReason{bob: resolution.NotHandedInNoSheet})
	s.Equal([]resolution.HolderNotHandedIn{{ID: "bob", Reason: resolution.NotHandedInNoSheet}}, got)
}

// TestAPassedOverReachedHolderIsListed: bob concentrates on a bless that
// reached alice and the fog place; alice is passed over (no sheet).
func (s *ReachOfSuite) TestAPassedOverReachedHolderIsListed() {
	got := reachOf([]heldBy{{holder: bob, held: []status.Data{s.concentrating("bless-1", alice, fog)}}},
		map[status.Origin]resolution.NotHandedInReason{alice: resolution.NotHandedInNoSheet})
	s.Equal([]resolution.HolderNotHandedIn{{ID: "alice", Reason: resolution.NotHandedInNoSheet}}, got)
}

// TestAHandedOrOffRosterHolderIsNotListed: a named holder that was handed
// is not listed, and one neither handed nor passed over (zed, off the
// roster) is left for the courier's refusal.
func (s *ReachOfSuite) TestAHandedOrOffRosterHolderIsNotListed() {
	handed := []heldBy{
		{holder: alice, held: []status.Data{blessCopy("bless-1", "bob"), blessCopy("bless-9", zed.ID)}},
		{holder: bob, held: []status.Data{s.concentrating("bless-1", alice)}},
	}
	s.Empty(reachOf(handed, map[status.Origin]resolution.NotHandedInReason{status.OriginOfMember("carol"): resolution.NotHandedInNoSheet}),
		"carol was passed over but nobody names her")
	s.Empty(reachOf(handed, nil))
}
