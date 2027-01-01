// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// HitDiceAnswer is one held status's answer to [HitDice]: what it adds to
// the hit points spent hit dice heal, named so the healing's calculation
// can show it as its own line.
type HitDiceAnswer struct {
	// Status is the answering status's id; Title is the title a player is
	// shown for it.
	Status, Title string
	// Giver is who gave it ([GiverHole]), "" when its giving named nobody
	// (a worn item's, a class's own).
	Giver string
	// Origin is what its giving recorded it came from ([OriginOf]).
	Origin Origin
	// Dice is the dice it adds, each rolled once, in order; Amount the flat
	// amount it adds.
	Dice   []string
	Amount int
	// Scale, when set, multiplies the whole healing, after every addition
	// (a Periapt of Wound Closure's doubling).
	Scale *Scale
}

// ReadHitDice loads saved over g ([Game.LoadHeld]) and asks the held
// statuses [HitDice], each answer's steps filled from numbers with the
// numbers its own status was given over them: one [HitDiceAnswer] for each
// answer that adds or scales, in the order held. A held status that
// cannot play in g loads inert and adds nothing. The character asks it
// only when at least one hit die is spent.
//
// It fails, naming the status, on an answer that Depends (the question
// carries no facts); on a bonus that subtracts or has a damage type, and
// on a scale below zero or over nothing, which hit dice healing cannot
// take; and on any other kind of answer, which it would otherwise drop.
func (g *Game) ReadHitDice(saved []Data, numbers map[string]int) ([]HitDiceAnswer, error) {
	held, err := g.LoadHeld(saved)
	if err != nil {
		return nil, err
	}
	answers, err := askSheet(held, effects.Event{Subject: HitDice}, numbers)
	if err != nil {
		return nil, err
	}
	var out []HitDiceAnswer
	for _, a := range answers {
		if a.State != effects.Applies || len(a.Do) == 0 {
			continue
		}
		read := HitDiceAnswer{Status: a.Status, Title: answerTitle(held, a)}
		if st, ok := heldNamed(held, a.Status); ok {
			read.Giver, _ = st.Given[GiverHole].(string)
			read.Origin = OriginOf(st)
		}
		for _, d := range a.Do {
			switch do := d.(type) {
			case Bonus:
				t := Tally([]Bonus{do})
				if len(t.Minus)+len(t.Typed) > 0 {
					return nil, fmt.Errorf("status: %q answers %s with a bonus that subtracts or has a damage type, which hit dice healing cannot take", a.Status, HitDice)
				}
				read.Dice = append(read.Dice, t.Dice...)
				read.Dice = append(read.Dice, t.Kept...)
				read.Amount += t.Amount
			case Scale:
				if do.Den < 1 || do.Num < 0 {
					return nil, fmt.Errorf("status: %q scales %s by %d/%d", a.Status, HitDice, do.Num, do.Den)
				}
				scale := do
				read.Scale = &scale
			default:
				return nil, fmt.Errorf("status: %q answers %s with a %T, which hit dice healing does not take", a.Status, HitDice, d)
			}
		}
		out = append(out, read)
	}
	return out, nil
}

// RulebookHitDice is [Game.ReadHitDice] over [RulebookGame], for a sheet
// read with no game: it fails closed on a held status the rulebook does
// not have ([ErrNotInGame]), as [RulebookLimits] does.
func RulebookHitDice(saved []Data, numbers map[string]int) ([]HitDiceAnswer, error) {
	if err := rulebookOnly(saved); err != nil {
		return nil, err
	}
	return RulebookGame().ReadHitDice(saved, numbers)
}

// heldNamed is the first status held called name.
func heldNamed(held Held, name string) (Status, bool) {
	for _, st := range held {
		if st.Name == name {
			return st, true
		}
	}
	return Status{}, false
}
