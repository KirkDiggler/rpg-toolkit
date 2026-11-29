// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// note_at_once_internal_test.go pins A NOTE A LINE GIVES IS NOTED AT ONCE
// (rpg-project#989, slice rpg-project#1345): when a character's line gives a
// creature a note, a machine of that creature that listens for `topic` steps
// inside that Speak, checked line or plain, with no round raised; a note any
// other way — a state's outcome — still waits for the next round. Internal,
// because the landed beats, the clock and the machine blob are the
// composition's own.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

const (
	naWarned = "warned"
	naBarred = "barred"
)

// naAs is the guard fact "the note held about the one named carries value".
func naAs(value string) *machine.Guard {
	return &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNotedAs(string(nvTopic)), Op: machine.OpEq, Value: value}}
}

// naPlain is a line with NO check whose success row gives the guard nvTopic
// about the speaker, as value.
func naPlain(id, value string) Option {
	return Option{
		ID: id, Say: "We'll come quietly.", Success: []Answer{{Weight: 1, Say: "Hm."}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: nvTopic, Holder: RecognitionSpokenTo, About: RecognitionSpeaker, As: value,
		}}}},
	}
}

// naHall is a guard who goes calm → first on a note `warned`, first → second
// on `warned` again, and first → third on `barred` (a transition given
// besides is tried first). Each of first and second
// gives a status to the one the beat names.
func naHall(t *testing.T, outcomes map[string][]Consequence, extra ...machine.Transition) *Encounter {
	t.Helper()
	g := soGuardIn(t, outcomes,
		naPlain("plain-warn", naWarned), naPlain("plain-bar", naBarred), nvLine("warn", nvTopic, naWarned))
	first := machine.State{Transitions: append(append([]machine.Transition{}, extra...),
		machine.Transition{On: beatTopic, When: naAs(naWarned), To: "second", Reason: "warned again"},
		machine.Transition{On: beatTopic, When: naAs(naBarred), To: "third", Reason: "barred"},
	)}
	g.Behaviors.Instances[0].Instance.Recipe = *recipe(t, "calm", map[string]machine.State{
		"calm":   {Transitions: []machine.Transition{{On: beatTopic, When: naAs(naWarned), To: "first", Reason: "warned"}}},
		"first":  first,
		"second": {},
		"third":  {},
		// only test 6's extra transition leads here
		"after-note": {},
	})

	return soHall(t, everyoneSeesTheWholeMap{}, g)
}

// naSayPlain has alice say a plain line to the guard.
func naSayPlain(t *testing.T, enc *Encounter, option string) {
	t.Helper()
	out, err := enc.Speak(context.Background(), &SpeakInput{
		Actor: "alice", Target: soGuard, OptionID: option, Roller: wakeRollsOne{}, Range: 10,
	})
	require.NoError(t, err)
	require.True(t, out.Beaten, "a plain line lands")
}

// naTopicBeatsLanded is how many `topic` beats wait for the guard.
func naTopicBeatsLanded(enc *Encounter) int {
	n := 0
	for _, b := range enc.landed {
		if b.Beat == beatTopic && b.Member == soGuard {
			n++
		}
	}

	return n
}

// Test 1: a line with no check: the holder steps inside the Speak.
func TestNoteAtOnceAPlainLineStepsTheHolderInsideTheSpeak(t *testing.T) {
	enc := naHall(t, nil)
	before := enc.clock.ToData().HighWater

	naSayPlain(t, enc, "plain-warn")

	require.Equal(t, "first", stateOf(enc, soGuard), "the note stepped him inside the Speak")
	require.Equal(t, before, enc.clock.ToData().HighWater, "no round was raised")
	require.Empty(t, beatsTagged(t, enc, BeatTick), "so no tick was written")
	require.Zero(t, naTopicBeatsLanded(enc), "and nothing is landed for him")
}

// Test 2: his state's outcome follows in that Speak.
func TestNoteAtOnceTheStatesOutcomeFollowsInTheSpeak(t *testing.T) {
	enc := naHall(t, map[string][]Consequence{"first": {ssGives(WhoTheOneNamed)}})
	require.False(t, enc.HasDueStatuses(), "precondition")

	naSayPlain(t, enc, "plain-warn")

	require.Equal(t, "first", stateOf(enc, soGuard))
	require.True(t, enc.HasDueStatuses(), "entering first gave a status")
	require.Equal(t, []MemberID{"alice"}, ssMembers(ssDue(t, enc)), "one giving, to the one the note is about")
}

// Test 3: a line with a check: once, not twice.
func TestNoteAtOnceACheckedLineStepsHimOnceNotTwice(t *testing.T) {
	enc := naHall(t, map[string][]Consequence{"first": {ssGives(WhoTheOneNamed)}, "second": {ssGives(WhoTheOneNamed)}})
	before := enc.clock.ToData().HighWater

	nvSay(t, enc, "warn")

	require.Greater(t, enc.clock.ToData().HighWater, before, "the checked line paid its round")
	require.Equal(t, "first", stateOf(enc, soGuard), "the round found no `topic` beat: he did not step again")
	require.Equal(t, []MemberID{"alice"}, ssMembers(ssDue(t, enc)), "one giving: he entered first once")
}

// Test 4: the same value again is no news.
func TestNoteAtOnceTheSameValueAgainIsNoNews(t *testing.T) {
	enc := naHall(t, nil)

	naSayPlain(t, enc, "plain-warn")
	require.Equal(t, "first", stateOf(enc, soGuard), "precondition: the first note stepped him")
	naSayPlain(t, enc, "plain-warn")

	require.Equal(t, "first", stateOf(enc, soGuard), "the same value again: not stepped (first steps on `warned` to second)")
}

// Test 5: a changed value is news, at once. This is the gate's going quietly.
func TestNoteAtOnceAChangedValueIsNewsAtOnce(t *testing.T) {
	enc := naHall(t, nil)

	naSayPlain(t, enc, "plain-warn")
	require.Equal(t, "first", stateOf(enc, soGuard))
	before := enc.clock.ToData().HighWater
	naSayPlain(t, enc, "plain-bar")

	require.Equal(t, "third", stateOf(enc, soGuard), "the replaced value stepped him inside that Speak")
	require.Equal(t, before, enc.clock.ToData().HighWater, "no round")
	require.Zero(t, naTopicBeatsLanded(enc))
}

// Test 6: a note a state gives still waits.
func TestNoteAtOnceANoteAStateGivesStillWaits(t *testing.T) {
	seen := &machine.Guard{Fact: &machine.FactLeaf{Name: MachineTopic(string(tbSeenOut)), Op: machine.OpEq, Value: true}}
	enc := naHall(t, soNotes("first", tbSeenOut),
		machine.Transition{On: beatTopic, When: seen, To: "after-note", Reason: "noted something about himself"})
	naSayPlain(t, enc, "plain-warn")

	require.Equal(t, "first", stateOf(enc, soGuard), "entering first gave a note: it does not step him again in the same call")
	require.Equal(t, 1, naTopicBeatsLanded(enc), "it waits, landed, for the next round")
	require.NoError(t, enc.spendWorldAction("alice"))
	require.Equal(t, "after-note", stateOf(enc, soGuard), "and steps him at the next round raised")
}
