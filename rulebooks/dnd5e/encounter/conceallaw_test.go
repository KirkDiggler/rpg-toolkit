// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// conceallaw_test.go pins the projection and refusal laws of wave 1b
// (rpg-toolkit#1371) — the never-authored yardstick, the masquerade wall
// and its height, presence piercing, the still-hidden-neighbour boundary,
// the probe law, the move law, and the unlock's applied route. The fixture
// is conceal_test.go's.
type ConcealLawSuite struct {
	suite.Suite

	witness *scriptedWitness
}

func TestConcealLawSuite(t *testing.T) {
	suite.Run(t, new(ConcealLawSuite))
}

func (s *ConcealLawSuite) SetupTest() {
	s.witness = &scriptedWitness{perceivers: map[encounter.DoorID][]encounter.MemberID{}}
}

func (s *ConcealLawSuite) open(resolver encounter.CheckResolver, inVault bool) *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   concealField(),
		Members: partyMembers(inVault),
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			CheckResolver: resolver,
			Witness:       s.witness,
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// openTwin builds the honestly-authored twin — same cast, no secrets —
// whose Atlas is what a non-knower's AtlasFor must equal.
func (s *ConcealLawSuite) openTwin() *encounter.Encounter {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   twinField(),
		Members: partyMembers(false),
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)
	return enc
}

// TestANonKnowersAtlasIsAnHonestlyAuthoredTwin is the whole absence law in
// one pin: a non-knower's member-scoped atlas equals the Atlas of a dungeon
// HONESTLY AUTHORED as what they believe — no vault (cells, region, props,
// doorways, all gone), no doors, and a real wall at the veil-door's crossing
// whose height is the surrounding run's own authored 2.0, because a mask at
// any other height would be a visible notch exactly where the secret is.
//
// Boundaries alone are no longer struct-for-struct against the twin
// (rpg-toolkit#1419): a WallInput cannot be authored with an off-floor
// endpoint, so the twin has nowhere to hang the annex's real far wall — but
// an honestly authored dungeon would still have walled the room that IS
// there. The expected addition — the annex|vault seam's real authored
// walls — is pulled from the FULL (unscoped) atlas rather than hand-counted:
// seamWallRows emits hex diagonals as well as the straight seam, so the
// exact count is not obvious by inspection. Everything else is still
// COMPUTED by authoring the twin, not echoed from the projection.
func (s *ConcealLawSuite) TestANonKnowersAtlasIsAnHonestlyAuthoredTwin() {
	enc := s.open(findsNothing{}, false)
	// Compare the same observer, including ordinary room discovery, on both
	// sides of the never-authored test. Buddy occupies the vault's neighbour.
	scoped, err := enc.AtlasFor(buddy)
	s.Require().NoError(err)

	twin, err := s.openTwin().AtlasFor(buddy)
	s.Require().NoError(err)

	s.Equal(twin.Cells, scoped.Cells, "cells byte-identical to never-authored")
	s.Equal(twin.Regions, scoped.Regions, "regions byte-identical to never-authored")
	s.Equal(twin.Props, scoped.Props, "props byte-identical to never-authored")
	s.Equal(twin.Doorways, scoped.Doorways, "doorways byte-identical to never-authored")

	full, err := enc.Atlas()
	s.Require().NoError(err)
	vaultMask, present := hasBoundary(scoped, spatial.Position{X: 8, Y: concealRow}, spatial.Position{X: 9, Y: concealRow})
	s.Require().True(present, "the vault-door's crossing reads as wall too — bare or authored, hidden space gets one")
	s.Equal(0.0, vaultMask.Height, "no authored run at non-default height borders this seam, so standard height")
	s.True(vaultMask.BlocksMovement)
	s.True(vaultMask.BlocksLineOfSight)

	expected := append(append([]encounter.AtlasBoundary(nil), twin.Boundaries...), vaultFrontier(full)...)
	expected = append(expected, vaultMask)
	s.ElementsMatch(expected, scoped.Boundaries,
		"every twin wall, plus the annex|vault seam's real authored walls now presented instead of dropped, plus the vault-door's own mask")

	mask, present := hasBoundary(scoped, spatial.Position{X: 4, Y: concealRow}, spatial.Position{X: 5, Y: concealRow})
	s.Require().True(present, "the veil-door's crossing reads as wall, not hole")
	s.Equal(seamHeight, mask.Height, "at the neighbouring authored run's height")
	s.True(mask.BlocksMovement)
	s.True(mask.BlocksLineOfSight)
}

// TestPresencePiercesFromFrameOne: a member standing on a concealment's
// floor perceives it from the first frame — their atlas carries it and
// their story opens with the reveal — while everyone outside stays blind.
//
// THE DOOR ARRIVES WITH THE ROOM NOW (rpg-project#490, R1). It used to be a
// separate, still-unfound knowledge moment for the occupant; a concealment
// is one noun, so standing inside the vault is knowing its door too. What
// the occupant STILL does not have is the OTHER secret — the veil-door's own
// cell-less concealment, masked as wall in their geometry.
func (s *ConcealLawSuite) TestPresencePiercesFromFrameOne() {
	enc := s.open(findsNothing{}, true)

	reveals := s.beatsForLaw(enc, lurker, encounter.BeatConcealmentRevealed)
	s.Require().Len(reveals, 1, "the occupant's story opens with the reveal")
	s.Equal(vaultConceal, reveals[0]["concealment"])

	atlas, err := enc.AtlasFor(lurker)
	s.Require().NoError(err)
	holdsVault := false
	for _, r := range atlas.Regions {
		if r.ID == vaultRegion {
			holdsVault = true
		}
	}
	s.True(holdsVault, "the occupant's atlas carries the vault")

	doors, err := enc.DoorsFor(lurker)
	s.Require().NoError(err)
	s.True(doorsListed(doors, vaultDoor), "occupying the room IS knowing its door — one noun, one moment")
	s.False(doorsListed(doors, veilDoor), "while the OTHER secret, which they are not standing in, stays hidden")
	_, masked := hasBoundary(atlas, spatial.Position{X: 4, Y: concealRow}, spatial.Position{X: 5, Y: concealRow})
	s.False(masked, "the remote veil-door is wholly outside the occupant's discovered layout")

	// THE BEAT IS THE ATLAS'S OWN PATCH (PR #1373 review, Minor 1): its
	// boundary list equals, entry for entry, what the occupant's AtlasFor
	// answers at the vault's cells. Expected computed from the atlas,
	// decoded side normalized through the same JSON both travel as.
	vaultCells := map[string]bool{}
	for col := 9; col < 12; col++ {
		for row := 0; row < 8; row++ {
			c := cellAt(col, row)
			vaultCells[posKey(c.X, c.Y)] = true
		}
	}
	expected := make([]map[string]any, 0)
	for _, b := range atlas.Boundaries {
		if !vaultCells[posKey(b.From.X, b.From.Y)] && !vaultCells[posKey(b.To.X, b.To.Y)] {
			continue
		}
		expected = append(expected, map[string]any{
			"from":                 map[string]any{"x": b.From.X, "y": b.From.Y},
			"to":                   map[string]any{"x": b.To.X, "y": b.To.Y},
			"blocks_movement":      b.BlocksMovement,
			"blocks_line_of_sight": b.BlocksLineOfSight,
			"height":               b.Height,
		})
	}
	decoded, ok := reveals[0]["boundaries"].([]any)
	s.Require().True(ok)
	got := make([]map[string]any, 0, len(decoded))
	for _, b := range decoded {
		got = append(got, b.(map[string]any))
	}
	s.Require().ElementsMatch(expected, got,
		"the reveal beat and the member-scoped atlas answer with the same boundaries — mask included")
	outsiderAtlas, err := enc.AtlasFor(seeker)
	s.Require().NoError(err)
	for _, r := range outsiderAtlas.Regions {
		s.Require().NotEqual(encounter.RegionID(vaultRegion), r.ID, "everyone outside begins blind")
	}
}

// TestABoundaryWithAStillHiddenNeighbourPresentsAsAnOrdinaryWall revises
// the Wave 1b interpretation pin this test used to carry — that the shared
// wall stayed withheld — for rpg-toolkit#1419: reveal is still the
// member-scoped answer, not a literal every-touching-boundary sweep, but
// the yardstick that answer obeys now governs SPACE AND CONTENTS only. Two
// concealed rooms share a wall; knowing one must not disclose the OTHER's
// cells, region entry or any deeper structure, but the wall itself is
// ordinary — a real, authored boundary of the room the occupant DOES
// know — and "a wall is a wall is a wall" draws no exception for which side
// of it is still secret. It presents in the atlas AND rides the region
// reveal's own beat, exactly like every other border wall of the revealed
// room.
func (s *ConcealLawSuite) TestABoundaryWithAStillHiddenNeighbourPresentsAsAnOrdinaryWall() {
	inner := core.EntityID("inner")
	field := encounter.FieldInput{
		Canvas: pointyCanvas(),
		Regions: []encounter.RegionInput{
			rectRegion("antechamber", 0, 0, 3, 4),
			rectRegion("crypt-a", 3, 0, 3, 4),
			rectRegion("crypt-b", 6, 0, 3, 4),
		},
		// The antechamber|crypt-a seam is walled except the door row; the
		// crypt-a|crypt-b seam is FULLY walled — a crossing wholly inside
		// hidden space is nobody's business but the author's.
		Walls: append(seamWallExcept(2, 4, 1), seamWallRows(5, 0, 4)...),
		Doors: []encounter.DoorInput{{
			ID: "crypt-door", Edges: doorEdgesAcross(2, 1), State: encounter.DoorIsClosed(),
		}},
		// TWO SECRETS SHARING A WALL, each its own noun: crypt-a holds the
		// door into it, crypt-b holds nothing but its own floor.
		Concealments: []encounter.ConcealmentInput{
			{ID: "crypt-a", Checks: vaultFind(), Cells: rectCells(3, 0, 3, 4),
				Doors: []encounter.DoorID{"crypt-door"}},
			{ID: "crypt-b", Checks: vaultFind(), Cells: rectCells(6, 0, 3, 4)},
		},
	}

	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: field,
		Members: []encounter.MemberInput{
			{ID: seeker, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 1}},
			{ID: inner, Kind: encounter.KindPlayer, Position: spatial.Position{X: 4, Y: 1}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			CheckResolver: findsNothing{},
			Witness:       s.witness,
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	// Presence pierced crypt-a for its occupant; crypt-b stays hidden.
	atlas, err := enc.AtlasFor(inner)
	s.Require().NoError(err)
	holdsA, holdsB := false, false
	for _, r := range atlas.Regions {
		holdsA = holdsA || r.ID == "crypt-a"
		holdsB = holdsB || r.ID == "crypt-b"
	}
	s.True(holdsA, "the occupant knows their own room")
	s.False(holdsB, "and nothing about the neighbour")

	shared, present := hasBoundary(atlas, spatial.Position{X: 5, Y: 1}, spatial.Position{X: 6, Y: 1})
	s.Require().True(present, "the shared wall now presents — it borders inner's own known room, ordinary as any other wall")
	s.True(shared.BlocksMovement)
	s.True(shared.BlocksLineOfSight)
	_, present = hasBoundary(atlas, spatial.Position{X: 2, Y: 0}, spatial.Position{X: 3, Y: 0})
	s.True(present, "while the revealed room's other border walls arrive")

	// And the reveal's own beat carries the same frontier wall — it touches
	// crypt-a, the space being revealed — but nothing deeper: no boundary on
	// the beat has BOTH endpoints inside the still-hidden neighbour, which
	// would mean crypt-b's own interior structure leaked.
	reveals := s.beatsForLaw(enc, inner, encounter.BeatConcealmentRevealed)
	s.Require().Len(reveals, 1)
	cryptBCells := map[string]bool{}
	for col := 6; col < 9; col++ {
		for row := 0; row < 4; row++ {
			c := cellAt(col, row)
			cryptBCells[posKey(c.X, c.Y)] = true
		}
	}
	boundaries, ok := reveals[0]["boundaries"].([]any)
	s.Require().True(ok)
	s.Require().NotEmpty(boundaries, "the reveal carries the room's boundaries")
	sawSharedWall := false
	for _, b := range boundaries {
		bd := b.(map[string]any)
		from := bd["from"].(map[string]any)
		to := bd["to"].(map[string]any)
		fromHidden := cryptBCells[posKey(from["x"].(float64), from["y"].(float64))]
		toHidden := cryptBCells[posKey(to["x"].(float64), to["y"].(float64))]
		s.Require().False(fromHidden && toHidden,
			"no boundary on the beat lies wholly inside the still-hidden neighbour")
		if fromHidden || toHidden {
			sawSharedWall = true
		}
	}
	s.True(sawSharedWall, "the shared frontier wall rides the beat too — it borders inner's own newly-known room")
}

// TestABareVisibleHiddenAdjacencyPresentsAsAnOrdinaryWall covers the other
// half of the rpg-toolkit#1419 rule that the still-hidden-neighbour scene
// above does not reach: a visible/hidden crossing with NOTHING authored on
// it at all — no wall, no door, the honestly bare seam a step is still
// refused across. Every crossing in this suite's main fixture touching
// hidden space is either a wall or a door, so this scene authors its own: a
// concealed region reachable only through a seam that is PART raised
// authored wall, part bare gap.
//
// The seam is mixed, not uniformly bare, deliberately (rpg-toolkit#1419
// review, C1): a fixture with no wall anywhere near the seam cannot tell a
// synthesized wall that calls maskHeight from one that forgot to —
// maskHeight falls back to 0 with no wall to inherit from either way, so a
// bare-everywhere fixture passes whether or not the height call is even
// there. One raised wall standing across the seam is enough to make the two
// paths disagree: with the height call, the bare row reads as a
// continuation of the same wall; without it, the bare row would be a
// standard-height notch exactly where the secret room borders it — the
// very tell this rule exists to remove.
//
// WHAT "THE NEIGHBOURING RUN" MEANS NOW (rpg-project#360): the wall's own
// line, authored as a segment standing on both rows of the seam, rather
// than a run reconstructed from the crossings of the same region pair. The
// crossing list still walls row 0 only — that is what makes row 1 the bare
// adjacency this scene is about — while the raised wall the author drew
// visibly stands across both.
func (s *ConcealLawSuite) TestABareVisibleHiddenAdjacencyPresentsAsAnOrdinaryWall() {
	watcher := core.EntityID("watcher")
	field := encounter.FieldInput{
		Canvas: pointyCanvas(),
		Regions: []encounter.RegionInput{
			rectRegion("foyer", 0, 0, 3, 2),
			rectRegion("den", 3, 0, 3, 2),
		},
		// Row 0 carries a raised authored wall (height 3); row 1 is a bare,
		// unauthored gap — nothing stops a step there but the region still
		// hides behind it. The bare row's synthesized wall must inherit the
		// raised wall's height to read as a continuation of it.
		Walls: withHeight([]encounter.WallInput{wall(2, 0, 3, 0)}, 3),
		// The line the author drew: the quarter line between columns 2 and
		// 3, standing on [3,0] and [2,1] — so the wall the mask inherits
		// from is the one that physically stands on the bare crossing's own
		// cell, not the nearest wall of the same region pair.
		Segments: []encounter.SegmentInput{{
			Name:   "the seam",
			From:   encounter.AxialPointF{Q: 3, R: -0.5},
			To:     encounter.AxialPointF{Q: 2, R: 1.5},
			Height: 3,
			Footprint: []spatial.Position{
				{X: 3, Y: 0}, {X: 2, Y: 1},
			},
		}},
		Concealments: []encounter.ConcealmentInput{
			{ID: "den", Checks: vaultFind(), Cells: rectCells(3, 0, 3, 2)},
		},
	}

	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: field,
		Members: []encounter.MemberInput{
			{ID: watcher, Kind: encounter.KindPlayer, Position: spatial.Position{X: 1, Y: 0}},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			CheckResolver: findsNothing{},
			Witness:       s.witness,
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	atlas, err := enc.AtlasFor(watcher)
	s.Require().NoError(err)

	authoredWall, present := hasBoundary(atlas, spatial.Position{X: 2, Y: 0}, spatial.Position{X: 3, Y: 0})
	s.Require().True(present, "the raised authored wall presents — one endpoint hidden, not dropped")
	s.Equal(3.0, authoredWall.Height, "its own authored height, unchanged")

	mask, present := hasBoundary(atlas, spatial.Position{X: 2, Y: 1}, spatial.Position{X: 3, Y: 1})
	s.Require().True(present, "the bare seam still reads as wall — nothing authored there is not the same as nothing there")
	s.Equal(3.0, mask.Height,
		"the SAME neighbouring run's height as the authored wall one row over — a standard-height patch here would be a notch exactly where the secret room borders it")
	s.True(mask.BlocksMovement)
	s.True(mask.BlocksLineOfSight)

	for _, r := range atlas.Regions {
		s.Require().NotEqual(encounter.RegionID("den"), r.ID, "the room behind the seam still hides — only the boundary changed")
	}
}

// TestAProbedConcealedDoorAnswersNotFound — the probe law: everywhere a
// door id is spoken, a hidden door the actor has not found answers
// byte-identically to a door that does not exist. Never a locked/closed/DC-naming refusal, which
// would confirm existence to a guessed id. A knower gets the door's real
// answers back.
func (s *ConcealLawSuite) TestAProbedConcealedDoorAnswersNotFound() {
	enc := s.open(findsNothing{}, false)

	swap := func(err error) string {
		return strings.ReplaceAll(err.Error(), "no-such-door", veilDoor)
	}

	s.Run("open", func() {
		_, probed := enc.OpenDoor(&encounter.OpenDoorInput{Door: veilDoor, Actor: buddy})
		s.Require().ErrorIs(probed, encounter.ErrNoDoor)
		_, ghost := enc.OpenDoor(&encounter.OpenDoorInput{Door: "no-such-door", Actor: buddy})
		s.Equal(swap(ghost), probed.Error())
	})
	s.Run("unlock", func() {
		_, probed := enc.Unlock(&encounter.UnlockInput{Door: veilDoor, Actor: buddy, Beaten: true})
		s.Require().ErrorIs(probed, encounter.ErrNoDoor)
		_, ghost := enc.Unlock(&encounter.UnlockInput{Door: "no-such-door", Actor: buddy, Beaten: true})
		s.Equal(swap(ghost), probed.Error())
	})
	s.Run("close", func() {
		_, probed := enc.CloseDoor(&encounter.CloseDoorInput{Door: veilDoor, Actor: buddy})
		s.Require().ErrorIs(probed, encounter.ErrNoDoor)
		_, ghost := enc.CloseDoor(&encounter.CloseDoorInput{Door: "no-such-door", Actor: buddy})
		s.Equal(swap(ghost), probed.Error())
	})

	s.Run("a knower gets the real door", func() {
		err := encounter.ExportedFind(enc, seeker, veilConceal)
		s.Require().NoError(err)
		// Up to the door first: a door opens only from within reach of it
		// (rpg-toolkit#1856), and what this scene is about is the answer a
		// knower gets, not how far they stood.
		_, err = enc.Step(&encounter.StepInput{Member: seeker, To: cellAt(4, concealRow)})
		s.Require().NoError(err)
		_, err = enc.OpenDoor(&encounter.OpenDoorInput{Door: veilDoor, Actor: seeker})
		s.Require().NoError(err, "found, the door answers as itself")
	})
}

// TestAMoveRefusedAtAConcealedCrossingRefusesLikeAWall — the move law: the
// refusal is byte-identical to the honestly-authored twin's wall at the
// same crossing, computed by making that exact step in the twin. Found,
// the same step refuses by the door's own name instead.
func (s *ConcealLawSuite) TestAMoveRefusedAtAConcealedCrossingRefusesLikeAWall() {
	enc := s.open(findsNothing{}, false)
	twin := s.openTwin()

	// Walk to the door's near cell in both worlds, then push on the secret.
	for _, e := range []*encounter.Encounter{enc, twin} {
		_, err := e.Step(&encounter.StepInput{Member: seeker, To: cellAt(4, concealRow)})
		s.Require().NoError(err)
	}

	_, refused := enc.Step(&encounter.StepInput{Member: seeker, To: cellAt(5, concealRow)})
	s.Require().Error(refused)
	s.Require().ErrorIs(refused, encounter.ErrBadPlacement, "the ordinary no-crossing refusal")
	s.Require().NotErrorIs(refused, encounter.ErrDoorShut, "never the door's own sentence")
	s.NotContains(refused.Error(), veilDoor, "and never its name")

	_, walled := twin.Step(&encounter.StepInput{Member: seeker, To: cellAt(5, concealRow)})
	s.Require().Error(walled)
	s.Equal(walled.Error(), refused.Error(), "byte-identical to the twin's authored wall")

	// Found, the door answers as itself.
	err := encounter.ExportedFind(enc, seeker, veilConceal)
	s.Require().NoError(err)
	_, named := enc.Step(&encounter.StepInput{Member: seeker, To: cellAt(5, concealRow)})
	s.Require().ErrorIs(named, encounter.ErrDoorShut)
	s.Contains(named.Error(), veilDoor, "a knower is told what stopped them")
}

// TestUnlockCarriesTheAppliedRoute — the applied-route half of the
// multi-approach ruling arriving at Unlock: the input names the one route
// the resolver applied, it must be an authored one, and the beat carries
// its DC so the story can say "17 vs DC 12" for the route actually faced.
func (s *ConcealLawSuite) TestUnlockCarriesTheAppliedRoute() {
	routes := []encounter.CheckApproach{
		{Ability: "str", DC: 15},
		{Ability: "dex", Tool: "dnd5e:tools:thieves-tools", DC: 12},
	}
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field: doorField(3, encounter.DoorIsLocked(encounter.Lock{Approaches: routes}), "two-way-lock", 1),
		Members: []encounter.MemberInput{
			{ID: nessa, Kind: encounter.KindPlayer, Position: nessaCell},
			{ID: orin, Kind: encounter.KindPlayer, Position: orinCell},
		},
		Endings: []encounter.EndingInput{{Key: "withdrawn", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Sight:         everyoneSeesTheWholeMap{},
			Equipment:     encounter.UnobservedEquipment{},
			HeldStatuses:  encounter.UnobservedEquipment{},
			Sheets:        zeroSheets{},
			Participation: everyoneStanding{},
			Initiative:    orderAsGiven{},
			Driver:        passDriver{},
			Actors: encounter.Actors{
				Striker:   passStriker{},
				Mover:     quietMover{},
				Announcer: quietAnnouncer{},
			},
		},
	})
	s.Require().NoError(err)

	_, err = enc.Unlock(&encounter.UnlockInput{
		Door: "two-way-lock", Actor: nessa, Beaten: true, Total: 14,
		Applied: encounter.CheckApproach{Ability: "wis", DC: 10},
	})
	s.Require().ErrorIs(err, encounter.ErrBadDoor, "a route the lock does not list is refused")

	out, err := enc.Unlock(&encounter.UnlockInput{
		Door: "two-way-lock", Actor: nessa, Beaten: true, Total: 14, Applied: routes[1],
	})
	s.Require().NoError(err)
	s.Equal(routes[1], out.Applied, "the answer names the route taken")
	s.Equal(routes, out.Approaches, "beside the whole authored list")

	beats := s.beatsForLaw(enc, nessa, "door")
	s.Require().NotEmpty(beats)
	last := beats[len(beats)-1]
	s.Equal(float64(routes[1].DC), last["dc"], "the beat carries the APPLIED route's DC")
	applied, ok := last["applied"].(map[string]any)
	s.Require().True(ok)
	s.Equal("dex", applied["ability"])
}

// movedBeatsAt reads one member's story down to the moved beats that landed
// on a given cell, for the frontier-stop scenes.
func (s *ConcealLawSuite) movedBeatsAt(enc *encounter.Encounter, member core.EntityID, cell spatial.Position) int {
	count := 0
	for _, beat := range s.beatsForLaw(enc, member, "moved") {
		pos, ok := beat["position"].(map[string]any)
		if !ok {
			continue
		}
		if pos["x"] == cell.X && pos["y"] == cell.Y {
			count++
		}
	}
	return count
}

// TestAStepInsideAHiddenRoomStopsAtTheFrontier — the ruled frontier stop
// (rpg-project#351, second round): a step whose destination lies inside a
// concealed region is not delivered to a recipient the region has not been
// revealed to. The mover keeps their own trail; a stranger's story simply
// shows no steps; a member who gains the reveal later starts receiving
// ordinary updates from then on, with the hidden trail never backfilled.
func (s *ConcealLawSuite) TestAStepInsideAHiddenRoomStopsAtTheFrontier() {
	enc := s.open(findsNothing{}, true)

	first := cellAt(9, concealRow)
	_, err := enc.Step(&encounter.StepInput{Member: lurker, To: first})
	s.Require().NoError(err)

	s.Equal(1, s.movedBeatsAt(enc, lurker, first), "the mover keeps their own trail")
	s.Zero(s.movedBeatsAt(enc, seeker, first), "a stranger's story shows no step inside the hidden room")
	s.Zero(s.movedBeatsAt(enc, loner, first), "no matter who the stranger is")

	// Buddy gains the reveal — finds the door by search, perceives it open
	// — and ordinary updates resume for them alone, without backfill.
	err = encounter.ExportedFind(enc, buddy, veilConceal, vaultConceal)
	s.Require().NoError(err)
	// Up to the door first (rpg-toolkit#1856): reach is not what this scene
	// is about, and the annex side of the seam is where a hand has to be.
	_, err = enc.Step(&encounter.StepInput{Member: buddy, To: cellAt(7, concealRow)})
	s.Require().NoError(err)
	s.witness.perceivers[vaultDoor] = []encounter.MemberID{buddy}
	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Door: vaultDoor, Actor: buddy})
	s.Require().NoError(err)

	second := cellAt(10, concealRow)
	_, err = enc.Step(&encounter.StepInput{Member: lurker, To: second})
	s.Require().NoError(err)

	s.Equal(1, s.movedBeatsAt(enc, buddy, second), "a new knower receives ordinary updates from now on")
	s.Zero(s.movedBeatsAt(enc, buddy, first), "the hidden trail is never backfilled")
	s.Zero(s.movedBeatsAt(enc, seeker, second), "and a stranger still receives nothing")
}

// TestAWitnessedCrossingKeepsTheWatcherReceiving — the ruled verification
// that the frontier stop needs NO new machinery for a watched entry: the
// crossing happens through an open door, the watcher perceives it open, so
// the existing sweep has already handed them the door and the region — and
// the mover's steps inside keep arriving on the watcher's story.
//
// A STEP IS TOLD TO WHO SEES IT LAND (rpg-project#2076), so both watchers
// first walk into the annex, where their sight reaches the vault door: the
// frontier is then the only thing between the loner and the steps inside.
func (s *ConcealLawSuite) TestAWitnessedCrossingKeepsTheWatcherReceiving() {
	enc := s.open(findsNothing{}, false)

	err := encounter.ExportedFind(enc, buddy, veilConceal, vaultConceal)
	s.Require().NoError(err)
	s.walkInto(enc, seeker, cellAt(6, concealRow))
	s.walkInto(enc, loner, cellAt(6, concealRow+2))
	// Up to the door first (rpg-toolkit#1856), stopping one short of the
	// seam so the crossing below is still a crossing.
	_, err = enc.Step(&encounter.StepInput{Member: buddy, To: cellAt(7, concealRow)})
	s.Require().NoError(err)
	s.witness.perceivers[vaultDoor] = []encounter.MemberID{buddy, seeker}
	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Door: vaultDoor, Actor: buddy})
	s.Require().NoError(err)

	s.Len(s.beatsForLaw(enc, seeker, encounter.BeatConcealmentRevealed), 1,
		"the watcher perceived the door open, and the secret it hid arrived whole")

	_, err = enc.Step(&encounter.StepInput{Member: buddy, To: cellAt(8, concealRow)})
	s.Require().NoError(err)
	inside := cellAt(9, concealRow)
	_, err = enc.Step(&encounter.StepInput{Member: buddy, To: inside})
	s.Require().NoError(err, "the open vault-door is crossable")
	seen, _ := enc.SeesWithin(loner, buddy, 10000)
	s.Require().True(seen, "control: the loner's sight reaches the mover inside")

	s.Equal(1, s.movedBeatsAt(enc, seeker, inside), "the watcher keeps receiving the mover's steps inside")
	s.Zero(s.movedBeatsAt(enc, loner, inside), "a non-perceiver's trail of them stops at the frontier")
	s.Equal(1, s.movedBeatsAt(enc, loner, cellAt(8, concealRow)), "having carried every visible step before it")
}

// walkInto walks a member along the pathfinder's route to a cell.
func (s *ConcealLawSuite) walkInto(enc *encounter.Encounter, member encounter.MemberID, to spatial.Position) {
	route, err := enc.Route(encounter.RouteInput{Mover: member, Policy: encounter.MoveToward, Anchor: to, Budget: 80})
	s.Require().NoError(err)
	for _, cell := range route.Path {
		_, err := enc.Step(&encounter.StepInput{Member: member, To: cell})
		s.Require().NoError(err, "%s steps to %v", member, cell)
	}
}

// TestClosingReConcealsForStrangersAndNeverForKnowers — ruled: state is
// reversible, knowledge is not. Concealment never globally ends: after a
// full open-and-close cycle on BOTH concealed doors, a member who never
// perceived anything still holds the honestly-authored twin — mask, probe
// and move law all intact — while every perceiver keeps what they learned
// forever: the door as a visible shut door, the room as mapped floor.
func (s *ConcealLawSuite) TestClosingReConcealsForStrangersAndNeverForKnowers() {
	enc := s.open(findsNothing{}, false)
	twin := s.openTwin()
	strangerBefore, err := enc.AtlasFor(loner)
	s.Require().NoError(err)

	// The veil-door: seeker finds it, opens it, shuts it. Nobody perceives.
	err = encounter.ExportedFind(enc, seeker, veilConceal)
	s.Require().NoError(err)
	// Both hands walk up to their door first (rpg-toolkit#1856); the cycle
	// this scene drives is open-and-close, not reach.
	_, err = enc.Step(&encounter.StepInput{Member: seeker, To: cellAt(4, concealRow)})
	s.Require().NoError(err)
	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Door: veilDoor, Actor: seeker})
	s.Require().NoError(err)
	_, err = enc.CloseDoor(&encounter.CloseDoorInput{Door: veilDoor, Actor: seeker})
	s.Require().NoError(err)

	// The vault-door: buddy finds it, opens it (perceiving it open — the
	// region arrives), shuts it again.
	err = encounter.ExportedFind(enc, buddy, veilConceal, vaultConceal)
	s.Require().NoError(err)
	_, err = enc.Step(&encounter.StepInput{Member: buddy, To: cellAt(7, concealRow)})
	s.Require().NoError(err)
	s.witness.perceivers[vaultDoor] = []encounter.MemberID{buddy}
	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Door: vaultDoor, Actor: buddy})
	s.Require().NoError(err)
	_, err = enc.CloseDoor(&encounter.CloseDoorInput{Door: vaultDoor, Actor: buddy})
	s.Require().NoError(err)

	// The stranger: the whole map survives the cycle untouched, and its
	// cells, regions, props and doorways are still the never-authored
	// yardstick for the same observer. Discovery is by cell
	// (rpg-project#586), so the cellar-bound loner never saw the annex cell
	// beside the vault door and holds no mask there at all; the mask's shape
	// is pinned for buddy, who does, in
	// TestANonKnowersAtlasIsAnHonestlyAuthoredTwin.
	lonerAtlas, err := enc.AtlasFor(loner)
	s.Require().NoError(err)
	s.Equal(strangerBefore, lonerAtlas, "a stranger's map survives the whole cycle untouched")
	twinAtlas, err := twin.AtlasFor(loner)
	s.Require().NoError(err)
	s.Equal(twinAtlas.Cells, lonerAtlas.Cells, "cells are the never-authored yardstick")
	s.Equal(twinAtlas.Regions, lonerAtlas.Regions, "and its regions")
	s.Equal(twinAtlas.Props, lonerAtlas.Props, "and its props")
	s.Equal(twinAtlas.Doorways, lonerAtlas.Doorways, "and its doorways")

	_, probed := enc.OpenDoor(&encounter.OpenDoorInput{Door: veilDoor, Actor: loner})
	s.Require().ErrorIs(probed, encounter.ErrNoDoor, "the probe law holds after the close")

	// The move law's stranger byte-equality is knowledge-driven, not
	// state-driven, and is pinned in its own scene; no stranger here can
	// reach the seam (buddy's annex search found the veil too). What the
	// close must prove is the STATE half — the crossing blocks again — and
	// the knower's step refused BY NAME is exactly that.
	_, named := enc.Step(&encounter.StepInput{Member: seeker, To: cellAt(4, concealRow)})
	s.Require().NoError(named)
	_, refusedKnown := enc.Step(&encounter.StepInput{Member: seeker, To: cellAt(5, concealRow)})
	s.Require().ErrorIs(refusedKnown, encounter.ErrDoorShut, "shut is shut, even for a knower")

	// The knowers: knowledge is permanent. The veil stays a visible shut
	// door for seeker; the vault stays mapped floor for buddy.
	seekerDoors, err := enc.DoorsFor(seeker)
	s.Require().NoError(err)
	s.True(doorsListed(seekerDoors, veilDoor), "they saw it open and close — they know a door is there")

	buddyAtlas, err := enc.AtlasFor(buddy)
	s.Require().NoError(err)
	holdsVault := false
	for _, r := range buddyAtlas.Regions {
		holdsVault = holdsVault || r.ID == vaultRegion
	}
	s.True(holdsVault, "a mapped room stays mapped behind a shut door")

	_, err = enc.OpenDoor(&encounter.OpenDoorInput{Door: veilDoor, Actor: seeker})
	s.Require().NoError(err, "and a knower may simply open it again")
}

// beatsForLaw is conceal_test.go's beatsFor, local to this suite.
func (s *ConcealLawSuite) beatsForLaw(enc *encounter.Encounter, member core.EntityID, kind string) []map[string]any {
	story, err := enc.Story(&encounter.StoryInput{Audience: member})
	s.Require().NoError(err)
	beats := make([]map[string]any, 0)
	for _, entry := range story {
		beat := map[string]any{}
		s.Require().NoError(json.Unmarshal(entry.Payload, &beat))
		if beat["beat"] == kind {
			beats = append(beats, beat)
		}
	}
	return beats
}

// posKey names an absolute cell for set membership in assertions.
func posKey(x, y float64) string {
	return fmt.Sprintf("%g,%g", x, y)
}
