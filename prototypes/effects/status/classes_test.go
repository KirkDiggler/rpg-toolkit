package status_test

import (
	"encoding/json"
	"fmt"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Four class effects from levels 1 to 3, written as data. Every word in the
// JSON is a facet or value the status package names; no Go describes them.
const classFeatures = `{
  "rage": [
    {"kind": "roll_bonus", "amount": 2,
     "on": {"roll": "damage", "reach": "melee", "ability": "str"}}
  ],
  "archery": [
    {"kind": "roll_bonus", "amount": 2,
     "on": {"roll": "attack", "reach": "ranged"}}
  ],
  "dueling": [
    {"kind": "roll_bonus", "amount": 2,
     "on": {"roll": "damage", "reach": "melee", "hands": "one", "other_hand": "empty"}}
  ],
  "sneak attack": [
    {"kind": "roll_bonus", "dice": "1d6", "on": {"roll": "damage", "finesse": "yes"}},
    {"kind": "roll_bonus", "dice": "1d6", "on": {"roll": "damage", "reach": "ranged"}}
  ]
}`

// One creature holds all four, so each roll shows which of them apply. Two
// answers are wrong for 5e, and the wrong ones are the finding.
func Example_classes() {
	var features map[string]json.RawMessage
	if err := json.Unmarshal([]byte(classFeatures), &features); err != nil {
		fmt.Println(err)
		return
	}
	var held []s.Effect
	for _, name := range []string{"rage", "archery", "dueling", "sneak attack"} {
		effects, err := s.Decode(features[name])
		if err != nil {
			fmt.Println(name, err)
			return
		}
		held = append(held, effects...)
	}

	rolls := []struct {
		name string
		roll on
	}{
		{"greataxe damage", on{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Str, s.FacetHands: s.Two}},
		{"longbow attack", on{s.FacetRoll: s.Attack, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex, s.FacetHands: s.Two}},
		{"longbow damage", on{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex, s.FacetHands: s.Two}},
		// 5e: Dueling allows a shield, so this should be +2.
		{"rapier and shield damage", on{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Shield}},
		// 5e: Sneak Attack is once, so this should be one 1d6.
		{"thrown dagger damage", on{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Empty}},
	}
	for _, r := range rolls {
		amount, dice := bonus(held, r.roll)
		fmt.Printf("%s: +%d %v\n", r.name, amount, dice)
	}

	_, err := s.Decode([]byte(`[{"kind": "advantage"}]`))
	fmt.Println(err)
	// Output:
	// greataxe damage: +2 []
	// longbow attack: +2 []
	// longbow damage: +0 [1d6]
	// rapier and shield damage: +0 [1d6]
	// thrown dagger damage: +0 [1d6 1d6]
	// effect 0: unknown kind "advantage"
}
