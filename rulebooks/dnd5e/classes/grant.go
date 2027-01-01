// Package classes provides D&D 5e class grants and definitions: a class's
// rows ([GetGrants], [GetGrantsGainedAtLevel]) and a subclass's rows
// ([GetSubclassGrants], [GetSubclassGrantsGainedAtLevel]), both in the one
// [Grant] shape, each row at the class level it arrives at.
package classes

import (
	"encoding/json"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/ammunition"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/items"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/packs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
)

// Grant represents what a character receives at a given level.
// Used by classes, races, backgrounds, and subclasses.
// One shape for everything - proficiencies, statuses, pools, features, spells, equipment, languages.
//
// A class row brings pools as it brings statuses: [Grant.Pools] names each
// pool by key with its size and one refill line per event that fills it, and
// the character sheet builds the engine's pool from the row, its size
// resolved from the named numbers ([Numbers]). Every class pool
// the sheet holds but spell slots (sized from the class's spell progression
// table) comes from a row: the sheet asks [GetPoolsForClassAndSubclass],
// which reads the class's own rows, its subclass's rows and the pools every
// class brings at level 1 (hit dice); a later row that says a key again is
// the pool. A subclass row brings pools as a class row does (the Light
// domain's warding_flare).
//
// For intrinsic class properties (the hit die's size, saving throws), see
// classes.Data; the hit dice pool is a row's pool (see [GetPoolsForLevel]).
// Grant = "what you get" (features, statuses, pools, proficiencies granted at levels)
// Data = "what you are" (intrinsic properties like the hit die, saving throws)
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

	// Ref-based grants (features, spells)
	Features []FeatureRef
	Spells   []SpellRef

	// Statuses are the rulebook statuses this grant gives its character to
	// hold, each with the numbers and hole fillings its giving needs. A grant
	// gives statuses only, never conditions.
	Statuses []StatusRef

	// Pools are the resource pools this class row brings its character: each
	// one's key, its size and its refill lines ([PoolRef]). A later
	// row that brings a key an earlier row brought says that pool again, and
	// the later row is the pool; a size that answers zero means the
	// character holds no such pool. The sheet sizes a row's pool from its
	// size each time the sheet is built, levelled or loaded, never from a
	// saved maximum, and fills it by its lines, never by anything saved.
	// Read from class rows and from the rows of the character's subclass
	// ([GetPoolsForClassAndSubclass]).
	Pools []PoolRef

	// Languages
	Languages []languages.Language
}

// PoolRef is a pool a grant brings, written in the engine's words
// ([pools.Resource]): its key, its size, and one refill line per event that
// fills it. The pool does not know what its size means or what an event is;
// the row says both as data, and the sheet resolves the size from
// [Numbers] when it builds the pool.
type PoolRef struct {
	// Key is the pool's resource key, e.g. "ki". It is spelled here rather
	// than taken from the resources package, which imports this one; the
	// character package pins each spelling to its resources key.
	Key coreResources.ResourceKey
	// Size is the pool's size: a number ({N: 2}) or a named number the
	// rulebook answers ({From: NumberMonkLevel}, see [Numbers]). All is not a
	// size. A size that answers zero means the character holds no such pool.
	Size pools.Amount
	// Refills are the pool's refill lines, one per event that fills it. On
	// is the word the status rulebook raises for that event
	// (status.ShortRest, status.LongRest); Fill is how much comes back. A
	// pool that comes back on a short rest and on a long rest writes both
	// lines: one event never stands for another.
	Refills []pools.Refill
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
	// From is what the held status records it came from when that is not
	// the row's own class or subclass: a feature the same row gives, whose
	// status it is (the Light domain's warding_flare, from Warding Flare).
	// Nil records the row's class or subclass.
	From *core.Ref `json:"from,omitempty"`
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
	case Druid:
		return getDruidGrants()
	case Paladin:
		return getPaladinGrants()
	case Ranger:
		return getRangerGrants()
	case Sorcerer:
		return getSorcererGrants()
	case Warlock:
		return getWarlockGrants()
	case Wizard:
		return getWizardGrants()
	default:
		// Every class this rulebook defines has rows above; an id that is not
		// a class has none.
		return nil
	}
}

// The six level 1 rows below are creation's half of each class: the armour,
// weapon and tool proficiencies [Data] states for it (the two are held equal
// by TestEveryClassLevelOneRowGivesItsClassDataProficiencies), and the kit
// every member of the class starts with — what no equipment requirement
// offers. They carry no features, statuses or pools: those arrive with the
// stories that own them, never to make a class look whole.

// getDruidGrants is the druid's level 1 row: light and medium armour and
// shields, its ten named weapons, the herbalism kit, leather armour and an
// explorer's pack.
func getDruidGrants() []Grant {
	return []Grant{{
		Level: 1,
		ArmorProficiencies: []proficiencies.Armor{
			proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorShields,
		},
		WeaponProficiencies: []proficiencies.Weapon{
			proficiencies.WeaponClub, proficiencies.WeaponDagger, proficiencies.WeaponDart,
			proficiencies.WeaponJavelin, proficiencies.WeaponMace, proficiencies.WeaponQuarterstaff,
			proficiencies.WeaponScimitar, proficiencies.WeaponSickle, proficiencies.WeaponSling,
			proficiencies.WeaponSpear,
		},
		ToolProficiencies: []proficiencies.Tool{proficiencies.ToolHerbalism},
		Equipment: []EquipmentItem{
			{ID: armor.Leather, Quantity: 1},
			{ID: packs.ExplorerPack, Quantity: 1},
		},
		// Druidic - secret druid language
		Languages: []languages.Language{
			languages.Druidic,
		},
	}}
}

// getPaladinGrants is the paladin's level 1 row: all armour and shields,
// simple and martial weapons, and chain mail.
func getPaladinGrants() []Grant {
	return []Grant{{
		Level: 1,
		ArmorProficiencies: []proficiencies.Armor{
			proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorHeavy,
			proficiencies.ArmorShields,
		},
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		Equipment:           []EquipmentItem{{ID: armor.ChainMail, Quantity: 1}},
	}}
}

// getRangerGrants is the ranger's level 1 row: light and medium armour and
// shields, simple and martial weapons, a longbow and twenty arrows. The
// quiver the class also starts with is not in the catalog.
func getRangerGrants() []Grant {
	return []Grant{{
		Level: 1,
		ArmorProficiencies: []proficiencies.Armor{
			proficiencies.ArmorLight, proficiencies.ArmorMedium, proficiencies.ArmorShields,
		},
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple, proficiencies.WeaponMartial},
		Equipment: []EquipmentItem{
			{ID: weapons.Longbow, Quantity: 1},
			{ID: ammunition.Arrows20, Quantity: 1},
		},
	}}
}

// getSorcererGrants is the sorcerer's level 1 row: no armour, daggers, darts,
// slings, quarterstaffs and light crossbows, and two daggers.
func getSorcererGrants() []Grant {
	return []Grant{{
		Level:               1,
		WeaponProficiencies: arcaneCasterWeapons(),
		Equipment:           []EquipmentItem{{ID: weapons.Dagger, Quantity: 2}},
	}}
}

// getWarlockGrants is the warlock's level 1 row: light armour, simple
// weapons, leather armour and two daggers.
func getWarlockGrants() []Grant {
	return []Grant{{
		Level:               1,
		ArmorProficiencies:  []proficiencies.Armor{proficiencies.ArmorLight},
		WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponSimple},
		Equipment: []EquipmentItem{
			{ID: armor.Leather, Quantity: 1},
			{ID: weapons.Dagger, Quantity: 2},
		},
	}}
}

// getWizardGrants is the wizard's level 1 row: no armour, the sorcerer's five
// weapons, and a spellbook.
func getWizardGrants() []Grant {
	return []Grant{{
		Level:               1,
		WeaponProficiencies: arcaneCasterWeapons(),
		Equipment:           []EquipmentItem{{ID: items.Spellbook, Quantity: 1}},
	}}
}

// arcaneCasterWeapons is the weapon list the sorcerer and the wizard share.
func arcaneCasterWeapons() []proficiencies.Weapon {
	return []proficiencies.Weapon{
		proficiencies.WeaponDagger, proficiencies.WeaponDart, proficiencies.WeaponSling,
		proficiencies.WeaponQuarterstaff, proficiencies.WeaponLightCrossbow,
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
			Features: []FeatureRef{
				{Ref: refs.Features.SecondWind().String()},
			},
			// Second Wind: once, all of it back on a short rest and all of it
			// back on a long rest. The feature spends it by key.
			Pools: []PoolRef{{
				Key:  "second_wind",
				Size: pools.Amount{N: 1},
				Refills: []pools.Refill{
					{On: onShortRest, Fill: pools.Amount{All: true}},
					{On: onLongRest, Fill: pools.Amount{All: true}},
				},
			}},
		},
		{
			// Action Surge: the feature, and its pool of one use, all of it
			// back on a short rest and on a long rest. This row is the whole
			// of what level 2 adds.
			Level: 2,
			Features: []FeatureRef{
				{Ref: refs.Features.ActionSurge().String()},
			},
			Pools: []PoolRef{{
				Key:  "action_surge",
				Size: pools.Amount{N: 1},
				Refills: []pools.Refill{
					{On: onShortRest, Fill: pools.Amount{All: true}},
					{On: onLongRest, Fill: pools.Amount{All: true}},
				},
			}},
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
			// Unarmored Defense (always active): the Constitution modifier,
			// kept with a shield.
			Statuses: []StatusRef{
				{ID: refs.Statuses.UnarmoredDefense().ID, With: map[string]any{"mod": "con_mod", "with_shield": "yes"}},
			},
			// Rage: two charges, all back on a long rest. The Rage feature
			// spends them by key.
			Pools: []PoolRef{rageCharges(2)},
		},
		{
			// Reckless Attack takes no config: it costs nothing, and using it
			// gives the reckless_attack status. The row grants that feature,
			// never its status. Danger Sense is always on, so the row gives
			// its status: advantage on Dexterity saves against a creature
			// she sees.
			Level: 2,
			Features: []FeatureRef{
				{Ref: refs.Features.RecklessAttack().String()},
			},
			Statuses: []StatusRef{
				{ID: refs.Statuses.DangerSense().ID},
			},
		},
		// Each later row says rage again with its new number of charges
		// (PHB p.48). At 20 rage is unlimited: the row says it with zero, so
		// the barbarian holds no rage pool and the feature checks the level.
		{Level: 3, Pools: []PoolRef{rageCharges(3)}},
		{Level: 6, Pools: []PoolRef{rageCharges(4)}},
		{Level: 12, Pools: []PoolRef{rageCharges(5)}},
		{Level: 17, Pools: []PoolRef{rageCharges(6)}},
		{Level: 20, Pools: []PoolRef{rageCharges(0)}},
	}
}

// rageCharges is the barbarian's rage pool at a fixed number of charges,
// all back on a long rest, with no short rest line.
func rageCharges(charges int) PoolRef {
	return PoolRef{
		Key:     "rage_charges",
		Size:    pools.Amount{N: charges},
		Refills: []pools.Refill{{On: onLongRest, Fill: pools.Amount{All: true}}},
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
			// Unarmored Defense (monk variant): the Wisdom modifier, lost with
			// a shield; martial arts (Dexterity for unarmed and monk weapons)
			// reads the monk level when it fires.
			Statuses: []StatusRef{
				{ID: refs.Statuses.UnarmoredDefense().ID, With: map[string]any{"mod": "wis_mod", "with_shield": "no"}},
				{ID: refs.Statuses.MartialArts().ID},
			},
		},
		{
			// Ki: as many points as the monk's level, all back on a short
			// rest and all back on a long rest. Flurry of Blows, Patient Defense and Step
			// of the Wind come with it and each spends one ki by key; they take
			// no config.
			Level: 2,
			Features: []FeatureRef{
				{Ref: refs.Features.FlurryOfBlows().String()},
				{Ref: refs.Features.PatientDefense().String()},
				{Ref: refs.Features.StepOfTheWind().String()},
			},
			// Unarmored Movement: speed while unarmored and shieldless, read
			// from the monk level each time speed is asked.
			Statuses: []StatusRef{{ID: refs.Statuses.UnarmoredMovement().ID}},
			Pools: []PoolRef{{
				Key:  "ki",
				Size: pools.Amount{From: NumberMonkLevel},
				Refills: []pools.Refill{
					{On: onShortRest, Fill: pools.Amount{All: true}},
					{On: onLongRest, Fill: pools.Amount{All: true}},
				},
			}},
		},
		{
			// Deflect Missiles (2014 monk 3), whatever the tradition. Words
			// only: its activation publishes events nothing consumes
			// (toolkit#1992), and its card says it is not in play.
			Level: 3,
			Features: []FeatureRef{
				{Ref: refs.Features.DeflectMissiles().String()},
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
			// Bardic Inspiration: the Charisma modifier, at least one, all
			// back on a long rest. The floor keeps a bard with a low Charisma from
			// holding a pool nothing can spend.
			Pools: []PoolRef{{
				Key:     "inspiration",
				Size:    pools.Amount{From: NumberCharismaModifierAtLeast1},
				Refills: []pools.Refill{{On: onLongRest, Fill: pools.Amount{All: true}}},
			}},
		},
		// Bard 2: Jack of All Trades, a mark that says it does not play
		// yet, and Song of Rest, which plays (rpg-project#1949). Bardic
		// Inspiration's d6 and its long-rest refill hold until bard 5.
		{
			Level: 2,
			Statuses: []StatusRef{
				{ID: refs.Statuses.JackOfAllTrades().ID}, {ID: refs.Statuses.SongOfRest().ID},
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
			// Sneak attack reads the rogue level when it fires: the grant
			// carries no level.
			Statuses: []StatusRef{{ID: refs.Statuses.SneakAttack().ID}},
			// Thieves' Cant - secret rogue language
			Languages: []languages.Language{
				languages.ThievesCant,
			},
			// Note: Expertise is a CHOICE, not a grant - handled separately
		},
		{
			Level: 2,
			// Cunning Action: Dash, Disengage or Hide as a bonus action, no
			// pool. Hide is the Hide action's check (rpg-project#2027).
			Features: []FeatureRef{{Ref: refs.Features.CunningAction().String()}},
		},
	}
}

// everyClassPools are the pools every class brings at level 1, written once
// here rather than on each class's rows: hit dice, one per character level,
// and a long rest fills half the character level, at least one (PHB p.186);
// a short rest has no line.
var everyClassPools = []PoolRef{{
	Key:     "hit_dice",
	Size:    pools.Amount{From: NumberCharacterLevel},
	Refills: []pools.Refill{{On: onLongRest, Fill: pools.Amount{From: NumberHalfHitDice}}},
}}

// onShortRest and onLongRest are the words a refill line is on: the same
// words the status rulebook raises for the two rests, never a second copy.
var (
	onShortRest = string(status.ShortRest)
	onLongRest  = string(status.LongRest)
)

// GetPoolsForLevel returns the pools a character of this class level holds
// from its class alone, one per key: the pools every class brings at level 1
// ([everyClassPools]), then the pools of the class's rows up to and
// including classLevel, in level order. A later row that says a key again
// replaces the earlier saying, so the later level's row is the pool. A
// returned pool's size may answer zero ([PoolRef.Size]), which means the
// character holds no such pool. Each returned pool's Refills is its own
// copy: writing to it reaches no row.
//
// It is the class's half of [GetPoolsForClassAndSubclass], which the sheet
// asks: a subclass's pools are not here.
//
// Returns nil below level 1 and for a class this package does not know.
func GetPoolsForLevel(classID Class, classLevel int) []PoolRef {
	return GetPoolsForClassAndSubclass(classID, "", classLevel)
}

// GetPoolsForClassAndSubclass returns the pools a character of this class
// level and subclass holds, one per key: the pools every class brings at
// level 1 ([everyClassPools]), then the pools of the class's rows and of
// the subclass's rows ([GetSubclassGrants]) up to and including classLevel,
// in level order, a class row before a subclass row of the same level. A
// later row that says a key again replaces the earlier saying, so the later
// row is the pool. A returned pool's size may answer zero ([PoolRef.Size]),
// which means the character holds no such pool. Each returned pool's
// Refills is its own copy: writing to it reaches no row.
//
// The subclass brings its pools only to its own class ([Data.Subclasses]):
// an empty subclass, or one that is not the class's, adds nothing, so the
// answer is the class's own pools ([GetPoolsForLevel]). The Light and
// Tempest domains' level 1 rows bring the cleric's warding_flare and
// wrath_of_the_storm.
//
// Returns nil below level 1 and for a class this package does not know.
func GetPoolsForClassAndSubclass(classID Class, subclass Subclass, classLevel int) []PoolRef {
	data := GetData(classID)
	if classLevel < 1 || data == nil {
		return nil
	}

	rows := GetGrantsForLevel(classID, classLevel)
	if subclass != "" && slices.Contains(data.Subclasses, subclass) {
		for _, row := range GetSubclassGrants(subclass) {
			if row.Level <= classLevel {
				rows = append(rows, row)
			}
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Level < rows[j].Level })

	held := make([]PoolRef, 0, len(everyClassPools))
	at := make(map[coreResources.ResourceKey]int, len(everyClassPools))
	say := func(pool PoolRef) {
		pool.Refills = slices.Clone(pool.Refills)
		if i, said := at[pool.Key]; said {
			held[i] = pool
			return
		}
		at[pool.Key] = len(held)
		held = append(held, pool)
	}
	for _, pool := range everyClassPools {
		say(pool)
	}
	for _, row := range rows {
		for _, pool := range row.Pools {
			say(pool)
		}
	}
	return held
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
	Features            []FeatureRef
	Spells              []SpellRef
	Statuses            []StatusRef
	Pools               []PoolRef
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
		Features:            make([]FeatureRef, 0),
		Spells:              make([]SpellRef, 0),
		Statuses:            make([]StatusRef, 0),
		Pools:               make([]PoolRef, 0),
		Languages:           make([]languages.Language, 0),
	}

	for _, grant := range grants {
		result.ArmorProficiencies = append(result.ArmorProficiencies, grant.ArmorProficiencies...)
		result.WeaponProficiencies = append(result.WeaponProficiencies, grant.WeaponProficiencies...)
		result.ToolProficiencies = append(result.ToolProficiencies, grant.ToolProficiencies...)
		result.SkillProficiencies = append(result.SkillProficiencies, grant.SkillProficiencies...)
		result.Equipment = append(result.Equipment, grant.Equipment...)
		result.Features = append(result.Features, grant.Features...)
		result.Spells = append(result.Spells, grant.Spells...)
		result.Statuses = append(result.Statuses, grant.Statuses...)
		result.Pools = append(result.Pools, grant.Pools...)
		result.Languages = append(result.Languages, grant.Languages...)
	}

	return result
}
