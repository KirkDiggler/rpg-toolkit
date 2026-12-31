// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// long_rest_exhaustion_test.go is the long rest's order through the
// session's doors (rpg-project#2048; resolution v0.117.16): the rest ends
// what it ends, hears what passes and what finishes, and THEN recovers. So
// the exhaustion a frenzy gives as the rest ends its rage is recovered by
// the same rest, and a plain rest drains one level. The long rest a session
// runs is a sheet's first admission to a run (a launch here).

// exhaustedSheet is the level-3 Berserker's stored sheet after her rage
// ended and gave her exhaustion: the held copy as the rules wrote it.
func exhaustedSheet(t *testing.T) status.Data {
	t.Helper()
	scene := berserkerScene(t)
	frenzy(t, scene)
	roundBackToAlice(t, scene)
	roundBackToAlice(t, scene)
	held, ok := status.Find(storedSheet(t, scene.characters, "alice").Statuses, string(refs.Statuses.Exhaustion().ID))
	require.True(t, ok, "her rage's end exhausted her")
	return held
}

// withExhaustion is sheet holding exhaustion at level, or none at 0: the
// copy her rage's end wrote, at that level.
func withExhaustion(t *testing.T, sheet *character.Data, held status.Data, level int) *character.Data {
	t.Helper()
	sheet.Statuses = slices.DeleteFunc(sheet.Statuses, func(d status.Data) bool { return d.ID == held.ID })
	if level > 0 {
		copied := held
		copied.Have = map[string]int{status.ExhaustionLevel: level}
		sheet.Statuses = append(sheet.Statuses, copied)
	}
	return sheet
}

// exhaustionAfterFirstRest is alice's exhaustion level once a run admits
// sheet (its first long rest), 0 for none.
func exhaustionAfterFirstRest(t *testing.T, sheet *character.Data) int {
	t.Helper()
	scene := newActivationEventScene(t, sheet, armedFighter("bob"))
	held, ok := status.Find(storedSheet(t, scene.characters, "alice").Statuses, string(refs.Statuses.Exhaustion().ID))
	if !ok {
		return 0
	}
	return held.Have[status.ExhaustionLevel]
}

// TestAPlainLongRestDrainsOneExhaustionLevel: a sheet not frenzied comes to
// a run holding exhaustion; its first rest drains one level, and at one
// the copy ends.
func TestAPlainLongRestDrainsOneExhaustionLevel(t *testing.T) {
	held := exhaustedSheet(t)
	for _, level := range []int{1, 2, 3} {
		t.Run(fmt.Sprintf("from %d", level), func(t *testing.T) {
			sheet := withExhaustion(t, berserkerAtThree(t, "alice"), held, level)
			require.Equal(t, level-1, exhaustionAfterFirstRest(t, sheet))
		})
	}
}

// TestAFrenziedLongRestLeavesExhaustionWhereItWas: a sheet that left a run
// frenzied comes to its next; the rest ends the rage, the frenzy's end
// gives one level, and the same rest recovers it: the level stays where it
// was. Only 0 tells the order from the one before it (recover, then the
// frenzy's giving lands): at 1 and 2 both orders net the same, and at 0 the
// old order left her at 1 (red at resolution v0.117.14).
func TestAFrenziedLongRestLeavesExhaustionWhereItWas(t *testing.T) {
	held := exhaustedSheet(t)
	first := berserkerScene(t)
	frenzy(t, first)
	frenzied := storedSheet(t, first.characters, "alice")
	for _, level := range []int{0, 1, 2} {
		t.Run(fmt.Sprintf("at %d", level), func(t *testing.T) {
			sheet := withExhaustion(t, cloneSheet(t, frenzied), held, level)
			_, isFrenzied := status.Find(sheet.Statuses, string(refs.Statuses.Frenzied().ID))
			require.True(t, isFrenzied)
			require.Equal(t, level, exhaustionAfterFirstRest(t, sheet))
		})
	}
}

// cloneSheet is a deep copy of sheet, by its JSON.
func cloneSheet(t *testing.T, sheet *character.Data) *character.Data {
	t.Helper()
	raw, err := json.Marshal(sheet)
	require.NoError(t, err)
	var out character.Data
	require.NoError(t, json.Unmarshal(raw, &out))
	return &out
}
