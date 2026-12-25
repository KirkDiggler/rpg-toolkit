// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// encounterRollCalculation mirrors a sourced roll calculation onto the
// shape encounter's record takes, every component and dice trace copied.
// Nil in, nil out.
func encounterRollCalculation(calculation *dnd5eEvents.RollCalculation) *encounter.RollCalculation {
	if calculation == nil {
		return nil
	}
	converted := &encounter.RollCalculation{Total: calculation.Total}
	converted.Components = make([]encounter.RollComponent, len(calculation.Components))
	for i, component := range calculation.Components {
		converted.Components[i] = encounter.RollComponent{
			Source: encounter.RollSource{
				Name: component.Source.Name, Label: component.Source.Label, SourceID: component.Source.SourceID,
			},
			SubtractDice: component.SubtractDice,
		}
		if component.Source.Ref != nil {
			converted.Components[i].Source.Ref = component.Source.Ref.String()
		}
		if component.Modifier != nil {
			modifier := *component.Modifier
			converted.Components[i].Modifier = &modifier
		}
		if component.Dice != nil {
			trace := &encounter.DiceTrace{
				Notation: component.Dice.Notation, DieSize: component.Dice.DieSize,
				OriginalRolls: append([]int(nil), component.Dice.OriginalRolls...),
				FinalRolls:    append([]int(nil), component.Dice.FinalRolls...),
				KeptIndices:   append([]int(nil), component.Dice.KeptIndices...),
				Subtotal:      component.Dice.Subtotal,
			}
			trace.Rerolls = make([]encounter.DiceReroll, len(component.Dice.Rerolls))
			for j, reroll := range component.Dice.Rerolls {
				trace.Rerolls[j] = encounter.DiceReroll{
					DieIndex: reroll.DieIndex, Before: reroll.Before, After: reroll.After,
					Source: encounter.RollSource{
						Name: reroll.Source.Name, Label: reroll.Source.Label, SourceID: reroll.Source.SourceID,
					},
				}
				if reroll.Source.Ref != nil {
					trace.Rerolls[j].Source.Ref = reroll.Source.Ref.String()
				}
			}
			// The keep record crosses with the dice it describes. Dropping it
			// here would put the pair of faces on the record with nothing to
			// say which one counted or why — the exact narrowing this slice
			// exists to remove (rpg-project#462 R1).
			trace.Keep = encounterDiceKeep(component.Dice.Keep)
			converted.Components[i].Dice = trace
		}
	}
	return converted
}

// encounterDiceKeep mirrors a keep record onto the persistence carrier, or nil
// when nothing touched the pool. Nil in, nil out: a straight roll has no rule
// to record, and inventing one would answer a question nobody asked.
func encounterDiceKeep(keep *dnd5eEvents.DiceKeep) *encounter.DiceKeep {
	if keep == nil {
		return nil
	}

	return &encounter.DiceKeep{
		Rule:    encounter.KeepRule(keep.Rule),
		Granted: encounterRollSources(keep.Granted),
		Imposed: encounterRollSources(keep.Imposed),
	}
}

// encounterRollSources mirrors roll sources onto the shape encounter's
// record takes, a ref as its string. Nil in, nil out.
func encounterRollSources(sources []dnd5eEvents.RollSource) []encounter.RollSource {
	if len(sources) == 0 {
		return nil
	}

	mapped := make([]encounter.RollSource, len(sources))
	for i, source := range sources {
		mapped[i] = encounter.RollSource{
			Name: source.Name, Label: source.Label, SourceID: source.SourceID,
		}
		if source.Ref != nil {
			mapped[i].Ref = source.Ref.String()
		}
	}
	return mapped
}

// publishRemoval ends a hold by publishing the OWNER's removal, and only that.
//
// The owner does the rest: it receives the fact addressed to itself, strips its
// children with the reason that arrived, and publishes one concentration-ended
// fact naming every address that came off. Publishing the children here would
// take them off the list before the owner received the removal, and the fact would
// come out naming none of them.
//
// A Gather rather than a bare publish, for the reason every other publish in
// this package is one: the bus belongs to the driver.
func publishRemoval(cast *Participants, removal *ConditionRemoval, next func(ImposedEffect) (Step, error)) Gather {
	return Gather{
		name: fmt.Sprintf("end %s on %s (%s)",
			removal.Owner.ConditionRef, removal.Owner.MemberID, removal.Reason),
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			// Named before the fact goes out: an unregistered ref refuses
			// here, with nothing published.
			names, err := readEndedNames(cast)
			if err != nil {
				return nil, err
			}
			effect, err := removalEffect(names, removal.Owner, removal.Reason)
			if err != nil {
				return nil, err
			}
			if err := dnd5eEvents.ConditionRemovedTopic.On(bus).Publish(
				ctx, dnd5eEvents.ConditionRemovedEvent{
					MemberID:     removal.Owner.MemberID,
					ConditionRef: removal.Owner.ConditionRef,
					SourceID:     removal.Owner.SourceID,
					Reason:       removal.Reason,
				}); err != nil {
				return nil, fmt.Errorf("end %s on %q: %w",
					removal.Owner.ConditionRef, removal.Owner.MemberID, err)
			}

			return next(effect)
		},
	}
}
