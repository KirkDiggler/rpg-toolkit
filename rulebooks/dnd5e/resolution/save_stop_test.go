// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// luckySite is the save site with lucky: a second die offered after a
// saving throw's d20, a d4 joined when taken.
const luckySite = `{
  "marked": {"again": "replace"},
  "lucky": {"again": "replace", "effects": [
    {"on": ["rolled"], "when": [{"roll_kind": ["save"]}], "do": [{"kind": "offer", "to": "holder", "for": "luck"}]},
    {"on": ["choice"], "when": [{"for": ["luck"], "choice": ["yes"]}], "do": [{"kind": "bonus", "dice": "1d4"}]}]}
}`

// TestAFirstDieThatPassesTheSaveAsksNothingMore: the hero holds Resistance
// and lucky; the save misses on the roll and pauses at Resistance. Taken,
// Resistance's die (a 2) makes it pass, so lucky is not asked and the save
// tells its result; where the die leaves it short, lucky is asked.
func (s *SaveCourierTestSuite) TestAFirstDieThatPassesTheSaveAsksNothingMore() {
	s.h.game = s.h.gameOf(luckySite)
	plain := s.plain(abilities.CON, 8).Total
	held := func() Participant {
		return s.h.member(heroID, status.Data{ID: "resistance"}, status.Data{ID: "lucky"})
	}
	for _, tc := range []struct {
		name   string
		dc     int
		passes bool
	}{
		{"the first die passes it", plain + 2, true},
		{"the first die leaves it short", plain + 3, false},
	} {
		s.Run(tc.name, func() {
			paused, err := s.h.resolve(NewSave(&SaveInput{
				SaverID: heroID, Ability: abilities.CON, DC: tc.dc,
				D20Source: dnd5eEvents.RollSource{Ref: refs.Spells.ViciousMockery(), Name: "Test Save"},
				Roller:    &d20Script{d20s: []int{8}, other: 2},
			}), held())
			s.Require().NoError(err)
			s.Require().NotNil(paused.Posed, "the roll misses, and the first offer is asked")
			s.Equal(*status.RefOf("resistance"), paused.Posed.Ask.Offer.Ref)

			m, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Take(""), Roller: &d20Script{other: 2}})
			s.Require().NoError(err)
			out, err := s.h.resolve(m, held())
			s.Require().NoError(err)
			if !tc.passes {
				s.Require().NotNil(out.Posed, "still short: the second die is asked")
				s.Equal(*status.RefOf("lucky"), out.Posed.Ask.Offer.Ref)
				return
			}
			s.Require().Nil(out.Posed, "passing: nothing more is asked")
			outcome, ok := out.Outcome.(SaveOutcome)
			s.Require().True(ok)
			s.Require().NotNil(outcome.Result, "the save tells its result")
			s.True(outcome.Result.Success)
			s.Equal(tc.dc, outcome.Result.Total)
			s.NotContains(refsOf(outcome.Result.Calculation), status.RefOf("lucky").String())
		})
	}
}
