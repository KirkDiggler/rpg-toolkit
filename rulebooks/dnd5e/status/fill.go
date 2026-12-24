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
// numbers: the numbers the event carries and the holder's own. A
// [Bonus]'s AmountFrom is added to its Amount, its By picks its amount,
// dice and count, its AtLeast floors its amount, and its DieFrom with its
// Count becomes its Dice ("2d12"; no dice when the count is 0; an error
// when it already has Dice); a [Use]'s DiceBy picks its Dice; an [AskSave]'s
// DCFrom works out its DC; a [DealDamage]'s or a [Heal]'s AmountFrom
// replaces its Amount. A step below the lowest written leaves the value as
// written. ([Base]'s AmountFrom is read by [ArmorClassOf].) Each field Fill reads (and an
// AskSave's DCHalf and DCPlus with its DCFrom) is cleared once read.
// Other dos are returned as they are, and dos is left alone. It fails if
// a number a do names is not in numbers.
func Fill(dos []Do, numbers map[string]int) ([]Do, error) {
	number := func(name string) (int, error) {
		n, ok := numbers[name]
		if !ok {
			return 0, fmt.Errorf("no number called %q", name)
		}
		return n, nil
	}
	out := make([]Do, len(dos))
	for i, do := range dos {
		switch do := do.(type) {
		case Bonus:
			if do.AmountFrom != "" {
				n, err := number(do.AmountFrom)
				if err != nil {
					return nil, err
				}
				do.Amount, do.AmountFrom = do.Amount+n, ""
			}
			if do.By != nil {
				n, err := number(do.By.Number)
				if err != nil {
					return nil, err
				}
				for _, step := range slices.Sorted(maps.Keys(do.By.Amount)) {
					if step <= n {
						do.Amount = do.By.Amount[step]
					}
				}
				for _, step := range slices.Sorted(maps.Keys(do.By.Dice)) {
					if step <= n {
						do.Dice = do.By.Dice[step]
					}
				}
				for _, step := range slices.Sorted(maps.Keys(do.By.Count)) {
					if step <= n {
						do.Count = do.By.Count[step]
					}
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
				die, err := number(do.DieFrom)
				if err != nil {
					return nil, err
				}
				if do.Count > 0 && die > 0 {
					do.Dice = fmt.Sprintf("%dd%d", do.Count, die)
				}
				do.DieFrom, do.Count = "", 0
			}
			out[i] = do
		case AskSave:
			if do.DCFrom != "" {
				n, err := number(do.DCFrom)
				if err != nil {
					return nil, err
				}
				if do.DCHalf {
					n /= 2
				}
				do.DC, do.DCFrom, do.DCHalf, do.DCPlus = max(do.DC, n+do.DCPlus), "", false, 0
			}
			out[i] = do
		case Use:
			if do.DiceBy != nil {
				n, err := number(do.DiceBy.Number)
				if err != nil {
					return nil, err
				}
				for _, step := range slices.Sorted(maps.Keys(do.DiceBy.Dice)) {
					if step <= n {
						do.Dice = do.DiceBy.Dice[step]
					}
				}
				do.DiceBy = nil
			}
			out[i] = do
		case Heal:
			if do.AmountFrom != "" {
				n, err := number(do.AmountFrom)
				if err != nil {
					return nil, err
				}
				do.Amount, do.AmountFrom = n, ""
			}
			out[i] = do
		case DealDamage:
			if do.AmountFrom != "" {
				n, err := number(do.AmountFrom)
				if err != nil {
					return nil, err
				}
				do.Amount, do.AmountFrom = n, ""
			}
			out[i] = do
		default:
			out[i] = do
		}
	}
	return out, nil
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
