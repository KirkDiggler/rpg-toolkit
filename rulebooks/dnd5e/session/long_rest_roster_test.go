// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// long_rest_roster_test.go is rpg-project#989's rule for the entries beside a
// check: a resolution loads everyone its outcome can touch and saves every
// sheet it changes. The cast in every test is a REAL Guidance cast through the
// Cast door (check_roster_test.go's hall), never a condition written onto a
// stored sheet.

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// relaunch is a second run over the same stored sheets, as when the first run
// closed on its own: a run that closes that way clears its seats and departs
// nobody, so the cast stays on the sheets.
func (s *waitingCheckBase) relaunch() {
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: &sequenceDice{rolls: []int{6, 1}}, TurnDriver: session.Pass{},
		Sessions: sessions, Encounters: newFakeEncounters(), Characters: s.characters,
	})
	s.Require().NoError(err)
	s.mgr = mgr
	s.run = "two"
	two := clericHallScene()
	two.Session = "two"
	_, err = mgr.Launch(context.Background(), sceneInput(two))
	s.Require().NoError(err, "the party is launched again over the cast the first run left")
	lookAgainOnStatuses(s.T(), mgr, s.characters, sessions, s.run)
}

// 1. A long rest at first admission over another member's cast.
func (s *CastKeptCheckSuite) TestAFirstAdmissionRestOverAnotherMembersCastLeavesTheRunSound() {
	s.clericHall([]int{6, 1})

	s.relaunch()

	s.False(s.holds("alice", refs.Conditions.Guided()), "the rest ended the die")
	s.False(s.keepsTheCast(), "and the cast that kept it up")
	_, err := s.mgr.Move(context.Background(), &session.MoveInput{
		Session: "two", Member: "cleric", Path: []spatial.Position{hexCell(3, 2)},
	})
	s.Require().NoError(err, "the cleric acts")
	for _, who := range []string{"alice", "cleric"} {
		_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "two", Member: who})
		s.Require().NoError(err, "%s leaves", who)
	}
}

// 2. Equip by the member the cast is on.
func (s *CastKeptCheckSuite) TestEquippingUnderAnotherMembersCastLeavesBothSheetsBindable() {
	s.clericHall([]int{6, 1})

	_, err := s.mgr.Unequip(context.Background(), &session.UnequipInput{Character: "alice", Slot: string(character.SlotMainHand)})
	s.Require().NoError(err, "alice puts her weapon away under the cleric's cast")

	s.True(s.holds("alice", refs.Conditions.Guided()), "equipping ends only what equipment granted")
	s.True(s.keepsTheCast())
	s.theClericActs()
	s.bothLeave()
}

// 3. Equip by the member who keeps the cast up: the cleric draws a mace.
func (s *CastKeptCheckSuite) TestAMemberKeepingACastUpCanEquip() {
	s.clericHall([]int{6, 1})
	cleric := s.characters.byID["cleric"]
	cleric.Inventory = append(cleric.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeWeapon, ID: string(weapons.Mace), Quantity: 1,
	})

	_, err := s.mgr.Equip(context.Background(), &session.EquipInput{
		Character: "cleric", Slot: string(character.SlotMainHand), Item: string(weapons.Mace),
	})
	s.Require().NoError(err, "the cleric draws a mace while her cast stands")

	s.True(s.holds("alice", refs.Conditions.Guided()), "equipping ends nothing the cast keeps up")
	s.True(s.keepsTheCast())
	s.Require().NoError(s.step("alice", 3, 1), "the member the cast is on acts")
	s.bothLeave()
}

// 4. The same door empties a slot.
func (s *CastKeptCheckSuite) TestAMemberKeepingACastUpCanUnequip() {
	s.clericHall([]int{6, 1})
	cleric := s.characters.byID["cleric"]
	cleric.Inventory = append(cleric.Inventory, character.InventoryItemData{
		Type: shared.EquipmentTypeWeapon, ID: string(weapons.Mace), Quantity: 1,
	})
	cleric.EquipmentSlots = character.EquipmentSlots{character.SlotMainHand: string(weapons.Mace)}

	_, err := s.mgr.Unequip(context.Background(), &session.UnequipInput{
		Character: "cleric", Slot: string(character.SlotMainHand),
	})
	s.Require().NoError(err, "the cleric puts her mace away while her cast stands")

	s.True(s.keepsTheCast())
	s.Require().NoError(s.step("alice", 3, 1), "the member the cast is on acts")
	s.bothLeave()
}
