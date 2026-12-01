// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// The door tests are rpg-project#924 on the InteractionSuite's yard: alice
// and billy before the captain, the two claims, and two lines that need no
// check — a plain greeting and a checked threat.

// heldGateLines is the two claims and the two lines that roll no
// claim.
func heldGateLines() []encounter.Option {
	return append(gateClaims(),
		encounter.Option{ID: "greet", Say: "Evening.", Success: []encounter.Answer{{Weight: 1, Say: "Evening."}}},
		encounter.Option{
			ID: "stand-aside", Say: "Stand aside.",
			Check:   []encounter.CheckApproach{{Ability: "intimidation", DC: 14}},
			Success: []encounter.Answer{{Weight: 1, Say: "Go on, then."}},
		},
	)
}

// speakAt speaks one of the captain's lines at a given revision.
func (s *InteractionSuite) speakAt(
	enc *encounter.Encounter, who core.EntityID, option, skill string, beaten bool, revision uint64,
) error {
	in := &encounter.SpeakInput{
		Range: speakReach, Actor: who, Target: goblin, OptionID: option, Skill: skill,
		Beaten: beaten, Roller: rollsLowest{}, Revision: revision,
	}
	if skill != "" {
		in.DC, in.Total = 11, 8
	}
	_, err := enc.Speak(s.ctx, in)
	return err
}

// farGate is the yard with the captain far across it from alice: in sight,
// beyond any speaking reach.
func (s *InteractionSuite) farGate() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  openAir(),
			Regions: []encounter.RegionInput{rectRegion("yard", 0, 0, 20, 20)},
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: billy, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 15, Y: 15}, Options: heldGateLines()},
		},
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: (&OptionTestSuite{}).capabilities(),
	})
	s.Require().NoError(err)
	return enc
}

// TestTheDoorsAgreeOnReach: Speak, ChooseOption and Reserve all refuse a
// speaker out of reach.
func (s *InteractionSuite) TestTheDoorsAgreeOnReach() {
	enc := s.farGate()
	rev := offeredRevision(enc, alice, goblin, "guest")
	reply := &encounter.ChooseOptionInput{Actor: alice, Target: goblin, OptionID: "guest", Revision: rev, Range: speakReach}

	s.ErrorIs(s.speakAt(enc, alice, "guest", "persuasion", false, rev), encounter.ErrOutOfRange)
	_, err := enc.ChooseOption(reply)
	s.ErrorIs(err, encounter.ErrOutOfRange)
	_, err = enc.Reserve(reply)
	s.ErrorIs(err, encounter.ErrOutOfRange)
}

// wallGate is the option suite's walled room with the front gate: alice and
// the captain in sight of each other, billy behind a wall row who sees
// neither.
func (s *InteractionSuite) wallGate(participation encounter.Participation) *encounter.Encounter {
	caps := (&OptionTestSuite{}).capabilities()
	if participation != nil {
		caps.Participation = participation
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion("yard", 0, 0, 12, 12)},
			Props:   wallRow(6, 4, 8),
		},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 6, Y: 4}, Options: heldGateLines()},
			{ID: billy, Kind: encounter.KindPlayer, Position: spatial.Position{X: 6, Y: 10}},
		},
		Endings:      []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: caps,
	})
	s.Require().NoError(err)
	return enc
}

// TestTheDoorsAgreeOnWitnessing: billy behind the wall is refused by every
// door as unwitnessed.
func (s *InteractionSuite) TestTheDoorsAgreeOnWitnessing() {
	enc := s.wallGate(nil)
	rev := offeredRevision(enc, billy, goblin, "guest")
	reply := &encounter.ChooseOptionInput{Actor: billy, Target: goblin, OptionID: "guest", Revision: rev, Range: 20}
	_, err := enc.ChooseOption(reply)
	s.ErrorIs(err, encounter.ErrUnwitnessed)
	_, err = enc.Reserve(reply)
	s.ErrorIs(err, encounter.ErrUnwitnessed)
}

// TestReserveRefusesALineThatRollsNoCheck: a plain line never waits on a
// roll, so asking the door for it as one is refused; a checked line is
// admitted and nothing is written.
func (s *InteractionSuite) TestReserveRefusesALineThatRollsNoCheck() {
	enc := s.wallGate(nil)
	before, err := enc.NextStorySeq()
	s.Require().NoError(err)

	_, err = enc.Reserve(&encounter.ReserveInput{
		Actor: alice, Target: goblin, OptionID: "greet",
		Revision: offeredRevision(enc, alice, goblin, "greet"), Range: speakReach,
	})
	s.ErrorIs(err, encounter.ErrNoOption)

	out, err := enc.Reserve(&encounter.ReserveInput{
		Actor: alice, Target: goblin, OptionID: "stand-aside",
		Revision: offeredRevision(enc, alice, goblin, "stand-aside"), Range: speakReach,
	})
	s.Require().NoError(err)
	s.Equal(&encounter.ReserveOutput{}, out, "nothing of a reservation comes back")
	after, err := enc.NextStorySeq()
	s.Require().NoError(err)
	s.Equal(before, after, "and nothing was written")
}
