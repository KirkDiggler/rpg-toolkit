// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"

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
	s.s = s.launch(session.Pass{})
}

// launch is the sleep scene, statuses live, every creature stripped to its
// statuses, its monsters driven by driver.
//
// The cook also offers two lines giving Warmed up, a site status that takes
// nothing away: "warm" to alice, "warm-guard" to the cook. A sheet read with
// no game cannot read a site status and fails closed (cannot act), so a
// warmed creature that still acts is the proof its sheet was handed the
// session's game, by session's loader and by the courier's alike.
func (s *CannotActLiveSuite) launch(driver session.TurnDriver) *sleepScene {
	warmGuard := cookLine("warm-guard", "warmed-up", warmedUp)
	warmGuard.Grants[0].Consequence.ApplyStatus.To = "spoken_to"
	scene := launchSleepScene(s.T(), armedFighter("alice"), true, driver, true,
		cookLine("warm", "warmed-up", warmedUp), warmGuard)
	for _, sheet := range scene.chars.byID {
		sheet.Conditions = nil
	}
	for i := range scene.sessions.byID["sess"].NPCs {
		scene.sessions.byID["sess"].NPCs[i].Conditions = nil
	}
	return scene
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

// TestAnAsleepCreaturesOffersAreUnavailableNamingAsleep: awake and holding
// Warmed up, the attack and Dodge rows are available; held asleep as a status, the live sheet's
// own slots answer that she cannot act, and each row says so, naming Asleep.
func (s *CannotActLiveSuite) TestAnAsleepCreaturesOffersAreUnavailableNamingAsleep() {
	dodge := refs.CombatAbilities.Dodge().String()
	s.Require().NoError(s.s.speak("warm"))
	s.Require().Empty(s.s.chars.byID["alice"].Conditions, "precondition: Warmed up is not a condition")
	s.Require().NotEmpty(s.s.chars.byID["alice"].Statuses, "she holds Warmed up, a site status")
	s.Require().True(s.s.offer(session.VerbAttack, "").Available, "awake and warmed, she may attack")
	s.Require().True(s.s.offer(session.VerbActivate, dodge).Available, "awake and warmed, she may dodge")

	s.Require().NoError(s.s.speak("sleep"))
	s.Require().Empty(s.s.chars.byID["alice"].Conditions, "precondition: Asleep is not a condition")

	assertHeldOffer(s.T(), s.s.offer(session.VerbAttack, ""), cannotActSentence)
	assertHeldOffer(s.T(), s.s.offer(session.VerbActivate, dodge), cannotActSentence)
}

// TestAnAsleepMonstersTurnEndsWithNoStrike: the same guard, warmed and made
// hostile by alice's swing, strikes on its turn while awake (its sheet read
// over the game by the drive and by the courier's door); held asleep as a status,
// its turn ends with no strike planned and no error, and play comes back to
// alice.
func (s *CannotActLiveSuite) TestAnAsleepMonstersTurnEndsWithNoStrike() {
	ctx := context.Background()
	round := func(scene *sleepScene) []witnessed {
		s.T().Helper()
		before := len(storyBeats(s.T(), scene.mgr, "sess", "alice"))
		out, err := scene.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "alice",
			DeclarationID: currentEndTurnID(s.T(), scene.mgr, "sess", "alice")})
		s.Require().NoError(err)
		if out.Next == "cleric" {
			out, err = scene.mgr.EndTurn(ctx, &session.EndTurnInput{Session: "sess", Member: "cleric",
				DeclarationID: currentEndTurnID(s.T(), scene.mgr, "sess", "cleric")})
			s.Require().NoError(err, "the guard's turn ends without an error")
		}
		s.Require().Equal("alice", out.Next, "the guard's turn ended without player input")
		return beatsNamed(storyBeats(s.T(), scene.mgr, "sess", "alice")[before:],
			string(encounter.OutcomeStruck), string(encounter.OutcomeMissed))
	}
	setup := func(asleep bool) *sleepScene {
		scene := s.launch(firstInReach{})
		s.Require().NoError(scene.speak("warm-guard"), "the guard holds Warmed up, a site status")
		if asleep {
			s.Require().NoError(scene.speak("sleep-guard"))
			for _, npc := range scene.sessions.byID["sess"].NPCs {
				if npc.ID == "cook" {
					s.Require().Empty(npc.Conditions, "precondition: the guard's sleep is not a condition")
					s.Require().NotEmpty(npc.Statuses, "the guard holds its sleep as a status")
				}
			}
		}
		s.Require().NoError(scene.attack(scene.offer(session.VerbAttack, "").ID), "makes the guard hostile")
		return scene
	}

	s.Require().NotEmpty(round(setup(false)), "awake, the guard strikes on its turn")
	s.Empty(round(setup(true)), "asleep, the guard's turn plans no strike")
}
