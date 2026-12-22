package status_test

import (
	"fmt"
	"maps"

	"github.com/KirkDiggler/rpg-toolkit/prototypes/effects/mechanics"
	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// One attack, start to finish: a blinded rogue with a rapier attacks an
// ogre, and another enemy of the ogre stands beside it.
func Example_walk() {
	rapier := facts{s.FacetReach: s.Melee, s.FacetAbility: s.Dex, s.FacetFinesse: s.Yes,
		s.FacetHands: s.One, s.FacetOtherHand: s.Empty}

	walk := func(name string, ogre s.Held) {
		rogue := holding("blinded", "sneak attack")

		// 1. The attack fires. Each creature hears it from its own side.
		a, rogue := rogue.Fire(ev(s.Attack, rapier))
		b, _ := ogre.Fire(ev(s.Attacked, rapier))
		mode := s.Cancel(s.Of[s.Mode](append(a, b...)))

		// 2. It hits. The damage event carries the attack's answer as a fact.
		hit := maps.Clone(rapier)
		hit[s.FacetMode] = mode
		hit[s.FacetEnemyBesideTarget] = s.Yes
		d, _ := rogue.Fire(ev(s.Damage, hit))
		_, dice := s.Sum(s.Of[s.Bonus](d))

		fmt.Printf("%s: attack rolled %s, damage adds %v\n", name, mode, dice)
	}

	walk("paralyzed ogre", holding("paralyzed"))
	walk("healthy ogre", nil)
	// Output:
	// paralyzed ogre: attack rolled normal, damage adds [1d6]
	// healthy ogre: attack rolled disadvantage, damage adds []
}

// Sneak attack is a resource of one use that a rule refills each turn: a
// rogue hits twice in one turn, then once in the next.
func Example_oncePerTurn() {
	rogue := holding("sneak attack")
	hit := ev(s.Damage, facts{s.FacetReach: s.Melee, s.FacetFinesse: s.Yes,
		s.FacetMode: s.ModeNormal, s.FacetEnemyBesideTarget: s.Yes})

	fire := func(name string, e mechanics.Event) {
		var dos []s.Do
		dos, rogue = rogue.Fire(e)
		_, dice := s.Sum(s.Of[s.Bonus](dos))
		fmt.Printf("%s: adds %v, uses left %d\n", name, dice, rogue[0].Resources["sneak_attack"].Have)
	}

	fire("first hit", hit)
	fire("second hit", hit)
	fire("turn start", ev(s.TurnStart, nil))
	fire("next turn's hit", hit)
	// Output:
	// first hit: adds [1d6], uses left 0
	// second hit: adds [], uses left 0
	// turn start: adds [], uses left 1
	// next turn's hit: adds [1d6], uses left 0
}

// Rage pays to continue at each turn end; attacking or being hit is what
// refills it.
func Example_rageEnds() {
	barbarian := holding("rage")

	fire := func(name string, e mechanics.Event) {
		_, barbarian = barbarian.Fire(e)
		fmt.Printf("%s: raging %v\n", name, len(barbarian) == 1)
	}

	fire("attacks", ev(s.Attack, nil))
	fire("turn ends", ev(s.TurnEnd, nil))
	fire("next turn ends, nothing done", ev(s.TurnEnd, nil))
	// Output:
	// attacks: raging true
	// turn ends: raging true
	// next turn ends, nothing done: raging false
}
