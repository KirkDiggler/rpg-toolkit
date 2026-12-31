// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// wield_bonus_test.go: the door carries what the strike rolls, bonus
// included (rpg-project#2061). Each case reads one row from [WieldAttacks]
// and swings the same definition, and both must say the same number: one
// function fills the same bonus with the same numbers ([heldBonuses], the
// strike's hearing).

// sheetOf is class's level-1 sheet, made through the draft with its first
// options, holding hands.
func (s *WieldRowsTestSuite) sheetOf(class classes.Class, hands rowHands) *character.Data {
	return hands.held(cloneRecord(s, s.rowSheets(class)[0]))
}

// mainHandOf is record's main-hand attack as the sheet assembles it.
func (s *WieldRowsTestSuite) mainHandOf(record *character.Data) combatActions.Definition {
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	d, err := character.AssembleAttack(sheet, &character.AssembleAttackInput{Slot: character.SlotMainHand})
	s.Require().NoError(err)
	return d
}

// doorRow is the door's one answer for definition on record.
func (s *WieldRowsTestSuite) doorRow(record *character.Data, definition combatActions.Definition) WieldedAttack {
	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: rulebookGame(), Character: record, Definitions: []combatActions.Definition{definition}})
	s.Require().NoError(err)
	s.Require().Len(out.Attacks, 1)
	s.Require().Empty(out.Attacks[0].Refused)
	return out.Attacks[0]
}

// statusDamage is every flat amount a status added to o's blow, by the
// status's title.
func statusDamage(o StrikeOutcome) map[string]int {
	out := map[string]int{}
	for _, c := range o.DamageComponents {
		if c.Source == dnd5eEvents.DamageSourceStatus && c.Roll.Modifier != nil {
			out[c.Roll.Source.Name] += *c.Roll.Modifier
		}
	}
	return out
}

// TestArcherysPlusTwoIsOnTheRowAndOnTheRoll: a fighter with Archery
// holding a longbow: the row says +2 more than the sheet's own attack
// bonus, from Archery, and the strike's attack total is the d20 and
// exactly that.
func (s *WieldRowsTestSuite) TestArcherysPlusTwoIsOnTheRowAndOnTheRoll() {
	record := s.sheetOf(classes.Fighter, rowHands{main: string(weapons.Longbow)})
	s.Require().True(holdsStatus(record, "fighting_style_archery"), "precondition: the fighter's first style is Archery")
	given := s.mainHandOf(record)
	row := s.doorRow(record, given)

	s.Equal([]WieldedBonus{{Roll: status.Attack, Status: "fighting_style_archery", Title: "Archery", Bonus: status.Bonus{Amount: 2}}}, row.Bonuses)
	s.Equal(given.Attack.AttackBonus+2, row.AttackBonus(), "the row's to-hit is the sheet's and Archery's")
	s.Zero(row.DamageBonus())

	outcome, err := s.rowStrike(rulebookGame(), record, given)
	s.Require().NoError(err)
	s.Equal(row.AttackBonus(), outcome.Total-outcome.Roll, "the strike rolls the row's to-hit")
}

// TestRageAndDuelingAreOnTheRowAndOnTheBlow: a raging barbarian's
// greataxe and a dueling fighter's longsword beside a shield (alone, it is
// swung in two hands, where Dueling does not apply) each say +2 damage on the
// row, and the blow carries exactly that line, named by the status.
func (s *WieldRowsTestSuite) TestRageAndDuelingAreOnTheRowAndOnTheBlow() {
	raging := s.sheetOf(classes.Barbarian, rowHands{main: string(weapons.Greataxe)})
	raging.Statuses = append(raging.Statuses, status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}})
	dueling := s.sheetOf(classes.Fighter, rowHands{main: string(weapons.Longsword), off: string(armor.Shield)})
	for i := range dueling.Statuses {
		if dueling.Statuses[i].ID == "fighting_style_archery" {
			dueling.Statuses[i] = status.Data{ID: "fighting_style_dueling"}
		}
	}
	for _, c := range []struct {
		name, title string
		record      *character.Data
	}{{"rage", "Raging", raging}, {"dueling", "Dueling", dueling}} {
		given := s.mainHandOf(c.record)
		row := s.doorRow(c.record, given)
		s.Require().Len(row.Bonuses, 1, c.name)
		s.Equal(status.Damage, row.Bonuses[0].Roll, c.name)
		s.Equal(c.title, row.Bonuses[0].Title, c.name)
		s.Equal(2, row.DamageBonus(), "%s: the row's damage bonus", c.name)
		s.Equal(given.Attack.AttackBonus, row.AttackBonus(), "%s: no to-hit change", c.name)

		outcome, err := s.rowStrike(rulebookGame(), c.record, given)
		s.Require().NoError(err)
		s.Equal(map[string]int{c.title: row.DamageBonus()}, statusDamage(outcome), "%s: the blow adds the row's bonus", c.name)
	}
}

// TestTwoWeaponFightingsModifierIsOnTheOffHandRow: a fighter with
// Two-Weapon Fighting holding two daggers: the off-hand bonus attack's
// row adds the attack's ability modifier as damage, and the blow adds the
// same.
func (s *WieldRowsTestSuite) TestTwoWeaponFightingsModifierIsOnTheOffHandRow() {
	record := s.sheetOf(classes.Fighter, rowHands{main: string(weapons.Dagger), off: string(weapons.Dagger)})
	for i := range record.Statuses {
		if record.Statuses[i].ID == "fighting_style_archery" {
			record.Statuses[i] = status.Data{ID: "fighting_style_two_weapon_fighting"}
		}
	}
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfOffHandAttack(sheet)
	s.Require().NoError(err)
	given, err := character.AssembleOffHandAttack(sheet, &character.AssembleOffHandAttackInput{Cost: price})
	s.Require().NoError(err)
	row := s.doorRow(record, given)

	s.Require().NotNil(row.Definition.Attack.Ability)
	modifier := row.Definition.Attack.Ability.Modifier
	s.Require().Positive(modifier, "precondition: a modifier to add")
	s.Equal(modifier, row.DamageBonus(), "the row adds the ability modifier")
	outcome, err := s.rowStrike(rulebookGame(), record, given)
	s.Require().NoError(err)
	s.Equal(map[string]int{"Two-Weapon Fighting": modifier}, statusDamage(outcome))
}

// TestSneakAttackIsNotOnTheRow: a rogue holds Sneak Attack, but whether it
// adds anything depends on the target (an ally beside it) or the roll
// (advantage); the row says nothing of it, and the strike at a lone wolf
// adds nothing either.
func (s *WieldRowsTestSuite) TestSneakAttackIsNotOnTheRow() {
	record := s.sheetOf(classes.Rogue, rowHands{main: string(weapons.Rapier)})
	s.Require().True(holdsStatus(record, "sneak_attack"), "precondition: the rogue holds Sneak Attack")
	given := s.mainHandOf(record)
	row := s.doorRow(record, given)
	s.Empty(row.Bonuses, "what depends on the target or the roll is the strike's to decide")
	outcome, err := s.rowStrike(rulebookGame(), record, given)
	s.Require().NoError(err)
	s.Empty(statusDamage(outcome))
}

// TestOneRowsUnanswerableStatusRefusesOnlyThatRow: a monk holding a club
// under Shillelagh: Shillelagh is bound to the main hand, and the Martial
// Arts bonus strike is made from no hand, so Shillelagh cannot answer it.
// That row is refused with that reason, the club's row is answered (here
// refused as the players' choice between Martial Arts and Shillelagh), and
// the call does not fail. The strike of the bonus attack is refused in the
// same words.
func (s *WieldRowsTestSuite) TestOneRowsUnanswerableStatusRefusesOnlyThatRow() {
	record := s.sheetOf(classes.Monk, rowHands{main: string(weapons.Club)})
	record.Statuses = append(record.Statuses, shillelaghOnTheClub())
	sheet, err := character.Load(s.ctx, record)
	s.Require().NoError(err)
	price, err := character.CostOfMartialArtsBonusAttack(sheet)
	s.Require().NoError(err)
	bonus, err := character.AssembleMartialArtsBonusAttack(sheet, &character.AssembleMartialArtsBonusAttackInput{Cost: price})
	s.Require().NoError(err)
	club := s.mainHandOf(record)

	out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: rulebookGame(), Character: record, Definitions: []combatActions.Definition{club, bonus}})
	s.Require().NoError(err, "one row's refusal never fails the call")
	s.Require().Len(out.Attacks, 2)
	s.Len(out.Attacks[0].Refused, 2, "the club is the player's choice between two copies")
	s.Require().Len(out.Attacks[1].Refused, 1)
	s.Equal("Depends on which hand holds the weapon", out.Attacks[1].Refused[0].Why)
	s.Equal(bonus, out.Attacks[1].Definition, "handed back unchanged")
	s.Empty(out.Attacks[1].Bonuses)

	_, strikeErr := s.rowStrike(rulebookGame(), record, bonus)
	s.Require().Error(strikeErr)
	s.ErrorIs(strikeErr, ErrStatusCannotAnswer)
	kind, steps, ok := refusalOf(strikeErr)
	s.Require().True(ok)
	s.Equal(out.Attacks[1].Refused, steps, "the strike is refused in the same steps")
	s.Equal(out.Attacks[1].RefusedFor, kind, "and of the same kind")
}

// worldBonuses are four statuses a world might give, each drawing the
// line differently: honed_edge is +1 damage on a slashing blow (the blow's
// type is the attack's own), searing is 2 fire damage (a typed part),
// steady_hand is +1 to hit on an ordinary attack (opportunity "no"), and
// hunter is +3 damage against a hurt target (the target's).
const worldBonuses = `{
  "honed_edge": {"again": "replace", "effects": [{"on": ["damage"], "when": [{"type": ["slashing"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
  "searing": {"again": "replace", "effects": [{"on": ["damage"], "do": [{"kind": "bonus", "amount": 2, "type": "fire"}]}]},
  "steady_hand": {"again": "replace", "effects": [{"on": ["attack"], "when": [{"opportunity": ["no"]}], "do": [{"kind": "bonus", "amount": 1}]}]},
  "hunter": {"again": "replace", "effects": [{"on": ["damage"], "when": [{"target_hurt": ["yes"]}], "do": [{"kind": "bonus", "amount": 3}]}]}
}`

// TestAWorldsBonusesFollowTheSameLine: a fighter holding the four
// [worldBonuses] and a longsword: the row carries the slashing +1, the 2
// fire and the +1 to hit, never the hunter's +3, and the strike at an
// unhurt wolf rolls exactly the row. With a club the slashing +1 is gone
// from both. An opportunity attack is not an ordinary attack, so it rolls
// without the +1 to hit the row shows.
func (s *WieldRowsTestSuite) TestAWorldsBonusesFollowTheSameLine() {
	var shapes map[string]json.RawMessage
	s.Require().NoError(json.Unmarshal([]byte(worldBonuses), &shapes))
	game, err := shapesGame(shapes, nil)
	s.Require().NoError(err)
	world := []status.Data{{ID: "honed_edge"}, {ID: "searing"}, {ID: "steady_hand"}, {ID: "hunter"}}

	for _, c := range []struct {
		weapon weapons.WeaponID
		damage map[string]int
		// blow is damage as the blow names it: these world statuses
		// carry no title, so by their names (status.NameOf).
		blow map[string]int
	}{
		{weapons.Longsword, map[string]int{"honed_edge": 1, "searing": 2}, map[string]int{"Honed Edge": 1, "Searing": 2}},
		{weapons.Club, map[string]int{"searing": 2}, map[string]int{"Searing": 2}},
	} {
		record := s.sheetOf(classes.Fighter, rowHands{main: string(c.weapon)})
		record.Statuses = append(record.Statuses, world...)
		given := s.mainHandOf(record)
		out, err := WieldAttacks(s.ctx, &WieldAttacksInput{Game: game, Character: record, Definitions: []combatActions.Definition{given}})
		s.Require().NoError(err)
		row := out.Attacks[0]
		s.Require().Empty(row.Refused)
		said := map[string]int{}
		for _, b := range row.Bonuses {
			if b.Roll == status.Damage {
				said[b.Status] += b.Bonus.Amount
			}
			s.NotEqual("hunter", b.Status, "%s: the target's bonus is the strike's", c.weapon)
		}
		s.Equal(c.damage, said, "%s: the row's damage", c.weapon)
		total := 0
		for _, n := range c.damage {
			total += n
		}
		s.Equal(total, row.DamageBonus(), "%s: typed parts count", c.weapon)
		s.Equal(given.Attack.AttackBonus+1, row.AttackBonus(), "%s: steady hand", c.weapon)

		outcome, err := s.rowSwing(game, record, given, false)
		s.Require().NoError(err)
		s.Equal(row.AttackBonus(), outcome.Total-outcome.Roll, "%s: the strike rolls the row's to-hit", c.weapon)
		s.Equal(c.blow, statusDamage(outcome), "%s: the blow adds the row's damage", c.weapon)

		opportunity, err := s.rowSwing(game, record, given, true)
		s.Require().NoError(err)
		s.Equal(given.Attack.AttackBonus, opportunity.Total-opportunity.Roll, "%s: an opportunity attack is not an ordinary one", c.weapon)
	}
}

// holdsStatus says whether record holds the status id.
func holdsStatus(record *character.Data, id string) bool {
	for _, d := range record.Statuses {
		if d.ID == id {
			return true
		}
	}
	return false
}
