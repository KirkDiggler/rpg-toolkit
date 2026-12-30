// Package refs provides discoverable, type-safe references for D&D 5e content.
//
// Usage:
//
//	import "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
//
//	// Type refs.<tab> to discover namespaces: Features, Statuses, Classes, etc.
//	// Type refs.Features.<tab> to discover features: Rage, SecondWind, etc.
//
//	source := refs.Features.Rage()        // *core.Ref for the Rage feature
//	held := refs.Statuses.Raging()        // *core.Ref for the raging status
//	class := refs.Classes.Barbarian()     // *core.Ref for the Barbarian class
//
// This package is a leaf package - it only imports core to ensure all other
// dnd5e packages can import it without cycles.
package refs

import "github.com/KirkDiggler/rpg-toolkit/core"

// Module is the module identifier for D&D 5e content
const Module core.Module = "dnd5e"

// Type constants for different content categories
const (
	TypeFeatures        core.Type = "features"
	TypeStatuses        core.Type = "statuses"
	TypeClasses         core.Type = "classes"
	TypeSubclasses      core.Type = "subclasses"
	TypeFightingStyles  core.Type = "fighting_styles"
	TypeRaces           core.Type = "races"
	TypeWeapons         core.Type = "weapons"
	TypeSpells          core.Type = "spells"
	TypeEquipment       core.Type = "equipment"
	TypeAbilities       core.Type = "abilities"
	TypeSkills          core.Type = "skills"
	TypeBackgrounds     core.Type = "backgrounds"
	TypeLanguages       core.Type = "languages"
	TypeDamageTypes     core.Type = "damage_types"
	TypeTools           core.Type = "tools"
	TypeArmor           core.Type = "armor"
	TypeMonsters        core.Type = "monsters"
	TypeNPCs            core.Type = "npcs"
	TypeCombatAbilities core.Type = "combat_abilities"
	TypeActions         core.Type = "actions"
	TypeRules           core.Type = "rules"

	// TypeResources names a character-owned pool no feature reports, by its
	// resource key ("dnd5e:resources:spell_slots_1"). A pool a feature
	// reports is named by that feature's ref instead.
	TypeResources core.Type = "resources"
)
