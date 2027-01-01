// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package classes

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// GetSubclassGrants returns every grant a subclass gives, each at the class
// level it arrives at, in the same [Grant] shape a class's rows use. A
// subclass with no rows returns nil: what a subclass brings comes only from
// its rows, and one with none brings nothing advancement can apply.
//
// Rows today: the Champion's Improved Critical at fighter level 3, given as
// the improved_critical status with crit_from 19; the Berserker's Frenzy at
// barbarian level 3, a feature whose description gives the frenzied status
// (rpg-project#2014); the cleric domains' level 1 rows: the Light and
// Tempest domains' reaction (its feature, its status recorded from that
// feature, and the pool it spends, [GetPoolsForClassAndSubclass]), the
// Trickery domain's Blessing of the Trickster, and the heavy armour and
// martial weapons of the Life, Nature, Tempest and War domains (and the
// Death domain's martial weapons, a domain not offered) (rpg-project#2083),
// with the Life domain's Disciple of Life and the War domain's War Priest
// (rpg-project#2084); the Draconic Bloodline's level 1 row, giving
// draconic_resilience and the dragon_ancestor mark, which creation gives
// from the row; and the Way of the Open Hand's
// open_hand_technique at monk level 3, a mark until an attack can say it
// came from Flurry of Blows (rpg-project#2056); and the Assassin's row at
// rogue level 3: Bonus Proficiencies as the disguise kit and the poisoner's
// kit, which Advance applies, and Assassinate, a mark until its tools exist
// (rpg-project#2065); and the College of Lore's row at bard 3, Cutting
// Words, a mark (rpg-project#1949). A cleric domain's spells, always
// prepared, are its rows at cleric 1, 3, 5, 7 and 9 ([domainSpellRows]),
// after its other rows at a level. What a subclass ASKS (a domain's bonus
// skill, a college's three skills) is not a grant: it is the subclass's
// requirement row (choices.GetSubclassRequirementsGainedAtLevel).
func GetSubclassGrants(sub Subclass) []Grant {
	return append(subclassRows(sub), domainSpellRows(sub)...)
}

// subclassRows is sub's rows but its domain spells ([domainSpellRows]).
func subclassRows(sub Subclass) []Grant {
	switch sub {
	case Champion:
		return getChampionGrants()
	case Berserker:
		// Frenzy takes no config: its charges are the rage charges and its
		// bonus is read from the barbarian's level, as Rage's are.
		return []Grant{{Level: 3, Features: []FeatureRef{{Ref: refs.Features.Frenzy().String()}}}}
	case LifeDomain:
		// Disciple of Life, a mark a cast reads by its id.
		return []Grant{{Level: 1, ArmorProficiencies: []proficiencies.Armor{proficiencies.ArmorHeavy},
			Statuses: []StatusRef{{ID: refs.Statuses.DiscipleOfLife().ID}}}}
	case NatureDomain:
		return []Grant{{Level: 1, ArmorProficiencies: []proficiencies.Armor{proficiencies.ArmorHeavy}}}
	case WarDomain:
		// War Priest, a mark that says it does not play yet.
		return []Grant{{Level: 1, ArmorProficiencies: []proficiencies.Armor{proficiencies.ArmorHeavy},
			WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponMartial},
			Statuses:            []StatusRef{{ID: refs.Statuses.WarPriest().ID}}}}
	case DeathDomain:
		return []Grant{{Level: 1, WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponMartial}}}
	case LightDomain:
		return []Grant{{
			Level:    1,
			Features: []FeatureRef{{Ref: refs.Features.WardingFlare().String()}},
			Statuses: []StatusRef{{ID: refs.Features.WardingFlare().ID, From: refs.Features.WardingFlare()}},
			Pools:    []PoolRef{domainReactionUses("warding_flare")},
		}}
	case TempestDomain:
		// No save DC on the status: Wrath reads its holder's own from the
		// event.
		return []Grant{{
			Level:               1,
			ArmorProficiencies:  []proficiencies.Armor{proficiencies.ArmorHeavy},
			WeaponProficiencies: []proficiencies.Weapon{proficiencies.WeaponMartial},
			Features:            []FeatureRef{{Ref: refs.Features.WrathOfTheStorm().String()}},
			Statuses:            []StatusRef{{ID: refs.Features.WrathOfTheStorm().ID, From: refs.Features.WrathOfTheStorm()}},
			Pools:               []PoolRef{domainReactionUses("wrath_of_the_storm")},
		}}
	case TrickeryDomain:
		// Blessing of the Trickster, said and not yet in play.
		return []Grant{{Level: 1, Features: []FeatureRef{{Ref: refs.Features.BlessingOfTheTrickster().String()}}}}
	case DraconicBloodline:
		// Draconic Resilience, and Dragon Ancestor, a mark that says it does
		// not play yet: its pick is a dragon type.
		return []Grant{{Level: 1, Statuses: []StatusRef{
			{ID: refs.Statuses.DraconicResilience().ID}, {ID: refs.Statuses.DragonAncestor().ID},
		}}}
	case OpenHand:
		// Open Hand Technique, a mark with no effects: what it does rides
		// the hits of Flurry of Blows, and no attack says yet that it is one.
		return []Grant{{Level: 3, Statuses: []StatusRef{{ID: refs.Statuses.OpenHandTechnique().ID}}}}
	case Assassin:
		// Bonus Proficiencies is the disguise kit and the poisoner's kit,
		// which Advance applies (rpg-project#2068); a kit already held is
		// held once, and 2014's "choose another" is not offered
		// (rpg-project#2077). Assassinate is a mark that says it does not
		// play yet.
		return []Grant{{
			Level:             3,
			ToolProficiencies: []proficiencies.Tool{proficiencies.ToolDisguiseKit, proficiencies.ToolPoisoner},
			Statuses:          []StatusRef{{ID: refs.Statuses.Assassinate().ID}},
		}}
	case Lore:
		// The College of Lore at bard 3: Cutting Words, a mark that says it
		// does not play yet. Its Bonus Proficiencies is a question, the
		// college's requirement row's (choices, rpg-project#1949).
		return []Grant{{Level: 3, Statuses: []StatusRef{{ID: refs.Statuses.CuttingWords().ID}}}}
	default:
		return nil
	}
}

// domainReactionUses is the pool of a cleric domain's reaction, called key
// (the Light domain's Warding Flare, the Tempest domain's Wrath of the
// Storm): as many uses as the Wisdom modifier, at least 1, and a long rest
// fills all of them. A short rest has no line.
func domainReactionUses(key coreResources.ResourceKey) PoolRef {
	return PoolRef{
		Key:     key,
		Size:    pools.Amount{From: NumberWisdomModifierAtLeast1},
		Refills: []pools.Refill{{On: onLongRest, Fill: pools.Amount{All: true}}},
	}
}

// getChampionGrants is the Champion's rows: Improved Critical at fighter
// level 3, its holder's attacks critical on a 19 or 20.
func getChampionGrants() []Grant {
	return []Grant{{
		Level: 3,
		Statuses: []StatusRef{{
			ID:   refs.Statuses.ImprovedCritical().ID,
			With: map[string]any{"crit_from": 19},
		}},
	}}
}

// GetSubclassGrantsGainedAtLevel returns only the grants a subclass gives AT
// classLevel — the ones whose Level is exactly that class level — the way
// [GetGrantsGainedAtLevel] answers it for a class. classLevel is the level in
// the subclass's class, never the character level.
//
// Returns an empty slice for a level the subclass gives nothing at, and nil
// for a subclass with no rows at all.
func GetSubclassGrantsGainedAtLevel(sub Subclass, classLevel int) []Grant {
	all := GetSubclassGrants(sub)
	if all == nil {
		return nil
	}
	result := make([]Grant, 0)
	for _, grant := range all {
		if grant.Level == classLevel {
			result = append(result, grant)
		}
	}
	return result
}

// domainSpellRows is a cleric domain's spells as its rows: each pair of
// domain spells at cleric 1, 3, 5, 7 and 9, of spell level 1 to 5, and the
// Light domain's light cantrip at 1, after its spells. A subclass with no
// domain spells has none.
func domainSpellRows(sub Subclass) []Grant {
	var table [5][2]string
	var cantrip string
	switch sub {
	case LifeDomain:
		table = [5][2]string{{"bless", "cure-wounds"}, {"lesser-restoration", "spiritual-weapon"},
			{"beacon-of-hope", "revivify"}, {"death-ward", "guardian-of-faith"}, {"mass-cure-wounds", "raise-dead"}}
	case LightDomain:
		// Light remains non-executable until objects can be targeted and illuminated.
		table = [5][2]string{{"burning-hands", "faerie-fire"}, {"flaming-sphere", "scorching-ray"},
			{"daylight", "fireball"}, {"guardian-of-faith", "wall-of-fire"}, {"flame-strike", "scrying"}}
		cantrip = "light"
	case NatureDomain:
		table = [5][2]string{{"animal-friendship", "speak-with-animals"}, {"barkskin", "spike-growth"},
			{"plant-growth", "wind-wall"}, {"dominate-beast", "grasping-vine"}, {"insect-plague", "tree-stride"}}
	case TempestDomain:
		table = [5][2]string{{"fog-cloud", "thunderwave"}, {"gust-of-wind", "shatter"},
			{"call-lightning", "sleet-storm"}, {"control-water", "ice-storm"}, {"destructive-wave", "insect-plague"}}
	case TrickeryDomain:
		table = [5][2]string{{"charm-person", "disguise-self"}, {"mirror-image", "pass-without-trace"},
			{"blink", "dispel-magic"}, {"dimension-door", "polymorph"}, {"dominate-person", "modify-memory"}}
	case WarDomain:
		table = [5][2]string{{"divine-favor", "shield-of-faith"}, {"magic-weapon", "spiritual-weapon"},
			{"crusaders-mantle", "spirit-guardians"}, {"freedom-of-movement", "stoneskin"}, {"flame-strike", "hold-monster"}}
	case KnowledgeDomain:
		table = [5][2]string{{"command", "identify"}, {"augury", "suggestion"},
			{"nondetection", "speak-with-dead"}, {"arcane-eye", "confusion"}, {"legend-lore", "scrying"}}
	case DeathDomain:
		table = [5][2]string{{"false-life", "ray-of-sickness"}, {"blindness-deafness", "ray-of-enfeeblement"},
			{"animate-dead", "vampiric-touch"}, {"blight", "death-ward"}, {"antilife-shell", "cloudkill"}}
	default:
		return nil
	}
	rows := make([]Grant, 0, len(table))
	for i, pair := range table {
		row := Grant{Level: 2*i + 1}
		for _, sp := range pair {
			row.Spells = append(row.Spells, spellRefOf(sp, i+1))
		}
		if i == 0 && cantrip != "" {
			row.Spells = append(row.Spells, spellRefOf(cantrip, 0))
		}
		rows = append(rows, row)
	}
	return rows
}

// spellRefOf is sp as a grant row names it, at spellLevel (0 a cantrip).
func spellRefOf(sp string, spellLevel int) SpellRef {
	ref := core.Ref{Module: refs.Module, Type: refs.TypeSpells, ID: core.ID(sp)}
	return SpellRef{Ref: ref.String(), SpellLevel: spellLevel}
}
