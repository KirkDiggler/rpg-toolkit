// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const maxWalkRays = 4096

type walkSight struct {
	geometry walkGeometry
	rays     map[[2]spatial.Position]bool
}

// BeginWalkSight lets consecutive sight passes reuse raw obstruction answers
// during one uninterrupted walk. Defer the returned function in the walk
// itself, so a pause, pace boundary or refusal ends reuse before resumption.
// This does not cache what any observer can see or what they learn.
func (e *Encounter) BeginWalkSight() func() {
	f := e.field
	w := &walkSight{}
	f.walkSight = w
	return func() {
		if f.walkSight == w {
			f.walkSight = nil
		}
	}
}

func (e *Encounter) beginSightPass() func() {
	f := e.field
	if f.walkSight == nil || f.sightPass != nil {
		return f.beginSightPass()
	}
	w := f.walkSight
	now := e.walkGeometry()
	if w.rays == nil || !now.equal(w.geometry) {
		w.geometry = now
		w.rays = make(map[[2]spatial.Position]bool)
	}
	end := f.beginSightPass()
	f.sightPass.rays = w.rays
	f.sightPass.entityOpaque = now.opaque
	return end
}

// A field fixes the floor, void, grid, walls and the shapes and ordering of
// doors and placements. Compare the variable inputs to canvasSightObstructions
// directly, not a digest of delimited IDs. Areas conservatively end reuse too;
// observer reach, concealment and testimony still run on every pass.
type walkGeometry struct {
	doors  []bool
	placed map[PropID]spatial.Point
	opaque map[spatial.Position]bool
	areas  map[string]SightArea
}

func (g walkGeometry) equal(other walkGeometry) bool {
	return slices.Equal(g.doors, other.doors) && maps.Equal(g.placed, other.placed) &&
		maps.Equal(g.opaque, other.opaque) && maps.EqualFunc(g.areas, other.areas, sameSightArea)
}

func (e *Encounter) walkGeometry() walkGeometry {
	g := walkGeometry{
		doors:  make([]bool, len(e.doors)),
		placed: make(map[PropID]spatial.Point),
		opaque: e.canvas.opaqueCells(),
		areas:  maps.Clone(e.sightAreas),
	}
	for i, d := range e.doors {
		g.doors[i] = d.blocks()
	}
	fold := e.field.placedNow()
	for i := range e.field.placed {
		p := &e.field.placed[i]
		if p.mutable() && p.blocksLineOfSight {
			if pose, stands := fold.stands(p); stands {
				g.placed[p.id] = pose.Origin
			}
		}
	}
	return g
}
