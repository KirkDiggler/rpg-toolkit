// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package conditions

import (
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dndfx "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
)

// InitiativeInput is one creature: who it is, its ability scores, and the
// conditions it holds.
type InitiativeInput struct {
	MemberID   string
	Scores     shared.AbilityScores
	Conditions []dnd5eEvents.ConditionBehavior
}

// InitiativeContribution is one named thing a creature adds to initiative.
type InitiativeContribution struct {
	// Ref is the ref of the held effect. Never nil.
	Ref *core.Ref
	// Source is what a player reads: the held effect's name.
	Source string
	// Amount is what it adds; negative subtracts.
	Amount int
}

// InitiativeOutput is a creature's initiative modifier and where it comes
// from.
type InitiativeOutput struct {
	// Total is the sum of Contributions.
	Total int
	// Contributions are each held effect that adds to initiative, in the
	// order the sheet holds them.
	Contributions []InitiativeContribution
}

// Initiative is what the held conditions add to a creature's initiative,
// each with its source, and their total. The rules every creature has
// (Dexterity) are read by status.InitiativeOf; a sheet holding conditions
// reads both.
//
// Errors: a nil input or a blank member (CodeInvalidArgument), and a held
// condition the readers refuse.
func Initiative(in *InitiativeInput) (*InitiativeOutput, error) {
	if in == nil || strings.TrimSpace(in.MemberID) == "" {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "initiative requires a member")
	}
	holder := &dndfx.HolderQuery{MemberID: in.MemberID, Scores: in.Scores}
	out := &InitiativeOutput{}
	add := func(ref *core.Ref, source string, n int) {
		out.Contributions = append(out.Contributions, InitiativeContribution{Ref: ref, Source: source, Amount: n})
		out.Total += n
	}
	for _, held := range in.Conditions {
		if held == nil || held.Ref() == nil {
			return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "initiative requires conditions with refs")
		}
		name, outputs := heldOutputs(held)
		total, answered := 0, false
		for _, output := range outputs {
			answer, err := dndfx.InitiativeBonusOf(&dndfx.HeldBonusInput{Output: output, Holder: holder})
			if err != nil {
				return nil, fmt.Errorf("held %s: %w", held.Ref(), err)
			}
			if answer.Answered {
				total += answer.Amount
				answered = true
			}
		}
		if answered {
			ref := *held.Ref()
			add(&ref, name, total)
		}
	}
	return out, nil
}

// heldOutputs is a held condition's display name and current outputs, for the
// two condition types whose effects are data.
func heldOutputs(held dnd5eEvents.ConditionBehavior) (string, []*generic.Bound) {
	switch c := held.(type) {
	case *LinkedCondition:
		outputs := make([]*generic.Bound, 0)
		for _, part := range c.assembly.CurrentOutputs() {
			outputs = append(outputs, part.Output)
		}
		return c.bindings.Name, outputs
	case *ComposedCondition:
		return c.display.Name, c.runtime.CurrentOutputs()
	default:
		return "", nil
	}
}
