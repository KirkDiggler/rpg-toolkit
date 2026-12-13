// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/sound"
	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	noticeTarget   MemberID = "notice-addressee"
	noticeListener MemberID = "notice-listener"
	noticeFirst             = "ask-the-road"
	noticeNext              = "ask-the-time"
	noticeRoad     FactID   = "north-road"
	noticeTime     FactID   = "before-dark"
	noticeFirstTag TopicID  = "visitor"
	noticeNextTag  TopicID  = "returning"
)

type noticeRoom struct {
	enc    *Encounter
	sheets sheetFacts
	down   *downParticipation
}

// newNoticeRoom has a speaker, an adjacent creature with two lines, and a
// neutral bystander in the same room that steps on the first two heard beats.
func newNoticeRoom(t *testing.T, sight Sight) noticeRoom {
	t.Helper()
	heard := recipe(t, "waiting", map[string]machine.State{
		"waiting": {Transitions: []machine.Transition{{On: beatHeard, To: "once"}}},
		"once":    {Transitions: []machine.Transition{{On: beatHeard, To: "twice"}}},
		"twice":   {},
	})
	watcher := listener(noticeListener, 3, 1, heard)
	watcher.Faction = postedGarrison
	target := MemberInput{ID: noticeTarget, Kind: KindWorld, Position: spatial.Position{X: 2, Y: 1}, Options: []Option{
		noticeOption(noticeFirst, "Which road?", noticeRoad, noticeFirstTag),
		noticeOption(noticeNext, "When should I return?", noticeTime, noticeNextTag),
	}}
	if sight == nil {
		sight = everyoneSeesTheWholeMap{}
	}
	in := postedSetup(sight, target, watcher)
	facts := sheetFacts{"alice": {}, noticeTarget: {}, noticeListener: {PassivePerception: 20}}
	down := &downParticipation{}
	in.Sheets, in.Participation = facts, down
	enc, err := NewEncounter(in)
	require.NoError(t, err)
	return noticeRoom{enc: enc, sheets: facts, down: down}
}

func noticeOption(id, words string, fact FactID, topic TopicID) Option {
	return Option{
		ID: id, Say: words,
		// A fact-only answer reaches by its voice without emitting its own
		// speech beat, leaving only the incoming line's beats to count.
		Success: []Answer{{Weight: 1, Fact: fact}},
		Grants: []RowGrant{{Row: 0, Consequence: Consequence{Recognize: &Recognition{
			Topic: topic, Holder: RecognitionSpokenTo, About: RecognitionSpeaker, HeardBy: RecognitionCarriersWhoWitnessed,
		}}}},
	}
}

func (r noticeRoom) asleep(id MemberID) {
	facts := r.sheets[id]
	facts.CannotNotice = []string{"Asleep"}
	r.sheets[id] = facts
}

func noticeSpeakInput(id string) *SpeakInput {
	return &SpeakInput{Actor: "alice", Target: noticeTarget, OptionID: id, Roller: wakeRollsOne{}}
}

func (r noticeRoom) speak(t *testing.T, id string) *SpeakOutput {
	t.Helper()
	out, err := r.enc.Speak(t.Context(), noticeSpeakInput(id))
	require.NoError(t, err)
	return out
}

func (r noticeRoom) facets(t *testing.T, id MemberID) facet {
	t.Helper()
	facets, err := r.enc.perceive(utterance{speaker: "alice", to: noticeTarget, words: "Which road?"})
	require.NoError(t, err)
	for _, f := range facets {
		if f.member == id {
			return f
		}
	}
	require.FailNow(t, "the roster member is missing from the facets", id)
	return facet{}
}

func (r noticeRoom) sounds(t *testing.T) []sound.Sound {
	t.Helper()
	held, err := r.enc.memberIntel(noticeListener)
	require.NoError(t, err)
	sounds, err := sound.Held(held)
	require.NoError(t, err)
	return sounds
}

func TestCannotNoticeClearsAllLiveSpeechFacets(t *testing.T) {
	r := newNoticeRoom(t, nil)
	want := facet{member: noticeListener, sees: true, words: true, seesTo: true}
	require.Equal(t, want, r.facets(t, noticeListener))

	r.asleep(noticeListener)
	require.Equal(t, facet{member: noticeListener}, r.facets(t, noticeListener))
}

func TestCannotNoticeKeepsListenerOutOfCatchers(t *testing.T) {
	r := newNoticeRoom(t, nil)
	require.Contains(t, r.speak(t, noticeFirst).Hearers, noticeListener)

	r.asleep(noticeListener)
	require.NotContains(t, r.speak(t, noticeNext).Hearers, noticeListener)
}

func TestCannotNoticeWritesNoSpeechBeatForListener(t *testing.T) {
	r := newNoticeRoom(t, nil)
	r.speak(t, noticeFirst)
	before := storyBeats(t, r.enc, noticeListener, BeatSpeech)
	require.Len(t, before, 1)
	require.Equal(t, "Which road?", before[0]["words"])

	r.asleep(noticeListener)
	r.speak(t, noticeNext)
	require.Equal(t, before, storyBeats(t, r.enc, noticeListener, BeatSpeech))
}

func TestCannotNoticeDoesNotLandAVoiceOnListenerSounds(t *testing.T) {
	r := newNoticeRoom(t, nil)
	_, err := r.enc.utter(utterance{speaker: "alice", words: "First voice.", at: 1})
	require.NoError(t, err)
	before := r.sounds(t)
	require.Len(t, before, 1)
	require.Equal(t, SoundVoice, before[0].Kind)
	require.Equal(t, uint64(1), before[0].At)

	r.asleep(noticeListener)
	_, err = r.enc.utter(utterance{speaker: "alice", words: "Second voice.", at: 2})
	require.NoError(t, err)
	require.Equal(t, before, r.sounds(t))
}

func TestCannotNoticeDoesNotWakeHeardMachineAtOnce(t *testing.T) {
	r := newNoticeRoom(t, nil)
	require.Equal(t, "waiting", stateOf(r.enc, noticeListener))
	r.speak(t, noticeFirst)
	require.Equal(t, "once", stateOf(r.enc, noticeListener))

	r.asleep(noticeListener)
	r.speak(t, noticeNext)
	require.Equal(t, "once", stateOf(r.enc, noticeListener))
}

func TestCannotNoticeDoesNotQueueHeardMachineWake(t *testing.T) {
	r := newNoticeRoom(t, nil)
	_, err := r.enc.utter(utterance{speaker: noticeTarget, words: "First voice."})
	require.NoError(t, err)
	require.Len(t, r.enc.landed, 1)
	require.Equal(t, noticeListener, r.enc.landed[0].Member)
	require.NoError(t, r.enc.wakePass(false, false))
	require.Equal(t, "once", stateOf(r.enc, noticeListener))

	r.asleep(noticeListener)
	_, err = r.enc.utter(utterance{speaker: noticeTarget, words: "Second voice."})
	require.NoError(t, err)
	require.Empty(t, r.enc.landed, "no heard wake for the next raise")
}

func TestCannotNoticeDoesNotLearnTheSpokenFact(t *testing.T) {
	r := newNoticeRoom(t, nil)
	r.speak(t, noticeFirst)
	require.True(t, r.enc.world.knowsFact(noticeListener, noticeRoad))

	r.asleep(noticeListener)
	r.speak(t, noticeNext)
	require.True(t, r.enc.world.knowsFact("alice", noticeTime), "the second answer did teach its catchers")
	require.False(t, r.enc.world.knowsFact(noticeListener, noticeTime))
}

func TestCannotNoticeDoesNotHoldOverheardRecognition(t *testing.T) {
	r := newNoticeRoom(t, nil)
	r.speak(t, noticeFirst)
	note, err := r.enc.intelLog.AboutOn(sightMember(noticeListener), sightMember("alice"), perception.Topic(noticeFirstTag))
	require.NoError(t, err)
	require.Equal(t, ChannelHeard, string(note.Channel))

	r.asleep(noticeListener)
	r.speak(t, noticeNext)
	require.True(t, r.enc.recognizes(noticeTarget, "alice", noticeNextTag), "the second judgment landed")
	require.False(t, r.enc.recognizes(noticeListener, "alice", noticeNextTag))
}

func TestCannotNoticeAddresseeCatchesNothingButKeepsDirectJudgmentWhenHostStillGrantsSight(t *testing.T) {
	r := newNoticeRoom(t, nil)
	require.Contains(t, r.speak(t, noticeFirst).Hearers, noticeTarget)
	before := storyBeats(t, r.enc, noticeTarget, BeatSpeech)
	require.Len(t, before, 1)
	require.True(t, r.enc.recognizes(noticeTarget, "alice", noticeFirstTag))

	// Intentionally inconsistent host: keep granting sight so the line
	// door admits it and we can observe facets separately from judgment.
	r.asleep(noticeTarget)
	out := r.speak(t, noticeNext)
	require.ElementsMatch(t, []MemberID{"alice", noticeListener}, out.Hearers)
	require.Equal(t, before, storyBeats(t, r.enc, noticeTarget, BeatSpeech))
	require.True(t, r.enc.recognizes(noticeTarget, "alice", noticeNextTag))
}

func TestCannotNoticeRejectsBlankHoldName(t *testing.T) {
	r := newNoticeRoom(t, nil)
	require.True(t, r.facets(t, noticeListener).words)
	r.sheets[noticeListener] = SheetFacts{CannotNotice: []string{" \t"}}

	_, err := r.enc.perceive(utterance{speaker: "alice", words: "Which road?"})
	require.ErrorIs(t, err, ErrInvalidData)
}

func TestCannotNoticeControlSpeakerPerceivesOwnLine(t *testing.T) {
	r := newNoticeRoom(t, nil)
	before := r.facets(t, "alice")
	require.True(t, before.words)
	r.asleep("alice")
	require.Equal(t, before, r.facets(t, "alice"))
	require.Contains(t, r.speak(t, noticeFirst).Hearers, MemberID("alice"))
}

func TestCannotNoticeControlOtherHoldsDoNotSuppressSpeech(t *testing.T) {
	for _, tc := range []struct {
		name  string
		facts SheetFacts
	}{
		{"CannotMove", SheetFacts{CannotMove: []string{"Held"}}},
		{"CannotSpeak", SheetFacts{CannotSpeak: []string{"Silenced"}}},
		{"CannotAct", SheetFacts{CannotAct: []string{"Stunned"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newNoticeRoom(t, nil)
			before := r.facets(t, noticeListener)
			require.True(t, before.words)
			r.sheets[noticeListener] = tc.facts
			require.Equal(t, before, r.facets(t, noticeListener))
		})
	}
}

func TestCannotNoticeControlDownListenerPerceivesNothing(t *testing.T) {
	r := newNoticeRoom(t, nil)
	require.True(t, r.facets(t, noticeListener).words)
	r.down.down = []MemberID{noticeListener}
	require.Equal(t, facet{member: noticeListener}, r.facets(t, noticeListener))
}

func TestCannotNoticeControlDoesNotStopANoiseWithPositivePassive(t *testing.T) {
	r := newNoticeRoom(t, nil)
	require.NoError(t, r.enc.makeSound(noiseAttack, "alice", 1))
	before := r.sounds(t)
	require.Len(t, before, 1)
	require.Equal(t, SoundClang, before[0].Kind)
	require.Equal(t, uint64(1), before[0].At)

	r.asleep(noticeListener)
	require.NoError(t, r.enc.makeSound(noiseAttack, "alice", 2))
	after := r.sounds(t)
	require.Len(t, after, 1)
	require.Equal(t, SoundClang, after[0].Kind)
	require.Equal(t, uint64(2), after[0].At)
}

func TestCannotNoticeControlHostZeroSightRefusesLineBeforeWriting(t *testing.T) {
	r := newNoticeRoom(t, reachOf{"alice": 20, noticeTarget: 0, noticeListener: 20})
	r.asleep(noticeTarget)
	before := r.enc.WorldView()
	_, err := r.enc.Speak(t.Context(), noticeSpeakInput(noticeFirst))
	require.ErrorIs(t, err, ErrUnwitnessed)
	require.Equal(t, before, r.enc.WorldView())
}
