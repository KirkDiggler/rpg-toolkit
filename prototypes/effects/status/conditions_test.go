package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// The conditions and statuses the examples hold, written as data. A
// condition is a name and its effects; nothing in Go says what any of them do.
const conditions = `{
  "paralyzed": [
    {"kind": "incapacitated"},
    {"kind": "speed_zero"},
    {"kind": "auto_fail", "on": [{"roll": ["save"], "side": ["by_holder"], "ability": ["str", "dex"]}]},
    {"kind": "advantage", "on": [{"roll": ["attack"], "side": ["against_holder"]}]},
    {"kind": "auto_crit", "within": 5}
  ],
  "blinded": [
    {"kind": "advantage", "on": [{"roll": ["attack"], "side": ["against_holder"]}]},
    {"kind": "disadvantage", "on": [{"roll": ["attack"], "side": ["by_holder"]}]}
  ],
  "rage": [
    {"kind": "advantage", "on": [{"roll": ["check", "save"], "side": ["by_holder"], "ability": ["str"]}]},
    {"kind": "roll_bonus", "amount": 2, "on": [{"roll": ["damage"], "reach": ["melee"], "ability": ["str"]}]},
    {"kind": "resistance", "damage": "bludgeoning"},
    {"kind": "resistance", "damage": "piercing"},
    {"kind": "resistance", "damage": "slashing"}
  ],
  "bless": [
    {"kind": "roll_bonus", "dice": "1d4", "on": [{"roll": ["attack", "save"], "side": ["by_holder"]}]}
  ],
  "giant strength": [
    {"kind": "ability_bonus", "ability": "str", "amount": 2}
  ],
  "ray of frost": [
    {"kind": "speed_change", "feet": -10}
  ]
}`

// holding loads the named conditions and returns all their effects, held
// together.
func holding(names ...string) []s.Effect {
	var byName map[string]json.RawMessage
	if err := json.Unmarshal([]byte(conditions), &byName); err != nil {
		panic(err)
	}
	var held []s.Effect
	for _, name := range names {
		effects, err := s.Decode(byName[name])
		if err != nil {
			panic(fmt.Sprintf("%s: %v", name, err))
		}
		held = append(held, effects...)
	}
	return held
}

// Data that does not say a known effect fails, and says where.
func Example_badData() {
	for _, bad := range []string{
		`[{"kind": "frightened"}]`,
		`[{"kind": "speed_change", "amount": -10}]`,
		`[{"on": []}]`,
	} {
		_, err := s.Decode([]byte(bad))
		fmt.Println(err)
	}
	// Output:
	// effect 0: unknown kind "frightened"
	// effect 0 (speed_change): json: unknown field "amount"
	// effect 0: no kind
}
