// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// sighting_answered_test.go pins A CREATURE MAY ACT ON A SIGHTING, AS ON A BUMP
// OR A HAIL (rpg-project#989, slice rpg-project#1357): a `seen` step may
// `pick`; when someone not in a fight walks into the creature's sight, it acts
// from that row in that step, a fight that follows is reported by the step,
// and the step says a creature answered. Internal, because the landed beats,
// the world's high-water and the journal are the composition's own.
//
// THE FIXTURE is sighting_in_the_step_test.go's hall: a guard at the post who
// sees only as far as [saSight] says, alice walking toward him from outside
// his range.

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

const (
	saaLine = "Intruder!"
	saaFact = FactID("saa-alarm")
)

// saaStates is a guard who, seeing the one he has noted as barred, picks his
// `alarm` row and stays where he is.
func saaStates() map[string]machine.State {
	return map[string]machine.State{
		"calm": {Transitions: []machine.Transition{{
			On: beatSeen, When: saFact(MachineNotedAs(string(nvTopic)), "barred"), Do: []machine.Act{{Pick: "alarm"}},
		}}},
	}
}

// saaHall is the hall of sighting_in_the_step_test.go with the guard's `alarm`
// row: a line at a shout that teaches saaFact. turns says whether learning it
// turns his faction hostile to the party's (the guard is the faction's mind).
func saaHall(t *testing.T, turns bool, members ...MemberInput) (*Encounter, *SetupInput) {
	t.Helper()
	g := soGuardIn(t, nil)
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", saaStates())
	table := holds()
	table["alarm"] = []Answer{{Weight: 1, Say: saaLine, Loudness: string(LoudnessShout), Fact: string(saaFact)}}
	g.Behaviors.Instances[0].Instance.Table = table
	sight := &saSight{}
	in := postedSetup(sight, append([]MemberInput{g}, members...)...)
	in.Members[0].Position = sisStart
	if turns {
		in.Field.Factions = []FactionInput{{ID: postedGarrison, Mind: soGuard}}
		in.Field.Dispositions = []DispositionInput{{
			Between: [2]FactionID{postedGarrison, FactionParty}, Stance: StanceNeutral,
			Until: []UntilStep{{When: TriggerFact{Fact: saaFact}, Then: StanceHostile}},
		}}
	}
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	sight.guard = sisRange

	return enc, in
}

// saaSaid is how many times the guard said his alarm, as alice's story has it.
func saaSaid(t *testing.T, enc *Encounter) int {
	t.Helper()
	n := 0
	for _, b := range storyOf(t, enc) {
		if b["beat"] == BeatSpeech && b["speaker"] == string(soGuard) && b["words"] == saaLine {
			n++
		}
	}

	return n
}

// Test 1: a `seen` step that picks is accepted.
func TestASeenStepMayPick(t *testing.T) {
	enc, _ := saaHall(t, false)
	require.Equal(t, "calm", stateOf(enc, soGuard))
}

// Test 2: he acts in the step.
func TestAGuardActsOnASightingInTheStep(t *testing.T) {
	enc, _ := saaHall(t, false)
	tbHold(t, enc, "barred", "alice")
	water, ticks := enc.clock.ToData().HighWater, sisTicks(t, enc)

	out := sisStepTo(t, enc, sisNear)

	require.Equal(t, 1, saaSaid(t, enc), "he shouted his line, once")
	require.True(t, enc.world.knowsFact(soGuard, saaFact), "he knows what he shouted")
	require.True(t, enc.world.knowsFact("alice", saaFact), "and she heard it")
	require.Equal(t, water, enc.clock.ToData().HighWater, "no round of the world was raised")
	require.Equal(t, ticks, sisTicks(t, enc), "no tick beat was written")
	require.True(t, out.Answered, "the step says a creature answered the sighting")
	require.Empty(t, enc.landed, "nothing is left landed")
}

// Test 3: the fight that follows is reported.
func TestTheFightASightingsAnswerFormsIsReported(t *testing.T) {
	enc, _ := saaHall(t, true)
	tbHold(t, enc, "barred", "alice")

	out := sisStepTo(t, enc, sisNear)

	require.NotNil(t, out.Formed, "the step reports the fight his shout formed")
	require.Contains(t, out.Formed.Order, MemberID("alice"))
	require.Contains(t, out.Formed.Order, soGuard)
	require.NotEmpty(t, beatsTagged(t, enc, BeatFightStarted), "and it is on the record")
	require.True(t, out.Answered)
	require.NotEmpty(t, out.IntelDeltas, "with what the look saw of it")
}

// Test 4: a `seen` step with no `do` is as it was: the six tests of
// sighting_in_the_step_test.go pass unedited, and it answers nothing.
func TestASeenStepWithNoDoAnswersNothing(t *testing.T) {
	enc, _ := sisHall(t, nil, sisStart)

	out := sisStepTo(t, enc, sisNear)

	require.Equal(t, "greeted", stateOf(enc, soGuard), "he stepped, as the last slice holds")
	require.False(t, out.Answered, "a state change is not an answer")
}

// Test 5: `when` false: nothing.
func TestASightingHeHasNotNotedIsNotAnswered(t *testing.T) {
	enc, _ := saaHall(t, false)

	out := sisStepTo(t, enc, sisNear)

	require.Zero(t, saaSaid(t, enc), "he noted nothing about her: he said nothing")
	require.False(t, out.Answered)
	require.Equal(t, "calm", stateOf(enc, soGuard))
	require.False(t, enc.world.knowsFact(soGuard, saaFact))
}

// Test 6: the other beats still may not act, and the refusal names three.
func TestOnlyTheThreeReactionsMayPick(t *testing.T) {
	for _, on := range []string{"heard", "topic", "fact"} {
		r := wordsRecipe(t, machine.Transition{On: machine.Beat(on), Do: []machine.Act{{Pick: string(AnswerTime)}}})
		_, err := CheckBehaviors(&CheckBehaviorsInput{Behaviors: *fixtureBehavior(*r, holds())})
		require.Error(t, err, on)
		refused := StepRefusals(err)
		require.Len(t, refused, 1, on)
		require.Equal(t, "selection is only authorized on time, turn, seen, status_given:, status_ended:, barred or approached, not \""+on+"\"", refused[0].Message)
	}
}

// Test 7: not on his own clock, not acting: a creature who is down does not
// act on a sighting.
func TestADownGuardDoesNotActOnASighting(t *testing.T) {
	_, in := saaHall(t, false)
	in.Participation = &propagationStanding{down: []MemberID{soGuard}}
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	tbHold(t, enc, "barred", "alice")

	out := sisStepTo(t, enc, sisNear)

	require.Zero(t, saaSaid(t, enc), "a creature who is down says nothing")
	require.False(t, out.Answered)
}

// Test 7b: a guard the same refresh put in a fight does not act on the
// sighting, and his machine does not step: the beat is not kept.
func TestAGuardThatTheSightingPutInAFightDoesNotAct(t *testing.T) {
	states := map[string]machine.State{
		"calm":  {Transitions: []machine.Transition{{On: beatSeen, To: "alarm", Do: []machine.Act{{Pick: "alarm"}}}}},
		"alarm": {},
	}
	g := soGuardIn(t, nil)
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", states)
	table := holds()
	table["alarm"] = []Answer{{Weight: 1, Say: saaLine, Loudness: string(LoudnessShout), Fact: string(saaFact)}}
	g.Behaviors.Instances[0].Instance.Table = table
	sight := &saSight{}
	in := postedSetup(sight, g, saRaider("rex", 4))
	in.Field.Factions = append(in.Field.Factions, FactionInput{ID: saRaiders})
	in.Field.Dispositions = append(in.Field.Dispositions,
		DispositionInput{Between: [2]FactionID{postedGarrison, saRaiders}, Stance: StanceHostile})
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	sight.guard = 1_000_000

	require.Contains(t, saSees(t, enc, sight), MemberID("rex"), "he sees his enemy")
	fighting, err := enc.inFight(soGuard)
	require.NoError(t, err)
	require.True(t, fighting, "precondition: the same refresh put him in a fight")
	saWake(t, enc)

	require.Equal(t, "calm", stateOf(enc, soGuard), "his machine did not step")
	require.Zero(t, saaSaid(t, enc), "and nothing was said")
	require.False(t, enc.world.knowsFact(soGuard, saaFact))
}

// Test 9: the pass READS stanceFormed and never writes it. A bump's and a
// hail's reaction own that field (barred.go, ownhail.go); a pass
// that forms no fight, started while it holds one, leaves it as it was and
// reports no fight.
func TestAPassLeavesTheStanceFormedFightAlone(t *testing.T) {
	enc, _ := saaHall(t, false)
	held := &FormedBubble{}
	enc.stanceFormed = held

	report, err := enc.wakePassReport(false, false)
	require.NoError(t, err)

	require.Same(t, held, enc.stanceFormed, "the pass left the field as its owner set it")
	require.Nil(t, report.formed, "a fight the pass did not form is not the pass's to report")
}
