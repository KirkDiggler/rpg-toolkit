// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// wield_test.go: [WieldAttacks], the one door a host describes an attack
// from (rpg-project#2061). Every case holds the door's answer against the
// die a strike with the same definition rolls, and, where the projection
// shows the attack, against the projection's action and its weapon line:
// one decision, read four ways.

// wielded is the door's answer for definitions on record, in game.
func (s *MartialArtsDieTestSuite) wielded(
	game *status.Game, record *character.Data, definitions ...combatActions.Definition,
) []WieldedAttack {
	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: game, Character: record, Definitions: definitions})
	s.Require().NoError(err)
	s.Require().Len(out.Attacks, len(definitions), "one answer per definition, in order")
	return out.Attacks
}

// slotAttack is record's attack from slot, as the sheet assembles it.
func (s *MartialArtsDieTestSuite) slotAttack(record *character.Data, slot character.InventorySlot) combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	definition, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{Slot: slot})
	s.Require().NoError(err)
	return definition
}

// martialArtsBonus is record's Martial Arts bonus strike, as the sheet
// assembles it outside any hand.
func (s *MartialArtsDieTestSuite) martialArtsBonus(record *character.Data) combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfMartialArtsBonusAttack(sheet)
	s.Require().NoError(err)
	definition, err := character.AssembleMartialArtsBonusAttack(sheet, &character.AssembleMartialArtsBonusAttackInput{Cost: price})
	s.Require().NoError(err)
	return definition
}

// bonusMelee is the bonus melee attack Frenzy banks, as the sheet
// assembles it for record's main hand.
func (s *MartialArtsDieTestSuite) bonusMelee(record *character.Data) combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfBonusMeleeAttack(sheet)
	s.Require().NoError(err)
	definition, err := character.AssembleBonusMeleeAttack(sheet, &character.AssembleBonusMeleeAttackInput{Cost: price})
	s.Require().NoError(err)
	return definition
}

// rolls is the one die the strike with definition rolls, read off the
// roller: the d20 and then that die, nothing else.
func (s *MartialArtsDieTestSuite) rolls(game *status.Game, record *character.Data, definition combatActions.Definition, die string) {
	_, calls := s.strikeWith(game, record, definition, die, 2)
	s.Equal([]string{"Roll(d20)", "RollN(1,d" + die[2:] + ")"}, calls, "the strike rolls %s", die)
}

// TestTheDoorWieldsEveryAttackTheWayTheStrikeRolls: at monk levels 1, 5
// and 17, the main hand's dagger, the off hand's dagger, the Martial Arts
// bonus strike and the bonus melee attack Frenzy banks are each wielded by
// the door with the die and the ability the strike rolls them with (the
// Martial Arts die or the weapon's own, whichever is higher; Dexterity),
// and the bonus follows the ability. The two hands agree with the
// projection's actions too; the granted two are assembled outside the
// projection, which is why the door takes a definition and not a slot.
func (s *MartialArtsDieTestSuite) TestTheDoorWieldsEveryAttackTheWayTheStrikeRolls() {
	game := s.game()
	for _, level := range []int{1, 5, 17} {
		record := holding(s.monkAt(level), weapons.Dagger, weapons.Dagger)
		die := higher(martialArtsDie(level), "1d4")
		unarmed := holding(s.monkAt(level), "", "")
		cases := []struct {
			name       string
			record     *character.Data
			definition combatActions.Definition
			die        string
		}{
			{"main hand", record, s.slotAttack(record, character.SlotMainHand), die},
			{"off hand", record, s.slotAttack(record, character.SlotOffHand), die},
			{"Martial Arts bonus strike", unarmed, s.martialArtsBonus(unarmed), martialArtsDie(level)},
			{"Frenzy's bonus attack", record, s.bonusMelee(record), die},
		}
		for _, c := range cases {
			name := c.name
			given := c.definition
			s.Require().NotNil(given.Attack, "level %d, %s", level, name)
			answer := s.wielded(game, c.record, given)[0]
			s.Require().Empty(answer.Refused, "level %d, %s", level, name)
			attack := answer.Definition.Attack
			s.Equal(c.die, s.primaryDice(attack), "level %d, %s: the door's die", level, name)
			s.Require().NotNil(attack.Ability, "level %d, %s", level, name)
			s.Equal(abilities.DEX, attack.Ability.Ability, "level %d, %s: Dexterity", level, name)
			if given.Attack.Ability != nil {
				s.Equal(given.Attack.AttackBonus+attack.Ability.Modifier-given.Attack.Ability.Modifier, attack.AttackBonus,
					"level %d, %s: the bonus follows the ability", level, name)
			}
			s.rolls(game, c.record, given, c.die)
		}
		out := s.projected(game, record)
		s.Require().Len(out.Actions, 2)
		door := s.wielded(game, record, s.slotAttack(record, character.SlotMainHand), s.slotAttack(record, character.SlotOffHand))
		for i := range out.Actions {
			s.Equal(out.Actions[i].Attack, door[i].Definition.Attack, "level %d: the projection's action %d is the door's", level, i)
		}
		s.Equal(die+" piercing damage · off-hand "+die+" piercing damage", out.Equipment.MainHandDamage,
			"level %d: the sheet's line is the door's", level)
	}
}

// TestTheDoorWieldsAShillelaghClub: a druid's club under Shillelagh is
// wielded 1d8 with Wisdom, rolled 1d8, projected 1d8 and shown 1d8.
func (s *MartialArtsDieTestSuite) TestTheDoorWieldsAShillelaghClub() {
	game := s.game()
	record := holding(asClass(s.monkAt(1), classes.Druid), weapons.Club, "", shillelaghOnTheClub())
	given := s.slotAttack(record, character.SlotMainHand)
	s.Equal("1d4", s.primaryDice(given.Attack), "precondition: the sheet's own club is 1d4")
	answer := s.wielded(game, record, given)[0]
	s.Require().Empty(answer.Refused)
	s.Equal("1d8", s.primaryDice(answer.Definition.Attack))
	s.Equal(abilities.WIS, answer.Definition.Attack.Ability.Ability)
	s.Equal(s.mainHand(s.projected(game, record)).Attack, answer.Definition.Attack)
	s.Equal("1d8 bludgeoning damage", s.projected(game, record).Equipment.MainHandDamage)
	s.rolls(game, record, given, "1d8")
}

// TestARefusedAttackComesBackWithItsReasonNotAnError: the door refuses a
// fighter's Martial Arts dagger in the strike's own words, beside a
// longsword it wields, and fails neither: a refused row says why, the
// caller's other rows stand. The definition comes back as it was handed
// in, so the row can still be named.
func (s *MartialArtsDieTestSuite) TestARefusedAttackComesBackWithItsReasonNotAnError() {
	game := s.game()
	record := holding(s.fighterWithMartialArts(), weapons.Longsword, weapons.Dagger)
	dagger := s.slotAttack(record, character.SlotOffHand)
	longsword := s.slotAttack(record, character.SlotMainHand)
	answers := s.wielded(game, record, dagger, longsword)

	s.Require().Len(answers[0].Refused, 1)
	s.Equal("Martial Arts", answers[0].Refused[0].Name)
	s.Equal("cannot be used by this creature", answers[0].Refused[0].Why)
	s.Equal(dagger, answers[0].Definition, "handed back unchanged")
	strikeErr := s.strikeRefused(game, record, dagger)
	s.ErrorIs(strikeErr, status.ErrNoNumber)
	kind, steps, ok := refusalOf(strikeErr)
	s.Require().True(ok)
	s.Equal(answers[0].Refused, steps, "the strike is refused in the same steps")
	s.Equal(answers[0].RefusedFor, kind, "and of the same kind")

	s.Empty(answers[1].Refused)
	s.Equal("1d8", s.primaryDice(answers[1].Definition.Attack), "the other row stands")
}

// TestADefinitionWithNoAttackComesBackAsItCame: the door wields attacks;
// anything else handed in is handed back.
func (s *MartialArtsDieTestSuite) TestADefinitionWithNoAttackComesBackAsItCame() {
	plain := combatActions.Definition{Name: "Dash"}
	answer := s.wielded(s.game(), holding(s.monkAt(1), "", ""), plain)[0]
	s.Empty(answer.Refused)
	s.Equal(plain, answer.Definition)
}

// TestTheDoorRefusesNoInput: no input is [ErrNilInput], no game is
// [ErrNoGame], as the projection's.
func (s *MartialArtsDieTestSuite) TestTheDoorRefusesNoInput() {
	_, err := WieldAttacks(s.ctx, nil)
	s.ErrorIs(err, ErrNilInput)
	_, err = WieldAttacks(s.ctx, &WieldAttacksInput{Character: holding(s.monkAt(1), "", "")})
	s.ErrorIs(err, ErrNoGame)
}
