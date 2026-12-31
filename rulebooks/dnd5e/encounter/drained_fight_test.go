// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// DrainedFightSuite holds a fight its members leave one by one until none is
// left (rpg-project#2074): a fight with no members has ended, and it is told
// the way every ending is — one bubble-dissolved beat, a FightEnded, and
// combat_ended for whoever it held when it ended.
type DrainedFightSuite struct {
	deathScene
	heard *journal
}

func TestDrainedFightSuite(t *testing.T) {
	suite.Run(t, new(DrainedFightSuite))
}

func (s *DrainedFightSuite) SetupTest() { s.heard = &journal{} }

// pairHeard is pair with every announced boundary written to s.heard.
func (s *DrainedFightSuite) pairHeard() *encounter.Encounter {
	s.T().Helper()
	enc := s.sceneHeard(&downList{}, passDriver{}, zeroSheets{}, journalAnnouncer{j: s.heard},
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
	)
	s.Require().Equal(encounter.ClockTurn, s.clockOf(enc, alice), "control: they fight")
	return enc
}

func (s *DrainedFightSuite) settled(enc *encounter.Encounter, from uint64) *encounter.SettlementOutput {
	s.T().Helper()
	out, err := enc.Settlement(&encounter.SettlementInput{FromSeq: from})
	s.Require().NoError(err)
	return out
}

func (s *DrainedFightSuite) next(enc *encounter.Encounter) uint64 {
	s.T().Helper()
	seq, err := enc.NextStorySeq()
	s.Require().NoError(err)
	return seq
}

// beatsOf is every story beat named kind at or after from, decoded.
func (s *DrainedFightSuite) beatsOf(enc *encounter.Encounter, from uint64, kind string) []map[string]any {
	s.T().Helper()
	story, err := enc.Story(&encounter.StoryInput{Audience: goblin, AfterSeq: from})
	s.Require().NoError(err)
	var out []map[string]any
	for _, e := range story {
		var b map[string]any
		if json.Unmarshal(e.Payload, &b) == nil && b["beat"] == kind {
			out = append(out, b)
		}
	}
	return out
}

// Door: the host's Transfer. The goblin is moved out and the fight goes on
// with alice alone; then alice is moved out and nobody is left. The fight
// ended: it says so as an ending, with alice its member, and alice is not
// also told as a leaver.
func (s *DrainedFightSuite) TestATransferThatEmptiesAFightEndsIt() {
	enc := s.pairHeard()
	from := s.next(enc)

	_, err := enc.Transfer(&encounter.TransferInput{Member: goblin, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, s.clockOf(enc, alice), "control: alice's fight goes on")
	s.Empty(s.settled(enc, from).FightsEnded, "control: one leaving does not end it")

	out, err := enc.Transfer(&encounter.TransferInput{Member: alice, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Equal(encounter.ClockWorld, s.clockOf(enc, alice))

	settled := s.settled(enc, from)
	s.Require().Len(settled.FightsEnded, 1, "the fight ended, once")
	ended := settled.FightsEnded[0]
	s.Equal([]encounter.MemberID{alice}, ended.Members, "who it held when it ended")
	s.Equal(encounter.DissolveByDecision, ended.Cause, "the host moved its last member out")
	s.Equal(out.Seq, ended.Seq, "the verb's answer names the ending's beat")
	s.Equal([]encounter.MemberID{goblin}, leftMembers(settled), "alice is named on the ending, not as a leaver")

	s.Len(s.beatsOf(enc, from, encounter.BeatFightEnded), 1, "one bubble-dissolved beat")
	s.Contains(s.heard.entries, "combat_ended:alice:r1", "combat ended for alice, out loud")
	s.NotContains(s.heard.entries, "combat_ended:goblin:r1", "not for the goblin: it left a fight that went on (rpg-project#2078)")
}

// Door: Exit. The goblin is moved out, then alice leaves the run: the fight
// ended with her, told before her exit.
func (s *DrainedFightSuite) TestAnExitThatEmptiesAFightEndsIt() {
	enc := s.pairHeard()
	from := s.next(enc)

	_, err := enc.Transfer(&encounter.TransferInput{Member: goblin, To: encounter.ClockWorld})
	s.Require().NoError(err)
	_, err = enc.Exit(&encounter.ExitInput{Member: alice})
	s.Require().NoError(err)

	settled := s.settled(enc, from)
	s.Require().Len(settled.FightsEnded, 1, "the fight ended, once")
	s.Equal([]encounter.MemberID{alice}, settled.FightsEnded[0].Members)
	s.Equal(encounter.DissolveByDecision, settled.FightsEnded[0].Cause)
	s.Contains(s.heard.entries, "combat_ended:alice:r1")
	s.Len(s.beatsOf(enc, from, encounter.BeatFightEnded), 1)
}

// Door: Transfer, a member leaving a fight others keep. Nothing ends: the
// leaving is a leaving, and no combat_ended is announced (whether leaving a
// fight that goes on ends what lasts for the fight is rpg-project#2078).
//
// Alice leaves, first in the order of two: the goblin is left, so the fight
// goes on.
func (s *DrainedFightSuite) TestALeavingThatLeavesSomeoneEndsNothing() {
	enc := s.pairHeard()
	s.Require().Equal([]encounter.MemberID{alice, goblin}, s.orderOf(enc, alice), "control: alice is first of two")
	from := s.next(enc)

	_, err := enc.Transfer(&encounter.TransferInput{Member: alice, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Equal(encounter.ClockTurn, s.clockOf(enc, goblin), "the goblin's fight goes on")

	s.Empty(s.beatsOf(enc, from, encounter.BeatFightEnded))
	s.NotContains(s.heard.entries, "combat_ended:goblin:r1")
	s.NotContains(s.heard.entries, "combat_ended:alice:r1")
}
