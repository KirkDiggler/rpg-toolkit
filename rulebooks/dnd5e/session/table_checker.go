// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableChecker is tableplay's check seam over resolution: a seat's skill roll
// for a total, a standing roll re-made at disadvantage, and a passive
// Perception, all through the one sheet store and ONLY the session's dice.
type tableChecker struct {
	scope  *writeScope
	sheets sheetStore
	held   *pendingSheets
	dice   *diceSeam
}

var _ tableplay.Checker = &tableChecker{}

// source is a table situation as resolution reads it, with the session's ref.
func (c *tableChecker) source(s tableplay.Situation) dnd5eEvents.CheckModifierSource {
	return dnd5eEvents.CheckModifierSource{
		Name: s.Name, SourceType: "rule", SourceRef: refs.Rules.WatchingAndCheating(), EntityID: s.Entity,
	}
}

// RollSkill rolls a seat's skill for its total: a character through its sheet,
// a guard through its stat block.
func (c *tableChecker) RollSkill(ctx context.Context, in *tableplay.SkillAsk) (*tableplay.Score, error) {
	imposed := make([]dnd5eEvents.CheckModifierSource, 0, len(in.Imposed))
	for _, situation := range in.Imposed {
		imposed = append(imposed, c.source(situation))
	}
	roll := &resolution.SkillRollInput{Skill: in.Skill, Imposed: imposed, Roller: c.dice}
	if sheet, ok := npcSheet(c.scope.data, in.Member); ok {
		roll.Monster = sheet
	} else {
		record, err := c.held.load(ctx, c.sheets, "table seat", in.Member)
		if err != nil {
			return nil, err
		}
		roll.Character = record
	}
	out, err := resolution.RollSkill(ctx, roll)
	if err != nil {
		return nil, translateCheck(in.Member, err)
	}

	// What the roll changed on a sheet is kept, never dropped: nothing in a
	// Perception or Sleight of Hand roll is known to change one (see the PR),
	// but a change that did happen is the table's to save with the move.
	for _, dirty := range out.DirtyCharacters {
		c.held.hold(dirty)
	}
	for _, dirty := range out.DirtyMonsters {
		c.scope.replaceMonsterSheet(dirty)
	}

	return scoreOf(out)
}

// RollSave is the pin commit's stub: the module builds again, and answers no
// save. The next commit gives it its test and its body.
func (c *tableChecker) RollSave(context.Context, *tableplay.SaveAsk) (*tableplay.Score, error) {
	return nil, fmt.Errorf("%w: a save is not rolled yet", ErrInvalidSession)
}

// Worsen re-makes a standing roll at disadvantage, with one more die from the
// session's dice.
func (c *tableChecker) Worsen(ctx context.Context, in *tableplay.WorsenAsk) (*tableplay.Score, error) {
	var recorded encounter.RollCalculation
	if err := json.Unmarshal(in.Score.Roll, &recorded); err != nil {
		return nil, fmt.Errorf("%w: a standing roll that cannot be read: %v", ErrInvalidSession, err)
	}
	calculation, err := eventsCalculationFrom(&recorded)
	if err != nil {
		return nil, fmt.Errorf("%w: a standing roll that cannot be read: %v", ErrInvalidSession, err)
	}
	out, err := resolution.WorsenSkillRoll(ctx, &resolution.SkillRollWorsenInput{
		Roll:    &resolution.SkillRollOutput{Calculation: calculation},
		Imposed: c.source(in.Situation),
		Roller:  c.dice,
	})
	if err != nil {
		return nil, translateCheck(in.Situation.Entity, err)
	}

	return scoreOf(out)
}

// Passive is a seat's passive Perception: a guard's from its stored stat block,
// a character's from its sheet.
func (c *tableChecker) Passive(ctx context.Context, member string) (int, error) {
	if sheet, ok := npcSheet(c.scope.data, member); ok {
		return sheet.Senses.PassivePerception, nil
	}
	record, err := c.held.load(ctx, c.sheets, "table seat", member)
	if err != nil {
		return 0, err
	}
	passive, _, err := characterSheetReads(ctx, member, record)

	return passive, err
}

// scoreOf is a skill roll as tableplay keeps it: the total, and the sourced
// calculation as written, which tableplay never reads.
func scoreOf(out *resolution.SkillRollOutput) (*tableplay.Score, error) {
	// The roll is kept in the record's own shape (the one an act decodes), so
	// the calculation never needs decoding anywhere but the session.
	raw, err := json.Marshal(rollCalculationFor(out.Calculation))
	if err != nil {
		return nil, fmt.Errorf("%w: a roll that cannot be kept: %v", ErrInvalidSession, err)
	}

	return &tableplay.Score{Total: out.Total, Roll: raw}, nil
}

// translateCheck tells a refused roll in this package's words, with no inner
// sentinel reachable.
func translateCheck(member string, err error) error {
	return fmt.Errorf("%w: a roll for %s was refused: %v", ErrInvalidSession, member, err)
}

// eventsCalculationFrom is the inverse of rollCalculationFor: a recorded
// calculation back to the rulebook's, for a roll that is re-made.
func eventsCalculationFrom(recorded *encounter.RollCalculation) (*dnd5eEvents.RollCalculation, error) {
	out := &dnd5eEvents.RollCalculation{Total: recorded.Total}
	for _, component := range recorded.Components {
		source, err := eventsSourceFrom(component.Source)
		if err != nil {
			return nil, err
		}
		next := dnd5eEvents.RollComponent{Source: source, SubtractDice: component.SubtractDice}
		if component.Modifier != nil {
			value := *component.Modifier
			next.Modifier = &value
		}
		if trace := component.Dice; trace != nil {
			dice := &dnd5eEvents.DiceTrace{
				Notation: trace.Notation, DieSize: trace.DieSize,
				OriginalRolls: append([]int(nil), trace.OriginalRolls...),
				FinalRolls:    append([]int(nil), trace.FinalRolls...),
				KeptIndices:   append([]int(nil), trace.KeptIndices...), Subtotal: trace.Subtotal,
			}
			if len(dice.KeptIndices) == 0 {
				dice.KeptIndices = nil
			}
			for _, reroll := range trace.Rerolls {
				rerollSource, err := eventsSourceFrom(reroll.Source)
				if err != nil {
					return nil, err
				}
				dice.Rerolls = append(dice.Rerolls, dnd5eEvents.DiceReroll{
					DieIndex: reroll.DieIndex, Before: reroll.Before, After: reroll.After, Source: rerollSource,
				})
			}
			if trace.Keep != nil {
				keep := &dnd5eEvents.DiceKeep{Rule: dnd5eEvents.KeepRule(trace.Keep.Rule)}
				for _, granted := range trace.Keep.Granted {
					source, err := eventsSourceFrom(granted)
					if err != nil {
						return nil, err
					}
					keep.Granted = append(keep.Granted, source)
				}
				for _, imposed := range trace.Keep.Imposed {
					source, err := eventsSourceFrom(imposed)
					if err != nil {
						return nil, err
					}
					keep.Imposed = append(keep.Imposed, source)
				}
				dice.Keep = keep
			}
			next.Dice = dice
		}
		out.Components = append(out.Components, next)
	}

	return out, nil
}

func eventsSourceFrom(source encounter.RollSource) (dnd5eEvents.RollSource, error) {
	out := dnd5eEvents.RollSource{Name: source.Name, Label: source.Label, SourceID: source.SourceID}
	if source.Ref != "" {
		ref, err := core.ParseString(source.Ref)
		if err != nil {
			return out, err
		}
		out.Ref = ref
	}

	return out, nil
}
