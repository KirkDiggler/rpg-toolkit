package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// on is short for an effect's targets and facts for a roll's facts, in
// these examples.
type (
	on    = mechanics.Targets
	facts = mechanics.Facts
)

// Conditions are data (conditions_test.go); the package has no Condition
// type. Paralyzed and blinded, held together.
func Example() {
	held := holding("paralyzed", "blinded")

	attackOnHolder := facts{s.FacetRoll: s.Attack, s.FacetSide: s.AgainstHolder, s.FacetAbility: s.Str}
	holderAttacks := facts{s.FacetRoll: s.Attack, s.FacetSide: s.ByHolder, s.FacetAbility: s.Str}
	dexSave := facts{s.FacetRoll: s.Save, s.FacetSide: s.ByHolder, s.FacetAbility: s.Dex}
	wisSave := facts{s.FacetRoll: s.Save, s.FacetSide: s.ByHolder, s.FacetAbility: s.Wis}

	fmt.Println("attack against holder:", mode(held, attackOnHolder))
	fmt.Println("holder attacks:", mode(held, holderAttacks))
	fmt.Println("dex save auto-fails:", autoFails(held, dexSave))
	fmt.Println("wis save auto-fails:", autoFails(held, wisSave))
	// Output:
	// attack against holder: advantage
	// holder attacks: disadvantage
	// dex save auto-fails: true
	// wis save auto-fails: false
}

// Rage, bless, giant strength and ray of frost, held together.
func Example_barbarian() {
	held := holding("rage", "bless", "giant strength", "ray of frost")

	strSave := facts{s.FacetRoll: s.Save, s.FacetSide: s.ByHolder, s.FacetAbility: s.Str}
	dexSave := facts{s.FacetRoll: s.Save, s.FacetSide: s.ByHolder, s.FacetAbility: s.Dex}
	attack := facts{s.FacetRoll: s.Attack, s.FacetSide: s.ByHolder, s.FacetAbility: s.Str}

	_, d := bonus(held, attack)
	fmt.Println("attack adds:", d)
	_, d = bonus(held, strSave)
	fmt.Println("str save:", mode(held, strSave), d)
	_, d = bonus(held, dexSave)
	fmt.Println("dex save:", mode(held, dexSave), d)
	fmt.Println("str +", abilityBonus(held, s.Str))
	fmt.Println("speed", speedChange(held))
	fmt.Println("resists slashing:", resists(held, s.Slashing))
	fmt.Println("resists fire:", resists(held, s.Fire))
	// Output:
	// attack adds: [1d4]
	// str save: advantage [1d4]
	// dex save: normal [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}

// bonus is what the held roll bonuses add to roll: a flat amount and dice.
func bonus(held []s.Effect, roll mechanics.Facts) (int, []string) {
	amount, dice := 0, []string{}
	for _, e := range held {
		if b, ok := e.(s.RollBonus); ok && b.On.Covers(roll) {
			amount += b.Amount
			if b.Dice != "" {
				dice = append(dice, b.Dice)
			}
		}
	}
	return amount, dice
}

func abilityBonus(held []s.Effect, a s.Ability) int {
	sum := 0
	for _, e := range held {
		if b, ok := e.(s.AbilityBonus); ok && b.Ability == a {
			sum += b.Amount
		}
	}
	return sum
}

func speedChange(held []s.Effect) int {
	sum := 0
	for _, e := range held {
		if c, ok := e.(s.SpeedChange); ok {
			sum += c.Feet
		}
	}
	return sum
}

func resists(held []s.Effect, d s.DamageType) bool {
	for _, e := range held {
		if r, ok := e.(s.Resistance); ok && r.Damage == d {
			return true
		}
	}
	return false
}

// mode is the caller's question: any advantage and any disadvantage cancel.
func mode(held []s.Effect, roll mechanics.Facts) string {
	adv, dis := false, false
	for _, e := range held {
		switch e := e.(type) {
		case s.Advantage:
			adv = adv || e.On.Covers(roll)
		case s.Disadvantage:
			dis = dis || e.On.Covers(roll)
		}
	}
	switch {
	case adv && !dis:
		return "advantage"
	case dis && !adv:
		return "disadvantage"
	default:
		return "normal"
	}
}

func autoFails(held []s.Effect, roll mechanics.Facts) bool {
	for _, e := range held {
		if f, ok := e.(s.AutoFail); ok && f.On.Covers(roll) {
			return true
		}
	}
	return false
}
