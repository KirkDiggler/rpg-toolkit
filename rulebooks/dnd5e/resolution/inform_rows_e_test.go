// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAHeldInspirationDieIsARowOnTheDeclarationAndEachCandidate: a held
// Bardic Inspiration die applies to the attack as a later choice — taken
// after the roll — so the declaration and each candidate show it, saying
// what it would add.
func (s *PreviewTestSuite) TestAHeldInspirationDieIsARowOnTheDeclarationAndEachCandidate() {
	inspired := s.rogue(s.given("inspired", "", map[string]any{"die": "1d6", status.GiverHole: "bard-1"}))
	out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, nil), inspired, informGoblin1, informGoblin2)

	row := s.rowOf(out.StatusRows, "inspired")
	s.Equal(generic.Applies, row.State)
	s.Equal("Bardic Inspiration", row.Title)
	s.Contains(row.Does, "Bardic Inspiration")
	for _, target := range []string{informGoblin1, informGoblin2} {
		row := s.rowOf(out.StatusRowsByTarget[target], "inspired")
		s.Equal(generic.Applies, row.State, "on %s", target)
	}
}

// TestASanctuaryHeldByTheTargetIsARow: a target seen holding Sanctuary
// shows its ward under the target, never dropped. Seen with what it was
// given with, the ward applies: the attacker saves against its DC. Seen
// without, what it does cannot be told — it depends, under its own title,
// never not-applying.
func (s *PreviewTestSuite) TestASanctuaryHeldByTheTargetIsARow() {
	known := previewSeenStatus("sanctuary", "")
	known.Given = fmt.Sprintf(`{%q:"cleric-1",%q:13}`, status.GiverHole, status.NumberCasterSaveDC)
	for name, tc := range map[string]struct {
		seen  encounter.SeenCondition
		state generic.State
		does  string
	}{
		"seen with what it was given with": {seen: known, state: generic.Applies, does: "attacker saves with wis against 13"},
		"seen bare":                        {seen: previewSeenStatus("sanctuary", ""), state: generic.Depends},
	} {
		s.Run(name, func() {
			out := s.inform(s.scene(everyoneSeesTheWholeMap{}, false, previewSeen{informGoblin1: {tc.seen}}), s.armed(), informGoblin1)
			row := s.rowOf(out.StatusRowsHeldByTarget[informGoblin1], "sanctuary")
			s.Equal(informGoblin1, row.Who)
			s.Equal("Sanctuary", row.Title)
			s.Equal(tc.state, row.State)
			s.Equal(tc.does, row.Does)
		})
	}
}
