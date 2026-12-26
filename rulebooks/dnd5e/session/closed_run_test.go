// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// closed_run_test.go is rpg-project#989's rule that a run that closes keeps
// nothing up: when an ending closes the run, each member leaves it as Exit
// makes them leave, so the stored sheets of a closed run hold no cast and no
// cast-kept condition from it. The cast in every test is a REAL Guidance cast
// through the Cast door, on the speak hall with an ending the fighter reaches.

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// endingHall is the cleric's hall with an ending: it fires when alice reaches
// the cell beside her.
func endingHall() scene {
	hall := clericHallScene()
	hall.Endings = []encounter.EndingInput{{
		Key: "out", Trigger: encounter.TriggerReachedPosition{Position: spatial.Position{X: 3, Y: 1}, Member: "alice"},
	}}
	return hall
}

// theRunCloses is alice reaching the ending, with the cleric's cast standing.
func (s *waitingCheckBase) theRunCloses() {
	s.clericHallOn([]int{6, 1}, endingHall())
	s.Require().NoError(s.step("alice", 3, 1), "alice reaches the ending")
	status, err := s.mgr.Status(context.Background(), &session.StatusInput{Session: "sess"})
	s.Require().NoError(err)
	s.Require().False(status.Open, "precondition: the ending closed the run")
}

// 1. Both stored sheets hold nothing of the cast once the run is over.
func (s *ClosedRunSuite) TestARunThatClosesByAnEndingKeepsNoCastOnEitherSheet() {
	s.theRunCloses()

	s.False(s.holds("alice", refs.Conditions.Guided()), "the fighter carries no Guided")
	s.False(s.keepsTheCast(), "the cleric holds no cast and is not concentrating")
}

// 2. Unseated, the caster can equip after the close.
func (s *ClosedRunSuite) TestTheCasterEquipsAfterTheRunClosed() {
	cleric := func() {
		c := s.characters.byID["cleric"]
		c.Inventory = append(c.Inventory, character.InventoryItemData{
			Type: shared.EquipmentTypeWeapon, ID: string(weapons.Mace), Quantity: 1,
		})
	}
	s.theRunCloses()
	cleric()

	_, err := s.mgr.Equip(context.Background(), &session.EquipInput{
		Character: "cleric", Slot: string(character.SlotMainHand), Item: string(weapons.Mace),
	})

	s.Require().NoError(err, "the unseated cleric draws a mace")
}

// 3. The party launches again over the closed run, and nobody carries the cast.
func (s *ClosedRunSuite) TestThePartyLaunchesAgainAfterTheRunClosed() {
	s.theRunCloses()
	two := clericHallScene()
	two.Session = "two"

	_, err := hostLaunch(s.mgr, context.Background(), sceneInput(two))

	s.Require().NoError(err, "the party is launched again")
	s.False(s.holds("alice", refs.Conditions.Guided()))
	s.False(s.keepsTheCast())
}

// 6. A member leaving whose cast-kept die was the hold's last target takes the
// die off their stored sheet, not only the cast off the caster's.
func (s *ClosedRunSuite) TestTheMemberACastIsOnLeavesWithoutTheDieOnTheirStoredSheet() {
	s.clericHall([]int{6, 1})

	_, err := s.mgr.Exit(context.Background(), &session.ExitInput{At: hostTime, Session: "sess", Member: "alice"})
	s.Require().NoError(err)

	s.False(s.holds("alice", refs.Conditions.Guided()), "the die left with her")
	s.False(s.keepsTheCast(), "and the cast, whose only target she was, is over")
}
