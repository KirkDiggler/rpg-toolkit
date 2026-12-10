// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// TestATableSaveReadsWhatAnotherMemberKeepsUp is rpg-project#1647's roller who
// carries a status with a living caster: a seat blessed by the cleric rolls a
// table's save, and resolution refuses a roller whose caster is not in the cast.
// The table hands the run's other sheets in beside the roller, so the save is
// rolled, and Bless's die is in its total.
func (s *CastSuite) TestATableSaveReadsWhatAnotherMemberKeepsUp() {
	patient := armedFighter("patient")
	s.sceneWithAllies(blessCleric(), []*character.Data{patient}, 4)
	s.configureBless(session.StaleTargetRefuse)
	row := s.castRow(spells.Bless)
	_, err := s.mgr.Cast(context.Background(), &session.CastInput{
		Session: "sess", Member: "cleric", DeclarationID: row.ID, Targets: []string{"patient", "cleric"},
	})
	s.Require().NoError(err)

	checker, err := s.mgr.NewTableCheckerForTest(context.Background(), "sess")
	s.Require().NoError(err)
	s.dice.rolls, s.dice.next = []int{8, 4}, 0
	score, err := checker.Read(context.Background(), &tableplay.Request{
		Kind: tableplay.KindSavingThrow, Member: "patient", Body: []byte(`{"ability":"constitution"}`),
	})
	s.Require().NoError(err, "the cleric who keeps Bless up is handed in, so the save is read")
	s.Equal(8+2+4, score.Total, "the d20, Constitution 14 (+2), and Bless's d4: the same as a combat save")
	s.Equal(2, s.dice.next, "the d20 and the d4, from the session's dice")
}
