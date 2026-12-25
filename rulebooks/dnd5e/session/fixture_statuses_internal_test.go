// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"maps"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// createdStatuses is what a character of class created at level 1 and
// advanced to level holds, as the rules make it
// ([character.StatusesAtLevel]: creation's statuses, then each level's). No
// subclass, style or scores: the fixtures here claim none of what those
// give. A rulebook refusal panics: a fixture that cannot be built is a broken
// test, not a case.
func createdStatuses(class classes.Class, level int) []status.Data {
	out, err := character.StatusesAtLevel(&character.StatusesAtLevelInput{Class: class, Level: level})
	if err != nil {
		panic(fmt.Sprintf("fixture statuses for %s at %d: %v", class, level, err))
	}
	return out.Statuses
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

// onStatusesInternal strips the stored sheets of run to their statuses, as
// the flip leaves them (the internal twin of allOnStatuses): each character
// holds no condition and the free reactions as statuses when it does not hold
// them yet; each monster holds no condition (a monster is minted holding its
// statuses). A ported internal suite calls it after its launch with statuses
// live.
func onStatusesInternal(chars map[string]*character.Data, sessions *strikeSessions, run string) {
	for _, sheet := range chars {
		sheet.Conditions = nil
		for _, free := range freeStatuses() {
			if !slices.ContainsFunc(sheet.Statuses, func(held status.Data) bool { return held.ID == free.ID }) {
				sheet.Statuses = append(sheet.Statuses, free)
			}
		}
	}
	for i := range sessions.byID[run].NPCs {
		sessions.byID[run].NPCs[i].Conditions = nil
	}
}
