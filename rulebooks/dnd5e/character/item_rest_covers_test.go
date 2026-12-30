// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"testing"

	"github.com/stretchr/testify/suite"

	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
)

// ItemRestCoversTestSuite holds the item pools' rest rule: like for like, and
// a long rest also refills what resets on a short one. Ported from combat's
// TestRestSatisfies when the exported rule moved here for items alone.
type ItemRestCoversTestSuite struct {
	suite.Suite
}

func TestItemRestCoversSuite(t *testing.T) {
	suite.Run(t, new(ItemRestCoversTestSuite))
}

// TestALongRestCoversAShortOneAndNotTheReverse is the four cases the old
// combat.TestRestSatisfies asserted.
func (s *ItemRestCoversTestSuite) TestALongRestCoversAShortOneAndNotTheReverse() {
	s.True(itemRestCovers(coreResources.ResetShortRest, coreResources.ResetShortRest))
	s.True(itemRestCovers(coreResources.ResetLongRest, coreResources.ResetLongRest))
	s.True(itemRestCovers(coreResources.ResetLongRest, coreResources.ResetShortRest))
	s.False(itemRestCovers(coreResources.ResetShortRest, coreResources.ResetLongRest))
}
