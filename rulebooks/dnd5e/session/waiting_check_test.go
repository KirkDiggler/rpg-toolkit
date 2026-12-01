// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// waiting_check_test.go is rpg-project#989's rule: in free roam a check that
// waits on its member's roll holds only the member it asks. One behaviour per
// test, on the small speak hall (SpeakWorldSuite's) or the Unlock suite's
// gate, never the castle.

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

type WaitingCheckSuite struct {
	suite.Suite

	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
}

func TestWaitingCheckSuite(t *testing.T) {
	suite.Run(t, new(WaitingCheckSuite))
}

func (s *WaitingCheckSuite) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
}

// guide hands a member a Guidance die on their stored sheet, so their check
// stops after the d20 and asks.
func (s *WaitingCheckSuite) guide(id string) {
	ctx := context.Background()
	stored, err := s.characters.GetCharacter(ctx, id)
	s.Require().NoError(err)
	condition, err := conditions.NewGuidedCondition(conditions.NewGuidedConditionInput{
		MemberID: id, SourceID: "cleric-1", SourceRef: refs.Spells.Guidance(),
	})
	s.Require().NoError(err)
	raw, err := condition.ToJSON()
	s.Require().NoError(err)
	stored.Conditions = append(stored.Conditions, raw)
	s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
}

// hall opens the speak hall with alice and bob and a neutral goblin, free
// roam, over the given dice.
func (s *WaitingCheckSuite) hall(rolls []int) {
	s.characters = newFakeCharacters(talkingFighter("alice"), talkingFighter("bob"))
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.DiscardActs{},
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: rolls}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr

	goblin := monsterAt("goblin", refs.Monsters.Goblin().String(), 5, 1)
	goblin.Faction = "goblins"
	goblin.Options = []encounter.Option{threatLine(), appealLine()}
	launchScene(s.T(), mgr, scene{
		Field: encounter.FieldInput{
			Canvas:   pointyCanvas(),
			Regions:  []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)},
			Factions: []encounter.FactionInput{{ID: "goblins"}},
			Dispositions: []encounter.DispositionInput{{
				Between: [2]encounter.FactionID{"goblins", encounter.FactionParty},
				Stance:  encounter.StanceNeutral,
			}},
		},
		Party:    []sceneSeat{seatAt("alice", 2, 1), seatAt("bob", 2, 2)},
		Monsters: []dungeonspec.MonsterPlacement{goblin},
	})
}

func (s *WaitingCheckSuite) appeal(member string) (*session.SpeakOutput, error) {
	return s.mgr.Speak(context.Background(), &session.SpeakInput{
		Session: "sess", Member: member, Target: "goblin", OptionID: "appeal",
	})
}

func (s *WaitingCheckSuite) step(member string, col, row int) error {
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "sess", Member: member, Path: []spatial.Position{hexCell(col, row)},
	})
	return err
}

func (s *WaitingCheckSuite) rowsOf(member string) map[session.Verb]session.Declaration {
	out, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: member})
	s.Require().NoError(err)
	return declarationsByVerb(out.Declarations)
}

// aliceWaits poses alice's checked line and leaves her roll waiting.
func (s *WaitingCheckSuite) aliceWaits() {
	out, err := s.appeal("alice")
	s.Require().NoError(err)
	s.Require().True(out.Paused, "alice holds a die and the machine stopped to ask")
}

// windowsOf is the audiences a refusal names.
func (s *WaitingCheckSuite) windowsOf(err error) []string {
	var open *session.WindowOpenError
	s.Require().True(errors.As(err, &open), "refused as a window open: %v", err)

	return open.Audiences
}

// 1. Another member plays on.
func (s *WaitingCheckSuite) TestAnotherMemberMovesAndSpeaksWhileTheAskedMembersRollWaits() {
	s.hall([]int{6, 15, 15, 15})
	s.guide("alice")
	s.aliceWaits()

	s.Require().NoError(s.step("bob", 3, 2), "bob walks")
	out, err := s.appeal("bob")
	s.Require().NoError(err, "bob speaks to the same creature")
	s.False(out.Paused)

	row, ok := s.rowsOf("bob")[session.VerbSpeak]
	s.Require().True(ok)
	if row.Why != nil {
		s.NotEqual(session.ShortfallWindowOpen, row.Why.Reason, "bob's panel is whole")
	}
	_, held := s.rowsOf("alice")[session.VerbReact]
	s.True(held, "and alice's question still stands")
}

// 2. The asked member's second line is refused, naming their window.
func (s *WaitingCheckSuite) TestTheAskedMembersSecondCheckedLineIsRefusedNamingTheirWindow() {
	s.hall([]int{6, 15, 15})
	s.guide("alice")
	s.aliceWaits()

	_, err := s.appeal("alice")
	s.Require().ErrorIs(err, session.ErrWindowOpen)
	s.Equal([]string{"alice"}, s.windowsOf(err))
}

// 3. The asked member may walk.
func (s *WaitingCheckSuite) TestTheAskedMemberMayWalkWhileTheirRollWaits() {
	s.hall([]int{6, 15})
	s.guide("alice")
	s.aliceWaits()

	s.Require().NoError(s.step("alice", 1, 1))
}

// 7. A fight forming freezes the table again, and the roll is not released.
func (s *WaitingCheckSuite) TestAFightFormingUnderAWaitingRollFreezesTheTableAgain() {
	s.hall([]int{6, 15, 15})
	s.guide("alice")
	s.aliceWaits()
	s.Require().NoError(s.step("bob", 3, 2), "precondition: bob walks while the table is at peace")

	authorTurnClock(s.T(), s.encounters, "sess", []string{"alice", "goblin"}, 1)

	err := s.step("bob", 4, 2)
	s.Require().ErrorIs(err, session.ErrWindowOpen, "the fight freezes everyone")
	s.Equal([]string{"alice"}, s.windowsOf(err))
	_, held := s.rowsOf("alice")[session.VerbReact]
	s.True(held, "and alice's roll is still waiting, not released")
}

// 8. A check asked of a member on the turn clock freezes everyone.
func (s *WaitingCheckSuite) TestACheckOnTheTurnClockStillFreezesEveryone() {
	s.hall([]int{6, 15, 15})
	s.guide("alice")
	authorTurnClock(s.T(), s.encounters, "sess", []string{"alice", "goblin"}, 0)
	s.aliceWaits()

	err := s.step("bob", 3, 2)
	s.Require().ErrorIs(err, session.ErrWindowOpen)
	s.Equal([]string{"alice"}, s.windowsOf(err))
}

// 9. Two members each wait on their own roll, each held by their own.
func (s *WaitingCheckSuite) TestTwoMembersEachWaitOnTheirOwnRollAndAreHeldOnlyByIt() {
	s.hall([]int{6, 6, 15, 15})
	s.guide("alice")
	s.guide("bob")
	s.aliceWaits()
	s.Require().NoError(s.step("bob", 3, 2))
	out, err := s.appeal("bob")
	s.Require().NoError(err, "bob is not held by alice's window")
	s.Require().True(out.Paused)

	_, err = s.appeal("alice")
	s.Equal([]string{"alice"}, s.windowsOf(err), "alice is held by hers alone")
	_, err = s.appeal("bob")
	s.Equal([]string{"bob"}, s.windowsOf(err), "bob by his alone")
	s.Require().NoError(s.step("alice", 1, 1), "and each may still walk")
}

// 10. A rest waits on every waiting roll.
func (s *WaitingCheckSuite) TestARestWaitsOnEveryWaitingRoll() {
	s.hall([]int{6, 15})
	s.guide("alice")
	s.aliceWaits()

	_, err := s.mgr.Rest(context.Background(), &session.RestInput{
		Session: "sess", Kind: session.RestShort, Resters: []session.Rester{{Member: "bob"}},
	})
	s.Require().ErrorIs(err, session.ErrWindowOpen)
	s.Equal([]string{"alice"}, s.windowsOf(err))
}

// 11. An Unlock check in free roam follows the same rule.
func (s *WaitingCheckSuite) TestAnUnlockCheckInFreeRoamHoldsOnlyItsMember() {
	s.characters = newFakeCharacters(deftCharacter("alice", 10), deftCharacter("bob", 10))
	mgr, err := session.NewManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.DiscardActs{},
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	world := gatedWorld(tombLock())
	world.Party = append(world.Party, seatAt("bob", 3, 2))
	launchScene(s.T(), mgr, world)
	s.guide("alice")

	out, err := mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	s.Require().True(out.Paused)

	s.Require().NoError(s.step("bob", 2, 2), "bob plays on")
	_, err = mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Equal([]string{"alice"}, s.windowsOf(err), "alice is held")
}
