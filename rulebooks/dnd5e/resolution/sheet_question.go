// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// sheetFactsOf is what holder's own sheet says ([character.Character.SheetFacts],
// [monster.Monster.SheetFacts]), and whether holder is a creature in the
// cast. A place, or anyone not in the cast, has no sheet.
func sheetFactsOf(cast *Participants, holder string) (status.SheetFacts, bool) {
	if c, ok := cast.Character(holder); ok {
		return c.SheetFacts(), true
	}
	if m, ok := cast.Monster(holder); ok {
		return m.SheetFacts(), true
	}
	return status.SheetFacts{}, false
}

// sheetQuestion is the sheet question subject ([status.ArmorClass],
// [status.Speed]) as holder is asked it: the facts the rulebook builds from
// its sheet ([status.QuestionFacts]), so it carries exactly what an effect
// on it may read, and a monster's unsaid armored is left out. The holder's
// numbers are the courier's to put beneath it ([courier.numbered]).
func sheetQuestion(cast *Participants, subject generic.Subject, holder string) generic.Event {
	facts, _ := sheetFactsOf(cast, holder)
	return generic.Event{Subject: subject, Facts: status.QuestionFacts(subject, facts)}
}
