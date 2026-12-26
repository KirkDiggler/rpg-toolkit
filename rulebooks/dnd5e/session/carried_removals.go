// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// isEnding is the one decision of which carried removals are endings: a
// removal is an ending unless its reason is [generic.Replaced],
// a second instance replacing the first, which is a restart and is told as
// nothing. Every path that tells a carried removal asks it, for an ability's
// effect ([removalsOf]) and for an imposed effect ([removalsImposed]) alike.
func isEnding(reason string) bool {
	return reason != string(generic.Replaced)
}

// removalsImposed is the removals among imposed effects that are endings, told
// the way [tellEnded] tells them: by the status's own name with the reason it
// ended.
func removalsImposed(imposed []resolution.ImposedEffect) []encounter.ActivationResult {
	var ended []encounter.ActivationResult
	for _, effect := range imposed {
		if effect.Kind != resolution.ImposedStatusEnded || !isEnding(effect.Reason) {
			continue
		}
		ended = append(ended, encounter.ActivationResult{
			Kind:    encounter.ResultStatusEnded,
			Address: encounterAddressOf(effect.Address),
			Name:    effect.Name, Reason: effect.Reason,
			Giver: effect.GiverID, Given: effect.Given,
		})
	}

	return ended
}

// removalsOf is the removals among an activation's effects that are endings,
// projected as [activationResults] projects them. It is what a landing with no
// record step of its own tells (a driven Disengage, a driven Dash).
func removalsOf(effects []resolution.ActivationEffect) []encounter.ActivationResult {
	var ended []encounter.ActivationResult
	for _, result := range activationResults(effects) {
		if result.Kind == encounter.ResultStatusEnded && isEnding(result.Reason) {
			ended = append(ended, result)
		}
	}

	return ended
}

// removalsCarriedBy is the endings an outcome carries that no converter of the
// outcome tells in its own beats: a cast's applied removals. [Manager.land]
// tells them after the landing's record step, as it tells
// [resolution.Output.Ended], which carries what a held status's act ended. An
// activation's removals are told by the activation's own record, so they are
// not read here.
func removalsCarriedBy(outcome resolution.Outcome) []encounter.ActivationResult {
	var ended []encounter.ActivationResult
	if o, ok := outcome.(resolution.CastOutcome); ok {
		for _, target := range o.Targets {
			ended = append(ended, removalsImposed(target.Applied)...)
		}
	}

	return ended
}
