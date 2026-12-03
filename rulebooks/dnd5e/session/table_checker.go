// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// tableSituationRef is the ref the table's own sources of disadvantage carry
// into a roll. tableplay names the source but cannot import the rulebook's
// refs, so the session fills it: resolution refuses a source with no ref.
// "Watching and cheating at once" is a rule of the table, so it is a rules ref.
var tableSituationRef = &core.Ref{Module: refs.Module, Type: refs.TypeRules, ID: "watching_and_cheating"}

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
		Name: s.Name, SourceType: "rule", SourceRef: tableSituationRef, EntityID: s.Entity,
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

// Worsen re-makes a standing roll at disadvantage, with one more die from the
// session's dice.
func (c *tableChecker) Worsen(ctx context.Context, in *tableplay.WorsenAsk) (*tableplay.Score, error) {
	var calculation dnd5eEvents.RollCalculation
	if err := json.Unmarshal(in.Score.Roll, &calculation); err != nil {
		return nil, fmt.Errorf("%w: a standing roll that cannot be read: %v", ErrInvalidSession, err)
	}
	out, err := resolution.WorsenSkillRoll(ctx, &resolution.SkillRollWorsenInput{
		Roll:    &resolution.SkillRollOutput{Calculation: &calculation},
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
	raw, err := json.Marshal(out.Calculation)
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
