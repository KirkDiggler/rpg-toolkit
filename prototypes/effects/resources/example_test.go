package resources_test

import (
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/resources"
)

// A waterskin of three sips, with nothing around it.
func Example() {
	skin := resources.Pool{"water": {Max: 3, Have: 3, Must: true}}
	sip := resources.Change{Drain: map[string]resources.Amount{"water": {N: 1}}}
	spill := resources.Change{Drain: map[string]resources.Amount{"water": {From: "spilled"}}}
	refill := resources.Change{Fill: map[string]resources.Amount{"water": {All: true}}}
	empty := resources.Change{Drain: map[string]resources.Amount{"water": {All: true}}}

	show := func(what string, c resources.Change, numbers map[string]int) {
		var err error
		skin, err = skin.Apply(c, numbers)
		var short *resources.Short
		fmt.Printf("%s: short %v, water %d\n", what, errors.As(err, &short), skin["water"].Have)
	}
	show("sip", sip, nil)
	show("spill 2", spill, map[string]int{"spilled": 2})
	show("spill 5", spill, map[string]int{"spilled": 5})
	show("empty", empty, nil)
	show("sip", sip, nil)
	show("refill", refill, nil)
	show("empty", empty, nil)
	// Output:
	// sip: short false, water 2
	// spill 2: short false, water 0
	// spill 5: short true, water 0
	// empty: short false, water 0
	// sip: short true, water 0
	// refill: short false, water 3
	// empty: short false, water 0
}
