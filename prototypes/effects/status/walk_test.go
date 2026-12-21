package status_test

import (
	"encoding/json"
	"fmt"
	"maps"

	s "github.com/KirkDiggler/rpg-toolkit/prototypes/effects/status"
)

// feature loads one class feature from classFeatures.
func feature(name string) []s.Effect {
	var byName map[string]json.RawMessage
	if err := json.Unmarshal([]byte(classFeatures), &byName); err != nil {
		panic(err)
	}
	effects, err := s.Decode(byName[name])
	if err != nil {
		panic(fmt.Sprintf("%s: %v", name, err))
	}
	return effects
}

// One attack, start to finish: a blinded rogue with a rapier attacks an
// ogre, and another enemy of the ogre stands beside it.
func Example_walk() {
	rogue := append(holding("blinded"), feature("sneak attack")...)
	rapier := facts{s.FacetReach: s.Melee, s.FacetAbility: s.Dex, s.FacetFinesse: s.Yes,
		s.FacetHands: s.One, s.FacetOtherHand: s.Empty}

	walk := func(name string, ogre []s.Effect) {
		// 1. The attack fires. Each side is asked about its own event.
		mode := s.Cancel(s.Pushes[s.Mode](
			asked(rogue, ev(s.Attack, rapier)),
			asked(ogre, ev(s.Attacked, rapier)),
		))

		// 2. It hits. The damage event carries the attack's answer as a fact.
		hit := maps.Clone(rapier)
		hit[s.FacetMode] = mode
		hit[s.FacetEnemyBesideTarget] = s.Yes
		_, dice := s.Sum(s.Pushes[s.Bonus](asked(rogue, ev(s.Damage, hit))))

		fmt.Printf("%s: attack rolled %s, damage adds %v\n", name, mode, dice)
	}

	walk("paralyzed ogre", holding("paralyzed"))
	walk("healthy ogre", nil)
	// Output:
	// paralyzed ogre: attack rolled normal, damage adds [1d6]
	// healthy ogre: attack rolled disadvantage, damage adds []
}
