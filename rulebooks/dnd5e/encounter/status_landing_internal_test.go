// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// status_landing_internal_test.go is A CREATURE'S OWN MACHINE HEARING OF A
// STATUS AT ONCE (rpg-project#1656, ruling 38 on rpg-project#851), through
// [Encounter.LandStatusChanges]: the verb the session calls with what changed
// on a sheet. Internal, because the record and the world's high-water are the
// composition's own. The guard is soGuard on the posted hall's fixture;
// `drunk` is OUR placeholder, not the operator's content.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

const stsLine = "Hic!"

// stsHall is the hall with a guard whose machine is states and whose table
// has an `alarm` row saying stsLine; the guard is the garrison's, neutral to
// the party, alice among the members.
func stsHall(t *testing.T, states map[string]machine.State, down ...MemberID) *Encounter {
	t.Helper()

	return stsHallGiving(t, states, nil, down...)
}

// stsHallGiving is [stsHall] with the consequences a state's entering gives.
func stsHallGiving(t *testing.T, states map[string]machine.State, outcomes map[string][]Consequence, down ...MemberID) *Encounter {
	t.Helper()
	g := soGuardIn(t, outcomes)
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", states)
	table := holds()
	table["alarm"] = []Answer{{Weight: 1, Say: stsLine, Loudness: string(LoudnessShout)}}
	g.Behaviors.Instances[0].Instance.Table = table
	in := postedSetup(everyoneSeesTheWholeMap{}, g)
	in.Members[0].Position = sisStart
	if len(down) > 0 {
		in.Participation = &propagationStanding{down: down}
	}
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

// beatStatusGiven and beatStatusEnded are the beats a step waits on.
func beatStatusGiven(id string) machine.Beat { return machine.Beat(StatusGivenBeat + id) }
func beatStatusEnded(id string) machine.Beat { return machine.Beat(StatusEndedBeat + id) }

func stsSaid(t *testing.T, enc *Encounter) int {
	t.Helper()
	n := 0
	for _, b := range storyOf(t, enc) {
		if b["beat"] == BeatSpeech && b["speaker"] == string(soGuard) && b["words"] == stsLine {
			n++
		}
	}

	return n
}

func stsSteps(on machine.Beat, to string, do ...machine.Act) map[string]machine.State {
	return map[string]machine.State{
		"calm": {Transitions: []machine.Transition{{On: on, To: to, Do: do}}},
		"loud": {}, "rowdy": {},
	}
}

func land(t *testing.T, enc *Encounter, member MemberID, changes ...StatusChange) *LandStatusChangesOutput {
	t.Helper()
	out, err := enc.LandStatusChanges(&LandStatusChangesInput{Member: member, Changes: changes})
	require.NoError(t, err)

	return out
}

func TestAGivenStatusStepsHisMachineAtOnce(t *testing.T) {
	enc := stsHall(t, stsSteps(beatStatusGiven("drunk"), "loud"))
	require.Equal(t, "calm", stateOf(enc, soGuard), "positive first: he starts in calm")
	water := enc.clock.ToData().HighWater

	out := land(t, enc, soGuard, StatusChange{ID: "drunk", Giver: "alice"})

	require.Equal(t, "loud", stateOf(enc, soGuard), "his machine stepped before the verb returned")
	require.Equal(t, []StatusChange{{ID: "drunk", Giver: "alice"}}, out.Landed)
	require.Empty(t, out.Skipped)
	require.Equal(t, water, enc.clock.ToData().HighWater, "a reaction spends no round")
	require.Empty(t, enc.landed, "nothing is left landed")
}

func TestARowAnswersAGivenStatus(t *testing.T) {
	enc := stsHall(t, stsSteps(beatStatusGiven("drunk"), "", machine.Act{Pick: "alarm"}))
	require.Zero(t, stsSaid(t, enc), "positive first: he has said nothing")

	land(t, enc, soGuard, StatusChange{ID: "drunk", Giver: "alice"})

	require.Equal(t, 1, stsSaid(t, enc), "his row on the moment spoke, once")
}

func TestAnEndedStatusLands(t *testing.T) {
	enc := stsHall(t, stsSteps(beatStatusEnded("drunk"), "rowdy"))
	land(t, enc, soGuard, StatusChange{ID: "drunk", Giver: "alice"})
	require.Equal(t, "calm", stateOf(enc, soGuard), "positive first: given, nothing waits on the giving")

	out := land(t, enc, soGuard, StatusChange{ID: "drunk", Ended: true})

	require.Equal(t, "rowdy", stateOf(enc, soGuard))
	require.Equal(t, []StatusChange{{ID: "drunk", Ended: true}}, out.Landed)
}

func TestADownCreatureIsNotSteppedAndNothingIsRefused(t *testing.T) {
	states := stsSteps(beatStatusGiven("drunk"), "loud")
	standing := stsHall(t, states)
	land(t, standing, soGuard, StatusChange{ID: "drunk", Giver: "alice"})
	require.Equal(t, "loud", stateOf(standing, soGuard), "positive first: standing, he steps")

	down := stsHall(t, states, soGuard)
	out, err := down.LandStatusChanges(&LandStatusChangesInput{Member: soGuard, Changes: []StatusChange{{ID: "drunk", Giver: "alice"}}})
	require.NoError(t, err, "nothing is refused")
	require.Equal(t, "calm", stateOf(down, soGuard), "he is not stepped")
	require.Empty(t, out.Landed)
	require.Equal(t, []StatusSkipped{{Change: StatusChange{ID: "drunk", Giver: "alice"}, Why: StatusSkipCannotStep}}, out.Skipped)
	var traced bool
	for _, beat := range landRecord(t, down, BeatBehaviorDecision) {
		if landing, ok := beat["landing"].(map[string]any); ok && landing["result"] == StatusSkipCannotStep {
			traced = true
		}
	}
	require.True(t, traced, "the record says why, to nobody")
}

func TestACreatureWithNoMachineLandsNothing(t *testing.T) {
	enc := stsHall(t, stsSteps(beatStatusGiven("drunk"), "loud"))
	out := land(t, enc, "alice", StatusChange{ID: "drunk", Giver: soGuard})
	require.Empty(t, out.Landed)
	require.Equal(t, []StatusSkipped{{Change: StatusChange{ID: "drunk", Giver: soGuard}, Why: StatusSkipNoMachine}}, out.Skipped)
	require.Equal(t, "calm", stateOf(enc, soGuard), "and the guard, who was not named, did not move")
}

func TestEndsLandBeforeGivesEachByIdAndOncePerStatus(t *testing.T) {
	states := map[string]machine.State{
		"calm": {Transitions: []machine.Transition{
			{On: beatStatusGiven("b-given"), To: "calm"}, {On: beatStatusEnded("z-ended"), To: "calm"}, {On: beatStatusGiven("a-given"), To: "calm"},
		}},
	}
	enc := stsHall(t, states)
	out := land(t, enc, soGuard,
		StatusChange{ID: "b-given"}, StatusChange{ID: "z-ended", Ended: true}, StatusChange{ID: "a-given"}, StatusChange{ID: "a-given"})
	require.Equal(t, []StatusChange{{ID: "z-ended", Ended: true}, {ID: "a-given"}, {ID: "b-given"}}, out.Landed,
		"the end first, then the gives by id, each once")
}

func TestABlankStatusChangeIsRefusedForItsReason(t *testing.T) {
	enc := stsHall(t, stsSteps(beatStatusGiven("drunk"), "loud"))
	_, err := enc.LandStatusChanges(&LandStatusChangesInput{Member: soGuard, Changes: []StatusChange{{ID: "drunk"}}})
	require.NoError(t, err, "positive first")
	_, err = enc.LandStatusChanges(&LandStatusChangesInput{Member: soGuard, Changes: []StatusChange{{ID: " "}}})
	require.ErrorIs(t, err, ErrInvalidData)
	require.ErrorContains(t, err, "names a status with no id")
	_, err = enc.LandStatusChanges(&LandStatusChangesInput{Member: "nobody", Changes: []StatusChange{{ID: "drunk"}}})
	require.ErrorIs(t, err, ErrNotMember)
	_, err = enc.LandStatusChanges(nil)
	require.ErrorIs(t, err, ErrNilInput)
}

// A moment about nobody (an end, a lapse: no giver) still answers: the row
// speaks, to the room, and names no one.
func TestARowAnswersAStatusThatNothingGave(t *testing.T) {
	enc := stsHall(t, stsSteps(beatStatusEnded("drunk"), "", machine.Act{Pick: "alarm"}))
	land(t, enc, soGuard, StatusChange{ID: "drunk", Ended: true})
	require.Equal(t, 1, stsSaid(t, enc), "his row on the end spoke once, with no giver")
}

// THE LOOP GUARD: one pass per verb. His `loud` gives the one who gave him
// `drunk` (alice) `rowdy` on entering; `rowdy` is due for the session to apply
// as always, and lands no moment in this verb (whoever holds it hears at his
// next step), with a record-only entry saying what was not landed. His own
// step on `status_given:rowdy` is not taken in this verb either.
func TestAStateThatGivesAStatusOnEnteringLandsNoSecondMoment(t *testing.T) {
	states := map[string]machine.State{
		"calm":  {Transitions: []machine.Transition{{On: beatStatusGiven("drunk"), To: "loud"}}},
		"loud":  {Transitions: []machine.Transition{{On: beatStatusGiven("rowdy"), To: "rowdy"}}},
		"rowdy": {},
	}
	enc := stsHallGiving(t, states, map[string][]Consequence{"loud": {{ApplyStatus: &StatusGrant{
		ID: "rowdy", Status: json.RawMessage(`{"name":"Rowdy (placeholder)"}`), To: WhoTheOneNamed}}}})
	require.False(t, enc.HasDueStatuses(), "positive first: nothing is due before the verb")

	out := land(t, enc, soGuard, StatusChange{ID: "drunk", Giver: "alice"})

	require.Equal(t, "loud", stateOf(enc, soGuard), "he entered loud and did not step again in this verb")
	require.Len(t, out.GivenDuring, 1)
	require.Equal(t, "rowdy", out.GivenDuring[0].Status.Grant.ID)
	require.True(t, enc.HasDueStatuses(), "the giving is still due, for the session to apply as always")
	var cut []map[string]any
	for _, beat := range landRecord(t, enc, BeatStatusLandingCut) {
		cut = append(cut, beat)
	}
	require.Len(t, cut, 1, "one record-only entry names what was not landed")
	require.Equal(t, "rowdy", cut[0]["status"])
	require.Equal(t, string(soGuard), cut[0]["member"])
	require.Equal(t, "alice", cut[0]["to"])
}
