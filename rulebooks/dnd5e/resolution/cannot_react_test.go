// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
	"github.com/stretchr/testify/require"
)

// A holder who cannot act is offered no reaction, at any door that offers
// one: asleep (a site's status answering Can act with a Cannot, as stunned,
// paralyzed or incapacitated would) spends no reaction on Wrath of the
// Storm, Protection or an opportunity attack. Two layers say so: the
// offer's pricing asks Can act ([courier.canPay], [cannotAct]), and the
// root's ledger the pricing pays through (combat.CanPay over a character's
// or monster's ledger) reads no reaction to spend for a holder that cannot
// act. These pin the outcome at every offering door, whichever layer
// answers.

// withAsleepSite is site with the site's asleep compiled in.
func withAsleepSite(s interface{ Require() *require.Assertions }, site string) map[string]json.RawMessage {
	var written map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(site), &written))
	compiled, err := status.CompileStatus(&status.CompileInput{ID: "asleep", Status: json.RawMessage(asleepSiteStatus)})
	s.Require().NoError(err)
	for id, raw := range compiled.Statuses {
		written[id] = raw
	}
	return written
}

// asleepGame is the strike scenes' game with asleep in it.
func (s *StrikeCourierTestSuite) asleepGame() {
	game, err := shapesGame(withAsleepSite(s, courierSite), nil)
	s.Require().NoError(err)
	s.game = game
}

// TestAnAsleepHolderIsNotOfferedWrath: the hero's dagger hits the ally,
// who holds Wrath of the Storm and a reaction but is asleep; the storm is
// not offered, so nothing is saved, nothing is dealt back and the
// reaction stays.
func (s *StrikeCourierTestSuite) TestAnAsleepHolderIsNotOfferedWrath() {
	s.asleepGame()
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
	s.roll(15, 3)
	o, out := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, wrath, status.Data{ID: "asleep"}), s.member(courierClericID))
	s.True(o.Hit)
	s.Empty(o.StatusDamage, "the storm is not offered")
	s.Empty(out.Saved)
	s.Equal(1, reactionsOf(out, allyID), "the reaction stays")
	s.Empty(s.roller.faces)
}

// TestAnAsleepProtectorIsNotOffered: the protector beside the ally,
// holding a shield and a reaction, is asleep: the attack rolls one die.
func (s *StrikeCourierTestSuite) TestAnAsleepProtectorIsNotOffered() {
	s.asleepGame()
	protector := s.reacting(courierClericID, status.Data{ID: "fighting_style_protection"}, status.Data{ID: "asleep"})
	protector.Character.Inventory = []character.InventoryItemData{{Type: shared.EquipmentTypeArmor, ID: armor.Shield, Quantity: 1}}
	protector.Character.EquipmentSlots = character.EquipmentSlots{character.SlotOffHand: armor.Shield}
	s.at[courierClericID] = spatial.Position{X: 2, Y: 2}

	s.roll(16, 1)
	o, out := s.strikeAt(s.strike(), s.member(heroID), s.member(allyID), protector)
	s.Equal(16, o.Roll, "an asleep protector imposes nothing")
	s.NotEqual(0, reactionsOf(out, courierClericID), "nor spends its reaction")
}

// TestAnAsleepReactorTakesNoOpportunityAttack: the hero leaves the
// reach of the ally, who has a reaction but is asleep: she is asked
// nothing and nothing fires.
func (s *MoveStatusTestSuite) TestAnAsleepReactorTakesNoOpportunityAttack() {
	game, err := shapesGame(withAsleepSite(s, `{}`), nil)
	s.Require().NoError(err)
	s.game = game
	swings := &everyoneSwings{}
	cast := s.cast()
	cast[1] = s.fighting(allyID, 1, status.Data{ID: "asleep"})
	out, err := s.run(s.step(swings), cast...)
	s.Require().NoError(err)

	s.Empty(swings.asked, "an asleep reactor is put no offer")
	s.Empty(s.moved(out).Reactions)
}

// TestAnAsleepMonsterTakesNoOpportunityAttack: the same step past a wolf
// that holds the free reaction. Awake, it is asked; asleep, it is put no
// offer: a monster's ledger reads its cannot-act as a character's does.
func (s *MoveStatusTestSuite) TestAnAsleepMonsterTakesNoOpportunityAttack() {
	game, err := shapesGame(withAsleepSite(s, `{}`), nil)
	s.Require().NoError(err)
	s.game = game
	wolf := func(held ...status.Data) Participant {
		w := monsters.NewWolf(allyID).ToData()
		w.Statuses = append(status.FreeReactions(), held...)
		return Participant{Monster: w}
	}

	cast := s.cast()
	cast[1] = wolf()
	swings := &everyoneSwings{}
	_, err = s.run(s.step(swings), cast...)
	s.Require().NoError(err)
	s.Equal([]string{allyID}, swings.asked, "control: an awake wolf is asked")

	cast[1] = wolf(status.Data{ID: "asleep"})
	swings = &everyoneSwings{}
	out, err := s.run(s.step(swings), cast...)
	s.Require().NoError(err)
	s.Empty(swings.asked, "an asleep wolf is put no offer")
	s.Empty(s.moved(out).Reactions)
}
