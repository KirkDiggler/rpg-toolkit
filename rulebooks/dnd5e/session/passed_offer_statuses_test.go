// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// passed_offer_statuses_test.go: an offer the rules pass over, met where the
// call cannot pause (a concentration save on being hurt, an undead
// fortitude save on dropping), is never silent: its holder alone is shown
// the offer's name and why it was not asked, caused by the offering status.
// The seated fighter holds a Resistance die; the goblin boss's swing
// reaches the save inside the damage, where nobody can be asked.

// resistedPassedWords is what the fighter is shown for her Resistance die.
const resistedPassedWords = "Resistance: could not be asked here"

// bossSwingsAtTheResistantFighter launches the boss beside the seated
// fighter on statuses, gives her a Resistance die and the statuses held,
// and ends her turn so the boss swings: initiative twice, then the boss's
// rolls.
func (s *MonsterTurnTestSuite) bossSwingsAtTheResistantFighter(held []status.Data, hitPoints int, rolls ...int) (*session.Manager, *fakeCharacters) {
	ctx := context.Background()
	chars := newFakeCharacters(armedFighter("fighter"))
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: &sequenceDice{rolls: append([]int{10, 10}, rolls...)},
		TurnDriver: firstInReach{}, Sessions: s.sessions, Encounters: s.encounters, Characters: chars,
	})
	s.Require().NoError(err)
	launchScene(s.T(), mgr, bossBesideFighter())
	seated, err := chars.GetCharacter(ctx, "fighter")
	s.Require().NoError(err)
	toStatuses(seated)
	seated.Statuses = append(seated.Statuses, held...)
	seated.Statuses = append(seated.Statuses, status.Data{ID: "resistance"})
	seated.AbilityScores[abilities.CON] = 6
	if hitPoints > 0 {
		seated.HitPoints = hitPoints
	}
	s.Require().NoError(chars.SaveCharacter(ctx, seated))
	s.Require().NoError(npcsToStatuses(s.sessions))
	_, err = mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: "sess", Member: "fighter", DeclarationID: currentEndTurnID(s.T(), mgr, "sess", "fighter"),
	})
	s.Require().NoError(err, "a passed-over offer never refuses the swing")
	return mgr, chars
}

// requirePassedShownOnce requires the one line the fighter is shown for her
// passed-over Resistance die, caused by the status, and that nobody else is
// shown it.
func (s *MonsterTurnTestSuite) requirePassedShownOnce(mgr *session.Manager, chars *fakeCharacters) {
	var shown []witnessed
	for _, beat := range beatsNamed(storyBeats(s.T(), mgr, "sess", "fighter"), encounter.BeatShown) {
		if beat.Fields["words"] == resistedPassedWords {
			shown = append(shown, beat)
		}
	}
	s.Require().Len(shown, 1, "the passed-over die is told once")
	s.Equal("fighter", shown[0].Fields["member"])
	s.Equal(status.RefOf("resistance").String(), shown[0].Fields["cause"])
	for _, beat := range beatsNamed(storyBeats(s.T(), mgr, "sess", "goblin-boss-1"), encounter.BeatShown) {
		s.NotEqual(resistedPassedWords, beat.Fields["words"], "the holder alone is shown it")
	}
	stored, err := chars.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	s.True(slices.ContainsFunc(stored.Statuses, func(d status.Data) bool { return d.ID == "resistance" }),
		"the die was never asked, so it is not spent")
}

// TestAConcentrationSaveThatCannotAskTheDieTellsTheHolderOnStatuses: the
// boss hits the concentrating fighter; her concentration save is asked in
// the damage, which cannot pause, so her Resistance die is passed over. The
// swing is not refused, the save fails on its own and breaks the hold, and
// she is shown the die could not be asked.
func (s *MonsterTurnTestSuite) TestAConcentrationSaveThatCannotAskTheDieTellsTheHolderOnStatuses() {
	// The boss's 15 hits for 3; the fighter's concentration save is a 1.
	mgr, chars := s.bossSwingsAtTheResistantFighter(fogConcentration(), 0, 15, 3, 1, 15, 15, 3, 20, 20)
	train := swingTrain(s.storyBeats(mgr, "fighter"))
	s.Contains(train, "saved")
	s.Contains(train, "concentration_ended", "the save failed without the die and broke the hold")
	s.requirePassedShownOnce(mgr, chars)
}

// TestAFortitudeSaveThatCannotAskTheDieTellsTheHolderOnStatuses: the
// fighter, holding undead fortitude on 1 hit point, drops under the boss's
// hit; the fortitude save is asked where nobody can be asked, so her
// Resistance die is passed over. Her own 20 keeps her at 1, the run stays
// open, and she is shown the die could not be asked. (A run the blow closes
// is told no passed offer, as it is told no save: see tellPassed.)
func (s *MonsterTurnTestSuite) TestAFortitudeSaveThatCannotAskTheDieTellsTheHolderOnStatuses() {
	mgr, chars := s.bossSwingsAtTheResistantFighter([]status.Data{{ID: "undead_fortitude"}}, 1, 15, 3, 20, 1, 1, 1, 1, 1, 1)
	s.Equal(1, chars.byID["fighter"].HitPoints, "the save held her at 1")
	s.requirePassedShownOnce(mgr, chars)
}
