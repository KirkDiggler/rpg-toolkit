package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Conditions are composed here, in the test, from status effects. The
// package has no Condition type; a condition is just the list.
func Example() {
	paralyzed := []status.Effect{
		status.Incapacitated{},
		status.SpeedZero{},
		status.AutoFail{Save: status.Str},
		status.AutoFail{Save: status.Dex},
		status.Advantage{Roll: status.Attack, Side: status.AgainstHolder},
		status.AutoCrit{Within: 5},
	}
	blinded := []status.Effect{
		status.Advantage{Roll: status.Attack, Side: status.AgainstHolder},
		status.Disadvantage{Roll: status.Attack, Side: status.ByHolder},
	}

	held := append(append([]status.Effect{}, paralyzed...), blinded...)

	fmt.Println("attack against holder:", mode(held, status.Attack, status.AgainstHolder))
	fmt.Println("holder attacks:", mode(held, status.Attack, status.ByHolder))
	fmt.Println("dex save auto-fails:", autoFails(held, status.Dex))
	fmt.Println("wis save auto-fails:", autoFails(held, status.Wis))
	// Output:
	// attack against holder: advantage
	// holder attacks: disadvantage
	// dex save auto-fails: true
	// wis save auto-fails: false
}

// Rage, bless and ray of frost, held together. Rage's "advantage on
// strength checks and saves" and its "+2 melee damage" cannot be said yet:
// Advantage has no ability, and there is no damage bonus.
func Example_barbarian() {
	rage := []status.Effect{
		status.Resistance{Damage: status.Bludgeoning},
		status.Resistance{Damage: status.Piercing},
		status.Resistance{Damage: status.Slashing},
	}
	bless := []status.Effect{
		status.RollBonus{Roll: status.Attack, Side: status.ByHolder, Dice: "1d4"},
		status.RollBonus{Roll: status.Save, Side: status.ByHolder, Dice: "1d4"},
	}
	giantStrength := []status.Effect{status.AbilityBonus{Ability: status.Str, Amount: 2}}
	rayOfFrost := []status.Effect{status.SpeedChange{Feet: -10}}

	var held []status.Effect
	for _, c := range [][]status.Effect{rage, bless, giantStrength, rayOfFrost} {
		held = append(held, c...)
	}

	fmt.Println("attack adds:", dice(held, status.Attack, status.ByHolder))
	fmt.Println("str +", abilityBonus(held, status.Str))
	fmt.Println("speed", speedChange(held))
	fmt.Println("resists slashing:", resists(held, status.Slashing))
	fmt.Println("resists fire:", resists(held, status.Fire))
	// Output:
	// attack adds: [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}

func dice(held []status.Effect, r status.Roll, s status.Side) []string {
	var out []string
	for _, e := range held {
		if b, ok := e.(status.RollBonus); ok && b.Roll == r && b.Side == s {
			out = append(out, b.Dice)
		}
	}
	return out
}

func abilityBonus(held []status.Effect, a status.Ability) int {
	sum := 0
	for _, e := range held {
		if b, ok := e.(status.AbilityBonus); ok && b.Ability == a {
			sum += b.Amount
		}
	}
	return sum
}

func speedChange(held []status.Effect) int {
	sum := 0
	for _, e := range held {
		if c, ok := e.(status.SpeedChange); ok {
			sum += c.Feet
		}
	}
	return sum
}

func resists(held []status.Effect, d status.DamageType) bool {
	for _, e := range held {
		if r, ok := e.(status.Resistance); ok && r.Damage == d {
			return true
		}
	}
	return false
}

// mode is the caller's question: any advantage and any disadvantage cancel.
func mode(held []status.Effect, r status.Roll, s status.Side) string {
	adv, dis := false, false
	for _, e := range held {
		switch e := e.(type) {
		case status.Advantage:
			adv = adv || (e.Roll == r && e.Side == s)
		case status.Disadvantage:
			dis = dis || (e.Roll == r && e.Side == s)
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

func autoFails(held []status.Effect, a status.Ability) bool {
	for _, e := range held {
		if f, ok := e.(status.AutoFail); ok && f.Save == a {
			return true
		}
	}
	return false
}
