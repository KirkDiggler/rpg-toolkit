// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// S25c. A seat put out because its move failed is told as `out`, naming the
// move; it is never told as folded. Public, like the fold: no roll, no working.
// The names and numbers are the contest fixture's placeholders.

func TestAFailedDrinkIsAnOutStepNamingTheMove(t *testing.T) {
	data, _ := contestThree(t)
	good, _, err := drinkBy(t, data, "alice", 20)
	require.NoError(t, err)
	require.Nil(t, stepOf(good.Steps, tableplay.StepOut), "positive first: a drink that holds puts nobody out")
	require.NotNil(t, stepOf(good.Steps, tableplay.StepSaved), "positive first: the save is a step")

	out, _, err := drinkBy(t, good.Data, "bram", 5)
	require.NoError(t, err)
	st := stepOf(out.Steps, tableplay.StepOut)
	require.NotNil(t, st, "a failed drink is out")
	assert.Equal(t, "bram", st.Seat)
	assert.Equal(t, contestMove, st.Move)
	assert.Nil(t, stepOf(out.Steps, tableplay.StepFolded), "and is never told as a fold")
	assert.Empty(t, st.Told, "told to everyone, as a fold is")
	assert.False(t, st.RecordOnly)
	assert.Empty(t, st.Roll, "no roll")
	assert.Zero(t, st.Total, "no total")
	assert.Empty(t, st.Faces)
}
