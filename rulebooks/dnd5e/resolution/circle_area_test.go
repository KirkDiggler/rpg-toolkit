// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// circleArea is in, written as a circle (Center and RadiusFeet), as the
// encounter keeps it once opened: the cells of the hex grid every scene
// here plays on that the circle holds. The encounter turns the circle
// into cells itself; a scene that stands an area in its world's data
// writes those cells. It panics on an area the encounter refuses: a
// fixture's mistake.
func circleArea(in encounter.SightAreaInput) encounter.SightAreaData {
	enc, err := encounter.NewEncounter(&encounter.SetupInput{
		Field:   encounter.FieldInput{Canvas: hexCanvas(), Regions: []encounter.RegionInput{rectRegion("room-1", 0, 30, 30)}},
		Members: []encounter.MemberInput{{ID: "surveyor", Kind: encounter.KindPlayer, Position: spatial.Position{X: 29, Y: 29}}},
		Endings: []encounter.EndingInput{{Key: "done", Trigger: encounter.TriggerExternal{}}},
		Capabilities: encounter.Capabilities{
			Initiative: orderAsGiven{}, Driver: passDriver{}, Participation: everyoneParticipates{},
			Sight: everyoneSeesTheWholeMap{}, Equipment: noHandsAreObserved{}, HeldStatuses: noHandsAreObserved{},
			Sheets: noSheetsAsked{},
			Actors: encounter.Actors{Striker: noAttacksExpected{}, Mover: encounter.RefusingMover{}, Announcer: quietAnnouncer{}},
		},
	})
	if err != nil {
		panic(fmt.Sprintf("circleArea: %v", err))
	}
	if err := enc.AddSightArea(&in); err != nil {
		panic(fmt.Sprintf("circleArea %q: %v", in.ID, err))
	}
	areas := enc.ToData().SightAreas
	if len(areas) != 1 {
		panic(fmt.Sprintf("circleArea %q: %d areas kept", in.ID, len(areas)))
	}
	return areas[0]
}
