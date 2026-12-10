// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay/internal/handplay"
)

// RulesOf is the authored game of a table's settings, for the tests that play
// the game on the engine itself to reach a state no verb of the table can
// leave a sitting in (a ready hand with one seat in it).
func RulesOf(s Settings) (handplay.Rules, error) { return rulesOf(s) }

// WithMade is a sitting whose game counts n of every cheat the table allows made
// by member this hand, for a test that must show a seat's flags without playing
// out the hand that made them. It panics on a sitting that cannot be loaded.
func WithMade(data SittingData, member string, n int) SittingData {
	w, err := load(data)
	if err != nil {
		panic(err)
	}
	allowed := allowedCheats(w.data.Settings, w.table.Rules())
	if len(allowed) == 0 {
		panic("tableplay: WithMade needs a table that allows a cheat")
	}
	for _, cheat := range allowed {
		if _, err := w.table.AddToScore(&handplay.AddToScoreInput{Player: core.EntityID(member), Score: madeScore(cheat.Name), Amount: n}); err != nil {
			panic(err)
		}
	}

	return w.save()
}

// AnyMade says whether any seat of the game has made any face-turning move this hand.
func AnyMade(data SittingData) bool {
	w, err := load(data)
	if err != nil {
		panic(err)
	}
	if !w.handOpen() {
		return false
	}
	for _, cheat := range allowedCheats(w.data.Settings, w.table.Rules()) {
		for _, seat := range w.data.Seats {
			if n, err := w.table.Score(madeScore(cheat.Name), seat); err == nil && n > 0 {
				return true
			}
		}
	}

	return false
}

// CountRulesBuilds counts every build of a table's rules until the returned
// function is called, for the test that a verb builds them once.
func CountRulesBuilds() (builds func() int, stop func()) {
	n := 0
	onRulesBuilt = func() { n++ }

	return func() int { return n }, func() { onRulesBuilt = nil }
}
