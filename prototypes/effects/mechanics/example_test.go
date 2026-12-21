package mechanics_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// The leaf with made-up words: it never knows what a facet means.
func Example() {
	redThings := mechanics.Target{"color": {"red"}}
	redOrGreen := mechanics.Target{"color": {"red", "green"}}
	redApple := mechanics.Facts{"color": "red", "kind": "apple"}
	greenApple := mechanics.Facts{"color": "green", "kind": "apple"}

	fmt.Println(redThings.Covers(redApple))
	fmt.Println(redThings.Covers(greenApple))
	fmt.Println(redOrGreen.Covers(greenApple))
	fmt.Println(mechanics.Target{}.Covers(greenApple))
	fmt.Println(mechanics.Target{"color": {}}.Covers(greenApple))

	// Alternatives across facets: red things, or any pear.
	redOrPear := mechanics.Targets{{"color": {"red"}}, {"kind": {"pear"}}}
	greenPear := mechanics.Facts{"color": "green", "kind": "pear"}
	fmt.Println(redOrPear.Covers(greenPear), redOrPear.Covers(greenApple))
	fmt.Println(mechanics.Targets{}.Covers(greenApple))
	// Output:
	// true
	// false
	// true
	// true
	// false
	// true false
	// false
}
