// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// CountDuration is the name of the [Count] a maintained spell's status
// starts when it is taken, which a [Lapsed] with FacetCount "duration"
// ends with [ReasonExpired].
const CountDuration = "duration"

// spellDurations is how many rounds each maintained spell's status lasts,
// from the old maintenance (spells/cast.go spellMaintenance: a duration of
// that many of the caster's turn ends, the casting turn's end skipped). A
// count of world rounds from the giving lapses where the old count of the
// caster's turn ends did, one turn end per round; out of a fight the old
// application ended with the fight anyway.
//
// The count is on the spell's own statuses, not on [ConcentratingID]:
// concentrating is one rulebook status for every spell and for every
// author's concentration ([CompileStatus] gives it with no duration), so it
// cannot require a duration, and a [Count]'s rounds cannot be optional.
// Each status the cast gives starts its count when it is taken, so a cast
// that gives one status (divine favor, shield of faith, true strike, a
// single target) runs one count; a cast that gives one per target (bless,
// bane) runs one per target, all started in the same giving and lapsing
// together. When they have lapsed, concentrating hears its link empty and
// ends; when concentrating ends first, it ends them.
//
// true_strike's old duration was two of the caster's turn ends with the
// casting turn's counted (the end of its next turn); one round from the
// giving is the nearest count of rounds. fog cloud's maintenance (600)
// gives no status, so nothing here counts it.
var spellDurations = map[string]int{
	"blessed":         10,
	"baned":           10,
	"faerie_fire":     10,
	"divine_favor":    10,
	"shield_of_faith": 100,
	"guided":          10,
	"resistance":      10,
	"sanctuary":       10,
	"true_strike":     1,
}

// withSpellDurations is sts with each maintained spell's status
// ([spellDurations]) counting its duration: a Count of that many rounds
// when taken, and an ending on Lapsed of that count, expired.
func withSpellDurations(sts []Status) []Status {
	for i, st := range sts {
		rounds, ok := spellDurations[st.Name]
		if !ok {
			continue
		}
		st.Effects = append(append([]Effect{}, st.Effects...), Effect{
			Name: CountDuration, On: []effects.Subject{effects.Taken},
			Do: []Do{Count{Name: CountDuration, Rounds: rounds}},
		})
		st.Ends = append(append([]effects.Ending{}, st.Ends...), effects.Ending{
			Name: CountDuration, On: []effects.Subject{Lapsed},
			When: []effects.When{{FacetCount: {CountDuration}}}, Why: ReasonExpired,
		})
		sts[i] = st
	}
	return sts
}
