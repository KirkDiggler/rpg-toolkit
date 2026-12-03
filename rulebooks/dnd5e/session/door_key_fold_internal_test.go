// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// TestFoldADoorAKeyOpenedCarriesTheKeyAndNoRoll is rpg-project#1448: a key's
// opening beat carries `"dc": 0` beside `applied.key`, and the fold carries
// the key through and folds no check against DC 0.
func (s *ActFoldSuite) TestFoldADoorAKeyOpenedCarriesTheKeyAndNoRoll() {
	acts := foldActs("sess", "alice", ownStory([]record.Entry{
		s.beat("unlock:01HZZZZZZZZZZZZZZZZZZZDOOR", map[string]any{
			"beat": encounter.BeatDoor, "door": "gate", "state": "open", "actor": "alice",
			"dc": 0, "total": 0, "beaten": true, "applied": map[string]any{"key": "brass-key"},
		}),
	}))

	s.Require().Len(acts, 1)
	s.Equal(DoorAct{By: Party{Kind: PartyMember, ID: "alice"}, Door: "gate", State: "open", Key: "brass-key"}, acts[0].Body)
}
