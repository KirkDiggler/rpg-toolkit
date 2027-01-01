//nolint:dupl // Namespace pattern intentional for IDE discoverability
package refs

import "github.com/KirkDiggler/rpg-toolkit/core"

// Statuses provides type-safe, discoverable refs for the rulebook's
// statuses: "dnd5e:statuses:<id>", the same ref status.RefOf(id) makes
// (status.RefModule and status.RefType are this package's Module and
// TypeStatuses). A status's id is its ref's ID. A monster's trait is a
// status like any other.
//
// Every entry names a status the rulebook plays. A 5e condition with no
// status yet has no ref here: adding the status brings its ref.
//
// Use IDE autocomplete: refs.Statuses.<tab>. Methods return singleton
// pointers, so identity comparison works (ref == refs.Statuses.Raging()).
var Statuses = statusesNS{}

type statusesNS struct{}

// statusRef is the singleton ref of the status id.
func statusRef(id core.ID) *core.Ref { return &core.Ref{Module: Module, Type: TypeStatuses, ID: id} }

var (
	statusRaging                           = statusRef("raging")
	statusFrenzied                         = statusRef("frenzied")
	statusBrutalCritical                   = statusRef("brutal_critical")
	statusRecklessAttack                   = statusRef("reckless_attack")
	statusDangerSense                      = statusRef("danger_sense")
	statusDraconicResilience               = statusRef("draconic_resilience")
	statusDwarvenToughness                 = statusRef("dwarven_toughness")
	statusUnarmoredDefense                 = statusRef("unarmored_defense")
	statusUnarmoredMovement                = statusRef("unarmored_movement")
	statusImprovedCritical                 = statusRef("improved_critical")
	statusMartialArts                      = statusRef("martial_arts")
	statusOpenHandTechnique                = statusRef("open_hand_technique")
	statusAssassinate                      = statusRef("assassinate")
	statusWarPriest                        = statusRef("war_priest")
	statusJackOfAllTrades                  = statusRef("jack_of_all_trades")
	statusSongOfRest                       = statusRef("song_of_rest")
	statusLoreBonusProficiencies           = statusRef("lore_bonus_proficiencies")
	statusCuttingWords                     = statusRef("cutting_words")
	statusDiscipleOfLife                   = statusRef("disciple_of_life")
	statusDragonAncestor                   = statusRef("dragon_ancestor")
	statusSneakAttack                      = statusRef("sneak_attack")
	statusFightingStyleArchery             = statusRef("fighting_style_archery")
	statusFightingStyleDefense             = statusRef("fighting_style_defense")
	statusFightingStyleDueling             = statusRef("fighting_style_dueling")
	statusFightingStyleGreatWeaponFighting = statusRef("fighting_style_great_weapon_fighting")
	statusFightingStyleProtection          = statusRef("fighting_style_protection")
	statusFightingStyleTwoWeaponFighting   = statusRef("fighting_style_two_weapon_fighting")
	statusDodging                          = statusRef("dodging")
	statusDisengaging                      = statusRef("disengaging")
	statusSurprised                        = statusRef("surprised")
	statusYetToAct                         = statusRef("yet_to_act")
	statusHidden                           = statusRef("hidden")
	statusHelped                           = statusRef("helped")
	statusInspired                         = statusRef("inspired")
	statusTrueStrike                       = statusRef("true_strike")
	statusViciousMockery                   = statusRef("vicious_mockery")
	statusBaned                            = statusRef("baned")
	statusBlessed                          = statusRef("blessed")
	statusBladeWard                        = statusRef("blade_ward")
	statusCommanded                        = statusRef("commanded")
	statusGuided                           = statusRef("guided")
	statusResistance                       = statusRef("resistance")
	statusSanctuary                        = statusRef("sanctuary")
	statusSanctuaryImmune                  = statusRef("sanctuary_immune")
	statusOpportunityAttack                = statusRef("opportunity_attack")
	statusGuidingBolt                      = statusRef("guiding_bolt")
	statusShieldOfFaith                    = statusRef("shield_of_faith")
	statusDivineFavor                      = statusRef("divine_favor")
	statusFaerieFire                       = statusRef("faerie_fire")
	statusShillelagh                       = statusRef("shillelagh")
	statusBlinded                          = statusRef("blinded")
	statusPoisoned                         = statusRef("poisoned")
	statusExhaustion                       = statusRef("exhaustion")
	statusProne                            = statusRef("prone")
	statusImmunity                         = statusRef("immunity")
	statusVulnerability                    = statusRef("vulnerability")
	statusPackTactics                      = statusRef("pack_tactics")
	statusUndeadFortitude                  = statusRef("undead_fortitude")
	statusNimbleEscape                     = statusRef("nimble_escape")
)

// Raging is the ref of the raging status: the barbarian's rage.
func (n statusesNS) Raging() *core.Ref { return statusRaging }

// Frenzied is the ref of the frenzied status: the Berserker's frenzy,
// held with the rage it gave.
func (n statusesNS) Frenzied() *core.Ref { return statusFrenzied }

// BrutalCritical is the ref of the brutal_critical status: the barbarian's extra critical die.
func (n statusesNS) BrutalCritical() *core.Ref { return statusBrutalCritical }

// RecklessAttack is the ref of the reckless_attack status: Reckless Attack's advantage and exposure.
func (n statusesNS) RecklessAttack() *core.Ref { return statusRecklessAttack }

// DangerSense is the ref of the danger_sense status: the barbarian's advantage on Dexterity saves against a creature she sees.
func (n statusesNS) DangerSense() *core.Ref { return statusDangerSense }

// DraconicResilience is the ref of the draconic_resilience status: the Draconic Bloodline sorcerer's unarmored armor class and raised hit point maximum.
func (n statusesNS) DraconicResilience() *core.Ref { return statusDraconicResilience }

// DwarvenToughness is the ref of the dwarven_toughness status: the Hill Dwarf's hit point maximum raised by 1 a level.
func (n statusesNS) DwarvenToughness() *core.Ref { return statusDwarvenToughness }

// UnarmoredDefense is the ref of the unarmored_defense status: Unarmored Defense's armor class.
func (n statusesNS) UnarmoredDefense() *core.Ref { return statusUnarmoredDefense }

// UnarmoredMovement is the ref of the unarmored_movement status: the monk's
// added speed while unarmored.
func (n statusesNS) UnarmoredMovement() *core.Ref { return statusUnarmoredMovement }

// ImprovedCritical is the ref of the improved_critical status: the champion's widened critical range.
func (n statusesNS) ImprovedCritical() *core.Ref { return statusImprovedCritical }

// MartialArts is the ref of the martial_arts status: the monk's Martial Arts.
func (n statusesNS) MartialArts() *core.Ref { return statusMartialArts }

// OpenHandTechnique is the ref of the open_hand_technique status: the Way of the Open Hand monk's technique on the hits of Flurry of Blows.
func (n statusesNS) OpenHandTechnique() *core.Ref { return statusOpenHandTechnique }

// Assassinate is the ref of the assassinate status: the Assassin rogue's
// Assassinate, at rogue 3.
func (n statusesNS) Assassinate() *core.Ref { return statusAssassinate }

// WarPriest is the ref of the war_priest status: the War Domain cleric's
// War Priest, at cleric 1.
func (n statusesNS) WarPriest() *core.Ref { return statusWarPriest }

// JackOfAllTrades is the ref of the jack_of_all_trades status: the bard's
// level 2 Jack of All Trades, a mark until a check reads it.
func (n statusesNS) JackOfAllTrades() *core.Ref { return statusJackOfAllTrades }

// SongOfRest is the ref of the song_of_rest status: the bard's level 2 Song
// of Rest, a mark until a short rest spends hit dice.
func (n statusesNS) SongOfRest() *core.Ref { return statusSongOfRest }

// LoreBonusProficiencies is the ref of the lore_bonus_proficiencies status:
// the College of Lore's three skills at bard 3, a mark until the question
// can follow the college chosen at the same level.
func (n statusesNS) LoreBonusProficiencies() *core.Ref { return statusLoreBonusProficiencies }

// CuttingWords is the ref of the cutting_words status: the College of
// Lore's Cutting Words at bard 3, a mark until an offer can answer another
// creature's roll.
func (n statusesNS) CuttingWords() *core.Ref { return statusCuttingWords }

// DiscipleOfLife is the ref of the disciple_of_life status: the Life Domain
// cleric's Disciple of Life, at cleric 1.
func (n statusesNS) DiscipleOfLife() *core.Ref { return statusDiscipleOfLife }

// DragonAncestor is the ref of the dragon_ancestor status: the Draconic
// Bloodline sorcerer's Dragon Ancestor, at sorcerer 1.
func (n statusesNS) DragonAncestor() *core.Ref { return statusDragonAncestor }

// SneakAttack is the ref of the sneak_attack status: the rogue's Sneak Attack.
func (n statusesNS) SneakAttack() *core.Ref { return statusSneakAttack }

// FightingStyleArchery is the ref of the fighting_style_archery status: the Archery fighting style.
func (n statusesNS) FightingStyleArchery() *core.Ref { return statusFightingStyleArchery }

// FightingStyleDefense is the ref of the fighting_style_defense status: the Defense fighting style.
func (n statusesNS) FightingStyleDefense() *core.Ref { return statusFightingStyleDefense }

// FightingStyleDueling is the ref of the fighting_style_dueling status: the Dueling fighting style.
func (n statusesNS) FightingStyleDueling() *core.Ref { return statusFightingStyleDueling }

// FightingStyleGreatWeaponFighting is the ref of the fighting_style_great_weapon_fighting status: the Great Weapon Fighting style.
func (n statusesNS) FightingStyleGreatWeaponFighting() *core.Ref {
	return statusFightingStyleGreatWeaponFighting
}

// FightingStyleProtection is the ref of the fighting_style_protection status: the Protection fighting style.
func (n statusesNS) FightingStyleProtection() *core.Ref { return statusFightingStyleProtection }

// FightingStyleTwoWeaponFighting is the ref of the fighting_style_two_weapon_fighting status: the Two-Weapon Fighting style.
func (n statusesNS) FightingStyleTwoWeaponFighting() *core.Ref {
	return statusFightingStyleTwoWeaponFighting
}

// Dodging is the ref of the dodging status: the Dodge action, to the start of the holder's next turn.
func (n statusesNS) Dodging() *core.Ref { return statusDodging }

// Disengaging is the ref of the disengaging status: the Disengage action, to the end of the holder's turn.
func (n statusesNS) Disengaging() *core.Ref { return statusDisengaging }

// Surprised is the ref of the surprised status: a creature a fight surprised,
// which cannot move or act until its first turn in it ends.
func (n statusesNS) Surprised() *core.Ref { return statusSurprised }

// YetToAct is the ref of the yet_to_act status: a creature in a fight whose
// first turn in it has not started.
func (n statusesNS) YetToAct() *core.Ref { return statusYetToAct }

// Hidden is the ref of the hidden status: a successful Hide.
func (n statusesNS) Hidden() *core.Ref { return statusHidden }

// Helped is the ref of the helped status: the Help an ally receives.
func (n statusesNS) Helped() *core.Ref { return statusHelped }

// Inspired is the ref of the inspired status: the Bardic Inspiration die an ally holds.
func (n statusesNS) Inspired() *core.Ref { return statusInspired }

// TrueStrike is the ref of the true_strike status: True Strike on its caster, keyed to its target.
func (n statusesNS) TrueStrike() *core.Ref { return statusTrueStrike }

// ViciousMockery is the ref of the vicious_mockery status: Vicious Mockery's disadvantage on the creature that failed its save.
func (n statusesNS) ViciousMockery() *core.Ref { return statusViciousMockery }

// Baned is the ref of the baned status: Bane's penalty.
func (n statusesNS) Baned() *core.Ref { return statusBaned }

// Blessed is the ref of the blessed status: Bless's bonus.
func (n statusesNS) Blessed() *core.Ref { return statusBlessed }

// BladeWard is the ref of the blade_ward status: Blade Ward's resistance on its caster.
func (n statusesNS) BladeWard() *core.Ref { return statusBladeWard }

// Commanded is the ref of the commanded status: Command's compulsion on the creature that failed its save.
func (n statusesNS) Commanded() *core.Ref { return statusCommanded }

// Guided is the ref of the guided status: the d4 Guidance leaves for one ability check.
func (n statusesNS) Guided() *core.Ref { return statusGuided }

// Resistance is the ref of the resistance status: the d4 Resistance leaves for one saving throw.
func (n statusesNS) Resistance() *core.Ref { return statusResistance }

// Sanctuary is the ref of the sanctuary status: Sanctuary's ward.
func (n statusesNS) Sanctuary() *core.Ref { return statusSanctuary }

// SanctuaryImmune is the ref of the sanctuary_immune status: the cooldown Sanctuary leaves on its recipient.
func (n statusesNS) SanctuaryImmune() *core.Ref { return statusSanctuaryImmune }

// OpportunityAttack is the ref of the opportunity_attack status: the opportunity attack a combatant holds.
func (n statusesNS) OpportunityAttack() *core.Ref { return statusOpportunityAttack }

// GuidingBolt is the ref of the guiding_bolt status: Guiding Bolt's light, spent by the next attack roll.
func (n statusesNS) GuidingBolt() *core.Ref { return statusGuidingBolt }

// ShieldOfFaith is the ref of the shield_of_faith status: Shield of Faith's armor class.
func (n statusesNS) ShieldOfFaith() *core.Ref { return statusShieldOfFaith }

// DivineFavor is the ref of the divine_favor status: Divine Favor's radiant weapon damage.
func (n statusesNS) DivineFavor() *core.Ref { return statusDivineFavor }

// FaerieFire is the ref of the faerie_fire status: Faerie Fire's outline.
func (n statusesNS) FaerieFire() *core.Ref { return statusFaerieFire }

// Shillelagh is the ref of the shillelagh status: Shillelagh's held-weapon enchantment.
func (n statusesNS) Shillelagh() *core.Ref { return statusShillelagh }

// Blinded is the ref of the blinded status: the blinded condition.
func (n statusesNS) Blinded() *core.Ref { return statusBlinded }

// Poisoned is the ref of the poisoned status: the poisoned condition.
func (n statusesNS) Poisoned() *core.Ref { return statusPoisoned }

// Exhaustion is the ref of the exhaustion status: the exhaustion condition,
// one status that carries its level.
func (n statusesNS) Exhaustion() *core.Ref { return statusExhaustion }

// Prone is the ref of the prone status: the prone condition.
func (n statusesNS) Prone() *core.Ref { return statusProne }

// Immunity is the ref of the immunity status: a monster's damage immunity.
func (n statusesNS) Immunity() *core.Ref { return statusImmunity }

// Vulnerability is the ref of the vulnerability status: a monster's damage vulnerability.
func (n statusesNS) Vulnerability() *core.Ref { return statusVulnerability }

// PackTactics is the ref of the pack_tactics status: a monster's Pack Tactics.
func (n statusesNS) PackTactics() *core.Ref { return statusPackTactics }

// UndeadFortitude is the ref of the undead_fortitude status: a monster's Undead Fortitude.
func (n statusesNS) UndeadFortitude() *core.Ref { return statusUndeadFortitude }

// NimbleEscape is the ref of the nimble_escape status: a monster's Nimble Escape: Disengage as a bonus action.
func (n statusesNS) NimbleEscape() *core.Ref { return statusNimbleEscape }
