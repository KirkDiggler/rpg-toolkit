// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// asleepSiteStatus is a site's asleep, as an author writes it: the holder
// cannot act.
const asleepSiteStatus = `{"name":"Asleep","changes":[{"cannot":["act"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`

// withAsleep is the suite's game with the site's asleep compiled in.
func (s *ActivateStatusTestSuite) withAsleep() {
	var site map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(castStatusSite), &site))
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "asleep", Status: json.RawMessage(asleepSiteStatus)})
	s.Require().NoError(err)
	for id, raw := range compiled.Site {
		site[id] = raw
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site})
	s.Require().NoError(err)
	s.scenes.game = game
}

// TestAnAsleepHeroCannotPayToAct: Rage spends a bonus action, and a hero
// holding asleep is refused at the door by name, as the legacy path
// refused her (her condition emptied the economy): ErrCannotPay, with the
// reason ErrCannotAct. Nothing is spent and nothing is given.
func (s *ActivateStatusTestSuite) TestAnAsleepHeroCannotPayToAct() {
	s.withAsleep()
	out, err := s.rage(s.fixtures.barbarian(2), "rage-1", status.Data{ID: "asleep"})
	s.Require().ErrorIs(err, ErrCannotPay)
	s.Require().ErrorIs(err, ErrCannotAct)
	s.ErrorContains(err, "asleep")
	s.Nil(out)

	out, err = s.rage(s.fixtures.barbarian(2), "rage-1")
	s.Require().NoError(err, "awake, she rages")
	s.Contains(s.holds(out, heroID), "raging")
}

// TestWhatActingSpends: a slot or a banked swing acts; movement, a death
// save and an object interaction do not, and neither does nothing.
func (s *ActivateStatusTestSuite) TestWhatActingSpends() {
	s.False(acts(nil))
	s.False(acts(&combat.SpendProfile{}))
	s.True(acts(&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}}))
	s.True(acts(&combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}}))
	s.True(acts(&combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityFlurryStrike: 1}}))
	for _, k := range []combat.CapacityType{combat.CapacityMovement, combat.CapacityDeathSave, combat.CapacityObjectInteraction} {
		s.False(acts(&combat.SpendProfile{Capacity: map[combat.CapacityType]int{k: 1}}), k)
	}
}
