// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// DamageCourierTestSuite is damage and the target step on the statuses path
// (courier plan R7): the hero strikes the ally beside it.
type DamageCourierTestSuite struct {
	strikeScenes
}

func TestDamageCourierSuite(t *testing.T) {
	suite.Run(t, new(DamageCourierTestSuite))
}

// focusedSite is a status the courier's site adds for these tests, in
// place of concentrating, which the rulebook compiles only beside a status
// that writes concentration: on hurt it asks its holder a DC 10
// Constitution save, and ends on a failed one.
const focusedSite = `"focused": {"again": "replace",
    "ends": [{"on": ["save_result"], "when": [{"for": ["focus"], "save": ["failed"]}], "why": "damaged"}],
    "effects": [{"on": ["hurt"], "do": [{"kind": "save", "to": "holder", "ability": "con", "dc": 10, "for": "focus"}]}]},
  `

func (s *DamageCourierTestSuite) SetupTest() {
	s.strikeScenes.SetupTest()
	s.game = s.gameOf(strings.Replace(courierSite, `"watchful":`, focusedSite+`"watchful":`, 1))
}

// strikeWith is the hero's strike at the ally with definition.
func (s *DamageCourierTestSuite) strikeWith(definition combatActions.Definition) *StrikeInput {
	in := s.strike()
	in.Definition = definition
	return in
}

// strongDagger is the dagger swung with Strength (+3) and a second pool of
// 1d4 fire: a two-type weapon.
func strongDagger() combatActions.Definition {
	d := dagger()
	d.Attack.Ability = &combatActions.AbilityContribution{Ability: abilities.STR, Modifier: 3}
	d.Attack.Damage = append(d.Attack.Damage, damage.Damage{Dice: "1d4", Type: damage.Fire})
	return d
}

// sturdy is a member with hp hit points of 50 most.
func (s *DamageCourierTestSuite) sturdy(id string, hp int, saved ...status.Data) Participant {
	p := s.member(id, saved...)
	p.Character.HitPoints, p.Character.MaxHitPoints = hp, 50
	return p
}

// amountOf is the amount of kind among instances.
func amountOf(instances []damage.Instance, kind damage.Type) int {
	total := 0
	for _, i := range instances {
		if i.Type == kind {
			total += i.Amount
		}
	}
	return total
}

func (s *DamageCourierTestSuite) TestRageAddsOnceToATwoTypeWeapon() {
	rage := status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}}
	s.roll(15, 3, 2)
	o, _ := s.strikeAt(s.strikeWith(strongDagger()), s.member(heroID, rage), s.member(allyID), s.member(courierClericID))
	s.True(o.Hit)
	s.Equal(10, o.Damage, "3 piercing and Strength's 3, 2 fire, and rage's 2 once")
	s.Equal(8, amountOf(o.DamageInstances, damage.Piercing), "rage's bonus is of the weapon's own type")
	s.Equal(2, amountOf(o.DamageInstances, damage.Fire))
}

func (s *DamageCourierTestSuite) TestSneakAttackDoublesOnACrit() {
	rogue := s.member(heroID, status.Data{ID: "sneak_attack"}, status.Data{ID: "reckless_attack"})
	rogue.Character.ClassID = classes.Rogue
	rogue.Character.Level, rogue.Character.Levels = 1, syntheticLevels(classes.Rogue, 1, 8, 5)
	s.roll(1, 20, 2, 2, 3, 4)
	o, _ := s.strikeAt(s.strike(), rogue, s.sturdy(allyID, 50), s.member(courierClericID))
	s.True(o.Critical)
	s.Empty(s.roller.faces, "the dagger's 1d4 and sneak's 1d6 both rolled twice")
	s.Equal(14, o.Damage, "2+2 and Dexterity's 3, and 3+4")
}

func (s *DamageCourierTestSuite) TestBrutalCriticalAddsOneUndoubledWeaponDie() {
	barbarian := s.member(heroID, status.Data{ID: "brutal_critical"})
	barbarian.Character.Level, barbarian.Character.Levels = 9, syntheticLevels(classes.Barbarian, 9, 12, 7)
	s.roll(20, 1, 1, 1, 1, 5)
	o, _ := s.strikeAt(s.strikeWith(greatswordDefinition()), barbarian, s.sturdy(allyID, 50), s.member(courierClericID))
	s.True(o.Critical)
	s.Empty(s.roller.faces, "4d6 for the doubled greatsword and one d6 brutal: not doubled")
	s.Equal(12, o.Damage, "four 1s, Strength's 3 and a 5")
	s.Equal(12, amountOf(o.DamageInstances, damage.Slashing), "brutal's die is of the weapon's type")
}

func (s *DamageCourierTestSuite) TestDivineFavorIsItsOwnRadiantComponent() {
	s.roll(15, 3, 2)
	o, _ := s.strikeAt(s.strike(), s.member(heroID, status.Data{ID: "divine_favor"}), s.member(allyID), s.member(courierClericID))
	s.Equal(8, o.Damage)
	s.Equal(6, amountOf(o.DamageInstances, damage.Piercing))
	s.Equal(2, amountOf(o.DamageInstances, damage.Radiant), "the favor is its own radiant component")
}

func (s *DamageCourierTestSuite) TestGreatWeaponFightingRerollsOnlyWeaponDice() {
	gwf := status.Data{ID: "fighting_style_great_weapon_fighting"}
	s.roll(15, 1, 6, 1, 5)
	o, _ := s.strikeAt(s.strikeWith(greatswordDefinition()), s.member(heroID, gwf, status.Data{ID: "divine_favor"}),
		s.sturdy(allyID, 50), s.member(courierClericID))
	s.Empty(s.roller.faces, "one reroll: the weapon's 1; the favor's 1 stands")
	s.Equal(14, amountOf(o.DamageInstances, damage.Slashing), "5 and 6 and Strength's 3")
	s.Equal(1, amountOf(o.DamageInstances, damage.Radiant))
}

// elemental is a strike of 1d10 slashing, 1d10 fire and 1d10 cold, with
// no ability modifier.
func elemental() combatActions.Definition {
	d := greatswordDefinition()
	d.Attack.Ability = nil
	d.Attack.Damage = []damage.Damage{
		{Dice: "1d10", Type: damage.Slashing}, {Dice: "1d10", Type: damage.Fire}, {Dice: "1d10", Type: damage.Cold},
	}
	return d
}

func (s *DamageCourierTestSuite) TestResistanceImmunityVulnerabilityPerComponent() {
	target := s.sturdy(allyID, 50, status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}},
		status.Data{ID: "immunity", With: map[string]any{"type": "fire"}},
		status.Data{ID: "vulnerability", With: map[string]any{"type": "cold"}})
	s.roll(15, 10, 10, 10)
	o, out := s.strikeAt(s.strikeWith(elemental()), s.member(heroID), target, s.member(courierClericID))
	s.Equal(5, amountOf(o.DamageInstances, damage.Slashing), "10 slashing halved")
	s.Equal(0, amountOf(o.DamageInstances, damage.Fire), "fire: nothing")
	s.Equal(20, amountOf(o.DamageInstances, damage.Cold), "cold doubled")
	s.Equal(25, o.Damage)
	s.Equal(25, hitPointsOf(out, allyID))

	untyped := elemental()
	untyped.Attack.Damage = []damage.Damage{{Dice: "1d10"}}
	s.roll(15, 10)
	_, err := s.run(NewStrike(s.strikeWith(untyped)), s.member(heroID), target, s.member(courierClericID))
	s.Require().Error(err, "an untyped pool never reaches damaged: the definition is refused first")
	s.ErrorContains(err, "damage type")
}

// fortitude is the ally on 5 hit points holding undead fortitude.
func (s *DamageCourierTestSuite) fortitude() Participant {
	return s.sturdy(allyID, 5, status.Data{ID: "undead_fortitude"})
}

func (s *DamageCourierTestSuite) TestUndeadFortitudeLeavesAtOneOnAPass() {
	s.roll(15, 3, 18)
	o, out := s.strikeAt(s.strike(), s.member(heroID), s.fortitude(), s.member(courierClericID))
	s.Empty(s.roller.faces, "the Constitution save was rolled")
	s.Equal(1, hitPointsOf(out, allyID), "left standing at 1")
	s.Equal(4, o.Damage, "the trace explains the 2 the save took off the 6")
}

func (s *DamageCourierTestSuite) TestUndeadFortitudeDropsOnAFail() {
	s.roll(15, 3, 2)
	_, out := s.strikeAt(s.strike(), s.member(heroID), s.fortitude(), s.member(courierClericID))
	s.Empty(s.roller.faces)
	s.Equal(0, hitPointsOf(out, allyID))
}

func (s *DamageCourierTestSuite) TestUndeadFortitudeNotOnRadiant() {
	s.roll(15, 3, 2)
	_, out := s.strikeAt(s.strike(), s.member(heroID, status.Data{ID: "divine_favor"}), s.fortitude(), s.member(courierClericID))
	s.Empty(s.roller.faces, "no save: the blow carried radiant")
	s.Equal(0, hitPointsOf(out, allyID))
}

func (s *DamageCourierTestSuite) TestUndeadFortitudeNotOnACrit() {
	s.roll(20, 3, 3)
	_, out := s.strikeAt(s.strike(), s.member(heroID), s.fortitude(), s.member(courierClericID))
	s.Empty(s.roller.faces, "no save: the blow was a critical")
	s.Equal(0, hitPointsOf(out, allyID))
}

func (s *DamageCourierTestSuite) TestWrathsHalfRoundsDown() {
	wrath := status.Data{ID: "wrath_of_the_storm", Have: map[string]int{"uses": 1}, With: map[string]any{"uses": 1, "save_dc": 13}}
	s.roll(15, 3, 18, 4, 5)
	_, out := s.strikeAt(s.strike(), s.member(heroID), s.reacting(allyID, wrath), s.member(courierClericID))
	s.Equal(10, hitPointsOf(out, heroID), "half of 9 is 4")
}

// TestABystandersStatusChangesNoDamage: what a bystander holds touches
// neither the blow nor its taking (reconcile group 8).
func (s *DamageCourierTestSuite) TestABystandersStatusChangesNoDamage() {
	cleric := s.member(courierClericID, status.Data{ID: "raging", With: map[string]any{"damage_bonus": 2}},
		status.Data{ID: "divine_favor"}, status.Data{ID: "immunity", With: map[string]any{"type": "piercing"}})
	s.roll(15, 3)
	o, _ := s.strikeAt(s.strike(), s.member(heroID), s.member(allyID), cleric)
	s.Equal(6, o.Damage)
	s.Empty(s.roller.faces)
}

// TestAWardedAttackSpendsNoGuidingBoltOrTrueStrike: guiding bolt is spent
// on attack_proceeds and true strike on attack, so an attack a ward stops
// spends neither; an attack that goes ahead spends both.
func (s *DamageCourierTestSuite) TestAWardedAttackSpendsNoGuidingBoltOrTrueStrike() {
	strike := status.Data{ID: "true_strike", With: map[string]any{"target": allyID, status.NumberTurnEnds: 2}}
	bolt := status.Data{ID: "guiding_bolt", With: map[string]any{status.GiverHole: courierClericID}}
	ward := status.Data{ID: "sanctuary", With: map[string]any{status.GiverHole: courierClericID, status.NumberCasterSaveDC: 13}}
	s.roll(2)
	o, out := s.strikeAt(s.strike(), s.member(heroID, strike), s.member(allyID, bolt, ward), s.member(courierClericID))
	s.Require().NotNil(o.Warded)
	for _, e := range endedReasons(out) {
		s.NotEqual(status.RefOf("guiding_bolt").String(), e[1], "the warded attack never proceeded: the bolt is kept")
		s.NotEqual(status.RefOf("true_strike").String(), e[1], "the attacker never heard attack: true strike is kept")
	}

	s.roll(4, 16, 1, 1)
	o, out = s.strikeAt(s.strike(), s.member(heroID, strike), s.member(allyID, bolt), s.member(courierClericID))
	s.Equal(16, o.Roll, "true strike's and the bolt's advantage")
	ended := endedReasons(out)
	s.Contains(ended, [3]string{heroID, status.RefOf("true_strike").String(), "emptied"})
	s.Contains(ended, [3]string{allyID, status.RefOf("guiding_bolt").String(), "emptied"}, "spent on attack_proceeds")
}

// TestConcentrationSavesOncePerBlow: a two-type blow is heard as hurt once,
// so a status that saves on hurt saves once (focused stands in for
// concentrating, which the rulebook's game holds only beside a status that
// writes concentration).
func (s *DamageCourierTestSuite) TestConcentrationSavesOncePerBlow() {
	keeping := status.Data{ID: "focused"}
	s.roll(15, 3, 2, 18)
	_, out := s.strikeAt(s.strikeWith(strongDagger()), s.member(heroID), s.member(allyID, keeping), s.member(courierClericID))
	s.Empty(s.roller.faces, "one save for the two-type blow")
	s.Equal(6, hitPointsOf(out, allyID))
	for _, e := range endedReasons(out) {
		s.NotEqual(allyID, e[0], "a made save keeps concentration")
	}

	s.roll(15, 3, 2, 2)
	_, out = s.strikeAt(s.strikeWith(strongDagger()), s.member(heroID), s.member(allyID, keeping), s.member(courierClericID))
	s.Empty(s.roller.faces)
	s.Contains(endedReasons(out), [3]string{allyID, status.RefOf("focused").String(), string(status.ReasonDamaged)})
}

// TestUndeadFortitudesDCRisesWithTheDamage: the save is 5 plus the damage
// taken, so a harder blow asks a harder save.
func (s *DamageCourierTestSuite) TestUndeadFortitudesDCRisesWithTheDamage() {
	for _, blow := range []struct{ face, damage int }{{3, 6}, {4, 7}} {
		s.roll(15, blow.face, 10)
		_, out := s.strikeAt(s.strike(), s.member(heroID), s.fortitude(), s.member(courierClericID))
		s.Empty(s.roller.faces)
		s.Require().Len(out.Saved, 1, "the fortitude save is told")
		s.Equal(5+blow.damage, out.Saved[0].Save.DC, "5 + the %d damage taken", blow.damage)
	}
}
