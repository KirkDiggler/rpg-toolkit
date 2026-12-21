package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// The conditions and statuses the examples hold, written as data. Each
// effect is on an event ("attacked", "damaged"), when its facts apply, and
// its kind is what it does.
const conditions = `{
  "paralyzed": [
    {"kind": "incapacitated"},
    {"kind": "speed_zero"},
    {"kind": "auto_fail", "on": [{"save": {"ability": ["str", "dex"]}}]},
    {"kind": "advantage", "on": [{"attacked": {}}]},
    {"kind": "auto_crit", "within": 5}
  ],
  "blinded": [
    {"kind": "advantage", "on": [{"attacked": {}}]},
    {"kind": "disadvantage", "on": [{"attack": {}}]}
  ],
  "rage": [
    {"kind": "advantage", "on": [{"check": {"ability": ["str"]}, "save": {"ability": ["str"]}}]},
    {"kind": "bonus", "amount": 2, "on": [{"damage": {"reach": ["melee"], "ability": ["str"]}}]},
    {"kind": "resistance", "on": [{"damaged": {"type": ["bludgeoning", "piercing", "slashing"]}}]}
  ],
  "bless": [
    {"kind": "bonus", "dice": "1d4", "on": [{"attack": {}, "save": {}}]}
  ],
  "giant strength": [
    {"kind": "bonus", "amount": 2, "on": [{"ability_score": {"ability": ["str"]}}]}
  ],
  "ray of frost": [
    {"kind": "bonus", "amount": -10, "on": [{"speed": {}}]}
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
		`[{"kind": "bonus", "feet": -10}]`,
		`[{"on": []}]`,
	} {
		_, err := s.Decode([]byte(bad))
		fmt.Println(err)
	}
	// Output:
	// effect 0: unknown kind "frightened"
	// effect 0 (bonus): json: unknown field "feet"
	// effect 0: no kind
}
