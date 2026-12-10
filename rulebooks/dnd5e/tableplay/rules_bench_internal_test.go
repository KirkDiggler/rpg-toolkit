// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package tableplay

import "testing"

// The rules reads a table verb makes on a written game (rpg-project#1682; the numbers before and after the opened table holds its rules): the
// table's rules (every view, every telling, every move asks for them) and the
// numbers a guard's telling names.
func benchGame(b *testing.B) Game {
	b.Helper()
	g, err := WrittenGame(&WrittenGameInput{ID: "ladys-favor", Name: "Lady's Favor", Written: []byte(writtenLadysFavor)})
	if err != nil {
		b.Fatal(err)
	}

	return g
}

func BenchmarkRulesOfAWrittenGame(b *testing.B) {
	g := benchGame(b)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := rulesOf(Settings{Game: g}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkNoticesForAWrittenGame(b *testing.B) {
	g := benchGame(b)
	b.ReportAllocs()
	for b.Loop() {
		_ = NoticesFor(g)
	}
}
