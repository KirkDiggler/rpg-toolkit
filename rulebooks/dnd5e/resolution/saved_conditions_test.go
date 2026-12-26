// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
)

// savedWithConditions is data as a sheet saved with a "conditions" key
// decodes: the same sheet, encoded, given the key holding blobs, and decoded
// again. The decode is the only way a sheet carries old conditions now
// ([character.Data.UnmarshalJSON]); a strict load refuses it by name
// ([character.ErrHoldsCondition]). With no blobs it is data itself.
func savedWithConditions(t testing.TB, data *character.Data, blobs ...json.RawMessage) *character.Data {
	t.Helper()
	if len(blobs) == 0 {
		return data
	}
	encoded, err := json.Marshal(data)
	require.NoError(t, err)
	var wire map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &wire))
	wire["conditions"], err = json.Marshal(blobs)
	require.NoError(t, err)
	encoded, err = json.Marshal(wire)
	require.NoError(t, err)
	saved := &character.Data{}
	require.NoError(t, json.Unmarshal(encoded, saved))
	return saved
}

// unreadableCondition is a condition blob whose ref names nothing: the
// strict load refuses it as "an unreadable condition".
func unreadableCondition() json.RawMessage { return json.RawMessage(`{"ref":"nonsense"}`) }
