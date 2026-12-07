// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// answerWord is one thing a table row can do, set alone on an otherwise empty
// row: the walk below says it in full and folded and fails if either says
// "does nothing". A field of [behavior.Answer] that is not listed here, or
// among the modifiers, fails the walk, so a new word cannot be forgotten in
// the fold.
var answerWords = map[string]func(*behavior.Answer){
	"Say":      func(a *behavior.Answer) { a.Say = "Hello" },
	"Activity": func(a *behavior.Answer) { a.Say = "Hello"; a.Activity = &behavior.ActivityCue{Ref: "wave", Cycles: 2} },
	"Flee":     func(a *behavior.Answer) { a.Flee = true },
	"Hold":     func(a *behavior.Answer) { a.Hold = true },
	"Attack":   func(a *behavior.Answer) { a.Attack = &behavior.Selector{Word: behavior.SelectorEnemy} },
	"Toward":   func(a *behavior.Answer) { a.Toward = &behavior.Selector{Word: behavior.SelectorEnemy} },
	"Dash":     func(a *behavior.Answer) { a.Dash = &behavior.Selector{Word: behavior.SelectorEnemy} },
	"Away":     func(a *behavior.Answer) { a.Away = &behavior.Selector{Word: behavior.SelectorEnemy} },
	"Activate": func(a *behavior.Answer) { a.Activate = "second-wind" },
	"Play":     func(a *behavior.Answer) { a.Play = "careful" },
	"Search":   func(a *behavior.Answer) { a.Search = &behavior.Search{Distance: 3, Heading: behavior.HeadingWent} },
	"Rows":     func(a *behavior.Answer) { a.Rows = []behavior.Answer{{Weight: 1, Play: "careful"}} },
	// A host row's words are its sender's. Said where no sender was given, the
	// read-back says that plainly rather than "does nothing".
	"Host": func(a *behavior.Answer) { a.Host = json.RawMessage(`{"keep":1}`) },
}

// answerModifiers are the fields of a row that change how its deed is said but
// are not a deed: they say nothing alone.
var answerModifiers = map[string]bool{
	"Weight": true, "Loudness": true, "When": true, "Fact": true, "As": true, "From": true, "Params": true,
}

func TestEveryAnswerWordTheFullWordingSaysIsSaidInTheFoldToo(t *testing.T) {
	b := &builder{names: map[string]string{}, bundleSaid: map[string]string{}}
	typ := reflect.TypeOf(behavior.Answer{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		_, isWord := answerWords[name]
		require.True(t, isWord || answerModifiers[name], "the row word %q has no words in this list: say it in the full wording and in the fold, then list it", name)
	}
	for name, set := range answerWords {
		row := behavior.Answer{Weight: 1}
		set(&row)
		full, _ := b.rowWords(row, "the guard")
		require.NotContains(t, full, "does nothing", "the full wording says %q", name)
		require.NotContains(t, b.shortRow(row), "does nothing", "the folded wording says %q", name)
	}
}

func TestAPlayRowIsFoldedWithItsWayItsWeightAndItsCondition(t *testing.T) {
	forty := 40
	b := &builder{names: map[string]string{}, bundleSaid: map[string]string{}}
	require.Equal(t, "plays `careful`", b.shortRow(behavior.Answer{Weight: 1, Play: "careful"}))
	require.Equal(t, "plays `reckless` (weight 3)", b.shortRow(behavior.Answer{Weight: 3, Play: "reckless"}))
	got := b.shortRow(behavior.Answer{Weight: 1, Play: "watcher", When: []behavior.When{{Number: &behavior.NumberWhen{Name: "pot", AtLeast: &forty}}}})
	require.True(t, strings.HasSuffix(got, "→ plays `watcher`"), got)
}

// whenWords is one row condition, one field of [behavior.When] set alone: the
// walk below says it in full and folded and fails if either falls back to the
// builder's "cannot say" sentence. A field of [behavior.When] not listed here,
// or among the modifiers, fails the walk by name, so a new condition cannot be
// forgotten by the read-back (rpg-toolkit#2840).
var whenWords = map[string]func(*behavior.When){
	"Enemy": func(w *behavior.When) { w.Enemy = behavior.EnemyReach },
	"Deed":  func(w *behavior.When) { w.Deed, w.Within = "attacked", 2 },
	"Heard": func(w *behavior.When) {
		w.Heard = &behavior.HeardWhen{Kind: behavior.Name{Literal: "clang"}, Within: 2}
	},
	"Fact":      func(w *behavior.When) { w.Fact = behavior.Name{Literal: "alarm"} },
	"Not":       func(w *behavior.When) { w.Not = &behavior.When{Enemy: behavior.EnemyReach} },
	"Threat":    func(w *behavior.When) { w.Threat = behavior.ThreatNone },
	"HitPoints": func(w *behavior.When) { w.HitPoints = &behavior.HitPointsWhen{AtMost: 5} },
	"Status":    func(w *behavior.When) { w.Status = "drunk" },
	"Number":    func(w *behavior.When) { n := 1; w.Number = &behavior.NumberWhen{Name: "pot", AtLeast: &n} },
	"Noted":     func(w *behavior.When) { w.Noted = behavior.Name{Literal: "cheat"} },
}

// whenModifiers are the fields that change how a deed is said but are not a
// condition: they say nothing alone.
var whenModifiers = map[string]bool{"Scope": true, "Who": true, "Within": true}

func TestEveryWhenWordTheFullWordingSaysIsSaidInTheFoldToo(t *testing.T) {
	b := &builder{names: map[string]string{}, bundleSaid: map[string]string{}}
	typ := reflect.TypeOf(behavior.When{})
	for i := 0; i < typ.NumField(); i++ {
		name := typ.Field(i).Name
		_, isWord := whenWords[name]
		require.True(t, isWord || whenModifiers[name], "the row condition %q has no words in this list: say it in the full wording and in the fold, then list it", name)
	}
	for name, set := range whenWords {
		w := behavior.When{}
		set(&w)
		full, _ := b.whenWords(w, "the guard")
		require.NotContains(t, full, "cannot say", "the full wording says %q", name)
		require.NotEmpty(t, full, "the full wording says %q", name)
		short := b.shortWhen(w)
		require.NotContains(t, short, "cannot say", "the folded wording says %q", name)
		require.NotEmpty(t, short, "the folded wording says %q", name)
	}
}

// A pattern is not a topic: it is said as the pattern it is, and connected to no
// topic, in full and folded; a literal is a topic and is connected.
func TestANotedPatternIsSaidAsAPatternAndConnectedToNoTopic(t *testing.T) {
	b := &builder{names: map[string]string{}, bundleSaid: map[string]string{}}
	literal := behavior.When{Noted: behavior.Name{Literal: "cheat"}}
	full, conns := b.whenWords(literal, "the guard")
	require.Contains(t, full, "has noted `cheat` about the one the moment is about")
	require.Equal(t, []Connection{{Kind: "topic", ID: "cheat", Role: "asks"}}, conns, "positive first: a literal topic is connected")

	pattern := behavior.When{Noted: behavior.Name{Pattern: "war.*"}}
	full, conns = b.whenWords(pattern, "the guard")
	require.Contains(t, full, "has noted a topic matching `/war.*/` about the one the moment is about")
	require.Empty(t, conns, "a pattern is no topic")
	require.Equal(t, "noted a topic matching `/war.*/` about them", b.shortWhen(pattern))
	require.Equal(t, "noted `cheat` about them", b.shortWhen(literal))
}
