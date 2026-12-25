// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// passed_offer_statuses_test.go: an offer the rules used to pass over,
// met in a concentration save on a status's damage or an undead fortitude
// save on dropping, now pauses there as any other offer does: its seated
// holder is asked through a window, and nothing is told as passed over.
// (A concentration save on a weapon hit pauses too:
// paused_save_statuses_test.go.) What still passes over (a hearing that
// cannot pause) is told by tellPassed.

// resistedPassedWords is what a holder would be shown for a passed-over
// Resistance die: never, now that these offers pause.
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

// TestAFortitudeSaveAsksTheDieOnStatuses: the fighter, holding undead
// fortitude on 1 hit point, drops under the boss's hit. The fortitude save
// is asked where the blow can be frozen, so it pauses for her Resistance
// die (it was passed over before the courier froze the blow there). She
// declines; her own 20 keeps her at 1, nothing is passed over, and the die
// is not spent.
func (s *MonsterTurnTestSuite) TestAFortitudeSaveAsksTheDieOnStatuses() {
	mgr, chars := s.bossSwingsAtTheResistantFighter([]status.Data{{ID: "undead_fortitude"}}, 1, 15, 3, 20, 1, 1, 1, 1, 1, 1)
	ctx := context.Background()
	rows, err := mgr.ReactRowsForTest(ctx, "sess", "fighter")
	s.Require().NoError(err)
	s.Require().Len(rows, 1, "the fortitude save pauses: the fighter is asked for her die")
	s.Equal(status.RefOf("resistance").String(), rows[0].Reaction.Ref)
	_, err = mgr.React(ctx, &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: rows[0].ID, Answer: session.Decline()})
	s.Require().NoError(err)
	rows, err = mgr.ReactRowsForTest(ctx, "sess", "fighter")
	s.Require().NoError(err)
	s.Empty(rows, "the pause is over")

	s.Equal(1, chars.byID["fighter"].HitPoints, "the save held her at 1")
	for _, beat := range beatsNamed(storyBeats(s.T(), mgr, "sess", "fighter"), encounter.BeatShown) {
		s.NotEqual(resistedPassedWords, beat.Fields["words"], "nothing is passed over: she was asked")
	}
	stored, err := chars.GetCharacter(ctx, "fighter")
	s.Require().NoError(err)
	s.True(slices.ContainsFunc(stored.Statuses, func(d status.Data) bool { return d.ID == "resistance" }),
		"she declined, so the die is not spent")
}

// TestAConcentrationSaveOnWrathsDamageAsksTheDieOnStatuses: aaron,
// concentrating on Fog Cloud and holding a Resistance die, hits the seated
// Wrath cleric. Her lightning asks his Dexterity save, which pauses for the
// die, and he declines. The lightning then asks his concentration save
// inside the status's damage, which now pauses for the die too (it was
// passed over before); he declines again, the save fails on its own and
// breaks the hold. Nothing is passed over and the die is not spent. The
// check and the break ride the lightning
// ([resolution.StatusAct.ConcentrationChecks]): each is told once, after
// it.
func (s *CastSuite) TestAConcentrationSaveOnWrathsDamageAsksTheDieOnStatuses() {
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
	s.answerTheDie(false)
	s.requireNoWindow("aaron")

	told := s.toldAll("cleric", "aaron")
	for _, beat := range beatsNamed(told, encounter.BeatShown) {
		s.NotEqual(resistedPassedWords, beat.Fields["words"], "nothing is passed over: he was asked")
	}
	ended := func(b witnessed) bool { return b.Beat == "concentration_ended" }
	s.Require().Equal(1, countBeats(told, ended), "the save failed without the die, and the break is told once")
	s.Require().Equal(1, countBeats(told, savedFrom(status.ConcentratingID)), "one concentration check")
	lightning := slices.IndexFunc(told, resultKind("damage-applied"))
	s.Less(lightning, slices.IndexFunc(told, savedFrom(status.ConcentratingID)), "the check reads after the lightning that asked it")
	s.Less(lightning, slices.IndexFunc(told, ended), "the break reads after the lightning that caused it")
	s.False(s.holdsStatus("aaron", status.ConcentratingID))
	s.True(s.holdsStatus("aaron", "resistance"), "he declined twice, so the die is not spent")
}
