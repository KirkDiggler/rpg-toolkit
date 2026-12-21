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

	fmt.Println("attacked:", s.Mode(s.Side{Held: held, Event: ev(s.Attacked, facts{s.FacetAbility: s.Str})}))
	fmt.Println("attacks:", s.Mode(s.Side{Held: held, Event: ev(s.Attack, facts{s.FacetAbility: s.Str})}))
	fmt.Println("dex save auto-fails:", s.AutoFails(held, ev(s.Save, facts{s.FacetAbility: s.Dex})))
	fmt.Println("wis save auto-fails:", s.AutoFails(held, ev(s.Save, facts{s.FacetAbility: s.Wis})))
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

	_, d := s.Bonuses(held, ev(s.Attack, facts{s.FacetAbility: s.Str}))
	fmt.Println("attack adds:", d)
	_, d = s.Bonuses(held, strSave)
	fmt.Println("str save:", s.Mode(s.Side{Held: held, Event: strSave}), d)
	_, d = s.Bonuses(held, dexSave)
	fmt.Println("dex save:", s.Mode(s.Side{Held: held, Event: dexSave}), d)
	str, _ := s.Bonuses(held, ev(s.AbilityScore, facts{s.FacetAbility: s.Str}))
	fmt.Println("str +", str)
	speed, _ := s.Bonuses(held, ev(s.Speed, nil))
	fmt.Println("speed", speed)
	fmt.Println("resists slashing:", s.Resists(held, ev(s.Damaged, facts{s.FacetType: s.Slashing})))
	fmt.Println("resists fire:", s.Resists(held, ev(s.Damaged, facts{s.FacetType: s.Fire})))
	// Output:
	// attack adds: [1d4]
	// str save: advantage [1d4]
	// dex save: normal [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}
