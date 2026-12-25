// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Restored from adddf575 attack_roll_frame_test.go, its freezes ported to
// statuses: warding flare before the roll, the bard's die after it, and
// Wrath of the Storm after the hit.

// frozenOpportunity reads a frozen strike's opportunity flag off its state.
func frozenOpportunity(t *testing.T, frozen json.RawMessage) any {
	t.Helper()
	h, err := readFrozen(frozen)
	require.NoError(t, err)
	var blob map[string]any
	require.NoError(t, json.Unmarshal(h.State, &blob))
	return blob["opportunity"]
}

// refusesAsAnEarlierBuild rewrites a frozen strike as the version-3 build
// wrote it — no header version this build accepts, no opportunity flag — and
// asserts the resume refuses it as stale, rather than reading the missing flag
// as a swing on its own turn.
func refusesAsAnEarlierBuild(t *testing.T, pause Pause) {
	t.Helper()
	h, err := readFrozen(pause.Frozen)
	require.NoError(t, err)
	var blob map[string]any
	require.NoError(t, json.Unmarshal(h.State, &blob))
	delete(blob, "opportunity")
	state, err := json.Marshal(blob)
	require.NoError(t, err)
	old, err := json.Marshal(frozenHeader{V: 3, Machine: h.Machine, Kind: h.Kind, State: state})
	require.NoError(t, err)
	pause.Frozen = old
	_, err = Resume(&ResumeInput{Pause: pause, Answer: Decline(), Roller: &actionRoller{}})
	require.ErrorIs(t, err, ErrStalePause, "an earlier build's strike cannot resume as Opportunity Known(false)")
}

// TestEveryFreezeCarriesOpportunity: an opportunity strike that pauses at any
// of its three freeze points — a reaction before the roll, an offer after it,
// a reaction after the hit — writes the flag into the blob it freezes, so the
// resumed strike rebuilds the same attack-roll frame.
func TestEveryFreezeCarriesOpportunity(t *testing.T) {
	t.Run("before the roll", func(t *testing.T) {
		roller := &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}}
		out, err := wolfStrikesHero(t, flareHero(t), NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Opportunity: true, Roller: roller,
		}))
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		assert.Equal(t, PauseBeforeRoll, out.Posed.Kind, "precondition: the pre-roll reaction posed")
		assert.Equal(t, true, frozenOpportunity(t, out.Posed.Frozen))
		refusesAsAnEarlierBuild(t, *out.Posed)
	})

	t.Run("after the roll", func(t *testing.T) {
		out, err := resolveHeroStrike(t, inspiredHero(t), NewStrike(&StrikeInput{
			AttackerID: heroID, TargetID: wolfID, Definition: validMeleeDefinition(), Opportunity: true,
			Roller: &actionRoller{singles: []int{8}},
		}))
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		assert.Equal(t, PausePostRoll, out.Posed.Kind, "precondition: the post-roll offer posed")
		assert.Equal(t, true, frozenOpportunity(t, out.Posed.Frozen))
		refusesAsAnEarlierBuild(t, *out.Posed)
	})

	t.Run("after the hit", func(t *testing.T) {
		out, err := wolfStrikesHero(t, wrathHero(t), NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Opportunity: true,
			Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}},
		}))
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		assert.Equal(t, PausePostHit, out.Posed.Kind, "precondition: the post-hit reaction posed")
		assert.Equal(t, true, frozenOpportunity(t, out.Posed.Frozen))
		refusesAsAnEarlierBuild(t, *out.Posed)
	})
}

// TestResumedOpportunityStrikeKeepsTheFact: a frozen opportunity attack
// resumes as one.
func TestResumedOpportunityStrikeKeepsTheFact(t *testing.T) {
	posed, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{8}})
	require.NoError(t, err)
	require.NotNil(t, posed.Posed)
	h, err := readFrozen(posed.Posed.Frozen)
	require.NoError(t, err)
	var blob map[string]any
	require.NoError(t, json.Unmarshal(h.State, &blob))
	require.Nil(t, blob["opportunity"], "a swing on its own turn freezes no opportunity flag")
	blob["opportunity"] = true
	frozen, err := writeFrozen(h.Machine, h.Kind, blob)
	require.NoError(t, err)
	pause := *posed.Posed
	pause.Frozen = frozen

	machine, err := Resume(&ResumeInput{
		Pause: pause, Answer: Take(""),
		Roller: &actionRoller{damage: [][]int{{4}, {3}}},
	})
	require.NoError(t, err)
	strike, ok := machine.(*strikeMachine)
	require.True(t, ok)
	require.True(t, strike.in.Opportunity, "the resumed strike is an opportunity attack")
	out, err := resolveHeroStrike(t, inspiredHero(t), machine)
	require.NoError(t, err)
	require.Nil(t, out.Posed)
}
