// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// A saved copy's address is its holder, its id and its link, and an
// unlinked copy's address differs from a linked copy's of the same id.
func TestAnAddressNamesOneCopy(t *testing.T) {
	linked := status.AddressOf("goblin", status.Data{ID: "blessed", Link: "bless#1", With: map[string]any{status.GiverHole: "cleric"}})
	require.Equal(t, status.Address{Holder: "goblin", Status: "blessed", Link: "bless#1"}, linked)
	require.NotEqual(t, linked, status.AddressOf("goblin", status.Data{ID: "blessed"}))

	raw, err := json.Marshal(linked)
	require.NoError(t, err)
	require.JSONEq(t, `{"holder":"goblin","status":"blessed","link":"bless#1"}`, string(raw))
}
