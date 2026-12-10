// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package machine

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/core"
)

// Recipe is one condition type as data: the states a machine moves through,
// the transitions between them, the trackers that feed the bag, and the
// bag's declared keys with their zero values. Every field is a value, so a
// recipe written as a Go literal and the same recipe written as JSON are one
// shape. Validate checks a recipe against a Vocabulary; Compile binds it.
type Recipe struct {
	Ref      core.Ref         `json:"ref"`
	Stacks   Stacks           `json:"stacks,omitzero"`
	Initial  string           `json:"initial"`
	Bag      Bag              `json:"bag"`
	Trackers []Tracker        `json:"trackers,omitzero"`
	States   map[string]State `json:"states"`
}

// State is one state of a recipe. Outputs are opaque JSON the machine never
// reads: they belong to the composer. Transitions run in order on each beat
// and the first whose guard applies wins. Entering a Terminal state ends the
// condition.
type State struct {
	Outputs     []jsontext.Value `json:"outputs,omitzero"`
	Transitions []Transition     `json:"transitions,omitzero"`
	Terminal    bool             `json:"terminal,omitzero"`
}

// Tracker sets the bool bag key Set to true when the beat On fires about the
// holder, as chosen by the selector About. It is idempotent within a turn: a
// flag already set stays set and reports no change.
type Tracker struct {
	On    Beat     `json:"on"`
	About Selector `json:"about"`
	Set   string   `json:"set"`
}

// Transition is read by the machine on its beat On, when the event is about
// the holder as chosen by About. A nil When always applies. When it applies
// its acts Do run on the bag and, if To names a state, the machine enters
// it. Reason is required when To is terminal and travels on the Transitioned
// event.
type Transition struct {
	On     Beat     `json:"on"`
	About  Selector `json:"about"`
	When   *Guard   `json:"when,omitzero"`
	To     string   `json:"to,omitzero"`
	Do     []Act    `json:"do,omitzero"`
	Reason string   `json:"reason,omitzero"`
}

// Guard is a node of a guard tree: all, any or not over child nodes, or one
// leaf. Exactly one field is set per node; Validate refuses any other count.
type Guard struct {
	All []Guard `json:"all,omitzero"`
	Any []Guard `json:"any,omitzero"`
	Not *Guard  `json:"not,omitzero"`

	Fact       *FactLeaf       `json:"fact,omitzero"`
	Bag        *BagLeaf        `json:"bag,omitzero"`
	Flag       string          `json:"flag,omitzero"`
	Rounds     *RoundsLeaf     `json:"rounds,omitzero"`
	ClassLevel *ClassLevelLeaf `json:"class_level,omitzero"`
}

// FactLeaf compares one vocabulary fact against Value with Op. A fact the
// vocabulary's reader reports unknown answers Depends.
type FactLeaf struct {
	Name  FactName `json:"name"`
	Op    Op       `json:"op"`
	Value Scalar   `json:"value"`
}

// BagLeaf compares a declared scalar bag key using the same typed operations as
// a fact. Missing or wrong-typed runtime values answer Depends, not false.
type BagLeaf struct {
	Key   string `json:"key"`
	Op    Op     `json:"op"`
	Value Scalar `json:"value"`
}

// RoundsLeaf compares the beat's round against the bag's anchor
// (KeyRoundActivated). Exactly one of SinceAnchor and WentBackwards is set.
// It answers Depends when the beat carries no round or nothing is anchored.
type RoundsLeaf struct {
	SinceAnchor   *IntOp `json:"since_anchor,omitzero"`
	WentBackwards bool   `json:"went_backwards,omitzero"`
}

// IntOp compares an int with Op against N.
type IntOp struct {
	Op Op  `json:"op"`
	N  int `json:"n"`
}

// ClassLevelLeaf compares a class level with Op against N. Class names an
// int fact of the vocabulary (the rulebook's class space); an unknown level
// answers Depends.
type ClassLevelLeaf struct {
	Class string `json:"class"`
	Op    Op     `json:"op"`
	N     int    `json:"n"`
}

// Act is one bag write a transition performs. Exactly one field is set.
//
//   - AnchorRound sets KeySawTurnEnd true, and sets KeyRoundActivated to
//     the beat's round only while it is zero and the beat carries a round
//     above zero: a late anchor, never a re-anchor.
//   - DeriveTurnsActive sets KeyTurnsActive to round - anchor + 1 when the
//     bag is anchored and the beat's round is at or after the anchor.
//   - ClearFlags sets each named bool key false.
//   - Set writes one declared key.
//   - Add changes a declared integer by a checked delta.
//   - Scale multiplies a declared integer by a whole ratio, with the rounding
//     said: down is toward the smaller number (floor), up toward the larger
//     (ceiling).
type Act struct {
	AnchorRound       bool      `json:"anchor_round,omitzero"`
	DeriveTurnsActive bool      `json:"derive_turns_active,omitzero"`
	ClearFlags        []string  `json:"clear_flags,omitzero"`
	Set               *SetAct   `json:"set,omitzero"`
	Add               *AddAct   `json:"add,omitzero"`
	Scale             *ScaleAct `json:"scale,omitzero"`
}

// Rounding says which way a scaled integer goes when the ratio leaves a
// remainder.
type Rounding string

const (
	// RoundDown goes toward the smaller number (floor): 5 halved is 2, and -5
	// halved is -3.
	RoundDown Rounding = "down"
	// RoundUp goes toward the larger number (ceiling): 5 halved is 3, and -5
	// halved is -2.
	RoundUp Rounding = "up"
)

// ScaleAct replaces the declared integer key Key with Key * Times / Over,
// rounded as Round says. Times and Over are each at least 1 and Round is
// required: a recipe always says which way an odd number goes. An overflow in
// Key * Times refuses the entire transition's acts before any of their writes
// become visible.
type ScaleAct struct {
	Key   string   `json:"key"`
	Times int      `json:"times"`
	Over  int      `json:"over"`
	Round Rounding `json:"round"`
}

// AddAct changes a declared integer key by Delta. Overflow refuses the entire
// transition's acts before any of their writes become visible.
type AddAct struct {
	Key   string `json:"key"`
	Delta int    `json:"delta"`
}

// SetAct writes Value to the declared bag key Key.
type SetAct struct {
	Key   string `json:"key"`
	Value Scalar `json:"value"`
}

// Beat names a topic a transition or tracker may listen to. The vocabulary
// supplies the names.
type Beat string

// Selector names which id on a beat's event must be the holder. The
// vocabulary lists the selectors each beat supports.
type Selector string

// Op is a comparison in a guard leaf.
type Op string

const (
	// OpEq is equality; it applies to bool, int and string facts.
	OpEq Op = "eq"
	// OpGte is greater-than-or-equal; it applies to int facts only.
	OpGte Op = "gte"
)

// FactName names a fact the vocabulary can read from a frame or event.
type FactName string

// Stacks declares a recipe's stacking identity.
type Stacks string

const (
	// StacksByRef (the default) means one condition per ref per holder.
	StacksByRef Stacks = "by_ref"
	// StacksBySource means one condition per ref per source per holder; it
	// requires a KeySourceID bag key.
	StacksBySource Stacks = "by_source"
)

// Bag keys the machine's own acts and leaves read and write.
const (
	// KeyRoundActivated is the round anchor: zero means not anchored.
	KeyRoundActivated = "round_activated"
	// KeySawTurnEnd records that the first turn end has passed.
	KeySawTurnEnd = "saw_turn_end"
	// KeyTurnsActive is the derived display count of turns since the anchor.
	KeyTurnsActive = "turns_active"
	// KeySourceID is the source qualifier a StacksBySource recipe requires.
	KeySourceID = "source_id"
)

// Bag is the state a condition's parts share and the condition persists.
// Values are bool, int or string.
type Bag map[string]any

// Clone returns a shallow copy of b; nil stays nil.
func (b Bag) Clone() Bag {
	if b == nil {
		return nil
	}
	out := make(Bag, len(b))
	for k, v := range b {
		out[k] = v
	}
	return out
}

// UnmarshalJSONFrom decodes a recipe, landing whole JSON numbers in the bag as
// int so a decoded recipe equals its Go literal. Leaf and set values are
// [Scalar]s and decode themselves.
func (r *Recipe) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type plain Recipe
	return json.UnmarshalDecode(dec, (*plain)(r), wholeNumbers)
}

// UnmarshalJSONFrom decodes a fact leaf. A Value that is not a bool, a whole
// number or a string is refused, naming the leaf.
func (f *FactLeaf) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type plain FactLeaf
	if err := json.UnmarshalDecode(dec, (*plain)(f)); err != nil {
		return fmt.Errorf("fact leaf: %w", err)
	}
	return nil
}

// UnmarshalJSONFrom decodes a bag leaf. A Value that is not a bool, a whole
// number or a string is refused, naming the leaf.
func (b *BagLeaf) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type plain BagLeaf
	if err := json.UnmarshalDecode(dec, (*plain)(b)); err != nil {
		return fmt.Errorf("bag leaf: %w", err)
	}
	return nil
}

// UnmarshalJSONFrom decodes a set act. A Value that is not a bool, a whole
// number or a string is refused, naming the act.
func (a *SetAct) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	type plain SetAct
	if err := json.UnmarshalDecode(dec, (*plain)(a)); err != nil {
		return fmt.Errorf("set act: %w", err)
	}
	return nil
}

// wholeNumbers decodes a JSON number held in an `any` (a bag value) as int
// when it is a whole number in range, and as float64 otherwise, which Validate
// refuses.
var wholeNumbers = json.WithUnmarshalers(json.UnmarshalFromFunc(func(dec *jsontext.Decoder, v *any) error {
	if dec.PeekKind() != '0' {
		return errors.ErrUnsupported // not a number: the default decoding applies
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if n, err := strconv.ParseInt(tok.String(), 10, 0); err == nil && n >= math.MinInt && n <= math.MaxInt {
		*v = int(n)
		return nil
	}
	f, err := tok.Float()
	if err != nil {
		return err
	}
	*v = f
	return nil
}))
