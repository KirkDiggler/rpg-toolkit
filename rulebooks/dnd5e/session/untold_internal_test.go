// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// A cast's recipient its caster does not perceive is untold
// (rpg-project#1949, ruling 22a): resolution says so on the target
// (CastTargetOutcome.Unperceived) and castOutcome carries it as the
// encounter's CastTargetResult.Untold, so the cast beat neither names nor
// counts it and its save is told to it alone.
//
// NOT A RUN THROUGH Cast, AND WHY: no content at these pins makes a recipient
// unperceived. Unperceived is set only for a cast that declares `affects`
// (resolution's statusAffects), and no shipped spell declares it; Turn
// Undead, the cast that will, is not yet a feature (the rulebook ships only
// its turned status). So this drives the one seam session owns, castOutcome,
// into the real encounter's RecordCast on a launched fight, and reads the
// caster's own story.

// hiddenSkeletonCast is a cast whose one recipient, the skeleton, failed a
// Wisdom save the caster did not see it make.
func hiddenSkeletonCast(unperceived bool) resolution.CastOutcome {
	return resolution.CastOutcome{
		Spell: *refs.Spells.Bane(), CasterID: "fighter",
		Targets: []resolution.CastTargetOutcome{{
			TargetID:    "skel-1",
			Unperceived: unperceived,
			Save: &resolution.ContestOutcome{
				Ability: abilities.WIS, DC: 13,
				Save: resolution.SaveOutcome{Result: &saves.SavingThrowResult{
					Roll: 4, Total: 3, Calculation: recordedStrikeCalculation(4, -1),
				}},
			},
		}},
	}
}

func TestAnUnperceivedRecipientIsCarriedUntold(t *testing.T) {
	spell := SpellRef{Ref: refs.Spells.Bane().String(), Name: "Bane"}

	targets, _, err := castOutcome(hiddenSkeletonCast(true), "fighter", spell)
	require.NoError(t, err)
	require.Len(t, targets, 1)
	require.True(t, targets[0].Untold)
	require.NotNil(t, targets[0].Save, "its save still lands, told to it alone")

	targets, _, err = castOutcome(hiddenSkeletonCast(false), "fighter", spell)
	require.NoError(t, err)
	require.False(t, targets[0].Untold, "a recipient she perceives is told")
}

// TestTheCastersStoryDoesNotNameWhatSheCannotPerceive: recorded on a real
// fight, the caster's story from the cast on does not name the skeleton, its
// save or its fate.
func TestTheCastersStoryDoesNotNameWhatSheCannotPerceive(t *testing.T) {
	spell := SpellRef{Ref: refs.Spells.Bane().String(), Name: "Bane"}
	f := newNPCPaysFixture(t, "skel-1", refs.Monsters.Skeleton().String())
	before := f.storyLen(t)

	targets, _, err := castOutcome(hiddenSkeletonCast(true), "fighter", spell)
	require.NoError(t, err)
	_, err = f.scope.enc.RecordCast(&encounter.RecordCastInput{
		Actor: "fighter", Spell: encounter.SpellIdentity{Ref: spell.Ref, Name: spell.Name}, Targets: targets,
	})
	require.NoError(t, err)

	story, err := f.scope.enc.Story(&encounter.StoryInput{Audience: "fighter"})
	require.NoError(t, err)
	require.Greater(t, len(story), before, "the cast is told to its caster")
	for _, entry := range story[before:] {
		var fields map[string]any
		require.NoError(t, json.Unmarshal(entry.Payload, &fields))
		require.False(t, strings.Contains(string(entry.Payload), "skel-1"),
			"the caster is not told of what she cannot perceive: %s", entry.Payload)
	}

	theirs, err := f.scope.enc.Story(&encounter.StoryInput{Audience: "skel-1"})
	require.NoError(t, err)
	saved := false
	for _, entry := range theirs {
		saved = saved || strings.Contains(string(entry.Payload), `"saver":"skel-1"`)
	}
	require.True(t, saved, "the skeleton is told its own save")
}
