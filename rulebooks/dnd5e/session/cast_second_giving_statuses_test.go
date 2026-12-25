// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// secondGivingCleric is the cleric knowing Guidance and Resistance.
func secondGivingCleric(id string) *character.Data {
	c := castingCleric()
	c.ID, c.PlayerID = id, "player-"+id
	c.KnownCantrips = append(c.KnownCantrips, refs.Spells.Resistance().String())
	return c
}

// givenThenBack casts spell from the cleric on the cleric, live, then ends
// turns until it is the cleric's again: the cleric holds what the spell gave.
func (s *CastSuite) givenThenBack(spell spells.Spell) {
	s.T().Helper()
	ctx := context.Background()
	row := s.castRow(spell)
	_, err := s.mgr.Cast(ctx, &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: row.ID, Target: "cleric",
	})
	s.Require().NoError(err, "the first giving lands")
	for i := 0; i < 6; i++ {
		turn, err := s.mgr.Turn(ctx, &session.TurnInput{Session: "sess", Member: "cleric"})
		s.Require().NoError(err)
		if i > 0 && turn.Active == "cleric" {
			return
		}
		_, err = s.mgr.EndTurn(ctx, &session.EndTurnInput{
			Session: "sess", Member: turn.Active, DeclarationID: currentEndTurnID(s.T(), s.mgr, "sess", turn.Active),
		})
		s.Require().NoError(err)
	}
	s.Require().Fail("the cleric's turn never came back")
}

// TestASecondGivingIsOfferedRefusedAndRefusedAtTheDoorOnStatuses: the
// cleric holds what Guidance (or Resistance) gave, so a second casting at
// the cleric is offered ahead as unavailable in the rules' words, while the
// ally beside is offered; cast anyway, it is a refusal in those words with
// nothing spent: the cleric's action, the statuses, the story.
func (s *CastSuite) TestASecondGivingIsOfferedRefusedAndRefusedAtTheDoorOnStatuses() {
	for _, tc := range []struct {
		spell spells.Spell
		held  string
		words string
	}{
		{spells.Guidance, "guided", "already guided"},
		{spells.Resistance, "resistance", "already holding a Resistance die"},
	} {
		s.Run(string(tc.spell), func() {
			s.liveFromLaunch()
			s.member = "cleric"
			s.sceneWithAllies(secondGivingCleric("cleric"), []*character.Data{secondGivingCleric("aaron")}, 2)
			s.givenThenBack(tc.spell)
			_, holds := status.Find(s.characters.byID["cleric"].Statuses, tc.held)
			s.Require().True(holds, "control: the cleric holds %s", tc.held)

			row := s.castRow(tc.spell)
			s.True(row.Available, "the ally is still a target")
			held, found := castCandidate(s.T(), row, "cleric")
			s.Require().True(found)
			s.False(held.Available, "the holder is offered refused")
			s.Require().NotNil(held.Why)
			s.Equal(tc.words, held.Why.Text)
			ally, found := castCandidate(s.T(), row, "aaron")
			s.Require().True(found)
			s.True(ally.Available, "the ally holds nothing")

			before := s.characters.byID["cleric"]
			economy, statuses := before.ActionEconomy, len(before.Statuses)
			casts := len(s.beats(encounter.BeatCast))
			_, err := s.mgr.Cast(context.Background(), &session.CastInput{
				Session: "sess", Member: "cleric", DeclarationID: row.ID, Target: "cleric",
			})
			var refused *session.CannotActivateError
			s.Require().ErrorAs(err, &refused, "a refusal, not a fault")
			s.Equal(tc.words, refused.Reason)
			after := s.characters.byID["cleric"]
			s.Equal(economy, after.ActionEconomy, "no action spent")
			s.Len(after.Statuses, statuses, "nothing given, nothing broken")
			s.Len(s.beats(encounter.BeatCast), casts, "no cast told")
		})
	}
}

// TestAGivingWithOnlyAHolderToAimAtIsRefusedWholeOnStatuses: alone, the
// cleric is the only target Guidance (or Resistance) could touch, and holds
// what it gives, so the row is unavailable; cast anyway, it is the rules'
// refusal, not a stale row, with nothing spent.
func (s *CastSuite) TestAGivingWithOnlyAHolderToAimAtIsRefusedWholeOnStatuses() {
	for _, tc := range []struct {
		spell spells.Spell
		words string
	}{
		{spells.Guidance, "already guided"},
		{spells.Resistance, "already holding a Resistance die"},
	} {
		s.Run(string(tc.spell), func() {
			s.liveFromLaunch()
			s.member = "cleric"
			s.scene(secondGivingCleric("cleric"), 2)
			s.givenThenBack(tc.spell)

			row := s.castRow(tc.spell)
			s.False(row.Available, "nobody else to touch")
			held, found := castCandidate(s.T(), row, "cleric")
			s.Require().True(found)
			s.Require().NotNil(held.Why)
			s.Equal(tc.words, held.Why.Text)

			economy := s.characters.byID["cleric"].ActionEconomy
			_, err := s.mgr.Cast(context.Background(), &session.CastInput{
				Session: "sess", Member: "cleric", DeclarationID: row.ID, Target: "cleric",
			})
			var refused *session.CannotActivateError
			s.Require().ErrorAs(err, &refused)
			s.Equal(tc.words, refused.Reason)
			s.Equal(economy, s.characters.byID["cleric"].ActionEconomy, "no action spent")
		})
	}
}
