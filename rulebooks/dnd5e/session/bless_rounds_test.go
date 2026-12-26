// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// bless_rounds_test.go is a spell's duration on its caster's clock, through
// the session door (operator ruling 2026-12-25, rpg-project#1932: spells run
// on rounds, and the count is the CASTER's). Bless is ten rounds on alice,
// who cast it: whatever bob, who holds it, or carol, who explores, are
// doing, it is alice's clock that runs it down, the world's in free roam
// and her fight's in a fight, carried across.
//
// THE SCENE is the ambush hall (fight_starts_test.go): alice, a cleric who
// knows Bless, stands at its south end beside bob; walking north meets the
// goblin past the gap and a fight forms. carol stands in the far corner,
// out of the goblin's sight, in free roam throughout: her waits raise the
// world's rounds.

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type BlessRoundsSuite struct {
	suite.Suite
	characters *fakeCharacters
	encounters *fakeEncounters
	mgr        *session.Manager
}

func TestBlessRoundsSuite(t *testing.T) { suite.Run(t, new(BlessRoundsSuite)) }

func (s *BlessRoundsSuite) SetupTest() {
	alice := blessCleric()
	alice.ID, alice.PlayerID, alice.Name = "alice", "player-alice", "Alice"
	s.characters, s.encounters = newFakeCharacters(alice, armedFighter("bob"), armedFighter("carol")), newFakeEncounters()
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, StaleTargetPolicy: session.StaleTargetRefuse,
		Sessions: sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	sc := ambushWorld()
	sc.Party = append(sc.Party, sceneSeat{ID: "bob", At: spatial.Position{X: 0, Y: 0}},
		sceneSeat{ID: "carol", At: spatial.Position{X: 0, Y: 7}})
	sc.Endings = nil
	launchScene(s.T(), s.mgr, sc)
	lookAgainOnStatuses(s.T(), s.mgr, s.characters, sessions, "sess")
}

// bless is alice casting Bless on bob, and the world's round it was cast in.
func (s *BlessRoundsSuite) bless() int {
	s.T().Helper()
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	i := slices.IndexFunc(out.Declarations, func(d session.Declaration) bool {
		return d.Verb == session.VerbCast && d.Spell != nil && d.Spell.Ref == refs.Spells.Bless().String()
	})
	s.Require().GreaterOrEqual(i, 0, "alice is offered Bless")
	_, err = s.mgr.Cast(context.Background(), &session.CastInput{Session: "sess", Member: "alice",
		DeclarationID: out.Declarations[i].ID, Targets: []string{"bob"}})
	s.Require().NoError(err)
	s.Require().True(s.blessed(), "bob is blessed")
	return s.worldRound()
}

// blessed says whether bob's stored sheet holds Bless.
func (s *BlessRoundsSuite) blessed() bool {
	return slices.ContainsFunc(s.characters.byID["bob"].Statuses, func(d status.Data) bool { return d.ID == "blessed" })
}

func (s *BlessRoundsSuite) turn(member string) *session.TurnOutput {
	out, err := s.mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return out
}

// worldRound is the world clock's round: its high-water mark.
func (s *BlessRoundsSuite) worldRound() int { return s.encounters.byID["sess"].Clock.HighWater }

// worldTo has carol wait until the world clock reaches round.
func (s *BlessRoundsSuite) worldTo(round int) {
	s.T().Helper()
	for i := 0; i < 16 && s.worldRound() < round; i++ {
		_, err := s.mgr.Wait(context.Background(), &session.WaitInput{Session: "sess", Member: "carol"})
		s.Require().NoError(err)
		s.Require().Equal(session.ClockWorld, s.turn("carol").Clock, "carol stays in free roam")
	}
	s.Require().Equal(round, s.worldRound())
}

// fight walks alice into the goblin, and returns the fight's round.
func (s *BlessRoundsSuite) fight() int {
	s.T().Helper()
	out, err := s.mgr.Move(context.Background(), &session.MoveInput{Session: "sess", Member: "alice", Path: ambushPath()})
	s.Require().NoError(err)
	s.Require().NotNil(out.Formed, "the walk meets the goblin")
	turn := s.turn("alice")
	s.Require().Equal(session.ClockTurn, turn.Clock)
	return turn.Round
}

// nextFightRound ends every turn until the fight's round moves on, and
// returns it.
func (s *BlessRoundsSuite) nextFightRound() int {
	s.T().Helper()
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

// dissolve ends alice's fight.
func (s *BlessRoundsSuite) dissolve() {
	s.T().Helper()
	_, err := s.mgr.Dissolve(context.Background(), &session.DissolveInput{Session: "sess", Member: "alice", Cause: session.ByDecision()})
	s.Require().NoError(err)
	s.Require().Equal(session.ClockWorld, s.turn("alice").Clock, "the fight is over")
}

// Catches a duration counted on turns, or on bob's clock rather than the
// caster's: alice casts Bless on bob and stands still while carol explores;
// the tenth round of the world ends it on bob.
func (s *BlessRoundsSuite) TestBlessEndsOnBobAfterTenWorldRoundsAsCarolExplores() {
	cast := s.bless()
	s.worldTo(cast + 9)
	s.True(s.blessed(), "nine rounds of the world")
	s.worldTo(cast + 10)
	s.False(s.blessed(), "ten rounds of the world are up")
}

// Catches a fighting caster's count run down by the world, or not by her
// fight, or ended with the fight: alice casts Bless and walks into the
// goblin; twelve rounds carol raises outside it change nothing, two of the
// fight's own run it down, and the fight's end with rounds left keeps it.
func (s *BlessRoundsSuite) TestFreeRoamRoundsDoNotRunAFightingCastersBlessDown() {
	s.bless()
	s.fight()
	s.worldTo(s.worldRound() + 12)
	s.True(s.blessed(), "twelve world rounds passed outside her fight")
	s.nextFightRound()
	s.nextFightRound()
	s.True(s.blessed(), "two of the fight's rounds")
	s.dissolve()
	s.True(s.blessed(), "the fight's end keeps Bless with rounds left")
}

// Catches a count dropped or restarted at a fight's edge: one world round
// before the fight, three of the fight's, then the last six are the world's
// again, counted from where the world stands as the fight ends.
func (s *BlessRoundsSuite) TestBlessCarriedIntoAFightAndOutEndsAfterTenInAll() {
	cast := s.bless()
	s.worldTo(cast + 1)
	first := s.fight()
	s.nextFightRound()
	s.nextFightRound()
	s.Equal(first+3, s.nextFightRound())
	s.True(s.blessed(), "one world round and three of the fight's")
	s.dissolve()
	out := s.worldRound()
	s.worldTo(out + 5)
	s.True(s.blessed(), "nine rounds in all")
	s.worldTo(out + 6)
	s.False(s.blessed(), "the tenth round is up")
}
