package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Sneak attack once per turn, with one of its four targets to keep it short:
// the bonus, the memory of having used it, and forgetting at turn start.
const oncePerTurn = `[
  {"kind": "bonus", "dice": "1d6",
   "on": [{"damage": {"finesse": ["yes"], "enemy_beside_target": ["yes"],
                      "mode": ["advantage", "normal"], "sneak_attack_used": ["no"]}}]},
  {"kind": "remember", "fact": "sneak_attack_used", "value": "yes",
   "on": [{"damage": {"finesse": ["yes"], "enemy_beside_target": ["yes"],
                      "mode": ["advantage", "normal"], "sneak_attack_used": ["no"]}}]},
  {"kind": "remember", "fact": "sneak_attack_used", "value": "no",
   "on": [{"turn_start": {}}]}
]`

// A rogue hits twice in one turn, then once in the next.
func Example_oncePerTurn() {
	held, err := s.Decode([]byte(oncePerTurn))
	if err != nil {
		fmt.Println(err)
		return
	}
	memory := facts{"sneak_attack_used": s.No}
	hit := ev(s.Damage, facts{s.FacetReach: s.Melee, s.FacetFinesse: s.Yes,
		s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.Yes})

	fire := func(name string, e mechanics.Event) {
		side := s.Side{Held: held, Memory: memory, Event: e}
		_, dice := s.Sum(s.Pushes[s.Bonus](side))
		memory = s.Remembered(memory, s.Pushes[s.Remember](side))
		fmt.Printf("%s: adds %v, remembers %v\n", name, dice, memory)
	}

	fire("first hit", hit)
	fire("second hit", hit)
	fire("turn start", ev(s.TurnStart, nil))
	fire("next turn's hit", hit)
	// Output:
	// first hit: adds [1d6], remembers map[sneak_attack_used:yes]
	// second hit: adds [], remembers map[sneak_attack_used:yes]
	// turn start: adds [], remembers map[sneak_attack_used:no]
	// next turn's hit: adds [1d6], remembers map[sneak_attack_used:yes]
}
