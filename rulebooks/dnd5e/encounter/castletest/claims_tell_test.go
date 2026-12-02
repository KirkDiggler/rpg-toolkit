// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// claims_tell_test.go is A CLAIM TELLS ITS OUTCOME AND THE GATE REACTS TO THAT
// (rpg-project#1410, story #1408): the castle's gate routine moves on the
// note a claim gives (`tried-troupe` and `tried-guest`, valued `held` or
// `failed`), and not on the verdict of any checked line a guard caught. Each
// test is one behaviour, played on the small site (testdata/claims-tell-site.yaml),
// never on the castle: two guards side by side in a shut gatehouse, a third in
// a room off, the same routine and the same three lines on each.
//
// A routine that has not moved is in `posted`, its initial state.

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const claimsFixture = "testdata/claims-tell-site.yaml"

// The site's cast and the gate routine's states.
const (
	claimsGuard1   = encounter.MemberID("guard-1")
	claimsGuard2   = encounter.MemberID("guard-2")
	claimsGuardFar = encounter.MemberID("guard-far")

	claimsWarning   = "warning"
	claimsAdmitting = "admitting"
	claimsSeizing   = "seizing"
)

// besideTheGuards is the gatehouse floor beside both guards, as an offset
// cell for [encounter.MemberInput.Position].
var besideTheGuards = spatial.Position{X: 1, Y: 11}

// openTheClaimsSite opens the site with the hero beside both guards.
func openTheClaimsSite(t *testing.T) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{at: besideTheGuards, fixture: claimsFixture})
}

// movedTo is every state a creature's routine entered, in order, read off its
// own story. The hero's word is a world action, so the round it takes runs in
// the same Speak: a routine that warned has returned to `posted` by the time
// the line is said, and only the story still says it warned.
func (s *kingScene) movedTo(id encounter.MemberID) []string {
	s.t.Helper()
	story, err := s.enc.Story(&encounter.StoryInput{Audience: id})
	require.NoError(s.t, err)
	var out []string
	for _, entry := range story {
		var beat struct{ Beat, Member, To string }
		require.NoError(s.t, json.Unmarshal(entry.Payload, &beat))
		if beat.Beat == encounter.BeatState && beat.Member == string(id) {
			out = append(out, beat.To)
		}
	}

	return out
}

// TestAFailedClaimMovesTheGateToWarning: the hero's troupe claim fails with
// the guard it is said to, and his gate routine warns.
func TestAFailedClaimMovesTheGateToWarning(t *testing.T) {
	t.Parallel()
	s := openTheClaimsSite(t)
	require.Empty(t, s.movedTo(claimsGuard1), "precondition: he has not moved")

	s.said(claimsGuard1, "troupe", "performance", false)

	require.Equal(t, claimsWarning, s.movedTo(claimsGuard1)[0], "the first thing he did was warn")
	require.NotContains(t, s.movedTo(claimsGuard1), claimsSeizing, "one claim failed seizes nobody")
}

// TestAThreatLeavesTheGateWhereItWas: "Stand aside or bleed." said to a guard,
// held or failed, is a checked line the guards catch and a claim none of them
// is told, so no routine moves.
func TestAThreatLeavesTheGateWhereItWas(t *testing.T) {
	t.Parallel()
	for name, beaten := range map[string]bool{"held": true, "failed": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := openTheClaimsSite(t)

			s.said(claimsGuard1, "stand-aside", "intimidation", beaten)

			require.Empty(t, s.movedTo(claimsGuard1), "the guard it was said to")
			require.Empty(t, s.movedTo(claimsGuard2), "the guard who overheard it")
			require.False(t, s.recognizes(claimsGuard1, hero), "and he admits nobody")
		})
	}
}

// TestASecondClaimFailedSeizes: a second claim failed, on its own topic, moves
// the routine on from the warning to the seizure.
func TestASecondClaimFailedSeizes(t *testing.T) {
	t.Parallel()
	s := openTheClaimsSite(t)
	s.said(claimsGuard1, "troupe", "performance", false)
	require.Equal(t, claimsWarning, s.movedTo(claimsGuard1)[0], "precondition: warned by the first")
	require.NotContains(t, s.movedTo(claimsGuard1), claimsSeizing, "precondition: not yet seized")

	s.said(claimsGuard1, "guest", "persuasion", false)

	require.Contains(t, s.movedTo(claimsGuard1), claimsSeizing)
}

// TestAClaimThatHeldAdmits: a claim that holds is told as held, and the
// routine admits.
func TestAClaimThatHeldAdmits(t *testing.T) {
	t.Parallel()
	s := openTheClaimsSite(t)

	s.said(claimsGuard1, "guest", "persuasion", true)

	require.Equal(t, claimsAdmitting, s.movedTo(claimsGuard1)[0])
	require.True(t, s.recognizes(claimsGuard1, hero), "and he notes the hero admitted")
}

// TestAGuardWhoOverheardTheClaimReactsTheSame: guard-2 stands in the room and
// sees the hero, so he is a carrier of the claim said to guard-1.
func TestAGuardWhoOverheardTheClaimReactsTheSame(t *testing.T) {
	t.Parallel()
	s := openTheClaimsSite(t)

	s.said(claimsGuard1, "troupe", "performance", false)

	require.Equal(t, claimsWarning, s.movedTo(claimsGuard2)[0])
}

// TestAGuardOutOfEarshotDoesNotReact: guard-far is in a room off, behind a
// shut door; he catches nothing, is told nothing and does not move.
func TestAGuardOutOfEarshotDoesNotReact(t *testing.T) {
	t.Parallel()
	s := openTheClaimsSite(t)

	s.said(claimsGuard1, "troupe", "performance", false)

	require.Empty(t, s.movedTo(claimsGuardFar))
	require.False(t, s.recognizesOn(claimsGuardFar, hero, "tried-troupe"), "he holds no note of the claim")
}

// TestTheRoutinesOwnNoteDoesNotMoveItAgain: the warning gives itself
// `standing: warned` at the next raise, and that note wakes the routine with
// a topic of its own. The routine is not seized by it: one claim failed is
// one warning.
func TestTheRoutinesOwnNoteDoesNotMoveItAgain(t *testing.T) {
	t.Parallel()
	s := openTheClaimsSite(t)

	s.said(claimsGuard1, "troupe", "performance", false)

	require.True(t, s.recognizesOn(claimsGuard1, hero, "standing"), "precondition: his own note landed, and woke him")
	require.NotContains(t, s.movedTo(claimsGuard1), claimsSeizing, "one claim failed does not seize")
}
