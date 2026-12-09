// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A STATUS WITH ONLY A when_given STILL HOLDS NOTHING, exactly as it did
// before a status could be only a name and an end (rpg-project#1653): no
// library, no definition, no again, its acts at every giving. Pinned before
// the mark was built, so the two empty cases stay distinct.
func (s *statusSuite) TestAWhenGivenOnlyStatusStillHoldsNothing() {
	out, err := status.Compile(&status.CompileInput{ID: "marched", Status: json.RawMessage(march)})
	s.Require().NoError(err)
	s.True(out.HoldsNothing)
	s.Equal("Marched to the cells", out.Name)
	s.Empty(out.Library, "no library: nothing is held")
	s.Empty(out.DefinitionID)
	s.Empty(out.Again)
	s.Len(out.WhenGiven, 5)
}
