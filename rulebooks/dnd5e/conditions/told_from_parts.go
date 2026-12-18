// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
)

// namedBearings is how a named entry of parts says it is told before a roll:
// for its holder's own action and for an attack against its holder. An entry
// that declares none keeps namedLinkedDescriptor's and selfKeptNamedDescriptor's
// default: its holder's own action answered, an attack against it silent.
// appliesBecause is the sentence a person wrote for why an attack against the
// holder applies; it is said in place of the part's own reason when the row
// applies, and only by an entry that answers attacks against its holder.
type namedBearings struct {
	ownAction      bearing
	againstHolder  bearing
	appliesBecause string
}

// toldAsDeclared gives a named entry of parts the bearings it declares. An entry
// that answers attacks against its holder is told from its own fixed parts
// ([heldRuleFromParts]); one that does not has no held rule.
func toldAsDeclared(entry descriptor, bearings namedBearings) descriptor {
	entry.ownAction = bearings.ownAction
	entry.againstHolder = bearings.againstHolder
	entry.heldAppliesBecause = bearings.appliesBecause
	entry.heldRule = nil
	if bearings.againstHolder.kind == bearingAnswers && entry.ref != nil {
		entry.heldRule = heldRuleFromParts(*entry.ref, entry.display.Name, entry.linkedParts, bearings.appliesBecause)
	}
	return entry
}

// partsAgainstHolder counts a named entry's fixed parts that bear on attacks
// against its holder, asking each part's own kind.
func partsAgainstHolder(parts []dndfx.PartDeclaration) int {
	count := 0
	for _, part := range parts {
		out, err := dndfx.AssessDeclaredPart(&dndfx.AssessDeclaredPartInput{Declaration: part})
		if err != nil {
			continue // an ending or other upkeep has no answer to tell
		}
		if out.AgainstHolder {
			count++
		}
	}
	return count
}

// heldRuleFromParts builds the rule an attack against a holder is told with,
// from the entry's own fixed parts: the part against its holder answers the
// frame through [dndfx.AssessDeclaredPart], the same assessment the part's
// attachment asks at the roll. A non-empty because is the reason an applying
// row says.
func heldRuleFromParts(ref core.Ref, name string, parts []dndfx.PartDeclaration, because string) heldRuleFor {
	fixed := cloneDeclarations(parts)
	return func(holder string, held contributions.HeldCondition) contributions.ActionAssessor {
		return partsHeldRule{ref: ref, name: name, parts: fixed, holder: holder, held: held, because: because}
	}
}

// partsHeldRule answers an attack against its holder from the one fixed part
// that bears on it.
type partsHeldRule struct {
	ref     core.Ref
	name    string
	parts   []dndfx.PartDeclaration
	holder  string
	held    contributions.HeldCondition
	because string
}

// AssessAction asks the entry's part against its holder about the frame and
// maps its row onto an answer. Errors: an invalid frame, a part the kind
// refuses, and an entry with no part against its holder.
func (r partsHeldRule) AssessAction(in *contributions.AssessActionInput) (*contributions.AssessActionOutput, error) {
	frame, err := frameOf(in, r.name)
	if err != nil {
		return nil, err
	}
	for _, part := range r.parts {
		classified, err := dndfx.AssessDeclaredPart(&dndfx.AssessDeclaredPartInput{Declaration: part})
		if err != nil || !classified.AgainstHolder {
			continue
		}
		told, err := dndfx.AssessDeclaredPart(&dndfx.AssessDeclaredPartInput{
			Declaration: part, Ref: r.ref, HolderID: r.holder, SourceID: r.held.SourceID, DisplayName: r.name, Frame: &frame,
		})
		if err != nil {
			return nil, err
		}
		answer := contributions.Answer{Decision: contributions.Decision{Reason: told.Effect.Reason}}
		switch told.Effect.State {
		case contributions.StateApplies:
			answer.Decision.Applicability = contributions.Applies
			answer.Benefit = told.Effect.Benefit
			if r.because != "" {
				answer.Decision.Reason = r.because
			}
		case contributions.StateDoesNotApply:
			answer.Decision.Applicability = contributions.DoesNotApply
		default:
			answer.Decision.Applicability = contributions.Depends
		}
		return &contributions.AssessActionOutput{Answer: answer}, nil
	}
	return nil, fmt.Errorf("%s answers attacks against its holder and has no part against its holder", r.name)
}
