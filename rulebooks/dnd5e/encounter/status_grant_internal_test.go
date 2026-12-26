// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

// A STATUS GRANT NAMES A STATUS BY ID (status_grant.go): it carries nothing
// of the status, so its shape is refused only for having no id, no receiver
// or a receiver no word names; whether the game has the status is the host's
// to check; one grant is one kind.
func TestAStatusGrantIsRefusedWhereNobodyCouldMeanIt(t *testing.T) {
	ok := &StatusGrant{ID: "warmed-up", To: "speaker"}
	require.NoError(t, validateConsequence("row", Consequence{ApplyStatus: ok}, false), "an id and a receiver are the whole grant")
	for name, g := range map[string]*StatusGrant{
		"no id":           {To: "speaker"},
		"no receiver":     {ID: "warmed-up"},
		"an unknown word": {ID: "warmed-up", To: "everyone"},
		"nothing at all":  {},
	} {
		t.Run(name, func(t *testing.T) {
			require.Error(t, validateConsequence("row", Consequence{ApplyStatus: g}, false))
		})
	}
	require.ErrorContains(t, validateConsequence("row", Consequence{ApplyStatus: ok, Tells: "map"}, false), "one grant is one kind")
}

// WHAT A GIVING FILLS IN RIDES ON THE GRANT (rpg-project#1932): `with` is
// carried unread, refused only for a blank hole name or a value JSON cannot
// write, and a copy of the grant shares no map or list with it.
func TestAStatusGrantsWithIsCarriedAndItsOwn(t *testing.T) {
	g := StatusGrant{ID: "marched", To: "speaker", With: map[string]any{"region": "region-cells", "path": []any{map[string]any{"at": "gate"}}}}
	require.NoError(t, validateConsequence("row", Consequence{ApplyStatus: &g}, false))

	raw, err := json.Marshal(g)
	require.NoError(t, err)
	require.JSONEq(t, `{"id":"marched","to":"speaker","with":{"region":"region-cells","path":[{"at":"gate"}]}}`, string(raw))
	bare, err := json.Marshal(StatusGrant{ID: "marched", To: "speaker"})
	require.NoError(t, err)
	require.NotContains(t, string(bare), "with", "a grant with no `with` writes none")

	c := cloneStatusGrant(g)
	c.With["region"] = "region-hall"
	c.With["path"].([]any)[0].(map[string]any)["at"] = "cells"
	require.Equal(t, "region-cells", g.With["region"])
	require.Equal(t, "gate", g.With["path"].([]any)[0].(map[string]any)["at"], "the copy shares no nested map")

	for name, tc := range map[string]struct {
		with map[string]any
		why  string
	}{
		"a blank hole": {map[string]any{"": 1}, "`with` names a hole with a blank name"},
		"a NaN":        {map[string]any{"dc": math.NaN()}, "`with.dc` is not a value JSON can write"},
		"an infinity":  {map[string]any{"far": []any{math.Inf(1)}}, "`with.far` is not a value JSON can write"},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.why, StatusWithRefusal(tc.with))
			bad := StatusGrant{ID: "marched", To: "speaker", With: tc.with}
			require.ErrorContains(t, validateConsequence("row", Consequence{ApplyStatus: &bad}, false), tc.why)
		})
	}
	require.Empty(t, StatusWithRefusal(nil))
}
