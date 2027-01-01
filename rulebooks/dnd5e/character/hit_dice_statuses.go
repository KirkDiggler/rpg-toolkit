// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// hitDiceAnswers is what the held statuses answer to [status.HitDice],
// read over the game the host gave the sheet ([Character.ReadStatusesIn])
// or, with none, the rulebook's, which fails closed on a held status it
// does not have ([status.ErrNotInGame]), as [Character.StatusLimits] does.
func (c *Character) hitDiceAnswers() ([]status.HitDiceAnswer, error) {
	var (
		answers []status.HitDiceAnswer
		err     error
	)
	if c.statusGame == nil {
		answers, err = status.RulebookHitDice(c.statuses, c.Numbers())
	} else {
		answers, err = c.statusGame.ReadHitDice(c.statuses, c.Numbers())
	}
	if err != nil {
		return nil, rpgerr.Wrapf(err, "hit dice cannot be rolled")
	}
	return answers, nil
}

// hitDiceStatusLines is components with a line for each held status's
// answer to [status.HitDice] (Song of Rest's die): its dice rolled once,
// its amount, each named by its status's title, carrying the status's ref
// and origin, and sourced to its giver (the rester when it names none).
// Every scale then multiplies the whole, additions included, rounding
// down once, as one line per scaling status adding the difference.
func (c *Character) hitDiceStatusLines(
	ctx context.Context, components []dnd5eEvents.RollComponent, answers []status.HitDiceAnswer, roller dice.Roller,
) ([]dnd5eEvents.RollComponent, error) {
	source := func(a status.HitDiceAnswer, label string) dnd5eEvents.RollSource {
		return dnd5eEvents.RollSource{Ref: status.RefOf(a.Status), Name: a.Title, Label: label,
			SourceID: cmp.Or(a.Giver, c.id), Origin: a.Origin}
	}
	for _, a := range answers {
		for _, notation := range a.Dice {
			n, size, err := parseDice(notation)
			if err != nil {
				return nil, rpgerr.WrapWithCode(err, rpgerr.CodeInternal, fmt.Sprintf("%s adds %q to hit dice healing", a.Status, notation))
			}
			faces, err := roller.RollN(ctx, n, size)
			if err != nil {
				return nil, rpgerr.Wrapf(err, "failed to roll %s", a.Title)
			}
			if len(faces) != n {
				return nil, rpgerr.Newf(rpgerr.CodeInternal, "rolled %d dice for %s, asked for %d", len(faces), a.Title, n)
			}
			subtotal := 0
			for _, face := range faces {
				subtotal += face
			}
			components = append(components, dnd5eEvents.RollComponent{
				Source: source(a, "Added once to hit dice healing"),
				Dice: &dnd5eEvents.DiceTrace{Notation: notation, DieSize: size, OriginalRolls: faces,
					FinalRolls: slices.Clone(faces), Subtotal: subtotal},
			})
		}
		if a.Amount != 0 {
			amount := a.Amount
			components = append(components, dnd5eEvents.RollComponent{
				Source: source(a, "Added once to hit dice healing"), Modifier: &amount})
		}
	}
	for _, a := range answers {
		if a.Scale == nil || a.Scale.Num == a.Scale.Den {
			continue
		}
		before := dnd5eEvents.NewRollCalculation(components).Total
		lift := before*a.Scale.Num/a.Scale.Den - before
		components = append(components, dnd5eEvents.RollComponent{
			Source:   source(a, fmt.Sprintf("Hit dice healing times %d/%d", a.Scale.Num, a.Scale.Den)),
			Modifier: &lift,
		})
	}
	return components, nil
}

// parseDice is notation ("1d6", "2d8") as a count of dice and their size.
func parseDice(notation string) (int, int, error) {
	count, size, ok := strings.Cut(notation, "d")
	if !ok {
		return 0, 0, fmt.Errorf("dice %q are not NdS", notation)
	}
	n, err := strconv.Atoi(cmp.Or(count, "1"))
	if err != nil || n < 1 {
		return 0, 0, fmt.Errorf("dice %q have no count", notation)
	}
	s, err := strconv.Atoi(size)
	if err != nil || s < 1 {
		return 0, 0, fmt.Errorf("dice %q have no size", notation)
	}
	return n, s, nil
}
