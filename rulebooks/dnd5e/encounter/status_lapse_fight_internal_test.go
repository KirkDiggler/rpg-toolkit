// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// status_lapse_fight_internal_test.go pins that a count runs on its holder's
// clock (rpg-project#1932, the operator: "the clock you are on is what ticks
// the round"): a member in a fight counts that fight's rounds, a free-roamer
// raising the world does not run a fighter's count down, and a member
// changing clock carries what is left — at Form, at both arms of Transfer and
// at Dissolve. THE SCENE is [lapseScene]: alice and bob on the world clock,
// a goblin beyond a sealed wall; the goblin's turns pass by themselves.

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

const fightApplication = "status:bless:bob"

type FightCountSuite struct {
	suite.Suite
	enc *Encounter
	rec *lapseAnnouncer
}

func TestFightCountSuite(t *testing.T) { suite.Run(t, new(FightCountSuite)) }

func (s *FightCountSuite) SetupTest() {
	s.enc, s.rec = lapseSceneInTheDark(s.T())
}

// world is the world clock's high-water.
func (s *FightCountSuite) world() uint64 {
	return uint64(s.enc.clock.ToData().HighWater) //nolint:gosec // the world round is never negative
}

// round is the running fight's round.
func (s *FightCountSuite) round() int {
	s.Require().Len(s.enc.bubbles, 1)
	r, err := s.enc.bubbles[0].Round()
	s.Require().NoError(err)
	return r
}

// at is bob's count's saved At; it fails the test when none is armed.
func (s *FightCountSuite) at() uint64 {
	for _, d := range s.enc.ToData().Lapses {
		if d.Application == fightApplication {
			return d.At
		}
	}
	s.FailNow("no count armed")
	return 0
}

// form starts a fight of bob and the goblin, bob seeing it; alice stays in
// free roam, seeing nobody.
func (s *FightCountSuite) form() {
	_, err := s.enc.form(&FormInput{Order: []MemberID{"bob", "goblin"}})
	s.Require().NoError(err)
	lightUp(s.T(), s.enc, "bob")
}

// wrap ends bob's turn; the goblin's passes by itself, so the round wraps.
func (s *FightCountSuite) wrap() {
	before := s.round()
	_, err := s.enc.EndTurn(&EndTurnInput{Member: "bob"})
	s.Require().NoError(err)
	s.Require().Equal(before+1, s.round(), "one wrap")
}

// raiseUntil has alice act on the world clock until its high-water is
// target: her first actions may only catch her up to a front-runner.
func (s *FightCountSuite) raiseUntil(target uint64) {
	for i := 0; s.world() < target; i++ {
		s.Require().Less(i, 100, "the world never reached %d", target)
		raise(s.T(), s.enc, 1)
	}
}

// TestTheWorkedExample: ten rounds, three lived in the world, a fight formed,
// left after the round-5 wrap, the world then runs on: the count lapses after
// exactly ten rounds lived — 3 + 5 + 2.
func (s *FightCountSuite) TestTheWorkedExample() {
	arm(s.T(), s.enc, "bob", fightApplication, 10)
	h := s.world()
	s.Equal(h+10, s.at())

	raise(s.T(), s.enc, 3)
	s.Require().Equal(h+3, s.world(), "alice exploring raised the world three rounds")

	s.form()
	s.Equal(uint64(8), s.at(), "seven left, carried onto the fight's round 1")

	for range 5 {
		s.wrap()
	}
	s.Require().Equal(6, s.round(), "after the round-5 wrap")
	s.Empty(s.rec.lapsesSeen(), "five of the seven fight rounds: nothing yet")

	_, err := s.enc.Transfer(&TransferInput{Member: "bob", To: ClockWorld})
	s.Require().NoError(err)
	left := s.world()
	s.Equal(left+2, s.at(), "two left, carried onto the world's high-water")

	s.raiseUntil(left + 1)
	s.Empty(s.rec.lapsesSeen(), "one of the last two")
	s.raiseUntil(left + 2)
	s.Equal([]Boundary{{Kind: StatusLapsed, Subject: "bob", Application: fightApplication}}, s.rec.lapsesSeen())
	s.Equal(left+2, s.rec.lapsesAsAnnounced()[0].WorldRound)
}

// TestAFreeRoamerDoesNotRunDownAFightersCount: alice raising the world while
// bob fights leaves bob's count where it was.
func (s *FightCountSuite) TestAFreeRoamerDoesNotRunDownAFightersCount() {
	s.form()
	arm(s.T(), s.enc, "bob", fightApplication, 2)
	s.Equal(uint64(3), s.at(), "armed in a fight: the fight's round 1 plus two")

	s.raiseUntil(s.world() + 5)
	s.Empty(s.rec.lapsesSeen(), "five world rounds raised by a free-roamer run nothing down")
	s.Equal(uint64(3), s.at())

	s.wrap()
	s.Empty(s.rec.lapsesSeen())
	s.wrap()
	s.Equal([]Boundary{{Kind: StatusLapsed, Subject: "bob", Application: fightApplication, Round: 3}}, s.rec.lapsesAsAnnounced(),
		"it lapses at the wrap to round 3, under the fight's round and no world round")
}

// TestDissolvingCarriesWhatIsLeft: the round read before the fight's round
// goes back to zero is what the members' counts are carried from.
func (s *FightCountSuite) TestDissolvingCarriesWhatIsLeft() {
	arm(s.T(), s.enc, "bob", fightApplication, 4)
	s.form()
	s.Equal(uint64(5), s.at())
	s.wrap()
	_, err := s.enc.Dissolve(&DissolveInput{Member: "bob"})
	s.Require().NoError(err)
	s.Require().Empty(s.enc.bubbles)
	s.Equal(s.world()+3, s.at(), "four less the one round lived")
}

// TestJoiningAFightCarriesWhatIsLeft: a straggler's count is carried from the
// high-water onto the round it joins at.
func (s *FightCountSuite) TestJoiningAFightCarriesWhatIsLeft() {
	_, err := s.enc.form(&FormInput{Order: []MemberID{"alice", "goblin"}})
	s.Require().NoError(err)
	lightUp(s.T(), s.enc, "alice")
	for range 2 {
		_, err = s.enc.EndTurn(&EndTurnInput{Member: "alice"})
		s.Require().NoError(err)
	}
	s.Require().Equal(3, s.round())
	arm(s.T(), s.enc, "bob", fightApplication, 4)
	h := s.world()
	s.Equal(h+4, s.at())

	_, err = s.enc.Transfer(&TransferInput{Member: "bob", To: ClockTurn})
	s.Require().NoError(err)
	s.Equal(uint64(3+4), s.at(), "four left, carried onto round 3")
}

// TestASavedFightersCountLoadsOnTheFightsRound: which clock a count runs on
// is not saved; a load reads it off the restored fight.
func (s *FightCountSuite) TestASavedFightersCountLoadsOnTheFightsRound() {
	s.form()
	arm(s.T(), s.enc, "bob", fightApplication, 2)
	rec := &lapseAnnouncer{}
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: s.enc.ToData(), Capabilities: lapseCapabilities(rec)})
	s.Require().NoError(err)
	s.enc, s.rec = loaded, rec

	s.raiseUntil(s.world() + 3)
	s.Empty(s.rec.lapsesSeen(), "the loaded count is off the world's rounds")
	s.wrap()
	s.wrap()
	s.Equal([]Boundary{{Kind: StatusLapsed, Subject: "bob", Application: fightApplication, Round: 3}}, s.rec.lapsesAsAnnounced())
}

// TestScalingAFightersCountReadsTheFightsRound: "now" for a fighter's count
// is the fight's round.
func (s *FightCountSuite) TestScalingAFightersCountReadsTheFightsRound() {
	s.form()
	s.wrap()
	arm(s.T(), s.enc, "bob", fightApplication, 6)
	s.Require().Equal(uint64(2+6), s.at())
	out, err := s.enc.ScaleStatusLapse(&ScaleStatusLapseInput{Member: "bob", Application: fightApplication, Times: 1, Over: 2})
	s.Require().NoError(err)
	s.Equal(&ScaleStatusLapseOutput{Found: true, RoundsLeft: 3}, out)
	s.Equal(uint64(2+3), s.at())
}

// TestACountDueAndUntoldFiresAsItsHolderJoinsAFight: a world round raised and
// not yet told when its holder's fight forms is told its lapse at once, under
// the round it came due on — not carried as nothing left.
func (s *FightCountSuite) TestACountDueAndUntoldFiresAsItsHolderJoinsAFight() {
	arm(s.T(), s.enc, "bob", fightApplication, 1)
	due := s.world() + 1
	raised, err := s.enc.advanceWorld("alice", 1)
	s.Require().NoError(err)
	s.Require().True(raised, "the round is raised and, until a wake pass, untold")
	s.Require().Empty(s.rec.lapsesSeen())

	s.form()
	s.Equal([]Boundary{{Kind: StatusLapsed, Subject: "bob", Application: fightApplication, WorldRound: due}}, s.rec.lapsesAsAnnounced())
	s.Empty(s.enc.ToData().Lapses)
}
