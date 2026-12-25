// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// savedWith is d as a host decodes it from a sheet saved with a "conditions"
// key holding blobs: d marshalled, the key added, and the whole decoded back.
func savedWith(t *testing.T, d *Data, blobs ...string) *Data {
	t.Helper()

	raw, err := json.Marshal(d)
	require.NoError(t, err)
	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &doc))
	list := make([]json.RawMessage, 0, len(blobs))
	for _, blob := range blobs {
		list = append(list, json.RawMessage(blob))
	}
	doc["conditions"], err = json.Marshal(list)
	require.NoError(t, err)
	raw, err = json.Marshal(doc)
	require.NoError(t, err)

	var decoded Data
	require.NoError(t, json.Unmarshal(raw, &decoded))
	return &decoded
}

// A saved sheet's "conditions" key is held by the decode and by nothing a
// save writes: the rest of the sheet decodes as it did with a field for it.
func TestTheConditionsKeyIsHeldAndNeverWritten(t *testing.T) {
	d := &Data{ID: "held-1", Name: "Held"}
	saved := savedWith(t, d, `{"ref":{"module":"dnd5e","type":"conditions","id":"prone"}}`)

	require.Len(t, saved.savedConditions, 1)
	require.Equal(t, d.ID, saved.ID)
	require.Equal(t, d.Name, saved.Name)
	raw, err := json.Marshal(saved)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "conditions")
}
