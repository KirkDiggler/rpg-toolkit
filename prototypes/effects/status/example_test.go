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
		status.AutoFail{On: status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Str}},
		status.AutoFail{On: status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Dex}},
		status.Advantage{On: status.Target{Roll: status.Attack, Side: status.AgainstHolder}},
		status.AutoCrit{Within: 5},
	}
	blinded := []status.Effect{
		status.Advantage{On: status.Target{Roll: status.Attack, Side: status.AgainstHolder}},
		status.Disadvantage{On: status.Target{Roll: status.Attack, Side: status.ByHolder}},
	}

	held := append(append([]status.Effect{}, paralyzed...), blinded...)

	attackOnHolder := status.Target{Roll: status.Attack, Side: status.AgainstHolder, Ability: status.Str}
	holderAttacks := status.Target{Roll: status.Attack, Side: status.ByHolder, Ability: status.Str}
	dexSave := status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Dex}
	wisSave := status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Wis}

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

// Rage, bless, giant strength and ray of frost, held together. Rage's "+2
// melee damage" cannot be said yet: there is no damage bonus.
func Example_barbarian() {
	rage := []status.Effect{
		status.Advantage{On: status.Target{Roll: status.Check, Side: status.ByHolder, Ability: status.Str}},
		status.Advantage{On: status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Str}},
		status.Resistance{Damage: status.Bludgeoning},
		status.Resistance{Damage: status.Piercing},
		status.Resistance{Damage: status.Slashing},
	}
	bless := []status.Effect{
		status.RollBonus{On: status.Target{Roll: status.Attack, Side: status.ByHolder}, Dice: "1d4"},
		status.RollBonus{On: status.Target{Roll: status.Save, Side: status.ByHolder}, Dice: "1d4"},
	}
	giantStrength := []status.Effect{status.AbilityBonus{Ability: status.Str, Amount: 2}}
	rayOfFrost := []status.Effect{status.SpeedChange{Feet: -10}}

	var held []status.Effect
	for _, c := range [][]status.Effect{rage, bless, giantStrength, rayOfFrost} {
		held = append(held, c...)
	}

	strSave := status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Str}
	dexSave := status.Target{Roll: status.Save, Side: status.ByHolder, Ability: status.Dex}
	attack := status.Target{Roll: status.Attack, Side: status.ByHolder, Ability: status.Str}

	fmt.Println("attack adds:", dice(held, attack))
	fmt.Println("str save:", mode(held, strSave), dice(held, strSave))
	fmt.Println("dex save:", mode(held, dexSave), dice(held, dexSave))
	fmt.Println("str +", abilityBonus(held, status.Str))
	fmt.Println("speed", speedChange(held))
	fmt.Println("resists slashing:", resists(held, status.Slashing))
	fmt.Println("resists fire:", resists(held, status.Fire))
	// Output:
	// attack adds: [1d4]
	// str save: advantage [1d4]
	// dex save: normal [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}

func dice(held []status.Effect, roll status.Target) []string {
	var out []string
	for _, e := range held {
		if b, ok := e.(status.RollBonus); ok && b.On.Covers(roll) {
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
func mode(held []status.Effect, roll status.Target) string {
	adv, dis := false, false
	for _, e := range held {
		switch e := e.(type) {
		case status.Advantage:
			adv = adv || e.On.Covers(roll)
		case status.Disadvantage:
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

func autoFails(held []status.Effect, roll status.Target) bool {
	for _, e := range held {
		if f, ok := e.(status.AutoFail); ok && f.On.Covers(roll) {
			return true
		}
	}
	return false
}
