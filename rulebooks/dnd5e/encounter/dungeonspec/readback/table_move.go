// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package readback

import (
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
)

// moveWords says a table move (rpg-project#1562, ruling 21), part by part in
// the order the table plays them: whether to watch, a turn, then the keep. The
// full wording says it for a reader; the folded one is a few words. A move
// says no dice rule of its own: it says the words the author wrote.
func moveWords(m *behavior.Move, full bool) string {
	var parts []string
	if m.Watch != nil {
		switch {
		case *m.Watch && full:
			parts = append(parts, "watches the hand")
		case *m.Watch:
			parts = append(parts, "watches")
		case full:
			parts = append(parts, "does not watch the hand")
		default:
			parts = append(parts, "does not watch")
		}
	}
	if m.Turn != "" {
		if full {
			parts = append(parts, "turns his "+m.Turn+" die to the best face")
		} else {
			parts = append(parts, "turns "+m.Turn)
		}
	}
	if k := m.Keep; k != nil {
		parts = append(parts, keepWords(k, full))
	}
	if full {
		return "at a table game " + strings.Join(parts, ", then ")
	}

	return strings.Join(parts, ", then ")
}

// keepWords says which dice a keep names.
func keepWords(k *behavior.Keep, full bool) string {
	switch {
	case k.Best != 0 && full:
		return "keeps the best " + strconv.Itoa(k.Best) + " dice showing"
	case k.Best != 0:
		return "keeps best " + strconv.Itoa(k.Best)
	case k.BestScores != 0 && full:
		return "keeps every die that scores as well as the " + ordinal(k.BestScores) + " best"
	case k.BestScores != 0:
		return "keeps best " + strconv.Itoa(k.BestScores) + " scores"
	}
	faces := make([]string, len(k.Faces))
	for i, f := range k.Faces {
		faces[i] = strconv.Itoa(f)
	}
	if full {
		return "keeps every die showing " + strings.Join(faces, " or ")
	}

	return "keeps " + strings.Join(faces, ", ")
}

// ordinal is n as a word: 1st, 2nd, 3rd, then th.
func ordinal(n int) string {
	suffix := "th"
	if n%100 < 11 || n%100 > 13 {
		switch n % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}

	return strconv.Itoa(n) + suffix
}
