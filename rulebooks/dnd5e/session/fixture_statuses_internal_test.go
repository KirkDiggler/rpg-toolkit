// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// createdStatuses MIRRORS CREATION: it is what a character of class
// created at level 1 and advanced to level holds, built only from the root's
// own exported tables and givers, with no id written here. It mirrors
// character.Draft.compileStatuses (the class's level-1 grant statuses from
// [classes.GetGrantsForLevel], then [status.FreeReactions]) followed by
// character.Character.buildGrantedStatuses for each later level (that
// level's grants from the same table, an id already held left out, as
// withoutHeld does), each given on [status.RulebookGame] as giveStatuses
// gives it. Both root functions are unexported and finalizing a draft needs
// a bus this module may not import, so this mirror is the closest a session
// test can come.
//
// What creation also gives and this does not: a chosen fighting style's
// status and a cleric domain's reaction, whose uses come from a rule
// (clericUses) session would have to restate. No fixture here claims either.
func createdStatuses(class classes.Class, level int) []status.Data {
	givings := make([]classes.StatusRef, 0)
	for _, grant := range classes.GetGrantsForLevel(class, 1) {
		givings = append(givings, grant.Statuses...)
	}
	for _, free := range status.FreeReactions() {
		givings = append(givings, classes.StatusRef{ID: free.ID, With: free.With})
	}
	for _, grant := range classes.GetGrantsForLevel(class, level) {
		if grant.Level > 1 {
			givings = append(givings, grant.Statuses...)
		}
	}
	return givenStatuses(givings)
}

// givenStatuses gives each StatusRef on the rulebook's game as creation
// does, as saved, each id once. A giving the rulebook refuses panics: a
// fixture that cannot be built is a broken test, not a case.
func givenStatuses(givings []classes.StatusRef) []status.Data {
	game := status.RulebookGame()
	seen := map[string]bool{}
	out := make([]status.Data, 0, len(givings))
	for _, giving := range givings {
		if seen[giving.ID] {
			continue
		}
		seen[giving.ID] = true
		given, err := game.Give(&status.GiveInput{ID: giving.ID, With: maps.Clone(giving.With)})
		if err != nil {
			panic("fixture status " + giving.ID + ": " + err.Error())
		}
		data, err := status.ToData(given.Status)
		if err != nil {
			panic("fixture status " + giving.ID + ": " + err.Error())
		}
		out = append(out, data)
	}
	return out
}

// freeStatuses are the free reactions every combatant holds, as statuses
// given on the rulebook's game, as creation gives them.
func freeStatuses() []status.Data {
	givings := make([]classes.StatusRef, 0)
	for _, free := range status.FreeReactions() {
		givings = append(givings, classes.StatusRef{ID: free.ID, With: free.With})
	}
	return givenStatuses(givings)
}
