package mechanics_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resources"
)

// The leaf with made-up words: a plant that wilts on a day it has no water.
// What a rule does is a plain string here; the leaf never reads it.
func Example() {
	plant := mechanics.Held[string]{{
		Resources:     resources.Pool{"water": {Max: 1}, "life": {Max: 1, Have: 1}},
		EndsWhenEmpty: []string{"life"},
		Effects: []mechanics.Effect[string]{
			{On: []mechanics.Subject{"picked"}, When: []mechanics.When{{"color": {"red"}}}, Do: []string{"sweet"}},
			{On: []mechanics.Subject{"rain", "hose"}, Change: resources.Change{Fill: map[string]resources.Amount{"water": {N: 1}}}},
			{On: []mechanics.Subject{"day_ends"}, When: []mechanics.When{{"water": {mechanics.Some}}},
				Change: resources.Change{Drain: map[string]resources.Amount{"water": {N: 1}}}, Do: []string{"grows"}},
			{On: []mechanics.Subject{"day_ends"}, When: []mechanics.When{{"water": {mechanics.Empty}}},
				Change: resources.Change{Drain: map[string]resources.Amount{"life": {All: true}}}},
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
	// day_ends: does [grows], alive true
	// day_ends: does [], alive false
}
