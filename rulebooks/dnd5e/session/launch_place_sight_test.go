// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// launch_place_sight_test.go is a place that stands from launch at the
// launch's one look (rpg-project#2050): the encounter stands it up at Setup,
// and the session gives it its status before the board is placed, so the
// look reads what it holds. Thin smoke hides nobody, so the party sees across
// it at the first look as it would a moment later.

// firstSeenAtLaunch is the subjects who first came into who's view when the
// board was placed.
func firstSeenAtLaunch(out *session.LaunchOutput, who string) []string {
	var seen []string
	for _, report := range out.Discovered[who].FirstContact {
		seen = append(seen, report.Subject)
	}
	return seen
}

// launchWithHaze launches the sneak scene, alice moved into view, with thin
// smoke standing from launch over the hall's rows nearest the door when haze
// is set.
func launchWithHaze(t *testing.T, haze bool) *session.LaunchOutput {
	t.Helper()
	var places []encounter.PlaceInput
	if haze {
		places = append(places, hallSmoke(thinSmoke))
	}
	world := sneakScene(refs.Monsters.Goblin().String(), places...)
	// alice stands at hall (3,1), in the haze and in the guard's view through
	// the open door.
	world.Party[0] = seatAt("alice", 3, 1)
	characters := newFakeCharacters(armedFighter("alice"), armedFighter("bob"))
	stockAuthoredPlayers(world, characters)
	mgr, err := newTestManager(&session.Config{Record: session.DiscardRecord{}, Acts: session.Told(&fakeStream{}),
		Seats: newFakeSeats(), CharacterConfig: newFakeCharacterConfig(), PresentationIDs: testPresentationIDs{},
		Dice: testDice{}, TurnDriver: session.Pass{},
		Sessions: newFakeSessions(), Encounters: newFakeEncounters(), Characters: characters,
	})
	require.NoError(t, err)
	return launchScene(t, mgr, world)
}

// TestALaunchPlaceIsGivenBeforeTheFirstLook: the control first, a launch
// with no smoke in which alice sees the guard at the first look; then the
// same launch with thin smoke standing from launch over her. The smoke veils
// nothing, and the place holds it before the look, so she sees the guard all
// the same. Mutant: the launch places given after the board is placed (the
// order before rpg-project#2050), when the look reads an unsaid place as
// veiling everyone.
func TestALaunchPlaceIsGivenBeforeTheFirstLook(t *testing.T) {
	control := firstSeenAtLaunch(launchWithHaze(t, false), "alice")
	require.Contains(t, control, "guard", "control: with no smoke she sees the guard at the first look")

	require.Contains(t, firstSeenAtLaunch(launchWithHaze(t, true), "alice"), "guard",
		"thin smoke hides nobody, at the first look as after it")
}
