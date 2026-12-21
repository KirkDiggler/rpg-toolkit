package mechanics_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// The leaf with made-up words: it never knows what a facet means.
func Example() {
	redThings := mechanics.Target{"color": "red"}
	redApple := mechanics.Target{"color": "red", "kind": "apple"}
	greenApple := mechanics.Target{"color": "green", "kind": "apple"}

	fmt.Println(redThings.Covers(redApple))
	fmt.Println(redThings.Covers(greenApple))
	fmt.Println(mechanics.Target{}.Covers(greenApple))
	// Output:
	// true
	// false
	// true
}
