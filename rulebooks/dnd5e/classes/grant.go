// Package classes provides D&D 5e class grants and definitions
package classes

import (
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// Grant represents what a character receives at a given level.
// Used by classes, races, backgrounds, and subclasses.
// One shape for everything - proficiencies, conditions, features, spells, equipment, languages.
//
// For intrinsic class properties (hit dice, saving throws), see classes.Data.
// Grant = "what you get" (features, conditions, proficiencies granted at levels)
// Data = "what you are" (intrinsic properties like hit dice, saving throws)
type Grant struct {
	// Level indicates when this grant is given (1 = character creation, 2+ = level up)
	Level int

	// Proficiencies
	ArmorProficiencies  []proficiencies.Armor
	WeaponProficiencies []proficiencies.Weapon
	ToolProficiencies   []proficiencies.Tool
	SkillProficiencies  []skills.Skill // e.g., Half-orc gets Intimidation

	// Equipment
	Equipment []EquipmentItem

	// Ref-based grants (conditions, features, spells)
	Conditions []ConditionRef
	Features   []FeatureRef
	Spells     []SpellRef

	// Statuses are the rulebook statuses this grant gives its character to
	// hold, each with the numbers and hole fillings its giving needs. During
	// the statuses wave a grant names both its old condition (Conditions) and
	// its status here; the conditions go when the readers flip.
	Statuses []StatusRef

	// Languages
	Languages []languages.Language
}

// ConditionRef references a condition with optional configuration.
// The config is parsed by the condition itself via its factory.
type ConditionRef struct {
	// Ref is the condition reference in "module:type:value" format
	// e.g., "dnd5e:conditions:unarmored_defense"
	Ref string `json:"ref"`
	// Config is condition-specific configuration parsed by the condition factory
	Config json.RawMessage `json:"config,omitempty"`
}

// StatusRef is a rulebook status a grant gives: the status's id in the
// rulebook (status.Rulebook) and what its giving is given with — the
// fillings of its holes and the numbers it reads (status.Game.Give). A
// StatusRef the rulebook refuses to give fails the character's creation,
// naming the id.
type StatusRef struct {
	// ID is the rulebook status's id, e.g. "unarmored_defense".
	ID string `json:"id"`
	// With is what the giving is given with, e.g. {"mod": "con_mod",
	// "with_shield": "yes"}. Nil gives it with nothing.
	With map[string]any `json:"with,omitempty"`
}

// FeatureRef references a feature with optional configuration.
// The config is parsed by the feature itself via its factory.
type FeatureRef struct {
	// Ref is the feature reference in "module:type:value" format
	// e.g., "dnd5e:features:rage"
	Ref string `json:"ref"`
	// Config is feature-specific configuration parsed by the feature factory
	Config json.RawMessage `json:"config,omitempty"`
}

// SpellRef references a spell grant.
type SpellRef struct {
	// Ref is the spell reference in "module:type:value" format
	// e.g., "dnd5e:spells:bless"
	Ref string `json:"ref"`
	// SpellLevel is the spell's level (0 = cantrip)
	SpellLevel int `json:"spell_level"`
}

// GetGrants returns all grants for a class.
// This provides a unified way for classes to define what they grant at each level.
// Returns nil for invalid class IDs.
func GetGrants(classID Class) []Grant {
	switch classID {
	case Fighter:
		return getFighterGrants()
	case Barbarian:
		return getBarbarianGrants()
	case Monk:
		return getMonkGrants()
	case Rogue:
		return getRogueGrants()
	case Bard:
		return getBardGrants()
	case Cleric:
		return getClericGrants()
	default:
		// Unmigrated classes return nil - add them explicitly above
		return nil
	}
}

// getClericGrants supplies the level-one creation grants. Spellcasting and
// domain spell/feature execution remain unsupported; these rows do not claim
// a playable caster. The holy symbol is already a choice, leaving only the
// shield in the fixed equipment grant.
func getClericGrants() []Grant {
	return []Grant{{
		Level: 1,
		ArmorProficiencies: []proficiencies.Armor{
			proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorShields,
		},
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple},
		Equipment:           []EquipmentItem{{ID: armor.Shield, Quantity: 1}},
	}}
}

// getFighterGrants returns all grants for the Fighter class.
// Note: HitDice and SavingThrows are intrinsic class properties in classes.Data,
// not level-based grants.
func getFighterGrants() []Grant {
	return []Grant{
		{
			Level: 1,
			ArmorProficiencies: []proficiencies.Armor{
				proficiencies.ArmorLight,
				proficiencies.ArmorMedium,
				proficiencies.ArmorHeavy,
				proficiencies.ArmorShields,
			},
			WeaponProficiencies: []proficiencies.Weapon{
				proficiencies.WeaponSimple,
				proficiencies.WeaponMartial,
			},
			// Note: Fighting style is a CHOICE, not a grant
			// Note: Second Wind is granted but handled as a feature
			Features: []FeatureRef{
				{
					Ref:    refs.Features.SecondWind().String(),
					Config: json.RawMessage(`{"uses": 1}`),
				},
			},
		},
		{
			// Action Surge, the first grant in this repository above level 1.
			// The feature itself is already built, routed by the factory and
			// the loader, and carries its own once-per-short-rest resource;
			// this row is the whole of what level 2 adds.
			Level: 2,
			Features: []FeatureRef{
				{
					Ref:    refs.Features.ActionSurge().String(),
					Config: json.RawMessage(`{"uses": 1}`),
				},
			},
		},
	}
}

// getBarbarianGrants returns all grants for the Barbarian class.
// Note: HitDice and SavingThrows are intrinsic class properties in classes.Data,
// not level-based grants.
func getBarbarianGrants() []Grant {
	return []Grant{
		{
			Level: 1,
			ArmorProficiencies: []proficiencies.Armor{
				proficiencies.ArmorLight,
				proficiencies.ArmorMedium,
				// Note: Barbarians don't get heavy armor
				proficiencies.ArmorShields,
			},
			WeaponProficiencies: []proficiencies.Weapon{
				proficiencies.WeaponSimple,
				proficiencies.WeaponMartial,
			},
			// Rage takes no config: its charges live on the character and its
			// damage bonus is read from the barbarian's level at each attack.
			Features: []FeatureRef{
				{Ref: refs.Features.Rage().String()},
			},
			Equipment: []EquipmentItem{
				{ID: weapons.Javelin, Quantity: 4},
			},
			// Unarmored Defense condition (always active)
			Conditions: []ConditionRef{
				{
					Ref:    refs.Conditions.UnarmoredDefense().String(),
					Config: json.RawMessage(`{"variant": "barbarian"}`),
				},
			},
			// The same, as a status: the Constitution modifier, kept with a
			// shield.
			Statuses: []StatusRef{
				{ID: refs.Conditions.UnarmoredDefense().ID, With: map[string]any{"mod": "con_mod", "with_shield": "yes"}},
			},
		},
	}
}

// getMonkGrants returns all grants for the Monk class.
// Note: HitDice and SavingThrows are intrinsic class properties in classes.Data,
// not level-based grants.
func getMonkGrants() []Grant {
	return []Grant{
		{
			Level: 1,
			// Monks have NO armor proficiencies (they don't wear armor)
			ArmorProficiencies: []proficiencies.Armor{},
			WeaponProficiencies: []proficiencies.Weapon{
				proficiencies.WeaponSimple,
				proficiencies.WeaponShortsword,
			},
			// Note: Tool proficiency (artisan's tool OR musical instrument) is a CHOICE, not a grant
			Equipment: []EquipmentItem{
				{ID: weapons.Dart, Quantity: 10},
			},
			// Unarmored Defense condition (monk variant - uses WIS instead of CON)
			// Martial Arts condition (grants DEX for unarmed/monk weapons, scales damage)
			Conditions: []ConditionRef{
				{
					Ref:    refs.Conditions.UnarmoredDefense().String(),
					Config: json.RawMessage(`{"variant": "monk"}`),
				},
				{Ref: refs.Conditions.MartialArts().String()},
			},
			// The same, as statuses: the Wisdom modifier, lost with a shield;
			// martial arts reads the monk level when it fires.
			Statuses: []StatusRef{
				{ID: refs.Conditions.UnarmoredDefense().ID, With: map[string]any{"mod": "wis_mod", "with_shield": "no"}},
				{ID: refs.Conditions.MartialArts().ID},
			},
		},
	}
}

// getBardGrants returns all grants for the Bard class.
//
// One feature at level 1 and nothing else that needs a level table: hit dice
// and saving throws are intrinsic and live in classes.Data, the instruments
// are a CHOICE nothing consumes yet, and the inspired condition is granted in
// play by the feature rather than at creation — a bard starts with a die to
// give, not with one in hand.
func getBardGrants() []Grant {
	return []Grant{
		{
			Level: 1,
			ArmorProficiencies: []proficiencies.Armor{
				proficiencies.ArmorLight,
			},
			WeaponProficiencies: []proficiencies.Weapon{
				proficiencies.WeaponSimple,
				proficiencies.WeaponHandCrossbow,
				proficiencies.WeaponLongsword,
				proficiencies.WeaponRapier,
				proficiencies.WeaponShortsword,
			},
			// THE FIXED HALF OF THE KIT, which a bard was going to a dungeon
			// without. PHB's bard starts with leather armour and a dagger
			// outright; everything else it starts with — the weapon, the pack,
			// the instrument — is a CHOICE, and those are compiled from the
			// requirements instead.
			//
			// That split is the thing to get right, and it is why this row is
			// not simply the API's starting_equipment list copied over. The
			// barbarian's explorer's pack is fixed in that data and a CHOICE
			// here (choices.BarbarianPack), so granting it as well would put
			// two packs in one bag. What belongs in a grant is what no
			// requirement offers.
			Equipment: []EquipmentItem{
				{ID: armor.Leather, Quantity: 1},
				{ID: weapons.Dagger, Quantity: 1},
			},
			Features: []FeatureRef{
				{Ref: refs.Features.BardicInspiration().String()},
			},
		},
	}
}

// getRogueGrants returns all grants for the Rogue class.
// Note: HitDice and SavingThrows are intrinsic class properties in classes.Data,
// not level-based grants.
func getRogueGrants() []Grant {
	return []Grant{
		{
			Level: 1,
			ArmorProficiencies: []proficiencies.Armor{
				proficiencies.ArmorLight,
			},
			WeaponProficiencies: []proficiencies.Weapon{
				proficiencies.WeaponSimple,
				proficiencies.WeaponHandCrossbow,
				proficiencies.WeaponLongsword,
				proficiencies.WeaponRapier,
				proficiencies.WeaponShortsword,
			},
			ToolProficiencies: []proficiencies.Tool{
				proficiencies.ToolThieves,
			},
			Equipment: []EquipmentItem{
				{ID: armor.Leather, Quantity: 1},
				{ID: weapons.Dagger, Quantity: 2},
				{ID: tools.ThievesTools, Quantity: 1},
			},
			// Sneak Attack condition (scales with rogue level, read at each
			// attack — the grant carries no level)
			Conditions: []ConditionRef{
				{Ref: refs.Conditions.SneakAttack().String()},
			},
			// Sneak attack reads the rogue level when it fires.
			Statuses: []StatusRef{{ID: refs.Conditions.SneakAttack().ID}},
			// Thieves' Cant - secret rogue language
			Languages: []languages.Language{
				languages.ThievesCant,
			},
			// Note: Expertise is a CHOICE, not a grant - handled separately
		},
	}
}

// GetGrantsGainedAtLevel returns only the grants a class gains AT the given
// level — the ones whose Level is exactly this level.
//
// This answers "what does level N add?", which is a different question from
// [GetGrantsForLevel]'s "what does a level-N character have?". Advancement
// needs the first: applying the cumulative set to a character that already
// exists would grant every level-1 feature a second time.
//
// The names say which question each answers on purpose. "ForLevel" and
// "AtLevel" would not.
//
// Returns an empty slice for a level that grants nothing, and nil for a class
// with no grants at all — the same distinction [GetGrantsForLevel] makes.
func GetGrantsGainedAtLevel(classID Class, level int) []Grant {
	allGrants := GetGrants(classID)
	if allGrants == nil {
		return nil
	}

	result := make([]Grant, 0)
	for _, grant := range allGrants {
		if grant.Level == level {
			result = append(result, grant)
		}
	}
	return result
}

// GetGrantsForLevel returns all grants applicable at or before the given level.
// This is useful for determining what a character of a given level should have.
func GetGrantsForLevel(classID Class, level int) []Grant {
	allGrants := GetGrants(classID)
	if allGrants == nil {
		return nil
	}

	result := make([]Grant, 0)
	for _, grant := range allGrants {
		if grant.Level <= level {
			result = append(result, grant)
		}
	}
	return result
}

// MergedGrants holds combined grants from multiple sources for character compilation.
// Note: HitDice and SavingThrows are not included here - they are intrinsic class
// properties available via classes.GetData(classID). This struct only contains
// "what you get" (things granted at levels), not "what you are" (intrinsic properties).
type MergedGrants struct {
	ArmorProficiencies  []proficiencies.Armor
	WeaponProficiencies []proficiencies.Weapon
	ToolProficiencies   []proficiencies.Tool
	SkillProficiencies  []skills.Skill
	Equipment           []EquipmentItem
	Conditions          []ConditionRef
	Features            []FeatureRef
	Spells              []SpellRef
	Statuses            []StatusRef
	Languages           []languages.Language
}

// MergeGrants combines multiple grants into a single merged structure.
// Note: HitDice and SavingThrows are not merged - use classes.GetData(classID)
// to get these intrinsic class properties.
func MergeGrants(grants []Grant) *MergedGrants {
	if len(grants) == 0 {
		return nil
	}

	result := &MergedGrants{
		ArmorProficiencies:  make([]proficiencies.Armor, 0),
		WeaponProficiencies: make([]proficiencies.Weapon, 0),
		ToolProficiencies:   make([]proficiencies.Tool, 0),
		SkillProficiencies:  make([]skills.Skill, 0),
		Equipment:           make([]EquipmentItem, 0),
		Conditions:          make([]ConditionRef, 0),
		Features:            make([]FeatureRef, 0),
		Spells:              make([]SpellRef, 0),
		Statuses:            make([]StatusRef, 0),
		Languages:           make([]languages.Language, 0),
	}

	for _, grant := range grants {
		result.ArmorProficiencies = append(result.ArmorProficiencies, grant.ArmorProficiencies...)
		result.WeaponProficiencies = append(result.WeaponProficiencies, grant.WeaponProficiencies...)
		result.ToolProficiencies = append(result.ToolProficiencies, grant.ToolProficiencies...)
		result.SkillProficiencies = append(result.SkillProficiencies, grant.SkillProficiencies...)
		result.Equipment = append(result.Equipment, grant.Equipment...)
		result.Conditions = append(result.Conditions, grant.Conditions...)
		result.Features = append(result.Features, grant.Features...)
		result.Spells = append(result.Spells, grant.Spells...)
		result.Statuses = append(result.Statuses, grant.Statuses...)
		result.Languages = append(result.Languages, grant.Languages...)
	}

	return result
}
