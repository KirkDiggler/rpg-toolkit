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

// The facts 5e names about a roll. A roll being made says all that apply; an
// effect's target says only the ones it cares about.
const (
	FacetRoll      mechanics.Facet = "roll"       // a Roll
	FacetSide      mechanics.Facet = "side"       // a Side
	FacetAbility   mechanics.Facet = "ability"    // an Ability
	FacetReach     mechanics.Facet = "reach"      // Melee or Ranged
	FacetFinesse   mechanics.Facet = "finesse"    // Yes when the weapon has it
	FacetHands     mechanics.Facet = "hands"      // One or Two
	FacetOtherHand mechanics.Facet = "other_hand" // Empty, Shield or Weapon

	// FacetMode is how the attack was rolled, once advantage and
	// disadvantage have cancelled: ModeAdvantage, ModeDisadvantage or
	// ModeNormal. A damage roll carries its attack's mode.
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

// Roll is a kind of roll. It is a facet value.
type Roll = mechanics.Value

const (
	Attack Roll = "attack"
	Save   Roll = "save"
	Check  Roll = "check"
	Damage Roll = "damage"
)

// Side says whose roll it is. It is a facet value.
type Side = mechanics.Value

const (
	ByHolder      Side = "by_holder"
	AgainstHolder Side = "against_holder"
)

// The other facet values 5e uses.
const (
	Melee  mechanics.Value = "melee"
	Ranged mechanics.Value = "ranged"
	Yes    mechanics.Value = "yes"
	One    mechanics.Value = "one"
	Two    mechanics.Value = "two"
	Empty  mechanics.Value = "empty"
	Shield mechanics.Value = "shield"
	Weapon mechanics.Value = "weapon"
	No     mechanics.Value = "no"

	ModeAdvantage    mechanics.Value = "advantage"
	ModeDisadvantage mechanics.Value = "disadvantage"
	ModeNormal       mechanics.Value = "normal"
)

// DamageType is a kind of damage.
type DamageType string

const (
	Bludgeoning DamageType = "bludgeoning"
	Piercing    DamageType = "piercing"
	Slashing    DamageType = "slashing"
	Fire        DamageType = "fire"
)

// Advantage on the rolls On covers. On is alternatives; any one is enough.
type Advantage struct {
	On mechanics.Targets
}

// Disadvantage on the rolls On covers.
type Disadvantage struct {
	On mechanics.Targets
}

// AutoFail makes the rolls On covers fail without rolling.
type AutoFail struct {
	On mechanics.Targets
}

// RollBonus adds Amount and Dice to the rolls On covers. Dice is a bare
// string ("1d4") for now; the toolkit has a dice type.
type RollBonus struct {
	On     mechanics.Targets
	Amount int
	Dice   string
}

// SpeedZero sets the holder's speed to 0, whatever adds to it.
type SpeedZero struct{}

// Incapacitated means the holder can take no actions or reactions.
type Incapacitated struct{}

// AutoCrit turns a hit against the holder from within Within feet into a
// critical hit.
type AutoCrit struct {
	Within int
}

// AbilityBonus adds Amount to one ability score. A negative amount subtracts.
type AbilityBonus struct {
	Ability Ability
	Amount  int
}

// Resistance halves damage of one type taken by the holder.
type Resistance struct {
	Damage DamageType
}

// SpeedChange adds Feet to the holder's speed. A negative amount slows.
type SpeedChange struct {
	Feet int
}

func (Advantage) effect()     {}
func (Disadvantage) effect()  {}
func (AutoFail) effect()      {}
func (RollBonus) effect()     {}
func (SpeedZero) effect()     {}
func (Incapacitated) effect() {}
func (AutoCrit) effect()      {}
func (AbilityBonus) effect()  {}
func (Resistance) effect()    {}
func (SpeedChange) effect()   {}

// Decode reads effects written as data: a JSON array of objects, each named
// by "kind". It fails on a kind or a field it does not know. Only
// "roll_bonus" is read so far.
func Decode(data []byte) ([]Effect, error) {
	var recs []struct {
		Kind   string            `json:"kind"`
		On     mechanics.Targets `json:"on"`
		Amount int               `json:"amount"`
		Dice   string            `json:"dice"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&recs); err != nil {
		return nil, fmt.Errorf("decode effects: %w", err)
	}
	out := make([]Effect, 0, len(recs))
	for i, r := range recs {
		switch r.Kind {
		case "roll_bonus":
			out = append(out, RollBonus{On: r.On, Amount: r.Amount, Dice: r.Dice})
		default:
			return nil, fmt.Errorf("effect %d: unknown kind %q", i, r.Kind)
		}
	}
	return out, nil
}
