package effects_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects"
)

// A made-up rulebook names its counters. The leaf never sees these words
// except as names.
const (
	Str          effects.Counter = "str"
	AC           effects.Counter = "ac"
	Advantage    effects.Counter = "advantage"
	Disadvantage effects.Counter = "disadvantage"
)

func Example() {
	giantStrength := effects.Effect{
		Name:    "giant strength",
		Changes: []effects.Change{{Counter: Str, Amount: 2}},
	}
	shield := effects.Effect{
		Name:    "shield",
		Changes: []effects.Change{{Counter: AC, Amount: 5}},
	}
	blessedAim := effects.Effect{
		Name:    "blessed aim",
		Changes: []effects.Change{{Counter: Advantage, Amount: 1}},
	}
	blinded := effects.Effect{
		Name:    "blinded",
		Changes: []effects.Change{{Counter: Disadvantage, Amount: 1}},
	}

	held := []effects.Effect{giantStrength, shield, blessedAim, blinded}

	fmt.Println("str +", effects.Total(Str, held...))
	fmt.Println("ac +", effects.Total(AC, held...))

	// What advantage means is the rulebook's: in this one any advantage and
	// any disadvantage cancel, however many of each.
	adv := effects.Total(Advantage, held...) > 0
	dis := effects.Total(Disadvantage, held...) > 0
	fmt.Println("roll with advantage:", adv && !dis)
	// Output:
	// str + 2
	// ac + 5
	// roll with advantage: false
}
