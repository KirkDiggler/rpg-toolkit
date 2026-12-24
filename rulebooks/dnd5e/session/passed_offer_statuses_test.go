// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// passed_offer_statuses_test.go: an offer the rules pass over, met where the
// call cannot pause (a concentration save on a status's damage, an undead
// fortitude save on dropping), is never silent: its holder alone is shown
// the offer's name and why it was not asked, caused by the offering status.
// (A concentration save on a weapon hit pauses instead:
// paused_save_statuses_test.go.)
//
// Accepted gaps: a call that closes the run tells no passed offer, as it
// tells no save (the encounter refuses a shown line once closed); a
// monster's line has no reader; and no status session can give asks a
// save at its holder's turn end, so that case is unreachable here.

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

// requirePassedShownTo requires the one line member is shown for a
// passed-over Resistance die, caused by the status, among beats.
func requirePassedShownTo(t *testing.T, beats []witnessed, member string) {
	t.Helper()
	var shown []witnessed
	for _, beat := range beatsNamed(beats, encounter.BeatShown) {
		if beat.Fields["words"] == resistedPassedWords {
			shown = append(shown, beat)
		}
	}
	require.Len(t, shown, 1, "the passed-over die is told once")
	require.Equal(t, member, shown[0].Fields["member"], "the holder alone is shown it")
	require.Equal(t, status.RefOf("resistance").String(), shown[0].Fields["cause"])
}

// requirePassedShownOnce requires the one line the fighter is shown for her
// passed-over Resistance die, caused by the status, and that nobody else is
// shown it.
func (s *MonsterTurnTestSuite) requirePassedShownOnce(mgr *session.Manager, chars *fakeCharacters) {
	requirePassedShownTo(s.T(), storyBeats(s.T(), mgr, "sess", "fighter"), "fighter")
	for _, beat := range beatsNamed(storyBeats(s.T(), mgr, "sess", "goblin-boss-1"), encounter.BeatShown) {
		s.NotEqual(resistedPassedWords, beat.Fields["words"], "the holder alone is shown it")
	}
	stored, err := chars.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	s.True(slices.ContainsFunc(stored.Statuses, func(d status.Data) bool { return d.ID == "resistance" }),
		"the die was never asked, so it is not spent")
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

// TestAConcentrationSaveOnWrathsDamageTellsTheHolderOnStatuses: aaron,
// concentrating on Fog Cloud and holding a Resistance die, hits the seated
// Wrath cleric. Her lightning asks his Dexterity save, which pauses for the
// die, and he declines. The lightning then asks his concentration save
// inside the status's damage, where nobody can be asked: the die is passed
// over, the save fails on its own and breaks the hold, and aaron alone is
// shown the die could not be asked. The die is not spent. The check and the
// break ride the lightning ([resolution.StatusAct.ConcentrationChecks]):
// each is told once, after it.
func (s *CastSuite) TestAConcentrationSaveOnWrathsDamageTellsTheHolderOnStatuses() {
	s.sceneWithAllies(armedFighter("aaron"), []*character.Data{s.tempestSheet()}, 6, 15, 1, 4, 5, 1, 3, 3, 3)
	s.onStatuses()
	aaron := s.characters.byID["aaron"]
	aaron.Statuses = append(aaron.Statuses, fogConcentration()...)
	aaron.Statuses = append(aaron.Statuses, status.Data{ID: "resistance"})
	_, err := s.mgr.Attack(context.Background(), &session.AttackInput{Session: "sess", Attacker: "aaron", Target: "cleric",
		DeclarationID: s.attackRow("aaron").ID})
	s.Require().NoError(err)
	_, err = s.mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "cleric",
		DeclarationID: s.statusReactRow("cleric", "wrath_of_the_storm").ID, Answer: session.Take(wrathLightning)})
	s.Require().NoError(err)
	s.answerTheDie(false)
	s.requireNoWindow("aaron")

	told := s.toldAll("cleric", "aaron")
	requirePassedShownTo(s.T(), told, "aaron")
	ended := func(b witnessed) bool { return b.Beat == "concentration_ended" }
	s.Require().Equal(1, countBeats(told, ended), "the save failed without the die, and the break is told once")
	s.Require().Equal(1, countBeats(told, savedFrom(status.ConcentratingID)), "one concentration check")
	lightning := slices.IndexFunc(told, resultKind("damage-applied"))
	s.Less(lightning, slices.IndexFunc(told, savedFrom(status.ConcentratingID)), "the check reads after the lightning that asked it")
	s.Less(lightning, slices.IndexFunc(told, ended), "the break reads after the lightning that caused it")
	s.False(s.holdsStatus("aaron", status.ConcentratingID))
	s.True(s.holdsStatus("aaron", "resistance"), "the die was never asked, so it is not spent")
	for _, beat := range beatsNamed(storyBeats(s.T(), s.mgr, "sess", "cleric"), encounter.BeatShown) {
		s.NotEqual(resistedPassedWords, beat.Fields["words"], "the cleric is not shown aaron's die")
	}
}
