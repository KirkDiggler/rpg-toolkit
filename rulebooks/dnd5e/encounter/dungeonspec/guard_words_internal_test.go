// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

// keysWritten are the keys the machine itself writes for a value: every field
// set, so a word the machine gains shows here with no list of ours to edit.
func keysWritten(t *testing.T, v any) []string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	dec := json.NewDecoder(bytes.NewReader(raw))
	_, err = dec.Token() // the opening brace
	require.NoError(t, err)
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		require.NoError(t, err)
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		require.NoError(t, dec.Decode(&skip))
	}

	return keys
}

// The words the unknown-word sentence lists are the machine's own guard keys,
// and the keys it names for a body are that body's: a word the machine gains
// cannot leave the sentence stale (review of 2808).
func TestTheGuardWordsSentenceListsWhatTheMachineWrites(t *testing.T) {
	full := machine.Guard{
		All: []machine.Guard{{}}, Any: []machine.Guard{{}}, Not: &machine.Guard{},
		Fact:   &machine.FactLeaf{Name: "n", Op: "eq", Value: 1},
		Flag:   "f",
		Scope:  &machine.ScopeLeaf{Within: 1, Regions: 1},
		Rounds: &machine.RoundsLeaf{Op: "eq", N: 1},
	}
	written := keysWritten(t, full)
	require.Len(t, written, 7, "positive first: the probe wrote every guard word")
	require.Equal(t, written, guardWords)
	require.Equal(t, keysWritten(t, *full.Fact), guardBodyKeys["fact"])
	require.Equal(t, keysWritten(t, *full.Scope), guardBodyKeys["scope"])
	require.Equal(t, keysWritten(t, *full.Rounds), guardBodyKeys["rounds"])
}
