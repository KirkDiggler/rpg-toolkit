package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// facts is short for an event's facts in these examples.
type facts = mechanics.Facts

// ev is the event being asked about: what fired, and its facts.
func ev(subject mechanics.Subject, f facts) mechanics.Event {
	return mechanics.Event{Subject: subject, Facts: f}
}

// Conditions are data (conditions_test.go); the package has no Condition
// type. Paralyzed and blinded, held together.
func Example() {
	held := holding("paralyzed", "blinded")

	fmt.Println("attacked:", mode(held, ev(s.Attacked, facts{s.FacetAbility: s.Str})))
	fmt.Println("attacks:", mode(held, ev(s.Attack, facts{s.FacetAbility: s.Str})))
	fmt.Println("dex save auto-fails:", autoFails(held, ev(s.Save, facts{s.FacetAbility: s.Dex})))
	fmt.Println("wis save auto-fails:", autoFails(held, ev(s.Save, facts{s.FacetAbility: s.Wis})))
	// Output:
	// attacked: advantage
	// attacks: disadvantage
	// dex save auto-fails: true
	// wis save auto-fails: false
}

// Rage, bless, giant strength and ray of frost, held together.
func Example_barbarian() {
	held := holding("rage", "bless", "giant strength", "ray of frost")

	strSave := ev(s.Save, facts{s.FacetAbility: s.Str})
	dexSave := ev(s.Save, facts{s.FacetAbility: s.Dex})

	_, d := bonus(held, ev(s.Attack, facts{s.FacetAbility: s.Str}))
	fmt.Println("attack adds:", d)
	_, d = bonus(held, strSave)
	fmt.Println("str save:", mode(held, strSave), d)
	_, d = bonus(held, dexSave)
	fmt.Println("dex save:", mode(held, dexSave), d)
	str, _ := bonus(held, ev(s.AbilityScore, facts{s.FacetAbility: s.Str}))
	fmt.Println("str +", str)
	speed, _ := bonus(held, ev(s.Speed, nil))
	fmt.Println("speed", speed)
	fmt.Println("resists slashing:", resists(held, ev(s.Damaged, facts{s.FacetType: s.Slashing})))
	fmt.Println("resists fire:", resists(held, ev(s.Damaged, facts{s.FacetType: s.Fire})))
	// Output:
	// attack adds: [1d4]
	// str save: advantage [1d4]
	// dex save: normal [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}

// bonus is what the held bonuses add to e: a flat amount and dice.
func bonus(held []s.Effect, e mechanics.Event) (int, []string) {
	amount, dice := 0, []string{}
	for _, h := range held {
		if b, ok := h.(s.Bonus); ok && b.On.Covers(e) {
			amount += b.Amount
			if b.Dice != "" {
				dice = append(dice, b.Dice)
			}
		}
	}
	return amount, dice
}

func resists(held []s.Effect, e mechanics.Event) bool {
	for _, h := range held {
		if r, ok := h.(s.Resistance); ok && r.On.Covers(e) {
			return true
		}
	}
	return false
}

// mode is the caller's question: any advantage and any disadvantage cancel.
func mode(held []s.Effect, e mechanics.Event) string {
	adv, dis := false, false
	for _, h := range held {
		switch h := h.(type) {
		case s.Advantage:
			adv = adv || h.On.Covers(e)
		case s.Disadvantage:
			dis = dis || h.On.Covers(e)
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

func autoFails(held []s.Effect, e mechanics.Event) bool {
	for _, h := range held {
		if f, ok := h.(s.AutoFail); ok && f.On.Covers(e) {
			return true
		}
	}
	return false
}
