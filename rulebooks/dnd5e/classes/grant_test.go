package classes

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

type GrantTestSuite struct {
	suite.Suite
}

func TestGrantSuite(t *testing.T) {
	suite.Run(t, new(GrantTestSuite))
}

func (s *GrantTestSuite) TestGetGrants_Rogue_ReturnsGrants() {
	// RED: This test should fail because getRogueGrants() doesn't exist
	// and Rogue isn't in the switch statement

	grants := GetGrants(Rogue)

	s.Require().NotNil(grants, "GetGrants(Rogue) should not return nil")
	s.Equal(1, s.grantAtLevel(grants, 1).Level, "Rogue has a level 1 row")
	s.Equal(2, s.grantAtLevel(grants, 2).Level, "and a level 2 row")
}

func (s *GrantTestSuite) TestGetGrants_Rogue_Level2GrantsCunningAction() {
	gained := GetGrantsGainedAtLevel(Rogue, 2)

	s.Require().Len(gained, 1, "exactly one grant belongs to level 2")
	s.Equal(2, gained[0].Level)
	s.Equal([]FeatureRef{{Ref: refs.Features.CunningAction().String()}}, gained[0].Features,
		"level 2 adds Cunning Action and nothing else")
	s.Empty(gained[0].Pools, "Cunning Action spends no pool: the bonus slot is its only limit")
	s.Empty(gained[0].Statuses)
	s.Empty(gained[0].ArmorProficiencies, "and re-grants no proficiency it already has")
	s.Empty(gained[0].WeaponProficiencies)
	s.Empty(gained[0].Equipment)
}

func (s *GrantTestSuite) TestGetGrants_Rogue_Level1Proficiencies() {
	grants := GetGrants(Rogue)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Armor: Light armor only
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorLight,
		"Rogue should have light armor proficiency")
	s.Len(level1.ArmorProficiencies, 1,
		"Rogue should only have light armor proficiency")

	// Weapons: Simple + specific martial weapons
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponSimple,
		"Rogue should have simple weapon proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponHandCrossbow,
		"Rogue should have hand crossbow proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponLongsword,
		"Rogue should have longsword proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponRapier,
		"Rogue should have rapier proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponShortsword,
		"Rogue should have shortsword proficiency")

	// Tools: Thieves' tools
	s.Contains(level1.ToolProficiencies, proficiencies.ToolThieves,
		"Rogue should have thieves' tools proficiency")
}

func (s *GrantTestSuite) TestGetGrants_Rogue_Level1SneakAttack() {
	grants := GetGrants(Rogue)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Sneak Attack status
	s.Require().Len(level1.Statuses, 1, "Rogue should have 1 status at level 1")

	sneakAttack := level1.Statuses[0]
	s.Equal(refs.Statuses.SneakAttack().ID, sneakAttack.ID,
		"Rogue should have the sneak attack status")
}

func (s *GrantTestSuite) TestGetGrants_Rogue_Level1ThievesCant() {
	grants := GetGrants(Rogue)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Thieves' Cant language
	s.Require().Len(level1.Languages, 1, "Rogue should have 1 language at level 1")
	s.Equal(languages.ThievesCant, level1.Languages[0],
		"Rogue should have Thieves' Cant language")
}

func (s *GrantTestSuite) TestGetGrants_Druid_Level1Druidic() {
	grants := GetGrants(Druid)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Druidic - secret druid language
	s.Require().Len(level1.Languages, 1, "Druid should have 1 language at level 1")
	s.Equal(languages.Druidic, level1.Languages[0],
		"Druid should have the Druidic language")
}

func (s *GrantTestSuite) TestGetGrants_Rogue_Level1Equipment() {
	grants := GetGrants(Rogue)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)
	s.Require().Len(level1.Equipment, 3, "Rogue should have 3 fixed starting equipment grants")

	s.Contains(level1.Equipment, EquipmentItem{ID: armor.Leather, Quantity: 1},
		"Rogue should have leather armor")
	s.Contains(level1.Equipment, EquipmentItem{ID: weapons.Dagger, Quantity: 2},
		"Rogue should have two daggers")
	s.Contains(level1.Equipment, EquipmentItem{ID: tools.ThievesTools, Quantity: 1},
		"Rogue should have thieves' tools")
}

func (s *GrantTestSuite) TestGetGrants_Rogue_SneakAttackGrantCarriesNoLevel() {
	grants := GetGrants(Rogue)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)
	s.Require().Len(level1.Statuses, 1)

	given := level1.Statuses[0]
	s.Equal("sneak_attack", given.ID)
	s.Empty(given.With, "Sneak Attack's grant carries no level: the dice are read from the rogue's level at each attack")
}

// =============================================================================
// Fighter Tests
// =============================================================================

// grantAtLevel returns the class's grant for exactly this level, failing the
// test when there is none.
//
// Grants are looked up by the level they belong to rather than by position, so
// that adding a grant at a later level cannot silently re-point a test at a
// different row — which is what indexing plus a length assertion does.
func (s *GrantTestSuite) grantAtLevel(grants []Grant, level int) Grant {
	s.T().Helper()

	for _, grant := range grants {
		if grant.Level == level {
			return grant
		}
	}

	s.Require().Fail("no grant at level", "expected a grant at level %d", level)
	return Grant{}
}

func (s *GrantTestSuite) TestGetGrants_Fighter_ReturnsGrants() {
	grants := GetGrants(Fighter)

	s.Require().NotNil(grants, "GetGrants(Fighter) should not return nil")

	levels := make([]int, 0, len(grants))
	for _, grant := range grants {
		levels = append(levels, grant.Level)
	}
	s.Equal([]int{1, 2}, levels,
		"Fighter grants at level 1 (Second Wind) and level 2 (Action Surge), in order")
}

func (s *GrantTestSuite) TestGetGrants_Fighter_Level1Proficiencies() {
	grants := GetGrants(Fighter)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Armor: All armor and shields (PHB p.71)
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorLight,
		"Fighter should have light armor proficiency")
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorMedium,
		"Fighter should have medium armor proficiency")
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorHeavy,
		"Fighter should have heavy armor proficiency")
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorShields,
		"Fighter should have shield proficiency")
	s.Len(level1.ArmorProficiencies, 4,
		"Fighter should have exactly 4 armor proficiencies")

	// Weapons: Simple and martial weapons (PHB p.71)
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponSimple,
		"Fighter should have simple weapon proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponMartial,
		"Fighter should have martial weapon proficiency")
	s.Len(level1.WeaponProficiencies, 2,
		"Fighter should have exactly 2 weapon proficiencies")

	// No tool proficiencies for Fighter
	s.Empty(level1.ToolProficiencies,
		"Fighter should have no tool proficiencies")
}

func (s *GrantTestSuite) TestGetGrants_Fighter_Level1SecondWind() {
	grants := GetGrants(Fighter)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Second Wind feature (PHB p.72)
	s.Require().Len(level1.Features, 1, "Fighter should have 1 feature at level 1")

	secondWind := level1.Features[0]
	s.Equal(refs.Features.SecondWind().String(), secondWind.Ref,
		"Fighter should have Second Wind feature")
	s.Empty(secondWind.Config, "Second Wind's uses are its row's pool, not feature config")
}

func (s *GrantTestSuite) TestGetGrants_Fighter_NoStatusesAtLevel1() {
	grants := GetGrants(Fighter)
	s.Require().NotNil(grants)

	level1 := s.grantAtLevel(grants, 1)

	// Fighter is granted no status at level 1 (Fighting Style is a choice, not a grant)
	s.Empty(level1.Statuses,
		"Fighter should have no statuses at level 1 (Fighting Style is a choice)")
}

// =============================================================================
// Barbarian Tests
// =============================================================================

func (s *GrantTestSuite) TestGetGrants_Barbarian_ReturnsGrants() {
	grants := GetGrants(Barbarian)

	s.Require().NotNil(grants, "GetGrants(Barbarian) should not return nil")

	levels := make([]int, 0, len(grants))
	for _, grant := range grants {
		levels = append(levels, grant.Level)
	}
	s.Equal([]int{1, 2, 3, 6, 12, 17, 20}, levels,
		"Barbarian grants at level 1 (Rage) and level 2 (Reckless Attack), then the rows that say rage again, in order")
}

func (s *GrantTestSuite) TestGetGrants_Barbarian_Level1Proficiencies() {
	grants := GetGrants(Barbarian)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Armor: Light, medium, and shields - NO heavy armor (PHB p.47)
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorLight,
		"Barbarian should have light armor proficiency")
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorMedium,
		"Barbarian should have medium armor proficiency")
	s.Contains(level1.ArmorProficiencies, proficiencies.ArmorShields,
		"Barbarian should have shield proficiency")
	s.NotContains(level1.ArmorProficiencies, proficiencies.ArmorHeavy,
		"Barbarian should NOT have heavy armor proficiency")
	s.Len(level1.ArmorProficiencies, 3,
		"Barbarian should have exactly 3 armor proficiencies")

	// Weapons: Simple and martial weapons (PHB p.47)
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponSimple,
		"Barbarian should have simple weapon proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponMartial,
		"Barbarian should have martial weapon proficiency")
	s.Len(level1.WeaponProficiencies, 2,
		"Barbarian should have exactly 2 weapon proficiencies")

	// No tool proficiencies for Barbarian
	s.Empty(level1.ToolProficiencies,
		"Barbarian should have no tool proficiencies")
}

func (s *GrantTestSuite) TestGetGrants_Barbarian_Level1Rage() {
	grants := GetGrants(Barbarian)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Rage feature (PHB p.48)
	s.Require().Len(level1.Features, 1, "Barbarian should have 1 feature at level 1")

	rage := level1.Features[0]
	s.Equal(refs.Features.Rage().String(), rage.Ref,
		"Barbarian should have Rage feature")
	s.Empty(rage.Config, "Rage's grant carries no level-derived number: charges live on the character, the bonus is read at each attack")
}

func (s *GrantTestSuite) TestGetGrants_Barbarian_Level1UnarmoredDefense() {
	grants := GetGrants(Barbarian)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Unarmored Defense status (PHB p.48)
	s.Require().Len(level1.Statuses, 1, "Barbarian should have 1 status at level 1")

	unarmoredDefense := level1.Statuses[0]
	s.Equal(refs.Statuses.UnarmoredDefense().ID, unarmoredDefense.ID,
		"Barbarian should have the Unarmored Defense status")
	s.Equal("con_mod", unarmoredDefense.With["mod"],
		"Unarmored Defense should be given for the barbarian variant (CON-based)")
}

func (s *GrantTestSuite) TestGetGrants_Barbarian_Level1Equipment() {
	grants := GetGrants(Barbarian)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)
	s.Require().Len(level1.Equipment, 1, "Barbarian should have one fixed starting equipment grant")
	s.Contains(level1.Equipment, EquipmentItem{ID: weapons.Javelin, Quantity: 4},
		"Barbarian should have four javelins")
}

// =============================================================================
// Monk Tests
// =============================================================================

func (s *GrantTestSuite) TestGetGrants_Monk_ReturnsGrants() {
	grants := GetGrants(Monk)

	s.Require().NotNil(grants, "GetGrants(Monk) should not return nil")
	s.Equal(1, s.grantAtLevel(grants, 1).Level, "Monk has a level 1 row")
	s.Equal(2, s.grantAtLevel(grants, 2).Level, "and a level 2 row, which brings ki")
}

// Monk 3 (2014) gives Deflect Missiles from the class's own row, whatever
// the tradition. It is words only until toolkit#1992; its card says so.
func (s *GrantTestSuite) TestGetGrants_Monk_Level3DeflectMissiles() {
	row := s.grantAtLevel(GetGrants(Monk), 3)

	s.Equal([]FeatureRef{{Ref: refs.Features.DeflectMissiles().String()}}, row.Features)
	s.Empty(row.Statuses)
	s.Empty(row.Pools)
}

func (s *GrantTestSuite) TestGetGrants_Monk_Level1Proficiencies() {
	grants := GetGrants(Monk)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Armor: NO armor proficiencies (PHB p.77) - Monks don't wear armor
	s.Empty(level1.ArmorProficiencies,
		"Monk should have NO armor proficiencies")

	// Weapons: Simple weapons and shortswords (PHB p.77)
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponSimple,
		"Monk should have simple weapon proficiency")
	s.Contains(level1.WeaponProficiencies, proficiencies.WeaponShortsword,
		"Monk should have shortsword proficiency")
	s.Len(level1.WeaponProficiencies, 2,
		"Monk should have exactly 2 weapon proficiencies")

	// Tool proficiency is a CHOICE (artisan's tool or musical instrument)
	// So it shouldn't be in grants
	s.Empty(level1.ToolProficiencies,
		"Monk tool proficiency is a choice, not a grant")
}

func (s *GrantTestSuite) TestGetGrants_Monk_Level1UnarmoredDefense() {
	grants := GetGrants(Monk)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Unarmored Defense status - monk variant uses WIS (PHB p.78)
	var unarmoredDefense *StatusRef
	for i := range level1.Statuses {
		if level1.Statuses[i].ID == refs.Statuses.UnarmoredDefense().ID {
			unarmoredDefense = &level1.Statuses[i]
			break
		}
	}
	s.Require().NotNil(unarmoredDefense,
		"Monk should have the Unarmored Defense status")
	s.Equal("wis_mod", unarmoredDefense.With["mod"],
		"Unarmored Defense should be given for the monk variant (WIS-based)")
}

func (s *GrantTestSuite) TestGetGrants_Monk_Level1MartialArts() {
	grants := GetGrants(Monk)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Martial Arts status (PHB p.78)
	var martialArts *StatusRef
	for i := range level1.Statuses {
		if level1.Statuses[i].ID == refs.Statuses.MartialArts().ID {
			martialArts = &level1.Statuses[i]
			break
		}
	}
	s.Require().NotNil(martialArts,
		"Monk should have the Martial Arts status")
	s.Empty(martialArts.With,
		"Martial Arts' grant carries no monk level: the die is read from the sheet at each swing")
}

func (s *GrantTestSuite) TestGetGrants_Monk_NoFeaturesAtLevel1() {
	grants := GetGrants(Monk)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)

	// Ki, Flurry of Blows, Patient Defense and Step of the Wind come at
	// level 2, not level 1
	s.Empty(level1.Features,
		"Monk should have no features at level 1 (Ki comes at level 2)")
}

func (s *GrantTestSuite) TestGetGrants_Monk_Level1Equipment() {
	grants := GetGrants(Monk)
	s.Require().NotNil(grants)
	level1 := s.grantAtLevel(grants, 1)
	s.Require().Len(level1.Equipment, 1, "Monk should have one fixed starting equipment grant")
	s.Contains(level1.Equipment, EquipmentItem{ID: weapons.Dart, Quantity: 10},
		"Monk should have ten darts")
}

// =============================================================================
// Grants gained AT a level, versus grants held AT OR BEFORE one
// =============================================================================

func (s *GrantTestSuite) TestGetGrantsGainedAtLevel_FighterTwoIsActionSurgeAlone() {
	gained := GetGrantsGainedAtLevel(Fighter, 2)

	s.Require().Len(gained, 1, "exactly one grant belongs to level 2")
	s.Equal(2, gained[0].Level)
	s.Require().Len(gained[0].Features, 1)
	s.Equal(refs.Features.ActionSurge().String(), gained[0].Features[0].Ref,
		"level 2 adds Action Surge and nothing else")
	s.Empty(gained[0].ArmorProficiencies, "and re-grants no proficiency it already has")
	s.Empty(gained[0].WeaponProficiencies)
	s.Empty(gained[0].Statuses)
	s.Empty(gained[0].Equipment)
}

func (s *GrantTestSuite) TestGetGrantsGainedAtLevel_MonkTwoIsKiItsThreeFeaturesAndUnarmoredMovement() {
	gained := GetGrantsGainedAtLevel(Monk, 2)

	s.Require().Len(gained, 1, "exactly one grant belongs to level 2")
	s.Equal(2, gained[0].Level)
	refsGained := make([]string, 0, len(gained[0].Features))
	for _, feature := range gained[0].Features {
		refsGained = append(refsGained, feature.Ref)
		s.Empty(feature.Config, "%s takes no config", feature.Ref)
	}
	s.ElementsMatch([]string{
		refs.Features.FlurryOfBlows().String(),
		refs.Features.PatientDefense().String(),
		refs.Features.StepOfTheWind().String(),
	}, refsGained, "level 2 adds the three ki features and no other")
	s.Require().Len(gained[0].Pools, 1, "and the ki pool they spend")
	s.Equal("ki", string(gained[0].Pools[0].Key))
	s.Equal([]StatusRef{{ID: refs.Statuses.UnarmoredMovement().ID}}, gained[0].Statuses,
		"and Unarmored Movement, read from the monk level when speed is asked")
	s.Empty(gained[0].ArmorProficiencies, "and re-grants no proficiency it already has")
	s.Empty(gained[0].WeaponProficiencies)
	s.Empty(gained[0].Equipment)
}

func (s *GrantTestSuite) TestGetGrantsGainedAtLevel_BarbarianTwoIsRecklessAttackAndDangerSense() {
	gained := GetGrantsGainedAtLevel(Barbarian, 2)

	s.Require().Len(gained, 1, "exactly one grant belongs to level 2")
	s.Equal(2, gained[0].Level)
	s.Require().Len(gained[0].Features, 1)
	s.Equal(refs.Features.RecklessAttack().String(), gained[0].Features[0].Ref,
		"level 2 adds the Reckless Attack feature")
	s.Empty(gained[0].Features[0].Config, "Reckless Attack takes no config")
	s.Equal([]StatusRef{{ID: refs.Statuses.DangerSense().ID}}, gained[0].Statuses,
		"and the Danger Sense status; the feature gives the reckless_attack status when used, the row never does")
	s.Empty(gained[0].Pools)
	s.Empty(gained[0].ArmorProficiencies, "and re-grants no proficiency it already has")
	s.Empty(gained[0].WeaponProficiencies)
	s.Empty(gained[0].Equipment)
}

func (s *GrantTestSuite) TestGetGrantsForLevel_FighterTwoIsStillCumulative() {
	held := GetGrantsForLevel(Fighter, 2)

	levels := make([]int, 0, len(held))
	features := make([]string, 0)
	for _, grant := range held {
		levels = append(levels, grant.Level)
		for _, feature := range grant.Features {
			features = append(features, feature.Ref)
		}
	}

	s.Equal([]int{1, 2}, levels,
		"a level-2 fighter HAS both grants; the cumulative question is unchanged")
	s.Equal([]string{
		refs.Features.SecondWind().String(),
		refs.Features.ActionSurge().String(),
	}, features)
}

func (s *GrantTestSuite) TestGetGrantsGainedAtLevel_ALevelThatGrantsNothingIsEmptyNotNil() {
	gained := GetGrantsGainedAtLevel(Fighter, 3)

	s.NotNil(gained, "the fighter has grants, so the question is answerable")
	s.Empty(gained, "level 3 adds no grant row today")
}

func (s *GrantTestSuite) TestGetGrantsGainedAtLevel_AClassWithNoGrantsIsNil() {
	// Every class this rulebook defines has rows (rpg-project#1990), so the
	// class with none is an id that is not one of them.
	s.Nil(GetGrantsGainedAtLevel(Class("artificer"), 1),
		"a class with no grants at all is not the same as one granting nothing")
}

func (s *GrantTestSuite) TestGetGrantsGainedAtLevel_LevelOneIsUnchangedForEveryClass() {
	for _, classID := range allClasses {
		gained := GetGrantsGainedAtLevel(classID, 1)
		held := GetGrantsForLevel(classID, 1)

		s.Equal(held, gained,
			"at level 1 the two questions have the same answer for %s", classID)
	}
}
