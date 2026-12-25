// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 pause_scenes_test.go: every freeze site writes one
// header, and a retaliation's save offer resumes the retaliation. The
// machine names are the statuses path's; the legacy pause kinds are kept as
// the claim and fail as the finding they are.

// headerOf reads a frozen blob's header and fails the test on anything stale
// or unreadable.
func headerOf(t *testing.T, frozen []byte) frozenHeader {
	t.Helper()
	h, err := readFrozen(frozen)
	require.NoError(t, err)
	require.Equal(t, PauseVersion, h.V)
	return h
}

// innerOf reads a container's inner header out of its state, by field name.
func innerOf(t *testing.T, h frozenHeader, field string) frozenHeader {
	t.Helper()
	var state map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(h.State, &state))
	raw, ok := state[field]
	require.True(t, ok, "%s holds no %q", h.Machine, field)
	return headerOf(t, raw)
}

// resistingAttacker is a character standing where the wolf stands, holding a
// Resistance die: a retaliation's save against it is offered that die.
func resistingAttacker(t *testing.T) *character.Data {
	t.Helper()
	attacker := actionHero()
	attacker.ID = wolfID
	attacker.Statuses = []status.Data{{ID: "resistance", With: map[string]any{status.GiverHole: "cleric-1"}}}
	return attacker
}

// strikeAtTheStorm runs machine with the resisting attacker and the storm
// hero.
func strikeAtTheStorm(t *testing.T, machine Machine) *Output {
	t.Helper()
	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Character: resistingAttacker(t)}, {Character: wrathHero(t)}},
		Machine:      machine,
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: everyoneSeesTheWholeMap{},
			Equipment: noHandsAreObserved{}, Conditions: noHandsAreObserved{}, Sheets: noSheetsAsked{}, Driver: passDriver{},
			Roller: dice.NewRoller(), Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))
	require.NoError(t, err)
	return out
}

// TestEveryPauseWritesOneHeader drives each freeze site and reads the one
// header each wrote — the current version, the machine that froze it, and
// the innermost question as its kind. A container's inner pause is a whole
// header of its own, read the same way.
func TestEveryPauseWritesOneHeader(t *testing.T) {
	type site struct {
		machine string
		kind    PauseKind
	}
	check := func(t *testing.T, pause Pause, want site) frozenHeader {
		t.Helper()
		h := headerOf(t, pause.Frozen)
		assert.Equal(t, want.machine, h.Machine)
		assert.Equal(t, want.kind, h.Kind, "the innermost question is the kind")
		require.Equal(t, h.Kind, pause.Kind, "the pause states the header's kind")
		return h
	}
	hit := func() *actionRoller {
		return &actionRoller{singles: []int{15}, pairs: [][]int{{15, 2}}, damage: [][]int{{3}}}
	}

	t.Run("strike before its roll", func(t *testing.T) {
		out, err := wolfStrikesHero(t, flareHero(t), NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: hit()}))
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		check(t, *out.Posed, site{machineStrikeStatus, PauseBeforeRoll})
	})

	t.Run("strike on its d20", func(t *testing.T) {
		check(t, postRollPause(t), site{machineStrikeStatus, PausePostRoll})
	})

	t.Run("strike after its hit", func(t *testing.T) {
		out, err := wolfStrikesHero(t, wrathHero(t), NewStrike(&StrikeInput{
			AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: hit()}))
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		check(t, *out.Posed, site{machineStrikeStatus, PausePostHit})
	})

	t.Run("a sequence holding a swing", func(t *testing.T) {
		out, err := resolveSequenceAgainst(t, twoClaws(), []combatActions.Definition{validMeleeDefinition()}, flareHero(t), hit())
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		h := check(t, *out.Posed, site{machineSequence, PauseBeforeRoll})
		require.Equal(t, machineStrikeStatus, innerOf(t, h, "inner").Machine)
	})

	t.Run("a step holding a reaction", func(t *testing.T) {
		out, err := heroStepsPastWolf(t, flareHero(t), monsters.NewWolf(wolfID).ToData(),
			heroStep(t, &everyoneSwings{}, hit()))
		require.NoError(t, err)
		require.NotNil(t, out.Posed, "the hero is asked about the flare: the step pauses")
		h := check(t, *out.Posed, site{machineMovementSwingStatus, PauseBeforeRoll})
		require.Equal(t, machineStrikeStatus, innerOf(t, h, "inner").Machine)
	})

	t.Run("a check", func(t *testing.T) {
		suite := &CheckPoseTestSuite{ctx: context.Background(), roller: &scriptedRoller{single: straightRoll}}
		suite.SetT(t)
		out, err := suite.check(suite.checker(suite.guided()))
		require.NoError(t, err)
		require.NotNil(t, out.Posed)
		check(t, *out.Posed, site{machineCheckStatus, PauseCheckRoll})
	})

	t.Run("a retaliation holding its save", func(t *testing.T) {
		posed := strikeAtTheStorm(t, NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(), Roller: hit()}))
		require.NotNil(t, posed.Posed)
		check(t, *posed.Posed, site{machineStrikeStatus, PausePostHit})

		machine, err := Resume(&ResumeInput{Pause: *posed.Posed, Answer: Take(stormLightning), Roller: dice.NewRoller()})
		require.NoError(t, err)
		retaliating := strikeAtTheStorm(t, machine)
		require.NotNil(t, retaliating.Posed, "the retaliation's save is offered the attacker's die: a second pause")
		check(t, *retaliating.Posed, site{machineStrikeStatus, PauseSaveRoll})
		require.Nil(t, retaliating.Posed.Cost, "the reaction was paid when it was taken")
	})

	t.Run("an opportunity asked", func(t *testing.T) {
		out, err := heroStepsPastWolf(t, actionHero(), monsters.NewWolf(wolfID).ToData(),
			heroStep(t, askEveryone{}, dice.NewRoller()))
		require.NoError(t, err)
		require.Nil(t, out.Posed)
		asked := out.Outcome.(MovementOutcome).Asked
		require.Len(t, asked, 1)
		check(t, asked[0], site{machineMovementStatus, PauseOpportunity})
	})
}

// TestARetaliationsSaveOfferResumesTheRetaliation: a taken post-hit reaction
// whose retaliation save is itself offered a die pauses again, at no price,
// and resuming that save finishes the strike with the retaliation's result.
func TestARetaliationsSaveOfferResumesTheRetaliation(t *testing.T) {
	posed := strikeAtTheStorm(t, NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: validMeleeDefinition(),
		Roller: &actionRoller{singles: []int{15}, damage: [][]int{{3}}}}))
	require.NotNil(t, posed.Posed)
	taken, err := Resume(&ResumeInput{Pause: *posed.Posed, Answer: Take(stormLightning), Roller: dice.NewRoller()})
	require.NoError(t, err)
	retaliating := strikeAtTheStorm(t, taken)
	require.NotNil(t, retaliating.Posed)
	assert.Equal(t, PauseSaveRoll, retaliating.Posed.Kind)
	require.Nil(t, retaliating.Outcome, "nothing settled between the two pauses")

	finished, err := Resume(&ResumeInput{Pause: *retaliating.Posed, Answer: Decline(), Roller: dice.NewRoller()})
	require.NoError(t, err)
	out := strikeAtTheStorm(t, finished)
	require.Nil(t, out.Posed)
	struck := out.Outcome.(StrikeOutcome)
	assert.True(t, struck.Continued)
	assert.NotNil(t, struck.Retaliation, "the retaliation finished")
	var storm *StatusDamage
	for i := range struck.StatusDamage {
		if struck.StatusDamage[i].Name == "Wrath of the Storm" {
			storm = &struck.StatusDamage[i]
		}
	}
	require.NotNil(t, storm, "the storm's damage is told on the finished strike")
	require.Equal(t, wolfID, storm.TargetID)
}
