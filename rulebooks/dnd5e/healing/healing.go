// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package healing resolves sourced healing arithmetic. Callers own payment and
// delivery; recipients own HP mutation. No spell or event bus is required.
package healing

import (
	"context"
	"fmt"
	"regexp"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// Context describes the healing source to contributing features. SpellLevel is
// zero for a cantrip and ignored unless Spell is true.
type Context struct {
	Spell      bool
	SpellLevel int
}

// Modifier is a fixed contribution with independently attributed provenance.
type Modifier struct {
	Source events.RollSource
	Amount int
}

// Declaration is one homogeneous pool and its sourced fixed contributions. A
// declaration with no Dice and at least one modifier is a fixed heal: it rolls
// nothing and gives exactly what its modifiers say. Ceiling, when set, is how
// high the heal may bring its recipient ([Ceiling]); nil heals up to the
// recipient's maximum, as every heal does.
type Declaration struct {
	Dice      string
	Modifiers []Modifier
	Ceiling   *Ceiling `json:",omitempty"`
}

// Ceiling is how high a heal may bring its recipient: Numerator over
// Denominator of its hit point maximum, rounded down. The Life cleric's
// Preserve Life is one half ("no higher than half its hit point maximum",
// 2014 PHB p.60); an author's place that heals a creature only so far
// (a shrine that mends to half, through a status's heal step) is its second
// user. The heal is worked out as ever; the one who delivers it gives the
// recipient no more than [Ceiling.Room].
type Ceiling struct {
	Numerator   int
	Denominator int
}

// Validate reports whether c is a fraction below the whole: a numerator of
// at least one, smaller than a positive denominator. A ceiling at the whole
// maximum is every heal's, so it is left out rather than written.
func (c Ceiling) Validate() error {
	if c.Numerator < 1 || c.Denominator < 1 || c.Numerator >= c.Denominator {
		return fmt.Errorf("healing ceiling %d/%d must be a fraction below the whole maximum: leave it out for a heal to the maximum",
			c.Numerator, c.Denominator)
	}
	return nil
}

// Room is how many hit points a recipient with current of maximum may regain
// under c: up to c of its maximum, rounded down, less what it has, and zero
// once it has that much.
func (c Ceiling) Room(current, maximum int) int {
	return max(0, maximum*c.Numerator/c.Denominator-current)
}

var notation = regexp.MustCompile(`^([1-9][0-9]*)d([1-9][0-9]*)$`)

func (d Declaration) pool() (int, int, error) {
	if d.Dice == "" && len(d.Modifiers) > 0 {
		return 0, 0, nil
	}
	parts := notation.FindStringSubmatch(d.Dice)
	if parts == nil {
		return 0, 0, fmt.Errorf("healing dice must be an unsigned homogeneous pool")
	}
	count, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, err
	}
	size, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, 0, err
	}
	return count, size, nil
}

// Validate checks the declaration without rolling.
func (d Declaration) Validate() error {
	if _, _, err := d.pool(); err != nil {
		return err
	}
	if d.Ceiling != nil {
		if err := d.Ceiling.Validate(); err != nil {
			return err
		}
	}
	for _, modifier := range d.Modifiers {
		value := modifier.Amount
		if err := events.ValidateRollCalculation(&events.RollCalculation{
			Components: []events.RollComponent{{Source: modifier.Source, Modifier: &value}}, Total: value,
		}); err != nil {
			return fmt.Errorf("healing modifier: %w", err)
		}
	}
	return nil
}

// Clone detaches mutable contributions and their source references.
func (d Declaration) Clone() Declaration {
	clone := d
	clone.Modifiers = append([]Modifier(nil), d.Modifiers...)
	if d.Ceiling != nil {
		ceiling := *d.Ceiling
		clone.Ceiling = &ceiling
	}
	for i := range clone.Modifiers {
		if ref := clone.Modifiers[i].Source.Ref; ref != nil {
			copied := *ref
			clone.Modifiers[i].Source.Ref = &copied
		}
	}
	return clone
}

// Resolve rolls a validated declaration and preserves every contribution.
// A negative sum restores zero HP; its adjustment is explicit in the trace.
func Resolve(ctx context.Context, declaration Declaration, source events.RollSource, roller dice.Roller) (*events.RollCalculation, error) {
	if err := declaration.Validate(); err != nil {
		return nil, err
	}
	if roller == nil {
		return nil, fmt.Errorf("healing requires a roller")
	}
	zero := 0
	if err := events.ValidateRollCalculation(&events.RollCalculation{Components: []events.RollComponent{{Source: source, Modifier: &zero}}}); err != nil {
		return nil, err
	}
	count, size, _ := declaration.pool()
	calculation := &events.RollCalculation{}
	if count > 0 {
		faces, err := roller.RollN(ctx, count, size)
		if err != nil {
			return nil, err
		}
		if len(faces) != count {
			return nil, fmt.Errorf("healing roller returned %d faces, want %d", len(faces), count)
		}
		total := 0
		for _, face := range faces {
			total += face
		}
		calculation.Total = total
		calculation.Components = []events.RollComponent{{
			Source: source, Dice: &events.DiceTrace{Notation: declaration.Dice, DieSize: size,
				OriginalRolls: append([]int(nil), faces...), FinalRolls: append([]int(nil), faces...), Subtotal: total},
		}}
	}
	for _, modifier := range declaration.Modifiers {
		value := modifier.Amount
		calculation.Components = append(calculation.Components, events.RollComponent{Source: modifier.Source, Modifier: &value})
		calculation.Total += value
	}
	if calculation.Total < 0 {
		adjustment := -calculation.Total
		floorSource := source
		floorSource.Label = "Healing cannot restore negative HP"
		calculation.Components = append(calculation.Components, events.RollComponent{Source: floorSource, Modifier: &adjustment})
		calculation.Total = 0
	}
	if err := events.ValidateRollCalculation(calculation); err != nil {
		return nil, err
	}
	return events.CloneRollCalculation(calculation), nil
}
