// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monsters_test

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEveryShippedMonsterHears walks every registered constructor: a hand-built
// block that authors no Senses has a passive Perception of 0 and fails every
// hearing DC (rpg-project#569 R5), so a new constructor that forgets its senses
// fails here rather than shipping deaf. The stored value also has to survive
// the stat block's round trip, because the session reads it off the stored
// block, not off the constructor.
func TestEveryShippedMonsterHears(t *testing.T) {
	for _, ref := range monsters.Refs() {
		t.Run(ref, func(t *testing.T) {
			construct, ok := monsters.ByRef(ref)
			require.True(t, ok)
			m := construct("senses-" + ref)

			assert.Positive(t, m.PassivePerception(), "a shipped monster must author its passive Perception")

			loaded, err := monster.Load(context.Background(), m.ToData())
			require.NoError(t, err)
			assert.Equal(t, m.PassivePerception(), loaded.PassivePerception(),
				"passive Perception must survive the stored stat block")
		})
	}
}

// TestShippedMonsterPassivePerception pins each block's SRD 5.1 passive
// Perception and checks it against the block's own Wisdom: 10 + WIS modifier,
// plus the proficiency bonus where the SRD lists a Perception skill. A
// hand-typed number that disagrees with the authored WIS fails here.
func TestShippedMonsterPassivePerception(t *testing.T) {
	cases := []struct {
		ref        string
		passive    int
		perception bool // SRD lists a Perception skill
	}{
		{refs.Monsters.Skeleton().String(), 9, false},
		{refs.Monsters.Zombie().String(), 8, false},
		{refs.Monsters.SkeletonCaptain().String(), 9, false}, // not an SRD block; derived
		{refs.Monsters.Ghoul().String(), 10, false},
		{refs.Monsters.GiantRat().String(), 10, false},
		{refs.Monsters.Wolf().String(), 13, true},
		{refs.Monsters.BrownBear().String(), 13, true},
		{refs.Monsters.Bandit().String(), 10, false},
		{refs.Monsters.BanditArcher().String(), 10, false},
		{refs.Monsters.Thug().String(), 10, false},
		{refs.Monsters.Goblin().String(), 9, false},
		{refs.Monsters.GoblinBoss().String(), 9, false},
		{refs.Monsters.AnimatedArmor().String(), 6, false},
	}
	for _, tc := range cases {
		t.Run(tc.ref, func(t *testing.T) {
			construct, ok := monsters.ByRef(tc.ref)
			require.True(t, ok)
			m := construct("senses-" + tc.ref)

			assert.Equal(t, tc.passive, m.PassivePerception(), "SRD passive Perception")

			derived := 10 + m.AbilityScores().Modifier(abilities.WIS)
			if tc.perception {
				derived += m.ProficiencyBonus()
			}
			assert.Equal(t, derived, m.PassivePerception(), "passive Perception agrees with the block's WIS")
		})
	}
}

// TestEveryShippedMonsterHoldsTheSensesItsBlockLists walks every registered
// constructor: the senses its SRD 5.1 block lists are statuses it holds,
// each with its range, and read back through the rulebook as the host reads
// them: how far it sees through natural darkness, magical darkness and Fog
// Cloud ([status.ReadVeils]), and how far it perceives
// ([status.SheetRead.SightFeet] over its sheet's range). A block that lists
// no sense sees through none. A constructor added without a row here fails.
func TestEveryShippedMonsterHoldsTheSensesItsBlockLists(t *testing.T) {
	type sees struct{ darkness, magical, fog, sight int }
	darkvision := sees{darkness: 60, sight: 120}
	none := sees{sight: 120}
	want := map[string]sees{
		refs.Monsters.Skeleton().String():        darkvision,
		refs.Monsters.Zombie().String():          darkvision,
		refs.Monsters.SkeletonCaptain().String(): darkvision, // the Skeleton's, which it is built from
		refs.Monsters.Ghoul().String():           darkvision,
		refs.Monsters.GiantRat().String():        darkvision,
		refs.Monsters.Wolf().String():            none,
		refs.Monsters.BrownBear().String():       none,
		refs.Monsters.Bandit().String():          none,
		refs.Monsters.BanditArcher().String():    none,
		refs.Monsters.Thug().String():            none,
		refs.Monsters.Goblin().String():          darkvision,
		refs.Monsters.GoblinBoss().String():      darkvision,
		// blindsight 60 ft. (blind beyond this radius)
		refs.Monsters.AnimatedArmor().String(): {darkness: 60, magical: 60, fog: 60, sight: 60},
	}
	game := status.RulebookGame()
	places := map[string]status.Held{}
	for _, id := range []string{"dark", "magical", "fog"} {
		places[id] = placeHolding(t, game, id)
	}
	require.ElementsMatch(t, monsters.Refs(), keysOf(want), "every constructor has a row")
	for _, ref := range monsters.Refs() {
		t.Run(ref, func(t *testing.T) {
			construct, ok := monsters.ByRef(ref)
			require.True(t, ok)
			m := construct("senses-" + ref)
			loaded, err := monster.Load(context.Background(), m.ToData())
			require.NoError(t, err)
			held, err := game.LoadHeld(loaded.Statuses())
			require.NoError(t, err)

			veils, err := status.ReadVeils(map[string]status.Held{ref: held}, places)
			require.NoError(t, err)
			read, err := status.ReadSheet(held, status.SheetFacts{})
			require.NoError(t, err)
			got := sees{sight: read.SightFeet(loaded.SightFeet())}
			got.darkness, _ = veils.Through(ref, "dark")
			got.magical, _ = veils.Through(ref, "magical")
			got.fog, _ = veils.Through(ref, "fog")
			assert.Equal(t, want[ref], got)
		})
	}
}

// placeHolding is a place holding one veil: Fog Cloud's, or a test-only
// status obscuring natural ("dark") or magical darkness, since no rulebook
// status a place holds is either yet.
func placeHolding(t *testing.T, game *status.Game, id string) status.Held {
	t.Helper()
	veil := map[string]status.Veil{"dark": status.VeilDarkness, "magical": status.VeilMagicalDarkness}[id]
	if id == "fog" {
		given, err := game.Give(&status.GiveInput{ID: status.FogCloudID, With: map[string]any{status.LinkHole: "fog#1"}})
		require.NoError(t, err)
		return status.Held{given.Status}
	}
	return status.Held{{Name: id, Again: effects.Replace, Effects: []status.Effect{{Name: id,
		On: []effects.Subject{status.Sight}, Do: []status.Do{status.Obscures{Veil: veil}}}}}}
}

// keysOf is the keys of m.
func keysOf[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
