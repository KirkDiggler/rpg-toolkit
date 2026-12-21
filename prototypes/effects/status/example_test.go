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

// asked is one creature's held effects asked about an event from its side.
func asked(held []s.Effect, e mechanics.Event) s.Side {
	return s.Side{Held: held, Event: e}
}

// Conditions are data (conditions_test.go); the package has no Condition
// type. Paralyzed and blinded, held together.
func Example() {
	held := holding("paralyzed", "blinded")

	fmt.Println("attacked:", s.Cancel(s.Pushes[s.Mode](asked(held, ev(s.Attacked, facts{s.FacetAbility: s.Str})))))
	fmt.Println("attacks:", s.Cancel(s.Pushes[s.Mode](asked(held, ev(s.Attack, facts{s.FacetAbility: s.Str})))))
	fmt.Println("dex save auto-fails:", len(s.Pushes[s.AutoFail](asked(held, ev(s.Save, facts{s.FacetAbility: s.Dex})))) > 0)
	fmt.Println("wis save auto-fails:", len(s.Pushes[s.AutoFail](asked(held, ev(s.Save, facts{s.FacetAbility: s.Wis})))) > 0)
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

	_, d := s.Sum(s.Pushes[s.Bonus](asked(held, ev(s.Attack, facts{s.FacetAbility: s.Str}))))
	fmt.Println("attack adds:", d)
	_, d = s.Sum(s.Pushes[s.Bonus](asked(held, strSave)))
	fmt.Println("str save:", s.Cancel(s.Pushes[s.Mode](asked(held, strSave))), d)
	_, d = s.Sum(s.Pushes[s.Bonus](asked(held, dexSave)))
	fmt.Println("dex save:", s.Cancel(s.Pushes[s.Mode](asked(held, dexSave))), d)
	str, _ := s.Sum(s.Pushes[s.Bonus](asked(held, ev(s.AbilityScore, facts{s.FacetAbility: s.Str}))))
	fmt.Println("str +", str)
	speed, _ := s.Sum(s.Pushes[s.Bonus](asked(held, ev(s.Speed, nil))))
	fmt.Println("speed", speed)
	fmt.Println("resists slashing:", len(s.Pushes[s.Resistance](asked(held, ev(s.Damaged, facts{s.FacetType: s.Slashing})))) > 0)
	fmt.Println("resists fire:", len(s.Pushes[s.Resistance](asked(held, ev(s.Damaged, facts{s.FacetType: s.Fire})))) > 0)
	// Output:
	// attack adds: [1d4]
	// str save: advantage [1d4]
	// dex save: normal [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}
