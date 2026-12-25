// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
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
	// others is every other sheet of the run, read now, for a roll whose
	// roller carries a status or an effect its CASTER keeps up: resolution
	// refuses the roll unless that caster is in the cast. Nil hands in none.
	// It returns who it passed over beside them ([Manager.othersPassing]),
	// for the roll to name to the courier ([reachOf]).
	others func(ctx context.Context, roller string) ([]resolution.Participant, map[status.Origin]resolution.NotHandedInReason, error)
	// log is told every reach a roll let go of ([Manager.logReachDropped]).
	// Nil tells nobody, for a checker built without a manager.
	log func(seam string, drops []resolution.ReachDrop)
}

// newTableChecker is the checker for one verb's scope: the same sheets, the
// same dice, and the run's other sheets handed to a save beside its roller.
func (m *Manager) newTableChecker(scope *writeScope, sheets sheetStore, held *pendingSheets, dice *diceSeam) *tableChecker {
	return &tableChecker{
		scope: scope, sheets: sheets, held: held, dice: dice,
		others: func(
			ctx context.Context, roller string,
		) ([]resolution.Participant, map[status.Origin]resolution.NotHandedInReason, error) {
			return m.othersPassing(ctx, scope, sheets, held, roller)
		},
		log: m.logReachDropped,
	}
}

// source is a table situation as resolution reads it, with the session's ref.
func (c *tableChecker) source(s tableplay.Situation) dnd5eEvents.CheckModifierSource {
	return dnd5eEvents.CheckModifierSource{
		Name: s.Name, SourceType: "rule", SourceRef: refs.Rules.WatchingAndCheating(), EntityID: s.Entity,
	}
}

// RollSkill rolls a seat's skill for its total: a character through its sheet,
// a guard through its stat block.
//
// REACH DROPPED: a seated monster with no stat block is passed over and
// named to the courier ([reachOf]); a reach the courier lets go of through
// it is told to the host's log, one Warn line per drop
// ([Manager.logReachDropped]).
func (c *tableChecker) RollSkill(ctx context.Context, in *skillAsk) (*tableplay.Score, error) {
	imposed := make([]dnd5eEvents.CheckModifierSource, 0, len(in.Imposed))
	for _, situation := range in.Imposed {
		imposed = append(imposed, c.source(situation))
	}
	roll := &resolution.SkillRollInput{Skill: in.Skill, Imposed: imposed, Roller: c.dice}
	// The run's other sheets ride beside the roller, as a save's do: a roller
	// whose status or spell is kept up by another member is refused without that
	// member in the cast (rpg-toolkit#2897).
	if c.others != nil {
		others, passed, err := c.others(ctx, in.Member)
		if err != nil {
			return nil, err
		}
		roll.Others = others
		roll.NotHandedIn = notHandedIn(nil, others, placesOf(c.scope.data), passed)
	}
	if sheet, ok := npcSheet(c.scope.data, in.Member); ok {
		roll.Monster = sheet
	} else {
		record, err := c.held.load(ctx, c.sheets, "table seat", in.Member)
		if err != nil {
			return nil, err
		}
		roll.Character = record
	}
	game, err := c.scope.game()
	if err != nil {
		return nil, err
	}
	roll.Game = game
	roll.Places = placesOf(c.scope.data)
	out, err := resolution.RollSkill(ctx, roll)
	if err != nil {
		return nil, translateCheck(in.Member, err)
	}
	c.tell("skill_roll", out.ReachDropped)

	// What the roll changed on a sheet is kept, never dropped: nothing in a
	// Perception or Sleight of Hand roll is known to change one (see the PR),
	// but a change that did happen is the table's to save with the move.
	for _, dirty := range out.DirtyCharacters {
		c.held.hold(dirty)
	}
	for _, dirty := range out.DirtyMonsters {
		if err := c.scope.replaceMonsterSheet(dirty); err != nil {
			return nil, err
		}
	}
	if err := c.scope.landPlacesClosing(out.DirtyPlaces, out.PlacesEnded); err != nil {
		return nil, err
	}

	return scoreOf(out)
}

// RollSave rolls a seat's saving throw for its total through resolution: a
// character through its sheet, a guard through its stat block. THERE IS NO
// DIFFICULTY HERE: the game holds the bar and judges the total.
//
// REACH DROPPED: a seated monster with no stat block is passed over and
// named to the courier ([reachOf]); a reach the courier lets go of through
// it is told to the host's log, one Warn line per drop
// ([Manager.logReachDropped]).
//
// The run's other sheets are handed in beside the roller, as a check's are
// ([Manager.checkOthers]): a status or a spell on the roller whose caster keeps
// it up is only readable with that caster in the cast, and resolution refuses
// the roll without him. The ability is the game's own word, in full or the
// rulebook's short form, and anything else is refused before a die is spent.
func (c *tableChecker) RollSave(ctx context.Context, in *saveAsk) (*tableplay.Score, error) {
	ability, ok := abilityOfWord(in.Ability)
	if !ok {
		return nil, translateCheck(in.Member, fmt.Errorf("%q is not a rulebook ability", in.Ability))
	}
	roll := &resolution.SaveRollInput{Ability: ability, Roller: c.dice}
	if c.others != nil {
		others, passed, err := c.others(ctx, in.Member)
		if err != nil {
			return nil, err
		}
		roll.Others = others
		roll.NotHandedIn = notHandedIn(nil, others, placesOf(c.scope.data), passed)
	}
	if sheet, ok := npcSheet(c.scope.data, in.Member); ok {
		roll.Monster = sheet
	} else {
		record, err := c.held.load(ctx, c.sheets, "table seat", in.Member)
		if err != nil {
			return nil, err
		}
		roll.Character = record
	}
	game, err := c.scope.game()
	if err != nil {
		return nil, err
	}
	roll.Game = game
	roll.Places = placesOf(c.scope.data)
	out, err := resolution.RollSave(ctx, roll)
	if err != nil {
		return nil, translateCheck(in.Member, err)
	}
	c.tell("save_roll", out.ReachDropped)
	for _, dirty := range out.DirtyCharacters {
		c.held.hold(dirty)
	}
	for _, dirty := range out.DirtyMonsters {
		if err := c.scope.replaceMonsterSheet(dirty); err != nil {
			return nil, err
		}
	}
	if err := c.scope.landPlacesClosing(out.DirtyPlaces, out.PlacesEnded); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(rollCalculationFor(out.Calculation))
	if err != nil {
		return nil, fmt.Errorf("%w: a save that cannot be kept: %v", ErrInvalidSession, err)
	}

	return &tableplay.Score{Total: out.Total, Roll: raw}, nil
}

// tell hands the reaches a roll let go of to the checker's log, when it has one.
func (c *tableChecker) tell(seam string, drops []resolution.ReachDrop) {
	if c.log != nil {
		c.log(seam, drops)
	}
}

// abilityOfWord is the rulebook ability a game's word names: its full name
// ("constitution") or the rulebook's short one ("con"), in any case.
func abilityOfWord(word string) (abilities.Ability, bool) {
	word = strings.ToLower(strings.TrimSpace(word))
	for _, ability := range abilities.List() {
		if word == string(ability) || word == strings.ToLower(ability.Display()) {
			return ability, true
		}
	}

	return "", false
}

// Worsen re-makes a standing roll at disadvantage, with one more die from the
// session's dice.
func (c *tableChecker) Worsen(ctx context.Context, in *worsenAsk) (*tableplay.Score, error) {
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

// Passive is a seat's passive Perception: a guard's from its stored stat
// block, a character's from its sheet, each as its statuses leave it.
func (c *tableChecker) Passive(ctx context.Context, member string) (int, error) {
	game, err := c.scope.game()
	if err != nil {
		return 0, err
	}
	if sheet, ok := npcSheet(c.scope.data, member); ok {
		reads, err := monsterHeldReads(ctx, member, sheet, game)
		return reads.passive, err
	}
	record, err := c.held.load(ctx, c.sheets, "table seat", member)
	if err != nil {
		return 0, err
	}
	passive, _, err := characterSheetReads(ctx, member, record, game)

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
//
// A holder the roll had to reach and was not handed in is the run's broken
// invariant, named as every seam names it ([holderNotHandedIn]).
func translateCheck(member string, err error) error {
	if invalid := holderNotHandedIn(err); invalid != nil {
		return fmt.Errorf("a roll for %s: %w", member, invalid)
	}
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
