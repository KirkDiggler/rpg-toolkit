package status_test

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// Four class effects from levels 1 to 3, written as data. Every word in the
// JSON is a subject, facet or value the status package names.
const classFeatures = `{
  "rage": [
    {"kind": "bonus", "amount": 2,
     "on": [{"damage": {"reach": ["melee"], "ability": ["str"]}}]}
  ],
  "archery": [
    {"kind": "bonus", "amount": 2,
     "on": [{"attack": {"reach": ["ranged"]}}]}
  ],
  "dueling": [
    {"kind": "bonus", "amount": 2,
     "on": [{"damage": {"reach": ["melee"], "hands": ["one"], "other_hand": ["empty", "shield"]}}]}
  ],
  "sneak attack": [
    {"kind": "bonus", "dice": "1d6",
     "on": [{"damage": {"finesse": ["yes"], "mode": ["advantage"]}},
            {"damage": {"reach": ["ranged"], "mode": ["advantage"]}},
            {"damage": {"finesse": ["yes"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}},
            {"damage": {"reach": ["ranged"], "enemy_beside_target": ["yes"], "mode": ["advantage", "normal"]}}]}
  ]
}`

// One creature holds all four, so each event shows which of them apply.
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

	events := []struct {
		name string
		e    mechanics.Event
	}{
		{"greataxe damage", ev(s.Damage, facts{s.FacetReach: s.Melee, s.FacetAbility: s.Str,
			s.FacetHands: s.Two, s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.No})},
		{"longbow attack", ev(s.Attack, facts{s.FacetReach: s.Ranged, s.FacetAbility: s.Dex, s.FacetHands: s.Two})},
		// Advantage on the attack: sneak attack.
		{"longbow damage, advantage", ev(s.Damage, facts{s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two, s.FacetMode: s.ModeAdvantage, s.FacetEnemyBesideTarget: s.No})},
		// Dueling accepts a shield; another enemy beside the target gives sneak attack.
		{"rapier and shield damage, enemy beside", ev(s.Damage, facts{s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Shield,
			s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.Yes})},
		// Dueling refuses a second weapon; alone and no advantage: no sneak attack.
		{"rapier and dagger damage, alone", ev(s.Damage, facts{s.FacetReach: s.Melee, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Weapon,
			s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.No})},
		// Every one of the four targets holds; sneak attack still pays once.
		{"thrown dagger damage, advantage and enemy beside", ev(s.Damage, facts{s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetFinesse: s.Yes, s.FacetHands: s.One, s.FacetOtherHand: s.Empty,
			s.FacetMode: s.ModeAdvantage, s.FacetEnemyBesideTarget: s.Yes})},
		// An enemy beside the target is not enough with disadvantage.
		{"shortbow damage, enemy beside but disadvantage", ev(s.Damage, facts{s.FacetReach: s.Ranged, s.FacetAbility: s.Dex,
			s.FacetHands: s.Two, s.FacetMode: s.ModeDisadvantage, s.FacetEnemyBesideTarget: s.Yes})},
		// Damage the holder takes is a different event: rage's +2 does not listen.
		{"damaged by a greataxe", ev(s.Damaged, facts{s.FacetReach: s.Melee, s.FacetAbility: s.Str, s.FacetType: s.Slashing})},
	}
	for _, x := range events {
		amount, dice := s.Sum(s.Pushes[s.Bonus](asked(held, x.e)))
		fmt.Printf("%s: +%d %v\n", x.name, amount, dice)
	}
	// Output:
	// greataxe damage: +2 []
	// longbow attack: +2 []
	// longbow damage, advantage: +0 [1d6]
	// rapier and shield damage, enemy beside: +2 [1d6]
	// rapier and dagger damage, alone: +0 []
	// thrown dagger damage, advantage and enemy beside: +0 [1d6]
	// shortbow damage, enemy beside but disadvantage: +0 []
	// damaged by a greataxe: +0 []
}
