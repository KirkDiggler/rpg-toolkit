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

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// Effect is one status effect. Only this package's types are effects; a
// condition is a []Effect.
type Effect interface{ effect() }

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

// Advantage on the events On covers. On is alternatives; any one is enough.
type Advantage struct {
	On mechanics.Targets
}

// Disadvantage on the events On covers.
type Disadvantage struct {
	On mechanics.Targets
}

// AutoFail makes the rolls On covers fail without rolling.
type AutoFail struct {
	On mechanics.Targets
}

// Bonus adds Amount and Dice to what On covers: a roll, damage, or a number
// of the holder's being worked out. A negative amount subtracts. Dice is a
// bare string ("1d4") for now; the toolkit has a dice type.
type Bonus struct {
	On     mechanics.Targets
	Amount int
	Dice   string
}

// Resistance halves the damage On covers; it listens to Damaged.
type Resistance struct {
	On mechanics.Targets
}

func (Advantage) effect()    {}
func (Disadvantage) effect() {}
func (AutoFail) effect()     {}
func (Bonus) effect()        {}
func (Resistance) effect()   {}

// kinds maps each kind's name in data to the reader for its effect.
var kinds = map[string]func([]byte) (Effect, error){
	"advantage":    read[Advantage],
	"disadvantage": read[Disadvantage],
	"auto_fail":    read[AutoFail],
	"bonus":        read[Bonus],
	"resistance":   read[Resistance],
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
type Side struct {
	Held  []Effect
	Event mechanics.Event
}

// Mode runs advantage and disadvantage over every side of one roll. Any
// advantage and any disadvantage cancel, however many of each and whichever
// side they come from. The answer is a facet value, so the next event can
// carry it as FacetMode.
func Mode(sides ...Side) mechanics.Value {
	adv, dis := false, false
	for _, side := range sides {
		for _, h := range side.Held {
			switch h := h.(type) {
			case Advantage:
				adv = adv || h.On.Covers(side.Event)
			case Disadvantage:
				dis = dis || h.On.Covers(side.Event)
			}
		}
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

// Bonuses runs the held bonuses on e: the flat amounts summed, and the dice
// still to roll.
func Bonuses(held []Effect, e mechanics.Event) (int, []string) {
	amount, dice := 0, []string{}
	for _, h := range held {
		if b, ok := h.(Bonus); ok && b.On.Covers(e) {
			amount += b.Amount
			if b.Dice != "" {
				dice = append(dice, b.Dice)
			}
		}
	}
	return amount, dice
}

// Resists reports whether any held resistance covers e.
func Resists(held []Effect, e mechanics.Event) bool {
	for _, h := range held {
		if r, ok := h.(Resistance); ok && r.On.Covers(e) {
			return true
		}
	}
	return false
}

// AutoFails reports whether any held auto-fail covers e.
func AutoFails(held []Effect, e mechanics.Event) bool {
	for _, h := range held {
		if f, ok := h.(AutoFail); ok && f.On.Covers(e) {
			return true
		}
	}
	return false
}
