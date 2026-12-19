package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Conditions are composed here, in the test, from status effects. The
// package has no Condition type; a condition is just the list.
func Example() {
	paralyzed := []any{
		status.Incapacitated{},
		status.SpeedZero{},
		status.AutoFail{Save: status.Str},
		status.AutoFail{Save: status.Dex},
		status.Advantage{Roll: status.Attack, Side: status.AgainstHolder},
		status.AutoCrit{Within: 5},
	}
	blinded := []any{
		status.Advantage{Roll: status.Attack, Side: status.AgainstHolder},
		status.Disadvantage{Roll: status.Attack, Side: status.ByHolder},
	}

	held := append(append([]any{}, paralyzed...), blinded...)

	fmt.Println("attack against holder:", mode(held, status.Attack, status.AgainstHolder))
	fmt.Println("holder attacks:", mode(held, status.Attack, status.ByHolder))
	fmt.Println("dex save auto-fails:", autoFails(held, status.Dex))
	fmt.Println("wis save auto-fails:", autoFails(held, status.Wis))
	// Output:
	// attack against holder: advantage
	// holder attacks: disadvantage
	// dex save auto-fails: true
	// wis save auto-fails: false
}

// mode is the caller's question: any advantage and any disadvantage cancel.
func mode(held []any, r status.Roll, s status.Side) string {
	adv, dis := false, false
	for _, e := range held {
		switch e := e.(type) {
		case status.Advantage:
			adv = adv || (e.Roll == r && e.Side == s)
		case status.Disadvantage:
			dis = dis || (e.Roll == r && e.Side == s)
		}
	}
	switch {
	case adv && !dis:
		return "advantage"
	case dis && !adv:
		return "disadvantage"
	default:
		return "normal"
	}
}

func autoFails(held []any, a status.Ability) bool {
	for _, e := range held {
		if f, ok := e.(status.AutoFail); ok && f.Save == a {
			return true
		}
	}
	return false
}
