// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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
				Origin: encounterOrigin(component.Source.Origin),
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
						Origin: encounterOrigin(reroll.Source.Origin),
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
			Origin: encounterOrigin(source.Origin),
		}
		if source.Ref != nil {
			mapped[i].Ref = source.Ref.String()
		}
	}
	return mapped
}

// encounterOrigin is o as the encounter's record takes it, its text form
// ([status.Origin.String]); empty when no origin was recorded, never the
// zero Origin's bare ":".
func encounterOrigin(o status.Origin) string {
	if o.IsZero() {
		return ""
	}
	return o.String()
}
