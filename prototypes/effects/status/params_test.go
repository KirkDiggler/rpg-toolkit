package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Armor of Agathys again, given with the slot it was cast at. The slot is a
// fact like any other, so it decides which effect fires.
const armorOfAgathysBySlot = `{
  "resources": {"ward": {"max": 10, "start": 10}},
  "ends_when_empty": ["ward"],
  "effects": [
    {"on": ["damaged"], "when": [{"reach": ["melee"], "slot": ["1"]}],
     "do": [{"kind": "damage", "amount": 5, "type": "cold", "to": "attacker"}]},
    {"on": ["damaged"], "when": [{"reach": ["melee"], "slot": ["2"]}],
     "do": [{"kind": "damage", "amount": 10, "type": "cold", "to": "attacker"}]},
    {"on": ["damaged"], "drain": {"ward": "damage"}}
  ]
}`

func Example_params() {
	spell, err := s.Decode([]byte(armorOfAgathysBySlot))
	if err != nil {
		panic(err)
	}
	clawed := mechanics.Event{Subject: s.Damaged, Facts: facts{s.FacetReach: s.Melee}, Numbers: map[string]int{"damage": 1}}

	for _, slot := range []mechanics.Value{"1", "2", "3"} {
		held := s.Held{spell.With(facts{"slot": slot})}
		fmt.Printf("cast at slot %s, clawed: back at the attacker %v\n", slot, s.Of[s.DealDamage](ask(held, clawed)))
	}
	// Output:
	// cast at slot 1, clawed: back at the attacker [{5 cold attacker}]
	// cast at slot 2, clawed: back at the attacker [{10 cold attacker}]
	// cast at slot 3, clawed: back at the attacker []
}
