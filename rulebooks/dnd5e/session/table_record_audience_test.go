// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// aFullHand is a hand with a cup, a watch, a turn, a spot and a show, on a site
// whose party and table share nothing (each their own), so each member's acts
// are exactly the entries told to her.
func aFullHand(t *testing.T) *tableScene {
	t.Helper()
	s := bobWatchesAliceTurns(t, ownTable, 10, siteKey, ownParty)
	_, err := s.rawMove("alice", session.TableMoveShow)
	require.NoError(t, err)

	return s
}

// tableEvents is the record's table_step events, oldest first, each with the
// kind of step it holds.
type tableEvent struct {
	event session.RecordEvent
	kind  tableplay.StepKind
	seat  string
}

func tableEvents(t *testing.T, s *tableScene) []tableEvent {
	t.Helper()
	out, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	var events []tableEvent
	for _, ev := range out.Events {
		if ev.Beat != encounter.BeatTableStep {
			continue
		}
		body, err := session.TableStepOfRecord(ev.Fields)
		require.NoError(t, err)
		events = append(events, tableEvent{event: ev, kind: body.Step.Kind, seat: body.Step.Seat})
	}

	return events
}

// firstOfSeat is firstOf for the steps one seat made: every guard's roll goes
// under the cup now, so the first cupped or shown step of a hand is a guard's.
func firstOfSeat(t *testing.T, events []tableEvent, kind tableplay.StepKind, seat string) session.RecordEvent {
	t.Helper()
	for _, e := range events {
		if e.kind == kind && e.seat == seat {
			return e.event
		}
	}
	require.FailNow(t, "no such step in the record", string(kind)+" of "+seat)

	return session.RecordEvent{}
}

func firstOf(t *testing.T, events []tableEvent, kind tableplay.StepKind) session.RecordEvent {
	t.Helper()
	for _, e := range events {
		if e.kind == kind {
			return e.event
		}
	}
	require.FailNow(t, "no such step in the record", string(kind))

	return session.RecordEvent{}
}

func TestARecordEventCarriesItsAudience(t *testing.T) {
	s := aFullHand(t)
	events := tableEvents(t, s)

	// an entry told to one member names her.
	require.Equal(t, []string{"alice"}, firstOf(t, events, tableplay.StepTurned).Audience)
	require.Equal(t, []string{"bob"}, firstOf(t, events, tableplay.StepWatched).Audience)
	require.Equal(t, []string{"bob"}, firstOf(t, events, tableplay.StepSpotted).Audience, "bob beat the cheat")

	// an entry told to the others names them, and not the roller.
	cupped := firstOfSeat(t, events, tableplay.StepCupped, "alice").Audience
	require.ElementsMatch(t, []string{"bob", "carol", "guard-1", "guard-2"}, cupped)

	// an entry told to the table says so: every member at it, the guards too,
	// and those who can see a seat. guard-far stands out of sight of both tables'
	// seats, so a public step is not told to him (rpg-project#1544).
	sighted := []string{"alice", "bob", "carol", "guard-1", "guard-2"}
	require.ElementsMatch(t, sighted, firstOfSeat(t, events, tableplay.StepShown, "alice").Audience)
	require.ElementsMatch(t, sighted, firstOf(t, events, tableplay.StepDealt).Audience)
	require.NotContains(t, firstOf(t, events, tableplay.StepDealt).Audience, "guard-far", "a member out of sight is not told")
}

func TestARecordOnlyEntryHasAnEmptyAudience(t *testing.T) {
	s := aFullHand(t)
	events := tableEvents(t, s)

	require.NotEmpty(t, firstOf(t, events, tableplay.StepTurned).Audience, "a told entry names its seat")
	compared := firstOf(t, events, tableplay.StepCompared)
	require.Empty(t, compared.Audience, "the compare was told to no one")
	body, err := session.TableStepOfRecord(compared.Fields)
	require.NoError(t, err, "and it still reads")
	require.Equal(t, tableplay.StepCompared, body.Step.Kind)
}

func TestARecordEventsAudienceIsTheSameLiveAndRead(t *testing.T) {
	s := aFullHand(t)
	first, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	again, err := readRecord(s.mgr, "")
	require.NoError(t, err)
	require.Equal(t, first.Events, again.Events)
}

// The typed step the record read gives is the typed step the act path gives:
// for each member, her table acts are exactly the table entries told to her,
// decoded by the one function.
func TestTheRecordReadAndTheActPathGiveTheSameTypedStep(t *testing.T) {
	s := aFullHand(t)
	events := tableEvents(t, s)

	kinds := map[tableplay.StepKind]bool{}
	for _, e := range events {
		kinds[e.kind] = true
	}
	for _, want := range []tableplay.StepKind{
		tableplay.StepDealt, tableplay.StepRolled, tableplay.StepCupped, tableplay.StepWatched,
		tableplay.StepTurned, tableplay.StepCompared, tableplay.StepSpotted, tableplay.StepShown,
	} {
		require.True(t, kinds[want], "the hand holds a %s step", want)
	}

	for _, who := range []string{"alice", "bob", "carol"} {
		var told []session.TableStepAct
		for _, e := range events {
			for _, member := range e.event.Audience {
				if member != who {
					continue
				}
				body, err := session.TableStepOfRecord(e.event.Fields)
				require.NoError(t, err)
				told = append(told, body)
			}
		}
		require.NotEmpty(t, told, who)
		require.Equal(t, told, tableActs(t, s.mgr, who), "%s: the act path and the record read agree", who)
	}

	// the watcher's and the turner's own steps carry their roll as the one Roll.
	turned, err := session.TableStepOfRecord(firstOf(t, events, tableplay.StepTurned).Fields)
	require.NoError(t, err)
	require.NotNil(t, turned.Roll)
	watched, err := session.TableStepOfRecord(firstOf(t, events, tableplay.StepWatched).Fields)
	require.NoError(t, err)
	require.NotNil(t, watched.Roll)
}

func TestTableStepOfRecordKeepsAnUnknownKind(t *testing.T) {
	fields := json.RawMessage(`{"beat":"table_step","actor":"alice","table":"t","step":"dance","data":{"kind":"dance","seat":"alice","view":{}}}`)
	body, err := session.TableStepOfRecord(fields)
	require.NoError(t, err)
	require.Equal(t, tableplay.StepKind("dance"), body.Step.Kind, "the kind it was written with")
	require.Equal(t, "t", body.Table)
	require.Nil(t, body.Roll)
}

func TestTableStepOfRecordNamesTheKindOfARowItCannotRead(t *testing.T) {
	cases := map[string]string{
		"data that is not a step": `{"beat":"table_step","actor":"alice","table":"t","step":"turned","data":"nope"}`,
		"data of the wrong shape": `{"beat":"table_step","actor":"alice","table":"t","step":"fined","data":[1,2]}`,
	}
	for name, fields := range cases {
		body, err := session.TableStepOfRecord(json.RawMessage(fields))
		require.Error(t, err, name)
		require.Equal(t, session.TableStepAct{}, body, "%s: never a blank step beside an error", name)
	}
	_, err := session.TableStepOfRecord(json.RawMessage(cases["data that is not a step"]))
	require.ErrorContains(t, err, `"turned"`)
	_, err = session.TableStepOfRecord(json.RawMessage(cases["data of the wrong shape"]))
	require.ErrorContains(t, err, `"fined"`)

	_, err = session.TableStepOfRecord(json.RawMessage(`not json`))
	require.ErrorContains(t, err, "table step")
	_, err = session.TableStepOfRecord(nil)
	require.Error(t, err)
}

func TestTableStepOfRecordRefusesARollItCannotRead(t *testing.T) {
	fields := json.RawMessage(`{"beat":"table_step","actor":"bob","table":"t","step":"watched","data":{"kind":"watched","seat":"bob","total":9,"roll":{"not":"a calculation"},"view":{}}}`)
	_, err := session.TableStepOfRecord(fields)
	require.Error(t, err)
	require.ErrorContains(t, err, `"watched"`)
}
