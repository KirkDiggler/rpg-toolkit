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
     "on": [{"roll": ["damage"], "reach": ["melee"], "ability": ["str"]}]}
  ],
  "archery": [
    {"kind": "roll_bonus", "amount": 2,
     "on": [{"roll": ["attack"], "reach": ["ranged"]}]}
  ],
  "dueling": [
    {"kind": "roll_bonus", "amount": 2,
     "on": [{"roll": ["damage"], "reach": ["melee"], "hands": ["one"],
             "other_hand": ["empty", "shield"]}]}
  ],
  "sneak attack": [
    {"kind": "roll_bonus", "dice": "1d6",
     "on": [{"roll": ["damage"], "finesse": ["yes"], "mode": ["advantage"]},
            {"roll": ["damage"], "reach": ["ranged"], "mode": ["advantage"]},
            {"roll": ["damage"], "finesse": ["yes"], "ally_beside_target": ["yes"],
             "mode": ["advantage", "normal"]},
            {"roll": ["damage"], "reach": ["ranged"], "ally_beside_target": ["yes"],
             "mode": ["advantage", "normal"]}]}
  ]
}`

// One creature holds all four, so each roll shows which of them apply.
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
		roll facts
	}{
		{"greataxe damage", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Str,
			s.FacetHands: s.Two, s.FacetMode: s.ModeNormal, s.FacetAllyBesideTarget: s.No}},
		{"longbow attack", facts{s.FacetRoll: s.Attack, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two}},
		// Advantage on the attack: sneak attack.
		{"longbow damage, advantage", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two, s.FacetMode: s.ModeAdvantage, s.FacetAllyBesideTarget: s.No}},
		// Dueling accepts a shield; an ally beside the target gives sneak attack.
		{"rapier and shield damage, ally beside", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Shield,
			s.FacetMode: s.ModeNormal, s.FacetAllyBesideTarget: s.Yes}},
		// Dueling refuses a second weapon; alone and no advantage: no sneak attack.
		{"rapier and dagger damage, alone", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Weapon,
			s.FacetMode: s.ModeNormal, s.FacetAllyBesideTarget: s.No}},
		// Every one of the four targets holds; sneak attack still pays once.
		{"thrown dagger damage, advantage and ally", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Empty,
			s.FacetMode: s.ModeAdvantage, s.FacetAllyBesideTarget: s.Yes}},
		// An ally beside the target is not enough with disadvantage.
		{"shortbow damage, ally but disadvantage", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two, s.FacetMode: s.ModeDisadvantage, s.FacetAllyBesideTarget: s.Yes}},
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
	// longbow damage, advantage: +0 [1d6]
	// rapier and shield damage, ally beside: +2 [1d6]
	// rapier and dagger damage, alone: +0 []
	// thrown dagger damage, advantage and ally: +0 [1d6]
	// shortbow damage, ally but disadvantage: +0 []
	// effect 0: unknown kind "advantage"
}
