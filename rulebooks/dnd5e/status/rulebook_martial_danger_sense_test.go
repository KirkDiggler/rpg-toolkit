// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// martialDangerSenseID is Danger Sense's id, written out so the test fails
// on the missing status, not on a missing accessor.
const martialDangerSenseID = "danger_sense"

// TestDangerSenseGivesAdvantageOnASeenDexteritySave: a level 2
// barbarian's Danger Sense advantages her Dexterity save when she sees the
// creature it came from (rpg-project#1989). Seen no, or another ability,
// is a plain roll. Seen left out answers Depends: nothing is fired as
// though the source were seen or unseen (law 9), and the courier refuses
// such a firing. An event with no facts at all depends too: that was the
// death save's event before it said seen no (rpg-toolkit#3174 review).
// The death save's event now, seen no and no ability, does not apply: a
// refused facet settles it, whatever else is missing.
func (s *MartialSetSuite) TestDangerSenseGivesAdvantageOnASeenDexteritySave() {
	held := martialTake(s.T(), martialDangerSenseID, nil)
	advantage := []status.Do{status.Mode{Toward: status.ModeAdvantage}}

	s.Equal(advantage, asked(held, event(status.Save, facts{status.FacetAbility: status.Dex, status.FacetSeen: status.Yes})),
		"a Dexterity save from a creature she sees is advantaged")
	s.Empty(asked(held, event(status.Save, facts{status.FacetAbility: status.Dex, status.FacetSeen: status.No})),
		"from a creature she cannot see, or from none, it is not")
	s.Empty(asked(held, event(status.Save, facts{status.FacetAbility: status.Wis, status.FacetSeen: status.Yes})),
		"a Wisdom save is not, seen or not")

	unsaid := held.Ask(event(status.Save, facts{status.FacetAbility: status.Dex}))
	s.Require().Len(unsaid, 1)
	s.Equal(effects.Depends, unsaid[0].State, "with seen left out it depends")
	s.Empty(asked(held, event(status.Save, facts{status.FacetAbility: status.Dex})), "and fires nothing")
	s.Equal(effects.Depends, held.Ask(event(status.Save, facts{}))[0].State, "a save with no facts depends")
	deathSave := held.Ask(event(status.Save, facts{status.FacetSeen: status.No}))
	s.Require().Len(deathSave, 1)
	s.Equal(effects.DoesNotApply, deathSave[0].State, "a death save (seen no, no ability) does not apply")
}
