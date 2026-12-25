// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// useRaw is the fighter using the tonic item itemID once, under tonicLink,
// with the output and the error as they come.
func (s *EffectGiveRoundsTestSuite) useRaw(data *character.Data, itemID string) (*Output, error) {
	in, definition := s.fixtures.statusInput(data, itemID, tonicLink)
	machine, err := NewAction(in)
	s.Require().NoError(err)
	return Resolve(s.ctx, &Input{
		World: s.fixtures.fighterOnlyWorld(), Participants: []Participant{{Character: data}}, Machine: machine,
		Game:         s.scenes.game,
		Cost:         &Cost{PayerID: activationFighterID, Profile: definition.Cost, Turn: &Turn{Number: 1, Speed: 30}},
		Capabilities: s.fixtures.statusCapabilities(),
	})
}

// Gap 38: a status-giving thing that cannot be paid for — its bonus
// action spent, or its charges at none — is refused ErrCannotPay, gives
// nothing and writes nothing; a one-charge tonic gives its status and is
// named used up; a worn cloak gives it and is named nothing.
func (s *EffectGiveRoundsTestSuite) TestAStatusGivingThingIsPaidForOrRefused() {
	spent := s.fixtures.holder(s.fixtures.tonic(tonicItem, 1))
	spent.Conditions = nil
	spent.ActionEconomy.BonusActionsRemaining = 0
	out, err := s.useRaw(spent, tonicItem)
	s.Require().ErrorIs(err, ErrCannotPay, "the bonus action is spent")
	s.Nil(out)
	s.Empty(spent.Statuses)

	tonic := s.fixtures.tonic(tonicItem, 1)
	tonic.Left["charges"] = 0
	empty := s.fixtures.holder(tonic)
	empty.Conditions = nil
	out, err = s.useRaw(empty, tonicItem)
	s.Require().ErrorIs(err, ErrCannotPay, "no charge is left")
	s.Nil(out)
	s.Empty(empty.Statuses)

	once := s.fixtures.holder(s.fixtures.tonic(tonicItem, 1))
	once.Conditions = nil
	out, err = s.useRaw(once, tonicItem)
	s.Require().NoError(err)
	s.Equal(map[string]string{bullsID: tonicLink}, links(statusesOf(out, activationFighterID)))
	s.Require().Len(out.UsedUp, 1)
	s.Equal(tonicItem, out.UsedUp[0].ItemID)

	description := s.fixtures.tonicDescription("bulls-cloak", "Bull's cloak", 1)
	description.Slots = []string{"cloak"}
	worn := s.fixtures.holderWearingTheCloak(s.fixtures.ownedThing("cloak-1", description))
	worn.Conditions = nil
	out, err = s.useRaw(worn, "cloak-1")
	s.Require().NoError(err)
	s.Equal(map[string]string{bullsID: tonicLink}, links(statusesOf(out, activationFighterID)))
	s.Empty(out.UsedUp, "a worn cloak is not used up")
}

// Gap 39, second half: a barbarian whose raging has ended rages again.
func (s *ActivationTwinTestSuite) TestARageEndedRagesAgain() {
	raged, err := s.rage(twinStatusesOnly(s.fixtures.barbarian(2)), s.wolfWorld())
	s.Require().NoError(err)
	hero := dirty(raged, heroID)
	s.Require().NotNil(hero)
	s.Contains(twinHeldNames(hero.Statuses), "raging")

	machine, err := NewBoundary(&BoundaryInput{Crossed: []encounter.Boundary{{Kind: encounter.CombatEnded, Subject: heroID, Round: 1}}})
	s.Require().NoError(err)
	ended, err := s.resolve(machine, s.wolfWorld(), dice.NewRoller(), nil, Participant{Character: hero})
	s.Require().NoError(err)
	calm := dirty(ended, heroID)
	s.Require().NotNil(calm)
	s.NotContains(twinHeldNames(calm.Statuses), "raging")

	calm.ActionEconomy = &character.ActionEconomyData{BonusActionsRemaining: 1}
	again, err := s.rage(calm, s.wolfWorld())
	s.Require().NoError(err, "an ended rage is no bar to raging again")
	s.Contains(twinHeldNames(dirty(again, heroID).Statuses), "raging")
}

// Gap 39, the heal half: the fighter holding raging drinks a healing
// draught; the heal lands and the held status does not refuse it.
func (s *ActivationTestSuite) TestAHealWhileHoldingAStatusIsNotRefused() {
	data := s.holder(s.draught("draught-1"))
	data.Conditions = nil
	data.Statuses = []status.Data{raging("rage-1")}
	out := s.resolveGrant(data, "draught-1", 1)
	sheet := dirty(out, activationFighterID)
	s.Require().NotNil(sheet)
	s.Equal(11, sheet.HitPoints, "4 plus a rolled 6 plus fighter level 1")
	s.Equal(map[string]string{"raging": "rage-1"}, links(sheet.Statuses), "still raging")
}
