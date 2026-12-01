// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// taught_line_internal_test.go is slice 8m (rpg-project#1381, step 8 of
// rpg-project#989): A LINE'S NOTE IS HEARD BY THOSE WHO CAUGHT ITS WORDS. A
// line that names no interaction gives the creature it is said to a note, and
// every OTHER member who caught the line's words, who is up and is not of the
// speaker's party, holds it too, as heard: no conversation to carry. Internal,
// because the intel store, the machine blob and the landed beats are the
// composition's own.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	tlA     = MemberID("tl-a")    // the guard the line is said to
	tlB     = MemberID("tl-b")    // another guard in the room, who catches the words
	tlD     = MemberID("tl-down") // a guard in the room who is down
	tlBob   = MemberID("bob")     // alice's party, in the room
	tlTopic = TopicID("told")
	// tlValued is the topic the line that gives a value gives: a topic has a
	// value everywhere it is given or nowhere, so it is not tlTopic.
	tlValued = TopicID("vouched")
)

// tlSaid is the line that names no interaction, whose success row gives
// `told` about the speaker, heard by whoever caught its words; loudness and
// value vary.
func tlSaid(id string, topic TopicID, loudness, as string) Option {
	return Option{
		ID: id, Say: "Let him through.", Loudness: loudness, Success: []Answer{{Weight: 1, Say: "Aye."}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: topic, As: as, Holder: RecognitionSpokenTo, About: RecognitionSpeaker,
			HeardBy: RecognitionCarriersWhoWitnessed,
		}}}},
	}
}

// tlLines are the lines the guard spoken to carries: said aloud, said aloud
// with a value, and whispered (the words reach nobody but the one beside).
func tlLines() []Option {
	return []Option{
		tlSaid("tell", tlTopic, "", ""), tlSaid("tell-as", tlValued, "", "friend"), tlSaid("tell-quiet", tlTopic, "whisper", ""),
	}
}

// tlRecipe is a guard who goes calm → startled when it comes to note `told`
// about the one the beat names.
func tlRecipe(t *testing.T) *machine.Recipe {
	t.Helper()

	return recipe(t, "calm", map[string]machine.State{
		"calm": {Transitions: []machine.Transition{
			{On: beatTopic, When: &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNoted(string(tlTopic)), Op: machine.OpEq, Value: true}},
				To: "startled", Reason: "heard it said"},
		}},
		"startled": {},
	})
}

// tlHall is the posted hall with guard A (carrying the lines) beside alice,
// guard B and a downed guard D in the room, and bob of alice's party; B asks
// the speaker "well?" only of one who has been noted `told`.
func tlHall(t *testing.T, down postedDown) *Encounter {
	t.Helper()
	a := soListener(t, tlA, 2, 1, tlRecipe(t), nil)
	a.Options = tlLines()
	b := soListener(t, tlB, 4, 2, tlRecipe(t), nil)
	b.Options = []Option{{ID: "well", Say: "Well?", Requires: []Trigger{TriggerRecognized{Topic: tlTopic}},
		Success: []Answer{{Weight: 1, Say: "Hm."}}}}
	d := soListener(t, tlD, 5, 2, tlRecipe(t), nil)
	in := postedSetup(everyoneSeesTheWholeMap{}, a, b, d,
		MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
	in.Participation = down
	enc, err := NewEncounter(in)
	require.NoError(t, err)

	return enc
}

// tlSay has alice say a line to guard A.
func tlSay(t *testing.T, enc *Encounter, option string) {
	t.Helper()
	_, err := enc.Speak(context.Background(), &SpeakInput{
		Actor: "alice", Target: tlA, OptionID: option, Roller: wakeRollsOne{}, Range: 10,
	})
	require.NoError(t, err)
}

// tlHeld is what holder holds about subject on tlTopic, and whether it holds it.
func tlHeld(t *testing.T, enc *Encounter, holder, subject MemberID) (perception.Holding, bool) {
	t.Helper()

	return tlHeldOn(t, enc, holder, subject, tlTopic)
}

// tlHeldOn is [tlHeld] on any topic.
func tlHeldOn(t *testing.T, enc *Encounter, holder, subject MemberID, topic TopicID) (perception.Holding, bool) {
	t.Helper()
	held, err := enc.intelLog.AboutOn(sightMember(holder), sightMember(subject), perception.Topic(topic))
	if err != nil {
		return perception.Holding{}, false
	}

	return held, true
}

// Test 2: heard in reach, not beyond.
func TestTaughtLine_HeardInReachNotBeyond(t *testing.T) {
	t.Run("said aloud, the one who caught the words holds it, as heard", func(t *testing.T) {
		enc := tlHall(t, postedDown{})
		tlSay(t, enc, "tell")
		held, ok := tlHeld(t, enc, tlA, "alice")
		require.True(t, ok, "the one it was said to")
		require.Equal(t, perception.Channel(ChannelJudgement), held.Channel)
		held, ok = tlHeld(t, enc, tlB, "alice")
		require.True(t, ok, "B caught the words, with no conversation to carry")
		require.Equal(t, perception.Channel(ChannelHeard), held.Channel)
	})

	t.Run("whispered, one the words did not reach holds nothing", func(t *testing.T) {
		enc := tlHall(t, postedDown{})
		tlSay(t, enc, "tell-quiet")
		_, ok := tlHeld(t, enc, tlA, "alice")
		require.True(t, ok, "precondition: the one it was whispered to")
		_, ok = tlHeld(t, enc, tlB, "alice")
		require.False(t, ok, "B saw it said and caught none of it: nothing is known that was not told")
	})
}

// Test 3: the value travels.
func TestTaughtLine_TheValueTravels(t *testing.T) {
	enc := tlHall(t, postedDown{})
	tlSay(t, enc, "tell-as")
	held, ok := tlHeldOn(t, enc, tlB, "alice", tlValued)
	require.True(t, ok)
	require.Equal(t, "friend", noteValueOf(held.Payload), "B holds the value the line gave")
	require.True(t, enc.hasNotedAs(tlB, "alice", tlValued, "friend"))
}

// Test 4: not the party.
func TestTaughtLine_TheSpeakersPartyNotesNothingAboutItself(t *testing.T) {
	enc := tlHall(t, postedDown{})
	tlSay(t, enc, "tell")
	_, ok := tlHeld(t, enc, tlBob, "alice")
	require.False(t, ok, "bob caught the words and is of alice's party: a party never notes about itself this way")
	_, ok = tlHeld(t, enc, tlB, "alice")
	require.True(t, ok, "control: a guard in the same room does")
}

// Test 5: not the fallen.
func TestTaughtLine_TheFallenNoteNothing(t *testing.T) {
	t.Run("a creature down in the room holds nothing", func(t *testing.T) {
		enc := tlHall(t, postedDown{tlD: true})
		tlSay(t, enc, "tell")
		_, ok := tlHeld(t, enc, tlD, "alice")
		require.False(t, ok)
		_, ok = tlHeld(t, enc, tlB, "alice")
		require.True(t, ok, "control: the one standing does")
	})

	t.Run("a hearer the words named but who is down by the time the note is given holds nothing", func(t *testing.T) {
		enc := tlHall(t, postedDown{tlD: true})
		line := recognitionLine{
			option: "tell", speaker: "alice", spokenTo: tlA, at: uint64(enc.clock.ToData().HighWater),
			witnesses: []MemberID{"alice", tlA, tlB, tlD}, hearers: []MemberID{"alice", tlA, tlB, tlD},
		}
		require.NoError(t, enc.grantRecognition(*tlSaid("tell", tlTopic, "", "").Grants[0].Consequence.Recognize, line))
		_, ok := tlHeld(t, enc, tlD, "alice")
		require.False(t, ok, "the fallen note nothing, whoever named them")
		_, ok = tlHeld(t, enc, tlB, "alice")
		require.True(t, ok, "control")
	})
}

// Test 6: taught is known.
func TestTaughtLine_WhatWasHeardIsKnownToTheHearersLines(t *testing.T) {
	enc := tlHall(t, postedDown{})
	offered := func() bool {
		lines, err := enc.OptionsFor("alice", tlB)
		require.NoError(t, err)
		for _, o := range lines {
			if o.ID == "well" {
				return true
			}
		}

		return false
	}
	require.False(t, offered(), "B offers the line only once it has noted `told` about her")
	tlSay(t, enc, "tell")
	require.True(t, offered(), "B heard the words: the line is offered")
}

// Test 7: a hearer's machine may react.
func TestTaughtLine_AHearersMachineStepsOnWhatItHeard(t *testing.T) {
	enc := tlHall(t, postedDown{})
	require.Equal(t, "calm", stateOf(enc, tlB), "precondition")
	tlSay(t, enc, "tell")
	require.Equal(t, "startled", stateOf(enc, tlB), "B's routine on `topic` stepped inside the Speak, on what it heard")
	require.Equal(t, "startled", stateOf(enc, tlA), "control: the one it was said to does too")
}

// Test 8: a line that names an interaction is as before.
func TestTaughtLine_AConversationsLineStillNeedsTheCarrier(t *testing.T) {
	// gate-2 carries the front gate's claim; a bystander guard carries nothing
	// of it. The vouch names the interaction, so the bystander, though it
	// catches the words in the room, is not a carrier and holds nothing.
	bystander := MemberID("bystander")
	enc := strangerHall(t, gateGuard(t, "gate-2", spatial.Position{X: 2, Y: 0}),
		MemberInput{ID: bystander, Kind: KindMonster, Faction: postedGarrison, Position: spatial.Position{X: 4, Y: 1}})
	placeAt(t, enc, "bob", spatial.Position{X: 3, Y: 1})
	_, err := say(t, enc, "alice", postedGuard, "vouch", true)
	require.NoError(t, err)
	_, err = enc.intelLog.AboutOn(sightMember("gate-2"), sightMember("bob"), perception.Topic(admittedTopic))
	require.NoError(t, err, "control: the carrier who caught the words holds it")
	_, err = enc.intelLog.AboutOn(sightMember(bystander), sightMember("bob"), perception.Topic(admittedTopic))
	require.Error(t, err, "a creature that does not carry the interaction holds nothing, though it was in reach")
}
