// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// rage_first_turn_live_test.go is the live twin of effects_test's first-turn
// progress (legacy: the Raging condition's runtime turns_active), with
// statuses live. On statuses a rage's first-turn progress is its grace: the
// turn end it was entered on is never checked for combat activity, which the
// saved raging status remembers as the mark "kept no combat activity". The
// mark is saved with the rage, survives every reload between verbs, and is
// spent at that first turn end, the rage still held; the next turn end with
// no attack and no hurt then ends it.

const rageGrace = "kept no combat activity"

// ragingSaved is alice's saved raging status, read from the store.
func (s *EffectRowsSuite) ragingSaved() *status.Data {
	s.T().Helper()
	for _, d := range heldOf(s.T(), s.mgr, erSession, "alice").Saved {
		if d.ID == "raging" {
			return &d
		}
	}
	return nil
}

func (s *EffectRowsSuite) endTurns(members ...string) {
	s.T().Helper()
	for _, member := range members {
		_, err := s.mgr.EndTurn(s.ctx, &session.EndTurnInput{
			Session: erSession, Member: member, DeclarationID: currentEndTurnID(s.T(), s.mgr, erSession, member),
		})
		s.Require().NoError(err, "ending %s's turn", member)
	}
}

func TestALiveRagesFirstTurnProgressSurvivesTheSaveAndReload(t *testing.T) {
	s := &EffectRowsSuite{live: true}
	s.SetT(t)
	s.SetupTest()
	barbarian := ragingBarbarian("alice", 2)
	barbarian.AbilityScores[abilities.DEX] = 16
	barbarian.WeaponProficiencies = []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial}
	s.cave(barbarian)
	holdNoConditions(s.characters, s.sessions, erSession)
	s.Require().True(heldOf(t, s.mgr, erSession, "alice").Statuses, "precondition: alice is read from her statuses")

	rage := activationFor(t, s.afford("alice").Declarations, refs.Features.Rage().String())
	_, err := s.mgr.Activate(s.ctx, &session.ActivateInput{Session: erSession, Member: "alice", DeclarationID: rage.ID})
	s.Require().NoError(err)
	saved := s.ragingSaved()
	s.Require().NotNil(saved, "the rage is saved")
	s.Equal([]string{rageGrace}, saved.Marks, "the first turn end's grace is saved with the rage")
	s.Equal("alice", saved.With[status.GiverHole])

	s.afford("alice") // a reload between verbs
	_, err = s.mgr.Attack(s.ctx, &session.AttackInput{
		Session: erSession, Attacker: "alice", Target: erGoblin1, DeclarationID: s.mainAttack(s.afford("alice")).ID,
	})
	s.Require().NoError(err)
	s.Equal([]string{rageGrace}, s.ragingSaved().Marks, "the grace survives the swing's save and reload")

	s.endTurns("alice")
	saved = s.ragingSaved()
	s.Require().NotNil(saved, "the first turn end is not checked: she still rages")
	s.Empty(saved.Marks, "and the grace is spent there, as saved")

	s.endTurns(erAlly)
	s.Require().NotNil(s.ragingSaved(), "the turn comes back round with the rage held")
	s.endTurns("alice")
	s.Nil(s.ragingSaved(), "her second turn end with no attack and no hurt ends it: the grace was used once")
}
