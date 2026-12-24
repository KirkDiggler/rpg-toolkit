// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StatusOfferChooserSuite is decision Q7 through a declared attack on the
// statuses path: carol swings at bob while alice, beside bob with a shield,
// holds Protection as a status. Whether alice is asked or answered for is the
// seat chooser's.
type StatusOfferChooserSuite struct {
	suite.Suite
	sessions   *fakeSessions
	encounters *fakeEncounters
	characters *fakeCharacters
	seats      *fakeSeats
	mgr        *session.Manager
}

func TestStatusOfferChooserSuite(t *testing.T) { suite.Run(t, new(StatusOfferChooserSuite)) }

func (s *StatusOfferChooserSuite) SetupTest() {
	shielded := armedFighter("alice")
	shielded.Inventory = append(shielded.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeArmor, ID: string(armor.Shield), Quantity: 1,
	})
	shielded.EquipmentSlots[character.SlotOffHand] = string(armor.Shield)
	s.sessions, s.encounters, s.seats = newFakeSessions(), newFakeEncounters(), newFakeSeats()
	s.characters = newFakeCharacters(shielded, armedFighter("bob"), armedFighter("carol"))
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: s.seats,
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{15, 5}}, TurnDriver: session.Pass{},
		Sessions: s.sessions, Encounters: s.encounters, Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	launchOnClock(s.T(), mgr, s.encounters, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(),
			Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 8, 8)}},
		Party: []sceneSeat{seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 3, 1)},
	}, []string{"alice", "bob", "carol"}, 2)

	// Statuses only: every condition the launch gave is stripped, and alice
	// holds Protection as the status it now is.
	ctx := context.Background()
	for _, id := range []string{"alice", "bob", "carol"} {
		sheet, err := s.characters.GetCharacter(ctx, id)
		s.Require().NoError(err)
		sheet.Conditions = nil
		sheet.ActionEconomy = &character.ActionEconomyData{TurnNumber: 1, ActionsRemaining: 1,
			BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30}
		if id == "alice" {
			sheet.Statuses = append(sheet.Statuses, status.Data{ID: "fighting_style_protection"})
		}
		s.Require().NoError(s.characters.SaveCharacter(ctx, sheet))
	}
}

// swing is carol's declared attack on bob.
func (s *StatusOfferChooserSuite) swing() (*session.AttackOutput, error) {
	return s.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "carol", Target: "bob",
		DeclarationID: currentAttackID(s.T(), s.mgr, "sess", "carol"),
	})
}

// reactionsLeft is what a member has left on the stored sheet.
func (s *StatusOfferChooserSuite) reactionsLeft(id string) int {
	sheet, err := s.characters.GetCharacter(context.Background(), id)
	s.Require().NoError(err)
	return sheet.ActionEconomy.ReactionsRemaining
}

// TestAPlayersProtectionIsAskedOfThatPlayer: alice is seated, so the swing
// pauses and the window is posed to her, the protector, not to carol.

func (s *StatusOfferChooserSuite) TestAPlayersProtectionIsAskedOfThatPlayer() {
	out, err := s.swing()
	s.Require().NoError(err)
	s.True(out.Paused, "the swing stopped at alice's offer")
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "alice")
	s.Require().NoError(err)
	s.Require().Len(rows, 1, "alice is asked")
	s.Equal(session.SlotReaction, rows[0].Slot)
	carol, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "carol")
	s.Require().NoError(err)
	s.Empty(carol, "not the attacker")
}

// TestDecliningAStatusOfferCostsNothing: alice says no; her reaction stays.
func (s *StatusOfferChooserSuite) TestDecliningAStatusOfferCostsNothing() {
	_, err := s.swing()
	s.Require().NoError(err)
	rows, err := s.mgr.ReactRowsForTest(context.Background(), "sess", "alice")
	s.Require().NoError(err)
	s.Require().Len(rows, 1)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{
		Session: "sess", Member: "alice", DeclarationID: rows[0].ID, Answer: session.Decline(),
	})
	s.Require().NoError(err)
	s.Equal(1, s.reactionsLeft("alice"), "declining spends nothing")
}

// TestAMonstersProtectionFiresWithoutAPause: a protector no player sits at
// (here alice with her seat cleared, Q7's unseated character, which answers
// as a monster does) is answered for: the swing does not pause and her
// reaction is spent.
func (s *StatusOfferChooserSuite) TestAMonstersProtectionFiresWithoutAPause() {
	s.Require().NoError(s.seats.SaveSeat(context.Background(), &session.SeatData{Character: "alice"}))
	out, err := s.swing()
	s.Require().NoError(err)
	s.False(out.Paused, "nobody is asked")
	s.Equal(0, s.reactionsLeft("alice"), "the taken offer is paid at the door")
}
