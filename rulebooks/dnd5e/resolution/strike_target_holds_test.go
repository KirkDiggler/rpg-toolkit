// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
)

// StrikeTargetHoldsTestSuite strikes at a member who holds a status an author
// wrote with "attacks against you", through this module's own doors: the status
// is given by GiveStatus, the swing is a strike machine resolved by Resolve.
// What the target holds changes the ATTACKER's roll, so the strike's frame must
// say what the target holds (the rules refuse a frame that does not).
type StrikeTargetHoldsTestSuite struct {
	suite.Suite

	ctx context.Context
}

func TestStrikeTargetHoldsSuite(t *testing.T) {
	suite.Run(t, new(StrikeTargetHoldsTestSuite))
}

func (s *StrikeTargetHoldsTestSuite) SetupTest() {
	s.ctx = context.Background()
}
