// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// OpportunityAttackConditionSuite covers the OA condition's apply state and
// JSON round-trip; it fires nothing.
type OpportunityAttackConditionSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

func TestOpportunityAttackConditionSuite(t *testing.T) {
	suite.Run(t, new(OpportunityAttackConditionSuite))
}

func (s *OpportunityAttackConditionSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

func (s *OpportunityAttackConditionSuite) TestApplyAndRemove() {
	oa := NewOpportunityAttackCondition("fighter-1")
	s.False(oa.IsApplied())

	s.Require().NoError(oa.Apply(s.ctx, s.bus))
	s.True(oa.IsApplied())

	// Re-apply should error
	s.Error(oa.Apply(s.ctx, s.bus))

	s.Require().NoError(oa.Remove(s.ctx, s.bus))
	s.False(oa.IsApplied())
}

func (s *OpportunityAttackConditionSuite) TestJSONRoundTrip() {
	oa := NewOpportunityAttackCondition("fighter-7")
	raw, err := oa.ToJSON()
	s.Require().NoError(err)

	loaded, err := LoadJSON(raw)
	s.Require().NoError(err)

	roundTripped, ok := loaded.(*OpportunityAttackCondition)
	s.Require().True(ok, "loader should return *OpportunityAttackCondition")
	s.Equal("fighter-7", roundTripped.MemberID)
}

func (s *OpportunityAttackConditionSuite) TestJSONShapeContainsRef() {
	oa := NewOpportunityAttackCondition("c-1")
	raw, err := oa.ToJSON()
	s.Require().NoError(err)

	var data OpportunityAttackConditionData
	s.Require().NoError(json.Unmarshal(raw, &data))
	s.NotNil(data.Ref)
	s.Equal(refs.Conditions.OpportunityAttack().String(), data.Ref.String())
}
