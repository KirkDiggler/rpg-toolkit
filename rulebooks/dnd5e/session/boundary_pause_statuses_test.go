// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// boundary_pause_statuses_test.go: a boundary pauses (rpg-project#1932).
// An offer heard at a turn's end that nobody answers for its seated
// holder stops the boundary there: the holder is asked through a window,
// the encounter holds a boundary pause, and nobody acts before the answer.
// The answer hears the rest of that hearing first; only when it finishes
// is the encounter resumed, and the turn it handed to goes on.

// boundaryDazed and boundaryDazedToo are world statuses whose holder saves
// at each turn's end, a Wisdom save against 12, and is rid of it on a
// success.
const (
	boundaryDazed    = `{"name":"Dazed","maintenance":[{"save_when":{"on":"turn ends","ability":"wisdom","dc":12,"ends_on":"success"}}],"again":"refused"}`
	boundaryDazedToo = `{"name":"Dazed Too","maintenance":[{"save_when":{"on":"turn ends","ability":"wisdom","dc":12,"ends_on":"success"}}],"again":"refused"}`
)

// boundaryWorld is a host's world list held in memory, by world id.
type boundaryWorld map[string]map[string]json.RawMessage

// GetWorldStatuses is world's list; empty when it has none.
func (w boundaryWorld) GetWorldStatuses(_ context.Context, world string) (map[string]json.RawMessage, error) {
	return maps.Clone(w[world]), nil
}

// boundaryScene is the seated fighter beside the goblin boss, statuses
// live, the fighter holding what the test gives her and a Resistance die.
type boundaryScene struct {
	chars *fakeCharacters
	world boundaryWorld
	dice  *sequenceDice
	mgr   *session.Manager
}

// manager is a host over the scene's stores, as a restarted host is.
func (s *MonsterTurnTestSuite) boundaryManager(b *boundaryScene) *session.Manager {
	s.T().Helper()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true, WorldStatuses: b.world,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(),
		PresentationIDs: testPresentationIDs{}, Dice: b.dice,
		TurnDriver: firstInReach{}, Sessions: s.sessions, Encounters: s.encounters, Characters: b.chars,
	})
	s.Require().NoError(err)
	return mgr
}

// boundaryPausedScene launches the scene with rolls (initiative first),
// gives the fighter held (and a Resistance die), and ends her turn: her
// turn's end asks a save, the die is offered, and the boundary pauses.
func (s *MonsterTurnTestSuite) boundaryPausedScene(rolls []int, held ...string) *boundaryScene {
	s.T().Helper()
	ctx := context.Background()
	b := &boundaryScene{
		chars: newFakeCharacters(armedFighter("fighter")),
		world: boundaryWorld{"sess": {"dazed": json.RawMessage(boundaryDazed), "dazed_too": json.RawMessage(boundaryDazedToo)}},
		dice:  &sequenceDice{rolls: rolls},
	}
	b.mgr = s.boundaryManager(b)
	launchScene(s.T(), b.mgr, bossBesideFighter())
	seated, err := b.chars.GetCharacter(ctx, "fighter")
	s.Require().NoError(err)
	toStatuses(seated)
	for _, id := range held {
		seated.Statuses = append(seated.Statuses, status.Data{ID: id})
	}
	seated.Statuses = append(seated.Statuses, status.Data{ID: "resistance"})
	seated.AbilityScores[abilities.WIS] = 10
	s.Require().NoError(b.chars.SaveCharacter(ctx, seated))
	s.Require().NoError(npcsToStatuses(s.sessions))

	_, err = b.mgr.EndTurn(ctx, &session.EndTurnInput{
		Session: "sess", Member: "fighter", DeclarationID: currentEndTurnID(s.T(), b.mgr, "sess", "fighter"),
	})
	s.Require().NoError(err, "the turn's end is not refused: it pauses")
	return b
}

// resistanceRow is the fighter's one standing window: her Resistance die.
func (s *MonsterTurnTestSuite) resistanceRow(mgr *session.Manager) session.Declaration {
	s.T().Helper()
	rows, err := mgr.ReactRowsForTest(context.Background(), "sess", "fighter")
	s.Require().NoError(err)
	s.Require().Len(rows, 1, "the turn's end pauses: she is asked for her die")
	s.Equal(status.RefOf("resistance").String(), rows[0].Reaction.Ref)
	return rows[0]
}

// answer answers the fighter's standing window with a.
func (s *MonsterTurnTestSuite) answer(mgr *session.Manager, a session.Answer) {
	s.T().Helper()
	row := s.resistanceRow(mgr)
	_, err := mgr.React(context.Background(), &session.ReactInput{Session: "sess", Member: "fighter", DeclarationID: row.ID, Answer: a})
	s.Require().NoError(err)
}

// heldBy is every status id the fighter holds as stored.
func (s *MonsterTurnTestSuite) heldBy(b *boundaryScene) []string {
	s.T().Helper()
	stored, err := b.chars.GetCharacter(context.Background(), "fighter")
	s.Require().NoError(err)
	var held []string
	for _, d := range stored.Statuses {
		held = append(held, d.ID)
	}
	return held
}

// turnOf is whose turn it is, and the round, as the fighter reads it.
func (s *MonsterTurnTestSuite) turnOf(mgr *session.Manager) (string, int) {
	s.T().Helper()
	turn, err := mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: "fighter"})
	s.Require().NoError(err)
	return turn.Active, turn.Round
}

// bossBeats is how many beats the fighter was told with the boss acting.
func (s *MonsterTurnTestSuite) bossBeats(mgr *session.Manager) int {
	s.T().Helper()
	n := 0
	for _, beat := range storyBeats(s.T(), mgr, "sess", "fighter") {
		if beat.Fields["actor"] == "goblin-boss-1" || beat.Fields["attacker"] == "goblin-boss-1" {
			n++
		}
	}
	return n
}

// TestATurnEndSaveAsksTheDieOfASeatedHolderOnStatuses: the seated fighter,
// dazed and holding a Resistance die, ends her turn beside the boss. Her
// turn's end asks her save, and the die is offered: the boundary pauses and
// she is asked. She declines; the save is thrown on her own 15, she is rid
// of the daze, the die is not spent, and the boss's turn goes on.
func (s *MonsterTurnTestSuite) TestATurnEndSaveAsksTheDieOfASeatedHolderOnStatuses() {
	b := s.boundaryPausedScene([]int{10, 10, 15, 1, 1, 1, 1, 1, 1, 1, 1}, "dazed")
	s.answer(b.mgr, session.Decline())
	rows, err := b.mgr.ReactRowsForTest(context.Background(), "sess", "fighter")
	s.Require().NoError(err)
	s.Empty(rows, "the pause is over")
	held := s.heldBy(b)
	s.NotContains(held, "dazed", "her own 15 made the save")
	s.Contains(held, "resistance", "she declined, so the die is not spent")
}

// TestATakenDieAtATurnsEndMakesTheSaveOnStatuses: her own 9 misses the
// 12; she takes the die, its 4 makes 13, she is rid of the daze, and the
// die is spent.
func (s *MonsterTurnTestSuite) TestATakenDieAtATurnsEndMakesTheSaveOnStatuses() {
	b := s.boundaryPausedScene([]int{10, 10, 9, 4, 1, 1, 1, 1, 1, 1, 1, 1}, "dazed")
	s.answer(b.mgr, session.Take(""))
	held := s.heldBy(b)
	s.NotContains(held, "dazed", "9 and the die's 4 make the save")
	s.NotContains(held, "resistance", "she took the die, so it is spent")
}

// TestNobodyActsBeforeTheTurnEndIsAnsweredOnStatuses: while she is asked,
// the boss whose turn her end handed to does not act, and the table is
// frozen: a second end of her turn is refused. Her answer resumes the
// encounter: the boss acts, and the turn comes back to her.
func (s *MonsterTurnTestSuite) TestNobodyActsBeforeTheTurnEndIsAnsweredOnStatuses() {
	b := s.boundaryPausedScene([]int{10, 10, 15, 1, 1, 1, 1, 1, 1, 1, 1}, "dazed")
	ctx := context.Background()
	before := s.bossBeats(b.mgr)
	s.Zero(before, "the boss has not acted while she is asked")
	_, err := b.mgr.Move(ctx, &session.MoveInput{Session: "sess", Member: "fighter", Path: []spatial.Position{{X: 0, Y: 1}}})
	s.Require().ErrorIs(err, session.ErrWindowOpen, "the table is frozen while she is asked")

	s.answer(b.mgr, session.Decline())
	s.Positive(s.bossBeats(b.mgr), "her answer resumes the encounter: the boss acts")
	active, round := s.turnOf(b.mgr)
	s.Equal("fighter", active, "and the turn comes back to her")
	s.Equal(2, round)
}

// TestABoundaryPauseSurvivesSaveAndReloadOnStatuses: a host restarted
// while she is asked still asks her; her answer there finishes the
// hearing and resumes the encounter.
func (s *MonsterTurnTestSuite) TestABoundaryPauseSurvivesSaveAndReloadOnStatuses() {
	b := s.boundaryPausedScene([]int{10, 10, 15, 1, 1, 1, 1, 1, 1, 1, 1}, "dazed")
	reloaded := s.boundaryManager(b)
	s.answer(reloaded, session.Decline())
	s.NotContains(s.heldBy(b), "dazed", "the resumed hearing threw her save")
	active, _ := s.turnOf(reloaded)
	s.Equal("fighter", active, "and the encounter went on past the boss")
}

// TestASecondOfferInsideTheResumeKeepsWaitingOnStatuses: she holds two
// statuses that each ask a save at her turn's end. Declining the die on
// the first, the resumed hearing meets the second and asks her again: the
// encounter keeps waiting, the boss does not act, and only her second
// answer resumes it.
func (s *MonsterTurnTestSuite) TestASecondOfferInsideTheResumeKeepsWaitingOnStatuses() {
	b := s.boundaryPausedScene([]int{10, 10, 15, 15, 1, 1, 1, 1, 1, 1, 1, 1}, "dazed", "dazed_too")
	s.answer(b.mgr, session.Decline())
	s.Zero(s.bossBeats(b.mgr), "the second save asks again: the boss still waits")
	s.answer(b.mgr, session.Decline())
	held := s.heldBy(b)
	s.NotContains(held, "dazed")
	s.NotContains(held, "dazed_too", "both saves were made")
	s.Contains(held, "resistance", "declined twice, the die is not spent")
	s.Positive(s.bossBeats(b.mgr), "the last answer resumes the encounter")
}
