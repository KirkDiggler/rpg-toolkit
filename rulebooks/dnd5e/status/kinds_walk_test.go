// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// WalkSuite is the bench's walk_test.go: one attack start to finish, once
// per turn, and rage's ending.
type WalkSuite struct{ suite.Suite }

func TestWalkSuite(t *testing.T) { suite.Run(t, new(WalkSuite)) }

// A blinded rogue with a rapier attacks an ogre with another of its
// enemies beside it.
func (s *WalkSuite) TestOneAttack() {
	rapier := facts{status.FacetReach: status.Melee, status.FacetAbility: status.Dex, status.FacetFinesse: status.Yes,
		status.FacetHands: status.One, status.FacetOtherHand: status.Empty}

	walk := func(ogre status.Held) (mode string, dice []string) {
		rogue := holdingFrom(s.T(), benchConditions, "blinded", "sneak attack")

		// 1. The attack fires. Each creature hears it from its own side.
		a, rogue := rogue.Fire(event(status.Attack, rapier))
		b, _ := ogre.Fire(event(status.Attacked, rapier))
		m := rollMode(append(a, b...))

		// 2. It hits. The damage event carries the attack's answer as a fact.
		hit := maps.Clone(rapier)
		hit[status.FacetMode] = m
		hit[status.FacetEnemyBesideTarget] = status.Yes
		d, _ := rogue.Fire(event(status.Damage, hit))
		return string(m), bonusDice(d)
	}

	mode, dice := walk(holdingFrom(s.T(), benchConditions, "paralyzed"))
	s.Equal("normal", mode, "paralyzed ogre: attack rolled")
	s.Equal([]string{"1d6"}, dice, "paralyzed ogre: damage adds")
	mode, dice = walk(nil)
	s.Equal("disadvantage", mode, "healthy ogre: attack rolled")
	s.Equal([]string{}, dice, "healthy ogre: damage adds")
}

// Sneak attack is once per turn: twice in one turn, then once in the next.
// The mark is kept under the effect's name.
func (s *WalkSuite) TestOncePerTurn() {
	rogue := holdingFrom(s.T(), benchConditions, "sneak attack")
	hit := event(status.Damage, facts{status.FacetReach: status.Melee, status.FacetFinesse: status.Yes,
		status.FacetMode: status.ModeNormal, status.FacetEnemyBesideTarget: status.Yes})
	used := map[string]bool{"once sneak attack": true}

	for _, step := range []struct {
		name  string
		fire  bool
		dice  []string
		marks map[string]bool
	}{
		{"first hit", true, []string{"1d6"}, used},
		{"second hit", true, []string{}, used},
		{"turn start", false, []string{}, nil},
		{"next turn's hit", true, []string{"1d6"}, used},
	} {
		e := event(status.TurnStart, nil)
		if step.fire {
			e = hit
		}
		var dos []status.Do
		dos, rogue = rogue.Fire(e)
		s.Equal(step.dice, bonusDice(dos), step.name)
		s.Equal(step.marks, rogue[0].Marks, step.name)
	}
}

// Rage keeps going past a turn end with an attack in it, and ends after a
// turn of nothing.
func (s *WalkSuite) TestRageEnds() {
	barbarian := holdingFrom(s.T(), benchConditions, "rage")

	_, barbarian = barbarian.Fire(event(status.Attack, nil))
	s.Equal([]string{"rage"}, heldNames(barbarian), "attacks: raging")
	_, barbarian = barbarian.Fire(event(status.TurnEnd, nil))
	s.Equal([]string{"rage"}, heldNames(barbarian), "turn ends: raging")
	_, barbarian = barbarian.Fire(event(status.TurnEnd, nil))
	s.Empty(barbarian, "next turn ends, nothing done: not raging")
}
