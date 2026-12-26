// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package contributions_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
)

// heldSuite covers what a frame says members hold and see.
type heldSuite struct{ suite.Suite }

func TestHeldSuite(t *testing.T) { suite.Run(t, new(heldSuite)) }

const faerieFire = "dnd5e:conditions:faerie_fire"

func heldFrame() contributions.Frame {
	frame := validFrame()
	frame.Held = []contributions.MemberHeld{
		{Member: "goblin", Statuses: []contributions.HeldStatus{{Ref: faerieFire, SourceID: "cleric"}}},
		{Member: "fighter", Statuses: []contributions.HeldStatus{}},
	}
	return frame
}

func (s *heldSuite) TestHeldByAbsentMemberIsUnknown() {
	frame := heldFrame()
	s.Require().NoError(frame.Validate())

	held, known := frame.HeldBy("x")
	s.False(known, "a member the frame does not list is unknown")
	s.Nil(held)

	held, known = frame.HeldBy("fighter")
	s.True(known, "a listed member with no conditions is known to hold nothing")
	s.Empty(held)

	held, known = frame.HeldBy("goblin")
	s.True(known)
	s.Equal([]contributions.HeldStatus{{Ref: faerieFire, SourceID: "cleric"}}, held)
}

func (s *heldSuite) TestFrameValidateRejectsMalformedHeld() {
	for name, held := range map[string][]contributions.MemberHeld{
		"empty member":    {{Member: "", Statuses: nil}},
		"repeated member": {{Member: "goblin"}, {Member: "goblin"}},
		"empty ref":       {{Member: "goblin", Statuses: []contributions.HeldStatus{{Ref: ""}}}},
		"not a ref":       {{Member: "goblin", Statuses: []contributions.HeldStatus{{Ref: "not a ref"}}}},
		"repeated condition": {{Member: "goblin", Statuses: []contributions.HeldStatus{
			{Ref: faerieFire, SourceID: "cleric"}, {Ref: faerieFire, SourceID: "cleric"},
		}}},
	} {
		frame := validFrame()
		frame.Held = held
		s.Error(frame.Validate(), name)
	}

	twoSources := validFrame()
	twoSources.Held = []contributions.MemberHeld{{Member: "goblin", Statuses: []contributions.HeldStatus{
		{Ref: faerieFire, SourceID: "cleric"}, {Ref: faerieFire, SourceID: "druid"},
	}}}
	s.NoError(twoSources.Validate(), "one condition from two sources is two holdings")
}

func (s *heldSuite) TestFrameCloneDetachesHeld() {
	frame := heldFrame()
	clone := frame.Clone()

	clone.Held[0].Statuses[0].SourceID = "changed"
	clone.Held[1].Member = "changed"

	s.Equal("cleric", frame.Held[0].Statuses[0].SourceID)
	s.Equal("fighter", frame.Held[1].Member)
}

func (s *heldSuite) TestPairSeesKnownFalseIsNotUnknown() {
	frame := validFrame()
	frame.Pairs[0].Sees = contributions.Known(false)

	sees, known := frame.Pair("goblin", "fighter").Sees.Get()
	s.True(known)
	s.False(sees)

	_, known = frame.Pair("fighter", "goblin").Sees.Get()
	s.False(known, "no reverse fact is inferred")
}

// The animated armor holds two immunities at one address (the trait's ref,
// no source), told apart by what each was given with: its frame validates,
// lists both, and a rule asking whether it holds an immunity finds one
// whatever it was given with. The same holding listed twice is still
// refused.
func (s *heldSuite) TestOneAddressHeldTwiceGivenDifferently() {
	const immunity = "dnd5e:monster_traits:immunity"
	poison := contributions.HeldStatus{Ref: immunity, Given: `{"type":"poison"}`}
	psychic := contributions.HeldStatus{Ref: immunity, Given: `{"type":"psychic"}`}
	frame := validFrame()
	frame.Held = []contributions.MemberHeld{{Member: "armor", Statuses: []contributions.HeldStatus{poison, psychic}}}
	s.Require().NoError(frame.Validate())
	held, known := frame.HeldBy("armor")
	s.True(known)
	s.Equal([]contributions.HeldStatus{poison, psychic}, held)
	s.True(contributions.HoldsAt(held, contributions.HeldStatus{Ref: immunity}), "an address matches whatever was given")
	s.False(contributions.HoldsAt(held, contributions.HeldStatus{Ref: immunity, SourceID: "x"}), "another source is another address")

	frame.Held[0].Statuses = []contributions.HeldStatus{poison, psychic, poison}
	s.ErrorContains(frame.Validate(), "twice")
}
