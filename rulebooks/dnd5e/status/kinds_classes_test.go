// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// ClassesSuite is the bench's classes_test.go: four class features from
// levels 1 to 3, held by one creature, asked (never spent) event by event.
type ClassesSuite struct{ suite.Suite }

func TestClassesSuite(t *testing.T) { suite.Run(t, new(ClassesSuite)) }

func (s *ClassesSuite) TestWhichFeaturesApply() {
	held := holdingFrom(s.T(), benchConditions, "rage", "archery", "dueling", "sneak attack")

	for _, x := range []struct {
		name   string
		e      effects.Event
		amount int
		dice   []string
	}{
		{"greataxe damage", event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Str,
			status.FacetHands: status.Two, status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.No}), 2, []string{}},
		{"longbow attack", event(status.Attack, facts{status.FacetReach: status.Ranged, status.FacetAbility: status.Dex,
			status.FacetHands: status.Two}), 2, []string{}},
		// Advantage on the attack: sneak attack.
		{"longbow damage, advantage", event(status.Damage, facts{status.FacetReach: status.Ranged, status.FacetAbility: status.Dex,
			status.FacetHands: status.Two, status.FacetMode: status.ModeAdvantage, status.FacetEnemyBesideTarget: status.No}), 0, []string{"1d6"}},
		// Dueling accepts a shield; another enemy beside the target gives sneak attack.
		{"rapier and shield damage, enemy beside", event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Dex,
			status.FacetFinesse: status.Yes, status.FacetHands: status.One, status.FacetOtherHand: status.Shield,
			status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.Yes}), 2, []string{"1d6"}},
		// Dueling refuses a second weapon; alone and no advantage: no sneak attack.
		{"rapier and dagger damage, alone", event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Dex,
			status.FacetFinesse: status.Yes, status.FacetHands: status.One, status.FacetOtherHand: status.Weapon,
			status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.No}), 0, []string{}},
		// Every one of the four targets holds; sneak attack still pays once.
		{"thrown dagger damage, advantage and enemy beside", event(status.Damage, facts{status.FacetReach: status.Ranged,
			status.FacetAbility: status.Dex, status.FacetFinesse: status.Yes, status.FacetHands: status.One,
			status.FacetOtherHand: status.Empty, status.FacetMode: status.ModeAdvantage, status.FacetEnemyBesideTarget: status.Yes}), 0, []string{"1d6"}},
		// An enemy beside the target is not enough with disadvantage.
		{"shortbow damage, enemy beside but disadvantage", event(status.Damage, facts{status.FacetReach: status.Ranged,
			status.FacetAbility: status.Dex, status.FacetHands: status.Two, status.FacetMode: status.ModeDisadvantage,
			status.FacetEnemyBesideTarget: status.Yes}), 0, []string{}},
		// Damage the holder takes is a different event: rage's +2 does not listen.
		{"damaged by a greataxe", event(status.Damaged, facts{status.FacetReach: status.Melee, status.FacetAbility: status.Str,
			status.FacetType: status.Slashing}), 0, []string{}},
	} {
		dos := asked(held, x.e)
		s.Equal(x.amount, bonusAmount(dos), x.name)
		s.Equal(x.dice, bonusDice(dos), x.name)
	}
}
