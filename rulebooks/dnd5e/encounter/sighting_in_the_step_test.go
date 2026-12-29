// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// sighting_in_the_step_test.go pins A SIGHTING IS NOTICED IN THE STEP THAT MADE
// IT (rpg-project#989, slice rpg-project#1356): when a member who is not in a
// fight walks into a creature's sight, that creature's machine steps in that
// Step, with no round raised, and what its state does on being entered (a
// status coming due) follows in the same Step. Internal, because the landed
// beats, the clock and the machine blob are the composition's own.
//
// THE FIXTURE is seen_anyone_internal_test.go's hall: a guard at the post who
// sees only as far as [saSight] says, alice walking toward him. Range stands in
// for the wall of the issue's picture: a cell beyond his range is a cell he
// cannot see.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const sisRange = 3

// sisGreets is a guard who goes calm → greeted the moment anybody comes into
// his sight.
func sisGreets() map[string]machine.State {
	return map[string]machine.State{
		"calm":    {Transitions: []machine.Transition{{On: beatSeen, To: "greeted", Reason: "saw someone"}}},
		"greeted": {},
	}
}

// sisHall is [saHall] with the guard's outcomes, the guard seeing nobody yet,
// alice at the cell given (outside his range), and the members given.
func sisHall(t *testing.T, outcomes map[string][]Consequence, alice spatial.Position, members ...MemberInput) (*Encounter, *saSight) {
	t.Helper()
	g := soGuardIn(t, outcomes)
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", sisGreets())
	sight := &saSight{}
	in := postedSetup(sight, append([]MemberInput{g}, members...)...)
	in.Members[0].Position = alice // wakeSetup puts alice first
	in.Field.Factions = append(in.Field.Factions, FactionInput{ID: saRaiders})
	in.Field.Dispositions = append(in.Field.Dispositions,
		DispositionInput{Between: [2]FactionID{FactionParty, saRaiders}, Stance: StanceHostile})
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	sight.guard = sisRange

	return enc, sight
}

// sisStart and sisNear are alice's two cells: the one outside the guard's
// range and the one a step in from it.
var (
	sisStart = spatial.Position{X: 6, Y: 1}
	sisNear  = spatial.Position{X: 5, Y: 1}
	sisAway  = spatial.Position{X: 7, Y: 1}
)

// sisTicks is how many tick beats the record holds.
func sisTicks(t *testing.T, enc *Encounter) int {
	t.Helper()

	return len(beatsNamed(t, enc, BeatTick))
}

// sisStepTo is alice's step to a cell, with nothing in the way.
func sisStepTo(t *testing.T, enc *Encounter, to spatial.Position) *StepOutput {
	t.Helper()
	out, err := enc.Step(&StepInput{Member: "alice", To: to})
	require.NoError(t, err)
	require.Nil(t, out.Stopped, "precondition: nothing is in the way")

	return out
}

// Test 1: seen, and stepped in that step.
func TestASightingIsNoticedInTheStepThatMadeIt(t *testing.T) {
	enc, _ := sisHall(t, nil, sisStart)
	require.Equal(t, "calm", stateOf(enc, soGuard), "precondition: he has seen nobody")
	water, ticks := enc.clock.ToData().HighWater, sisTicks(t, enc)

	sisStepTo(t, enc, sisNear)

	require.Equal(t, "greeted", stateOf(enc, soGuard), "he saw her come in, and stepped in that step")
	require.Equal(t, water, enc.clock.ToData().HighWater, "no round of the world was raised")
	require.Equal(t, ticks, sisTicks(t, enc), "no tick beat was written")
	require.Empty(t, enc.landed, "nothing is left landed")
}

// Test 2: the state's outcome follows in the same step.
func TestASightingsStateOutcomeFollowsInTheStep(t *testing.T) {
	enc, _ := sisHall(t, map[string][]Consequence{"greeted": {ssGives(WhoTheOneNamed)}}, sisStart)
	require.False(t, enc.HasDueStatuses(), "precondition: nothing is due")

	sisStepTo(t, enc, sisNear)

	require.True(t, enc.HasDueStatuses(), "entering greeted gave a status, in that step")
	require.Equal(t, []DueStatus{{
		By: soGuard, State: "greeted", Status: GrantedStatus{Member: "alice", Grant: ssGrant(WhoTheOneNamed), From: StatusOrigin{Kind: StatusOriginMember, ID: string(soGuard)}},
	}}, enc.TakeDueStatuses(), "and it names the one who walked in")
}

// Test 3: a step that also completes a round enters the state once, not twice.
func TestASightingInARoundRaisingStepIsNoticedOnce(t *testing.T) {
	enc, _ := sisHall(t, map[string][]Consequence{"greeted": {ssGives(WhoTheOneNamed)}}, sisStart)
	perRound, err := enc.worldPacePerRound("alice")
	require.NoError(t, err)
	require.Greater(t, perRound, 1, "precondition: a round costs more than one cell")
	enc.members["alice"].PaceCells = perRound - 1
	water, ticks := enc.clock.ToData().HighWater, sisTicks(t, enc)

	sisStepTo(t, enc, sisNear)

	require.Equal(t, water+1, enc.clock.ToData().HighWater, "precondition: this step paid the round")
	require.Equal(t, ticks+1, sisTicks(t, enc), "one tick beat")
	require.Equal(t, "greeted", stateOf(enc, soGuard))
	require.Len(t, enc.TakeDueStatuses(), 1, "he entered the state once")
	require.Empty(t, enc.landed)
}

// Test 4: a step that brings nobody into anyone's sight changes nothing.
func TestAStepOutOfSightChangesNothing(t *testing.T) {
	enc, _ := sisHall(t, map[string][]Consequence{"greeted": {ssGives(WhoTheOneNamed)}}, sisStart)
	story := len(storyOf(t, enc))

	sisStepTo(t, enc, sisAway)

	require.Equal(t, "calm", stateOf(enc, soGuard))
	require.Empty(t, enc.landed, "nothing landed")
	require.False(t, enc.HasDueStatuses())
	require.Equal(t, story+1, len(storyOf(t, enc)), "the step's own movement beat and nothing else")
}

// Test 5: in a fight, as before: the beat is landed and waits for a round.
func TestASightingByAFighterWaitsForARound(t *testing.T) {
	raider := MemberInput{ID: "rex", Kind: KindMonster, Faction: saRaiders, Position: spatial.Position{X: 9, Y: 4}}
	enc, _ := sisHall(t, nil, sisStart, raider)
	_, _, err := enc.refreshSight(enc.rosterIDs())
	require.NoError(t, err)
	fighting, err := enc.inFight("alice")
	require.NoError(t, err)
	require.True(t, fighting, "precondition: alice is in a fight with rex")
	guarding, err := enc.inFight(soGuard)
	require.NoError(t, err)
	require.False(t, guarding, "precondition: the guard is outside it")

	sisStepTo(t, enc, sisNear)

	require.Equal(t, "calm", stateOf(enc, soGuard), "a fight's step is not the world's: he has not stepped")
	var seen int
	for _, b := range enc.landed {
		if b.Beat == beatSeen && b.Member == soGuard && b.Subject == "alice" {
			seen++
		}
	}
	require.Equal(t, 1, seen, "the beat is landed and waits for a round")
}

// Test 6: a step inside a world pass is the pass's to match, once. A patrol
// walking on its own time reaches Step with the world already thinking; the
// step's own pass is a no-op then, and the outer pass matches what landed.
// The test stands the world thinking by hand, which is exactly what the
// re-entrant guard in wakePass reads.
func TestASightingInsideAPassIsMatchedByThePassOnce(t *testing.T) {
	enc, _ := sisHall(t, map[string][]Consequence{"greeted": {ssGives(WhoTheOneNamed)}}, sisStart)
	enc.worldThinking = true
	sisStepTo(t, enc, sisNear)
	require.Equal(t, "calm", stateOf(enc, soGuard), "inside a pass the step matches nothing itself")
	require.NotEmpty(t, enc.landed, "the sighting waits for the outer pass")

	enc.worldThinking = false
	require.NoError(t, enc.wakePass(false, false), "the outer pass")
	require.Equal(t, "greeted", stateOf(enc, soGuard))
	require.Len(t, enc.TakeDueStatuses(), 1, "matched once")
	require.Empty(t, enc.landed)
}
