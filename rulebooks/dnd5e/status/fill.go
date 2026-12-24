// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Fill is dos with every amount that is named or stepped looked up in
// numbers: the numbers the event carries and the holder's own (and, through
// [FillFor], the ones the status was given with). A [Bonus]'s AmountFrom is
// added to its Amount, its By picks its amount, dice and count (not read at
// all when By.Unless names a number that is there), its AtLeast floors its
// amount, and its DieFrom with its Count becomes its Dice ("2d12"; no dice
// when the count is 0; an error when it already has Dice); a [Use]'s DiceBy
// picks its Dice; an [AskSave]'s DCFrom works out its DC; a [CritRange]'s
// FromNumber replaces its From; a [Count]'s RoundsFrom replaces its Rounds;
// a [DealDamage]'s or a [Heal]'s AmountFrom
// replaces its Amount. A step below the lowest written leaves the value as
// written. ([Base]'s AmountFrom is read by [ArmorClassOf].)
//
// A name that ends in "?" ("damage_bonus?") is optional: when numbers has
// no such number, that part is left as written. That is how "this number
// if given, else that" is written: CritRange{From: 19, FromNumber:
// "crit_from?"} is 19 unless the giving said otherwise; Bonus{AmountFrom:
// "damage_bonus?", By: &Steps{Number: "barbarian_level", Unless:
// "damage_bonus", ...}} is the given damage_bonus, else the steps.
//
// Each field Fill reads (and an AskSave's DCHalf and DCPlus with its
// DCFrom) is cleared once read, whether or not an optional number was
// there. Other dos are returned as they are, and dos is left alone. It
// fails if a number a do names without "?" is not in numbers.
func Fill(dos []Do, numbers map[string]int) ([]Do, error) {
	number := func(name string) (int, bool, error) {
		base, optional := strings.CutSuffix(name, "?")
		n, ok := numbers[base]
		if !ok && !optional {
			return 0, false, fmt.Errorf("no number called %q", base)
		}
		return n, ok, nil
	}
	steps := func(by *Steps) (int, bool, error) {
		if by.Unless != "" {
			if _, there := numbers[strings.TrimSuffix(by.Unless, "?")]; there {
				return 0, false, nil
			}
		}
		return number(by.Number)
	}
	out := make([]Do, len(dos))
	for i, do := range dos {
		switch do := do.(type) {
		case Bonus:
			if do.AmountFrom != "" {
				n, ok, err := number(do.AmountFrom)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Amount += n
				}
				do.AmountFrom = ""
			}
			if do.By != nil {
				n, ok, err := steps(do.By)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Amount = stepped(do.By.Amount, n, do.Amount)
					do.Dice = stepped(do.By.Dice, n, do.Dice)
					do.Count = stepped(do.By.Count, n, do.Count)
				}
				do.By = nil
			}
			if do.AtLeast != nil {
				do.Amount, do.AtLeast = max(do.Amount, *do.AtLeast), nil
			}
			if do.DieFrom != "" {
				if do.Dice != "" {
					return nil, fmt.Errorf("a bonus with dice %q cannot take its die from %q too", do.Dice, do.DieFrom)
				}
				die, ok, err := number(do.DieFrom)
				if err != nil {
					return nil, err
				}
				if ok && do.Count > 0 && die > 0 {
					do.Dice = fmt.Sprintf("%dd%d", do.Count, die)
				}
				do.DieFrom, do.Count = "", 0
			}
			out[i] = do
		case AskSave:
			if do.DCFrom != "" {
				n, ok, err := number(do.DCFrom)
				if err != nil {
					return nil, err
				}
				if ok {
					if do.DCHalf {
						n /= 2
					}
					do.DC = max(do.DC, n+do.DCPlus)
				}
				do.DCFrom, do.DCHalf, do.DCPlus = "", false, 0
			}
			out[i] = do
		case Use:
			if do.DiceBy != nil {
				n, ok, err := steps(do.DiceBy)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Dice = stepped(do.DiceBy.Dice, n, do.Dice)
				}
				do.DiceBy = nil
			}
			out[i] = do
		case CritRange:
			if do.FromNumber != "" {
				n, ok, err := number(do.FromNumber)
				if err != nil {
					return nil, err
				}
				if ok {
					do.From = n
				}
				do.FromNumber = ""
			}
			out[i] = do
		case Count:
			if do.RoundsFrom != "" {
				n, ok, err := number(do.RoundsFrom)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Rounds = n
				}
				do.RoundsFrom = ""
			}
			out[i] = do
		case Heal:
			if do.AmountFrom != "" {
				n, ok, err := number(do.AmountFrom)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Amount = n
				}
				do.AmountFrom = ""
			}
			out[i] = do
		case DealDamage:
			if do.AmountFrom != "" {
				n, ok, err := number(do.AmountFrom)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Amount = n
				}
				do.AmountFrom = ""
			}
			out[i] = do
		default:
			out[i] = do
		}
	}
	return out, nil
}

// stepped is the value at the highest step of at not above n, or was when
// no step is that low.
func stepped[V any](at map[int]V, n int, was V) V {
	for _, step := range slices.Sorted(maps.Keys(at)) {
		if step <= n {
			was = at[step]
		}
	}
	return was
}

// GiverHole is the one hole the courier fills itself when a status gives
// another: "$giver", who gave it, unless the giving's With says otherwise.
// The whole-set check does not ask a giving to fill it.
const GiverHole = "giver"

// fillHoles returns v, a status's JSON tree, with every hole replaced from
// with. A hole is a string that starts with "$", such as "$ward", anywhere
// a value goes; it is replaced by the value of that name, whatever its
// type. It fails on a hole that with leaves empty.
func fillHoles(v any, with map[string]any) (any, error) {
	return walkHoles(v, func(name string) (any, bool) {
		value, ok := with[name]
		return value, ok
	})
}

// walkHoles returns v with every hole replaced by what fill gives for its
// name. Maps and slices in v are changed in place. It fails on the first
// hole, in order of key, that fill has nothing for.
func walkHoles(v any, fill func(name string) (any, bool)) (any, error) {
	switch v := v.(type) {
	case string:
		name, isHole := strings.CutPrefix(v, "$")
		if !isHole {
			return v, nil
		}
		value, ok := fill(name)
		if !ok {
			return nil, fmt.Errorf("nothing given for %q", v)
		}
		return value, nil
	case []any:
		for i := range v {
			var err error
			if v[i], err = walkHoles(v[i], fill); err != nil {
				return nil, err
			}
		}
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			var err error
			if v[key], err = walkHoles(v[key], fill); err != nil {
				return nil, err
			}
		}
	}
	return v, nil
}
