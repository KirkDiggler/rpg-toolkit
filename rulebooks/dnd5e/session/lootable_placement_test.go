// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const (
	lootableSite = "lootable-placement"
	fixedPlinth  = "fixed-plinth"
)

func launchLootableSite(t *testing.T) (*session.Manager, *session.AtlasOfInput) {
	t.Helper()
	raw, err := os.ReadFile("testdata/lootable-placement.yaml")
	require.NoError(t, err)
	dungeon, err := loadLootSite(string(raw), session.ItemNames())
	require.NoError(t, err)
	characters := newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	sessions := newFakeSessions()
	mgr, err := session.NewManager(&session.Config{StatusesLive: true,
		Record: session.DiscardRecord{}, Acts: session.Told(session.DiscardActs{}), Seats: newFakeSeats(),
		CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{}, Sessions: sessions,
		Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	_, err = mgr.Launch(context.Background(), &session.LaunchInput{
		Session: "sess", DungeonKey: lootableSite, Dungeon: &dungeon, Party: []string{"alice"},
	})
	require.NoError(t, err)
	lookAgainLive(t, mgr, characters, sessions, "sess")
	return mgr, &session.AtlasOfInput{Dungeon: &dungeon}
}

func placedSightingsByID(view *session.ViewOutput) map[string]session.PropSighting {
	out := make(map[string]session.PropSighting)
	for _, sighting := range view.Props {
		if sighting.Placed != nil {
			out[sighting.Placed.ID] = sighting
		}
	}
	return out
}

func placedAtlasByID(atlas *session.Atlas) map[string]session.AtlasPlacedProp {
	out := make(map[string]session.AtlasPlacedProp)
	for _, p := range atlas.Placed {
		out[p.ID] = p
	}
	return out
}

func lootableWire(t *testing.T, p session.AtlasPlacedProp) string {
	t.Helper()
	raw, err := json.Marshal(p)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	return string(fields["lootable"])
}

func TestSeenLootablePlacementIsASightingNotFixedLayout(t *testing.T) {
	mgr, authored := launchLootableSite(t)
	ctx := context.Background()
	atlas, err := mgr.Atlas(ctx, &session.AtlasInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	fixed := placedAtlasByID(atlas)
	require.Contains(t, fixed, fixedPlinth)
	view, err := mgr.View(ctx, &session.ViewInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	sightings := placedSightingsByID(view)
	require.NotContains(t, fixed, lootSword, "the sword must not be in the fixed layout")
	require.Contains(t, sightings, lootSword)
	sword := sightings[lootSword]
	require.False(t, sword.ObservedEmpty)
	require.Nil(t, sword.Prop, "this is a placed shape, not a cell prop")
	require.NotEmpty(t, sword.CurrentVia)
	require.False(t, sword.Placed.Holdable)
	require.Equal(t, "true", lootableWire(t, *sword.Placed), "the sighting offers Loot, not Hold")
	require.Equal(t, "false", lootableWire(t, fixed[fixedPlinth]))

	whole, err := mgr.AtlasOf(ctx, authored)
	require.NoError(t, err)
	placed := placedAtlasByID(whole)
	require.Contains(t, placed, lootSword)
	require.Equal(t, "true", lootableWire(t, placed[lootSword]), "the author's atlas also carries the flag")
}

func TestLootablePlacementBecomesObservedEmptyAfterLoot(t *testing.T) {
	mgr, _ := launchLootableSite(t)
	ctx := context.Background()
	_, err := mgr.Loot(ctx, &session.LootInput{Session: "sess", Member: "alice", Target: lootSword})
	require.NoError(t, err)
	view, err := mgr.View(ctx, &session.ViewInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	sightings := placedSightingsByID(view)
	require.Contains(t, sightings, lootSword, "the witness sees the sword's space become empty")
	empty := sightings[lootSword]
	require.True(t, empty.ObservedEmpty)
	require.Empty(t, empty.Placed.Cells)
	require.Zero(t, empty.Placed.Placement)
}

func TestNeverSeeingTheLootablePlacementTellsTheMemberNothing(t *testing.T) {
	mgr, _ := launchLootableSite(t)
	ctx := context.Background()
	// Bob joins directly behind the wall and never crosses it.
	_, err := mgr.Join(ctx, &session.JoinInput{Session: "sess", Member: "bob", Position: spatial.Position{Y: 2}})
	require.NoError(t, err)

	assertNoSword := func() {
		atlas, atlasErr := mgr.Atlas(ctx, &session.AtlasInput{Session: "sess", Member: "bob"})
		require.NoError(t, atlasErr)
		view, viewErr := mgr.View(ctx, &session.ViewInput{Session: "sess", Member: "bob"})
		require.NoError(t, viewErr)
		require.NotContains(t, view.VisibleCells, spatial.Position{X: -1}, "the wall keeps the sword's cell out of sight")
		require.NotContains(t, placedSightingsByID(view), lootSword, "no testimony about an unseen item, even empty space")
		require.NotContains(t, placedAtlasByID(atlas), lootSword, "no disclosure through fixed layout either")
	}
	assertNoSword()
	// The negative assertion is about a live observation being withheld,
	// not about a room in which nobody is told that the sword exists.
	alice, err := mgr.View(ctx, &session.ViewInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Contains(t, placedSightingsByID(alice), lootSword, "Alice is told what Bob is not")
	_, err = mgr.Loot(ctx, &session.LootInput{Session: "sess", Member: "alice", Target: lootSword})
	require.NoError(t, err)
	assertNoSword()
}
