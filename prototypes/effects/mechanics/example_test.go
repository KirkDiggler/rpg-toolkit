package mechanics_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
)

// The leaf with made-up words: it never knows what a subject or facet means.
func Example() {
	eaten := func(color, kind mechanics.Value) mechanics.Event {
		return mechanics.Event{Subject: "eaten", Facts: mechanics.Facts{"color": color, "kind": kind}}
	}
	redApple, greenApple, greenPear := eaten("red", "apple"), eaten("green", "apple"), eaten("green", "pear")
	picked := mechanics.Event{Subject: "picked", Facts: mechanics.Facts{"color": "red"}}

	onRedEaten := mechanics.Target{"eaten": {"color": {"red"}}}
	fmt.Println(onRedEaten.Covers(redApple), onRedEaten.Covers(greenApple), onRedEaten.Covers(picked))

	onAnyEatenOrPicked := mechanics.Target{"eaten": {}, "picked": {}}
	fmt.Println(onAnyEatenOrPicked.Covers(greenApple), onAnyEatenOrPicked.Covers(picked))

	// Alternatives on one subject: red things eaten, or any pear eaten.
	redOrPear := mechanics.Targets{{"eaten": {"color": {"red"}}}, {"eaten": {"kind": {"pear"}}}}
	fmt.Println(redOrPear.Covers(greenPear), redOrPear.Covers(greenApple))

	fmt.Println(mechanics.Target{"eaten": {"color": {}}}.Covers(greenApple), mechanics.Targets{}.Covers(greenApple))
	// Output:
	// true false false
	// true true
	// true false
	// false false
}
