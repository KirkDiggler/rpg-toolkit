package mechanics_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// The leaf with made-up words: a plant that wilts on a day nobody watered
// it. What a rule does is a plain string here; the leaf never reads it.
func Example() {
	plant := mechanics.Held[string]{{
		Store: mechanics.Facts{"watered": "no"},
		Rules: []mechanics.Rule[string]{
			{On: []mechanics.Subject{"picked"}, When: []mechanics.When{{"color": {"red"}}}, Do: []string{"sweet"}},
			{On: []mechanics.Subject{"rain", "hose"}, Set: mechanics.Facts{"watered": "yes"}},
			{On: []mechanics.Subject{"day_ends"}, When: []mechanics.When{{"watered": {"no"}}}, Do: []string{"wilts"}, End: true},
			{On: []mechanics.Subject{"day_ends"}, Set: mechanics.Facts{"watered": "no"}},
		},
	}}

	fire := func(subject mechanics.Subject, facts mechanics.Facts) {
		var do []string
		do, plant = plant.Fire(mechanics.Event{Subject: subject, Facts: facts})
		fmt.Printf("%s: does %v, alive %v\n", subject, do, len(plant) == 1)
	}

	fire("picked", mechanics.Facts{"color": "red"})
	fire("picked", mechanics.Facts{"color": "green"})
	fire("hose", nil)
	fire("day_ends", nil)
	fire("day_ends", nil)
	// Output:
	// picked: does [sweet], alive true
	// picked: does [], alive true
	// hose: does [], alive true
	// day_ends: does [], alive true
	// day_ends: does [wilts], alive false
}
