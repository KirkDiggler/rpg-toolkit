// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestTheCatalogWolfsBiteKnocksAFailedSaverProne is the walk's wolf: the
// catalog wolf, standing where the skeleton stood, bites the finalized
// fighter (AC 18) through the statuses path. A hit deals 2d4 + 2; a
// failed DC 11 Strength save leaves her prone, the wolf its giver; a made
// one leaves her standing.
func (s *WalkTestSuite) TestTheCatalogWolfsBiteKnocksAFailedSaverProne() {
	for name, tc := range map[string]struct {
		save  int
		prone bool
	}{"failed": {save: 2, prone: true}, "made": {save: 18, prone: false}} {
		s.Run(name, func() {
			fighterData, err := s.duelingFighter().ToData()
			s.Require().NoError(err)
			wolf := monsters.NewWolf(walkSkeletonID).ToData()
			s.holdNoCondition(fighterData, wolf)
			s.Require().Len(wolf.Actions, 1)
			bite := wolf.Actions[0]
			s.Require().NotNil(bite.Attack.OnHitSave, "the catalog wolf's bite is gated")

			s.roller.faces = []int{15, 3, 4, tc.save}
			out, err := Resolve(s.ctx, &Input{
				World: s.walkScene(previewSeen{}).ToData(), Game: s.game,
				Participants: []Participant{{Character: fighterData}, {Monster: wolf}},
				Machine: NewStrike(&StrikeInput{
					AttackerID: walkSkeletonID, TargetID: walkFighterID, Definition: bite,
					Chooser: takeEveryOffer{}, Roller: s.roller,
				}),
				Capabilities: encounter.Capabilities{
					Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
					Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{},
					Sheets: noSheetsAsked{}, Roller: s.roller, Actors: Actors,
				},
			})
			s.Require().NoError(err)
			s.Empty(s.roller.faces, "the bite, its 2d4, and the save")
			s.Empty(unrecordable(out), "every roll the strike handed back is one encounter records")

			o, ok := out.Outcome.(StrikeOutcome)
			s.Require().True(ok)
			s.True(o.Hit)
			s.Equal(9, o.Damage, "3 + 4 + 2")
			s.Require().Len(o.Conditions, 1)
			s.Require().NotNil(o.Conditions[0].Contest)
			s.Equal(11, o.Conditions[0].Contest.DC)
			s.Equal(abilities.STR, o.Conditions[0].Contest.Ability)
			s.Equal(!tc.prone, o.Conditions[0].Contest.Succeeded)
			s.Equal(tc.prone, o.Conditions[0].Applied)

			held := statusesOf(out, walkFighterID)
			_, prone := status.Find(held, "prone")
			s.Equal(tc.prone, prone)
			if tc.prone {
				p, _ := status.Find(held, "prone")
				s.Equal(walkSkeletonID, p.With[status.GiverHole], "the wolf gave it")
			}
		})
	}
}
