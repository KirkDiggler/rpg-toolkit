// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// row_gives_a_list_test.go is A LINE'S ROW GIVES MORE THAN ONE NOTE
// (rpg-project#1417, story #1408): a success or failure row's `give:` is one
// note or a list, every note lands in the written order inside the same
// Speak, and each wakes its hearers as a single give does. Each test is one
// behaviour on the small site (testdata/row-gives-a-list-site.yaml), never on
// the castle: two guards side by side in a shut gatehouse and a third in a
// room off, out of earshot.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/play/intel"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const rowGivesFixture = "testdata/row-gives-a-list-site.yaml"

const (
	rowGuard1   = encounter.MemberID("guard-1")
	rowGuard2   = encounter.MemberID("guard-2")
	rowGuardFar = encounter.MemberID("guard-far")
)

// besideTheRowGuards is the gatehouse floor beside both guards, as an offset
// cell for [encounter.MemberInput.Position].
var besideTheRowGuards = spatial.Position{X: 1, Y: 11}

func openTheRowGivesSite(t *testing.T) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{at: besideTheRowGuards, fixture: rowGivesFixture})
}

// saidPlain has the hero say a plain line, which rolls nothing, to a guard.
func (s *kingScene) saidPlain(target encounter.MemberID, option string) {
	s.t.Helper()
	_, err := s.enc.Speak(context.Background(), &encounter.SpeakInput{
		Range: speakReach, Actor: hero, Target: target, OptionID: option, Roller: rollsOne{},
		Revision: s.revisionOf(hero, target, option),
	})
	require.NoError(s.t, err, "%s offers %q", target, option)
}

// TestARowGivesAListAFailureRowGivesBothNotes: the line misses, and the guard
// it was said to holds both notes the failure row gives.
func TestARowGivesAListAFailureRowGivesBothNotes(t *testing.T) {
	t.Parallel()
	s := openTheRowGivesSite(t)
	require.False(t, s.recognizesOn(rowGuard1, hero, "tried"), "precondition: he holds nothing")

	s.said(rowGuard1, "miss", "performance", false)

	require.True(t, s.recognizesOn(rowGuard1, hero, "tried"), "the first note")
	require.True(t, s.recognizesOn(rowGuard1, hero, "refused"), "the second note")
}

// TestARowGivesAListASuccessRowGivesBothToTheHearers: the line lands, and the
// guard it was said to and the guard who caught the words hold both notes; the
// guard out of earshot holds neither.
func TestARowGivesAListASuccessRowGivesBothToTheHearers(t *testing.T) {
	t.Parallel()
	s := openTheRowGivesSite(t)

	s.said(rowGuard1, "land", "persuasion", true)

	for _, topic := range []string{"tried", "welcomed"} {
		require.True(t, s.recognizesOn(rowGuard1, hero, intel.Topic(topic)), "the one spoken to holds %s", topic)
		require.True(t, s.recognizesOn(rowGuard2, hero, intel.Topic(topic)), "the one who caught the words holds %s", topic)
		require.False(t, s.recognizesOn(rowGuardFar, hero, intel.Topic(topic)), "the one out of earshot holds no %s", topic)
	}
}

// TestARowGivesAListTheLaterNoteWakesAHolderWhoHoldsTheEarlier: the notes land
// in the written order, so a step that waits for the later-written topic and
// reads the earlier-written note finds it held.
func TestARowGivesAListTheLaterNoteWakesAHolderWhoHoldsTheEarlier(t *testing.T) {
	t.Parallel()
	s := openTheRowGivesSite(t)
	require.Equal(t, "calm", machineState(t, s.enc, rowGuard1), "precondition")

	s.saidPlain(rowGuard1, "ordered")

	require.Equal(t, "read-the-earlier", machineState(t, s.enc, rowGuard1))
}

// TestARowGivesAListTheEarlierNoteWakesBeforeTheLaterLands: the mirror. A
// note's wake runs as that note lands, before the next note of the row, so a
// step that waits for the earlier-written topic cannot read the later-written
// note: it is not held yet.
func TestARowGivesAListTheEarlierNoteWakesBeforeTheLaterLands(t *testing.T) {
	t.Parallel()
	s := openTheRowGivesSite(t)

	s.saidPlain(rowGuard1, "mirrored")

	require.True(t, s.recognizesOn(rowGuard1, hero, "mirror-later"), "precondition: both notes landed")
	require.Equal(t, "calm", machineState(t, s.enc, rowGuard1), "the wake for the earlier note ran before the later landed")
}
