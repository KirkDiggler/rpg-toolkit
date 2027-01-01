// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// GivenUntoldTestSuite holds the two readers of a courier's givings, every
// list a host is told a status was given through, to the one filter
// [givenRecord.untold].
type GivenUntoldTestSuite struct {
	suite.Suite
	c *courier
}

// TestGivenUntoldSuite runs GivenUntoldTestSuite.
func TestGivenUntoldSuite(t *testing.T) {
	suite.Run(t, new(GivenUntoldTestSuite))
}

// SetupTest is a courier that made four givings: a stopped one, a
// keeper's record, a group's record (each quiet, as the game says of every
// compiled record: [status.Game.QuietHeld]) and one status that landed.
func (s *GivenUntoldTestSuite) SetupTest() {
	s.c = &courier{held: map[string]status.Held{}, given: []givenRecord{
		{Holder: heroID, Status: "hush", Link: "l-1", Stopped: true},
		{Holder: courierClericID, Status: "guarded" + status.KeptSuffix, Link: "l-1", quiet: true},
		{Holder: courierClericID, Status: status.GroupPrefix + "song", Link: "l-1", quiet: true},
		{Holder: heroID, Status: "guarded", Link: "l-1"},
	}}
}

// TestAppliedStatusesTellOnlyTheStatusThatLanded: [appliedStatuses], read
// by a giving's, a cast's (per target and as a whole), a strike's on-hit,
// a contest's and an obeyed word's effects, names the hero's Guarded
// alone.
func (s *GivenUntoldTestSuite) TestAppliedStatusesTellOnlyTheStatusThatLanded() {
	applied := appliedStatuses(s.c, 0)
	s.Require().Len(applied, 1)
	s.Equal(heroID, applied[0].RecipientID)
	s.Equal(status.RefOf("guarded").String(), applied[0].Ref.String())
}

// TestGivenEffectsTellOnlyTheStatusThatLanded: [givenEffects], read by an
// activation's and a thing's effects, names the hero's Guarded alone.
func (s *GivenUntoldTestSuite) TestGivenEffectsTellOnlyTheStatusThatLanded() {
	effects := givenEffects(s.c, 0)
	s.Require().Len(effects, 1)
	s.Equal(heroID, effects[0].TargetID)
	s.Equal(status.RefOf("guarded").String(), effects[0].Ref)
}
