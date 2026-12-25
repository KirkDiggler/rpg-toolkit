// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"
)

type LinkedApplicationSuite struct {
	suite.Suite
	ctx context.Context
}

func TestLinkedApplicationSuite(t *testing.T) { suite.Run(t, new(LinkedApplicationSuite)) }
func (s *LinkedApplicationSuite) SetupTest()  { s.ctx = context.Background() }
func (s *LinkedApplicationSuite) TestMaintainedCastRequiresCallerApplicationIdentity() {
	_, err := NewAction(&ActionInput{Definition: *baneDefinition(), AttackerID: bardID, TargetIDs: []string{heroID}, Roller: facedRoller{d20: 1}})
	s.Require().Error(err)
}
