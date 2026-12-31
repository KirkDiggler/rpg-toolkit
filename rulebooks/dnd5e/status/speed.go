// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"errors"
	"fmt"
)

// A creature's speed is a question its statuses answer ([Speed]), asked
// when it is read and never stored: the sheet's own speed (a race's, a
// stat block's) with what each held status says on top. [ReadSheet] asks
// it with the sheet's armor facts and answers [SheetRead].Speed;
// [SpeedOf] is the one place the answers become a number.

// SpeedSaid is one status's filled answer to [Speed]: the status, the
// title a player is shown for it, and the do it answered ([Bonus] or
// [Scale]; any other kind says nothing of speed).
type SpeedSaid struct {
	Status, Title string
	Do            Do
}

// SpeedInput is what [SpeedOf] works a speed out from: the sheet's own
// speed in feet (Base) and what the held statuses said to [Speed], in the
// order held, each filled ([FillFor]).
type SpeedInput struct {
	Base int
	Said []SpeedSaid
}

// SheetSpeedTitle is what a player is shown for the first line of every
// speed's breakdown, the sheet's own walking speed before any status (a
// race's, a stat block's).
const SheetSpeedTitle = "Walking speed"

// SpeedPart is one line of a speed's breakdown: the sheet's own speed
// (Status "", Title [SheetSpeedTitle]), a status's addition (Add, negative for a subtracting
// [Bonus]), or a status's [Scale] (Num/Den, Den at least 1).
type SpeedPart struct {
	Status, Title string
	Add           int
	Num, Den      int
}

// Scaled is whether p is a [Scale]'s line rather than an addition.
func (p SpeedPart) Scaled() bool { return p.Den > 0 }

// SpeedRead is a creature's speed now: Feet, and the Parts it is made of
// in the order they are applied. Feet is worked out from Parts, so a
// breakdown never disagrees with its total.
type SpeedRead struct {
	Feet  int
	Parts []SpeedPart
}

// SpeedOf is the speed a creature has now, and its breakdown. The order is
// written once, here:
//
//  1. the sheet's own speed;
//  2. plus every [Bonus] amount (Unarmored Movement's +10);
//  3. times every [Scale] (exhaustion's 1/2), multiplied together, rounded
//     down to the foot once at the end, never below 0.
//
// So 30 + 10 halved is 20, 35 halved is 17 (not 15: the rounding is to the
// foot, not to a 5-foot square), and a Scale of 0 makes the speed 0
// whatever is added. A status whose answers come to nothing (a Bonus of 0, a Scale of
// 1/1) adds no line.
//
// Errors: a nil input; a [Bonus] with dice or a damage type, which a speed
// cannot be; a [Scale] whose Den is below 1 or Num below 0.
func SpeedOf(in *SpeedInput) (*SpeedRead, error) {
	if in == nil {
		return nil, errors.New("status: a speed needs an input")
	}
	parts := []SpeedPart{{Title: SheetSpeedTitle, Add: in.Base}}
	var scales []SpeedPart
	for _, s := range in.Said {
		switch do := s.Do.(type) {
		case Bonus:
			t := Tally([]Bonus{do})
			if len(t.Dice)+len(t.Kept)+len(t.Minus)+len(t.Typed) > 0 {
				return nil, fmt.Errorf("status: %q answers speed with dice or a typed bonus, which a speed cannot be", s.Status)
			}
			if t.Amount != 0 {
				parts = append(parts, SpeedPart{Status: s.Status, Title: s.Title, Add: t.Amount})
			}
		case Scale:
			if do.Den < 1 || do.Num < 0 {
				return nil, fmt.Errorf("status: %q scales speed by %d/%d", s.Status, do.Num, do.Den)
			}
			if do.Num != do.Den {
				scales = append(scales, SpeedPart{Status: s.Status, Title: s.Title, Num: do.Num, Den: do.Den})
			}
		}
	}
	parts = append(parts, scales...)
	return &SpeedRead{Feet: speedFeet(parts), Parts: parts}, nil
}

// speedFeet is the speed parts come to, in [SpeedOf]'s order: the sum of
// the additions, times the product of the scales, rounded down once, never
// below 0.
func speedFeet(parts []SpeedPart) int {
	sum, num, den := 0, 1, 1
	for _, p := range parts {
		if p.Scaled() {
			num, den = num*p.Num, den*p.Den
			continue
		}
		sum += p.Add
	}
	return max(0, sum*num/den)
}
