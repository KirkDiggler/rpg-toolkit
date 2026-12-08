// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

func TestAnOfferedMoveIsWrittenSmall(t *testing.T) {
	zero := 0
	three := 3
	for name, tc := range map[string]struct {
		move tableplay.OfferedMove
		want string
	}{
		"a plain move":        {tableplay.OfferedMove{Name: "roll", Sends: "roll"}, `{"name":"roll","sends":"roll"}`},
		"a keep with a floor": {tableplay.OfferedMove{Name: "keep", Sends: "keep", AtLeast: 1}, `{"name":"keep","sends":"keep","at_least":1}`},
		"a cheat with a limit": {
			tableplay.OfferedMove{Name: "Palm", Sends: "turn", Skill: "sleight-of-hand", UsesLeft: &three},
			`{"name":"Palm","sends":"turn","skill":"sleight-of-hand","uses_left":3}`,
		},
		"a limit that is spent still says so": {
			tableplay.OfferedMove{Name: "Palm", Sends: "turn", UsesLeft: &zero},
			`{"name":"Palm","sends":"turn","uses_left":0}`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := json.Marshal(tc.move)
			require.NoError(t, err)
			assert.JSONEq(t, tc.want, string(raw))
		})
	}
}
