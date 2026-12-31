// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// Restored from adddf575 pause_scenes_test.go: C8 across a pause. The
// legacy hold is the concentrating status; the bus's one-off post-hit
// reaction is the hero's Wrath of the Storm.

// concentratingHero is the action hero keeping Bane up, with 40
// hit points so the claw cannot drop them, holding extra beside it.
func concentratingHero(extra ...status.Data) *character.Data {
	hero := actionHero()
	hero.HitPoints, hero.MaxHitPoints = 40, 40
	hero.Statuses = append(heldBaneConcentration(), extra...)
	hero.ActionEconomy = &character.ActionEconomyData{ReactionsRemaining: 1}
	return hero
}

// TestAPausedStrikeTellsWhatAnUnpausedOneTells is C8 across a pause: the same
// strike, on the same dice, told paused-then-declined and told without a
// pause, produces the same hit and the same concentration check — the hit and
// its check at the pause, and a continued half with nothing else in it.
func TestAPausedStrikeTellsWhatAnUnpausedOneTells(t *testing.T) {
	// The claw's d20, its damage, and a check the hero makes.
	roll := func() *sequenceRoller { return &sequenceRoller{singles: []int{15, 15}, pair: []int{6}} }
	strike := func() Machine {
		return NewStrike(&StrikeInput{AttackerID: wolfID, TargetID: heroID, Definition: claw("1d6"), Roller: roll()})
	}
	wrath := status.Data{ID: "wrath_of_the_storm", With: map[string]any{"save_dc": 13}}

	unpaused, err := wolfStrikesHero(t, concentratingHero(), strike())
	require.NoError(t, err)
	require.Nil(t, unpaused.Posed)
	require.Len(t, unpaused.ConcentrationChecks, 1, "precondition: the hero made a check")

	paused, err := wolfStrikesHero(t, withPool(concentratingHero(wrath), stormUses, 2), strike())
	require.NoError(t, err)
	require.NotNil(t, paused.Posed)

	assert.Equal(t, asJSON(t, unpaused.Outcome), asJSON(t, paused.Outcome), "the hit is told the same, at the pause")
	assert.Equal(t, asJSON(t, unpaused.ConcentrationChecks), asJSON(t, paused.ConcentrationChecks),
		"the check is told at the pause")

	machine, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(), Roller: roll()})
	require.NoError(t, err)
	var after *character.Data
	for _, sheet := range paused.DirtyCharacters {
		if sheet.ID == heroID {
			after = sheet
		}
	}
	if after == nil {
		after = withPool(concentratingHero(wrath), stormUses, 2)
	}
	resumed, err := wolfStrikesHero(t, after, machine)
	require.NoError(t, err)
	assert.Equal(t, StrikeOutcome{Continued: true, AttackerID: wolfID, TargetID: heroID}, resumed.Outcome,
		"the resume adds nothing the unpaused telling does not have")
	assert.Empty(t, resumed.ConcentrationChecks)
	assert.Empty(t, resumed.ConcentrationBreaks)
	// Whole across the pair: what the unpaused call told is told once.
	assert.Equal(t, asJSON(t, unpaused.ConcentrationChecks), asJSON(t, append(paused.ConcentrationChecks, resumed.ConcentrationChecks...)),
		"one check across the pair, the unpaused one's")
}

// TestAPausedSequenceTellsWhatAnUnpausedOneTells is C8 for a multiattack: the
// paused output's first swing and the resume's second swing are the unpaused
// telling's two swings, and its two checks are told once across the pair.
func TestAPausedSequenceTellsWhatAnUnpausedOneTells(t *testing.T) {
	multiattack := func(roller *sequenceRoller) Machine {
		machine, err := NewAction(&ActionInput{
			Definition: twoClawSequence, AttackerID: wolfID, TargetID: heroID,
			Components: []combatActions.Definition{twoClawSequence, claw("1d6")}, Roller: roller,
		})
		require.NoError(t, err)
		return machine
	}
	wrath := status.Data{ID: "wrath_of_the_storm", With: map[string]any{"save_dc": 13}}

	// Two claws, two made checks.
	unpaused, err := wolfStrikesHero(t, concentratingHero(), multiattack(&sequenceRoller{singles: []int{15, 15, 15, 15}, pair: []int{6, 6}}))
	require.NoError(t, err)
	whole := unpaused.Outcome.(SequenceOutcome)
	require.Len(t, whole.Steps, 2)

	paused, err := wolfStrikesHero(t, withPool(concentratingHero(wrath), stormUses, 1), multiattack(&sequenceRoller{singles: []int{15, 15}, pair: []int{6}}))
	require.NoError(t, err)
	require.NotNil(t, paused.Posed)
	first, _ := paused.Outcome.(SequenceOutcome)
	assert.Len(t, first.Steps, 1, "the first swing, settled, is told at the pause")

	machine, err := Resume(&ResumeInput{Pause: *paused.Posed, Answer: Decline(),
		Roller: &sequenceRoller{singles: []int{15, 15, 15, 15}, pair: []int{6, 6}}})
	require.NoError(t, err)
	var after *character.Data
	for _, sheet := range paused.DirtyCharacters {
		if sheet.ID == heroID {
			after = sheet
		}
	}
	if after == nil {
		after = withPool(concentratingHero(wrath), stormUses, 1)
	}
	resumed, err := wolfStrikesHero(t, after, machine)
	require.NoError(t, err)
	rest := resumed.Outcome.(SequenceOutcome)
	require.Len(t, rest.Steps, 2)
	assert.True(t, rest.Steps[0].Strike.Continued)
	require.Len(t, first.Steps, 1)
	assert.Equal(t, asJSON(t, whole.Steps[0].Strike), asJSON(t, first.Steps[0].Strike), "the first swing, told at the pause")
	assert.Equal(t, asJSON(t, whole.Steps[1].Strike), asJSON(t, rest.Steps[1].Strike), "the second swing, told on the resume")
	// Each swing's check rides its own swing (the operator's per-hit
	// ruling): the unpaused call's one on each swing. The hero's
	// concentration hears the first blow's hurt and saves before Wrath's
	// offer stops the call, so the first swing's check is told at the pause
	// on that swing, and the second's on the resume's second swing.
	for i, step := range whole.Steps {
		require.Len(t, step.ConcentrationChecks, 1, "unpaused swing %d made its own check", i)
	}
	assert.Empty(t, rest.Steps[0].ConcentrationChecks, "the continued first swing tells its check no more")
	assert.Equal(t, asJSON(t, whole.Steps[0].ConcentrationChecks),
		asJSON(t, append(first.Steps[0].ConcentrationChecks, rest.Steps[0].ConcentrationChecks...)),
		"the first swing's check, told once across the pair, on the first swing")
	assert.Equal(t, asJSON(t, whole.Steps[1].ConcentrationChecks), asJSON(t, rest.Steps[1].ConcentrationChecks),
		"the second swing's check, on the second swing")
}

// twoClawSequence is a multiattack over [claw]: two plain swings, neither
// penalised.
var twoClawSequence = combatActions.Definition{
	Ref:  core.Ref{Module: "dnd5e", Type: "monster_actions", ID: "claw-multiattack"},
	Name: "Multiattack",
	Sequence: &combatActions.SequenceProfile{
		Steps: []combatActions.SequenceStep{
			{Action: *refs.Weapons.Greatsword()},
			{Action: *refs.Weapons.Greatsword()},
		},
	},
}
