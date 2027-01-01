// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
)

// bystanderCarries is every bystander's moment and the facts it is heard
// with: a roll heard by a creature other than the roller or the target.
// A status narrowed by a fact its moment never carries would answer
// Depends at every roll near its holder, and the courier refuses such a
// firing (law 9): an author's slip would stall fights, so [Game.Check]
// refuses it, naming the fact and what the moment does carry, as it does
// a sheet question narrowed by a fact outside its row ([askedWith]).
//
//   - [OtherRolled]: roll_kind, roller, roller_ally, seen, within_60ft and
//     holder_heard. Its distance is a fixed fact: a second user at another
//     distance (a 30-foot Bend Luck) is refused here until the moment
//     carries a distance a when can bound, which is its own follow-up.
//   - [OtherAttacked]: the attack's own facts as resolution assembles them
//     for every hearer (ability, reach, opportunity, by, attacker, target,
//     within_5ft, enemy_beside_target, ally_beside_target, target_hurt, the
//     weapon's facts, spends, and target_holds of each status the game
//     asks), and the bystander's own: target_ally, beside_holder, seen,
//     shield and armored.
var bystanderCarries = map[effects.Subject][]effects.Facet{
	OtherRolled: {FacetRollKind, FacetRoller, FacetRollerAlly, FacetSeen, FacetWithin60ft, FacetHolderHeard},
	OtherAttacked: {
		FacetAbility, FacetReach, FacetOpportunity, FacetBy, FacetAttacker, FacetTarget, FacetWithin5ft,
		FacetEnemyBesideTarget, FacetAllyBesideTarget, FacetTargetHurt,
		FacetWeapon, FacetFinesse, FacetHands, FacetSlot, FacetOffHand, FacetUnarmed, FacetWeaponKind, FacetMonkWeapon, FacetItem,
		FacetSpends, FacetTargetAlly, FacetBesideHolder, FacetSeen, FacetShield, FacetArmored,
	},
}

// onBystanders is what is wrong with the effects and endings of w heard
// on a bystander's moment ([bystanderCarries]): each fact a when narrows
// by that the moment never carries. A word that is no event's fact is a
// resource's, answered by the status itself; target_holds is carried on
// other_attacked for every id the game asks, and refused on other_rolled
// when it is read ([carriesTargetHolds]).
func onBystanders(w written) []string {
	var problems []string
	check := func(what string, i int, on []string, whens []map[string]any) {
		for _, word := range on {
			subject := effects.Subject(word)
			carried, bystander := bystanderCarries[subject]
			if !bystander {
				continue
			}
			for _, when := range whens {
				for _, fact := range slices.Sorted(maps.Keys(when)) {
					facet := effects.Facet(fact)
					if slices.Contains(carried, facet) || !knownFacet(facet) {
						continue
					}
					if _, holds := HoldsAsked(facet); holds {
						continue // [Decode] refuses it where it is not carried ([carriesTargetHolds])
					}
					problems = append(problems, fmt.Sprintf(
						"%s %d narrows %q by %q, which that moment never carries; it carries %s",
						what, i, subject, fact, bystanderWords(carried)))
				}
			}
		}
	}
	for i, effect := range w.Effects {
		check("effect", i, effect.On, effect.When)
	}
	for i, ending := range w.Ends {
		check("ending", i, ending.On, ending.When)
	}
	return problems
}

// bystanderWords is facets as a refusal says them: "a, b and c".
func bystanderWords(facets []effects.Facet) string {
	words := make([]string, 0, len(facets))
	for _, f := range facets {
		words = append(words, string(f))
	}
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}
