// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// status_row_persist_internal_test.go: a row's `status` condition travels
// wherever a `When` is copied, saved, loaded or said (rpg-project#1561), so a
// row that works in memory does not lose its condition on save and load.
// Every id is a test fixture.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

func ssTable() Table {
	return Table{AnswerTime: {{Weight: 1, Hold: true, When: []When{ssHolds(ssDrunk)}}, {Weight: 1, Hold: true}}}
}

// TestAStatusRowSavedAndLoadedStillPicksByStatus: saved with the encounter and
// loaded back, the table still reads the creature's own status.
func TestAStatusRowSavedAndLoadedStillPicksByStatus(t *testing.T) {
	in, sheets := ssSetup(ssTable())
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}
	table := func(e *Encounter) Table {
		for _, m := range e.ToData().Members {
			if MemberID(m.ID) == ssTipsy {
				return m.Behaviors.Instances[0].Instance.Table
			}
		}
		t.Fatal("the creature is not saved")

		return nil
	}
	require.Equal(t, 0, ssPickTable(t, ssFacts(t, enc, ssTipsy), table(enc)), "before the save it picks the drunk row")

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.Contains(t, string(raw), `"Status":"drunk"`, "a behavior table is saved as the behavior module spells it")
	var data EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: in.Capabilities})
	require.NoError(t, err)

	require.Equal(t, 0, ssPickTable(t, ssFacts(t, loaded, ssTipsy), table(loaded)), "after the load it still does")
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30}
	require.Equal(t, 1, ssPickTable(t, ssFacts(t, loaded, ssTipsy), table(loaded)), "and follows the sheet, not the save")
}

func TestAStatusConditionRoundTripsThroughWhenData(t *testing.T) {
	w := ssHolds(ssDrunk)
	require.Equal(t, w, whenFromData(whenDataFrom(w)))
	require.Equal(t, ssDrunk, whenDataFrom(w).Status)

	inner := ssHolds(ssDrunk)
	not := When{Not: &inner}
	back := whenFromData(whenDataFrom(not))
	require.NotNil(t, back.Not)
	require.Equal(t, ssDrunk, back.Not.Status)
}

// TestASaveWithNoStatusRowWritesNoStatusKey: a condition that names no status
// is saved byte for byte as before.
func TestASaveWithNoStatusRowWritesNoStatusKey(t *testing.T) {
	written, err := json.Marshal(whenDataFrom(ssHolds(ssDrunk)))
	require.NoError(t, err)
	require.Contains(t, string(written), `"status":"drunk"`, "a status row writes the key")

	plain, err := json.Marshal(whenDataFrom(When{Enemy: EnemyReach}))
	require.NoError(t, err)
	require.JSONEq(t, `{"enemy":"reach"}`, string(plain), "and every other condition is the bytes it always was")

	in, _ := ssSetup(Table{AnswerTime: {{Weight: 1, Hold: true, When: []When{{Enemy: EnemyReach}}}}})
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	saved, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	require.NotContains(t, string(saved), `"Status"`, "a table with no status row saves no status key")
	require.NotContains(t, string(saved), `"status"`)
}

func TestAClonedStatusConditionKeepsItsId(t *testing.T) {
	table := ssTable()
	clone := cloneTable(table)
	require.Equal(t, ssDrunk, clone[AnswerTime][0].When[0].Status)

	clone[AnswerTime][0].When[0].Status = "changed"
	require.Equal(t, ssDrunk, table[AnswerTime][0].When[0].Status, "the original is its own")

	inner := ssHolds(ssDrunk)
	require.Equal(t, ssDrunk, cloneWhen(When{Not: &inner}).Not.Status)
}

func TestAStatusConditionIsSaidBesideItsRow(t *testing.T) {
	w := ssHolds(ssDrunk)
	require.Equal(t, "status drunk", whenShorthand(&w))
	not := When{Not: &w}
	require.Equal(t, "not status drunk", whenShorthand(&not))
}

// TestAStatusConditionIsAcceptedAtTheTableDoor: the vocabulary check does not
// read a status as an unknown deed.
func TestAStatusConditionIsAcceptedAtTheTableDoor(t *testing.T) {
	w := ssHolds(ssDrunk)
	require.NoError(t, validateWhenWords(&w))

	unknown := When{Deed: "tickled", Within: 3}
	require.ErrorIs(t, validateWhenWords(&unknown), ErrBadAnswer, "an unknown deed is still refused")
}

// ssPickTable is [ssPick] over a whole table.
func ssPickTable(t *testing.T, facts Facts, table Table) int {
	t.Helper()
	chosen, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: AnswerTime, Table: table, Facts: facts, Die: lowestDie{},
	})
	require.NoError(t, err)

	return chosen.Entry
}
