// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// notInPlay opens the words of a status that is held but plays nothing yet,
// the rulebook's one convention for it (Blessing of the Trickster's "Not yet
// implemented. Will grant …"). The sentence after it says what the status
// will do, and the whole of it is deleted when the effects land.
const notInPlay = status.NotInPlayWords + " "

// marksReadByName are the rulebook's marks (no effects, no endings) that do
// play: something outside the status reads it by its id. Each entry names
// every reader in this repository: a mark is honest while at least one plays
// it, and naming them all is what lets a reader of this list see where. A mark that is in neither this list nor says it is not in
// play would read as a working feature on the sheet.
var marksReadByName = map[string]string{
	refs.Statuses.NimbleEscape().ID: "monster/spend_profile.go prices a holder's Disengage at a bonus action; " +
		"session/sheets.go (bonusDisengageOf) offers it as the holder's bonus-action Disengage",
	refs.Statuses.DiscipleOfLife().ID: "character/casting.go (CastDefinition) adds 2 + the spell's level to its holder's " +
		"healing spell of 1st level or higher",
}

// TestEveryMarkSaysWhetherItPlays holds the sheet's words honest: a status
// with no effect and no ending does nothing on its own, so its detail says
// it is not in play yet unless a reader named above plays it.
func TestEveryMarkSaysWhetherItPlays(t *testing.T) {
	marks := 0
	for _, st := range status.Rulebook() {
		if len(st.Effects) > 0 || len(st.Ends) > 0 {
			continue
		}
		marks++
		t.Run(st.Name, func(t *testing.T) {
			if reader, ok := marksReadByName[st.Name]; ok {
				require.NotContains(t, st.Detail, notInPlay, "%s plays through %s", st.Name, reader)
				return
			}
			require.True(t, strings.HasPrefix(st.Detail, notInPlay),
				"%s has no effect and no ending, and its detail reads as working: %q", st.Name, st.Detail)
			require.True(t, status.SaysNotInPlay(st), "%s: an offer reads the same words (rpg-project#2081)", st.Name)
			require.Greater(t, len(st.Detail), len(notInPlay), "%s says what it will do", st.Name)
		})
	}
	require.NotZero(t, marks, "the rulebook holds marks to judge")
}
