// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestStrikeFailsWhenSightCannotBeAnswered is R13, restored from adddf575
// held_frame_test.go with the target's Faerie Fire as the faerie_fire
// status: the run cannot say whether the hero sees the wolf, so the strike
// fails rather than counting the target as seen or unseen.
func TestStrikeFailsWhenSightCannotBeAnswered(t *testing.T) {
	wolf := monsters.NewWolf(wolfID).ToData()
	wolf.Statuses = []status.Data{{ID: "faerie_fire", Link: "fire-1", With: map[string]any{status.GiverHole: "cleric-1"}}}
	before := wolf.HitPoints
	roller := &actionRoller{singles: []int{18}, pairs: [][]int{{18, 2}}, damage: [][]int{{3}}}

	out, err := resolveOn(context.Background(), &Input{Game: rulebookGame(),
		World:        actionWorld(t, 2),
		Participants: []Participant{{Monster: wolf}, {Character: actionHero()}},
		Machine: NewStrike(&StrikeInput{AttackerID: heroID, TargetID: wolfID, Definition: validMeleeDefinition(),
			Roller: roller}),
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Participation: everyoneParticipates{}, Sight: failingSight{},
			Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{}, Sheets: noSheetsAsked{},
			Driver: passDriver{}, Roller: roller, Actors: Actors,
		},
	}, newSurface(events.NewEventBus()))

	require.Error(t, err, "an unknown sight is no answer: the strike fails")
	require.Nil(t, out, "nothing comes back to be saved")
	require.Equal(t, before, wolf.HitPoints)
	require.Zero(t, roller.calls, "no die before the refusal")
}
