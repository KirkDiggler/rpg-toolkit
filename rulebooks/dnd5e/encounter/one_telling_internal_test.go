// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// one_telling_internal_test.go pins ONE TELLING WAKES ITS HEARER ONCE,
// HOWEVER MANY IT IS ABOUT (rpg-project#1408, slice rpg-project#1419): the
// named beat `topic:<id>` is raised once for one give landing on one holder,
// not once for each member the note is about; a line's telling names the
// speaker when the note is about them, otherwise the first it is about; a
// state's own give wakes it once on news and not at all without. The bare
// `topic` beat keeps one for each subject whose note changed
// ([TestTopicBeatOneBeatForEachOneWhoseNoteChanged]). Small halls, never the
// castle.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
)

const (
	otSeenOut = TopicID("seen-out")
	otWarned  = TopicID("warned")
)

// otRoutine is the gate in little: posted → warning on a failed claim,
// warning → seizing on the next. It names no claim line.
func otRoutine(t *testing.T) *machine.Recipe {
	t.Helper()
	failed := twAsGuard(twClaimTopic, "failed")
	on := twBeat(twClaimTopic)

	return recipe(t, "posted", map[string]machine.State{
		"posted":  {Transitions: []machine.Transition{{On: on, When: failed, To: "warning", Reason: "a first false claim"}}},
		"warning": {Transitions: []machine.Transition{{On: on, When: failed, To: "seizing", Reason: "a second false claim"}}},
		"seizing": {},
	})
}

// otClaim is a checked line whose failed row gives the shared claim topic as
// `failed` about the party in sight, to the one spoken to and, when heard,
// to the carriers who caught the words.
func otClaim(id string, heardBy RecognitionHearers) Option {
	o := twClaim(id)
	o.Grants = []RowGrant{{Row: 0, Failure: true, Consequence: Consequence{Recognize: &Recognition{
		Topic: twClaimTopic, As: "failed", Holder: RecognitionSpokenTo, About: RecognitionPartyInSight, HeardBy: heardBy,
	}}}}

	return o
}

// otNoteParty is a state's own give of `warned` about the party in sight.
func otNoteParty() Consequence {
	return Consequence{Recognize: &Recognition{
		Topic: otWarned, As: "x", Holder: RecognitionHolder(WhoItself), About: RecognitionPartyInSight,
	}}
}

// otNoteNamed is a state's own give of `seen-out` about the one named.
func otNoteNamed() Consequence {
	return Consequence{Recognize: &Recognition{
		Topic: otSeenOut, Holder: RecognitionHolder(WhoItself), About: RecognitionSubjects(WhoTheOneNamed),
	}}
}

// otGuard is the gate guard running the routine with outcomes.
func otGuard(t *testing.T, outcomes map[string][]Consequence, lines ...Option) MemberInput {
	t.Helper()
	g := soGuardIn(t, outcomes, lines...)
	g.Behaviors.Instances[0].Instance.Recipe = *otRoutine(t)

	return g
}

// otSays has actor make the claim to guard and miss.
func otSays(t *testing.T, enc *Encounter, actor, to MemberID, option string) {
	t.Helper()
	_, err := enc.Speak(context.Background(), &SpeakInput{
		Range: 10, Actor: actor, Target: to, OptionID: option, Roller: wakeRollsOne{},
		Skill: "persuasion", Beaten: false, DC: soCheckDC, Total: 4,
	})
	require.NoError(t, err)
}

// otHeldAbout is whether holder holds topic about subject.
func otHeldAbout(enc *Encounter, holder, subject MemberID, topic TopicID) bool {
	_, err := enc.intelLog.AboutOn(sightMember(holder), sightMember(subject), perceptionTopic(topic))

	return err == nil
}

// Test 1: the break. Two of the party in sight; ONE failed claim warns.
func TestOneTellingOneWakeAFailedClaimAboutTwoWakesTheGuardOnce(t *testing.T) {
	g := otGuard(t, map[string][]Consequence{"warning": {otNoteParty()}}, otClaim("expected", ""), otClaim("on-business", ""))
	enc := soHall(t, everyoneSeesTheWholeMap{}, g, tbBobIn())

	otSays(t, enc, "alice", soGuard, "expected")
	require.Equal(t, "warning", stateOf(enc, soGuard), "one telling about alice and bob is one wake: warned, not seized")

	otSays(t, enc, "alice", soGuard, "on-business")
	require.Equal(t, "seizing", stateOf(enc, soGuard), "the second failed claim seizes")
}

// Test 2: a carrier who caught the words is woken once too, with two of the
// party in sight of him.
func TestOneTellingOneWakeACarrierIsWokenOnceToo(t *testing.T) {
	a := otGuard(t, nil, otClaim("expected", RecognitionCarriersWhoWitnessed))
	b := soListener(t, tlB, 4, 2, otRoutine(t), nil)
	enc := soHall(t, everyoneSeesTheWholeMap{}, a, b, tbBobIn())

	otSays(t, enc, "alice", soGuard, "expected")

	require.Equal(t, "warning", stateOf(enc, soGuard), "the one spoken to, once")
	require.Equal(t, "warning", stateOf(enc, tlB), "the carrier, once, though he sees two of the party")
}

// Test 3: the one named is the speaker when the note is about them among
// others. bob speaks and sorts after alice, so the first resolved is not him.
func TestOneTellingOneWakeTheOneNamedIsTheSpeaker(t *testing.T) {
	g := otGuard(t, map[string][]Consequence{"warning": {otNoteNamed()}}, otClaim("expected", ""))
	enc := soHall(t, everyoneSeesTheWholeMap{}, g, tbBobIn())

	otSays(t, enc, "bob", soGuard, "expected")

	require.Equal(t, "warning", stateOf(enc, soGuard), "precondition")
	require.True(t, otHeldAbout(enc, soGuard, "bob", otSeenOut), "the state noted seen-out about the one named: the speaker")
	require.False(t, otHeldAbout(enc, soGuard, "alice", otSeenOut), "and not about the other, who sorts first")
}

// otNamedSubjects is who the `topic:told` beats waiting for the guard name.
func otNamedSubjects(enc *Encounter) []MemberID {
	var out []MemberID
	for _, b := range enc.landed {
		if b.Beat == twBeat(twTold) && b.Member == tlA {
			out = append(out, b.Subject)
		}
	}

	return out
}

// Test 4: a note not about the speaker names the first it is about: the first
// subject, in the order they are resolved (the speaker's party, in id order),
// for whom the wake would have been raised. A line's note is always about the
// speaker when the one spoken to sees them (and he must, to be spoken to), so
// the cases here call the give directly, where the speaker is not among the
// subjects: a telling (the first subject) and a state's own give (the first
// whose note is news).
func TestOneTellingOneWakeANoteNotAboutTheSpeakerNamesTheFirst(t *testing.T) {
	t.Run("a telling about alice and carol, said by bob, names alice", func(t *testing.T) {
		enc := twHall(t, twWaits(t, twBeat(twTold)))
		reach, err := enc.placedSightReach()
		require.NoError(t, err)

		require.NoError(t, enc.holdTopic(reach, tlA, []MemberID{"alice", "carol"}, twTold, ChannelJudgement,
			recognitionLine{option: "tell", speaker: "bob", spokenTo: tlA, at: 1}))

		require.Equal(t, []MemberID{"alice"}, otNamedSubjects(enc), "one wake, naming the first")
	})

	t.Run("a state's own give names the first whose note is news", func(t *testing.T) {
		enc := twHall(t, twWaits(t, twBeat(twTold)))
		otGives(t, enc, "alice")
		require.Equal(t, []MemberID{"alice"}, otNamedSubjects(enc), "precondition: alice's note is news, once")
		enc.landed = nil

		otGives(t, enc, "alice", tlBob)

		require.Equal(t, []MemberID{tlBob}, otNamedSubjects(enc), "alice's note is not news: the wake names bob")
	})
}

// Test 5: told the same thing again, about two, he is woken once again, and
// what he holds about each is unchanged.
func TestOneTellingOneWakeARepeatedTellingWakesOnceAgain(t *testing.T) {
	line := func(id string) Option {
		return Option{ID: id, Say: "Let him through.", Success: []Answer{{Weight: 1, Say: "Aye."}},
			Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
				Topic: twTold, As: "x", Holder: RecognitionSpokenTo, About: RecognitionPartyInSight,
			}}}}}
	}
	g := soListener(t, soGuard, postedPost.X, postedPost.Y, twWaits(t, twBeat(twTold)), nil)
	g.Options = []Option{line("first-word"), line("second-word")}
	enc := soHall(t, everyoneSeesTheWholeMap{}, g, tbBobIn())

	twSaysPlain(t, enc, soGuard, "first-word")
	require.Equal(t, "first", stateOf(enc, soGuard), "told once about two: woken once")
	held, ok := tlHeldOn(t, enc, soGuard, "bob", twTold)
	require.True(t, ok)
	first := held.Payload

	twSaysPlain(t, enc, soGuard, "second-word")

	require.Equal(t, "second", stateOf(enc, soGuard), "told again: woken once again, not twice")
	held, ok = tlHeldOn(t, enc, soGuard, "bob", twTold)
	require.True(t, ok)
	require.Equal(t, first, held.Payload, "what he holds about bob is the first payload")
}

// otNamedLanded is how many `topic:told` beats wait for the guard.
func otNamedLanded(enc *Encounter) int {
	n := 0
	for _, b := range enc.landed {
		if b.Beat == twBeat(twTold) && b.Member == tlA {
			n++
		}
	}

	return n
}

// otGives has the guard's own state give `told` about the members, as a
// state's give does: landed for the next raise.
func otGives(t *testing.T, enc *Encounter, subjects ...MemberID) {
	t.Helper()
	reach, err := enc.placedSightReach()
	require.NoError(t, err)
	require.NoError(t, enc.holdTopic(reach, tlA, subjects, twTold, ChannelJudgement,
		recognitionLine{state: "calm", spokenTo: tlA, holdersOnly: true, named: subjects[0]}))
}

// Test 6: a state's own give about two members, with news, lands one named
// beat; given again with none, none.
func TestOneTellingOneWakeAStatesOwnGiveAboutTwoWakesOnceOnNewsOnly(t *testing.T) {
	enc := twHall(t, twWaits(t, twBeat(twTold)))

	otGives(t, enc, "alice", tlBob)
	require.Equal(t, 1, otNamedLanded(enc), "news about two: one named beat, not two")

	otGives(t, enc, "alice", tlBob)
	require.Equal(t, 1, otNamedLanded(enc), "given again with no news: no more")
}

// Test 8: a give that lands its beats lands one named beat for two subjects,
// and it is still there after a save and a load.
func TestOneTellingOneWakeALandedWakeIsOneAndSurvivesASave(t *testing.T) {
	in := twHallSetup(t, twWaits(t, twBeat(twTold)))
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	otGives(t, enc, "alice", tlBob)
	require.Equal(t, 1, otNamedLanded(enc))

	raw, err := json.Marshal(enc.ToData())
	require.NoError(t, err)
	var data EncounterData
	require.NoError(t, json.Unmarshal(raw, &data))
	named := 0
	for _, b := range data.Landed {
		if b.Beat == string(twBeat(twTold)) {
			named++
		}
	}
	require.Equal(t, 1, named, "saved as one")

	loaded, err := LoadEncounter(&LoadEncounterInput{Data: data, Capabilities: in.Capabilities})
	require.NoError(t, err)
	require.Equal(t, 1, otNamedLanded(loaded), "and one after the load")
	require.NoError(t, loaded.spendWorldAction("alice"))
	require.Equal(t, "first", stateOf(loaded, tlA), "which woke him once")
}
