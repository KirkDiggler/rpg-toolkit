// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// hall_internal_test.go is a small site several tests are cut from: a two-room
// hall split by a locked leaf — the cell to the west, the yard to the east —
// one guard in the yard, a captain who is the garrison's mind, a prisoner, a
// free friend.

const (
	escCell    RegionID  = "cell"
	escYard    RegionID  = "yard"
	escGuard   MemberID  = "guard"
	escCaptain MemberID  = "captain"
	escPris    MemberID  = "pris"
	escFriend  MemberID  = "friend"
	escFact    FactID    = "escaped"
	escGate    FactionID = "garrison"
)

// escapeSite builds the hall with the prisoner where given.
func escapeSite(t *testing.T, prisAt spatial.Position) *Encounter {
	t.Helper()
	return escapeSiteWith(t, prisAt, nil, nil)
}

// escapeSiteWith is [escapeSite] with props on the floor, and the secrets
// hiding some of them (rpg-project#959).
func escapeSiteWith(
	t *testing.T, prisAt spatial.Position, props []PropInput, concealments []ConcealmentInput,
) *Encounter {
	t.Helper()
	leaf := spatial.FootprintPlacement{
		Footprint: spatial.Footprint{Box: &spatial.Box{W: 40, D: 1}},
		Origin:    spatial.Point{X: 12.5, Y: 8.66},
	}
	lock := DoorIsLocked(Lock{Approaches: []CheckApproach{{Ability: "dex", DC: 13}}})
	enc, err := NewEncounter(&SetupInput{
		Field: FieldInput{
			Canvas:       openAir(),
			Regions:      []RegionInput{rectRegion(string(escCell), 0, 0, 2, 5), rectRegion(string(escYard), 2, 0, 3, 5)},
			Doors:        []DoorInput{{ID: "leaf", Placement: &leaf, State: lock}},
			Props:        props,
			Concealments: concealments,
			Factions:     []FactionInput{{ID: escGate, Mind: escCaptain}},
			Dispositions: []DispositionInput{{
				Between: [2]FactionID{escGate, FactionParty}, Stance: StanceNeutral,
				Until: []UntilStep{{When: TriggerFact{Fact: escFact}, Then: StanceHostile}},
			}},
		},
		Members: []MemberInput{
			{ID: escPris, Kind: KindPlayer, Position: prisAt},
			{ID: escFriend, Kind: KindPlayer, Position: spatial.Position{X: 3, Y: 3}},
			{ID: escGuard, Kind: KindMonster, Faction: escGate, Position: spatial.Position{X: 4, Y: 1}},
			{ID: escCaptain, Kind: KindMonster, Faction: escGate, Position: spatial.Position{X: 4, Y: 4}},
		},
		Endings:      []EndingInput{{Key: "withdrawn", Trigger: TriggerExternal{}}},
		Capabilities: escapeCapabilitiesFor(concealments),
	})
	require.NoError(t, err)
	require.Equal(t, StanceNeutral, enc.stanceOf(escGate, FactionParty), "precondition: the garrison is civil")
	return enc
}

// escapeCapabilitiesFor is [escapeCapabilities], with the two a field with
// secrets needs when it has any: nothing is ever found by a search, and no
// open door is ever witnessed.
func escapeCapabilitiesFor(concealments []ConcealmentInput) Capabilities {
	caps := escapeCapabilities()
	if len(concealments) > 0 {
		caps.CheckResolver, caps.Witness = searchFindsNothing{}, nobodyPerceives{}
	}
	return caps
}

// searchFindsNothing fails every check it is asked, a search included.
type searchFindsNothing struct{}

// ResolveCheck fails the check.
func (searchFindsNothing) ResolveCheck(in *ResolveCheckInput) (*ResolveCheckOutput, error) {
	return &ResolveCheckOutput{Applied: in.Approaches[0]}, nil
}

// ResolveDiscoveryCheck fails the automatic check the same way.
func (searchFindsNothing) ResolveDiscoveryCheck(in *ResolveCheckInput) (*ResolveCheckOutput, error) {
	return &ResolveCheckOutput{Applied: in.Approaches[0]}, nil
}

// escapeCapabilities is the small site's host: everyone sees the whole map,
// nobody falls, and nothing acts on a table.
func escapeCapabilities() Capabilities {
	return Capabilities{
		Sight: everyoneSeesTheWholeMap{}, Equipment: UnobservedEquipment{}, HeldStatuses: UnobservedEquipment{},
		Sheets: zeroSheets{}, Participation: everyoneStanding{}, Initiative: orderAsGiven{}, Driver: passDriver{},
		Actors: Actors{Striker: passStriker{}, Mover: quietMover{}, Announcer: quietAnnouncer{}},
	}
}

func (e *Encounter) stanceOf(a, b FactionID) Stance { return e.stanceTable()[pairOf(a, b)] }
