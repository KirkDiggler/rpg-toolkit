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
            {"roll": ["damage"], "finesse": ["yes"], "enemy_beside_target": ["yes"],
             "mode": ["advantage", "normal"]},
            {"roll": ["damage"], "reach": ["ranged"], "enemy_beside_target": ["yes"],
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
			s.FacetHands: s.Two, s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.No}},
		{"longbow attack", facts{s.FacetRoll: s.Attack, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two}},
		// Advantage on the attack: sneak attack.
		{"longbow damage, advantage", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two, s.FacetMode: s.ModeAdvantage, s.FacetEnemyBesideTarget: s.No}},
		// Dueling accepts a shield; another enemy beside the target gives sneak attack.
		{"rapier and shield damage, enemy beside", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Shield,
			s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.Yes}},
		// Dueling refuses a second weapon; alone and no advantage: no sneak attack.
		{"rapier and dagger damage, alone", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Weapon,
			s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.No}},
		// Every one of the four targets holds; sneak attack still pays once.
		{"thrown dagger damage, advantage and enemy beside", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Empty,
			s.FacetMode: s.ModeAdvantage, s.FacetEnemyBesideTarget: s.Yes}},
		// An enemy beside the target is not enough with disadvantage.
		{"shortbow damage, enemy beside but disadvantage", facts{s.FacetRoll: s.Damage, s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two, s.FacetMode: s.ModeDisadvantage, s.FacetEnemyBesideTarget: s.Yes}},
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
	// rapier and shield damage, enemy beside: +2 [1d6]
	// rapier and dagger damage, alone: +0 []
	// thrown dagger damage, advantage and enemy beside: +0 [1d6]
	// shortbow damage, enemy beside but disadvantage: +0 []
	// effect 0: unknown kind "advantage"
}
