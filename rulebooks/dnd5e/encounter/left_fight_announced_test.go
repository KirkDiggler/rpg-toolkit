// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// left_fight_announced_test.go: a member leaving a fight that goes on is
// announced, one [encounter.LeftFight] crossing about the leaver
// (rpg-project#2066), so the host's rulebook ends what ends when its holder
// leaves the fight (surprised, yet_to_act). Every leaving is the same door,
// the transfer to the world clock: the host's Transfer, a fallen member
// dropped out, a member opposed to nobody stepped out. A fight that ends is
// told as [encounter.CombatEnded] for each member, never as leavings.

// heardTrio is the trio with every crossing journaled in j.
func (s *LeftFightSuite) heardTrio(standing encounter.Participation, j *journal) *encounter.Encounter {
	s.T().Helper()
	return s.sceneHeard(standing, passDriver{}, zeroSheets{}, journalAnnouncer{j: j},
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
		encounter.MemberInput{ID: wolf, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 10}},
	)
}

// leavings is every left_fight crossing in j, as "subject:rN".
func leavings(j *journal) []string {
	var out []string
	for _, e := range j.entries {
		if rest, ok := strings.CutPrefix(e, string(encounter.LeftFight)+":"); ok {
			out = append(out, rest)
		}
	}
	return out
}

// Catches the host's Transfer out of a fight going on that is not
// announced, announced for anybody but the leaver, or announced on the
// wrong round: the wolf leaves, comes back and leaves again; each leaving
// is one crossing about the wolf, on the round the fight was on.
func (s *LeftFightSuite) TestATransferOutOfAFightIsAnnounced() {
	j := &journal{}
	enc := s.heardTrio(&downList{}, j)
	at, err := enc.ClockOf(&encounter.ClockOfInput{Member: alice})
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, at.Kind, "precondition: the fight formed")
	s.Empty(leavings(j), "forming leaves nobody")

	_, err = enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Equal([]string{"wolf:r" + itoa(at.Round)}, leavings(j))

	_, err = enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockTurn})
	s.Require().NoError(err)
	_, err = enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Equal([]string{"wolf:r" + itoa(at.Round), "wolf:r" + itoa(at.Round)}, leavings(j), "%v", j.entries)
}

// Catches a fallen member dropped out of a fight that goes on without its
// leaving announced: the goblin is down after a round; the wolf keeps the
// fight going; the goblin's leaving is announced, once, about the goblin.
func (s *LeftFightSuite) TestADownedMemberDroppedOutIsAnnounced() {
	down := &downList{}
	j := &journal{}
	enc := s.heardTrio(down, j)

	down.down = []encounter.MemberID{goblin}
	_, err := aRound(enc)
	s.Require().NoError(err)
	s.Require().Equal(encounter.ClockTurn, s.clockOf(enc, alice), "control: the wolf keeps the fight going")
	got := leavings(j)
	s.Require().Len(got, 1, "%v", j.entries)
	s.True(strings.HasPrefix(got[0], "goblin:r"), "%v", got)
}

// endings is every combat_ended crossing in j, as "subject:rN".
func endings(j *journal) []string {
	var out []string
	for _, e := range j.entries {
		if rest, ok := strings.CutPrefix(e, string(encounter.CombatEnded)+":"); ok {
			out = append(out, rest)
		}
	}
	return out
}

// pairHeard is alice and the goblin, every crossing journaled in j.
func (s *LeftFightSuite) pairHeard(j *journal) *encounter.Encounter {
	return s.sceneHeard(&downList{}, passDriver{}, zeroSheets{}, journalAnnouncer{j: j},
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
	)
}

// Catches a fight's ending told as leavings: a dissolved fight is
// combat_ended for each member and left_fight for nobody.
func (s *LeftFightSuite) TestADissolvedFightAnnouncesNoLeaving() {
	j := &journal{}
	enc := s.pairHeard(j)
	_, err := enc.Dissolve(&encounter.DissolveInput{Member: alice})
	s.Require().NoError(err)
	s.Empty(leavings(j), "%v", j.entries)
	s.ElementsMatch([]string{"alice:r1", "goblin:r1"}, endings(j))
}

// Catches the last member's leaving told as a leaving: the goblin leaves
// alice alone in the fight (a leaving); alice then leaving empties it, and
// that is the fight's end, combat_ended for alice, not a second leaving.
func (s *LeftFightSuite) TestTheLastMemberOutEndsTheFightAndIsNoLeaving() {
	j := &journal{}
	enc := s.pairHeard(j)
	_, err := enc.Transfer(&encounter.TransferInput{Member: goblin, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Equal([]string{"goblin:r1"}, leavings(j))
	s.Empty(endings(j))

	_, err = enc.Transfer(&encounter.TransferInput{Member: alice, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.Equal([]string{"goblin:r1"}, leavings(j), "%v", j.entries)
	s.Equal([]string{"alice:r1"}, endings(j))
}

// Catches a leaving that pauses and then loses the rest of the transfer, is
// heard twice, or resumes naming the leaver as whose turn it is: the
// leaving's hearing asks somebody; the encounter pauses at it; resumed, the
// wolf is out of the fight, its leaving was heard once, and it is still
// alice's turn.
func (s *LeftFightSuite) TestALeavingThatAsksPausesAndResumes() {
	j := &journal{}
	ann := &pausingAnnouncer{j: j, at: "left_fight:wolf"}
	enc := s.sceneHeard(&downList{}, passDriver{}, zeroSheets{}, ann,
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
		encounter.MemberInput{ID: wolf, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 10}},
	)
	out, err := enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().NoError(err)
	s.True(out.Paused, "the leaving's hearing asked somebody")
	s.Equal(encounter.ClockWorld, s.clockOf(enc, wolf), "the wolf is out of the fight")

	resumed, err := enc.Resume(context.Background())
	s.Require().NoError(err)
	s.False(enc.Paused())
	s.Equal(alice, resumed.Next, "whose turn it is, in the fight the wolf left")
	s.Len(leavings(j), 1, "heard once: %v", j.entries)
	s.Equal(encounter.ClockWorld, s.clockOf(enc, wolf))
}

// Catches a rename of the left-fight kind: resolution looks it up by this
// very string, and pins the same literal on its side.
func (s *LeftFightSuite) TestTheLeftFightSpellingIsPinned() {
	s.Equal(encounter.BoundaryKind("left_fight"), encounter.LeftFight)
}

// Catches a fight left stalled when the leaving of the member whose turn it
// was asks somebody: alice ends her turn, and bob, whose turn it is, leaves;
// his leaving's hearing pauses, so the fight is not driven on yet; resumed
// (live, and after a save and load across the pause), the goblin and the
// wolf, nobody's players, take their turns and the fight comes back to
// alice.
func (s *LeftFightSuite) TestTheActiveMembersLeavingThatAsksDrivesTheFightOnAtTheResume() {
	for _, reloaded := range []bool{false, true} {
		j := &journal{}
		ann := &pausingAnnouncer{j: j, at: "left_fight:bob"}
		members := []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
			{ID: wolf, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 10}},
			{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 2}},
		}
		enc := s.sceneHeard(&downList{}, passDriver{}, zeroSheets{}, ann, members...)
		_, err := enc.EndTurn(&encounter.EndTurnInput{Member: alice})
		s.Require().NoError(err)
		at, err := enc.ClockOf(&encounter.ClockOfInput{Member: bob})
		s.Require().NoError(err)
		s.Require().Equal(bob, encounter.MemberID(at.Active), "precondition: it is bob's turn")
		s.Require().Equal([]encounter.MemberID{alice, bob, goblin, wolf}, at.Order, "precondition: the order")

		_, err = enc.Transfer(&encounter.TransferInput{Member: bob, To: encounter.ClockWorld})
		s.Require().NoError(err)
		s.Require().True(enc.Paused(), "the leaving asked somebody")
		if reloaded {
			blob, merr := json.Marshal(enc.ToData())
			s.Require().NoError(merr)
			var data encounter.EncounterData
			s.Require().NoError(json.Unmarshal(blob, &data))
			enc, err = encounter.LoadEncounter(&encounter.LoadEncounterInput{Data: data, Capabilities: encounter.Capabilities{
				Initiative: orderAsGiven{}, Driver: passDriver{}, Roller: rollsLowest{}, Sight: everyoneSeesTheWholeMap{},
				Equipment: encounter.UnobservedEquipment{}, HeldStatuses: encounter.UnobservedEquipment{}, Sheets: zeroSheets{},
				Participation: &downList{},
				Actors:        encounter.Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: ann},
			}})
			s.Require().NoError(err)
		}

		out, err := enc.Resume(context.Background())
		s.Require().NoError(err, "reloaded %t", reloaded)
		s.False(out.Paused)
		s.Equal(alice, out.Next, "reloaded %t: %v", reloaded, j.entries)
		now, err := enc.ClockOf(&encounter.ClockOfInput{Member: alice})
		s.Require().NoError(err)
		s.Equal(alice, encounter.MemberID(now.Active), "reloaded %t: the fight came back to alice: %v", reloaded, j.entries)
		s.Equal(at.Round+1, now.Round)
		s.Len(leavings(j), 1)
	}
}

// Catches a driven monster handed a second turn by a leaving that paused
// during its turn (rpg-toolkit#1207's bug, through the resume): the
// goblin's driven turn strikes alice down; she drops out, her leaving asks
// somebody; resumed, the goblin has struck once, its turn is over, and it
// is bob's turn in the next round.
func (s *LeftFightSuite) TestALeavingThatAsksDuringADrivenTurnGivesNoSecondTurn() {
	standing := &downList{}
	inner := &scriptedStriker{kind: encounter.OutcomeStruck}
	j := &journal{}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{Canvas: openAir(), Regions: []encounter.RegionInput{rectRegion(room1, 0, 0, 10, 10)}},
		Members: []encounter.MemberInput{
			{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 5, Y: 5}},
			{ID: bob, Kind: encounter.KindPlayer, Position: spatial.Position{X: 2, Y: 5}},
			{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 4, Y: 5}},
		},
		Endings: []encounter.EndingInput{{Key: "called", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight: everyoneSeesTheWholeMap{}, Equipment: encounter.UnobservedEquipment{}, HeldStatuses: encounter.UnobservedEquipment{},
			Sheets: sheetFacts{goblin: {SpeedFeet: 30, Actions: []encounter.ActionView{
				{Ref: testMeleeAction, Name: "Shortsword", RangeFeet: 5, Kind: "melee"},
			}, Targeting: "closest"}, alice: {}, bob: {}},
			Participation: standing, Initiative: orderAsGiven{}, Driver: killEveryoneStandingDriver{action: testMeleeAction},
			Actors: encounter.Actors{
				Striker: &killerStriker{scriptedStriker: inner, standing: standing}, Mover: quietMover{},
				Announcer: &pausingAnnouncer{j: j, at: "left_fight:alice"},
			},
		},
	})
	s.Require().NoError(err)
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: alice})
	s.Require().NoError(err)
	_, err = enc.EndTurn(&encounter.EndTurnInput{Member: bob})
	s.Require().NoError(err)
	s.Require().True(enc.Paused(), "alice's leaving asked somebody: %v", j.entries)

	resumed, err := enc.Resume(context.Background())
	s.Require().NoError(err)
	s.Len(inner.calls, 1, "the goblin struck once: %v", j.entries)
	s.Equal(bob, resumed.Next)
	at, err := enc.ClockOf(&encounter.ClockOfInput{Member: bob})
	s.Require().NoError(err)
	s.Equal(bob, encounter.MemberID(at.Active))
	s.Equal(2, at.Round)
	s.Equal(1, count(j, "turn_started:goblin:r1"), "%v", j.entries)
}

// refusesLeavings refuses every announcement holding a left_fight.
type refusesLeavings struct{}

func (refusesLeavings) Announce(_ context.Context, _ *encounter.Encounter, crossed []encounter.Boundary) error {
	for _, b := range crossed {
		if b.Kind == encounter.LeftFight {
			return errors.New("no host knows a leaving")
		}
	}
	return nil
}

// Catches a refused leaving swallowed: a host whose hearing refuses the
// leaving refuses the transfer, with its own words.
func (s *LeftFightSuite) TestARefusedLeavingRefusesTheTransfer() {
	enc := s.sceneHeard(&downList{}, passDriver{}, zeroSheets{}, refusesLeavings{},
		encounter.MemberInput{ID: alice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 0, Y: 2}},
		encounter.MemberInput{ID: goblin, Kind: encounter.KindMonster, Position: spatial.Position{X: 0, Y: 10}},
		encounter.MemberInput{ID: wolf, Kind: encounter.KindMonster, Position: spatial.Position{X: 2, Y: 10}},
	)
	_, err := enc.Transfer(&encounter.TransferInput{Member: wolf, To: encounter.ClockWorld})
	s.Require().Error(err)
	s.Contains(err.Error(), "no host knows a leaving")
}
