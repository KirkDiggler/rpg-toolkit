// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Fill is dos with every amount that is named or stepped looked up in
// numbers: the numbers the event carries and the holder's own (and, through
// [FillFor], the ones the status was given with). A [Bonus]'s By picks its
// amount, dice and count, then its AmountFrom is added to its amount (so a
// Bonus with both is the stepped amount plus the named number), its
// AtLeast floors its amount, and its DieFrom with its Count becomes its Dice ("2d12"; no dice
// when the count is 0; an error when it already has Dice); a [Use]'s DiceBy
// picks its Dice and its DiceAtLeastBy its DiceAtLeast; an [AskSave]'s DCFrom works out its DC; a [CritRange]'s
// FromNumber replaces its From; a [SeesThrough]'s FeetFrom replaces its
// Feet; a [Count]'s RoundsFrom replaces its Rounds;
// a [DealDamage]'s or a [Heal]'s AmountFrom
// replaces its Amount; an [Apply]'s WithBy writes each picked value into
// its With. A step below the lowest written leaves the value as
// written. ([Base]'s AmountFrom is read by [ArmorClassOf].)
//
// Each field Fill reads (and an AskSave's DCHalf and DCPlus with its
// DCFrom) is cleared once read. Other dos are returned as they are, and
// dos is left alone. It fails if a number a do names is not in numbers.
func Fill(dos []Do, numbers map[string]int) ([]Do, error) {
	number := func(name string) (int, bool, error) {
		n, ok := numbers[name]
		if !ok {
			return 0, false, fmt.Errorf("%w called %q", ErrNoNumber, name)
		}
		return n, true, nil
	}
	steps := func(by *Steps) (int, bool, error) { return number(by.Number) }
	out := make([]Do, len(dos))
	for i, do := range dos {
		switch do := do.(type) {
		case Bonus:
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
			if do.DiceAtLeastBy != nil {
				n, ok, err := steps(do.DiceAtLeastBy)
				if err != nil {
					return nil, err
				}
				if ok {
					do.DiceAtLeast = stepped(do.DiceAtLeastBy.Dice, n, do.DiceAtLeast)
				}
				do.DiceAtLeastBy = nil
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
		case SeesThrough:
			if do.FeetFrom != "" {
				n, ok, err := number(do.FeetFrom)
				if err != nil {
					return nil, err
				}
				if ok {
					do.Feet = n
				}
				do.FeetFrom = ""
			}
			out[i] = do
		case Apply:
			if len(do.WithBy) > 0 {
				with := maps.Clone(do.With)
				if with == nil {
					with = map[string]any{}
				}
				for _, key := range slices.Sorted(maps.Keys(do.WithBy)) {
					by := do.WithBy[key]
					n, _, err := steps(&by)
					if err != nil {
						return nil, err
					}
					if len(by.Dice) > 0 {
						if v := stepped(by.Dice, n, ""); v != "" {
							with[key] = v
						}
						continue
					}
					if v, ok := steppedOK(by.Amount, n); ok {
						with[key] = v
					}
				}
				do.With, do.WithBy = with, nil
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

// steppedOK is the value at the highest step of at not above n, and
// whether any step is that low.
func steppedOK(at map[int]int, n int) (int, bool) {
	v, ok := 0, false
	for _, step := range slices.Sorted(maps.Keys(at)) {
		if step <= n {
			v, ok = at[step], true
		}
	}
	return v, ok
}

// GiverHole is the one hole the courier fills itself when a status gives
// another: "$giver", who gave it, unless the giving's With says otherwise.
// The whole-set check does not ask a giving to fill it.
const GiverHole = "giver"

// SourceOf is who a held status's contribution to a roll or a number
// names as its source: who gave st (its Given[[GiverHole]], the caster of
// the Bless whose d4 lands on another's save), or holder, the creature
// holding st, when nothing named a giver (its own rage, a monster's
// trait). The host sets a roll term's source id with it.
func SourceOf(st Status, holder string) string {
	if giver, ok := st.Given[GiverHole].(string); ok && giver != "" {
		return giver
	}
	return holder
}

// OriginOf is what the held status st came from, as its giving recorded it
// ([FromHole]): the zero Origin when it recorded none. A host puts it on a
// roll term st contributes (the source's Origin) beside st's own ref. A held
// status's record always reads, since [Game.Give] refuses a giving whose
// "from" is not an origin; one that does not read is the zero Origin.
func OriginOf(st Status) Origin {
	o, _, err := fromOf(st.Given)
	if err != nil {
		return Origin{}
	}
	return o
}

// ErrNothingGiven is a giving that left out something only a giving
// supplies: one of the status's holes ("$giver", "$ward"), the count a
// resource is sized by, a number an effect reads only from its giving, or
// a text a host reads from it. What the status does was set when it was
// given, and this giving does not say it. A status seen on another
// creature without what it was given with is refused with it;
// [WhyNotGiven] is its words.
var ErrNothingGiven = errors.New("nothing given")

// ErrCannotRead is every refusal of [Game.Give] that is not
// [ErrNothingGiven]: an id the game does not have, a key of With the
// status has no use for, a value [Decode] refuses once the holes are
// filled, a from that is not an [Origin]'s text, a resource count or a
// read number given but not whole, an entry that does not read as JSON.
// None is a player's to fix; [WhyCannotRead] is its words. The error
// itself keeps the refusal's own text, for a host.
var ErrCannotRead = errors.New("cannot be read")

// also is err that is also is to errors.Is, reading as err alone: a
// refusal keeps its own words and is sorted by a sentinel.
type also struct{ err, is error }

// Error is the refusal's own words.
func (a also) Error() string { return a.err.Error() }

// Unwrap is the refusal and the sentinel it is sorted by.
func (a also) Unwrap() []error { return []error{a.err, a.is} }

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
			return nil, fmt.Errorf("%w for %q", ErrNothingGiven, v)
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
