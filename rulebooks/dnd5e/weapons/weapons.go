package weapons

import (
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/ammunition"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
)

// Fighter weapons - just a subset for testing
// Note: Fighter gets all simple and martial weapons, but we'll add just a few for testing

// SimpleMeleeWeapons - fighter-accessible simple melee weapons (for testing)
var SimpleMeleeWeapons = map[WeaponID]Weapon{
	Club: {
		ID:         Club,
		Name:       "Club",
		Category:   CategorySimpleMelee,
		Cost:       "1 sp",
		Damage:     []damage.Damage{{Dice: "1d4", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyLight},
	},
	Dagger: {
		ID:         Dagger,
		Name:       "Dagger",
		Category:   CategorySimpleMelee,
		Cost:       "2 gp",
		Damage:     []damage.Damage{{Dice: "1d4", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     1,
		Properties: []WeaponProperty{PropertyFinesse, PropertyLight, PropertyThrown},
		Range:      &Range{Normal: 20, Long: 60},
	},
	Handaxe: {
		ID:         Handaxe,
		Name:       "Handaxe",
		Category:   CategorySimpleMelee,
		Cost:       "5 gp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyLight, PropertyThrown},
		Range:      &Range{Normal: 20, Long: 60},
	},
	Javelin: {
		ID:         Javelin,
		Name:       "Javelin",
		Category:   CategorySimpleMelee,
		Cost:       "5 sp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyThrown},
		Range:      &Range{Normal: 30, Long: 120},
	},
	Greatclub: {
		ID:         Greatclub,
		Name:       "Greatclub",
		Category:   CategorySimpleMelee,
		Cost:       "2 sp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     10,
		Properties: []WeaponProperty{PropertyTwoHanded},
	},
	LightHammer: {
		ID:         LightHammer,
		Name:       "Light Hammer",
		Category:   CategorySimpleMelee,
		Cost:       "2 gp",
		Damage:     []damage.Damage{{Dice: "1d4", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyLight, PropertyThrown},
		Range:      &Range{Normal: 20, Long: 60},
	},
	Mace: {
		ID:         Mace,
		Name:       "Mace",
		Category:   CategorySimpleMelee,
		Cost:       "5 gp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     4,
		Properties: []WeaponProperty{},
	},
	Quarterstaff: {
		ID:         Quarterstaff,
		Name:       "Quarterstaff",
		Category:   CategorySimpleMelee,
		Cost:       "2 sp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     4,
		Properties: []WeaponProperty{PropertyVersatile},
	},
	Sickle: {
		ID:         Sickle,
		Name:       "Sickle",
		Category:   CategorySimpleMelee,
		Cost:       "1 gp",
		Damage:     []damage.Damage{{Dice: "1d4", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyLight},
	},
	Spear: {
		ID:         Spear,
		Name:       "Spear",
		Category:   CategorySimpleMelee,
		Cost:       "1 gp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     3,
		Properties: []WeaponProperty{PropertyThrown, PropertyVersatile},
		Range:      &Range{Normal: 20, Long: 60},
	},
}

// MartialMeleeWeapons - fighter-accessible martial melee weapons (for testing)
var MartialMeleeWeapons = map[WeaponID]Weapon{
	Greatsword: {
		ID:         Greatsword,
		Name:       "Greatsword",
		Category:   CategoryMartialMelee,
		Cost:       "50 gp",
		Damage:     []damage.Damage{{Dice: "2d6", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     6,
		Properties: []WeaponProperty{PropertyHeavy, PropertyTwoHanded},
	},
	Longsword: {
		ID:         Longsword,
		Name:       "Longsword",
		Category:   CategoryMartialMelee,
		Cost:       "15 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     3,
		Properties: []WeaponProperty{PropertyVersatile},
	},
	Rapier: {
		ID:         Rapier,
		Name:       "Rapier",
		Category:   CategoryMartialMelee,
		Cost:       "25 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyFinesse},
	},
	Shortsword: {
		ID:         Shortsword,
		Name:       "Shortsword",
		Category:   CategoryMartialMelee,
		Cost:       "10 gp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyFinesse, PropertyLight},
	},
	Battleaxe: {
		ID:         Battleaxe,
		Name:       "Battleaxe",
		Category:   CategoryMartialMelee,
		Cost:       "10 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     4,
		Properties: []WeaponProperty{PropertyVersatile},
	},
	Flail: {
		ID:         Flail,
		Name:       "Flail",
		Category:   CategoryMartialMelee,
		Cost:       "10 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{},
	},
	Glaive: {
		ID:         Glaive,
		Name:       "Glaive",
		Category:   CategoryMartialMelee,
		Cost:       "20 gp",
		Damage:     []damage.Damage{{Dice: "1d10", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     6,
		Properties: []WeaponProperty{PropertyHeavy, PropertyReach, PropertyTwoHanded},
	},
	Greataxe: {
		ID:         Greataxe,
		Name:       "Greataxe",
		Category:   CategoryMartialMelee,
		Cost:       "30 gp",
		Damage:     []damage.Damage{{Dice: "1d12", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     7,
		Properties: []WeaponProperty{PropertyHeavy, PropertyTwoHanded},
	},
	Halberd: {
		ID:         Halberd,
		Name:       "Halberd",
		Category:   CategoryMartialMelee,
		Cost:       "20 gp",
		Damage:     []damage.Damage{{Dice: "1d10", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     6,
		Properties: []WeaponProperty{PropertyHeavy, PropertyReach, PropertyTwoHanded},
	},
	Lance: {
		ID:         Lance,
		Name:       "Lance",
		Category:   CategoryMartialMelee,
		Cost:       "10 gp",
		Damage:     []damage.Damage{{Dice: "1d12", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     6,
		Properties: []WeaponProperty{PropertyReach}, // Special: disadvantage when within 5 feet
	},
	Maul: {
		ID:         Maul,
		Name:       "Maul",
		Category:   CategoryMartialMelee,
		Cost:       "10 gp",
		Damage:     []damage.Damage{{Dice: "2d6", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     10,
		Properties: []WeaponProperty{PropertyHeavy, PropertyTwoHanded},
	},
	Morningstar: {
		ID:         Morningstar,
		Name:       "Morningstar",
		Category:   CategoryMartialMelee,
		Cost:       "15 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     4,
		Properties: []WeaponProperty{},
	},
	Pike: {
		ID:         Pike,
		Name:       "Pike",
		Category:   CategoryMartialMelee,
		Cost:       "5 gp",
		Damage:     []damage.Damage{{Dice: "1d10", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     18,
		Properties: []WeaponProperty{PropertyHeavy, PropertyReach, PropertyTwoHanded},
	},
	Scimitar: {
		ID:         Scimitar,
		Name:       "Scimitar",
		Category:   CategoryMartialMelee,
		Cost:       "25 gp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     3,
		Properties: []WeaponProperty{PropertyFinesse, PropertyLight},
	},
	Trident: {
		ID:         Trident,
		Name:       "Trident",
		Category:   CategoryMartialMelee,
		Cost:       "5 gp",
		Damage:     []damage.Damage{{Dice: "1d6", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     4,
		Properties: []WeaponProperty{PropertyThrown, PropertyVersatile},
		Range:      &Range{Normal: 20, Long: 60},
	},
	WarPick: {
		ID:         WarPick,
		Name:       "War Pick",
		Category:   CategoryMartialMelee,
		Cost:       "5 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{},
	},
	Warhammer: {
		ID:         Warhammer,
		Name:       "Warhammer",
		Category:   CategoryMartialMelee,
		Cost:       "15 gp",
		Damage:     []damage.Damage{{Dice: "1d8", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     2,
		Properties: []WeaponProperty{PropertyVersatile},
	},
	Whip: {
		ID:         Whip,
		Name:       "Whip",
		Category:   CategoryMartialMelee,
		Cost:       "2 gp",
		Damage:     []damage.Damage{{Dice: "1d4", Type: damage.Slashing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     3,
		Properties: []WeaponProperty{PropertyFinesse, PropertyReach},
	},
}

// SimpleRangedWeapons - fighter-accessible simple ranged weapons (for testing)
var SimpleRangedWeapons = map[WeaponID]Weapon{
	LightCrossbow: {
		ID:             LightCrossbow,
		Name:           "Light Crossbow",
		Category:       CategorySimpleRanged,
		Cost:           "25 gp",
		Damage:         []damage.Damage{{Dice: "1d8", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         5,
		Properties:     []WeaponProperty{PropertyAmmunition, PropertyLoading, PropertyTwoHanded},
		Range:          &Range{Normal: 80, Long: 320},
		AmmunitionType: ammunition.TypeBolts,
	},
	Shortbow: {
		ID:             Shortbow,
		Name:           "Shortbow",
		Category:       CategorySimpleRanged,
		Cost:           "25 gp",
		Damage:         []damage.Damage{{Dice: "1d6", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         2,
		Properties:     []WeaponProperty{PropertyAmmunition, PropertyTwoHanded},
		Range:          &Range{Normal: 80, Long: 320},
		AmmunitionType: ammunition.TypeArrows,
	},
	Dart: {
		ID:         Dart,
		Name:       "Dart",
		Category:   CategorySimpleRanged,
		Cost:       "5 cp",
		Damage:     []damage.Damage{{Dice: "1d4", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:     0.25,
		Properties: []WeaponProperty{PropertyFinesse, PropertyThrown},
		Range:      &Range{Normal: 20, Long: 60},
	},
	Sling: {
		ID:             Sling,
		Name:           "Sling",
		Category:       CategorySimpleRanged,
		Cost:           "1 sp",
		Damage:         []damage.Damage{{Dice: "1d4", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         0,
		Properties:     []WeaponProperty{PropertyAmmunition},
		Range:          &Range{Normal: 30, Long: 120},
		AmmunitionType: ammunition.TypeBullets,
	},
}

// MartialRangedWeapons - fighter-accessible martial ranged weapons (for testing)
var MartialRangedWeapons = map[WeaponID]Weapon{
	HeavyCrossbow: {
		ID:             HeavyCrossbow,
		Name:           "Heavy Crossbow",
		Category:       CategoryMartialRanged,
		Cost:           "50 gp",
		Damage:         []damage.Damage{{Dice: "1d10", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         18,
		Properties:     []WeaponProperty{PropertyAmmunition, PropertyHeavy, PropertyLoading, PropertyTwoHanded},
		Range:          &Range{Normal: 100, Long: 400},
		AmmunitionType: ammunition.TypeBolts,
	},
	Longbow: {
		ID:             Longbow,
		Name:           "Longbow",
		Category:       CategoryMartialRanged,
		Cost:           "50 gp",
		Damage:         []damage.Damage{{Dice: "1d8", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         2,
		Properties:     []WeaponProperty{PropertyAmmunition, PropertyHeavy, PropertyTwoHanded},
		Range:          &Range{Normal: 150, Long: 600},
		AmmunitionType: ammunition.TypeArrows,
	},
	Blowgun: {
		ID:             Blowgun,
		Name:           "Blowgun",
		Category:       CategoryMartialRanged,
		Cost:           "10 gp",
		Damage:         []damage.Damage{{Dice: "1d1", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         1,
		Properties:     []WeaponProperty{PropertyAmmunition, PropertyLoading},
		Range:          &Range{Normal: 25, Long: 100},
		AmmunitionType: ammunition.TypeNeedles,
	},
	HandCrossbow: {
		ID:             HandCrossbow,
		Name:           "Hand Crossbow",
		Category:       CategoryMartialRanged,
		Cost:           "75 gp",
		Damage:         []damage.Damage{{Dice: "1d6", Type: damage.Piercing, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}},
		Weight:         3,
		Properties:     []WeaponProperty{PropertyAmmunition, PropertyLight, PropertyLoading},
		Range:          &Range{Normal: 30, Long: 120},
		AmmunitionType: ammunition.TypeBolts,
	},
}

// SpecialWeapons contains special weapon types like unarmed strike
var SpecialWeapons = map[WeaponID]Weapon{
	UnarmedStrike: {
		ID:         UnarmedStrike,
		Name:       "Unarmed Strike",
		Category:   CategorySimpleMelee,
		Damage:     []damage.Damage{{Dice: "1d1", Type: damage.Bludgeoning, Properties: []damage.Property{damage.AddsAttackAbilityModifier}}}, // Base: always 1, plus ability modifier. Monks upgrade via Martial Arts.
		Weight:     0,
		Properties: []WeaponProperty{},
	},
}

// All combines all weapon maps for easy lookup
var All = make(map[WeaponID]Weapon)

func init() {
	// Populate the All map
	for id, w := range SimpleMeleeWeapons {
		All[id] = w
	}
	for id, w := range MartialMeleeWeapons {
		All[id] = w
	}
	for id, w := range SimpleRangedWeapons {
		All[id] = w
	}
	for id, w := range MartialRangedWeapons {
		All[id] = w
	}
	for id, w := range SpecialWeapons {
		All[id] = w
	}
}

// GetByID returns a weapon by its ID
func GetByID(id WeaponID) (Weapon, error) {
	w, ok := All[id]
	if !ok {
		validWeapons := make([]string, 0, len(All))
		for k := range All {
			validWeapons = append(validWeapons, k)
		}
		return Weapon{}, rpgerr.New(rpgerr.CodeInvalidArgument, "invalid weapon",
			rpgerr.WithMeta("provided", id),
			rpgerr.WithMeta("valid_options", validWeapons))
	}
	return w, nil
}

// weaponOrder is the authoritative presentation order for the weapon registry.
// Keep it aligned with the source registry groups above; All remains the ID lookup index.
var weaponOrder = []WeaponID{
	Club, Dagger, Handaxe, Javelin, Greatclub, LightHammer, Mace, Quarterstaff, Sickle, Spear,
	Greatsword, Longsword, Rapier, Shortsword, Battleaxe, Flail, Glaive, Greataxe, Halberd, Lance,
	Maul, Morningstar, Pike, Scimitar, Trident, WarPick, Warhammer, Whip,
	LightCrossbow, Shortbow, Dart, Sling,
	HeavyCrossbow, Longbow, Blowgun, HandCrossbow,
	UnarmedStrike,
}

// GetByCategory returns all equippable weapons in their registry order.
// Special weapons like UnarmedStrike are excluded since they are not equippable.
func GetByCategory(cat WeaponCategory) []Weapon {
	var result []Weapon
	for _, id := range weaponOrder {
		w := All[id]
		if w.Category == cat && !isSpecialWeapon(w.ID) {
			result = append(result, w)
		}
	}
	return result
}

// isSpecialWeapon returns true for weapons that should not appear in equipment selection lists.
func isSpecialWeapon(id WeaponID) bool {
	_, ok := SpecialWeapons[id]
	return ok
}

// GetSimpleWeapons returns all simple weapons
func GetSimpleWeapons() []Weapon {
	var result []Weapon
	result = append(result, GetByCategory(CategorySimpleMelee)...)
	result = append(result, GetByCategory(CategorySimpleRanged)...)
	return result
}

// GetMartialWeapons returns all martial weapons
func GetMartialWeapons() []Weapon {
	var result []Weapon
	result = append(result, GetByCategory(CategoryMartialMelee)...)
	result = append(result, GetByCategory(CategoryMartialRanged)...)
	return result
}

// IsMonkWeapon reports whether the weapon with this id is a monk weapon: a
// shortsword, or a simple melee weapon that is neither Heavy nor Two-Handed.
// An unarmed strike is not a weapon here, though Martial Arts also covers it;
// an id this package does not know is not a monk weapon.
func IsMonkWeapon(id WeaponID) bool {
	switch id {
	case Shortsword:
		// A name, not a property: the rule itself names this one weapon
		// ("shortswords and any simple melee weapons...").
		return true
	case UnarmedStrike:
		return false
	}
	weapon, err := GetByID(id)
	if err != nil {
		return false
	}
	return weapon.Category == CategorySimpleMelee &&
		!weapon.HasProperty(PropertyHeavy) &&
		!weapon.HasProperty(PropertyTwoHanded)
}
