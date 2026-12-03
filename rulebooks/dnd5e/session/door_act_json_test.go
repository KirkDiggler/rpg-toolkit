// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// door_act_json_test.go is rpg-project#1479's amendment 1: a new field on a
// serialized type is left out when empty, so every existing reader of a door
// act meets no key it has never seen. Marshalled with encoding/json, the
// encoder this module's act tests and the host transport marshal acts with.

// A door act that no key opened carries no `Key` at all.
func TestADoorActNoKeyOpenedMarshalsWithNoKey(t *testing.T) {
	raw, err := json.Marshal(session.DoorAct{Door: "g", State: "open"})
	require.NoError(t, err)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	require.NotContains(t, fields, "Key", "an empty key is left out")
	require.Contains(t, fields, "Door", "and its neighbours are as they were")
}

// A door act a key opened carries `"Key":"<id>"`.
func TestADoorActAKeyOpenedMarshalsTheKey(t *testing.T) {
	raw, err := json.Marshal(session.DoorAct{Door: "g", State: "open", Key: "brass-key"})
	require.NoError(t, err)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(raw, &fields))
	require.Equal(t, "brass-key", fields["Key"])
}
