// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// benchSheet is a typical held sheet as it is saved: six statuses, one
// linked to a cast and given a host's values (concentrating), one linked
// with a giver (prone), one sized by a giving with a count spent
// (blade_ward), one given a caster's number (sanctuary), and one carrying
// marks (raging).
func benchSheet(b *testing.B) []status.Data {
	b.Helper()
	g := status.RulebookGame()
	givings := []status.GiveInput{
		{ID: status.ConcentratingID, With: blessWith()},
		{ID: "prone", With: map[string]any{status.GiverHole: "c1", status.LinkHole: "cast#1"}},
		{ID: "blade_ward", With: map[string]any{status.NumberTurnEnds: 2}},
		{ID: "sanctuary", With: map[string]any{status.GiverHole: "c1", status.NumberCasterSaveDC: 13}},
		{ID: refs.Conditions.Raging().ID, With: map[string]any{"damage_bonus": 2}},
		{ID: refs.Conditions.Poisoned().ID},
	}
	saved := make([]status.Data, 0, len(givings))
	for i := range givings {
		out, err := g.Give(&givings[i])
		if err != nil {
			b.Fatalf("give %s: %v", givings[i].ID, err)
		}
		d, err := status.ToData(out.Status)
		if err != nil {
			b.Fatal(err)
		}
		saved = append(saved, d)
	}
	saved[2].Have = map[string]int{"turns": 1}
	saved[4].Marks = []string{"reach member:goblin-1", "reach member:cleric-1"}
	return saved
}

// BenchmarkGameLoad loads each status of a typical sheet once.
func BenchmarkGameLoad(b *testing.B) {
	g, saved := status.RulebookGame(), benchSheet(b)
	b.ReportAllocs()
	for b.Loop() {
		for i := range saved {
			if _, err := g.Load(&status.LoadInput{Saved: saved[i]}); err != nil {
				b.Fatal(err)
			}
		}
	}
}

// BenchmarkGameReadLimits reads a typical sheet's limits once.
func BenchmarkGameReadLimits(b *testing.B) {
	g, saved := status.RulebookGame(), benchSheet(b)
	numbers := map[string]int{"level": 5, "proficiency_bonus": 3}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := g.ReadLimits(saved, numbers); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkNewGame joins the rulebook's statuses as a host building a game
// per verb does.
func BenchmarkNewGame(b *testing.B) {
	rulebook := status.Rulebook()
	b.ReportAllocs()
	for b.Loop() {
		if _, err := status.NewGame(&status.GameInput{Rulebook: rulebook}); err != nil {
			b.Fatal(err)
		}
	}
}
