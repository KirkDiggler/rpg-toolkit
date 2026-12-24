// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// Do is one thing an effect does: one of 5e's kinds. A kind is an answer,
// which changes what a question returns (advantage, a bonus, resistance),
// or a step, which the courier carries out (give a status, ask for a save,
// deal damage). Only this package's types are dos. Written as data, a do
// is an object named by "kind" with that kind's fields beside it.
type Do interface{ do() }

// Status is something a creature holds in 5e (a condition, feature, spell
// or item): its pools, the effects whose dos are 5e's kinds, and its
// endings.
type Status = effects.Status[Do]

// Effect is one effect of a [Status].
type Effect = effects.Effect[Do]

// Held is the statuses one creature holds, oldest first.
type Held = effects.Held[Do]

// Answer is what one effect of a held [Status] says to an event.
type Answer = effects.Answer[Do]

// Mode is an answer: it pushes a roll toward ModeAdvantage or
// ModeDisadvantage. [Cancel] combines several. Its kind is "mode".
type Mode struct {
	Toward effects.Value `json:"toward,omitempty"`
}

// Bonus is an answer: it pushes a number up or down by Amount and Dice: a
// roll, damage, or a number of the holder's being worked out. A negative
// amount pushes down. Dice is a bare string ("1d4"). [Sum] combines
// several. Its kind is "bonus".
type Bonus struct {
	Amount int    `json:"amount,omitempty"`
	Dice   string `json:"dice,omitempty"`
	// AmountFrom names a number of the holder's or the event's, such as
	// "con_mod", added to Amount. [Fill] reads it each time the effect
	// fires.
	AmountFrom string `json:"amount_from,omitempty"`
	// By picks the amount or the dice by a number, such as a class level.
	// [Fill] reads it each time the effect fires.
	By *Steps `json:"by,omitempty"`
}

// Steps picks a value by a number: the one written at the highest step
// that is not above the number. Dice {1: "1d6", 3: "2d6"} at 4 is "2d6".
type Steps struct {
	// Number names the number the step is read from.
	Number string `json:"number,omitempty"`
	// Amount is the amount at each step.
	Amount map[int]int `json:"amount,omitempty"`
	// Dice is the dice at each step.
	Dice map[int]string `json:"dice,omitempty"`
}

// String is b as its amount and dice, such as "{2 1d4}".
func (b Bonus) String() string { return fmt.Sprintf("{%d %s}", b.Amount, b.Dice) }

// Resistance is an answer to [Damaged]: the holder takes half. See
// [Taken]. Its kind is "resistance".
type Resistance struct{}

// Immunity is an answer to [Damaged]: the holder takes none. See [Taken].
// Its kind is "immunity".
type Immunity struct{}

// Vulnerability is an answer to [Damaged]: the holder takes double. See
// [Taken]. Its kind is "vulnerability".
type Vulnerability struct{}

// AutoFail is an answer: the roll fails without being rolled. Its kind is
// "auto_fail".
type AutoFail struct{}

// Become is an answer to [Sheet]: while the status is held, the holder's
// armor class, weapon and damage are these, not its own. Its kind is
// "become".
type Become struct {
	ArmorClass int           `json:"armor_class,omitempty"`
	Weapon     effects.Facts `json:"weapon,omitempty"`
	Damage     int           `json:"damage,omitempty"`
}

// Reroll is an answer to [Damage]: a damage die that shows Below or less is
// rolled again, once. The dice are the courier's to roll. Its kind is
// "reroll".
type Reroll struct {
	Below int `json:"below,omitempty"`
}

// Apply is a step: give the status called Status to someone. To is
// "holder", or a part the event names, such as "target" or "targets". With
// fills the given status's holes; the courier fills "giver" itself when
// With leaves it out. Link ties what is given to whatever else carries the
// same link. Its kind is "apply".
type Apply struct {
	Status string         `json:"status,omitempty"`
	To     string         `json:"to,omitempty"`
	With   map[string]any `json:"with,omitempty"`
	Link   string         `json:"link,omitempty"`
}

// End is a step: end statuses that someone holds: those called Status, or
// those that carry Link, or both. To is "holder", a part the event names,
// or "everyone". Its kind is "end".
type End struct {
	Status string `json:"status,omitempty"`
	Link   string `json:"link,omitempty"`
	To     string `json:"to,omitempty"`
}

// AskSave is a step: someone rolls a saving throw. To is "holder" or a part
// the event names, Ability is what they save with, and DC is what they must
// meet. The courier carries it out, then fires [SaveResult] back at the
// status that asked, with FacetSave (Passed or Failed) and FacetFor set to
// For. Its kind is "save".
type AskSave struct {
	To      string        `json:"to,omitempty"`
	Ability effects.Value `json:"ability,omitempty"`
	DC      int           `json:"dc,omitempty"`
	For     effects.Value `json:"for,omitempty"`
	// DCFrom names a number the event carries, such as "damage", to work
	// the DC out from: that number, halved (rounding down) if DCHalf, plus
	// DCPlus, and never below DC. Concentration is DC 10, from the damage,
	// halved. [Fill] works it out.
	DCFrom string `json:"dc_from,omitempty"`
	DCHalf bool   `json:"dc_half,omitempty"`
	DCPlus int    `json:"dc_plus,omitempty"`
}

// AskRoll is a step: someone rolls a d20 against a number, with nothing
// added. To is "holder" or a part the event names. The courier rolls, then
// fires [RollResult] back at the status that asked, with FacetRoll (Passed
// or Failed) and FacetFor set to For. Its kind is "roll".
type AskRoll struct {
	To      string        `json:"to,omitempty"`
	Against int           `json:"against,omitempty"`
	For     effects.Value `json:"for,omitempty"`
}

// Offer is a step: ask someone whether they want to do something. To is
// "holder" or a part the event names, For is what is offered, and Costs is
// what saying yes costs them. The courier does not ask someone who cannot
// pay, takes the cost on a yes, and fires [Choice] back at the status that
// offered, with FacetChoice (Yes or No) and FacetFor set to For. Its kind
// is "offer".
type Offer struct {
	To    string        `json:"to,omitempty"`
	For   effects.Value `json:"for,omitempty"`
	Costs effects.Cost  `json:"costs,omitempty"`
}

// MakeAttack is a step: the holder attacks someone. To is a part the event
// names. The courier carries it out with the holder's own weapon. Its kind
// is "strike".
type MakeAttack struct {
	To string `json:"to,omitempty"`
}

// DealDamage is a step: deal Amount damage of Type to someone the event
// names, such as "attacker" or "holder". Its kind is "damage".
type DealDamage struct {
	Amount int `json:"amount,omitempty"`
	// AmountFrom names a number the event carries, such as "damage", to
	// deal instead of Amount. [Fill] reads it.
	AmountFrom string        `json:"amount_from,omitempty"`
	Type       effects.Value `json:"type,omitempty"`
	To         string        `json:"to,omitempty"`
}

// String is d as amount, type and whom, such as "{5 cold attacker}".
func (d DealDamage) String() string { return fmt.Sprintf("{%d %s %s}", d.Amount, d.Type, d.To) }

// Stop is a step: stop what is happening. An attack does not land; a
// status being given does not take hold. The courier carries it out at the
// next point where the thing can still be stopped. Its kind is "cancel".
type Stop struct{}

// Move is a step: the holder moves Feet ("speed" is all it can be) away
// from someone the status names: Away is "giver". Its kind is "move".
type Move struct {
	Away string `json:"away,omitempty"`
	Feet string `json:"feet,omitempty"`
}

// Show is a step: something to be seen or heard while the status works,
// such as flames. The courier passes it on; no rule reads it. Its kind is
// "show".
type Show struct {
	What string `json:"what,omitempty"`
}

func (Mode) do()          {}
func (Bonus) do()         {}
func (Resistance) do()    {}
func (Immunity) do()      {}
func (Vulnerability) do() {}
func (AutoFail) do()      {}
func (Become) do()        {}
func (Reroll) do()        {}
func (Apply) do()         {}
func (End) do()           {}
func (AskSave) do()       {}
func (AskRoll) do()       {}
func (Offer) do()         {}
func (MakeAttack) do()    {}
func (DealDamage) do()    {}
func (Stop) do()          {}
func (Move) do()          {}
func (Show) do()          {}

// kind is one kind's name in data, its reader, and how to tell a do is one.
type kind struct {
	name string
	read func([]byte) (Do, error)
	is   func(Do) bool
}

// kindOf makes the kind called name, for dos of type E.
func kindOf[E Do](name string) kind {
	return kind{name: name, read: readKind[E], is: func(d Do) bool { _, ok := d.(E); return ok }}
}

// kinds is every kind a do can be.
var kinds = []kind{
	kindOf[Mode]("mode"),
	kindOf[Bonus]("bonus"),
	kindOf[Resistance]("resistance"),
	kindOf[Immunity]("immunity"),
	kindOf[Vulnerability]("vulnerability"),
	kindOf[AutoFail]("auto_fail"),
	kindOf[Become]("become"),
	kindOf[Reroll]("reroll"),
	kindOf[Apply]("apply"),
	kindOf[End]("end"),
	kindOf[AskSave]("save"),
	kindOf[AskRoll]("roll"),
	kindOf[Offer]("offer"),
	kindOf[MakeAttack]("strike"),
	kindOf[DealDamage]("damage"),
	kindOf[Stop]("cancel"),
	kindOf[Move]("move"),
	kindOf[Show]("show"),
}

// kindNamed is the kind called name.
func kindNamed(name string) (kind, bool) {
	for _, k := range kinds {
		if k.name == name {
			return k, true
		}
	}
	return kind{}, false
}

// nameOf is the name in data of d's kind.
func nameOf(d Do) (string, bool) {
	for _, k := range kinds {
		if k.is(d) {
			return k.name, true
		}
	}
	return "", false
}

// readKind decodes one do's fields into E, refusing a field E does not
// have.
func readKind[E Do](fields []byte) (Do, error) {
	var e E
	if err := strict(fields, &e); err != nil {
		return nil, err
	}
	return e, nil
}

// Of picks the dos of kind E out of dos, in order.
func Of[E Do](dos []Do) []E {
	var out []E
	for _, d := range dos {
		if e, ok := d.(E); ok {
			out = append(out, e)
		}
	}
	return out
}

// Cancel is how 5e combines modes: any advantage and any disadvantage
// cancel, however many of each. The answer is a fact value, so the next
// event can carry it as FacetMode: ModeAdvantage, ModeDisadvantage or
// ModeNormal.
func Cancel(pushes []Mode) effects.Value {
	adv, dis := false, false
	for _, p := range pushes {
		adv = adv || p.Toward == ModeAdvantage
		dis = dis || p.Toward == ModeDisadvantage
	}
	switch {
	case adv && !dis:
		return ModeAdvantage
	case dis && !adv:
		return ModeDisadvantage
	default:
		return ModeNormal
	}
}

// Sum is how 5e combines bonuses: the flat amounts added up, and the dice
// still to roll, in order. It never returns nil dice.
func Sum(pushes []Bonus) (int, []string) {
	amount, dice := 0, []string{}
	for _, p := range pushes {
		amount += p.Amount
		if p.Dice != "" {
			dice = append(dice, p.Dice)
		}
	}
	return amount, dice
}

// Taken is damage as the holder takes it, given what its statuses said to
// [Damaged]: nothing if any said [Immunity]; otherwise halved, rounding
// down, if any said [Resistance], and then doubled if any said
// [Vulnerability].
func Taken(damage int, said []Do) int {
	switch {
	case len(Of[Immunity](said)) > 0:
		return 0
	case len(Of[Resistance](said)) > 0:
		damage /= 2
	}
	if len(Of[Vulnerability](said)) > 0 {
		damage *= 2
	}
	return damage
}
