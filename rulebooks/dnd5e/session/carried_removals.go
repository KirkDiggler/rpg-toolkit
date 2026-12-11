// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
)

// removalsImposed is the removals among imposed effects that are endings, told
// the way [tellEnded] tells them: by the status's own name with the reason it
// ended. A removal whose reason is [resolution.ConditionReplacedReason] is a
// second instance replacing the first, a restart and not an ending, and is not
// told. This is the one place that decides it.
func removalsImposed(imposed []resolution.ImposedEffect) []encounter.ActivationResult {
	var ended []encounter.ActivationResult
	for _, effect := range imposed {
		if effect.Kind != resolution.ImposedConditionRemoved || effect.Reason == resolution.ConditionReplacedReason {
			continue
		}
		ended = append(ended, encounter.ActivationResult{
			Kind: encounter.ResultConditionRemoved,
			Address: &encounter.ConditionAddress{
				MemberID: encounter.MemberID(effect.Address.MemberID),
				ConditionKey: encounter.ConditionKey{
					ConditionRef: effect.Address.ConditionRef,
					SourceID:     effect.Address.SourceID,
				},
			},
			Name: effect.Name, Reason: effect.Reason,
		})
	}

	return ended
}

// removalsRetaliated is the endings a taken post-hit reaction imposed.
func removalsRetaliated(r *resolution.RetaliationOutcome) []encounter.ActivationResult {
	if r == nil {
		return nil
	}

	return removalsImposed(r.Result.Imposed)
}

// removalsStruck is the endings a strike's retaliation imposed.
func removalsStruck(s resolution.StrikeOutcome) []encounter.ActivationResult {
	return removalsRetaliated(s.Retaliation)
}

// removalsCarriedBy is the endings an outcome carries that no converter of the
// outcome tells in its own beats: a cast's applied removals, and the removals
// of a retaliation (a strike's, a sequence's, a movement's reactions' and a
// cast's). [Manager.land] tells them after the landing's record step, as it
// tells [resolution.Output.Ended]. An activation's removals are told by the
// activation's own record, so they are not read here.
func removalsCarriedBy(outcome resolution.Outcome) []encounter.ActivationResult {
	var ended []encounter.ActivationResult
	switch o := outcome.(type) {
	case resolution.CastOutcome:
		for _, target := range o.Targets {
			ended = append(ended, removalsImposed(target.Applied)...)
			if target.Attack != nil {
				ended = append(ended, removalsStruck(*target.Attack)...)
			}
		}
	case resolution.StrikeOutcome:
		ended = removalsStruck(o)
	case resolution.SequenceOutcome:
		for _, step := range o.Steps {
			ended = append(ended, removalsStruck(step.Strike)...)
		}
	case resolution.MovementOutcome:
		for _, reaction := range o.Reactions {
			ended = append(ended, removalsStruck(reaction.Struck)...)
		}
	}

	return ended
}
