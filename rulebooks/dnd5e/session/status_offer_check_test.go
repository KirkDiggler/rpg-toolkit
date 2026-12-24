// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusGuidedUnlockSuite is GuidedUnlockSuite on the statuses path: alice,
// seated, holds Guidance as the `guided` status and no condition, and tries a
// lock her bare roll misses. The check pauses at Guidance's offer after the
// roll; her answer finishes it.
type StatusGuidedUnlockSuite struct {
	suite.Suite
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	mgr        *session.Manager
}

func TestStatusGuidedUnlockSuite(t *testing.T) { suite.Run(t, new(StatusGuidedUnlockSuite)) }

func (s *StatusGuidedUnlockSuite) SetupTest() {
	s.sessions, s.encounters = newFakeSessions(), newFakeEncounters()
	// DEX 10 (+0): testDice's flat 10 misses tombDC (12) on its own.
	s.characters = newFakeCharacters(deftCharacter("alice", 10))
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{},
		TurnDriver: session.Pass{}, Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchScene(s.T(), mgr, gatedWorld(tombLock()))

	ctx := context.Background()
	stored, err := s.characters.GetCharacter(ctx, "alice")
	s.Require().NoError(err)
	stored.Conditions = nil
	stored.Statuses = append(stored.Statuses, status.Data{ID: "guided"})
	s.Require().NoError(s.characters.SaveCharacter(ctx, stored))
}

// holdsTheDie reads whether alice's stored sheet still holds Guidance.
func (s *StatusGuidedUnlockSuite) holdsTheDie() bool {
	stored, err := s.characters.GetCharacter(context.Background(), "alice")
	s.Require().NoError(err)
	for _, held := range stored.Statuses {
		if held.ID == "guided" {
			return true
		}
	}
	return false
}

// tryLock is alice's Unlock of the gate.
func (s *StatusGuidedUnlockSuite) tryLock() *session.UnlockOutput {
	out, err := s.mgr.Unlock(context.Background(), &session.UnlockInput{Session: "sess", Member: "alice", Door: "gate"})
	s.Require().NoError(err)
	return out
}

// answer answers alice's one open window.
func (s *StatusGuidedUnlockSuite) answer(choice session.Answer) {
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "alice")
	s.Require().NoError(err)
	s.Require().Len(rows, 1, "alice is asked")
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: rows[0].ID, Answer: choice,
	})
	s.Require().NoError(err)
}

// calculationOf is the roll calculation on alice's one beat named name.
func (s *StatusGuidedUnlockSuite) calculationOf(name string) session.RollCalculation {
	beats := beatsNamed(storyBeats(s.T(), s.mgr, "sess", "alice"), name)
	s.Require().Len(beats, 1, "one %s beat", name)
	var body struct {
		Calculation *session.RollCalculation `json:"calculation"`
	}
	s.Require().NoError(json.Unmarshal(beats[0].Payload, &body))
	s.Require().NotNil(body.Calculation, "the %s beat carries its calculation", name)
	return *body.Calculation
}

// doorState is the gate's state as alice reads it.
func (s *StatusGuidedUnlockSuite) doorState() string {
	doors, err := s.mgr.Doors(context.Background(), &session.DoorsInput{Session: "sess", Member: "alice"})
	s.Require().NoError(err)
	s.Require().Len(doors.Doors, 1)
	return doors.Doors[0].State
}

// TestGuidanceOffersAfterTheRollAndJoinsIt: the check stops after its d20
// with Guidance offered to the seated checker; taking it joins the die to
// the roll, the miss becomes a beaten lock, and the die is spent.
func (s *StatusGuidedUnlockSuite) TestGuidanceOffersAfterTheRollAndJoinsIt() {
	out := s.tryLock()
	s.True(out.Paused, "the check waits on alice's answer")
	s.Require().NotNil(out.Roll)
	s.Equal(10, *out.Roll, "the d20 she is deciding about")
	s.Equal(10, out.Total, "the total before the die")

	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "alice")
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	s.Equal(session.SlotNone, rows[0].Slot, "Guidance costs nothing of the turn")

	// THE WINDOW SHOWS ITS ARITHMETIC: the d20 and the sheet's part, each
	// sourced, totalling what the player decides on.
	opened := s.calculationOf(encounter.BeatRollWindowOpened)
	s.Require().Len(opened.Components, 2, "the d20 and the sheet's part")
	s.Require().NotNil(opened.Components[0].Dice)
	s.Equal(20, opened.Components[0].Dice.DieSize)
	s.Equal([]int{10}, opened.Components[0].Dice.FinalRolls)
	s.Equal("dnd5e:abilities:dex", opened.Components[1].Source.Ref, "the sheet's part names its source")
	s.Require().NotNil(opened.Components[1].Modifier)
	s.Equal(0, *opened.Components[1].Modifier, "DEX 10")
	s.Equal(10, opened.Total)

	s.answer(session.Take(""))

	// ON TAKE, THE RESULT IS THOSE PLUS THE D4.
	settled := s.calculationOf("door")
	s.Require().Len(settled.Components, 3)
	s.Equal(opened.Components, settled.Components[:2], "the window's parts, unchanged")
	guided := settled.Components[2]
	s.Equal("dnd5e:statuses:guided", guided.Source.Ref)
	s.Require().NotNil(guided.Dice)
	s.Equal(4, guided.Dice.DieSize)
	s.Equal(14, settled.Total)
	s.Equal("open", s.doorState(), "10 + 4 (a d4 rolling its own face) beats DC 12")
	s.False(s.holdsTheDie(), "the die is spent when it is taken")
}

// TestDecliningGuidanceKeepsTheDie: a no leaves the miss a miss and the die
// in hand.
func (s *StatusGuidedUnlockSuite) TestDecliningGuidanceKeepsTheDie() {
	s.True(s.tryLock().Paused)
	s.answer(session.Decline())
	s.Equal("locked", s.doorState(), "declining leaves the miss a miss")
	s.True(s.holdsTheDie(), "declining costs nothing")
}
