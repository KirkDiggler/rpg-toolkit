// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package combatabilities

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// HideCheck is the check every Hide makes, the one definition of it: Stealth
// against the passive Perception of the watchers ([actions.CheckOfWatchers],
// everyone not on the hider's side who can see her). Whoever runs it decides
// who watches; a pass beats every one of them. The Hide action's giving and
// Cunning Action's Hide option both wait on it through [HideGiving], and
// nothing else spells it. Each call returns a fresh value.
func HideCheck() actions.CheckGate {
	return actions.CheckGate{
		Skill: skills.Stealth,
		Against: actions.CheckAgainst{Passive: &actions.PassiveScore{
			Skill: skills.Perception, Of: actions.CheckOfWatchers,
		}},
	}
}

// HideGiving is what a Hide gives: hidden on its user, only when her
// [HideCheck] passes. The Hide action's [Hide.StatusGiven] is it, and so is
// the body of every option that takes the Hide action at another price
// (Cunning Action's, a bonus action). Each call returns a fresh value.
//
// A giving that carries a test is run only by a runner that reads it:
// resolution's effect machine makes the check (its v0.117.11 and later); its
// activation path refuses the giving before the price, as it refuses any
// part it does not read. So the base Hide, used through the activation path,
// is refused there rather than given unchecked (rpg-project#2034); it is used
// from its description ([Hide.Definition], rpg-project#2033).
func HideGiving() actions.EffectProfile {
	check := HideCheck()
	return actions.EffectProfile{
		To:     actions.EffectSelf,
		Status: &actions.StatusGiving{ID: hiddenStatus},
		Test:   &actions.EffectTest{Check: &check},
	}
}
