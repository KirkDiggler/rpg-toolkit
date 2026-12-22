package resources_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resources"
)

// A waterskin of three sips, with nothing around it.
func Example() {
	skin := resources.Pool{"water": {Max: 3, Have: 3}}
	sip := resources.Change{Require: map[string]int{"water": 1}, Drain: map[string]resources.Amount{"water": {N: 1}}}
	spill := resources.Change{Drain: map[string]resources.Amount{"water": {From: "spilled"}}}
	refill := resources.Change{Fill: map[string]resources.Amount{"water": {All: true}}}
	empty := resources.Change{Drain: map[string]resources.Amount{"water": {All: true}}}

	show := func(what string, c resources.Change, numbers map[string]int) {
		var ok bool
		skin, ok = skin.Apply(c, numbers)
		fmt.Printf("%s: done %v, water %d\n", what, ok, skin["water"].Have)
	}
	show("sip", sip, nil)
	show("spill 5", spill, map[string]int{"spilled": 5})
	show("sip", sip, nil)
	show("refill", refill, nil)
	show("empty", empty, nil)
	// Output:
	// sip: done true, water 2
	// spill 5: done true, water 0
	// sip: done false, water 0
	// refill: done true, water 3
	// empty: done true, water 0
}
