// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

// table_sight_test.go pins A PUBLIC TABLE STEP IS TOLD TO ITS SEATS AND TO
// THOSE WHO CAN SEE ONE (rpg-project#1544, ruling 16). The fixture is a yard
// cut into three rooms by walls, and every member in it is a fixture: alice
// sits in the north room, bo in the south-west room (walled from alice), cy
// stands in the north room beside alice, dee in the south-east room, out of
// sight of every seat. A member "walks" into or out of sight here by the
// range of her own sight changing between two steps, because the audience is
// judged by the sight answer at the moment each step is appended.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	tsAlice = encounter.MemberID("ts-alice")
	tsBo    = encounter.MemberID("ts-bo")
	tsCy    = encounter.MemberID("ts-cy")
	tsDee   = encounter.MemberID("ts-dee")
)

// tsYard is the three-room yard and the sight ranges it runs on.
func tsYard(t *testing.T) (*encounter.Encounter, sightRanges) {
	t.Helper()
	ranges := sightRanges{}
	props := append(wallRow(6, 0, 12), wallColumn(8, 7, 12)...)
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: encounter.FieldInput{
			Canvas:  encounter.CanvasInput{Void: encounter.VoidIsOpaque(), Orientation: encounter.HexesArePointyTop()},
			Regions: []encounter.RegionInput{rectRegion("yard", 0, 0, 13, 13)},
			Props:   props,
		},
		Members: []encounter.MemberInput{
			{ID: tsAlice, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 2}},
			{ID: tsBo, Kind: encounter.KindPlayer, Position: spatial.Position{X: 3, Y: 10}},
			{ID: tsCy, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 2}},
			{ID: tsDee, Kind: encounter.KindPlayer, Position: spatial.Position{X: 11, Y: 10}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         ranges,
			Equipment:     encounter.UnobservedEquipment{},
			Conditions:    encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	require.NoError(t, err)

	return enc, ranges
}

// tsStep records one table step by alice. Seats is the table's seats as the
// session would pass them.
func tsStep(enc *encounter.Encounter, detail encounter.TableStepDetail) (uint64, error) {
	detail.Table, detail.Step, detail.Data = "t", "rolled", json.RawMessage(`{}`)
	landed, err := recordOne(enc, &encounter.RecordInput{Kind: encounter.OutcomeTableStep, Actor: tsAlice, Table: &detail})
	if err != nil {
		return 0, err
	}

	return landed.Seq, nil
}

// tsSeats is the two seats of the fixture's table.
func tsSeats() []encounter.MemberID { return []encounter.MemberID{tsAlice, tsBo} }

// tsHolds is whether who's story holds the entry at seq.
func tsHolds(t *testing.T, enc *encounter.Encounter, who encounter.MemberID, seq uint64) bool {
	t.Helper()
	story, err := enc.Story(&encounter.StoryInput{Audience: who})
	require.NoError(t, err)
	for _, entry := range story {
		if entry.Seq == seq {
			return true
		}
	}

	return false
}

func TestAPublicTableStepIsToldToItsSeats(t *testing.T) {
	enc, _ := tsYard(t)
	seq, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)

	require.True(t, tsHolds(t, enc, tsAlice, seq), "a seat is told")
	require.True(t, tsHolds(t, enc, tsBo, seq), "and so is the other")
}

func TestAMemberWhoSeesASeatIsTold(t *testing.T) {
	enc, _ := tsYard(t)
	seq, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)

	require.True(t, tsHolds(t, enc, tsCy, seq), "cy stands beside a seat and is told")
}

func TestAMemberInAnotherRoomIsNotTold(t *testing.T) {
	enc, _ := tsYard(t)
	seq, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)

	require.True(t, tsHolds(t, enc, tsCy, seq), "one in sight is told")
	require.False(t, tsHolds(t, enc, tsDee, seq), "one behind the walls is not")
}

func TestASeatIsToldEvenWhenItCannotSeeAnotherSeat(t *testing.T) {
	enc, _ := tsYard(t)
	witnesses, err := enc.Witnesses(tsAlice)
	require.NoError(t, err)
	require.Contains(t, witnesses, tsCy, "precondition: the sight answer works here")
	require.NotContains(t, witnesses, tsBo, "precondition: bo cannot see alice through the wall")

	seq, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)
	require.True(t, tsHolds(t, enc, tsBo, seq), "bo is at the table, and told")
}

func TestAMemberWhoGainsSightBetweenStepsIsToldFromTheNextStep(t *testing.T) {
	enc, ranges := tsYard(t)
	ranges[tsCy] = 0
	first, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)
	require.True(t, tsHolds(t, enc, tsAlice, first), "the seat is told the first step")

	ranges[tsCy] = unlimitedSight
	second, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)

	require.True(t, tsHolds(t, enc, tsCy, second), "cy sees the table now and is told the second step")
	require.False(t, tsHolds(t, enc, tsCy, first), "and holds nothing of the first")
}

func TestAMemberWhoLosesSightBetweenStepsStopsBeingTold(t *testing.T) {
	enc, ranges := tsYard(t)
	first, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)
	require.True(t, tsHolds(t, enc, tsCy, first), "cy sees the table and is told the first step")

	ranges[tsCy] = 0
	second, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)

	require.True(t, tsHolds(t, enc, tsAlice, second), "the seat is told the second step")
	require.False(t, tsHolds(t, enc, tsCy, second), "cy is not")
	require.True(t, tsHolds(t, enc, tsCy, first), "and keeps the first")
}

func TestAToldStepKeepsItsAudience(t *testing.T) {
	enc, _ := tsYard(t)
	seq, err := tsStep(enc, encounter.TableStepDetail{Told: []encounter.MemberID{tsDee}})
	require.NoError(t, err)

	require.True(t, tsHolds(t, enc, tsDee, seq), "the one it is told to holds it")
	require.False(t, tsHolds(t, enc, tsAlice, seq), "and no seat nor anyone who sees one does")
	require.False(t, tsHolds(t, enc, tsCy, seq))
}

func TestARecordOnlyStepKeepsItsAudience(t *testing.T) {
	enc, _ := tsYard(t)
	seq, err := tsStep(enc, encounter.TableStepDetail{RecordOnly: true})
	require.NoError(t, err)

	all, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	require.NoError(t, err)
	found := false
	for _, entry := range all.Entries {
		found = found || entry.Seq == seq
	}
	require.True(t, found, "the record holds it")
	for _, who := range []encounter.MemberID{tsAlice, tsBo, tsCy, tsDee} {
		require.False(t, tsHolds(t, enc, who, seq), "%s does not", who)
	}
}

func TestSeatsWithAFixedAudienceIsRefused(t *testing.T) {
	enc, _ := tsYard(t)
	_, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err, "seats alone are allowed")

	before := len(enc.ToData().Log.Entries)
	_, err = tsStep(enc, encounter.TableStepDetail{Seats: tsSeats(), Told: []encounter.MemberID{tsAlice}})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
	_, err = tsStep(enc, encounter.TableStepDetail{Seats: tsSeats(), RecordOnly: true})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
	require.Len(t, enc.ToData().Log.Entries, before, "nothing was appended")
}

func TestSeatsAreRefusedByName(t *testing.T) {
	enc, _ := tsYard(t)
	before := len(enc.ToData().Log.Entries)

	_, err := tsStep(enc, encounter.TableStepDetail{Seats: []encounter.MemberID{tsAlice, "nobody"}})
	require.ErrorIs(t, err, encounter.ErrNotMember)
	_, err = tsStep(enc, encounter.TableStepDetail{Seats: []encounter.MemberID{tsAlice, tsAlice}})
	require.ErrorIs(t, err, encounter.ErrInvalidData)
	require.Len(t, enc.ToData().Log.Entries, before, "nothing was appended")
}

func TestADetailWithoutSeatsKeepsTheDefault(t *testing.T) {
	enc, _ := tsYard(t)
	withSeats, err := tsStep(enc, encounter.TableStepDetail{Seats: tsSeats()})
	require.NoError(t, err)
	require.False(t, tsHolds(t, enc, tsDee, withSeats), "with seats the far member is left out")

	plain, err := tsStep(enc, encounter.TableStepDetail{})
	require.NoError(t, err)
	for _, who := range []encounter.MemberID{tsAlice, tsBo, tsCy, tsDee} {
		require.True(t, tsHolds(t, enc, who, plain), "%s is told, as on main", who)
	}
}
