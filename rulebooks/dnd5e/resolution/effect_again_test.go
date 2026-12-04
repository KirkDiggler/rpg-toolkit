// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
)

// A thing whose status says a second giving starts over can be used while the
// status is held; one whose status ignores it is refused (rpg-project#1564,
// #1555). The tonic is bullsBlock with its answer to a second giving changed.

// bullsStartsOverBlock is the tonic's `defined` when the author says a second
// giving starts over.
const bullsStartsOverBlock = `{"name":"Bull's strength","changes":[{"advantage":"checks","when":{"ability":"strength"}}],` +
	`"maintenance":[{"ends_on":"rest"}],"again":"starts over"}`

// startsOverTonic is the tonicDescription of the tonic, with the status block
// saying a second giving starts over.
func (s *ActivationTestSuite) startsOverTonic(itemID string, charges int) magicitems.Data {
	given, err := features.GiveStatus(&features.GiveStatusInput{
		ID: bullsID, Defined: json.RawMessage(bullsStartsOverBlock), Rounds: bullsRounds, Action: features.HealActionBonus,
	})
	s.Require().NoError(err)

	return s.ownedThing(itemID, magicitems.Description{
		Ref:   core.Ref{Module: "site", Type: "items", ID: "bulls-tonic-again"},
		Name:  tonicWords,
		Pools: map[string]magicitems.Pool{"charges": {Maximum: charges}},
		Grants: map[string]magicitems.Grant{
			bullsGrant: {Ability: given.Ability, Parameters: given.Parameters, Pool: "charges", Uses: 1},
		},
	})
}

// TEST 5. A thing whose status starts over, used while the status is held, is
// not refused: its charge is spent and the status is due.
func (s *ActivationTestSuite) TestAStartsOverStatusDoesNotRefuseTheUseWhileHeld() {
	data := s.holder(s.startsOverTonic(tonicItem, 2))
	holding := s.giveBulls(data, firstRun)
	s.Require().NotEmpty(savedConditions(holding), "the status is held, given through the door")
	left, listed := chargesLeft(holding, tonicItem)
	s.Require().True(listed)
	s.Require().Equal(2, left, "two charges before the use")

	out, err := s.useStatus(holding, tonicItem, firstRun, 1)

	s.Require().NoError(err)
	left, listed = chargesLeft(dirty(out, activationFighterID), tonicItem)
	s.Require().True(listed)
	s.Equal(1, left, "the charge was spent")
	s.Equal([]DueStatus{{
		CharacterID: activationFighterID, ID: bullsID, Defined: json.RawMessage(bullsStartsOverBlock),
		Rounds: bullsRounds, ApplicationID: firstRun, Name: bullsName,
	}}, out.DueStatuses)
}
