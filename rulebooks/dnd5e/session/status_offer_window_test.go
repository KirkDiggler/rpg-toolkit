// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// StatusOfferWindowSuite is session-plan P6 on the statuses path: with
// statuses live ([session.Config.StatusesLive]) and no creature holding a
// condition, a skeleton walking out of a seated fighter's reach stops at the
// opportunity attack the fighter's status offers, the window is stored whole
// and answered through React. It borrows ReactWindowSuite's scenes and
// readers; only the manager differs.
type StatusOfferWindowSuite struct {
	suite.Suite
	rw *ReactWindowSuite
}

func TestStatusOfferWindowSuite(t *testing.T) { suite.Run(t, new(StatusOfferWindowSuite)) }

func (s *StatusOfferWindowSuite) SetupTest() {
	s.rw = &ReactWindowSuite{}
	s.rw.SetT(s.T())
	s.rw.SetupTest()
}

// statusesLive is a manager over the borrowed repositories with statuses
// live, the one switch every test here turns on.
func (s *StatusOfferWindowSuite) statusesLive(driver session.TurnDriver) *session.Manager {
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.DiscardActs{}, Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{}, Dice: testDice{},
		TurnDriver: driver, Sessions: s.rw.sessions, Encounters: s.rw.encounters, Characters: s.rw.characters,
	})
	s.Require().NoError(err)
	return mgr
}

// fighterAndSkeleton launches a fighter beside a skeleton that walks out of
// her reach on its turn, ends her turn, and returns the manager with her
// window standing. Every creature holds statuses only.
func (s *StatusOfferWindowSuite) fighterAndSkeleton() *session.Manager {
	mgr := s.statusesLive(&pathWalker{
		paths:  map[string][]spatial.Position{"skel-1": {hexCell(4, 0), hexCell(5, 0)}},
		walked: map[string]bool{},
	})
	s.rw.start(mgr, []sceneSeat{seatAt("fighter", 2, 0)}, reactSkeleton("skel-1", 3, 0))
	s.statusesOnly()
	s.rw.endTurn(mgr, "fighter")
	return mgr
}

// statusesOnly strips every condition the launch gave, from the fighter's
// stored sheet and the skeleton's spawned one, so every call takes the
// statuses path (until the flip, creatures hold both, and a call that meets a
// condition runs legacy). The statuses they hold stay, and the fighter is
// given the opportunity attack as a status by hand: its giving at creation is
// the character draft's and the NPC mint's (session-plan P-rows), not built
// yet.
func (s *StatusOfferWindowSuite) statusesOnly() { s.statusesOnlyFor("fighter") }

// statusesOnlyFor is [StatusOfferWindowSuite.statusesOnly] for the seated
// characters named.
func (s *StatusOfferWindowSuite) statusesOnlyFor(characters ...string) {
	ctx := context.Background()
	for _, id := range characters {
		stored, err := s.rw.characters.GetCharacter(ctx, id)
		s.Require().NoError(err)
		stored.Conditions = nil
		stored.Statuses = append(stored.Statuses, status.FreeReactions()...)
		s.Require().NoError(s.rw.characters.SaveCharacter(ctx, stored))
	}
	data, err := s.rw.sessions.GetSession(ctx, "sess")
	s.Require().NoError(err)
	for i := range data.NPCs {
		data.NPCs[i].Conditions = nil
	}
	s.Require().NoError(s.rw.sessions.SaveSession(ctx, data))
}

// reactRow is the fighter's one open REACT row, or the zero value when
// nothing is asked of her.
func (s *StatusOfferWindowSuite) reactRow(mgr *session.Manager) session.Declaration {
	rows, err := mgr.ReactRowsForTest(context.Background(), "sess", "fighter")
	s.Require().NoError(err)
	s.Require().LessOrEqual(len(rows), 1)
	if len(rows) == 0 {
		return session.Declaration{}
	}
	return rows[0]
}

// TestAPausedOpportunityAttackResumesWithTheAnswer: the step stops at the
// fighter's offer, her row shows the offer and its price (one reaction), and
// her answer resumes the step: a decline spends nothing and the skeleton walks
// on.
func (s *StatusOfferWindowSuite) TestAPausedOpportunityAttackResumesWithTheAnswer() {
	mgr := s.fighterAndSkeleton()
	row := s.reactRow(mgr)
	s.Require().NotEmpty(row.ID, "the step stopped at the fighter's offer")
	s.Equal(session.SlotReaction, row.Slot)
	s.Equal([]session.CostComponent{{Currency: session.CurrencyReaction, Needed: 1}}, row.Cost,
		"the row states the price the courier stated")
	s.Equal(hexCell(3, 0), s.rw.where(mgr, "skel-1"), "the step waits on the answer")

	_, err := mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: session.Decline(),
	})
	s.Require().NoError(err)
	s.Equal(1, s.rw.reactionsLeft("fighter"), "declining spends nothing")
	s.Empty(s.rw.reactionBeats(mgr, "fighter"), "and swings at nobody")
	s.Equal(hexCell(5, 0), s.rw.where(mgr, "skel-1"), "the answer takes the step and resumes the turn")
}

// TestATakenOpportunityAttackSpendsTheReaction: a yes pays at the door and
// swings. Two fighters are asked at one step, so the step (and the round)
// waits on the second answer: the taker's reaction is seen spent as the take
// saved it. When the second declines, the skeleton's turn finishes, the round
// ticks, and the taker's next turn refreshes the spent reaction.
func (s *StatusOfferWindowSuite) TestATakenOpportunityAttackSpendsTheReaction() {
	mgr := s.statusesLive(&pathWalker{
		paths:  map[string][]spatial.Position{"skel-1": {hexCell(4, 0), hexCell(5, 0)}},
		walked: map[string]bool{},
	})
	s.rw.start(mgr, []sceneSeat{seatAt("fighter", 2, 0), seatAt("second", 2, 1)}, reactSkeleton("skel-1", 3, 0))
	s.statusesOnlyFor("fighter", "second")
	s.rw.endTurn(mgr, "fighter")
	s.rw.endTurn(mgr, "second")
	row := s.reactRow(mgr)
	s.Require().NotEmpty(row.ID, "control: the fighter is asked")
	s.Require().NotEmpty(s.rw.reactRow(mgr, "second").ID, "control: and so is the second, at once")
	s.Require().Equal(1, s.rw.reactionsLeft("fighter"))

	_, err := mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: session.Take(""),
	})
	s.Require().NoError(err)
	s.Equal(0, s.rw.reactionsLeft("fighter"), "taking spends the taker's reaction")
	s.Len(s.rw.reactionBeats(mgr, "fighter"), 1, "the swing is told")
	s.Equal(hexCell(3, 0), s.rw.where(mgr, "skel-1"), "the step waits on the second answer")

	s.rw.react(mgr, "second", session.Decline())
	s.Equal(hexCell(5, 0), s.rw.where(mgr, "skel-1"), "the last answer takes the step and resumes the turn")
	s.Equal(1, s.rw.reactionsLeft("fighter"), "the spent reaction refreshes at her next turn start")
}

// TestAStaleWindowIsRefused: a window stored at version 1, before a status's
// offer could stop a call, is refused with ErrStalePause and charges nothing.
func (s *StatusOfferWindowSuite) TestAStaleWindowIsRefused() {
	mgr := s.fighterAndSkeleton()
	row := s.reactRow(mgr)
	s.Require().NotEmpty(row.ID)

	stored := s.rw.sessions.byID["sess"]
	rewritten := false
	for i := range stored.Windows.Windows {
		if string(stored.Windows.Windows[i].Audience) != "fighter" {
			continue
		}
		var window map[string]any
		s.Require().NoError(json.Unmarshal(stored.Windows.Windows[i].Payload, &window))
		window["version"] = 1
		raw, err := json.Marshal(window)
		s.Require().NoError(err)
		stored.Windows.Windows[i].Payload = raw
		rewritten = true
	}
	s.Require().True(rewritten, "control: the fighter's window is stored")

	_, err := mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: session.Take(""),
	})
	s.Require().ErrorIs(err, session.ErrStalePause)
	s.Equal(1, s.rw.reactionsLeft("fighter"), "nothing was charged")
	s.Empty(s.rw.reactionBeats(mgr, "fighter"), "nothing was swung")
}
