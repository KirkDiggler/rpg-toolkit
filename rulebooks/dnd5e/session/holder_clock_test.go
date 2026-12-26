// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// holder_clock_test.go is a count running on its holder's clock, through
// the session door (operator ruling 2026-12-25, rpg-project#1932: the clock
// a holder is on ticks its count). A member in a fight counts that fight's
// rounds; a member in free roam counts the world's; a count is carried
// across when its holder joins or leaves a fight. The session routes no
// count itself: these pin that the encounter's lapses still land.
//
// THE SCENE is the kitchen's ambush hall (kitchen_status_test.go): a
// neutral cook (a brown bear) beside alice gives Warmed up for a number of
// rounds; walking north meets the goblin past the gap and a fight forms.
// bob stands in the hall's far corner, out of the goblin's sight, in free
// roam throughout: each of his waits is one round of the world.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type HolderClockSuite struct {
	suite.Suite
	characters *fakeCharacters
	sessions   *fakeSessions
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestHolderClockSuite(t *testing.T) { suite.Run(t, new(HolderClockSuite)) }

func (s *HolderClockSuite) SetupTest() {
	s.characters, s.sessions, s.encounters = newFakeCharacters(armedFighter("alice"), armedFighter("bob")), newFakeSessions(), newFakeEncounters()
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	cook := monsterAt("cook", refs.Monsters.BrownBear().String(), 0, 0)
	cook.Faction = "kitchen"
	cook.Options = []encounter.Option{
		cookLineUntil("warm-3", "warmed-up", 3), cookLineUntil("warm-4", "warmed-up", 4),
		cookLineUntil("warm-5", "warmed-up", 5),
	}
	sc := ambushWorld(cook)
	sc.Party = append(sc.Party, sceneSeat{ID: "bob", At: spatial.Position{X: 0, Y: 7}})
	sc.Endings = nil
	sc.Field.Factions = []encounter.FactionInput{{ID: "kitchen", Mind: "cook"}}
	sc.Field.Dispositions = []encounter.DispositionInput{{
		Between: [2]encounter.FactionID{"kitchen", encounter.FactionParty}, Stance: encounter.StanceNeutral,
	}}
	launchScene(s.T(), s.mgr, sc)
	lookAgainOnStatuses(s.T(), s.mgr, s.characters, s.sessions, "sess")
}

// warmedUp says whether alice's saved sheet shows Warmed up.
func (s *HolderClockSuite) warmedUp() bool {
	return titled(heldOf(s.T(), s.mgr, "sess", "alice").Rows, "Warmed up") == 1
}

// give is the cook's line giving Warmed up for its rounds.
func (s *HolderClockSuite) give(line string) {
	_, err := s.mgr.Speak(context.Background(), &session.SpeakInput{Session: "sess", Member: "alice", Target: "cook", OptionID: line})
	s.Require().NoError(err)
	s.Require().True(s.warmedUp())
}

// bobWaits is one round of the world, bob's, in free roam.
func (s *HolderClockSuite) bobWaits() {
	_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: "bob"})
	s.Require().NoError(err)
	s.Equal(session.ClockWorld, s.turn("bob").Clock, "bob stays in free roam")
}

func (s *HolderClockSuite) turn(member string) *session.TurnOutput {
	out, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out
}

// fight walks alice into the goblin, and returns the fight's round.
func (s *HolderClockSuite) fight() int {
	out, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", Path: ambushPath()})
	s.Require().NoError(err)
	s.Require().NotNil(out.Formed, "the walk meets the goblin")
	turn := s.turn("alice")
	s.Require().Equal(session.ClockTurn, turn.Clock)
	return turn.Round
}

// nextFightRound ends every turn until the fight's round moves on, and
// returns it.
func (s *HolderClockSuite) nextFightRound() int {
	start := s.turn("alice").Round
	for i := 0; i < 8; i++ {
		turn := s.turn("alice")
		if turn.Round != start {
			return turn.Round
		}
		_, err := s.mgr.EndTurn(context.Background(), &session.EndTurnInput{Session: "sess", Member: turn.Active,
			DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", turn.Active)})
		s.Require().NoError(err)
	}
	s.FailNow("the fight's round never moved on")
	return 0
}

// Catches a fighter's count ticked by the world's rounds, or never ticked
// by the fight's: given four rounds and walked straight into the fight,
// alice keeps Warmed up through five world rounds bob raises, and loses it
// when the fight has had four rounds of its own.
func (s *HolderClockSuite) TestAFightersCountRunsOnTheFightNotTheWorld() {
	s.give("warm-4")
	first := s.fight()
	for range 5 {
		s.bobWaits()
	}
	s.True(s.warmedUp(), "five world rounds passed outside her fight")
	for round := first + 1; round < first+4; round++ {
		s.Require().Equal(round, s.nextFightRound())
		s.True(s.warmedUp(), "held at fight round %d", round)
	}
	s.Equal(first+4, s.nextFightRound())
	s.False(s.warmedUp(), "four of the fight's rounds are up")
}

// Catches a free roamer's count waiting on her own acts: alice stands still
// with three rounds of Warmed up, and loses it on the third round bob
// raises.
func (s *HolderClockSuite) TestAFreeRoamersCountRunsOnTheWorldAsAnotherExplores() {
	s.give("warm-3")
	s.bobWaits()
	s.True(s.warmedUp())
	s.bobWaits()
	s.True(s.warmedUp())
	s.bobWaits()
	s.False(s.warmedUp(), "three world rounds are up")
}

// worldRound is the world clock's round: its high-water mark, the round
// the front-runner has reached.
func (s *HolderClockSuite) worldRound() int { return s.encounters.byID["sess"].Clock.HighWater }

// worldTo has bob wait until the world clock reaches round. bob may stand
// behind the front-runner, and a wait that only catches him up raises no
// round of the world.
func (s *HolderClockSuite) worldTo(round int) {
	for i := 0; i < 8 && s.worldRound() < round; i++ {
		s.bobWaits()
	}
	s.Require().Equal(round, s.worldRound())
}

// Catches a count dropped or restarted at a fight's edge: five rounds, one
// in free roam, two in the fight, then the fight ends and the last two are
// the world clock's again, counted from where the world stands as she
// leaves.
func (s *HolderClockSuite) TestACountCarriedIntoAFightAndOutEndsAfterItsTotal() {
	s.give("warm-5")
	s.worldTo(s.worldRound() + 1)
	s.True(s.warmedUp(), "one world round")
	first := s.fight()
	s.nextFightRound()
	s.Equal(first+2, s.nextFightRound())
	s.True(s.warmedUp(), "one world round and two of the fight's")
	_, err := s.mgr.Dissolve(context.Background(), &session.DissolveInput{Session: "sess", Member: "alice", Cause: session.ByDecision()})
	s.Require().NoError(err)
	s.Equal(session.ClockWorld, s.turn("alice").Clock, "the fight is over")
	out := s.worldRound()
	s.worldTo(out + 1)
	s.True(s.warmedUp(), "four rounds in all")
	s.worldTo(out + 2)
	s.False(s.warmedUp(), "the fifth round is up")
}
