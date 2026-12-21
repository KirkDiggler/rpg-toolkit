package status_test

import (
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// One creature holds four class features from levels 1 to 3, so each event
// shows which of them apply. These are asked, not happening: sneak attack's
// "used" is never kept.
func Example_classes() {
	held := holding("rage", "archery", "dueling", "sneak attack")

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
		amount, dice := s.Sum(s.Of[s.Bonus](ask(held, x.e)))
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
