// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// launchWith launches the party in seats in a hall, every sheet holding no
// condition, with alice's turn up. What a sheet holds is set before, so the
// launch's sight refresh is what the preview reads (session-plan P4).
func (s *PreviewRowsSuite) launchWith(seats ...sceneSeat) {
	order := make([]string, 0, len(seats))
	for _, seat := range seats {
		order = append(order, seat.ID)
	}
	launchScene(s.T(), s.mgr, scene{
		Field: encounter.FieldInput{Canvas: pointyCanvas(), Regions: []encounter.RegionInput{rectRegion("hall", 0, 0, 4, 4)}},
		Party: seats,
	})
	authorTurnClock(s.T(), s.encounters.byID["sess"], order, 0)
}

// bobAttack is alice's first attack declaration's candidate bob.
func (s *PreviewRowsSuite) bobAttack() TargetCandidate {
	attacks := previewDeclarationsOf(s.afford(), VerbAttack)
	s.Require().NotEmpty(attacks)
	for _, candidate := range attacks[0].Candidates {
		if candidate.Member == "bob" {
			return candidate
		}
	}
	s.FailNow("bob is no candidate")
	return TargetCandidate{}
}

// TestThePreviewShowsWhatATargetHoldsThroughAfford: bob holds a vulnerability
// given with its damage type; alice saw it at the launch, with what it was
// given with, so her preview gives it again and asks it of her longsword.
// Slashing applies, fire does not: the giving rode the sighting.
func (s *PreviewRowsSuite) TestThePreviewShowsWhatATargetHoldsThroughAfford() {
	for _, tc := range []struct {
		damage string
		state  EffectState
	}{{"slashing", EffectApplies}, {"fire", EffectDoesNotApply}} {
		s.Run(tc.damage, func() {
			s.characters.byID["bob"].Statuses = []status.Data{
				{ID: "vulnerability", Link: "curse-1", With: map[string]any{"type": tc.damage}},
			}
			s.launchWith(seatAt("alice", 1, 1), seatAt("bob", 2, 1))

			bob := s.bobAttack()
			row := previewRowOf(s.T(), bob.HeldStatusRows, "dnd5e:statuses:vulnerability")
			s.Equal("bob", row.Holder)
			s.Equal(tc.state, row.State, row.Why)
		})
	}
}

// TestThePreviewShowsABystandersProtectionThroughAfford: carol holds the
// protection style and stands beside bob; alice saw her holding it at the
// launch, so alice's preview against bob lists carol's protection under bob.
func (s *PreviewRowsSuite) TestThePreviewShowsABystandersProtectionThroughAfford() {
	s.characters.byID["carol"] = strikeFixtureFighter("carol")
	s.characters.byID["carol"].Statuses = []status.Data{{ID: "fighting_style_protection"}}
	s.launchWith(seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 2, 2))

	bob := s.bobAttack()
	row := previewRowOf(s.T(), bob.OthersStatusRows, "dnd5e:statuses:fighting_style_protection")
	s.Equal("carol", row.Holder)
	s.Equal("Protection", row.Title)
}

// TestABystandersRowsCarryOnlyWhatBearsThroughAfford: carol, beside bob,
// holds the protection style and Rage; nothing of her Rage bears on alice's
// swing at bob. The courier drops a bystander's rows that do not bear
// ([status.NotBearing]), so alice's preview against bob lists carol's
// protection and no row of hers that does not bear: no Rage row at all.
func (s *PreviewRowsSuite) TestABystandersRowsCarryOnlyWhatBearsThroughAfford() {
	s.characters.byID["carol"] = strikeFixtureFighter("carol")
	s.characters.byID["carol"].Statuses = []status.Data{{ID: "fighting_style_protection"}, {ID: "raging", With: map[string]any{"damage_bonus": 2}}}
	s.launchWith(seatAt("alice", 1, 1), seatAt("bob", 2, 1), seatAt("carol", 2, 2))

	bob := s.bobAttack()
	row := previewRowOf(s.T(), bob.OthersStatusRows, "dnd5e:statuses:fighting_style_protection")
	s.Equal("carol", row.Holder, "positive first: carol's protection bears, and is listed")
	for _, other := range bob.OthersStatusRows {
		s.NotEqual(EffectNotBearing, other.State, "a bystander's row that does not bear is dropped: %+v", other)
		s.NotEqual(status.RefOf("raging").String(), other.Ref, "nothing of carol's Rage bears on a swing at bob: %+v", other)
	}
}
