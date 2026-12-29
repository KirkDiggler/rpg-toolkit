// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"testing"

	"github.com/stretchr/testify/require"

	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// TestASequenceWhoseStoryNamesAnotherDefinitionIsRefused: the sequence marker
// is the story's own definition, so a story for another action would label
// every swing with the wrong sequence. The refusal comes before any unit is
// built, so nothing is recorded: the encounter is nil here, and reaching it
// would panic.
func TestASequenceWhoseStoryNamesAnotherDefinitionIsRefused(t *testing.T) {
	story := windowStory{
		Kind: storyAttack, Attacker: "boss", Target: "bob",
		Definition: combatActions.Definition{Ref: *refs.Weapons.Scimitar(), Name: "Scimitar"},
		// The component IS carried, so only the definition check can refuse.
		Components: []combatActions.Definition{{Ref: *refs.Weapons.Scimitar(), Name: "Scimitar"}},
	}
	sequence := resolution.SequenceOutcome{
		Action: *refs.MonsterActions.GoblinBossMultiattack(),
		Steps:  []resolution.SequenceStepOutcome{{Action: *refs.Weapons.Scimitar(), Strike: resolution.StrikeOutcome{}}},
	}

	_, err := (&Manager{}).recordAttack(nil, story, sequence, concentration{})
	require.ErrorIs(t, err, ErrBadAttack)
}

// TestAContinuedStrikeWithNothingToTellRecordsNothing: a continued strike's
// hit was told at its pause, so with no concentration settled on the resume
// it records nothing and says so. The concentration a resume does settle (a
// save that paused for a die) is told on its own, the attacker's blow its
// cause; TestAConcentrationSaveFromAHitPausesForTheCasterDieOnStatuses pins
// that it is told once, where this test used to pin a refusal.
func TestAContinuedStrikeWithNothingToTellRecordsNothing(t *testing.T) {
	story := windowStory{
		Kind: storyAttack, Attacker: "alice", Target: "bob",
		Definition: combatActions.Definition{Ref: *refs.Weapons.Longsword(), Name: "Longsword"},
	}

	got, err := (&Manager{}).recordAttack(nil, story, resolution.StrikeOutcome{Continued: true}, concentration{})
	require.ErrorIs(t, err, errNoUnit, "with nothing to tell, nothing is recorded — the news, not a failure")
	require.Nil(t, got)
}

// TestAContinuedStepOrReactionWithNothingToCarryItsConcentrationIsRefused: the
// sequence and movement paths refuse a continued half with no retaliation and
// a save to tell, as the lone path does, rather than dropping the save.
func TestAContinuedStepOrReactionWithNothingToCarryItsConcentrationIsRefused(t *testing.T) {
	told := concentration{Checks: []encounter.ConcentrationCheck{{}}}

	story := windowStory{
		Kind: storyAttack, Attacker: "boss", Target: "bob",
		Definition: combatActions.Definition{Ref: *refs.MonsterActions.GoblinBossMultiattack(), Name: "Multiattack"},
	}
	_, err := sequenceUnits(story, resolution.SequenceOutcome{
		Action: *refs.MonsterActions.GoblinBossMultiattack(),
		Steps: []resolution.SequenceStepOutcome{{
			Strike:              resolution.StrikeOutcome{Continued: true},
			ConcentrationChecks: told.Checks,
		}},
	})
	require.ErrorIs(t, err, ErrInvalidWorld)

	_, err = stepRecord(resolution.MovementOutcome{Reactions: []resolution.ReactionOutcome{{
		Struck:              resolution.StrikeOutcome{Continued: true},
		ConcentrationChecks: told.Checks,
	}}})
	require.ErrorIs(t, err, ErrInvalidWorld)
}
