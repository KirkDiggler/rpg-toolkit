// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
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
