// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// storyOf is the steps a member is told: those told to the whole table, and
// those told to that member, never a record-only one.
func storyOf(steps []tableplay.Step, member string) []tableplay.Step {
	var out []tableplay.Step
	for _, st := range steps {
		if st.RecordOnly {
			continue
		}
		if len(st.Told) == 0 || slices.Contains(st.Told, member) {
			out = append(out, st)
		}
	}
	return out
}

func savedOf(steps []tableplay.Step) (tableplay.Step, bool) {
	for _, st := range steps {
		if st.Kind == tableplay.StepSaved {
			return st, true
		}
	}
	return tableplay.Step{}, false
}

func drinkWithWorking(t *testing.T, member string, total int) (tableplay.SittingData, *tableplay.PlayOutput) {
	t.Helper()
	data := threePlayers(t)
	checker := newSaveChecker(t, map[string][]int{member: {total}})
	checker.working = true
	out, err := tableplay.Play(ctx(), &tableplay.PlayInput{
		Data: data, Member: member, Move: contestMove, Host: tableplay.HostOf(checker, openDoor(), &giveLog{}),
	})
	require.NoError(t, err)
	return data, out
}

// THE WORKING IS A SHEET: it is told to the saver alone, as a watcher's is.
func TestTheSaversWorkingIsToldToTheSaverAlone(t *testing.T) {
	_, out := drinkWithWorking(t, "alice", 14)

	// positive first: the saver is told his working.
	mine := marshal(t, storyOf(out.Steps, "alice"))
	require.Contains(t, mine, workingMarker, "alice is told her own working")
	var working []tableplay.Step
	for _, st := range out.Steps {
		if strings.Contains(marshal(t, st), workingMarker) {
			working = append(working, st)
		}
	}
	require.Len(t, working, 1, "one step carries it")
	assert.Equal(t, []string{"alice"}, working[0].Told, "told to the saver alone")
	assert.Equal(t, "alice", working[0].Seat)
	assert.Equal(t, 14, working[0].Total)

	for _, other := range []string{"bram", "cara", "stranger"} {
		assert.NotContains(t, marshal(t, storyOf(out.Steps, other)), workingMarker, "%s is not told it", other)
	}
	for _, viewer := range []string{"alice", "bram", ""} {
		view, err := tableplay.ViewFor(out.Data, viewer, allKinds)
		require.NoError(t, err)
		assert.NotContains(t, marshal(t, view), workingMarker, "no view carries it")
	}
	assert.NotContains(t, marshal(t, out.Data), workingMarker, "nor the saved sitting")
	whole, err := tableplay.ViewOf(out.Data, allKinds)
	require.NoError(t, err)
	assert.NotContains(t, marshal(t, whole), workingMarker)
}

func TestTheWholeTableSeesTheTotalOfASave(t *testing.T) {
	_, out := drinkWithWorking(t, "alice", 14)
	for _, member := range []string{"alice", "bram", "cara"} {
		saved, ok := savedOf(storyOf(out.Steps, member))
		require.True(t, ok, "%s is told the save", member)
		assert.Equal(t, "alice", saved.Seat)
		assert.Equal(t, contestMove, saved.Move)
		assert.Equal(t, 14, saved.Total, "with its total")
		assert.Empty(t, saved.Roll, "and without the working")
	}
}

// a guard has no screen: his working is the record's, told to no one.
func TestAGuardsWorkingIsTheRecordsAndToldToNoOne(t *testing.T) {
	d := newGuardDeal(t, guardTable(t, "guard-a", nil), map[string][]int{"guard-a": {14}, "guard-b": {14}})
	d.checker.working = true
	out, err := d.deal(t)
	require.NoError(t, err)
	found := 0
	for _, st := range out.Steps {
		if strings.Contains(marshal(t, st), workingMarker) {
			found++
			assert.True(t, st.RecordOnly)
			assert.Empty(t, st.Told)
		}
	}
	assert.Equal(t, 2, found, "positive: both guards' workings are in the record")
	saved, ok := savedOf(storyOf(out.Steps, "alice"))
	require.True(t, ok, "and alice is told a guard's save")
	assert.Equal(t, 14, saved.Total)
	assert.Empty(t, saved.Roll)
}
