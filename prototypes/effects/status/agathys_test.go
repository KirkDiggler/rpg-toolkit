package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Armor of Agathys: a ward of 5 that damage eats into. While any is left, a
// creature that hits the holder in melee takes 5 cold damage. It ends when
// the ward is empty.
const armorOfAgathys = `{
  "resources": {"ward": {"max": 5, "start": 5, "when_empty": "end"}},
  "effects": [
    {"on": ["damaged"], "when": [{"reach": ["melee"]}], "need": {"ward": 1},
     "do": [{"kind": "damage", "amount": 5, "type": "cold", "to": "attacker"}]},
    {"on": ["damaged"], "drain": {"ward": "damage"}}
  ]
}`

// Command, "flee": on its next turn the holder moves away from whoever gave
// the command, as far as it can. Then it is over.
const commandedToFlee = `{
  "resources": {"turns": {"max": 1, "start": 1, "when_empty": "end"}},
  "effects": [
    {"on": ["turn_start"], "cost": {"turns": 1},
     "do": [{"kind": "move", "away": "giver", "feet": "speed"}]}
  ]
}`

// one loads a single condition as what a creature holds.
func one(data string) s.Held {
	c, err := s.Decode([]byte(data))
	if err != nil {
		panic(err)
	}
	return s.Held{c}
}

func Example_armorOfAgathys() {
	warlock := one(armorOfAgathys)
	left := func() int {
		if len(warlock) == 0 {
			return 0
		}
		return warlock[0].Resources["ward"].Have
	}

	hit := func(name string, damage int, reach mechanics.Value) {
		before := left()
		var dos []s.Do
		dos, warlock = warlock.Fire(mechanics.Event{Subject: s.Damaged,
			Facts: facts{s.FacetReach: reach}, Numbers: map[string]int{"damage": damage}})
		fmt.Printf("%s for %d: ward takes %d, back at the attacker %v, held %v\n",
			name, damage, before-left(), s.Of[s.DealDamage](dos), len(warlock) == 1)
	}

	hit("an arrow", 2, s.Ranged)
	hit("a claw", 1, s.Melee)
	hit("a bite", 6, s.Melee)
	hit("another bite", 4, s.Melee)
	// Output:
	// an arrow for 2: ward takes 2, back at the attacker [], held true
	// a claw for 1: ward takes 1, back at the attacker [{5 cold attacker}], held true
	// a bite for 6: ward takes 2, back at the attacker [{5 cold attacker}], held false
	// another bite for 4: ward takes 0, back at the attacker [], held false
}

func Example_command() {
	goblin := one(commandedToFlee)

	dos, goblin := goblin.Fire(ev(s.TurnStart, nil))
	fmt.Println("its turn starts:", s.Of[s.Move](dos), "- still commanded:", len(goblin) == 1)
	// Output:
	// its turn starts: [{giver speed}] - still commanded: false
}
