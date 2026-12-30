// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"

// The named numbers a row's pool reads, as a size or as a fill
// (pools.Amount.From). Each is a word the rulebook answers in one place,
// [Numbers]; a row writes the word and never a function.
const (
	// NumberCharacterLevel is the character's total level, every level
	// whatever class took it (hit dice).
	NumberCharacterLevel = "character_level"
	// NumberHalfHitDice is half the character level, rounded down, at least
	// 1: what a long rest brings back of the hit dice (PHB p.186).
	NumberHalfHitDice = "half_hit_dice"

	// NumberBarbarianLevel is the character's level in barbarian.
	NumberBarbarianLevel = "barbarian_level"
	// NumberBardLevel is the character's level in bard.
	NumberBardLevel = "bard_level"
	// NumberClericLevel is the character's level in cleric.
	NumberClericLevel = "cleric_level"
	// NumberDruidLevel is the character's level in druid.
	NumberDruidLevel = "druid_level"
	// NumberFighterLevel is the character's level in fighter.
	NumberFighterLevel = "fighter_level"
	// NumberMonkLevel is the character's level in monk (ki).
	NumberMonkLevel = "monk_level"
	// NumberPaladinLevel is the character's level in paladin.
	NumberPaladinLevel = "paladin_level"
	// NumberRangerLevel is the character's level in ranger.
	NumberRangerLevel = "ranger_level"
	// NumberRogueLevel is the character's level in rogue.
	NumberRogueLevel = "rogue_level"
	// NumberSorcererLevel is the character's level in sorcerer.
	NumberSorcererLevel = "sorcerer_level"
	// NumberWarlockLevel is the character's level in warlock.
	NumberWarlockLevel = "warlock_level"
	// NumberWizardLevel is the character's level in wizard.
	NumberWizardLevel = "wizard_level"

	// NumberStrengthModifierAtLeast1 is the Strength modifier, at least 1.
	NumberStrengthModifierAtLeast1 = "strength_modifier_at_least_1"
	// NumberDexterityModifierAtLeast1 is the Dexterity modifier, at least 1.
	NumberDexterityModifierAtLeast1 = "dexterity_modifier_at_least_1"
	// NumberConstitutionModifierAtLeast1 is the Constitution modifier, at
	// least 1.
	NumberConstitutionModifierAtLeast1 = "constitution_modifier_at_least_1"
	// NumberIntelligenceModifierAtLeast1 is the Intelligence modifier, at
	// least 1.
	NumberIntelligenceModifierAtLeast1 = "intelligence_modifier_at_least_1"
	// NumberWisdomModifierAtLeast1 is the Wisdom modifier, at least 1.
	NumberWisdomModifierAtLeast1 = "wisdom_modifier_at_least_1"
	// NumberCharismaModifierAtLeast1 is the Charisma modifier, at least 1
	// (Bardic Inspiration).
	NumberCharismaModifierAtLeast1 = "charisma_modifier_at_least_1"
)

// classLevelNumbers names each class's level number.
var classLevelNumbers = map[Class]string{
	Barbarian: NumberBarbarianLevel,
	Bard:      NumberBardLevel,
	Cleric:    NumberClericLevel,
	Druid:     NumberDruidLevel,
	Fighter:   NumberFighterLevel,
	Monk:      NumberMonkLevel,
	Paladin:   NumberPaladinLevel,
	Ranger:    NumberRangerLevel,
	Rogue:     NumberRogueLevel,
	Sorcerer:  NumberSorcererLevel,
	Warlock:   NumberWarlockLevel,
	Wizard:    NumberWizardLevel,
}

// modifierAtLeastOneNumbers names each ability's "modifier, at least 1"
// number.
var modifierAtLeastOneNumbers = map[abilities.Ability]string{
	abilities.STR: NumberStrengthModifierAtLeast1,
	abilities.DEX: NumberDexterityModifierAtLeast1,
	abilities.CON: NumberConstitutionModifierAtLeast1,
	abilities.INT: NumberIntelligenceModifierAtLeast1,
	abilities.WIS: NumberWisdomModifierAtLeast1,
	abilities.CHA: NumberCharismaModifierAtLeast1,
}

// NumbersInput is what the named numbers are answered from: plain values,
// read off the character by whoever asks.
type NumbersInput struct {
	// ClassLevels is the character's level in each class it has taken. A
	// class not in it is level 0.
	ClassLevels map[Class]int
	// CharacterLevel is the character's total level.
	CharacterLevel int
	// Modifiers is the character's modifier for each ability. An ability
	// not in it is modifier 0.
	Modifiers map[abilities.Ability]int
}

// Numbers answers every named number a row's pool can read, from in: one
// level per class ([NumberMonkLevel] and its siblings, 0 for a class not
// taken), [NumberCharacterLevel], [NumberHalfHitDice] (half the character
// level rounded down, at least 1), and one "modifier, at least 1" per
// ability ([NumberCharismaModifierAtLeast1] and its siblings). It is the one
// place these are answered; the map it returns is the caller's and holds
// every name, so a name a row writes and this does not answer reads as 0.
func Numbers(in NumbersInput) map[string]int {
	numbers := make(map[string]int, len(classLevelNumbers)+len(modifierAtLeastOneNumbers)+2)
	for class, name := range classLevelNumbers {
		numbers[name] = in.ClassLevels[class]
	}
	numbers[NumberCharacterLevel] = in.CharacterLevel
	numbers[NumberHalfHitDice] = max(1, in.CharacterLevel/2)
	for ability, name := range modifierAtLeastOneNumbers {
		numbers[name] = max(1, in.Modifiers[ability])
	}
	return numbers
}
