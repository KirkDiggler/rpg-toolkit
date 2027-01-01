// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// rowClasses is every class a row is written for.
var rowClasses = []classes.Class{
	classes.Barbarian, classes.Bard, classes.Cleric, classes.Druid, classes.Fighter, classes.Monk,
	classes.Paladin, classes.Ranger, classes.Rogue, classes.Sorcerer, classes.Warlock, classes.Wizard,
}

// rowSheet is what the sheet of a character of class at level says, for
// the statuses its rows give: armor and shield said (as a character's
// always are), its class level and total level, and the numbers every
// creature has.
func rowSheet(class classes.Class, level int) status.SheetFacts {
	numbers := map[string]int{string(class) + "_level": level, "level": level, "proficiency": 2, "half_proficiency": 1}
	for _, ability := range []string{"str", "dex", "con", "int", "wis", "cha"} {
		numbers[ability+"_mod"] = 0
	}
	return status.SheetFacts{Armored: status.SaysNo, Shield: status.SaysNo, Speed: 30, Numbers: numbers}
}

// Door: StatusesAtLevel, every giving of a class, subclass, fighting-style
// or race row (giveStatuses, which asks no holder: rpg-project#2072). Each
// status a row gives is one the character it is given to can hold
// (status.Holdable), at every level 1 through 20: a row that gave a status
// reading a number its holder lacks would refuse every read of its
// question from the level it was given.
func TestEveryRowsStatusIsHoldableByTheCharacterItIsGivenTo(t *testing.T) {
	game := status.RulebookGame()
	holdable := func(t *testing.T, in *StatusesAtLevelInput) {
		t.Helper()
		out, err := StatusesAtLevel(in)
		require.NoError(t, err)
		held, err := game.LoadHeld(out.Statuses)
		require.NoError(t, err)
		for _, st := range held {
			require.NoError(t, status.Holdable(st, rowSheet(in.Class, in.Level)), "%s %d %s", in.Class, in.Level, in.Subclass)
		}
	}
	for _, class := range rowClasses {
		subs := append([]classes.Subclass{""}, classes.Subclasses(class)...)
		for _, sub := range subs {
			for level := 1; level <= 20; level++ {
				t.Run(fmt.Sprintf("%s/%s/%d", class, sub, level), func(t *testing.T) {
					holdable(t, &StatusesAtLevelInput{Class: class, Subclass: sub, Level: level})
				})
			}
		}
		for _, style := range fightingstyles.All() {
			t.Run(fmt.Sprintf("%s/style %s", class, style), func(t *testing.T) {
				holdable(t, &StatusesAtLevelInput{Class: class, Level: 20, FightingStyle: &style})
			})
		}
	}
	for _, race := range slices.Sorted(maps.Keys(races.RaceData)) {
		subs := append([]races.Subrace{""}, slices.Sorted(maps.Keys(races.RaceData[race].Subraces))...)
		for _, sub := range subs {
			t.Run(fmt.Sprintf("race %s/%s", race, sub), func(t *testing.T) {
				holdable(t, &StatusesAtLevelInput{Class: classes.Fighter, Level: 1, Race: race, Subrace: sub})
			})
		}
	}
}
