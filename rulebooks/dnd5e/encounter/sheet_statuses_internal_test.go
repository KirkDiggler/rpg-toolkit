// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// sheet_statuses_internal_test.go is THE CARRIER A CREATURE'S MACHINE READS ITS
// OWN STATUS THROUGH (rpg-project#1561): the sheet door's [SheetFacts.Statuses]
// reaches the [Facts] a table is picked from, on both doors that fill them.
// Every status id here is a test fixture.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	ssDrunk = "drunk"
	ssTipsy = MemberID("ss-tipsy")
	ssSober = MemberID("ss-sober")
)

// ssSetup is a yard with alice and two creatures, the first holding table
// when one is given, and the sheets the host answers with, which a test may
// change between two asks.
func ssSetup(table Table) (*SetupInput, sheetFacts) {
	sheets := sheetFacts{
		"alice": {SpeedFeet: 30}, ssTipsy: {SpeedFeet: 30}, ssSober: {SpeedFeet: 30},
	}

	return &SetupInput{
		Field: FieldInput{
			Canvas:   CanvasInput{Void: VoidIsTransparent(), Orientation: HexesArePointyTop()},
			Regions:  []RegionInput{rectRegion("yard", 0, 0, 8, 8)},
			Factions: []FactionInput{{ID: "watch"}},
		},
		Members: []MemberInput{
			{ID: "alice", Kind: KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: ssTipsy, Kind: KindMonster, Faction: "watch", Position: spatial.Position{X: 3, Y: 1}, Behaviors: ordinaryBehavior(table)},
			{ID: ssSober, Kind: KindMonster, Faction: "watch", Position: spatial.Position{X: 4, Y: 1}},
		},
		Endings: []EndingInput{{Key: "called", Trigger: TriggerExternal{}}},
		Capabilities: Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     UnobservedEquipment{},
			Conditions:    UnobservedEquipment{},
			Sheets:        sheets,
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors:        Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
		},
	}, sheets
}

// ssYard is [ssSetup] with no table, opened.
func ssYard(t *testing.T) (*Encounter, sheetFacts) {
	t.Helper()
	in, sheets := ssSetup(nil)
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc, sheets
}

func ssHolds(id string) When { return When{Status: id} }

// ssPick rolls a table whose first row waits on w and whose second is a
// standing hold, on the lowest face: 0 when the row is on the table.
func ssPick(t *testing.T, facts Facts, w When) int {
	t.Helper()
	table := Table{AnswerTime: {{Weight: 1, Hold: true, When: []When{w}}, {Weight: 1, Hold: true}}}
	chosen, err := behavior.Pick(context.Background(), &behavior.PickInput{
		Key: AnswerTime, Table: table, Facts: facts, Die: lowestDie{},
	})
	require.NoError(t, err)

	return chosen.Entry
}

func ssFacts(t *testing.T, enc *Encounter, id MemberID) Facts {
	t.Helper()
	facts, err := enc.factsFor(id)
	require.NoError(t, err)

	return facts
}

func TestARowIsPickedWhileTheSheetSaysTheStatusIsHeld(t *testing.T) {
	enc, sheets := ssYard(t)
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}
	require.Equal(t, 0, ssPick(t, ssFacts(t, enc, ssTipsy), ssHolds(ssDrunk)), "a drunk creature picks the drunk row")

	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30}
	require.Equal(t, 1, ssPick(t, ssFacts(t, enc, ssTipsy), ssHolds(ssDrunk)), "with the sheet saying none it picks the other row")
}

func TestANotRowIsPickedWhileTheSheetSaysTheStatusIsNotHeld(t *testing.T) {
	enc, sheets := ssYard(t)
	inner := ssHolds(ssDrunk)
	not := When{Not: &inner}
	require.Equal(t, 0, ssPick(t, ssFacts(t, enc, ssTipsy), not), "a sober creature picks the not-drunk row")

	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}
	require.Equal(t, 1, ssPick(t, ssFacts(t, enc, ssTipsy), not), "a drunk one does not")
}

func TestEachCreatureReadsItsOwnSheetsStatuses(t *testing.T) {
	enc, sheets := ssYard(t)
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}

	require.Equal(t, 0, ssPick(t, ssFacts(t, enc, ssTipsy), ssHolds(ssDrunk)), "the drunk one picks the drunk row")
	require.Equal(t, 1, ssPick(t, ssFacts(t, enc, ssSober), ssHolds(ssDrunk)), "the one beside it, holding none, does not")
}

func TestTheStatusesArePulledAtEveryPick(t *testing.T) {
	enc, sheets := ssYard(t)
	require.Equal(t, 1, ssPick(t, ssFacts(t, enc, ssTipsy), ssHolds(ssDrunk)), "not drunk yet")

	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}
	require.Equal(t, 0, ssPick(t, ssFacts(t, enc, ssTipsy), ssHolds(ssDrunk)), "given between two picks, the second follows it")

	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30}
	require.Equal(t, 1, ssPick(t, ssFacts(t, enc, ssTipsy), ssHolds(ssDrunk)), "ended again, the third follows that")
}

func TestAMemberWhoseSheetSaysNothingHoldsNoStatus(t *testing.T) {
	enc, _ := ssYard(t)
	facts := ssFacts(t, enc, ssSober)
	require.Empty(t, facts.Statuses)
	require.Equal(t, 1, ssPick(t, facts, ssHolds(ssDrunk)), "its `status` condition is false, and no error")
}

// TestTheTimeDoorsViewCarriesTheSheetsStatuses: a driver is handed a view, and
// the facts it picks from are read off it ([factsFromView]).
func TestTheTimeDoorsViewCarriesTheSheetsStatuses(t *testing.T) {
	enc, sheets := ssYard(t)
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}

	view, err := enc.buildMonsterView(enc.members[ssTipsy], TurnBudget{}, 0, ClockTurn)
	require.NoError(t, err)
	require.Equal(t, []string{ssDrunk}, view.Statuses, "the view carries what the sheet said")
	require.Equal(t, 0, ssPick(t, factsFromView(view), ssHolds(ssDrunk)), "and a row on it is on the table")

	other, err := enc.buildMonsterView(enc.members[ssSober], TurnBudget{}, 0, ClockTurn)
	require.NoError(t, err)
	require.Empty(t, other.Statuses, "the creature beside it holds none")
	require.Equal(t, 1, ssPick(t, factsFromView(other), ssHolds(ssDrunk)))
}

func TestAViewsStatusesBecomeTheFactsStatuses(t *testing.T) {
	facts := factsFromView(MonsterView{Statuses: []string{ssDrunk}})
	require.Equal(t, []string{ssDrunk}, facts.Statuses)
	require.Equal(t, 0, ssPick(t, facts, ssHolds(ssDrunk)))
	require.Empty(t, factsFromView(MonsterView{}).Statuses)
}

func TestABlankStatusIdIsRefusedForItsReason(t *testing.T) {
	require.NoError(t, validateSheetFacts(SheetFacts{Statuses: []string{ssDrunk}}), "a named id passes")

	err := validateSheetFacts(SheetFacts{Statuses: []string{ssDrunk, "  "}})
	require.EqualError(t, err, "statuses names a status with no id")
}

// TestASheetWithABlankStatusIsRefusedAtTheDoor: the same refusal where a verb
// asks the sheets.
func TestASheetWithABlankStatusIsRefusedAtTheDoor(t *testing.T) {
	enc, sheets := ssYard(t)
	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{ssDrunk}}
	_, err := enc.factsFor(ssTipsy)
	require.NoError(t, err, "a named status is read")

	sheets[ssTipsy] = SheetFacts{SpeedFeet: 30, Statuses: []string{""}}
	_, err = enc.factsFor(ssTipsy)
	require.ErrorIs(t, err, ErrInvalidData)
	require.Contains(t, err.Error(), "statuses names a status with no id")
}
