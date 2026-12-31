// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// What the courier in resolution needs from this package besides the
// kinds: a status's ref, the steps still to carry written down at a pause,
// a cost split between the turn's economy and the held pools, and the
// numbers a held status was given with.

// RefModule and RefType are the module and type of every status's ref:
// refs.Module and refs.TypeStatuses, defined there once, so status.RefOf(id)
// and refs.Statuses are the same ref.
const (
	RefModule = refs.Module
	RefType   = refs.TypeStatuses
)

// RefOf is the one ref a status is named by in roll sources, armor class
// components and ended addresses: {Module: "dnd5e", Type: "statuses", ID:
// id}. It never fails: the ref is valid by core.Ref's rules exactly when id
// is a valid ref id, which [CheckID] says, and [NewGame] refuses a rulebook
// status whose id is not one.
func RefOf(id string) *core.Ref {
	return &core.Ref{Module: RefModule, Type: RefType, ID: id}
}

// CheckID says whether id can name a status's ref by core.Ref's rules
// (letters, digits, underscore and dash; parts joined by ":"), and why not.
// The site compiler's ids ("marched-to-the-cells") pass; an id with a space
// does not.
func CheckID(id string) error {
	if _, err := core.NewRef(core.RefInput{Module: RefModule, Type: RefType, ID: id}); err != nil {
		return fmt.Errorf("status id %q cannot name a ref: %w", id, err)
	}
	return nil
}

// EncodeDos writes dos as data: a list of objects, each with its "kind"
// beside its fields, the form a status's "do" takes. The courier freezes
// the steps still to carry at a pause with it. It fails on a nil do or a
// value that is not a kind.
func EncodeDos(dos []Do) ([]byte, error) {
	out := make([]map[string]json.RawMessage, len(dos))
	for i, d := range dos {
		rec, err := encodeDo(d)
		if err != nil {
			return nil, fmt.Errorf("do %d: %w", i, err)
		}
		out[i] = rec
	}
	return json.Marshal(out)
}

// DecodeDos reads what [EncodeDos] wrote, the same dos again in order. It
// fails on text that is not a list of objects, and on a do with a missing
// or unknown kind or a field its kind does not have.
func DecodeDos(data []byte) ([]Do, error) {
	var recs []map[string]json.RawMessage
	if err := json.Unmarshal(data, &recs); err != nil {
		return nil, fmt.Errorf("decode dos: %w", err)
	}
	out := make([]Do, len(recs))
	for i, rec := range recs {
		d, err := decodeDo(rec)
		if err != nil {
			return nil, fmt.Errorf("do %d%w", i, err)
		}
		out[i] = d
	}
	return out, nil
}

// SplitCost splits a cost into three parts: the turn's economy (the
// resources named under [TurnCost]), the payer's pools (each resource key
// named under [PoolCost] and how many of it, taken from the payer's own
// sheet), both of which the courier prices through the payer's sheet, and
// the rest, which Held.Pay takes from held statuses. None is nil; cost is
// left alone.
func SplitCost(cost effects.Cost) (turn, payer map[string]int, held effects.Cost) {
	turn, payer, held = map[string]int{}, map[string]int{}, effects.Cost{}
	for name, amounts := range cost {
		switch name {
		case TurnCost:
			maps.Copy(turn, amounts)
			continue
		case PoolCost:
			maps.Copy(payer, amounts)
			continue
		}
		held[name] = maps.Clone(amounts)
	}
	return turn, payer, held
}

// GivenNumbers is the numbers st was given with: each of its Given values
// that is a whole number (an int, or a float64 or json.Number with no
// fraction, as a saved status reads back). Other values are left out.
func GivenNumbers(st Status) map[string]int {
	out := map[string]int{}
	for name, v := range st.Given {
		switch v := v.(type) {
		case int:
			out[name] = v
		case int64:
			out[name] = int(v)
		case float64:
			if v == math.Trunc(v) {
				out[name] = int(v)
			}
		case json.Number:
			if n, err := v.Int64(); err == nil {
				out[name] = int(n)
			}
		}
	}
	return out
}

// FillFor is [Fill] for the dos of the held status st: the numbers are
// numbers (the event's, with the holder's own beneath them) and over them
// [GivenNumbers] of st, so AskSave{DCFrom: "save_dc"} reads the DC st was
// given with. A name in both is st's: what the giver fixed for this giving
// (the caster's save DC) is more particular than what the event or the
// holder happens to carry under the same name. It fails as Fill does.
//
// The courier may put on an event only the numbers it supplies:
// [NumberDamage], [NumberRoll], [NumberWeaponDie] and [NumberSaveDC], and
// the holder's own (its ability modifiers, its levels). The given-only
// numbers ([NumberCasterSaveDC], [NumberDamageBonus], [NumberCritFrom],
// [NumberTurnEnds], [NumberUses]) come from the giving alone; [Game.Give]
// refuses a status that reads one its giving lacks.
func FillFor(st Status, dos []Do, numbers map[string]int) ([]Do, error) {
	all := maps.Clone(numbers)
	if all == nil {
		all = map[string]int{}
	}
	maps.Copy(all, GivenNumbers(st))
	return Fill(dos, all)
}
