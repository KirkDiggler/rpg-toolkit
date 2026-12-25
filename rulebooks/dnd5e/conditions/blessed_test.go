// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/stretchr/testify/suite"
)

type BlessedSuite struct{ suite.Suite }

func TestBlessedSuite(t *testing.T) { suite.Run(t, new(BlessedSuite)) }

func (s *BlessedSuite) condition(source string) *LinkedCondition {
	condition, err := namedFixture(namedFixtureInput{Ref: refs.Conditions.Blessed(), MemberID: "target", SourceID: source, SourceRef: refs.Spells.Bless()})
	s.Require().NoError(err)
	return condition
}

func (s *BlessedSuite) TestRoundTripAndDisplay() {
	condition := s.condition("cleric-a")
	s.Equal(*refs.Conditions.Blessed(), *condition.Ref())
	s.Equal("dnd5e:conditions:blessed", condition.Ref().String())
	raw, err := condition.ToJSON()
	s.Require().NoError(err)
	s.NotContains(string(raw), "face")
	loaded, err := LoadJSON(raw)
	s.Require().NoError(err)
	s.Equal(condition.ConditionAddress(), ConditionAddressOf("target", loaded))
	back, ok := loaded.(*LinkedCondition)
	s.Require().True(ok)
	s.Equal(*refs.Spells.Bless(), back.ConditionOrigin().Ref)
	display, ok := DisplayFor(*condition.Ref())
	s.Require().True(ok)
	s.Equal("Blessed", display.Name)
}

func (s *BlessedSuite) TestRequiresRecipientAndValidOrigin() {
	for _, input := range []namedFixtureInput{
		{Ref: refs.Conditions.Blessed(), SourceID: "cleric", SourceRef: refs.Spells.Bless()},
		{Ref: refs.Conditions.Blessed(), MemberID: "target", SourceRef: refs.Spells.Bless()},
		{Ref: refs.Conditions.Blessed(), MemberID: "target", SourceID: "cleric"},
	} {
		_, err := namedFixture(input)
		s.Error(err)
	}
}
