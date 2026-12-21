package status_test

import (
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Paralyzed and blinded, held together.
func Example() {
	held := holding("paralyzed", "blinded")

	fmt.Println("attacked:", s.Cancel(s.Of[s.Mode](ask(held, ev(s.Attacked, nil)))))
	fmt.Println("attacks:", s.Cancel(s.Of[s.Mode](ask(held, ev(s.Attack, nil)))))
	fmt.Println("dex save auto-fails:", len(s.Of[s.AutoFail](ask(held, ev(s.Save, facts{s.FacetAbility: s.Dex})))) > 0)
	fmt.Println("wis save auto-fails:", len(s.Of[s.AutoFail](ask(held, ev(s.Save, facts{s.FacetAbility: s.Wis})))) > 0)
	// Output:
	// attacked: advantage
	// attacks: disadvantage
	// dex save auto-fails: true
	// wis save auto-fails: false
}

// Rage, bless, giant strength and ray of frost, held together.
func Example_barbarian() {
	held := holding("rage", "bless", "giant strength", "ray of frost")

	strSave := ask(held, ev(s.Save, facts{s.FacetAbility: s.Str}))
	dexSave := ask(held, ev(s.Save, facts{s.FacetAbility: s.Dex}))

	_, d := s.Sum(s.Of[s.Bonus](ask(held, ev(s.Attack, facts{s.FacetAbility: s.Str}))))
	fmt.Println("attack adds:", d)
	_, d = s.Sum(s.Of[s.Bonus](strSave))
	fmt.Println("str save:", s.Cancel(s.Of[s.Mode](strSave)), d)
	_, d = s.Sum(s.Of[s.Bonus](dexSave))
	fmt.Println("dex save:", s.Cancel(s.Of[s.Mode](dexSave)), d)
	str, _ := s.Sum(s.Of[s.Bonus](ask(held, ev(s.AbilityScore, facts{s.FacetAbility: s.Str}))))
	fmt.Println("str +", str)
	speed, _ := s.Sum(s.Of[s.Bonus](ask(held, ev(s.Speed, nil))))
	fmt.Println("speed", speed)
	fmt.Println("resists slashing:", len(s.Of[s.Resistance](ask(held, ev(s.Damaged, facts{s.FacetType: s.Slashing})))) > 0)
	fmt.Println("resists fire:", len(s.Of[s.Resistance](ask(held, ev(s.Damaged, facts{s.FacetType: s.Fire})))) > 0)
	// Output:
	// attack adds: [1d4]
	// str save: advantage [1d4]
	// dex save: normal [1d4]
	// str + 2
	// speed -10
	// resists slashing: true
	// resists fire: false
}
