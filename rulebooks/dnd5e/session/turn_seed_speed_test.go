// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// turn_seed_speed_test.go is the movement a turn session seeds itself: one
// its sheet first acts in that resolution's crossing has not filed. The
// turn banks the speed her statuses give, the same answer resolution's own
// crossing seeds (rpg-project#2072), never the race's base. An unarmored
// level-2 monk has 40 (30 and Unarmored Movement's 10).
//
// The fight here is a turn clock authored over a run whose sheets never
// crossed into it, so the first door each case presses is the turn's first
// seed: the offers' readying (worldround.go), a checked line's spend
// (social.go) and the equip door's turn (equip.go).

// TestATurnSessionSeedsBanksTheSpeedHerStatusesGive: each door, pressed
// first, leaves her Move row with her 40.
func TestATurnSessionSeedsBanksTheSpeedHerStatusesGive(t *testing.T) {
	for _, door := range []struct {
		name  string
		press func(*sleepScene) error
	}{
		{"the offers, first asked", func(*sleepScene) error { return nil }},
		{"a plain line, which is free (the offers ready first)", func(s *sleepScene) error { return s.speak("chat") }},
		{"a checked line, which spends the action", func(s *sleepScene) error { return s.speak("checked") }},
		{"a stow, which spends the interaction", func(s *sleepScene) error { return s.equip(character.SlotMainHand, "") }},
	} {
		t.Run(door.name, func(t *testing.T) {
			scene := launchSleepScene(t, levelTwoMonk(t), true, session.Pass{})
			require.NoError(t, door.press(scene))
			require.Equal(t, 40, moveRemaining(t, scene.mgr), "her speed, Unarmored Movement's 10 on her 30")
		})
	}
}

// TestAWoodElfsTurnAndDashBankHer35: a Wood Elf walks 35 feet, her
// subrace's speed (rpg-toolkit#3288). A turn session seeds banks 35
// ([turnSpeed]), and her Cunning Action's Dash banks 35 more, told in her
// feet.
func TestAWoodElfsTurnAndDashBankHer35(t *testing.T) {
	rogue := levelTwoRogue(t)
	rogue.RaceID, rogue.SubraceID = races.Elf, races.WoodElf
	scene := launchSleepScene(t, rogue, true, session.Pass{})
	require.Equal(t, 35, moveRemaining(t, scene.mgr), "her turn banks a Wood Elf's 35")

	out := activate(t, scene.mgr, optionRow(t, scene.mgr, cunningActionRef, "dash"))

	require.Equal(t, 70, moveRemaining(t, scene.mgr), "her Dash banks her 35 more")
	require.Equal(t, "35 feet of movement", out.GrantedCapacity)
}
