// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// savesMatch checks the exact list in roll order, against the raw outcomes
// without using the converter under test.
func (s *GiveStatusTestSuite) savesMatch(saved []SaveToTell, rolls ...FollowUpOutcome) {
	s.T().Helper()
	if len(saved) != len(rolls) {
		s.T().Fatalf("Saved: got %d entries, want %d", len(saved), len(rolls))
	}
	for i, rolled := range rolls {
		s.Require().NotNil(rolled.Save.Result)
		result := rolled.Save.Result
		s.Equal(rolled.Source, saved[i].Source)
		s.Equal(encounter.MemberID(rolled.SaverID), saved[i].Save.Saver)
		s.Equal(string(rolled.Ability), saved[i].Save.Ability)
		s.Equal(result.Roll, saved[i].Save.Roll)
		s.Equal(result.Total, saved[i].Save.Total)
		s.Equal(result.DC, saved[i].Save.DC)
		s.Equal(result.Success, saved[i].Save.Succeeded)
	}
}

func (s *GiveStatusTestSuite) logSaved(label string, saved []SaveToTell) {
	s.T().Helper()
	proof, err := json.Marshal(saved)
	s.Require().NoError(err)
	s.T().Logf("%s: %s", label, proof)
}
