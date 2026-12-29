// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// act_roll.go is R17's ROLL: every die an act carries, said one way.
//
// A roll is built from the beat's own `calculation` — the sourced dice and
// modifiers the rulebook produced — through [decodeRollCalculation], the one
// decoder this package keeps for it. Nothing is re-added: Total is the
// calculation's authoritative total, and the faces are the ones it kept.

// Roll is one roll as an act states it.
type Roll struct {
	// Expression is the roll as dice and a flat modifier, "1d20+5", built
	// from the calculation's kept dice and its modifiers. "" when the beat
	// carried no calculation to build it from.
	Expression string

	// Dice are the faces that counted, in calculation order. A die a keep
	// rule discarded (the low face of advantage) is not here.
	Dice []int

	// Modifiers are the flat contributions, each named by its source.
	Modifiers []RollModifier

	// Total is the roll's result.
	Total int

	// Against is the number the roll was made against — a DC or an AC. Nil
	// for an unopposed roll: damage, healing, a table die.
	Against *int

	// Beaten is whether the roll beat Against, as the beat says it. Nil when
	// Against is nil.
	Beaten *bool

	// Of is the die size of a table roll, a roll of N on a table of N
	// entries. 0 otherwise.
	Of int

	// Influences are the advantage and disadvantage that shaped the roll,
	// each with its source, in the order the beat recorded them (R17: a roll
	// carries its sources). Read from the calculation's dice keep (Granted is
	// advantage, Imposed is disadvantage; a cancellation names both) — the
	// keep is the record (rpg-project#462 R1). A swing's retired
	// `advantage_sources`/`disadvantage_sources` keys are read only when its
	// calculation recorded no keep (attackPiece). Empty when nothing granted
	// or imposed either.
	Influences []RollInfluence

	// Terms are the roll's dice pools in calculation order, each with the
	// source that brought it: the d20, Bless's +1d4, Bane's -1d4 (R17). Dice
	// is these terms' faces concatenated. Empty when the beat carried no
	// calculation.
	Terms []RollDiceTerm
}

// RollDiceTerm is one dice pool of a roll and the source that brought it.
type RollDiceTerm struct {
	// Count is how many faces counted: len(Faces). A die a keep rule
	// discarded is not counted (advantage's d20 [7,15] is Count 1, Faces
	// [15]); the keep itself is the roll's Influences. DieSize is each die's
	// size.
	Count   int
	DieSize int
	// Faces are the faces that counted; a face a keep rule discarded is not
	// here.
	Faces []int
	// Subtract is true when the pool is taken from the total.
	Subtract bool
	// SourceRef is the source's full ref, verbatim.
	SourceRef string
	// SourceName is the source's display name.
	SourceName string
	// SourceID is the entity the source belongs to, when one was named.
	SourceID string
	// SourceLabel is the source's role within the calculation, when the
	// rulebook recorded one.
	SourceLabel string
	// OriginKind and OriginID are where a held status's source came from,
	// as [RollSource.OriginKind] says; both empty when none was recorded.
	OriginKind, OriginID string
	// Rolled is the pool as first rolled, before any reroll and any keep
	// rule: advantage's d20 [7,15], Great Weapon Fighting's 2d6 [1,5]
	// (#643 B). Faces are the faces that counted after both.
	Rolled []int
	// KeptIndices are the indices into Rolled whose final faces counted, in
	// order. Empty means every die was kept.
	KeptIndices []int
	// Rerolls are the dice of Rolled a feature replaced, each with its
	// source, in the order they happened.
	Rerolls []RollReroll
}

// RollReroll is one die of a pool rerolled, and the source that rerolled it
// (Great Weapon Fighting rerolling a 1).
type RollReroll struct {
	// DieIndex is the die's index into its term's Rolled.
	DieIndex int
	// Before is the face the die showed before the reroll; After is the face
	// the reroll produced.
	Before, After int
	// SourceRef is the rerolling source's full ref, verbatim.
	SourceRef string
	// SourceName is the rerolling source's display name.
	SourceName string
	// SourceID is the entity the source belongs to, when one was named.
	SourceID string
	// SourceLabel is the rerolling source's role within the calculation,
	// when the rulebook recorded one.
	SourceLabel string
	// OriginKind and OriginID are where a held status's source came from,
	// as [RollSource.OriginKind] says; both empty when none was recorded.
	OriginKind, OriginID string
}

// InfluenceKind is whether a source granted advantage or imposed
// disadvantage.
type InfluenceKind string

const (
	// InfluenceAdvantage is a source that granted advantage.
	InfluenceAdvantage InfluenceKind = "advantage"
	// InfluenceDisadvantage is a source that imposed disadvantage.
	InfluenceDisadvantage InfluenceKind = "disadvantage"
)

// RollInfluence is one source of advantage or disadvantage on a roll.
type RollInfluence struct {
	Kind InfluenceKind
	// SourceRef is the source's full ref, verbatim.
	SourceRef string
	// SourceID is the entity the source belongs to, when one was named.
	SourceID string
	// Name is the source's display name, as the keep recorded it. "" for a
	// beat's retired source keys, which carried none.
	Name string
	// SourceLabel is the source's role within the calculation, when the
	// rulebook recorded one.
	SourceLabel string
	// OriginKind and OriginID are where a held status's source came from,
	// as [RollSource.OriginKind] says; both empty when none was recorded.
	OriginKind, OriginID string
}

// RollModifier is one flat contribution to a roll, with its source (R17,
// "modifiers with sources"; #643 D).
type RollModifier struct {
	// Source is the contribution's source name ("Strength", "Fighter").
	Source string
	// Value is what it added.
	Value int
	// SourceRef is the source's full ref ("dnd5e:classes:fighter"),
	// verbatim. "" when the calculation named none.
	SourceRef string
	// SourceID is the entity the source belongs to, when one was named.
	SourceID string
	// SourceLabel is the source's role within the calculation ("Fighter
	// level"), when the rulebook recorded one.
	SourceLabel string
	// OriginKind and OriginID are where a held status's source came from,
	// as [RollSource.OriginKind] says; both empty when none was recorded.
	OriginKind, OriginID string
}

// errCalculation is a calculation present on a beat that does not replay.
var errCalculation = errors.New("calculation does not replay")

// rollOf builds a Roll from a beat's calculation, or from its bare faces and
// total when it carried none (a beat written before roll traces). against
// and beaten come from the beat; either may be nil.
func rollOf(calc json.RawMessage, faces []int, total int, against *int, beaten *bool) (*Roll, error) {
	roll := &Roll{Total: total, Against: against, Beaten: beaten}
	if against == nil {
		roll.Beaten = nil
	}
	if len(calc) == 0 || string(calc) == "null" {
		roll.Dice = faces
		return roll, nil
	}
	decoded, ok := decodeRollCalculation(calc)
	if !ok {
		return nil, errCalculation
	}
	roll.Total = decoded.Total
	var dice []string
	sum, mods := 0, false
	for _, c := range decoded.Components {
		if c.Dice != nil {
			kept := c.Dice.FinalRolls
			if len(c.Dice.KeptIndices) > 0 {
				kept = make([]int, 0, len(c.Dice.KeptIndices))
				for _, i := range c.Dice.KeptIndices {
					kept = append(kept, c.Dice.FinalRolls[i])
				}
			}
			roll.Dice = append(roll.Dice, kept...)
			roll.Terms = append(roll.Terms, RollDiceTerm{
				Count: len(kept), DieSize: c.Dice.DieSize, Faces: kept, Subtract: c.SubtractDice,
				SourceRef: c.Source.Ref, SourceName: c.Source.Name, SourceID: c.Source.SourceID,
				SourceLabel: c.Source.Label, OriginKind: c.Source.OriginKind, OriginID: c.Source.OriginID,
				Rolled: c.Dice.OriginalRolls, KeptIndices: c.Dice.KeptIndices, Rerolls: rerollsOf(c.Dice.Rerolls),
			})
			term := fmt.Sprintf("%dd%d", len(kept), c.Dice.DieSize)
			switch {
			case c.SubtractDice:
				term = "-" + term
			case len(dice) > 0:
				term = "+" + term
			}
			dice = append(dice, term)
		}
		if c.Dice != nil && c.Dice.Keep != nil {
			for _, g := range c.Dice.Keep.Granted {
				roll.Influences = append(roll.Influences, RollInfluence{Kind: InfluenceAdvantage, SourceRef: g.Ref, SourceID: g.SourceID, Name: g.Name, SourceLabel: g.Label, OriginKind: g.OriginKind, OriginID: g.OriginID})
			}
			for _, g := range c.Dice.Keep.Imposed {
				roll.Influences = append(roll.Influences, RollInfluence{Kind: InfluenceDisadvantage, SourceRef: g.Ref, SourceID: g.SourceID, Name: g.Name, SourceLabel: g.Label, OriginKind: g.OriginKind, OriginID: g.OriginID})
			}
		}
		if c.Modifier != nil {
			mods = true
			sum += *c.Modifier
			roll.Modifiers = append(roll.Modifiers, RollModifier{
				Source: c.Source.Name, Value: *c.Modifier,
				SourceRef: c.Source.Ref, SourceID: c.Source.SourceID, SourceLabel: c.Source.Label,
				OriginKind: c.Source.OriginKind, OriginID: c.Source.OriginID,
			})
		}
	}
	expression := strings.Join(dice, "")
	if mods {
		if sum >= 0 && expression != "" {
			expression += "+"
		}
		expression += strconv.Itoa(sum)
	}
	roll.Expression = expression
	return roll, nil
}

// rerollsOf is a pool's sourced rerolls as a term states them, nil for none.
func rerollsOf(rerolls []DiceReroll) []RollReroll {
	if len(rerolls) == 0 {
		return nil
	}
	out := make([]RollReroll, 0, len(rerolls))
	for _, r := range rerolls {
		out = append(out, RollReroll{
			DieIndex: r.DieIndex, Before: r.Before, After: r.After,
			SourceRef: r.Source.Ref, SourceName: r.Source.Name, SourceID: r.Source.SourceID,
			SourceLabel: r.Source.Label, OriginKind: r.Source.OriginKind, OriginID: r.Source.OriginID,
		})
	}
	return out
}

// intp is a pointer to v, for a roll's Against.
func intp(v int) *int { return &v }

// boolp is a pointer to v, for a roll's Beaten.
func boolp(v bool) *bool { return &v }

// facesOf is a lone face as a dice list, nil for no face.
func facesOf(face int) []int {
	if face == 0 {
		return nil
	}
	return []int{face}
}
