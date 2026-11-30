// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

// noted_anyone_internal_test.go is A LINE ASKS WHAT HE HAS NOTED ABOUT
// ANYONE (rpg-project#989, slice 8i), the engine's half: the line and the
// creature's own machine ask one question by one read, and the requirement is
// saved and read back.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// anyoneLine is a plain line offered only while the guard has noted the topic
// about anybody.
func anyoneLine() Option {
	return Option{
		ID: "anyone", Say: "I'm with them.",
		Requires: []Trigger{TriggerRecognized{Topic: admittedTopic, Anyone: true}},
		Success:  []Answer{{Weight: 1, Say: "Go on through."}},
	}
}

// TestTheLineAndTheMachineAskOnceByOneRead holds the machine's
// `noted.anyone:` (here its engine spelling, `topic:`) and the line's `about:
// anyone` to the same answer in each state: nobody noted, another noted, the
// speaker noted.
func TestTheLineAndTheMachineAskOnceByOneRead(t *testing.T) {
	for _, tc := range []struct {
		name   string
		about  []MemberID
		answer bool
	}{
		{"nobody is noted", nil, false},
		{"another member is noted", []MemberID{"carol"}, true},
		{"the speaker is noted", []MemberID{"bob"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := gateGuard(t, postedGuard, holdNorthWest)
			g.Behaviors.Instances[0].Instance.Recipe = *topicRecipe(t)
			g.Options = append(g.Options, anyoneLine())
			in := recognisingSetup(t, true, g,
				MemberInput{ID: "bob", Kind: KindPlayer, Position: holdSouthEast},
				MemberInput{ID: "carol", Kind: KindPlayer, Position: holdSouthEast})
			enc, err := NewEncounter(in)
			require.NoError(t, err)
			reach, err := enc.placedSightReach()
			require.NoError(t, err)
			if len(tc.about) > 0 {
				require.NoError(t, enc.holdTopic(reach, postedGuard, tc.about, admittedTopic, ChannelJudgement, recognitionLine{}))
			}
			require.NoError(t, enc.spendWorldAction("alice"))

			require.Equal(t, tc.answer, stateOf(enc, postedGuard) == "inside", "the machine's answer")
			require.Equal(t, tc.answer, offers(t, enc, "bob", postedGuard, "anyone"), "the line's answer")
		})
	}
}

func TestAnAnyoneRequirementIsSavedAndReadBack(t *testing.T) {
	anyone := TriggerRecognized{Topic: admittedTopic, Anyone: true}
	data := triggerDataFrom(anyone)
	require.True(t, data.Anyone, "the saved form says it")
	back, err := triggerFromData(data)
	require.NoError(t, err)
	require.Equal(t, anyone, back)

	// Through JSON, as a blob is kept.
	raw, err := json.Marshal(data)
	require.NoError(t, err)
	var again TriggerData
	require.NoError(t, json.Unmarshal(raw, &again))
	back, err = triggerFromData(again)
	require.NoError(t, err)
	require.Equal(t, anyone, back)

	// A note about the speaker leaves the key out, and a blob without it
	// reads back as about the speaker.
	plain := TriggerRecognized{Topic: admittedTopic}
	raw, err = json.Marshal(triggerDataFrom(plain))
	require.NoError(t, err)
	require.NotContains(t, string(raw), "anyone", "a note about the speaker writes no new key")
	var old TriggerData
	require.NoError(t, json.Unmarshal(raw, &old))
	back, err = triggerFromData(old)
	require.NoError(t, err)
	require.Equal(t, plain, back, "and reads back as about the speaker")

	// The compiled value, too, writes no key when false.
	raw, err = json.Marshal(plain)
	require.NoError(t, err)
	require.NotContains(t, string(raw), "Anyone")
}

// TestTheEnginesDoorRefusesWhatTheCompilerRefusesAboutAnyone (amendment 1):
// a requirement built by hand, or read back from a blob, never passes the
// compiler, so the engine's own door refuses the two shapes the compiler
// refuses.
func TestTheEnginesDoorRefusesWhatTheCompilerRefusesAboutAnyone(t *testing.T) {
	const (
		withValue = "a requirement about anyone takes no value: `Anyone` with `As` is the machine's `noted.anyone:`, " +
			"which takes none; drop `As`, or ask about the speaker"
		onAPass = "a pass judges the walker, so it cannot ask what the holder has noted about anyone: drop `Anyone`"
	)
	byLine := func(t *testing.T, ask Trigger) error {
		t.Helper()
		g := recognisingGuard(t, postedGuard, holdNorthWest, true)
		g.Options = append(g.Options, Option{ID: "hall", Say: "Which way?", Requires: []Trigger{ask}})
		_, err := NewEncounter(recognisingSetup(t, false, g))

		return err
	}
	byPass := func(t *testing.T, ask Trigger) error {
		t.Helper()
		g := recognisingGuard(t, postedGuard, holdNorthWest, false)
		for state, p := range g.Posts {
			p.Pass = []Trigger{ask}
			g.Posts[state] = p
		}
		_, err := NewEncounter(recognisingSetup(t, false, g))

		return err
	}
	valued := TriggerRecognized{Topic: admittedTopic, As: "x", Anyone: true}
	anyone := TriggerRecognized{Topic: admittedTopic, Anyone: true}

	t.Run("A1 a line about anyone with a value", func(t *testing.T) {
		for name, ask := range map[string]Trigger{"plain": valued, "under a not": TriggerNot{Inner: valued}} {
			err := byLine(t, ask)
			require.ErrorIs(t, err, ErrBadMember, name)
			require.ErrorContains(t, err, withValue, name)
		}
	})
	t.Run("A1 a pass about anyone with a value is refused too", func(t *testing.T) {
		err := byPass(t, valued)
		require.ErrorIs(t, err, ErrBadMember)
		require.ErrorContains(t, err, withValue)
	})
	t.Run("A2 a pass about anyone", func(t *testing.T) {
		for name, ask := range map[string]Trigger{"plain": anyone, "under a not": TriggerNot{Inner: anyone}} {
			err := byPass(t, ask)
			require.ErrorIs(t, err, ErrBadMember, name)
			require.ErrorContains(t, err, onAPass, name)
		}
	})
	t.Run("A3 a line about anyone with no value is accepted", func(t *testing.T) {
		require.NoError(t, byLine(t, anyone))
		require.NoError(t, byLine(t, TriggerNot{Inner: anyone}))
	})
}
