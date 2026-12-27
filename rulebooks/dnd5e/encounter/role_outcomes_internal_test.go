// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// role_outcomes_internal_test.go pins A CREATURE'S SECOND ROUTINE GIVES ON
// ENTERING ITS STATES (rpg-project#989, slice rpg-project#1382): a guard who
// runs two routines has the body's [MemberInput.Outcomes] and, for each other
// routine he runs, [MemberInput.RoleOutcomes] by that routine's id and then by
// its state. Internal, because the intel store, the saved form and the due
// list are the composition's own.

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	roBody    = "patrol"
	roSecond  = "watchful"
	roDoubted = TopicID("doubted")
)

// roHolding is a body that never hears: it holds on `time`.
func roHolding(t *testing.T) *machine.Recipe {
	t.Helper()

	return recipe(t, "watch", map[string]machine.State{"watch": {Transitions: []machine.Transition{pickTime}}})
}

// roListens is a second routine: idle until a claim fails, then `to`, and back
// to idle on a claim that held. `idle` is entered by a transition, so it may
// give; only roLeaves has a state nothing enters.
func roListens(t *testing.T, to string) *machine.Recipe {
	t.Helper()
	r := recipe(t, "idle", map[string]machine.State{
		"idle": {Transitions: []machine.Transition{{On: beatHeard, When: soClaimIs(ClaimFailed), To: to, Reason: "lied to"}}},
		to: {Transitions: []machine.Transition{
			{On: beatHeard, When: soClaimIs(ClaimHeld), To: "idle", Reason: "convinced"},
		}},
	})
	r.Ref.ID = roSecond

	return r
}

// roLeaves is a second routine whose `idle` nothing enters.
func roLeaves(t *testing.T) *machine.Recipe {
	t.Helper()
	r := recipe(t, "idle", map[string]machine.State{
		"idle":       {Transitions: []machine.Transition{{On: beatHeard, When: soClaimIs(ClaimFailed), To: "suspicious"}}},
		"suspicious": {},
	})
	r.Ref.ID = roSecond

	return r
}

// roRoles is outcomes for the second routine.
func roRoles(state string, cs ...Consequence) map[string]map[string][]Consequence {
	return map[string]map[string][]Consequence{roSecond: {state: cs}}
}

// roGuardIn is the guard the party speaks to, running body then second.
func roGuardIn(t *testing.T, body, second *machine.Recipe, outcomes map[string][]Consequence, roles map[string]map[string][]Consequence) MemberInput {
	t.Helper()
	g := soGuardIn(t, nil)
	g.Behaviors = &BehaviorInput{BodyInstance: roBody, Instances: []BoundBehavior{
		{Instance: behavior.InstanceSpec{ID: roBody, Recipe: *body, Table: holds()}},
		{Instance: behavior.InstanceSpec{ID: roSecond, Recipe: *second, Table: holds()}},
	}}
	g.Outcomes = outcomes
	g.RoleOutcomes = roles

	return g
}

func roHall(t *testing.T, g MemberInput, more ...MemberInput) *Encounter {
	t.Helper()

	return soHall(t, everyoneSeesTheWholeMap{}, append([]MemberInput{g}, more...)...)
}

// roStateOf is the state of one of the guard's routines.
func roStateOf(t *testing.T, enc *Encounter, role string) string {
	t.Helper()
	state, err := enc.members[soGuard].behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: role})
	require.NoError(t, err)

	return state.State
}

// Test 1 (engine half): the engine takes a second routine's outcomes.
func TestACreatureMayGiveOnASecondRoutine(t *testing.T) {
	enc := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roRoles("suspicious", soNote(roDoubted))))
	require.Equal(t, "watch", roStateOf(t, enc, roBody))
	require.Equal(t, "idle", roStateOf(t, enc, roSecond))
}

// Test 2: the second routine steps on the line and notes; the body did not
// step, and its post and blocking are as they were.
func TestASecondRoutineGivesANoteOnEntering(t *testing.T) {
	enc := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roRoles("suspicious", soNote(roDoubted))))
	require.False(t, enc.recognizes(soGuard, "alice", roDoubted), "precondition: nothing noted yet")
	before := enc.members[soGuard].BlockingStates

	soClaim(t, enc, false)

	require.Equal(t, "suspicious", roStateOf(t, enc, roSecond))
	require.Equal(t, "watch", roStateOf(t, enc, roBody), "the body did not step")
	require.True(t, enc.recognizes(soGuard, "alice", roDoubted), "entering suspicious, the second routine noted her")
	require.Equal(t, before, enc.members[soGuard].BlockingStates)
	require.Empty(t, enc.members[soGuard].Posts, "his posts are as they were")
	held, err := enc.intelLog.AboutOn(sightMember(soGuard), sightMember("alice"), perceptionTopic(roDoubted))
	require.NoError(t, err)
	var why recognitionTestimony
	require.NoError(t, json.Unmarshal(held.Payload, &why))
	require.Equal(t, recognitionTestimony{State: "suspicious"}, why)
	roles := 0
	for _, beat := range recordOf(t, enc) {
		if beat["beat"] == BeatRoleState {
			roles++
		}
	}
	require.Equal(t, 1, roles, "the second routine's step is its role-state beat")
}

// Test 3: its state's apply_status lands on the party in sight.
func TestASecondRoutineGivesAStatusOnEntering(t *testing.T) {
	enc := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil,
		roRoles("suspicious", ssGives(string(RecognitionPartyInSight)))))

	soClaim(t, enc, false)

	require.Equal(t, []DueStatus{{
		By: soGuard, State: "suspicious", Status: GrantedStatus{
			Member: "alice", Grant: ssGrant(string(RecognitionPartyInSight)), From: StatusOrigin{Kind: StatusOriginMember, ID: string(soGuard)},
		},
	}}, enc.TakeDueStatuses())
}

// Test 4: one beat steps both; each state's outcomes are done once.
func TestOneBeatGivesOnTheBodyAndTheSecondRoutine(t *testing.T) {
	enc := roHall(t, roGuardIn(t, soRecipe(t), roListens(t, "suspicious"),
		soNotes("wary", soLied), roRoles("suspicious", soNote(roDoubted))))

	soClaim(t, enc, false)

	require.Equal(t, "wary", roStateOf(t, enc, roBody))
	require.Equal(t, "suspicious", roStateOf(t, enc, roSecond))
	require.Equal(t, 1, soHoldings(t, enc, soGuard, soLied), "the body's, once")
	require.Equal(t, 1, soHoldings(t, enc, soGuard, roDoubted), "the second routine's, once")
	require.Len(t, soToldNotes(t, enc, soGuard), 2, "each told once")
}

// Test 5: two states called `posted`; each entering does its own.
func TestTwoStatesOfOneNameAreKeptApart(t *testing.T) {
	body := recipe(t, "calm", map[string]machine.State{
		"calm":   {Transitions: []machine.Transition{{On: beatHeard, When: soClaimIs(ClaimFailed), To: "posted"}}},
		"posted": {Transitions: []machine.Transition{{On: beatHeard, When: soClaimIs(ClaimHeld), To: "calm"}}},
	})

	t.Run("both enter on one beat", func(t *testing.T) {
		enc := roHall(t, roGuardIn(t, body, roListens(t, "posted"), soNotes("posted", soLied), roRoles("posted", soNote(roDoubted))))

		soClaim(t, enc, false)

		require.Equal(t, 1, soHoldings(t, enc, soGuard, soLied), "the body entered posted and did its own")
		require.Equal(t, 1, soHoldings(t, enc, soGuard, roDoubted), "the second routine entered posted and did its own")
	})

	t.Run("only the second routine has outcomes for it", func(t *testing.T) {
		enc := roHall(t, roGuardIn(t, body, roListens(t, "posted"), nil, roRoles("posted", soNote(roDoubted))))

		soClaim(t, enc, false)

		require.Equal(t, 1, soHoldings(t, enc, soGuard, roDoubted))
		require.Zero(t, soHoldings(t, enc, soGuard, soLied))
	})

	t.Run("only the body has outcomes for it", func(t *testing.T) {
		enc := roHall(t, roGuardIn(t, body, roListens(t, "posted"), soNotes("posted", soLied), nil))

		soClaim(t, enc, false)

		require.Equal(t, 1, soHoldings(t, enc, soGuard, soLied))
		require.Zero(t, soHoldings(t, enc, soGuard, roDoubted), "the second routine's `posted` is not the body's")
	})
}

// Test 6: every refusal names the routine and says its sentence whole.
func TestASecondRoutinesOutcomesAreRefused(t *testing.T) {
	for _, tc := range []struct {
		name     string
		second   *machine.Recipe
		roles    map[string]map[string][]Consequence
		sentence string
	}{
		{"a state the routine lacks", roListens(t, "suspicious"), roRoles("asleep", soNote(roDoubted)),
			`routine "watchful": state outcome "asleep" is not a state of its recipe`},
		{"a state nothing enters", roLeaves(t), roRoles("idle", soNote(roDoubted)),
			`routine "watchful": state outcome "idle" is entered by no transition of its recipe, so its outcomes could never run`},
		{"a state with no consequence", roListens(t, "suspicious"), roRoles("suspicious"),
			`routine "watchful": state outcome "suspicious" names no consequence`},
		{"a routine the creature does not run", roListens(t, "suspicious"),
			map[string]map[string][]Consequence{"ghost": {"suspicious": {soNote(roDoubted)}}},
			`routine "ghost": the creature does not run it`},
		{"the body", roListens(t, "suspicious"),
			map[string]map[string][]Consequence{roBody: {"watch": {soNote(roDoubted)}}},
			`routine "patrol": it moves the creature, so its outcomes are Outcomes, not RoleOutcomes`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := roGuardIn(t, roHolding(t), tc.second, nil, tc.roles)
			_, err := NewEncounter(postedSetup(everyoneSeesTheWholeMap{}, g))
			require.ErrorIs(t, err, ErrBadMember, "install refuses it")
			require.Contains(t, err.Error(), tc.sentence)

			_, err = CheckBehaviors(&CheckBehaviorsInput{Behaviors: *g.Behaviors, RoleOutcomes: tc.roles})
			require.ErrorIs(t, err, ErrBadMember, "the producer's check refuses it")
			require.Contains(t, err.Error(), tc.sentence)
		})
	}

	t.Run("a refused load", func(t *testing.T) {
		enc := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roRoles("suspicious", soNote(roDoubted))))
		data := enc.ToData()
		for i := range data.Members {
			if data.Members[i].ID == soGuard {
				data.Members[i].RoleOutcomes = roRoles("asleep", soNote(roDoubted))
			}
		}
		_, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: postedSetup(everyoneSeesTheWholeMap{}).Capabilities})
		require.ErrorIs(t, err, ErrInvalidData)
		require.Contains(t, err.Error(), `routine "watchful": state outcome "asleep" is not a state of its recipe`)
	})
}

// Test 7: saved, read back equal, and still gives after the reload.
func TestASecondRoutinesOutcomesSurviveSaveAndLoad(t *testing.T) {
	roles := roRoles("suspicious", soNote(roDoubted))
	enc := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roles))

	data := enc.ToData()
	var saved *MemberData
	for i := range data.Members {
		if data.Members[i].ID == soGuard {
			saved = &data.Members[i]
		}
	}
	require.NotNil(t, saved)
	require.Equal(t, roles, saved.RoleOutcomes, "saved with the member")

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var back EncounterData
	require.NoError(t, json.Unmarshal(raw, &back))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: back, Capabilities: postedSetup(everyoneSeesTheWholeMap{}).Capabilities})
	require.NoError(t, err)
	again := loaded.ToData()
	require.Equal(t, data.Members, again.Members, "read back equal")
	soClaimOn := func(e *Encounter) {
		_, err := e.Speak(context.Background(), &SpeakInput{
			Range: 10, Actor: "alice", Target: soGuard, OptionID: soLine, Roller: wakeRollsOne{},
			Skill: "persuasion", Beaten: false, DC: soCheckDC, Total: 4,
		})
		require.NoError(t, err)
	}
	soClaimOn(loaded)
	require.True(t, loaded.recognizes(soGuard, "alice", roDoubted), "the loaded guard's second routine still gives")

	t.Run("a blob without the field loads as before", func(t *testing.T) {
		var blob map[string]any
		require.NoError(t, json.Unmarshal(raw, &blob))
		for _, m := range blob["members"].([]any) {
			delete(m.(map[string]any), "role_outcomes")
		}
		without, err := json.Marshal(blob)
		require.NoError(t, err)
		var d EncounterData
		require.NoError(t, json.Unmarshal(without, &d))
		old, err := LoadEncounter(&LoadEncounterInput{Data: d, Capabilities: postedSetup(everyoneSeesTheWholeMap{}).Capabilities})
		require.NoError(t, err)
		soClaimOn(old)
		require.Equal(t, "suspicious", func() string {
			s, _ := old.members[soGuard].behaviors.composer.StateOf(&behavior.InstanceStateInput{ID: roSecond})
			return s.State
		}())
		require.False(t, old.recognizes(soGuard, "alice", roDoubted), "it gives nothing it was not given")
	})

	t.Run("a creature with none writes no new key", func(t *testing.T) {
		plain := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, nil))
		out, err := json.Marshal(plain.ToData())
		require.NoError(t, err)
		require.False(t, strings.Contains(string(out), "role_outcomes"), "no key when empty")
	})
}

// Test 8: a member who arrives later carries it too.
func TestAReserveMemberCarriesASecondRoutinesOutcomes(t *testing.T) {
	roles := roRoles("suspicious", soNote(roDoubted))
	waiting := roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roles)
	waiting.ID = soBlind
	waiting.Arrives = TriggerRound{Round: 99}
	enc := roHall(t, roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roles), waiting)

	data := enc.ToData()
	require.Len(t, data.Reserve, 1)
	require.Equal(t, roles, data.Reserve[0].RoleOutcomes, "saved with the member still waiting")

	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var back EncounterData
	require.NoError(t, json.Unmarshal(raw, &back))
	loaded, err := LoadEncounter(&LoadEncounterInput{Data: back, Capabilities: postedSetup(everyoneSeesTheWholeMap{}).Capabilities})
	require.NoError(t, err)
	require.Equal(t, roles, loaded.ToData().Reserve[0].RoleOutcomes, "a waiting member keeps it through a load")

	t.Run("a joiner", func(t *testing.T) {
		host := roHall(t, soGuardIn(t, nil))
		g := roGuardIn(t, roHolding(t), roListens(t, "suspicious"), nil, roles)
		_, err := host.Join(&JoinInput{
			Member: "joiner", Kind: KindMonster, Cell: spatial.Position{X: 4, Y: 2}, Faction: postedGarrison,
			Options: g.Options, Behaviors: g.Behaviors, RoleOutcomes: roles,
		})
		require.NoError(t, err)
		require.Equal(t, roles, host.members["joiner"].RoleOutcomes)
	})
}
