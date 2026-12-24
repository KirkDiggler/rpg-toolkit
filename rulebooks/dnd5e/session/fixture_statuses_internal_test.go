// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// createdStatuses is what a character of class created at level 1 and
// advanced to level holds, read from where creation reads it
// (character.Draft.compileStatuses, then each level's grants): its class's
// level-1 grant statuses, every combatant's free reactions
// ([status.FreeReactions]), then the grants of each later level, each id
// once, given on the rulebook's game. A chosen fighting style or domain is
// the fixture's own claim and is not given here.
//
// Until the flip a hand-built fixture holds these beside its conditions,
// as a created character does; TestTheFixturesHoldWhatCreationGives keeps
// the two from drifting.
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
