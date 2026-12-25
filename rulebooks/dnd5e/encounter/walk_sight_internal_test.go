// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

func TestWalkSightBareField(t *testing.T) {
	e := prefilterEncounter(t, FieldInput{Canvas: openAir(), Regions: []RegionInput{rectRegion("hall", 0, 0, 4, 4)}}, spatial.Position{})
	defer e.BeginWalkSight()()
	require.True(t, e.walkGeometry().equal(walkGeometry{}), "the first pass cannot rely on geometry changing")
	defer e.beginSightPass()()
	require.False(t, e.canvas.IsLineOfSightBlocked(e.field.cells[0], e.field.cells[1]))
	require.Len(t, e.field.walkSight.rays, 1)

	// Even a copy seeded with live pointers must shed both scopes.
	other := (&Site{field: e.field}).instanceField()
	require.Nil(t, other.sightPass)
	require.Nil(t, other.walkSight)
}

func TestWalkSightRays(t *testing.T) {
	e, _ := sightPassScene(t)
	end := e.BeginWalkSight()
	defer end()
	f := e.field
	at := func(x, y float64) spatial.Position { return f.cellAt(spatial.Position{X: x, Y: y}) }
	a, b := at(2, 3), at(4, 3)
	check := func(t *testing.T, reused bool) bool {
		t.Helper()
		done := e.beginSightPass()
		defer done()
		require.Equal(t, reused, len(f.sightPass.rays) != 0)
		got := e.canvas.IsLineOfSightBlocked(b, a)
		require.Equal(t, e.canvas.lineOfSightBlocked(b, a), got)
		require.Equal(t, got, e.canvas.IsLineOfSightBlocked(a, b))
		require.Len(t, f.sightPass.rays, 1)
		return got
	}
	require.True(t, check(t, false))
	require.Nil(t, f.sightPass)
	require.True(t, check(t, true))
	f.doorFootprints[0].state = DoorIsOpen()
	require.False(t, check(t, false))
	require.False(t, check(t, true))
	pillar := &propEntity{id: "prop|entity:@=", blocksLineOfSight: true}
	require.NoError(t, e.canvas.PlaceEntity(pillar, at(3, 3)))
	require.True(t, check(t, false))
	require.NoError(t, e.canvas.MoveEntity(pillar.id, at(8, 3)))
	require.False(t, check(t, false))
	pillar.blocksLineOfSight = false
	check(t, false)
	e.sightAreas = map[string]SightArea{"fog": {Cells: cellsWithin(e.canvas.GetGrid(), b, 5)}}
	check(t, false)
	delete(e.sightAreas, "fog")
	check(t, false)
	// Mutable placements have a fixed shape but can stand elsewhere.
	f.placed[0].holdable = true
	check(t, false)
	id := f.placed[0].id
	require.NoError(t, e.holdings.markHeld(sightPassWatchers[0], id))
	require.False(t, check(t, false))
	require.NoError(t, e.holdings.dropProp(sightPassWatchers[0], id, at(3, 3)))
	require.True(t, check(t, false))
	require.NoError(t, e.holdings.markHeld(sightPassWatchers[0], id))
	require.False(t, check(t, false))
}

func TestWalkSightBoundAndLifetime(t *testing.T) {
	e, _ := sightPassScene(t)
	f := e.field
	require.PanicsWithValue(t, "stop", func() {
		defer e.BeginWalkSight()()
		defer e.beginSightPass()()
		for _, a := range f.cells {
			for _, b := range f.cells {
				if cellBefore(a, b) {
					require.Equal(t, e.canvas.lineOfSightBlocked(a, b), e.canvas.IsLineOfSightBlocked(a, b))
				}
			}
		}
		require.Len(t, f.walkSight.rays, 4096)
		require.NotEmpty(t, f.sightPass.overflow, "larger passes still share their own uncached pairs")
		panic("stop")
	})
	require.Nil(t, f.walkSight)
	require.Nil(t, f.sightPass)
	defer e.BeginWalkSight()()
	defer e.beginSightPass()()
	require.Empty(t, f.sightPass.rays)
}
