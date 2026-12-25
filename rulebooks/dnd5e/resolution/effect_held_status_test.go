// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// The door refuses a status its user already holds, before anything is charged
// (rpg-project#1131, slice 8c). The rule is the rules module's
// (features.RefuseHeldStatus); the door asks it for whoever handed the
// description out.

// TEST 3. When it is gone she can again.
func (s *ActivationTestSuite) TestAUserWhoNoLongerHoldsTheStatusRagesAgain() {
	definition := s.rageAtTheDoorDescription()
	saved := s.aBarbarianWhoRagedLastTurn(definition)
	saved.Conditions = nil

	out, err := s.ragesAtTheDoor(events.NewEventBus(), saved, definition, 2)

	s.Require().NoError(err)
	again := dirty(out, heroID)
	s.Equal([]string{refs.Conditions.Raging().String()}, conditionRefs(again))
	s.Zero(again.Resources[resources.RageCharges].Current)
}

// TEST 4. Only a status is asked: a raging user's heal on its user, and a
// description that is only its price, are not refused for the status she holds.
func (s *ActivationTestSuite) TestOnlyADescriptionThatPutsAStatusIsAskedWhetherItIsHeld() {
	raging, err := ragingForTest(s.T(), activationFighterID).ToJSON()
	s.Require().NoError(err)

	s.Run("a heal on its user", func() {
		data := s.fighterAt(1, 4, 12)
		data.Conditions = []json.RawMessage{raging}

		out, err := s.resolveEffect(data, s.secondWindDescription(data), events.NewEventBus(), s.wolfParticipant())

		s.Require().NoError(err, "a heal is not asked")
		s.Equal(11, dirty(out, activationFighterID).HitPoints)
	})

	s.Run("a description that is only its price", func() {
		data := s.surgeFighter()
		data.Conditions = []json.RawMessage{raging}
		definition := s.actionSurgeDescription(data)
		_, puts := definition.StatusOnUser()
		s.Require().False(puts)

		out, err := s.resolveEffect(data, definition, events.NewEventBus(), s.wolfParticipant())

		s.Require().NoError(err, "a price is not asked")
		s.Equal(2, dirty(out, activationFighterID).ActionEconomy.ActionsRemaining)
	})
}
