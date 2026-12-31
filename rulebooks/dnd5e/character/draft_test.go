package character_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/ammunition"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/fightingstyles"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/items"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/packs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// DraftTestSuite tests draft functionality including inventory compilation
type DraftTestSuite struct {
	suite.Suite
	ctx       context.Context
	bus       events.EventBus
	baseDraft *character.Draft // Base draft with minimal setup

	// Test data that gets reset in SetupSubTest
	testData struct {
		fighterDraft *character.Draft
		wizardDraft  *character.Draft
		rogueDraft   *character.Draft

		// Common equipment choices for testing
		fighterWeaponChoice   choices.ChoiceData
		fighterPackChoice     choices.ChoiceData
		fighterShieldChoice   choices.ChoiceData
		wizardComponentChoice choices.ChoiceData
	}
}

// SetupTest runs before each test function
func (s *DraftTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// SetupSubTest resets test data before each subtest
func (s *DraftTestSuite) SetupSubTest() {
	// Create fresh event bus for each subtest to avoid condition conflicts
	s.bus = events.NewEventBus()

	// Create fresh base draft
	s.baseDraft = s.createBaseDraft()

	// Create class-specific drafts
	s.testData.fighterDraft = s.createFighterDraft()
	s.testData.wizardDraft = s.createWizardDraft()
	s.testData.rogueDraft = s.createRogueDraft()

	// Setup common equipment choices
	s.testData.fighterWeaponChoice = choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "martial-weapon",
		EquipmentSelection: []shared.SelectionID{weapons.Longsword},
	}

	s.testData.fighterPackChoice = choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "equipment-pack",
		EquipmentSelection: []shared.SelectionID{packs.ExplorerPack},
	}

	s.testData.fighterShieldChoice = choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "shield",
		EquipmentSelection: []shared.SelectionID{"shield"},
	}

	s.testData.wizardComponentChoice = choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "arcane-focus",
		EquipmentSelection: []shared.SelectionID{"component-pouch"},
	}
}

// Helper: Create a minimal valid draft
func (s *DraftTestSuite) createBaseDraft() *character.Draft {
	draft := character.LoadDraftFromData(&character.DraftData{
		ID:       "draft-001",
		PlayerID: "player-001",
	})

	// Set name so it has something
	err := draft.SetName(&character.SetNameInput{Name: "Test Character"})
	s.Require().NoError(err)

	// Set base ability scores (required for ToCharacter)
	err = draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 10,
			abilities.DEX: 10,
			abilities.CON: 10,
			abilities.INT: 10,
			abilities.WIS: 10,
			abilities.CHA: 10,
		},
	})
	s.Require().NoError(err)

	return draft
}

// Helper: Create a fighter draft with class set
func (s *DraftTestSuite) createFighterDraft() *character.Draft {
	draft := s.createBaseDraft()

	// Set race - Human requires language choice
	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	// Set background (required for ToCharacter)
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices: character.BackgroundChoices{
			Tools: []shared.SelectionID{"dice-set"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
			},
		},
	})
	s.Require().NoError(err)

	// Set class with required skill choices, equipment, and fighting style
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err)

	return draft
}

// Helper: Create a wizard draft
func (s *DraftTestSuite) createWizardDraft() *character.Draft {
	draft := s.createBaseDraft()

	// Set race
	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Elf,
	})
	s.Require().NoError(err)

	// Set background (required for ToCharacter)
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Sage,
		Choices:      character.BackgroundChoices{},
	})
	s.Require().NoError(err)

	// Set class with required skill choices
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Wizard,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Arcana, skills.Investigation}, // Wizard needs 2 skills
		},
	})
	s.Require().NoError(err)

	return draft
}

// Helper: Create a rogue draft
func (s *DraftTestSuite) createRogueDraft() *character.Draft {
	draft := s.createBaseDraft()

	// Set race
	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Halfling,
	})
	s.Require().NoError(err)

	// Set background (required for ToCharacter)
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Criminal,
		Choices:      character.BackgroundChoices{Tools: []shared.SelectionID{"dice-set"}},
	})
	s.Require().NoError(err)

	// Set class with required skill choices
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Rogue,
		Choices: character.ClassChoices{
			// Rogue needs 4 skills
			Skills: []skills.Skill{
				skills.Stealth,
				skills.Perception,
				skills.Investigation,
				skills.Acrobatics,
			},
		},
	})
	s.Require().NoError(err)

	return draft
}

func (s *DraftTestSuite) createBarbarianDraft() *character.Draft {
	draft := s.createBaseDraft()

	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices: character.BackgroundChoices{
			Tools: []shared.SelectionID{"dice-set"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
			},
		},
	})
	s.Require().NoError(err)

	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Barbarian,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
				{ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondaryHandaxes},
				{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
			},
		},
	})
	s.Require().NoError(err)

	return draft
}

func (s *DraftTestSuite) createMonkDraft() *character.Draft {
	draft := s.createBaseDraft()

	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Hermit,
		Choices:      character.BackgroundChoices{},
	})
	s.Require().NoError(err)

	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Monk,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
			Tools: []shared.SelectionID{shared.SelectionID(proficiencies.ToolBrewer)},
		},
	})
	s.Require().NoError(err)

	return draft
}

// Helper: Assert inventory contains an item
func (s *DraftTestSuite) assertInventoryContains(
	inventory []character.InventoryItemData,
	equipmentID string,
	expectedQuantity int,
	message string,
) {
	found := false
	actualQuantity := 0

	for _, item := range inventory {
		if item.ID == equipmentID {
			found = true
			actualQuantity += item.Quantity
		}
	}

	s.True(found, "Expected to find %s in inventory: %s", equipmentID, message)
	if expectedQuantity > 0 {
		s.Equal(expectedQuantity, actualQuantity, "Expected quantity %d for %s: %s", expectedQuantity, equipmentID, message)
	}
}

func (s *DraftTestSuite) assertInventoryStack(
	inventory []character.InventoryItemData,
	equipmentID string,
	expectedQuantity int,
	message string,
) {
	matching := make([]character.InventoryItemData, 0)
	for _, item := range inventory {
		if item.ID == equipmentID {
			matching = append(matching, item)
		}
	}

	s.Require().Len(matching, 1, "Expected one stack of %s: %s", equipmentID, message)
	s.Equal(expectedQuantity, matching[0].Quantity,
		"Expected quantity %d for %s: %s", expectedQuantity, equipmentID, message)
}

// Test: Minimal draft should have minimal inventory
func (s *DraftTestSuite) TestCompileInventory_MinimalDraft() {
	// Create minimal draft with all required fields but no equipment choices
	draft := s.createBaseDraft()

	// Set race (no equipment grants) - Human requires language choice
	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	// Set background. Hermit — every background grants some fixed
	// equipment now (rpg-toolkit#1554), so "no equipment grants" is no
	// longer possible; this test only cares about equipment from class
	// choices, and Hermit needs no background choice of its own.
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Hermit,
		Choices:      character.BackgroundChoices{},
	})
	s.Require().NoError(err)

	// Set class that has no starting equipment (if any exists)
	// For now use Monk which might have minimal equipment
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Monk,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
			Tools: []shared.SelectionID{"brewer-supplies"},
		},
	})
	s.Require().NoError(err)

	// Convert to character (which calls compileInventory)
	char, err := draft.ToCharacter(s.ctx, "char-001", s.bus)
	s.Require().NoError(err)

	// Check inventory - should have equipment from choices (shortsword + dungeoneer pack)
	inventory := mustToData(s.T(), char).Inventory
	s.NotEmpty(inventory, "Monk should have inventory from equipment choices")
	// Verify specific equipment from choices
	s.assertInventoryContains(inventory, "shortsword", 1, "Should have shortsword from choice")
	// Packs decompose into their own Contents (rpg-toolkit#1544) rather than
	// landing as one opaque pack item — check for a component instead.
	s.assertInventoryContains(inventory, string(items.Backpack), 1, "Should have dungeoneer pack's backpack from choice")
}

// Test: Class grants only
func (s *DraftTestSuite) TestCompileInventory_ClassGrants() {
	s.Run("Fighter starting equipment", func() {
		// Fighter gets specific starting equipment from grants
		char, err := s.testData.fighterDraft.ToCharacter(s.ctx, "char-fighter", s.bus)
		s.Require().NoError(err)
		inventory := mustToData(s.T(), char).Inventory

		// Fighter should have starting equipment (varies by class data)
		// For now, just verify inventory is not empty if class has grants
		grants := classes.GetGrantsForLevel(classes.Fighter, 1)
		hasEquipment := false
		for _, grant := range grants {
			if len(grant.Equipment) > 0 {
				hasEquipment = true
				break
			}
		}
		if hasEquipment {
			s.NotEmpty(inventory, "Fighter should have starting equipment from grants")
		}
	})

	s.Run("Monk starting equipment", func() {
		// Monk specifically gets 10 darts (when migrated to Grant system)
		draft := s.createBaseDraft()
		err := draft.SetRace(&character.SetRaceInput{
			RaceID: races.Human,
			Choices: character.RaceChoices{
				Languages: []languages.Language{languages.Elvish},
			},
		})
		s.Require().NoError(err)
		err = draft.SetBackground(&character.SetBackgroundInput{
			BackgroundID: backgrounds.Hermit,
			Choices:      character.BackgroundChoices{},
		})
		s.Require().NoError(err)
		err = draft.SetClass(&character.SetClassInput{
			ClassID: classes.Monk,
			Choices: character.ClassChoices{
				Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
				Equipment: []character.EquipmentChoiceSelection{
					{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
					{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
				},
				Tools: []shared.SelectionID{"brewer-supplies"},
			},
		})
		s.Require().NoError(err)

		char, err := draft.ToCharacter(s.ctx, "char-monk", s.bus)
		s.Require().NoError(err)
		inventory := mustToData(s.T(), char).Inventory

		// Check for monk starting equipment from new Grant system
		grants := classes.GetGrantsForLevel(classes.Monk, 1)
		hasEquipment := false
		for _, grant := range grants {
			if len(grant.Equipment) > 0 {
				hasEquipment = true
				break
			}
		}
		if hasEquipment {
			s.NotEmpty(inventory, "Monk should have starting equipment")
			// Monk gets 10 darts (when Monk grants are fully migrated)
			s.assertInventoryContains(inventory, "dart", 10, "Monk gets 10 darts")
		}
	})
}

// Test: Background grants
// TestCompileInventory_BackgroundGrants pins that a background's fixed
// grants — skills, tools, equipment, and starting gold — all actually
// reach the compiled character (rpg-toolkit#1554), not just equipment as
// the name might suggest. Soldier grants each of the four kinds, so one
// background covers the whole shape.
func (s *DraftTestSuite) TestCompileInventory_BackgroundGrants() {
	draft := s.createFighterDraft()

	err := draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices: character.BackgroundChoices{
			Tools: []shared.SelectionID{"dice-set"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
			},
		},
	})
	s.Require().NoError(err)

	char, err := draft.ToCharacter(s.ctx, "char-fighter", s.bus)
	s.Require().NoError(err)
	data := mustToData(s.T(), char)

	s.Equal(shared.Proficient, data.Skills[skills.Athletics], "Soldier grants Athletics")
	s.Equal(shared.Proficient, data.Skills[skills.Intimidation], "Soldier grants Intimidation")
	s.Contains(data.ToolProficiencies, proficiencies.ToolVehicleLand, "Soldier grants land vehicle proficiency")
	s.assertInventoryStack(data.Inventory, string(items.ClothesCommon), 1, "Soldier grants common clothes")
	s.Equal(currency.FromGold(10), data.Wallet, "Soldier grants 10 gp starting gold")
}

func (s *DraftTestSuite) TestCompileInventory_FixedClassGrants() {
	s.Run("Barbarian fixed grants", func() {
		draft := s.createBarbarianDraft()

		char, err := draft.ToCharacter(s.ctx, "barbarian-fixed", s.bus)
		s.Require().NoError(err)

		inventory := mustToData(s.T(), char).Inventory
		s.assertInventoryStack(inventory, weapons.Javelin, 4, "Barbarian should start with four javelins")
	})

	s.Run("Monk fixed grants", func() {
		draft := s.createMonkDraft()

		char, err := draft.ToCharacter(s.ctx, "monk-fixed", s.bus)
		s.Require().NoError(err)

		inventory := mustToData(s.T(), char).Inventory
		s.assertInventoryStack(inventory, weapons.Dart, 10, "Monk should start with ten darts")
	})

	s.Run("Rogue fixed grants", func() {
		draft := s.createRogueDraft()

		err := draft.SetClass(&character.SetClassInput{
			ClassID: classes.Rogue,
			Choices: character.ClassChoices{
				Skills:    []skills.Skill{skills.Stealth, skills.Perception, skills.Investigation, skills.Acrobatics},
				Expertise: []skills.Skill{skills.Stealth, skills.Perception},
				Equipment: []character.EquipmentChoiceSelection{
					{ChoiceID: choices.RogueWeaponsPrimary, OptionID: choices.RogueWeaponRapier},
					{ChoiceID: choices.RogueWeaponsSecondary, OptionID: choices.RogueSecondaryShortbow},
					{ChoiceID: choices.RoguePack, OptionID: choices.RoguePackBurglar},
				},
			},
		})
		s.Require().NoError(err)

		char, err := draft.ToCharacter(s.ctx, "rogue-fixed", s.bus)
		s.Require().NoError(err)

		inventory := mustToData(s.T(), char).Inventory
		s.assertInventoryStack(inventory, armor.Leather, 1, "Rogue should start with leather armor")
		s.assertInventoryStack(inventory, weapons.Dagger, 2, "Rogue should start with two daggers")
		s.assertInventoryStack(inventory, tools.ThievesTools, 1, "Rogue should start with thieves' tools")
	})
}

func (s *DraftTestSuite) TestCompileInventory_RepeatedCategorySelectionsCompileToStack() {
	draft := s.createFighterDraft()

	err := draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID: choices.FighterWeaponsPrimary,
					OptionID: choices.FighterWeaponTwoMartial,
					CategorySelections: []shared.EquipmentID{
						weapons.Longsword,
						weapons.Longsword,
					},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err)
	char, err := draft.ToCharacter(s.ctx, "fighter-two-longswords", s.bus)
	s.Require().NoError(err)
	s.assertInventoryStack(mustToData(s.T(), char).Inventory, weapons.Longsword, 2,
		"two identical legal picks become one quantity-two stack")
}

func (s *DraftTestSuite) TestCompileInventory_DuplicateRetainsFirstOccurrenceOrder() {
	draft := s.createBarbarianDraft()

	err := draft.SetClass(&character.SetClassInput{
		ClassID: classes.Barbarian,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
				{
					ChoiceID:           choices.BarbarianWeaponsSecondary,
					OptionID:           choices.BarbarianSecondarySimple,
					CategorySelections: []shared.EquipmentID{weapons.Javelin},
				},
				{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
			},
		},
	})
	s.Require().NoError(err)

	char, err := draft.ToCharacter(s.ctx, "barbarian-javelin-order", s.bus)
	s.Require().NoError(err)
	inventory := mustToData(s.T(), char).Inventory

	inventoryIDs := make([]string, len(inventory))
	for i, item := range inventory {
		inventoryIDs[i] = item.ID
	}
	// The grant's javelins precede the greataxe, then a later selected javelin
	// folds back into that first row. This exact sequence kills sorting and
	// keep-last folding regressions that would relocate the stack.
	//
	// The pack decomposes into its own Contents (rpg-toolkit#1544) in their
	// authored order, rather than landing as one opaque "explorer-pack" row.
	//
	// Soldier's fixed background equipment (common clothes) lands between
	// the class's fixed grants and the player's own equipment choices,
	// matching compileInventory's grant-then-choices order. Soldier's own
	// equipment choice (bone dice, chosen for this draft's background
	// setup) is itself a choice, so it lands with the other choices.
	s.Require().Equal([]string{
		weapons.Javelin,
		string(items.ClothesCommon),
		string(tools.DiceSet),
		weapons.Greataxe,
		string(items.Backpack),
		string(items.Bedroll),
		string(items.Mess),
		string(items.Tinderbox),
		string(items.Torch),
		string(items.Rations),
		string(items.Waterskin),
		string(items.HempenRope),
	}, inventoryIDs)
	s.Equal(5, inventory[0].Quantity)
}

func (s *DraftTestSuite) TestCompileInventory_PreservesBundleQuantities() {
	draft := s.createFighterDraft()

	err := draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedHandaxes},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err)

	char, err := draft.ToCharacter(s.ctx, "fighter-handaxes", s.bus)
	s.Require().NoError(err)

	inventory := mustToData(s.T(), char).Inventory
	s.assertInventoryStack(inventory, weapons.Handaxe, 2, "Fighter's two handaxes should stay a quantity-2 stack")
}

func (s *DraftTestSuite) TestFinalizeAndEquipDuplicateWeapons() {
	s.Run("Rogue starting daggers occupy both hands", func() {
		draft := s.createRogueDraft()

		err := draft.SetClass(&character.SetClassInput{
			ClassID: classes.Rogue,
			Choices: character.ClassChoices{
				Skills:    []skills.Skill{skills.Stealth, skills.Perception, skills.Investigation, skills.Acrobatics},
				Expertise: []skills.Skill{skills.Stealth, skills.Perception},
				Equipment: []character.EquipmentChoiceSelection{
					{ChoiceID: choices.RogueWeaponsPrimary, OptionID: choices.RogueWeaponRapier},
					{ChoiceID: choices.RogueWeaponsSecondary, OptionID: choices.RogueSecondaryShortbow},
					{ChoiceID: choices.RoguePack, OptionID: choices.RoguePackBurglar},
				},
			},
		})
		s.Require().NoError(err)

		char, err := draft.ToCharacter(s.ctx, "rogue-dual-dagger", s.bus)
		s.Require().NoError(err)

		inventory := mustToData(s.T(), char).Inventory
		s.assertInventoryStack(inventory, weapons.Dagger, 2, "Rogue should keep both granted daggers")

		s.Require().NoError(char.EquipItem(character.SlotMainHand, weapons.Dagger))
		s.Require().NoError(char.EquipItem(character.SlotOffHand, weapons.Dagger))

		s.Require().NotNil(char.GetEquippedSlot(character.SlotMainHand))
		s.Require().NotNil(char.GetEquippedSlot(character.SlotOffHand))
		s.Equal(weapons.Dagger, char.GetEquippedSlot(character.SlotMainHand).AsWeapon().ID)
		s.Equal(weapons.Dagger, char.GetEquippedSlot(character.SlotOffHand).AsWeapon().ID)
	})

	s.Run("Duplicate weapon choice fills both valid slots", func() {
		draft := s.createFighterDraft()

		err := draft.SetClass(&character.SetClassInput{
			ClassID: classes.Fighter,
			Choices: character.ClassChoices{
				Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
				Equipment: []character.EquipmentChoiceSelection{
					{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
					{
						ChoiceID:           choices.FighterWeaponsPrimary,
						OptionID:           choices.FighterWeaponMartialShield,
						CategorySelections: []shared.EquipmentID{weapons.Longsword},
					},
					{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedHandaxes},
					{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
				},
				FightingStyle: fightingstyles.Defense,
			},
		})
		s.Require().NoError(err)

		char, err := draft.ToCharacter(s.ctx, "fighter-dual-handaxe", s.bus)
		s.Require().NoError(err)

		inventory := mustToData(s.T(), char).Inventory
		s.assertInventoryStack(inventory, weapons.Handaxe, 2, "Fighter should keep the full handaxe count")

		s.Require().NoError(char.EquipItem(character.SlotMainHand, weapons.Handaxe))
		s.Require().NoError(char.EquipItem(character.SlotOffHand, weapons.Handaxe))

		s.Require().NotNil(char.GetEquippedSlot(character.SlotMainHand))
		s.Require().NotNil(char.GetEquippedSlot(character.SlotOffHand))
		s.Equal(weapons.Handaxe, char.GetEquippedSlot(character.SlotMainHand).AsWeapon().ID)
		s.Equal(weapons.Handaxe, char.GetEquippedSlot(character.SlotOffHand).AsWeapon().ID)
	})
}

// Test: Equipment choices
func (s *DraftTestSuite) TestCompileInventory_EquipmentChoices() {
	s.Run("Simple weapon choice", func() {
		// Create a fresh draft for this subtest
		draft := s.createFighterDraft()

		// Re-set class with shield option
		err := draft.SetClass(&character.SetClassInput{
			ClassID: classes.Fighter,
			Choices: character.ClassChoices{
				Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
				Equipment: []character.EquipmentChoiceSelection{
					{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
					{
						ChoiceID:           choices.FighterWeaponsPrimary,
						OptionID:           choices.FighterWeaponMartialShield,
						CategorySelections: []shared.EquipmentID{weapons.Longsword},
					},
					{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
					{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
				},
				FightingStyle: fightingstyles.Defense,
			},
		})
		s.Require().NoError(err)

		char, err := draft.ToCharacter(s.ctx, "char-fighter", s.bus)
		s.Require().NoError(err)
		inventory := mustToData(s.T(), char).Inventory

		// Should have the shield from this option
		s.assertInventoryContains(inventory, "shield", 1, "Fighter chose shield option")
	})

	s.Run("Pack choice", func() {
		// Create a fresh draft for this subtest
		draft := s.createFighterDraft()

		// Re-set class with explorer's pack
		err := draft.SetClass(&character.SetClassInput{
			ClassID: classes.Fighter,
			Choices: character.ClassChoices{
				Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
				Equipment: []character.EquipmentChoiceSelection{
					{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
					{
						ChoiceID:           choices.FighterWeaponsPrimary,
						OptionID:           choices.FighterWeaponMartialShield,
						CategorySelections: []shared.EquipmentID{weapons.Longsword},
					},
					{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
					{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackExplorer},
				},
				FightingStyle: fightingstyles.Defense,
			},
		})
		s.Require().NoError(err)

		char, err := draft.ToCharacter(s.ctx, "char-fighter", s.bus)
		s.Require().NoError(err)
		inventory := mustToData(s.T(), char).Inventory

		// Packs decompose into their own Contents (rpg-toolkit#1544) rather
		// than landing as one opaque pack item — mess-kit is unique to
		// Explorer's Pack among the packs these tests otherwise use.
		s.assertInventoryContains(inventory, string(items.Mess), 1, "Fighter chose explorer's pack")
	})
}

// TestCompileInventory_KeepsFixedHandaxeStack verifies a fixed two-handaxe
// bundle remains one quantity-two inventory stack after canonical compilation,
// catching either duplicate-row expansion or a reset of the fixed quantity.
func (s *DraftTestSuite) TestCompileInventory_KeepsFixedHandaxeStack() {
	// Create a fresh draft for this test
	draft := s.createFighterDraft()

	// Fighter chooses two handaxes as secondary weapon
	err := draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedHandaxes},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err)

	char, err := draft.ToCharacter(s.ctx, "char-fighter", s.bus)
	s.Require().NoError(err)
	inventory := mustToData(s.T(), char).Inventory

	s.assertInventoryStack(inventory, weapons.Handaxe, 2, "Fighter should keep the full two-handaxe stack")
}

// Test: Ammunition items are handled correctly
func (s *DraftTestSuite) TestCompileInventory_AmmunitionHandling() {
	// Create a fresh fighter draft for this test
	draft := s.createFighterDraft()

	// Fighter chooses crossbow option which includes bolts
	err := draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err)

	char, err := draft.ToCharacter(s.ctx, "char-fighter", s.bus)
	s.Require().NoError(err)
	inventory := mustToData(s.T(), char).Inventory

	// Should have both crossbow and bolts
	s.assertInventoryContains(inventory, weapons.LightCrossbow, 1, "Should have light crossbow")
	s.assertInventoryContains(inventory, ammunition.Bolts20, 1, "Should have crossbow bolts")
}

// Test: Invalid equipment ID validation catches errors early
func (s *DraftTestSuite) TestCompileInventory_InvalidEquipmentValidation() {
	// Test 1: SetClass should reject invalid equipment choice (category-based)
	draft := s.createBaseDraft()
	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices: character.BackgroundChoices{
			Tools: []shared.SelectionID{"dice-set"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
			},
		},
	})
	s.Require().NoError(err)

	// Try to set class with invalid equipment option ID - should now return an error
	// because our new validation is stricter
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterPack, OptionID: "invalid-option-id"}, // Invalid option ID - won't be found
			},
		},
	})
	s.Require().Error(err, "SetClass should fail with invalid option ID")
	s.Assert().Contains(err.Error(), `There is no option "invalid-option-id" in this choice`)

	// Test 2: ValidateChoices should catch invalid equipment if it somehow gets stored
	// Create a valid draft first
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		},
	})
	s.Require().NoError(err)

	// Manually inject an invalid equipment choice into the draft's choices
	draftData := draft.ToData()
	draftData.Choices = append(draftData.Choices, choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "test-choice",
		EquipmentSelection: []shared.SelectionID{"invalid-equipment-id"},
	})
	draft = character.LoadDraftFromData(draftData)

	// ValidateChoices should catch the invalid equipment
	err = draft.ValidateChoices()
	s.Require().Error(err, "ValidateChoices should reject invalid equipment ID")
	s.Contains(err.Error(), "invalid equipment ID", "Error should mention invalid equipment ID")

	// Test 3: ToCharacter now calls ValidateChoices first, so it returns an error
	// instead of panicking. This is the desired behavior - validation catches errors early.
	_, err = draft.ToCharacter(s.ctx, "char-fighter", s.bus)
	s.Require().Error(err, "ToCharacter should return error on invalid equipment")
	s.Contains(err.Error(), "invalid equipment ID", "Error should mention invalid equipment ID")
}

// Test: Equipment validation catches invalid IDs early
func (s *DraftTestSuite) TestCompileInventory_BoltsValidation() {
	// Create a base draft and directly test the validation logic
	draft := s.createBaseDraft()

	// Set basic required fields
	err := draft.SetName(&character.SetNameInput{Name: "Test Fighter"})
	s.Require().NoError(err)

	err = draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
	})
	s.Require().NoError(err)

	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		},
	})
	s.Require().NoError(err)

	err = draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 13,
			abilities.INT: 12, abilities.WIS: 10, abilities.CHA: 8,
		},
		Method: "manual",
	})
	s.Require().NoError(err)

	// Test 1: Try to manually inject invalid equipment and test ValidateChoices directly
	draftData := draft.ToData()
	draftData.Choices = append(draftData.Choices, choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "test-choice",
		EquipmentSelection: []shared.SelectionID{"invalid-equipment-id"}, // Truly invalid ID
	})
	draftWithInvalidEquip := character.LoadDraftFromData(draftData)

	// Test ValidateChoices - should catch equipment before other validation errors
	err = draftWithInvalidEquip.ValidateChoices()
	s.Require().Error(err, "ValidateChoices should reject invalid-equipment-id")
	s.Contains(err.Error(), "invalid equipment ID", "Error should mention invalid equipment ID")
	s.Contains(err.Error(), "invalid-equipment-id", "Error should mention the specific invalid ID")

	// Test 2: ToCharacter now calls ValidateChoices first, so it returns an error
	// instead of panicking. This is the desired behavior - validation catches errors early.
	_, err = draftWithInvalidEquip.ToCharacter(s.ctx, "char-fighter", s.bus)
	s.Require().Error(err, "ToCharacter should return error on invalid equipment")
	s.Contains(err.Error(), "invalid equipment ID", "Error should mention invalid equipment ID")

	// Test 3: Verify valid equipment doesn't cause issues
	validDraftData := draft.ToData()
	validDraftData.Choices = append(validDraftData.Choices, choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "test-choice",
		EquipmentSelection: []shared.SelectionID{weapons.Shortsword}, // Valid equipment ID
	})
	validDraft := character.LoadDraftFromData(validDraftData)

	// This should fail validation for other reasons (missing armor choices)
	// but NOT for invalid equipment
	err = validDraft.ValidateChoices()
	s.Require().Error(err, "Should fail validation for other reasons")
	s.NotContains(err.Error(), "invalid equipment ID", "Should not fail for invalid equipment")
}

// Test: Verify that bolts-20 is actually a valid equipment ID
func (s *DraftTestSuite) TestCompileInventory_BoltsIsValidEquipment() {
	// The original issue mentioned "bolts-20" was causing panics
	// This test verifies that bolts-20 is actually valid equipment
	// and the issue was in validation, not in the equipment data

	draft := s.createBaseDraft()
	err := draft.SetName(&character.SetNameInput{Name: "Test Fighter"})
	s.Require().NoError(err)

	err = draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
	})
	s.Require().NoError(err)

	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		},
	})
	s.Require().NoError(err)

	err = draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 15, abilities.DEX: 14, abilities.CON: 13,
			abilities.INT: 12, abilities.WIS: 10, abilities.CHA: 8,
		},
		Method: "manual",
	})
	s.Require().NoError(err)

	// Test that bolts-20 is valid equipment and doesn't cause validation errors
	draftData := draft.ToData()
	draftData.Choices = append(draftData.Choices, choices.ChoiceData{
		Category:           shared.ChoiceEquipment,
		Source:             shared.SourceClass,
		ChoiceID:           "test-choice",
		EquipmentSelection: []shared.SelectionID{ammunition.Bolts20}, // Should be valid
	})
	draftWithBolts := character.LoadDraftFromData(draftData)

	// ValidateChoices should NOT reject bolts-20 (it's valid equipment)
	err = draftWithBolts.ValidateChoices()
	s.Require().Error(err, "Should fail validation for other reasons (missing armor)")
	s.NotContains(err.Error(), "invalid equipment ID", "Should not fail for equipment validation")
	s.NotContains(err.Error(), "bolts-20", "Bolts-20 should not be mentioned as invalid")

	// Test that ToCharacter should not panic on bolts-20 (it's valid equipment)
	// It might fail for other validation reasons, but not panic for invalid equipment
	s.Require().NotPanics(func() {
		_, err := draftWithBolts.ToCharacter(s.ctx, "char-fighter", s.bus)
		// Error is okay (for missing choices), but no panic
		_ = err
	}, "ToCharacter should not panic on valid bolts-20 equipment")
}

// Test: Complete character build
func (s *DraftTestSuite) TestCompileInventory_CompleteCharacter() {
	// Build complete fighter
	draft := s.createBaseDraft()

	// Set race - Human requires language choice
	err := draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	// Set background
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices: character.BackgroundChoices{
			Tools: []shared.SelectionID{"dice-set"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
			},
		},
	})
	s.Require().NoError(err)

	// Set class with complete equipment choices and fighting style
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation}, // Fighter needs 2 skills
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err)

	// Convert to character
	char, err := draft.ToCharacter(s.ctx, "char-complete", s.bus)
	s.Require().NoError(err)
	inventory := mustToData(s.T(), char).Inventory

	// Should have items from all sources
	s.NotEmpty(inventory, "Complete character should have inventory")

	// Should have chosen items. Packs decompose into their own Contents
	// (rpg-toolkit#1544) rather than landing as one opaque pack item.
	s.assertInventoryContains(inventory, "shield", 1, "Should have shield from weapon option")
	s.assertInventoryContains(inventory, string(items.Crowbar), 1, "Should have chosen dungeoneer pack's crowbar")

	// Verify we have items from multiple sources
	s.True(len(inventory) >= 2, "Should have multiple items from different sources")
}

// TestDraftSuite runs the draft test suite
func TestDraftSuite(t *testing.T) {
	suite.Run(t, new(DraftTestSuite))
}

// ClassChangeTestSuite tests that changing class, race, or background
// correctly clears old choices to fix issue #344
type ClassChangeTestSuite struct {
	suite.Suite
	ctx       context.Context
	bus       events.EventBus
	baseDraft *character.Draft
}

// SetupTest runs before each test function
func (s *ClassChangeTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
	s.baseDraft = s.createBaseDraft()
}

// Helper: Create a base draft with required fields
func (s *ClassChangeTestSuite) createBaseDraft() *character.Draft {
	draft := character.LoadDraftFromData(&character.DraftData{
		ID:       "change-test-001",
		PlayerID: "player-001",
	})

	// Set basic required fields
	err := draft.SetName(&character.SetNameInput{Name: "Test Character"})
	s.Require().NoError(err)

	// Set ability scores
	err = draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 15,
			abilities.DEX: 14,
			abilities.CON: 13,
			abilities.INT: 12,
			abilities.WIS: 10,
			abilities.CHA: 8,
		},
	})
	s.Require().NoError(err)

	// Set race - Human requires language choice
	err = draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	// Set background
	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices: character.BackgroundChoices{
			Tools: []shared.SelectionID{"dice-set"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.SoldierGamingSetItem, OptionID: choices.SoldierGamingSetDice},
			},
		},
	})
	s.Require().NoError(err)

	return draft
}

// Test #344: Class change clears old equipment choices
func (s *ClassChangeTestSuite) TestClassChange_ClearsOldEquipmentChoices() {
	// This is the exact scenario from issue #344

	// First set Fighter class with all required equipment choices
	err := s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err, "Setting Fighter class should succeed")

	// Convert to character and check inventory
	char, err := s.baseDraft.ToCharacter(s.ctx, "fighter-char", s.bus)
	s.Require().NoError(err)
	fighterInventory := mustToData(s.T(), char).Inventory

	// Fighter should have shield and the dungeoneer pack's contents (packs
	// decompose rather than land as one opaque item, rpg-toolkit#1544) —
	// crowbar is unique to Dungeoneer's Pack among the packs used below.
	fighterHasShield := false
	fighterHasDungeoneerPack := false
	for _, item := range fighterInventory {
		if item.ID == "shield" {
			fighterHasShield = true
		}
		if item.ID == string(items.Crowbar) {
			fighterHasDungeoneerPack = true
		}
	}
	s.Assert().True(fighterHasShield, "Fighter should have shield from equipment choice")
	s.Assert().True(fighterHasDungeoneerPack, "Fighter should have dungeoneer pack's crowbar")

	// Now change to Barbarian with different equipment choices
	err = s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Barbarian,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Survival},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
				{ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondaryHandaxes},
				{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
			},
		},
	})
	s.Require().NoError(err, "Changing to Barbarian should succeed")

	// Convert to character again and check inventory
	char, err = s.baseDraft.ToCharacter(s.ctx, "barbarian-char", s.bus)
	s.Require().NoError(err)
	barbarianInventory := mustToData(s.T(), char).Inventory

	// Barbarian should NOT have Fighter equipment
	for _, item := range barbarianInventory {
		s.Assert().NotEqual("shield", item.ID,
			"Barbarian should NOT have Fighter's shield after class change")
		s.Assert().NotEqual(string(items.Crowbar), item.ID,
			"Barbarian should NOT have Fighter's dungeoneer pack's crowbar after class change")
	}

	// Barbarian SHOULD have their own equipment — mess-kit is unique to
	// Explorer's Pack among the packs used above (rpg-toolkit#1544 packs
	// decompose rather than land as one opaque item).
	hasGreataxe := false
	hasHandaxes := false
	hasExplorerPack := false
	for _, item := range barbarianInventory {
		if item.ID == weapons.Greataxe {
			hasGreataxe = true
		}
		if item.ID == weapons.Handaxe {
			hasHandaxes = true
		}
		if item.ID == string(items.Mess) {
			hasExplorerPack = true
		}
	}
	s.Assert().True(hasGreataxe, "Barbarian should have greataxe from equipment choice")
	s.Assert().True(hasHandaxes, "Barbarian should have handaxes from equipment choice")
	s.Assert().True(hasExplorerPack, "Barbarian should have explorer pack")
}

// Test: Class change clears old skill choices
func (s *ClassChangeTestSuite) TestClassChange_ClearsOldSkillChoices() {
	// Set Fighter with specific skills and all required choices
	err := s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Athletics},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
			FightingStyle: fightingstyles.Defense,
		},
	})
	s.Require().NoError(err, "Setting Fighter class should succeed")

	// Check skills in character
	char, err := s.baseDraft.ToCharacter(s.ctx, "fighter-char", s.bus)
	s.Require().NoError(err)
	fighterSkills := mustToData(s.T(), char).Skills

	// Fighter should have chosen skills
	_, hasAcrobatics := fighterSkills[skills.Acrobatics]
	_, hasAthletics := fighterSkills[skills.Athletics]
	s.Assert().True(hasAcrobatics, "Fighter should have Acrobatics")
	s.Assert().True(hasAthletics, "Fighter should have Athletics")

	// Change to Barbarian with different skills
	err = s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Barbarian,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Intimidation, skills.Survival},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
				{ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondaryHandaxes},
				{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
			},
		},
	})
	s.Require().NoError(err, "Changing to Barbarian should succeed")

	// Check skills after class change
	char, err = s.baseDraft.ToCharacter(s.ctx, "barbarian-char", s.bus)
	s.Require().NoError(err)
	barbSkills := mustToData(s.T(), char).Skills

	// Barbarian should NOT have Fighter skills
	_, hasAcrobatics = barbSkills[skills.Acrobatics]
	s.Assert().False(hasAcrobatics,
		"Barbarian should NOT have Fighter's Acrobatics after class change")

	// Barbarian SHOULD have their own skills
	_, hasIntimidation := barbSkills[skills.Intimidation]
	_, hasSurvival := barbSkills[skills.Survival]
	s.Assert().True(hasIntimidation, "Barbarian should have Intimidation")
	s.Assert().True(hasSurvival, "Barbarian should have Survival")
}

// Test: Race change clears old race choices (would test languages when implemented)
func (s *ClassChangeTestSuite) TestRaceChange_ClearsOldRaceChoices() {
	// Note: Language compilation is not yet implemented in Character.ToData()
	// This test verifies that race choices are properly cleared in the draft

	// Set Human race with language choices (stored in draft)
	err := s.baseDraft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []shared.SelectionID{languages.Elvish},
		},
	})
	s.Require().NoError(err, "Setting Human race should succeed")

	// Set a class to make draft complete
	err = s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		},
	})
	s.Require().NoError(err)

	// Verify the draft has Human race
	s.Assert().Equal(races.Human, s.baseDraft.Race(), "Draft should have Human race")

	// Get the draft data to check stored choices
	draftData := s.baseDraft.ToData()

	// Count language choices from Human in draft
	humanLanguageChoices := 0
	for _, choice := range draftData.Choices {
		if choice.Source == shared.SourceRace && choice.Category == shared.ChoiceLanguages {
			humanLanguageChoices++
		}
	}
	s.Assert().Equal(1, humanLanguageChoices, "Should have one language choice from Human")

	// Change to Elf (gets Elvish automatically, can choose another)
	err = s.baseDraft.SetRace(&character.SetRaceInput{
		RaceID: races.Elf,
		Choices: character.RaceChoices{
			Languages: []shared.SelectionID{languages.Dwarvish},
		},
	})
	s.Require().NoError(err, "Changing to Elf should succeed")

	// Verify the draft has Elf race
	s.Assert().Equal(races.Elf, s.baseDraft.Race(), "Draft should have Elf race")

	// Get updated draft data
	draftData = s.baseDraft.ToData()

	// Verify old Human language choices are cleared and only Elf choices remain
	elfLanguageChoices := 0
	hasElfDwarvishChoice := false
	for _, choice := range draftData.Choices {
		if choice.Source == shared.SourceRace && choice.Category == shared.ChoiceLanguages {
			elfLanguageChoices++
			// Check if it has the Dwarvish choice (Elf's choice)
			for _, lang := range choice.LanguageSelection {
				if lang == languages.Dwarvish {
					hasElfDwarvishChoice = true
				}
			}
		}
	}

	s.Assert().Equal(1, elfLanguageChoices, "Should have exactly one language choice from Elf")
	s.Assert().True(hasElfDwarvishChoice, "Elf should have chosen Dwarvish")

	// The key test: verify no Human choices remain
	// If the fix works, there should be NO traces of the Human's Elvish choice
	// since all SourceRace choices should have been cleared when changing race
}

// Test: Background change clears old background choices
func (s *ClassChangeTestSuite) TestBackgroundChange_ClearsOldBackgroundChoices() {
	// Note: Character doesn't store background in its data structure yet,
	// but the Draft does track background and its choices.
	// This test verifies the draft properly clears background choices.

	// Set Soldier background
	err := s.baseDraft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Soldier,
		Choices:      character.BackgroundChoices{
			// Soldier might have skill or language choices
			// Adjust based on actual background data
		},
	})
	s.Require().NoError(err, "Setting Soldier background should succeed")

	// Verify background was set in draft
	s.Assert().Equal(backgrounds.Soldier, s.baseDraft.Background(), "Draft should have Soldier background")

	// Set class to complete draft
	err = s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
		},
	})
	s.Require().NoError(err)

	// Change to Criminal background
	err = s.baseDraft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Criminal,
		Choices:      character.BackgroundChoices{
			// Criminal might have different choices
		},
	})
	s.Require().NoError(err, "Changing to Criminal background should succeed")

	// Verify background changed in draft
	s.Assert().Equal(backgrounds.Criminal, s.baseDraft.Background(), "Draft should have Criminal background")

	// If we had background choices (skills/languages), we would verify they were cleared here
	// For now, we've verified the background itself changed correctly
}

// Test: Multiple class changes in sequence (Fighter → Barbarian → Rogue)
func (s *ClassChangeTestSuite) TestMultipleClassChanges_OnlyLatestChoicesRemain() {
	// First: Fighter
	err := s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Athletics, skills.Intimidation},
			Equipment: []character.EquipmentChoiceSelection{
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
			},
		},
	})
	s.Require().NoError(err, "Setting Fighter should succeed")

	// Second: Barbarian
	err = s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Barbarian,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Nature, skills.Survival},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.BarbarianWeaponsPrimary, OptionID: choices.BarbarianWeaponGreataxe},
				{ChoiceID: choices.BarbarianWeaponsSecondary, OptionID: choices.BarbarianSecondaryHandaxes},
				{ChoiceID: choices.BarbarianPack, OptionID: choices.BarbarianPackExplorer},
			},
		},
	})
	s.Require().NoError(err, "Changing to Barbarian should succeed")

	// Third: Rogue (with all required choices)
	err = s.baseDraft.SetClass(&character.SetClassInput{
		ClassID: classes.Rogue,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{
				skills.Stealth, skills.Perception,
				skills.Investigation, skills.Acrobatics,
			},
			Expertise: []skills.Skill{
				skills.Stealth, skills.Perception,
			},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.RogueWeaponsPrimary, OptionID: choices.RogueWeaponShortsword},
				{ChoiceID: choices.RogueWeaponsSecondary, OptionID: choices.RogueSecondaryShortbow},
				{ChoiceID: choices.RoguePack, OptionID: choices.RoguePackBurglar},
			},
		},
	})
	s.Require().NoError(err, "Changing to Rogue should succeed")

	// Convert to character and verify
	char, err := s.baseDraft.ToCharacter(s.ctx, "rogue-char", s.bus)
	s.Require().NoError(err)

	// Check skills - should only have Rogue skills
	rogueSkills := mustToData(s.T(), char).Skills

	// Should NOT have Barbarian's skills. Intimidation is NOT cleared by
	// the class changes away from Fighter — createBaseDraft's Soldier
	// background grants it independently, regardless of which class (if
	// any) also chose it (rpg-toolkit#1554).
	_, hasIntimidation := rogueSkills[skills.Intimidation]
	_, hasNature := rogueSkills[skills.Nature]
	_, hasSurvival := rogueSkills[skills.Survival]
	s.Assert().True(hasIntimidation, "Should still have Intimidation from the Soldier background")
	s.Assert().False(hasNature, "Should NOT have Barbarian's Nature")
	s.Assert().False(hasSurvival, "Should NOT have Barbarian's Survival")

	// SHOULD have Rogue skills
	_, hasStealth := rogueSkills[skills.Stealth]
	_, hasPerception := rogueSkills[skills.Perception]
	_, hasInvestigation := rogueSkills[skills.Investigation]
	_, hasAcrobatics := rogueSkills[skills.Acrobatics]
	s.Assert().True(hasStealth, "Should have Rogue's Stealth")
	s.Assert().True(hasPerception, "Should have Rogue's Perception")
	s.Assert().True(hasInvestigation, "Should have Rogue's Investigation")
	s.Assert().True(hasAcrobatics, "Should have Rogue's Acrobatics")

	// Check inventory - should only have Rogue equipment
	inventory := mustToData(s.T(), char).Inventory

	// Should NOT have Fighter or Barbarian equipment
	for _, item := range inventory {
		s.Assert().NotEqual("shield", item.ID, "Should NOT have Fighter's shield")
		s.Assert().NotEqual(weapons.Greataxe, item.ID, "Should NOT have Barbarian's greataxe")
	}

	// SHOULD have Rogue equipment — bell is unique to Burglar's Pack among
	// the packs used in this test (rpg-toolkit#1544 packs decompose rather
	// than land as one opaque item).
	hasShortsword := false
	hasBurglarPack := false
	for _, item := range inventory {
		if item.ID == weapons.Shortsword {
			hasShortsword = true
		}
		if item.ID == string(items.Bell) {
			hasBurglarPack = true
		}
	}
	s.Assert().True(hasShortsword, "Should have Rogue's shortsword")
	s.Assert().True(hasBurglarPack, "Should have Rogue's burglar pack's bell")
}

// TestClassChangeTestSuite runs the class change test suite
func TestClassChangeTestSuite(t *testing.T) {
	suite.Run(t, new(ClassChangeTestSuite))
}

// MonkToolProficiencyTestSuite tests Monk tool proficiency choices (issue #439)
type MonkToolProficiencyTestSuite struct {
	suite.Suite
	ctx context.Context
	bus events.EventBus
}

// SetupTest runs before each test function
func (s *MonkToolProficiencyTestSuite) SetupTest() {
	s.ctx = context.Background()
	s.bus = events.NewEventBus()
}

// Test #439: Monk can choose tool proficiency
func (s *MonkToolProficiencyTestSuite) TestMonkToolProficiencyChoice() {
	// Create a draft
	draft := character.LoadDraftFromData(&character.DraftData{
		ID:       "monk-tool-test",
		PlayerID: "player-001",
	})

	// Set basic required fields
	err := draft.SetName(&character.SetNameInput{Name: "Test Monk"})
	s.Require().NoError(err)

	err = draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 10,
			abilities.DEX: 16,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 14,
			abilities.CHA: 8,
		},
	})
	s.Require().NoError(err)

	err = draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Hermit,
	})
	s.Require().NoError(err)

	// Set Monk class WITH tool proficiency choice
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Monk,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
			Tools:  []shared.SelectionID{"brewer-supplies"}, // Monk chooses 1 artisan tool or instrument
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
		},
	})
	s.Require().NoError(err, "SetClass should accept tool proficiency choice")

	// Verify the choice was recorded
	draftChoices := draft.Choices()
	foundToolChoice := false
	for _, choice := range draftChoices {
		if choice.Category == shared.ChoiceToolProficiency {
			foundToolChoice = true
			s.Require().Len(choice.ToolSelection, 1, "Should have 1 tool selected")
			s.Equal("brewer-supplies", string(choice.ToolSelection[0]))
		}
	}
	s.True(foundToolChoice, "Should have tool proficiency choice recorded")

	// Validate that the draft is complete with tool choice
	err = draft.ValidateChoices()
	s.NoError(err, "ValidateChoices should pass with tool proficiency")

	// A validly-recorded choice must actually reach the compiled character,
	// not just pass validation (rpg-toolkit#1555).
	char, err := draft.ToCharacter(s.ctx, "monk-tool-char", s.bus)
	s.Require().NoError(err)
	s.Contains(mustToData(s.T(), char).ToolProficiencies, proficiencies.ToolBrewer,
		"Monk's chosen tool proficiency must be compiled onto the character")
}

// TestDwarfToolProficiencyChoiceCompiles is the race-side equivalent of
// TestMonkToolProficiencyChoice — a Dwarf's chosen artisan's tool must
// reach the compiled character, not just pass validation.
func (s *MonkToolProficiencyTestSuite) TestDwarfToolProficiencyChoiceCompiles() {
	draft := character.LoadDraftFromData(&character.DraftData{
		ID:       "dwarf-tool-test",
		PlayerID: "player-001",
	})

	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Test Dwarf"}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 14, abilities.DEX: 10, abilities.CON: 16,
			abilities.INT: 10, abilities.WIS: 12, abilities.CHA: 8,
		},
	}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Dwarf,
		Choices: character.RaceChoices{
			Tools: []shared.SelectionID{"smith-tools"},
		},
	}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Hermit,
	}))
	s.Require().NoError(draft.SetClass(&character.SetClassInput{
		ClassID: classes.Fighter,
		Choices: character.ClassChoices{
			Skills:        []skills.Skill{skills.Athletics, skills.Perception},
			FightingStyle: fightingstyles.Defense,
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.FighterArmor, OptionID: choices.FighterArmorChainMail},
				{
					ChoiceID:           choices.FighterWeaponsPrimary,
					OptionID:           choices.FighterWeaponMartialShield,
					CategorySelections: []shared.EquipmentID{weapons.Longsword},
				},
				{ChoiceID: choices.FighterWeaponsSecondary, OptionID: choices.FighterRangedCrossbow},
				{ChoiceID: choices.FighterPack, OptionID: choices.FighterPackDungeoneer},
			},
		},
	}))

	char, err := draft.ToCharacter(s.ctx, "dwarf-tool-char", s.bus)
	s.Require().NoError(err)
	s.Contains(mustToData(s.T(), char).ToolProficiencies, proficiencies.ToolSmith,
		"Dwarf's chosen artisan's tool must be compiled onto the character")
}

// TestRaceAndClassToolChoicesBothValidateAndCompile is the collision case:
// a Dwarf (race Tools requirement) paired with a Monk (class Tools
// requirement) — two independent Tools requirements on the same
// character. Under the old merge-then-validate-once design, the two
// requirements were folded into one Requirements.Tools, keeping only the
// first source's ID/Options while summing both Counts — this test would
// have silently validated the wrong requirement. Per-source validation
// (rpg-toolkit#1555) must check each independently and compile both.
func (s *MonkToolProficiencyTestSuite) TestRaceAndClassToolChoicesBothValidateAndCompile() {
	draft := character.LoadDraftFromData(&character.DraftData{
		ID:       "dwarf-monk-collision-test",
		PlayerID: "player-001",
	})

	s.Require().NoError(draft.SetName(&character.SetNameInput{Name: "Test Dwarf Monk"}))
	s.Require().NoError(draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 10, abilities.DEX: 16, abilities.CON: 14,
			abilities.INT: 10, abilities.WIS: 14, abilities.CHA: 8,
		},
	}))
	s.Require().NoError(draft.SetRace(&character.SetRaceInput{
		RaceID: races.Dwarf,
		Choices: character.RaceChoices{
			Tools: []shared.SelectionID{"smith-tools"},
		},
	}))
	s.Require().NoError(draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Hermit,
	}))
	s.Require().NoError(draft.SetClass(&character.SetClassInput{
		ClassID: classes.Monk,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
			Tools:  []shared.SelectionID{"brewer-supplies"},
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
		},
	}))

	err := draft.ValidateChoices()
	s.Require().NoError(err, "both the race's and the class's independent tool choices must validate")

	char, err := draft.ToCharacter(s.ctx, "dwarf-monk-collision-char", s.bus)
	s.Require().NoError(err)
	s.Contains(mustToData(s.T(), char).ToolProficiencies, proficiencies.ToolSmith, "race's tool choice must compile")
	s.Contains(mustToData(s.T(), char).ToolProficiencies, proficiencies.ToolBrewer, "class's tool choice must compile")
}

// Test #439: Monk without tool choice fails validation
func (s *MonkToolProficiencyTestSuite) TestMonkWithoutToolProficiency_FailsValidation() {
	// Create a draft
	draft := character.LoadDraftFromData(&character.DraftData{
		ID:       "monk-no-tool-test",
		PlayerID: "player-001",
	})

	// Set basic required fields
	err := draft.SetName(&character.SetNameInput{Name: "Test Monk"})
	s.Require().NoError(err)

	err = draft.SetAbilityScores(&character.SetAbilityScoresInput{
		Scores: shared.AbilityScores{
			abilities.STR: 10,
			abilities.DEX: 16,
			abilities.CON: 14,
			abilities.INT: 10,
			abilities.WIS: 14,
			abilities.CHA: 8,
		},
	})
	s.Require().NoError(err)

	err = draft.SetRace(&character.SetRaceInput{
		RaceID: races.Human,
		Choices: character.RaceChoices{
			Languages: []languages.Language{languages.Elvish},
		},
	})
	s.Require().NoError(err)

	err = draft.SetBackground(&character.SetBackgroundInput{
		BackgroundID: backgrounds.Hermit,
	})
	s.Require().NoError(err)

	// Set Monk class WITHOUT tool proficiency choice
	err = draft.SetClass(&character.SetClassInput{
		ClassID: classes.Monk,
		Choices: character.ClassChoices{
			Skills: []skills.Skill{skills.Acrobatics, skills.Stealth},
			// No Tools - this should cause validation to fail
			Equipment: []character.EquipmentChoiceSelection{
				{ChoiceID: choices.MonkWeaponsPrimary, OptionID: choices.MonkWeaponShortsword},
				{ChoiceID: choices.MonkPack, OptionID: choices.MonkPackDungeoneer},
			},
		},
	})
	s.Require().NoError(err)

	// Validate should fail because tool choice is missing
	err = draft.ValidateChoices()
	s.Error(err, "ValidateChoices should fail without tool proficiency")
	s.Contains(err.Error(), "tool", "Error should mention missing tool choice")
}

// TestMonkToolProficiencyTestSuite runs the Monk tool proficiency test suite
func TestMonkToolProficiencyTestSuite(t *testing.T) {
	suite.Run(t, new(MonkToolProficiencyTestSuite))
}
