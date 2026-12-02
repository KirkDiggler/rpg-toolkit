// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// topic_wake_internal_test.go pins A TELLING WAKES ITS HEARER, AND THE WAKE
// SAYS WHAT WAS TOLD (rpg-project#1408, slice rpg-project#1413): a transition
// can wait for ONE topic (`on: topic:<id>`); a line's row that tells a note
// wakes the one spoken to and the carriers who caught the words every time it
// is told, even a note already held, while what each holds stays the first
// payload; a state's own give and the bare `topic` beat keep today's rule
// (news only). Internal, because the landed beats, the intel store and the
// machine blob are the composition's own. Small fixtures, never the castle.

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	twTold  = TopicID("told")
	twOther = TopicID("other")
	// The gate's shared claim topic, its two values, the standing it gives and
	// the topic the threat gives.
	twClaimTopic = TopicID("claim")
	twMenace     = TopicID("menace")
)

// twBeat is the beat that waits for one topic, spelled as an author writes it.
func twBeat(topic TopicID) machine.Beat { return machine.Beat("topic:" + string(topic)) }

// twAsGuard is the guard fact "the note held about the one the beat names
// carries value".
func twAsGuard(topic TopicID, value string) *machine.Guard {
	return &machine.Guard{Fact: &machine.FactLeaf{Name: MachineNotedAs(string(topic)), Op: machine.OpEq, Value: value}}
}

// twTells is a plain line whose success row gives topic about the speaker, as
// value, to the one spoken to and to the carriers who caught the words.
func twTells(id string, topic TopicID, as, loudness string) Option {
	return Option{
		ID: id, Say: "Let him through.", Loudness: loudness, Success: []Answer{{Weight: 1, Say: "Aye."}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: topic, As: as, Holder: RecognitionSpokenTo, About: RecognitionSpeaker,
			HeardBy: RecognitionCarriersWhoWitnessed,
		}}}},
	}
}

// twSaysPlain has alice say a plain line to the guard.
func twSaysPlain(t *testing.T, enc *Encounter, to MemberID, option string) {
	t.Helper()
	_, err := enc.Speak(context.Background(), &SpeakInput{
		Actor: "alice", Target: to, OptionID: option, Roller: wakeRollsOne{}, Range: 10,
	})
	require.NoError(t, err)
}

// twWaits is a guard who steps calm → first on being told `told`, and first →
// second on being told it again.
func twWaits(t *testing.T, on machine.Beat) *machine.Recipe {
	t.Helper()

	return recipe(t, "calm", map[string]machine.State{
		"calm":   {Transitions: []machine.Transition{{On: on, To: "first", Reason: "told"}}},
		"first":  {Transitions: []machine.Transition{{On: on, To: "second", Reason: "told again"}}},
		"second": {},
	})
}

// twHallSetup is the posted hall with guard A (carrying the lines) beside
// alice and guard B in the room, both running r, ready to open.
func twHallSetup(t *testing.T, r *machine.Recipe, lines ...Option) *SetupInput {
	t.Helper()
	a := soListener(t, tlA, 2, 1, r, nil)
	a.Options = lines
	b := soListener(t, tlB, 4, 2, r, nil)

	return postedSetup(everyoneSeesTheWholeMap{}, a, b,
		MemberInput{ID: tlBob, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}})
}

// twHall opens [twHallSetup].
func twHall(t *testing.T, r *machine.Recipe, lines ...Option) *Encounter {
	t.Helper()
	enc, err := NewEncounter(twHallSetup(t, r, lines...))
	require.NoError(t, err)

	return enc
}

// Test 1: a transition waiting for topic A is not moved by a note on topic B.
func TestTopicWakeATransitionForOneTopicIsNotMovedByAnother(t *testing.T) {
	enc := twHall(t, twWaits(t, twBeat(twTold)),
		twTells("tell-other", twOther, "", ""), twTells("tell", twTold, "", ""))

	twSaysPlain(t, enc, tlA, "tell-other")
	require.Equal(t, "calm", stateOf(enc, tlA), "a note on another topic does not move a guard that waits for `told`")

	twSaysPlain(t, enc, tlA, "tell")
	require.Equal(t, "first", stateOf(enc, tlA), "the topic he waits for does")
}

// Test 2: told the same thing twice, he is woken twice and holds the first.
func TestTopicWakeATellingTwiceWakesTwiceAndHeKeepsTheFirstPayload(t *testing.T) {
	enc := twHall(t, twWaits(t, twBeat(twTold)),
		twTells("first-word", twTold, "friend", ""), twTells("second-word", twTold, "friend", ""))

	twSaysPlain(t, enc, tlA, "first-word")
	require.Equal(t, "first", stateOf(enc, tlA), "precondition: the first telling woke him")
	held, ok := tlHeldOn(t, enc, tlA, "alice", twTold)
	require.True(t, ok)
	first := held.Payload

	twSaysPlain(t, enc, tlA, "second-word")

	require.Equal(t, "second", stateOf(enc, tlA), "told the same thing again, he was woken again")
	held, ok = tlHeldOn(t, enc, tlA, "alice", twTold)
	require.True(t, ok)
	require.Equal(t, first, held.Payload, "and he still holds the first payload, the line that told him first")
	var why recognitionTestimony
	require.NoError(t, json.Unmarshal(held.Payload, &why))
	require.Equal(t, "first-word", why.Option)
}

// Test 3: a state's own repeated give wakes nothing.
func TestTopicWakeAStatesOwnRepeatedGiveWakesNothing(t *testing.T) {
	enc := twHall(t, twWaits(t, twBeat(twTold)))
	reach, err := enc.placedSightReach()
	require.NoError(t, err)
	own := recognitionLine{state: "calm", spokenTo: tlA, holdersOnly: true, named: "alice"}
	landedNamed := func() int {
		n := 0
		for _, b := range enc.landed {
			if b.Beat == twBeat(twTold) && b.Member == tlA {
				n++
			}
		}

		return n
	}

	require.NoError(t, enc.holdTopic(reach, tlA, []MemberID{"alice"}, twTold, ChannelJudgement, own))
	require.Equal(t, 1, landedNamed(), "precondition: a note new to him is news")
	require.NoError(t, enc.holdTopic(reach, tlA, []MemberID{"alice"}, twTold, ChannelJudgement, own))

	require.Equal(t, 1, landedNamed(), "the same note given again by his own state is no news: nothing more landed")
}

// Test 4: a carrier who caught the words is woken like the one spoken to; one
// out of earshot is not.
func TestTopicWakeACarrierWhoCaughtTheWordsIsWokenAndOneOutOfEarshotIsNot(t *testing.T) {
	lines := []Option{twTells("tell", twTold, "", ""), twTells("tell-quiet", twTold, "", "whisper")}

	t.Run("said aloud, both are woken, and again when it is told again", func(t *testing.T) {
		enc := twHall(t, twWaits(t, twBeat(twTold)), lines...)
		twSaysPlain(t, enc, tlA, "tell")
		require.Equal(t, "first", stateOf(enc, tlA), "the one spoken to")
		require.Equal(t, "first", stateOf(enc, tlB), "the carrier who caught the words")

		twSaysPlain(t, enc, tlA, "tell")
		require.Equal(t, "second", stateOf(enc, tlA))
		require.Equal(t, "second", stateOf(enc, tlB), "told again, the carrier is woken again")
	})

	t.Run("whispered, the one out of earshot is not", func(t *testing.T) {
		enc := twHall(t, twWaits(t, twBeat(twTold)), lines...)
		twSaysPlain(t, enc, tlA, "tell-quiet")
		require.Equal(t, "first", stateOf(enc, tlA), "the one it was whispered to")
		require.Equal(t, "calm", stateOf(enc, tlB), "B saw it said and caught none of it: nothing is told that was not heard")
	})
}

// Test 4b: the bare `topic` beat keeps today's rule: a repeated telling does
// not wake it.
func TestTopicWakeTheBareTopicBeatIsNotWokenByARepeat(t *testing.T) {
	enc := twHall(t, twWaits(t, beatTopic), twTells("tell", twTold, "friend", ""))

	twSaysPlain(t, enc, tlA, "tell")
	require.Equal(t, "first", stateOf(enc, tlA), "precondition: a note new to him wakes the bare beat")
	twSaysPlain(t, enc, tlA, "tell")

	require.Equal(t, "first", stateOf(enc, tlA), "the same value again wakes only a transition that names the topic")
}

// Test 4c: the wake says what was told, and it is saved with the landed beat.
func TestTopicWakeTheLandedWakeCarriesTheTopicAndValueThroughASave(t *testing.T) {
	enc := twHall(t, twWaits(t, twBeat(twTold)))
	reach, err := enc.placedSightReach()
	require.NoError(t, err)
	require.NoError(t, enc.holdTopic(reach, tlA, []MemberID{"alice"}, twTold, ChannelJudgement,
		recognitionLine{state: "calm", spokenTo: tlA, holdersOnly: true, as: "friend", named: "alice"}))
	require.Len(t, enc.landed, 1, "precondition: the wake waits for the world")
	require.Equal(t, twTold, enc.landed[0].Topic)
	require.Equal(t, "friend", enc.landed[0].As)

	data := enc.ToData()
	require.Len(t, data.Landed, 1)
	require.Equal(t, twTold, data.Landed[0].Topic, "saved with the landed beat")
	require.Equal(t, "friend", data.Landed[0].As)
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var back EncounterData
	require.NoError(t, json.Unmarshal(raw, &back))
	require.Equal(t, twTold, wakeBeatsFrom(back.Landed)[0].Topic, "and restored")
	require.Equal(t, "friend", wakeBeatsFrom(back.Landed)[0].As)
}

// Test 4d: the word table knows the beat, and it names the one the note is
// about, so `noted:` and `noted.as:` may be read on it.
func TestTopicWakeTheWordsTableKnowsTheNamedBeat(t *testing.T) {
	b, ok := BeatWordOf("topic:claim")
	require.True(t, ok)
	require.True(t, b.Names, "the named beat names the one the note is about")
	require.True(t, ValidMachineBeat("topic:claim"))
	require.Empty(t, GuardWordsRefusal(twBeat(twClaimTopic), twAsGuard(twClaimTopic, "failed")),
		"`noted.as:` is read on the named beat")
	_, ok = BeatWordOf("topic:")
	require.False(t, ok, "a named beat names a topic")
}

// The gate: ONE shared claim topic, `claim`, given as `held` or `failed` by
// every claim line's rows. The routine below waits for that topic and counts
// failures by its own states, so a claim is only its line's rows.

// twRoutine is the gate guard's routine. It never names a claim line.
func twRoutine(t *testing.T) *machine.Recipe {
	t.Helper()
	onClaim := twBeat(twClaimTopic)
	admits := machine.Transition{On: onClaim, When: twAsGuard(twClaimTopic, "held"), To: "admitted", Reason: "the claim held"}

	return recipe(t, "posted", map[string]machine.State{
		"posted": {Transitions: []machine.Transition{
			admits,
			{On: onClaim, When: twAsGuard(twClaimTopic, "failed"), To: "warned", Reason: "a first false claim"},
		}},
		"warned": {Transitions: []machine.Transition{
			admits,
			{On: onClaim, When: twAsGuard(twClaimTopic, "failed"), To: "seizing", Reason: "a second false claim"},
		}},
		"seizing": {Transitions: []machine.Transition{
			{On: beatTopic, When: twAsGuard(standingTopic, "going-quietly"), To: "marching", Reason: "the arrested go quietly"},
		}},
		"admitted": {},
		"marching": {},
	})
}

// standingTopic is the note the routine's seizing gives and a line changes.
const standingTopic = TopicID("standing")

// twClaim is one claim line: a check whose held row and failed row give the
// shared topic. Nothing else is written for a claim.
func twClaim(id string) Option {
	give := func(as string) Consequence {
		return Consequence{Recognize: &Recognition{
			Topic: twClaimTopic, As: as, Holder: RecognitionSpokenTo, About: RecognitionSpeaker,
		}}
	}

	return Option{
		ID: id, Say: "We're expected.", Check: []CheckApproach{{Ability: "persuasion", DC: soCheckDC}},
		Success: []Answer{{Weight: 1, Say: "Go on."}}, Failure: []Answer{{Weight: 1, Say: "Liar."}},
		Grants: []RowGrant{{Row: 0, Consequence: give("held")}, {Row: 0, Failure: true, Consequence: give("failed")}},
	}
}

// twThreat is a plain line that gives a topic the routine does not wait for.
func twThreat() Option {
	return Option{
		ID: "threat", Say: "Stand aside.", Success: []Answer{{Weight: 1, Say: "Hm."}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: twMenace, As: "shown", Holder: RecognitionSpokenTo, About: RecognitionSpeaker,
		}}}},
	}
}

// twComeQuietly is the plain line that changes the standing the seizing guard
// gave: "We'll come quietly."
func twComeQuietly() Option {
	return Option{
		ID: "quietly", Say: "We'll come quietly.", Success: []Answer{{Weight: 1, Say: "Hm."}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: standingTopic, As: "going-quietly", Holder: RecognitionSpokenTo, About: RecognitionSpeaker,
		}}}},
	}
}

// twGate is the gate guard running the routine, with the claims given and the
// lines every gate has.
func twGate(t *testing.T, claims ...Option) *Encounter {
	t.Helper()
	seizes := Consequence{Recognize: &Recognition{
		Topic: standingTopic, As: "arrested", Holder: RecognitionHolder(WhoItself), About: RecognitionSubjects(WhoTheOneNamed),
	}}
	g := soGuardIn(t, map[string][]Consequence{"seizing": {seizes}}, append(claims, twThreat(), twComeQuietly())...)
	g.Behaviors.Instances[0].Instance.Recipe = *twRoutine(t)

	return soHall(t, everyoneSeesTheWholeMap{}, g)
}

// twClaims has alice make the claim given to the guard; beaten says whether it
// held.
func twClaims(t *testing.T, enc *Encounter, option string, beaten bool) {
	t.Helper()
	total := 4
	if beaten {
		total = 15
	}
	_, err := enc.Speak(context.Background(), &SpeakInput{
		Range: 10, Actor: "alice", Target: soGuard, OptionID: option, Roller: wakeRollsOne{},
		Skill: "persuasion", Beaten: beaten, DC: soCheckDC, Total: total,
	})
	require.NoError(t, err)
}

// Test 5: one failed claim warns.
func TestTopicWakeTheGateOneFailedClaimWarns(t *testing.T) {
	enc := twGate(t, twClaim("expected"))

	twClaims(t, enc, "expected", false)

	require.Equal(t, "warned", stateOf(enc, soGuard))
}

// Test 6: a second failed claim, the same topic and the same value, seizes.
func TestTopicWakeTheGateASecondFailedClaimSeizes(t *testing.T) {
	enc := twGate(t, twClaim("expected"), twClaim("on-business"))

	twClaims(t, enc, "expected", false)
	twClaims(t, enc, "on-business", false)

	require.Equal(t, "seizing", stateOf(enc, soGuard), "a second false claim, the same value told again")
	require.True(t, enc.hasNotedAs(soGuard, "alice", standingTopic, "arrested"), "entering seizing, he noted her arrested")
}

// Test 6b: after two failed claims, "We'll come quietly." still marches.
func TestTopicWakeTheGateComingQuietlyStillMarchesAfterTwoFailedClaims(t *testing.T) {
	enc := twGate(t, twClaim("expected"), twClaim("on-business"))
	twClaims(t, enc, "expected", false)
	twClaims(t, enc, "on-business", false)
	require.Equal(t, "seizing", stateOf(enc, soGuard), "precondition")

	twSaysPlain(t, enc, soGuard, "quietly")

	require.Equal(t, "marching", stateOf(enc, soGuard), "the standing changed from arrested to going quietly: the bare beat wakes")
}

// Test 7: a held claim admits.
func TestTopicWakeTheGateAHeldClaimAdmits(t *testing.T) {
	enc := twGate(t, twClaim("expected"))

	twClaims(t, enc, "expected", true)

	require.Equal(t, "admitted", stateOf(enc, soGuard))
}

// Test 8: the threat moves nothing.
func TestTopicWakeTheGateTheThreatMovesNothing(t *testing.T) {
	enc := twGate(t, twClaim("expected"))

	twSaysPlain(t, enc, soGuard, "threat")

	require.Equal(t, "posted", stateOf(enc, soGuard), "a note on a topic the routine does not wait for moves nothing")
}

// Test 9: a third claim is one more line's rows, and the routine is untouched.
func TestTopicWakeTheGateAThirdClaimIsOnlyItsLinesRows(t *testing.T) {
	enc := twGate(t, twClaim("expected"), twClaim("on-business"), twClaim("sent-for"))

	twClaims(t, enc, "expected", false)
	require.Equal(t, "warned", stateOf(enc, soGuard))
	twClaims(t, enc, "on-business", false)
	require.Equal(t, "seizing", stateOf(enc, soGuard))

	enc = twGate(t, twClaim("expected"), twClaim("on-business"), twClaim("sent-for"))
	twClaims(t, enc, "sent-for", false)
	twClaims(t, enc, "expected", false)
	require.Equal(t, "seizing", stateOf(enc, soGuard), "the third claim counts like the first two")
}
