// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package choices_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/spells"
)

// DomainSpellTableSuite pins every domain's spell table at every level
// (review 6580641801 on rpg-toolkit#3304, rpg-project#1949): the pair a
// domain gives at cleric 1, 3, 5, 7 and 9, the 2014 tables, and nothing at
// the even levels between.
type DomainSpellTableSuite struct{ suite.Suite }

func TestDomainSpellTableSuite(t *testing.T) { suite.Run(t, new(DomainSpellTableSuite)) }

// domainSpellTable is each domain's pairs, at cleric 1, 3, 5, 7 and 9.
var domainSpellTable = map[classes.Subclass][5][2]spells.Spell{
	classes.LifeDomain: {
		{spells.Bless, spells.CureWounds},
		{spells.LesserRestoration, spells.SpiritualWeapon},
		{spells.BeaconOfHope, spells.Revivify},
		{spells.DeathWard, spells.GuardianOfFaith},
		{spells.MassCureWounds, spells.RaiseDead},
	},
	classes.LightDomain: {
		{spells.BurningHands, spells.FaerieFire},
		{spells.FlamingSphere, spells.ScorchingRay},
		{spells.Daylight, spells.Fireball},
		{spells.GuardianOfFaith, spells.WallOfFire},
		{spells.FlameStrike, spells.Scrying},
	},
	classes.NatureDomain: {
		{spells.AnimalFriendship, spells.SpeakWithAnimals},
		{spells.Barkskin, spells.SpikeGrowth},
		{spells.PlantGrowth, spells.WindWall},
		{spells.DominateBeast, spells.GraspingVine},
		{spells.InsectPlague, spells.TreeStride},
	},
	classes.TempestDomain: {
		{spells.FogCloud, spells.Thunderwave},
		{spells.GustOfWind, spells.Shatter},
		{spells.CallLightning, spells.SleetStorm},
		{spells.ControlWater, spells.IceStorm},
		{spells.DestructiveWave, spells.InsectPlague},
	},
	classes.TrickeryDomain: {
		{spells.CharmPerson, spells.DisguiseSelf},
		{spells.MirrorImage, spells.PassWithoutTrace},
		{spells.Blink, spells.DispelMagic},
		{spells.DimensionDoor, spells.Polymorph},
		{spells.DominatePerson, spells.ModifyMemory},
	},
	classes.WarDomain: {
		{spells.DivineFavor, spells.ShieldOfFaith},
		{spells.MagicWeapon, spells.SpiritualWeapon},
		{spells.CrusadersMantle, spells.SpiritGuardians},
		{spells.FreedomOfMovement, spells.Stoneskin},
		{spells.FlameStrike, spells.HoldMonster},
	},
	classes.KnowledgeDomain: {
		{spells.Command, spells.Identify},
		{spells.Augury, spells.Suggestion},
		{spells.Nondetection, spells.SpeakWithDead},
		{spells.ArcaneEye, spells.Confusion},
		{spells.LegendLore, spells.Scrying},
	},
	classes.DeathDomain: {
		{spells.FalseLife, spells.RayOfSickness},
		{spells.BlindnessDeafness, spells.RayOfEnfeeblement},
		{spells.AnimateDead, spells.VampiricTouch},
		{spells.Blight, spells.DeathWard},
		{spells.AntiLifeShell, spells.Cloudkill},
	},
}

// TestEveryDomainGivesItsPairAtItsLevel: at cleric level L a domain holds
// exactly the pairs of its rows up to L, in row order, each once.
func (s *DomainSpellTableSuite) TestEveryDomainGivesItsPairAtItsLevel() {
	for _, sub := range classes.Subclasses(classes.Cleric) {
		table, written := domainSpellTable[sub]
		s.Require().True(written, "%s's table is pinned here", sub)
		for level := 1; level <= 20; level++ {
			var want []spells.Spell
			for i, pair := range table {
				if 2*i+1 <= level {
					want = append(want, pair[0], pair[1])
				}
			}
			s.Equal(want, choices.GrantedSpells(sub, level), "%s at cleric %d", sub, level)
		}
	}
	for sub := range domainSpellTable {
		s.True(slices.Contains(classes.Subclasses(classes.Cleric), sub), "%s is a cleric subclass", sub)
	}
}
