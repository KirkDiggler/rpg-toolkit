// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status_test

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// StepsSuite is the bench's agathys_test.go: statuses whose dos are steps
// the courier carries out (damage, move, show).
type StepsSuite struct{ suite.Suite }

func TestStepsSuite(t *testing.T) { suite.Run(t, new(StepsSuite)) }

// Armor of Agathys: damage eats the ward; a melee hit while any is left
// deals cold back; it ends when the ward is empty.
func (s *StepsSuite) TestArmorOfAgathys() {
	warlock := status.Held{decoded(s.T(), benchArmorOfAgathys)}
	left := func() int {
		if len(warlock) == 0 {
			return 0
		}
		return warlock[0].Resources["ward"].Have
	}
	back := []status.DealDamage{{Amount: 5, Type: status.Cold, To: "attacker"}}
	for _, hit := range []struct {
		name   string
		damage int
		reach  effects.Value
		takes  int
		back   []status.DealDamage
		held   bool
	}{
		{"an arrow", 2, status.Ranged, 2, nil, true},
		{"a claw", 1, status.Melee, 1, back, true},
		{"a bite", 6, status.Melee, 2, back, false},
		{"another bite", 4, status.Melee, 0, nil, false},
	} {
		before := left()
		var dos []status.Do
		dos, warlock = warlock.Fire(effects.Event{Subject: status.Damaged,
			Facts: facts{status.FacetReach: hit.reach}, Numbers: map[string]int{"damage": hit.damage}})
		s.Equal(hit.takes, before-left(), "%s: the ward takes", hit.name)
		s.Equal(hit.back, status.Of[status.DealDamage](dos), "%s: back at the attacker", hit.name)
		s.Equal(hit.held, len(warlock) == 1, "%s: held", hit.name)
	}
}

// Command, "flee": on its next turn the holder moves away from the giver,
// and then it is over.
func (s *StepsSuite) TestCommand() {
	goblin := status.Held{decoded(s.T(), benchCommandedToFlee)}

	dos, goblin := goblin.Fire(event(status.TurnStart, nil))
	s.Equal([]status.Move{{Away: "giver", Feet: "speed"}}, status.Of[status.Move](dos))
	s.Empty(goblin, "no longer commanded")
}

// Burning: three turns of fire, or until doused.
func (s *StepsSuite) TestBurning() {
	turn := func(held status.Held, stillBurning bool) status.Held {
		dos, held := held.Fire(event(status.TurnStart, nil))
		s.Equal([]status.DealDamage{{Amount: 3, Type: status.Fire, To: "holder"}}, status.Of[status.DealDamage](dos))
		s.Equal([]status.Show{{What: "flames"}}, status.Of[status.Show](dos))
		s.Equal(stillBurning, len(held) == 1)
		return held
	}

	goblin := status.Held{decoded(s.T(), benchBurning)}
	goblin = turn(goblin, true)
	goblin = turn(goblin, true)
	turn(goblin, false)

	wet := turn(status.Held{decoded(s.T(), benchBurning)}, true)
	_, wet = wet.Fire(event(status.Doused, nil))
	s.Empty(wet, "doused, no longer burning")
}
