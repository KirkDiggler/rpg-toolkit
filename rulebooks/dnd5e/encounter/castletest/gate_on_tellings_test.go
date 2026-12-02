// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package castletest

// gate_on_tellings_test.go is THE GATE REACTS TO WHAT ITS LINES TOLD IT
// (rpg-project#1416, story #1408): the castle's gate routine moves on the
// `gate-claim` a line gives, held or failed, and counts by its own states; a
// checked line that tells it nothing, "Stand aside or bleed.", moves it
// nowhere. Each test is one behaviour on the small site
// (testdata/gate-on-tellings-site.yaml), never on the castle: two guards side
// by side in a shut gatehouse and a third in a room off. The site's routine
// transitions are the castle's `gate-policy` ones, and a test pins that.

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const gateOnTellingsFixture = "testdata/gate-on-tellings-site.yaml"

func openTheGateOnTellings(t *testing.T) *kingScene {
	t.Helper()

	return openTheCastleAs(t, castleHost{at: besideTheRowGuards, fixture: gateOnTellingsFixture})
}

// gateMoves is every state a creature's gate routine entered, in order, read
// off its own story. The hero's word is a world action, so the round it takes
// runs in the same Speak and the routine is back in `posted` by the time the
// line is said: only the story still says where it went.
func (s *kingScene) gateMoves(id encounter.MemberID) []string {
	s.t.Helper()
	story, err := s.enc.Story(&encounter.StoryInput{Audience: id})
	require.NoError(s.t, err)
	var out []string
	for _, entry := range story {
		var beat struct{ Beat, Member, Role, To string }
		require.NoError(s.t, json.Unmarshal(entry.Payload, &beat))
		// The site's guard runs the routine as his body, so each state it enters is
		// his own `state` beat; a guard who runs it beside another is a role's.
		if (beat.Beat == encounter.BeatState || (beat.Beat == "role_state" && beat.Role == "gate")) && beat.Member == string(id) {
			out = append(out, beat.To)
		}
	}

	return slices.DeleteFunc(out, func(to string) bool { return to == "posted" })
}

// Test 1: a line that tells the shared topic failed warns.
func TestTheGateOnTellingsAFailedClaimWarns(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)

	s.said(rowGuard1, "troupe", "performance", false)

	require.Equal(t, []string{"warning"}, s.gateMoves(rowGuard1))
}

// Test 1b: a second line telling the same value seizes.
func TestTheGateOnTellingsASecondFailedClaimSeizes(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)
	s.said(rowGuard1, "troupe", "performance", false)

	s.said(rowGuard1, "guest", "persuasion", false)

	require.Equal(t, []string{"warning", "seizing"}, s.gateMoves(rowGuard1))
}

// Test 2: two failed claims seized him; "We'll come quietly." marches.
func TestTheGateOnTellingsComingQuietlyMarchesAfterTwoFailedClaims(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)
	s.said(rowGuard1, "troupe", "performance", false)
	s.said(rowGuard1, "guest", "persuasion", false)
	require.Equal(t, []string{"warning", "seizing"}, s.gateMoves(rowGuard1), "precondition: seized")

	s.saidPlain(rowGuard1, "come-quietly")

	require.Equal(t, []string{"warning", "seizing", "marching"}, s.gateMoves(rowGuard1))
}

// Test 3: a claim that holds admits.
func TestTheGateOnTellingsAHeldClaimAdmits(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)

	s.said(rowGuard1, "troupe", "performance", true)

	require.Equal(t, []string{"admitting"}, s.gateMoves(rowGuard1))
	require.True(t, s.recognizes(rowGuard1, hero), "and he notes the hero admitted")
}

// A failed claim, then one that holds: the second tells `held`, which replaces
// `failed`, and he admits.
func TestTheGateOnTellingsAClaimThatHoldsAfterAFailedOneAdmits(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)
	s.said(rowGuard1, "troupe", "performance", false)

	s.said(rowGuard1, "guest", "persuasion", true)

	require.Equal(t, []string{"warning", "admitting"}, s.gateMoves(rowGuard1))
}

// A failed claim is remembered as tried, beside what it told the gate.
func TestTheGateOnTellingsAFailedClaimIsNotOfferedAgain(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)

	s.said(rowGuard1, "troupe", "performance", false)

	require.True(t, s.recognizesOn(rowGuard1, hero, "tried-troupe"), "the claim's own note is still given")
	require.True(t, s.recognizesOn(rowGuard1, hero, "gate-claim"), "and so is what it told the gate")
	_, err := s.speak(rowGuard1, "troupe", "performance", false)
	require.Error(t, err, "the same claim is not offered twice")
}

// Test 4: a threat that tells nothing moves nothing, held or failed.
func TestTheGateOnTellingsAThreatMovesNothing(t *testing.T) {
	t.Parallel()
	for name, beaten := range map[string]bool{"held": true, "failed": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := openTheGateOnTellings(t)

			s.said(rowGuard1, "stand-aside", "intimidation", beaten)

			require.Empty(t, s.gateMoves(rowGuard1), "the guard it was said to")
			require.Empty(t, s.gateMoves(rowGuard2), "the guard who overheard it")
			require.False(t, s.recognizesOn(rowGuard1, hero, "gate-claim"), "it told him no claim")
		})
	}
}

// Test 5: a line like `turn`, said to the holder, moves the gate by what it
// tells.
func TestTheGateOnTellingsALineLikeTurnMovesTheGateByWhatItTells(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		beaten bool
		moves  []string
	}{"held": {true, []string{"admitting"}}, "failed": {false, []string{"warning"}}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := openTheGateOnTellings(t)

			s.said(rowGuard1, "turn", "persuasion", tc.beaten)

			require.Equal(t, tc.moves, s.gateMoves(rowGuard1))
		})
	}
}

// A guard who caught the words reacts the same, and one out of earshot does
// not.
func TestTheGateOnTellingsOnlyTheHearersMove(t *testing.T) {
	t.Parallel()
	s := openTheGateOnTellings(t)

	s.said(rowGuard1, "troupe", "performance", false)

	require.Equal(t, []string{"warning"}, s.gateMoves(rowGuard2), "he caught the words")
	require.Empty(t, s.gateMoves(rowGuardFar), "he was out of earshot")
}

// The site's gate routine is the castle's: the same transitions under every
// state, byte for byte, so what these tests prove of it is the castle's.
func TestTheGateOnTellingsSiteCarriesTheCastlesRoutine(t *testing.T) {
	t.Parallel()
	transitions := func(path string) string {
		raw, err := os.ReadFile(path) //nolint:gosec // a test reading its own fixtures
		require.NoError(t, err)
		text := strings.ReplaceAll(string(raw), "\r\n", "\n")
		start := strings.Index(text, "\n  gate-policy:\n")
		require.NotEqual(t, -1, start, "%s defines gate-policy", path)
		end := strings.Index(text[start:], "    outcomes:\n")
		require.NotEqual(t, -1, end)

		return text[start : start+end]
	}

	require.Equal(t, transitions("../dungeonspec/testdata/world-builder-v4-castle.yaml"), transitions(gateOnTellingsFixture))
}
