// Package status holds the status effects of the 5e rulebook: the small
// rules that conditions, spells and features are built from.
//
// Mission: name each rule a 5e status can impose, once, as data.
// Goals: a condition is a list of these; a caller can ask what applies.
// Anti-goals: no rolling, no timing, no sources, no conditions (tests
// compose them).
package status

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// Effect is one status effect: a push on the events it is on. Only this
// package's types are effects; a condition is a []Effect.
type Effect interface{ on() mechanics.Targets }

// The events 5e effects listen to, named from the holder's side.
const (
	Attack   mechanics.Subject = "attack"   // the holder attacks
	Attacked mechanics.Subject = "attacked" // the holder is attacked
	Damage   mechanics.Subject = "damage"   // the holder deals damage
	Damaged  mechanics.Subject = "damaged"  // the holder takes damage
	Save     mechanics.Subject = "save"     // the holder makes a saving throw
	Check    mechanics.Subject = "check"    // the holder makes an ability check

	// A number of the holder's being worked out is an event too.
	AbilityScore mechanics.Subject = "ability_score" // one of the holder's scores
	Speed        mechanics.Subject = "speed"         // the holder's speed

	TurnStart mechanics.Subject = "turn_start" // the holder's turn starts
)

// The facts 5e names about an event. An event says all that apply; an
// effect's when says only the ones it cares about.
const (
	FacetAbility   mechanics.Facet = "ability"    // an Ability
	FacetReach     mechanics.Facet = "reach"      // Melee or Ranged
	FacetFinesse   mechanics.Facet = "finesse"    // Yes when the weapon has it
	FacetHands     mechanics.Facet = "hands"      // One or Two
	FacetOtherHand mechanics.Facet = "other_hand" // Empty, Shield or Weapon
	FacetType      mechanics.Facet = "type"       // a DamageType

	// FacetMode is how the attack was rolled, once advantage and
	// disadvantage have cancelled: ModeAdvantage, ModeDisadvantage or
	// ModeNormal. A damage event carries its attack's mode.
	FacetMode mechanics.Facet = "mode"
	// FacetEnemyBesideTarget is Yes when another enemy of the creature being
	// attacked is within 5 feet of it and is not incapacitated. The enemy
	// need not be the attacker's ally: anyone hostile to the target counts.
	FacetEnemyBesideTarget mechanics.Facet = "enemy_beside_target"
)

// Ability is one of the six scores. It is a facet value.
type Ability = mechanics.Value

const (
	Str Ability = "str"
	Dex Ability = "dex"
	Con Ability = "con"
	Int Ability = "int"
	Wis Ability = "wis"
	Cha Ability = "cha"
)

// DamageType is a kind of damage. It is a facet value.
type DamageType = mechanics.Value

const (
	Bludgeoning DamageType = "bludgeoning"
	Piercing    DamageType = "piercing"
	Slashing    DamageType = "slashing"
	Fire        DamageType = "fire"
)

// The other facet values 5e uses.
const (
	Melee  mechanics.Value = "melee"
	Ranged mechanics.Value = "ranged"
	Yes    mechanics.Value = "yes"
	No     mechanics.Value = "no"
	One    mechanics.Value = "one"
	Two    mechanics.Value = "two"
	Empty  mechanics.Value = "empty"
	Shield mechanics.Value = "shield"
	Weapon mechanics.Value = "weapon"

	ModeAdvantage    mechanics.Value = "advantage"
	ModeDisadvantage mechanics.Value = "disadvantage"
	ModeNormal       mechanics.Value = "normal"
)

// Mode pushes the rolls On covers toward ModeAdvantage or ModeDisadvantage.
type Mode struct {
	On     mechanics.Targets
	Toward mechanics.Value
}

// AutoFail makes the rolls On covers fail without rolling.
type AutoFail struct {
	On mechanics.Targets
}

// Bonus pushes what On covers up or down by Amount and Dice: a roll, damage,
// or a number of the holder's being worked out. A negative amount pushes
// down. Dice is a bare string ("1d4") for now; the toolkit has a dice type.
type Bonus struct {
	On     mechanics.Targets
	Amount int
	Dice   string
}

// Resistance halves the damage On covers; it listens to Damaged.
type Resistance struct {
	On mechanics.Targets
}

// Remember makes the holder remember Fact as Value when an event On covers
// fires. What is remembered is a fact later events can be asked about.
type Remember struct {
	On    mechanics.Targets
	Fact  mechanics.Facet
	Value mechanics.Value
}

func (m Mode) on() mechanics.Targets       { return m.On }
func (f AutoFail) on() mechanics.Targets   { return f.On }
func (b Bonus) on() mechanics.Targets      { return b.On }
func (r Resistance) on() mechanics.Targets { return r.On }
func (r Remember) on() mechanics.Targets   { return r.On }

// kinds maps each kind's name in data to the reader for its effect.
var kinds = map[string]func([]byte) (Effect, error){
	"mode":       read[Mode],
	"auto_fail":  read[AutoFail],
	"bonus":      read[Bonus],
	"resistance": read[Resistance],
	"remember":   read[Remember],
}

// Decode reads effects written as data: a JSON array of objects, each named
// by "kind", with that kind's fields beside it. It fails on a missing or
// unknown kind, and on a field the kind does not have.
func Decode(data []byte) ([]Effect, error) {
	var recs []map[string]json.RawMessage
	if err := json.Unmarshal(data, &recs); err != nil {
		return nil, fmt.Errorf("decode effects: %w", err)
	}
	out := make([]Effect, 0, len(recs))
	for i, rec := range recs {
		var kind string
		if err := json.Unmarshal(rec["kind"], &kind); err != nil {
			return nil, fmt.Errorf("effect %d: no kind", i)
		}
		readKind, ok := kinds[kind]
		if !ok {
			return nil, fmt.Errorf("effect %d: unknown kind %q", i, kind)
		}
		delete(rec, "kind")
		fields, err := json.Marshal(rec)
		if err != nil {
			return nil, fmt.Errorf("effect %d (%s): %w", i, kind, err)
		}
		e, err := readKind(fields)
		if err != nil {
			return nil, fmt.Errorf("effect %d (%s): %w", i, kind, err)
		}
		out = append(out, e)
	}
	return out, nil
}

// read decodes one effect's fields into E, refusing a field E does not have.
func read[E Effect](fields []byte) (Effect, error) {
	var e E
	dec := json.NewDecoder(bytes.NewReader(fields))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		return nil, err
	}
	return e, nil
}

// Side is one creature asked about an event, named from its own side: the
// attacker's effects on its Attack, the target's effects on its Attacked.
// Memory is what the creature remembers; its facts are read beside the
// event's own.
type Side struct {
	Held   []Effect
	Memory mechanics.Facts
	Event  mechanics.Event
}

// asked is the event as this side's effects see it: its facts and what the
// creature remembers.
func (s Side) asked() mechanics.Event {
	facts := maps.Clone(s.Memory)
	if facts == nil {
		facts = mechanics.Facts{}
	}
	maps.Copy(facts, s.Event.Facts)
	return mechanics.Event{Subject: s.Event.Subject, Facts: facts}
}

// Pushes is the data half of running a kind: every held effect of kind E
// that covers its side's event. One roll can be asked of several sides.
func Pushes[E Effect](sides ...Side) []E {
	var out []E
	for _, side := range sides {
		asked := side.asked()
		for _, h := range side.Held {
			if e, ok := h.(E); ok && e.on().Covers(asked) {
				out = append(out, e)
			}
		}
	}
	return out
}

// Cancel is how 5e combines modes: any advantage and any disadvantage
// cancel, however many of each. The answer is a facet value, so the next
// event can carry it as FacetMode.
func Cancel(pushes []Mode) mechanics.Value {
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
// still to roll.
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

// Remembered is how memory combines: each push writes its fact, in the order
// held, and the last write wins. It returns the new memory and leaves the old
// one alone.
func Remembered(memory mechanics.Facts, pushes []Remember) mechanics.Facts {
	out := maps.Clone(memory)
	if out == nil {
		out = mechanics.Facts{}
	}
	for _, p := range pushes {
		out[p.Fact] = p.Value
	}
	return out
}
