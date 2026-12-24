// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// CannotActLiveSuite is the sleep scene ([newSleepScene]) with statuses live
// ([session.Config.StatusesLive]) and every creature holding statuses and no
// condition: Asleep is held as a status, and a paid verb it refuses is
// refused in the session's word, naming what holds the payer.
type CannotActLiveSuite struct {
	suite.Suite
	s *sleepScene
}

func TestCannotActLiveSuite(t *testing.T) { suite.Run(t, new(CannotActLiveSuite)) }

func (s *CannotActLiveSuite) SetupTest() {
	s.s = launchSleepScene(s.T(), armedFighter("alice"), true, session.Pass{}, true)
	for _, sheet := range s.s.chars.byID {
		sheet.Conditions = nil
	}
	for i := range s.s.sessions.byID["sess"].NPCs {
		s.s.sessions.byID["sess"].NPCs[i].Conditions = nil
	}
}

// TestAnAsleepPayerIsRefusedAnAttackNamingWhatHoldsHer: the positive first
// (awake, the attack resolves), then a second scene where the cook's line
// gives alice Asleep as a status and her attack is refused as
// [session.CannotActError] naming it.
func (s *CannotActLiveSuite) TestAnAsleepPayerIsRefusedAnAttackNamingWhatHoldsHer() {
	row := s.s.offer(session.VerbAttack, "")
	s.Require().NoError(s.s.attack(row.ID), "awake, she may attack")

	s.SetupTest()
	s.Require().NoError(s.s.speak("sleep"))
	alice := s.s.chars.byID["alice"]
	s.Require().Empty(alice.Conditions, "precondition: Asleep is not a condition")
	s.Require().NotEmpty(alice.Statuses, "Asleep is held as a status")
	row = s.s.offer(session.VerbAttack, "")

	assertCannotAct(s.T(), s.s.attack(row.ID))
}

// TestAStowHeldBackByAStatusIsRefusedNamingWhatHoldsHer: the positive first
// (awake, the action-priced stow is paid), then a scene where the cook's line
// gives alice an act-only status and the stow is refused by the door as
// [session.CannotActError] naming it, with nothing written.
func (s *CannotActLiveSuite) TestAStowHeldBackByAStatusIsRefusedNamingWhatHoldsHer() {
	s.Require().NoError(s.s.equip(character.SlotMainHand, ""), "awake, she may stow")

	s.SetupTest()
	s.Require().NoError(s.s.speak("still"))
	alice := s.s.chars.byID["alice"]
	s.Require().Empty(alice.Conditions, "precondition: the hold is not a condition")
	s.Require().NotEmpty(alice.Statuses, "the hold is a status")

	s.s.refusesWithoutWriting(func(err error) { assertCannotAct(s.T(), err) },
		func() error { return s.s.equip(character.SlotMainHand, "") })
}
