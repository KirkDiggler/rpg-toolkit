// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package spells

import (
	"encoding/json"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/core"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/healing"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// fogCloudTold is the words a creature is told on entering and leaving a
// Fog Cloud's place.
const fogCloudTold = "In Fog"

// BaneRangeFeet is how far a caster may point Bane (PHB p.216).
const BaneRangeFeet = 30

// BaneTurnEnds is the ten subsequent caster turn ends in Bane's one-minute duration.
const BaneTurnEnds = 10

// TrueStrikeRangeFeet is how far a caster may point True Strike (PHB p.283).
const TrueStrikeRangeFeet = 30

// BladeWardRangeFeet is Blade Ward's reach. The spell is Range: Self and
// touches nobody, but CastProfile.Validate requires a positive range because
// the range is what a UI draws, so this is the caster's own square.
const BladeWardRangeFeet = 5

// BladeWardTurnEnds is how many of the caster's own turn ends the ward
// survives: the end of the turn it was traced on, and the end of the next one.
//
// Two, and the first one is the reason -- the same arithmetic that makes
// TrueStrikeTurnEnds two. A cantrip costs an action, so Blade Ward is always
// cast DURING the caster's turn, and the very next turn end on the bus is that
// same turn's. Ending there would mean the ward never survived to see a swing.
//
// Counted on the condition rather than anchored to a round, because a
// TurnEndEvent may carry no round at all and Round 0 means "unknown" rather
// than "round zero" -- see conditions/raging.go, which paid for that once.
const BladeWardTurnEnds = 2

// bladeWardParameters is the ward's clock, declared by content and read by the
// condition factory. Duration is the spell's to state, not the factory's to
// default.
var bladeWardParameters = json.RawMessage(`{"turn_ends":2}`)

// ViciousMockeryRangeFeet is how far a caster may point Vicious Mockery
// (PHB p.285).
const ViciousMockeryRangeFeet = 60

// ViciousMockeryDamage is the psychic damage a failed save against Vicious
// Mockery takes at levels 1–4.
const ViciousMockeryDamage = "1d4"

// ThunderclapRadiusFeet is how far Thunderclap's burst reaches from the caster.
//
// It is the spell's RANGE and its AREA at once, which is why one constant fills
// both fields of the profile: the burst is centred on the caster, so how far it
// reaches and how far it can be aimed are the same number.
const ThunderclapRadiusFeet = 5

// ThunderclapDamage is the thunder damage a failed save takes at levels 1-4.
//
// Unscaled, as Sacred Flame ships unscaled: nothing in the cast path reads a
// character level, and higher-level scaling is out of this slice (see the note
// on cantrip damage above).
const ThunderclapDamage = "1d6"

// ThunderwaveCubeFeet is the edge of Thunderwave's cube, and its range.
//
// One constant fills both fields for Thunderclap's reason: the cube
// originates from the caster, so how far it reaches and how far it can be
// aimed are the same number. The cube is anchored on the caster's own edge
// rather than centred on them ([actions.AreaOriginCasterEdge]), so it extends
// this far AWAY and the caster never stands in their own wave.
const ThunderwaveCubeFeet = 15

// ThunderwaveDamage is the thunder damage a failed save takes when Thunderwave
// is cast from a first-level slot.
//
// Unscaled by slot level, as every cantrip here ships unscaled: nothing in the
// cast path reads the slot a cast was paid from, and upcasting is out of this
// slice.
const ThunderwaveDamage = "2d8"

// DissonantWhispersRangeFeet is how far a caster may point Dissonant Whispers.
// Sixty feet, the same reach as Vicious Mockery: the bard is whispering into
// one mind, not filling a room.
const DissonantWhispersRangeFeet = 60

// DissonantWhispersDamage is the psychic damage the whisper deals. A made save
// takes half of it, rounded down, which is what the gate's Half means.
const DissonantWhispersDamage = "3d6"

// ThunderwavePushCells is how far a failed save is shoved: ten feet, two cells.
//
// Cells rather than feet because it is a MOVE budget, and the thing that walks
// it counts cells. The footprint beside it is in feet because it is a shape
// content authors against no grid at all — the two units are the two questions.
const ThunderwavePushCells = 2

// CommandRangeFeet is how far a caster may point Command: sixty feet, the same
// reach as the two whispers. A word carries as far as a taunt does.
const CommandRangeFeet = 60

// CommandTurnEnds is how long the compulsion lasts, in the COMMANDED
// creature's own turn ends.
//
// One, and the reason is the opposite of True Strike's two. The spell says
// "on its next turn", and the condition lands on somebody whose turn has not
// begun — so the first turn end it will ever see with its own subject id is
// the end of the turn the word was meant for. A second count would carry the
// compulsion into a turn the spell never bought.
const CommandTurnEnds = 1

// The three words this slice ships, as the ids the request sends back and the
// Commanded condition stores. Constants because the layer that drives a
// compelled turn switches on them, and a string typed twice is a word that
// silently stops being obeyed.
const (
	// CommandWordApproach walks the creature to the caster and stops it there.
	CommandWordApproach = "approach"

	// CommandWordFlee walks the creature as far from the caster as its legs
	// carry it.
	CommandWordFlee = "flee"

	// CommandWordGrovel puts the creature prone and ends its turn.
	CommandWordGrovel = "grovel"
)

// commandedParameters is the compulsion's clock, the one parameter content can
// fill in: the caster and the word both arrive by binding.
//
// Derived from [CommandTurnEnds] rather than typed out a second time beside
// it, so the constant the rest of the module reads and the JSON the factory
// reads cannot drift apart.
var commandedParameters = json.RawMessage(`{"turn_ends":` + strconv.Itoa(CommandTurnEnds) + `}`)

// CommandCasterParameter is the Commanded condition's parameter naming the
// caster who said the word. Bound by the cast effect's CounterpartKey, because
// Approach and Flee are measured from a creature rather than from a spell.
const CommandCasterParameter = "caster_id"

// CommandWordParameter is the Commanded condition's parameter naming which
// word was chosen. Bound by the cast effect's OptionKey from what the request
// carried, which is the first cast-time choice in this catalogue.
const CommandWordParameter = "word"

// PoisonSprayRangeFeet is the 2014 spell's single-creature reach.
const PoisonSprayRangeFeet = 10

// PoisonSprayDamage is the poison damage at character levels 1–4.
const PoisonSprayDamage = "1d12"

// SacredFlameRangeFeet is Sacred Flame's range in the 2014 Basic Rules.
const SacredFlameRangeFeet = 60

// SacredFlameDamage is the radiant damage at character levels 1–4.
// Higher-level scaling is outside this level-one cast-content slice.
const SacredFlameDamage = "1d8"

// TollTheDeadRangeFeet is how far a caster may point Toll the Dead (PHB p.283).
const TollTheDeadRangeFeet = 60

// TollTheDeadDamage is the necrotic damage at levels 1–4 against an
// uninjured target. Higher-level scaling is outside this level-one
// cast-content slice, the same boundary every other cantrip here keeps.
const TollTheDeadDamage = "1d8"

// TollTheDeadInjuredDamage is what the same failed save deals INSTEAD, when
// the target is already missing any of its hit points — RAW's own wording,
// not a graduated scale against how much it has lost.
const TollTheDeadInjuredDamage = "1d12"

// SpareTheDyingReachFeet is the current physical touch reach for this cantrip.
const SpareTheDyingReachFeet = 5

// GuidanceReachFeet is Guidance's touch reach.
const GuidanceReachFeet = 5

// GuidanceTurnEnds is "up to one minute" expressed the way this rulebook's
// concentration owns duration: ten of the caster's subsequent turn ends,
// [BaneTurnEnds]'s and Bless's own reason — there is no minute or round
// boundary in this build's vocabulary, only turn ends.
const GuidanceTurnEnds = 10

// ResistanceReachFeet is Resistance's touch reach.
const ResistanceReachFeet = 5

// WordOfRadianceRangeFeet is Word of Radiance's burst reach: "each creature
// of your choice that you can see within 5 feet of you" (2014 PHB p.290).
const WordOfRadianceRangeFeet = 5

// WordOfRadianceDamage is the radiant damage at character levels 1–4.
const WordOfRadianceDamage = "1d6"

// WordOfRadianceMaxTargets bounds the wire schema's target list; it is not a
// RAW limit. RAW's own cap is "each creature ... you can see within 5 feet",
// which this build's CastTargetOneCreature has no way to express as
// "unbounded" — MinTargets/MaxTargets are always concrete ints (see
// CastProfile.Validate). Six is the true geometric ceiling on a hex grid (the
// grid kind this build actually plays on), but 32 is declared instead,
// deliberately wider than RAW, so a future grid kind or an edge case this
// build hasn't hit yet can't silently truncate a legal target list. The real
// limiter stays candidates, filtered to genuine adjacency at cast time,
// exactly as every other ranged cast already is.
const WordOfRadianceMaxTargets = 32

// ResistanceTurnEnds is "up to one minute", [GuidanceTurnEnds]'s own reading
// applied to Resistance's identical duration.
const ResistanceTurnEnds = 10

// SanctuaryReachFeet is Sanctuary's touch reach.
const SanctuaryReachFeet = 5

// SanctuaryTurnEnds is "up to one minute", [GuidanceTurnEnds]'s own reading
// applied to Sanctuary's identical duration.
const SanctuaryTurnEnds = 10

// TrueStrikeTargetParameter is the True Strike condition's parameter naming
// the creature the advantage is good against.
const TrueStrikeTargetParameter = "target_id"

// TrueStrikeTargetHole is the true_strike status's hole naming the creature
// the advantage is good against: the cast's other party, bound by the
// effect's CounterpartHole.
const TrueStrikeTargetHole = "target"

// TrueStrikeTurnEnds is how many of the caster's turn ends the concentration
// survives: the end of the turn it was cast on, and the end of the next one.
//
// Two, and the first one is the reason. A cantrip costs an action, so True
// Strike is always cast DURING the caster's turn — the very next turn end on
// the bus is that same turn's. Ending there would mean the advantage was never
// available on any attack, since the caster has already spent their action.
const TrueStrikeTurnEnds = 2

// ViciousMockeryCasterParameter is the Vicious Mockery condition's parameter
// naming the bard who imposed it.
const ViciousMockeryCasterParameter = "source_id"

// BardCantrips is the cantrip list this build offers a bard: the 2014 PHB list
// in book order, then what we have added since.
//
// IT IS THIS BUILD'S LIST, NOT A TRANSCRIPTION OF ONE BOOK. It began as the
// latter and could then never hold anything we invented, which is the wrong
// shape for a toolkit whose published rulebooks are a supply of proof cases
// rather than a scope to finish. Thunderclap is the first entry that is not on
// the 2014 bard list, and it will not be the last.
//
// The idea worth keeping from the original is untouched: the list is what a
// bard's cantrips ARE; which of them have behavior is a separate question,
// answered by [Castable]. That separation is why the list has always been able
// to hold entries with no profile, and it is what lets this widen without
// lying about anything.
var BardCantrips = []Spell{
	BladeWard,
	DancingLights,
	Friends,
	Light,
	MageHand,
	Mending,
	Message,
	MinorIllusion,
	Prestidigitation,
	TrueStrike,
	ViciousMockery,
	Thunderclap,
}

// castProfileBuilder is one spell's compiled cast content and price, with the
// caster's own save DC supplied later because it is not a property of the spell.
type castProfileBuilder struct {
	casting combat.SpellCasting
	cost    *combat.SpendProfile
	build   func(spellSaveDC int) actions.CastProfile
}

func cantripCost() *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
	}
}

// slotCost is what a levelled spell costs: an action and one slot of the named
// pool.
//
// A PARAMETER RATHER THAN A CONSTANT because the pool is a property of the
// spell's level, and the two level-1 spells this build can cast would otherwise
// hand-write the same map twice and be free to drift apart. It was baneCost()
// while Bane was the only one; the second customer made the level the argument.
func slotCost(pool coreResources.ResourceKey) *combat.SpendProfile {
	return &combat.SpendProfile{
		Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Pools: map[coreResources.ResourceKey]int{pool: 1},
	}
}

// castContent is the cast table, keyed by spell id. A spell absent from it has
// no cast behavior in this build, which is a fact about the build rather than a
// gap to paper over: nine of the bard's eleven cantrips are absent.
// Light is intentionally absent: it needs targetable objects and illumination
// effects. It may be selected or domain-granted, but has no executable cast yet.
var castContent = map[Spell]castProfileBuilder{
	// Thorn Whip's Large-or-smaller pull restriction is deferred until
	// creature size is supported by the encounter participants.
	Thornwhip: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction}, cost: cantripCost(),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 30, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
				Attack: &actions.AttackProfile{Category: actions.AttackCategorySpell, Delivery: actions.AttackDelivery{Melee: &actions.MeleeDelivery{ReachFeet: 30}}, Damage: []damage.Damage{{Dice: "1d6", Type: damage.Piercing}}},
				Options: []actions.CastOption{
					{ID: "no-pull", Label: "No pull", Description: "The creature stays where it is."},
					{ID: "pull-5", Label: "Pull 5 feet", Description: "On a hit, draws the creature up to 5 feet toward you, as far as the terrain permits."},
					{ID: "pull-10", Label: "Pull 10 feet", Description: "On a hit, draws the creature up to 10 feet toward you, as far as the terrain permits."},
				},
				Move: &actions.CastMove{Policy: actions.MovePull, Cells: 2, CellsByOption: map[string]int{"no-pull": 0, "pull-5": 1, "pull-10": 2}},
			}
		},
	},
	Shillelagh: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingBonusAction},
		cost:    &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1}},
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{RangeFeet: 5, Target: actions.CastTargetSelf}
		},
	},
	InflictWounds: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 5, Target: actions.CastTargetTouch, MinTargets: 1, MaxTargets: 1,
				Attack: &actions.AttackProfile{
					Category: actions.AttackCategorySpell,
					Delivery: actions.AttackDelivery{Melee: &actions.MeleeDelivery{ReachFeet: 5}},
					Damage:   []damage.Damage{{Dice: "3d10", Type: damage.Necrotic}},
				},
			}
		},
	},
	GuidingBolt: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 120, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
				Attack: &actions.AttackProfile{
					Category: actions.AttackCategorySpell,
					Delivery: actions.AttackDelivery{Ranged: &actions.RangedDelivery{NormalFeet: 120, LongFeet: 120}},
					Damage:   []damage.Damage{{Dice: "4d6", Type: damage.Radiant}},
					OnHit:    []actions.ConditionApplication{{Ref: *refs.Conditions.GuidingBolt(), CounterpartKey: "source_id"}},
					// Beside the condition: the glow as a status; who cast
					// it is the courier's to fill.
					OnHitStatuses: []actions.StatusGiving{{ID: statusGuidingBolt}},
				},
			}
		},
	},
	Bless: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 30, Target: actions.CastTargetKnownCreature, MinTargets: 1, MaxTargets: 3,
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.Blessed(),
					Status: rulebookStatus(statusBlessed, nil),
				}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: 10, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: 10, skipFirst: true}),
			}
		},
	},
	FaerieFire: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 60, Target: actions.CastTargetArea,
				Area: &actions.CastArea{
					Footprint: actions.Footprint{Shape: actions.AreaBox, SizeFeet: 20, Origin: actions.AreaOriginPoint},
					Catches:   actions.AreaCatchesEveryone,
				},
				Save: &saves.SaveGate{Abilities: []abilities.Ability{abilities.DEX}, DC: saves.DCStatic(spellSaveDC), OnSuccess: saves.Negated, Recurrence: saves.RecurrenceNone},
				Effects: []actions.CastEffect{{Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.FaerieFire(), CounterpartKey: "source_id",
					Status: rulebookStatus(statusFaerieFire, nil)}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: 10, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: 10, skipFirst: true}),
			}
		},
	},
	FogCloud: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 120, Target: actions.CastTargetArea,
				Area: &actions.CastArea{
					Footprint: actions.Footprint{Shape: actions.AreaRadius, SizeFeet: 20, Origin: actions.AreaOriginPoint},
					Catches:   actions.AreaCatchesEveryone,
					// The cloud is a place holding fog_cloud under the cast's
					// link: concentrating and spell_lasting under the same
					// link end it (rpg-project#1932).
					Place: &actions.PlaceGiving{Status: *rulebookStatus(status.FogCloudID, nil), Anchor: actions.PlaceAnchorPoint, Told: fogCloudTold},
				},
				// One hour in the current turn-count model. Wind dispersal is deferred.
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: 600, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: 600, skipFirst: true}),
			}
		},
	},
	DivineFavor: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingBonusAction},
		cost: &combat.SpendProfile{
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.SpellSlotLevel1: 1},
		},
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 5, Target: actions.CastTargetSelf,
				Effects: []actions.CastEffect{{Recipient: actions.CastRecipientCaster, Ref: *refs.Conditions.DivineFavor(),
					Status: rulebookStatus(statusDivineFavor, nil)}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: 10, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: 10, skipFirst: true}),
			}
		},
	},
	ShieldOfFaith: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingBonusAction},
		cost: &combat.SpendProfile{
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.SpellSlotLevel1: 1},
		},
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 60, Target: actions.CastTargetKnownCreature, MinTargets: 1, MaxTargets: 1,
				Effects: []actions.CastEffect{{Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.ShieldOfFaith(), CounterpartKey: "source_id",
					Status: rulebookStatus(statusShieldOfFaith, nil)}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: 100, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: 100, skipFirst: true}),
			}
		},
	},
	HealingWord: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingBonusAction},
		cost: &combat.SpendProfile{
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.SpellSlotLevel1: 1},
		},
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 60, Target: actions.CastTargetOneCreature, MinTargets: 1, MaxTargets: 1,
				Healing: &healing.Declaration{Dice: "1d4"}, HealingExcludes: []string{"undead", "construct"},
			}
		},
	},
	Sanctuary: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingBonusAction},
		cost: &combat.SpendProfile{
			Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 1},
			Pools: map[coreResources.ResourceKey]int{resources.SpellSlotLevel1: 1},
		},
		build: func(spellSaveDC int) actions.CastProfile {
			// Self is a legal touch recipient, [Guidance]'s own reason: CastTargetSelf
			// is a no-picker mode and cannot stand for "choose yourself among others".
			// The ward itself — the save an attacker rolls, the retarget, the
			// self-break, the earned immunity — lives entirely in resolution
			// (docs/ideas/cleric plan's Sanctuary section); this profile only
			// delivers the marker condition resolution reads.
			//
			// Beside each condition, its status: the ward with the caster's
			// DC (status.NumberCasterSaveDC, which only a giving supplies),
			// then the immunity, after the ward it would otherwise stop, and
			// concentrating last, as this build's maintenance holds the ward
			// by concentration (RAW does not; ported as this build has it).
			return actions.CastProfile{
				RangeFeet: SanctuaryReachFeet, Target: actions.CastTargetTouch,
				MinTargets: 1, MaxTargets: 1,
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.Sanctuary(), CounterpartKey: "source_id",
					SaveDCKey: "save_dc",
					Status:    rulebookStatus(statusSanctuary, map[string]any{status.NumberCasterSaveDC: spellSaveDC}),
				}, {
					Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.SanctuaryImmune(), CounterpartKey: "source_id",
					IndependentDuration: true,
					Status:              rulebookStatus(statusSanctuaryImmune, nil),
				}},
				RecipientBlockedBy: []core.Ref{*refs.Conditions.SanctuaryImmune()},
				Concentrating:      concentrating(),
				Maintenance:        spellMaintenance(spellMaintenanceInput{turnEnds: SanctuaryTurnEnds, skipFirst: true}),
				Lasting:            lasting(spellMaintenanceInput{turnEnds: SanctuaryTurnEnds, skipFirst: true}),
			}
		},
	},
	CureWounds: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{RangeFeet: 5, Target: actions.CastTargetTouch, MinTargets: 1, MaxTargets: 1,
				Healing: &healing.Declaration{Dice: "1d8"}, HealingExcludes: []string{"undead", "construct"}}
		},
	},
	Bane: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  BaneRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 3,
				Save: &saves.SaveGate{
					Abilities:  []abilities.Ability{abilities.CHA},
					DC:         saves.DCStatic(spellSaveDC),
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientTarget,
					Ref:       *refs.Conditions.Baned(),
					Status:    rulebookStatus(statusBaned, nil),
				}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: BaneTurnEnds, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: BaneTurnEnds, skipFirst: true}),
			}
		},
	},
	Thunderclap: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				// The range and the radius are the same number: a burst
				// centred on the caster reaches exactly as far as it can be
				// aimed. RangeFeet is still declared because it is what a UI
				// draws, the way a self-targeted cast declares one.
				RangeFeet: ThunderclapRadiusFeet,
				Target:    actions.CastTargetArea,
				Area: &actions.CastArea{
					Footprint: actions.Footprint{
						Shape:    actions.AreaRadius,
						SizeFeet: ThunderclapRadiusFeet,
						Origin:   actions.AreaOriginCaster,
					},
					// "each creature other than you" — the caster stands in
					// their own burst and is not affected by it. A projection
					// of the footprint, never part of its shape.
					Catches: actions.AreaCatchesOthers,
				},
				Save: &saves.SaveGate{
					Abilities:  []abilities.Ability{abilities.CON},
					DC:         saves.DCStatic(spellSaveDC),
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{Dice: ThunderclapDamage, Type: damage.Thunder}},
			}
		},
	},
	BurningHands: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: 15, Target: actions.CastTargetArea,
				Area: &actions.CastArea{
					Footprint: actions.Footprint{Shape: actions.AreaTriangle, SizeFeet: 15, Origin: actions.AreaOriginCaster},
					Catches:   actions.AreaCatchesOthers,
				},
				Save:   &saves.SaveGate{Abilities: []abilities.Ability{abilities.DEX}, DC: saves.DCStatic(spellSaveDC), OnSuccess: saves.Half, Recurrence: saves.RecurrenceNone},
				Damage: []damage.Damage{{Dice: "3d6", Type: damage.Fire}},
			}
		},
	},
	Thunderwave: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				// The range and the cube's edge are the same number: a wave
				// that originates from the caster reaches exactly as far as it
				// can be aimed. RangeFeet is declared rather than left at zero
				// because CastProfile.Validate requires a positive one — the
				// range is what a UI draws, which is also why Blade Ward
				// declares the caster's own square.
				RangeFeet: ThunderwaveCubeFeet,
				Target:    actions.CastTargetArea,
				Area: &actions.CastArea{
					Footprint: actions.Footprint{
						Shape:    actions.AreaBox,
						SizeFeet: ThunderwaveCubeFeet,
						// Anchored on the caster's EDGE, not centred on them.
						// A cube centred on the caster would put its first
						// five feet on the caster's own square; this one
						// stands entirely in front of them.
						Origin: actions.AreaOriginCasterEdge,
					},
					// "each creature in a 15-foot cube originating from you" —
					// the caster is not in the cube at all, and the projection
					// still says so for the same reason Thunderclap's does.
					Catches: actions.AreaCatchesOthers,
				},
				Save: &saves.SaveGate{
					Abilities: []abilities.Ability{abilities.CON},
					DC:        saves.DCStatic(spellSaveDC),
					// Half arrived with Dissonant Whispers, and this row
					// promised to flip the moment it did.
					OnSuccess:  saves.Half,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{Dice: ThunderwaveDamage, Type: damage.Thunder}},
				// The push, and every field that makes it the least permissive
				// directive there is comes from a zero value: it pays nothing
				// and provokes nothing. Content says "straight away from me,
				// two cells"; which cells those actually are is read from the
				// map by the layer that owns it, so a wave stops at a pillar
				// without this profile knowing a pillar exists.
				Move: &actions.CastMove{
					Policy: actions.MoveLine,
					Cells:  ThunderwavePushCells,
				},
			}
		},
	},
	DissonantWhispers: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  DissonantWhispersRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				Save: &saves.SaveGate{
					Abilities: []abilities.Ability{abilities.WIS},
					DC:        saves.DCStatic(spellSaveDC),
					// HALF, and this is the spell half was built for. "On a
					// successful save, the creature takes half as much damage
					// and doesn't have to move away." One gate, two different
					// consequences on either side of it — which is only
					// legible because this cast delivers no condition.
					OnSuccess:  saves.Half,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{Dice: DissonantWhispersDamage, Type: damage.Psychic}},
				// THE FLEE, and it is the opposite lean from Thunderwave's
				// push in every field that one left at zero. The target is not
				// thrown: it turns and runs, so it pays its own reaction for
				// the movement and everyone whose reach it leaves gets a
				// swing. The budget is its own legs, which content cannot
				// know — the same whisper moves a dwarf and a horse different
				// distances. Where "away" actually lands is read off the map
				// by the layer that owns it.
				Move: &actions.CastMove{
					Policy:   actions.MoveAway,
					Speed:    true,
					Pays:     actions.PaysReaction,
					Provokes: true,
				},
			}
		},
	},
	Command: {
		casting: combat.SpellCasting{Level: 1, Time: combat.SpellCastingAction},
		cost:    slotCost(resources.SpellSlotLevel1),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  CommandRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				Save: &saves.SaveGate{
					Abilities: []abilities.Ability{abilities.WIS},
					DC:        saves.DCStatic(spellSaveDC),
					// NEGATED, and there is no other word for it. A made save
					// hears the command and ignores it; half of a compulsion
					// is not a shorter walk, it is nothing anybody can write
					// down.
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				// THE MENU, and this spell is the reason the field exists. The
				// caster picks the word as they cast, the way Thunderwave's
				// caster picks a cell, and the id travels to the condition
				// under OptionKey below.
				//
				// Three words in the first slice, chosen because they are the
				// three different mechanisms: Approach walks toward, Flee
				// walks away, Grovel imposes a condition and stops.
				//
				// HALT is not here and is a ONE-ROW ADDITION whenever it is
				// wanted: it is the word with no route and no effect, so it
				// proves nothing the other three do not, and shipping it now
				// would be filler.
				//
				// DROP waits on three things in order, and the first of them
				// is not a spell problem: a monster that visibly HOLDS a
				// weapon, a holdable weapon prop delivered to its hand, and a
				// drop primitive distinct from unequip that puts an item on
				// the floor rather than into a bag. On every creature in the
				// sandbox today Drop would be Halt with extra words.
				//
				// UNDEAD are a DIVERGENCE, ruled rather than overlooked. The
				// letter exempts them; no creature type exists on a monster
				// definition, and every tomb monster is undead, so honouring
				// the letter would make this spell unwalkable. It works on
				// anything with a Wisdom save until goblins arrive and the
				// clause has something to spare.
				//
				// LANGUAGE is DEFERRED for a simpler reason: no language
				// exists anywhere in this stack, so "if it doesn't understand
				// your language" has nothing to read. No shelf is carved,
				// because nothing else wants one.
				Options: []actions.CastOption{
					{ID: CommandWordApproach, Label: "Approach", Description: "On its next turn the creature moves toward you, then ends its turn."},
					{ID: CommandWordFlee, Label: "Flee", Description: "On its next turn the creature spends its movement going away from you, then ends its turn."},
					{ID: CommandWordGrovel, Label: "Grovel", Description: "On its next turn the creature falls prone, then ends its turn."},
				},
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientTarget,
					Ref:       *refs.Conditions.Commanded(),
					// The clock is the only parameter content can fill. The
					// other two are bindings: the caster arrives under
					// CounterpartKey and the word under OptionKey, neither of
					// which a spell can know when it is written.
					Parameters:     commandedParameters,
					CounterpartKey: CommandCasterParameter,
					OptionKey:      CommandWordParameter,
					// Beside it, the status: its clock, and the word each
					// option writes; the caster is its giver.
					Status:       rulebookStatus(statusCommanded, map[string]any{status.NumberTurnEnds: CommandTurnEnds}),
					WithByOption: commandWords(),
				}},
			}
		},
	},
	SpareTheDying: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(_ int) actions.CastProfile {
			// Recipient eligibility and stabilization belong to the character
			// provider. Monsters and timed natural recovery remain deferred.
			return actions.CastProfile{
				RangeFeet: SpareTheDyingReachFeet, Target: actions.CastTargetTouch,
				MinTargets: 1, MaxTargets: 1, Stabilize: true,
			}
		},
	},
	Guidance: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(_ int) actions.CastProfile {
			// Self is a legal touch recipient (docs/ideas/cleric plan): CastTargetSelf
			// is a no-picker mode and cannot stand for "choose yourself among others",
			// Cure Wounds's own reason. Which later check the die joins, and whether
			// it is spent or kept, is the checker's own post-roll offer
			// (PostCheckRollOfferChain) — this profile only delivers the condition
			// that holds it.
			return actions.CastProfile{
				RangeFeet: GuidanceReachFeet, Target: actions.CastTargetTouch,
				MinTargets: 1, MaxTargets: 1,
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.Guided(), CounterpartKey: "source_id",
					Status: rulebookStatus(statusGuided, nil),
				}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: GuidanceTurnEnds, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: GuidanceTurnEnds, skipFirst: true}),
			}
		},
	},
	Resistance: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(_ int) actions.CastProfile {
			// [Guidance]'s own shape, for its own reason: which saving throw
			// the die joins, and whether it is spent or kept, is the saver's
			// own post-roll offer (PostSaveRollOfferChain) — this profile
			// only delivers the condition that holds it.
			return actions.CastProfile{
				RangeFeet: ResistanceReachFeet, Target: actions.CastTargetTouch,
				MinTargets: 1, MaxTargets: 1,
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientTarget, Ref: *refs.Conditions.Resistance(), CounterpartKey: "source_id",
					Status: rulebookStatus(statusResistance, nil),
				}},
				Concentrating: concentrating(),
				Maintenance:   spellMaintenance(spellMaintenanceInput{turnEnds: ResistanceTurnEnds, skipFirst: true}),
				Lasting:       lasting(spellMaintenanceInput{turnEnds: ResistanceTurnEnds, skipFirst: true}),
			}
		},
	},
	PoisonSpray: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  PoisonSprayRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				Save: &saves.SaveGate{
					Abilities:  []abilities.Ability{abilities.CON},
					DC:         saves.DCStatic(spellSaveDC),
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{Dice: PoisonSprayDamage, Type: damage.Poison}},
			}
		},
	},
	SacredFlame: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  SacredFlameRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				Save: &saves.SaveGate{
					Abilities:  []abilities.Ability{abilities.DEX},
					DC:         saves.DCStatic(spellSaveDC),
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{Dice: SacredFlameDamage, Type: damage.Radiant}},
			}
		},
	},
	TollTheDead: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  TollTheDeadRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				Save: &saves.SaveGate{
					Abilities:  []abilities.Ability{abilities.WIS},
					DC:         saves.DCStatic(spellSaveDC),
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Damage:          []damage.Damage{{Dice: TollTheDeadDamage, Type: damage.Necrotic}},
				DamageIfInjured: []damage.Damage{{Dice: TollTheDeadInjuredDamage, Type: damage.Necrotic}},
			}
		},
	},
	WordOfRadiance: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  WordOfRadianceRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: WordOfRadianceMaxTargets,
				Save: &saves.SaveGate{
					Abilities:  []abilities.Ability{abilities.CON},
					DC:         saves.DCStatic(spellSaveDC),
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{Dice: WordOfRadianceDamage, Type: damage.Radiant}},
			}
		},
	},
	BladeWard: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet: BladeWardRangeFeet,
				Target:    actions.CastTargetSelf,
				// MinTargets and MaxTargets stay ZERO, which Validate requires
				// of a self-targeted profile: they bound what the CALLER may
				// name, and Blade Ward lets the caller name nobody. Who
				// receives the ward is a different question, and resolution
				// answers it with the caster.
				//
				// NO GATE, and NOT concentration. Nobody resists a ward traced
				// in front of yourself, and RAW's Blade Ward needs no
				// concentration -- which is not a detail. Declaring it would
				// drop whatever the bard was already holding, and would let the
				// first weapon hit the ward exists to soften provoke a
				// concentration check that could strip it: the spell cancelled
				// by the damage it resists.
				Effects: []actions.CastEffect{{
					Recipient: actions.CastRecipientCaster,
					Ref:       *refs.Conditions.BladeWard(),
					// NO CounterpartKey. A self-targeted cast has no other
					// party to bind, and CastEffect.validate refuses one.
					Parameters: bladeWardParameters,
					Status:     rulebookStatus(statusBladeWard, map[string]any{status.NumberTurnEnds: BladeWardTurnEnds}),
				}},
			}
		},
	},
	TrueStrike: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(_ int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  TrueStrikeRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				// NO GATE. Nobody resists True Strike: it names a creature and
				// grants the caster something. This is the whole gateless half
				// of the cast door.
				//
				// RAW's True Strike is a concentration cantrip, and here it is
				// one: the caster holds it for two turn ends and the advantage
				// ends with the hold.
				Maintenance: spellMaintenance(spellMaintenanceInput{turnEnds: TrueStrikeTurnEnds}),
				Lasting:     lasting(spellMaintenanceInput{turnEnds: TrueStrikeTurnEnds}),
				Effects: []actions.CastEffect{{
					Recipient:      actions.CastRecipientCaster,
					Ref:            *refs.Conditions.TrueStrike(),
					CounterpartKey: TrueStrikeTargetParameter,
					// Beside it, the status, whose target is the creature
					// named.
					Status:          rulebookStatus(statusTrueStrike, nil),
					CounterpartHole: TrueStrikeTargetHole,
				}},
				Concentrating: concentrating(),
			}
		},
	},
	ViciousMockery: {
		casting: combat.SpellCasting{Level: 0, Time: combat.SpellCastingAction},
		cost:    cantripCost(),
		build: func(spellSaveDC int) actions.CastProfile {
			return actions.CastProfile{
				RangeFeet:  ViciousMockeryRangeFeet,
				Target:     actions.CastTargetOneCreature,
				MinTargets: 1,
				MaxTargets: 1,
				Save: &saves.SaveGate{
					Abilities: []abilities.Ability{abilities.WIS},
					DC:        saves.DCStatic(spellSaveDC),
					// A successful save negates BOTH halves — RAW 2014 is "on
					// a failed save it takes 1d4 psychic damage and has
					// disadvantage on its next attack roll", with nothing on a
					// success. Half-on-success arrives with a spell that has
					// one.
					OnSuccess:  saves.Negated,
					Recurrence: saves.RecurrenceNone,
				},
				Damage: []damage.Damage{{
					Dice: ViciousMockeryDamage,
					Type: damage.Psychic,
				}},
				Effects: []actions.CastEffect{{
					Recipient:      actions.CastRecipientTarget,
					Ref:            *refs.Conditions.ViciousMockery(),
					CounterpartKey: ViciousMockeryCasterParameter,
					Status:         rulebookStatus(statusViciousMockery, nil),
				}},
			}
		},
	},
}

// CastDefinitionInput contains the exact caster-specific facts needed to
// compile one spell definition. SpellSaveDC is a difficulty class, not a
// spell, slot, or character level.
type CastDefinitionInput struct {
	HealingModifiers []healing.Modifier
	Spell            Spell
	SpellSaveDC      int
	// SpellAttackBonus is proficiency plus the spellcasting ability modifier.
	SpellAttackBonus int
	// SpellcastingAbility and HeldWeapons are authoritative sheet facts for
	// spells which enchant held equipment. Candidates are filtered by content.
	SpellcastingAbility abilities.Ability
	HeldWeapons         []HeldWeapon
}

// CastDefinition returns the action definition for one spell, with SpellSaveDC
// written into the gate of a spell that has one, or nil when this build has no
// cast content for the id.
//
// NIL RATHER THAN AN ERROR, because "this build cannot cast Mage Hand" is an
// ordinary answer rather than a failure: whoever mints Cast rows asks this
// about every cantrip a character knows and mints no row for a nil. A row that
// resolved to nothing would be the lie; a missing row is the truth.
//
// The DC is a parameter and not content because it belongs to the caster
// (8 + proficiency + spellcasting modifier), which is why the same Vicious
// Mockery is DC 13 for one bard and DC 12 for another.
func CastDefinition(input CastDefinitionInput) *actions.Definition {
	content, ok := castContent[input.Spell]
	if !ok {
		return nil
	}

	data := GetData(input.Spell)
	ref := refs.Spells.ByID(string(input.Spell))
	if ref == nil || data == nil {
		// A disagreement between cast content, refs and catalogue metadata is
		// a build defect. Coverage tests require all three; a missing identity
		// cannot produce a partially described executable row.
		return nil
	}

	profile := content.build(input.SpellSaveDC)
	if input.Spell == Shillelagh && !bindShillelagh(&profile, input) {
		return nil
	}
	if profile.Concentrating != nil {
		// concentrating says which spell it keeps up, so a break the record
		// tells later names it: the cast knows its own ref and name.
		profile.Concentrating.With[status.ConcentratingSpellRef] = ref.String()
		profile.Concentrating.With[status.ConcentratingSpellName] = data.Name
	}
	casting := content.casting
	profile.Casting = &casting
	if profile.Attack != nil {
		profile.Attack.AttackBonus = input.SpellAttackBonus
	}
	if profile.Healing != nil {
		profile.Healing.Modifiers = input.HealingModifiers
		declaration := profile.Healing.Clone()
		profile.Healing = &declaration
	}
	return &actions.Definition{
		Ref:         *ref,
		Name:        data.Name,
		Description: data.Description,
		Cost:        actions.CloneSpendProfile(content.cost),
		Cast:        &profile,
	}
}

// HasCastProfile reports whether this build can cast the spell at all.
func HasCastProfile(id Spell) bool {
	_, ok := castContent[id]
	return ok
}

// Castable returns the subset of ids this build has cast content for,
// preserving the order given.
//
// This is the gate on a class's cantrip option list: a level-1 bard is offered
// the cantrips that do something, the way the class list offers the classes
// that do something. The cost is that "choose 2 of 2" is not a choice, which is
// honest about where the build is and disappears the moment a third cantrip
// gets a profile.
func Castable(ids []Spell) []Spell {
	out := make([]Spell, 0, len(ids))
	for _, id := range ids {
		if HasCastProfile(id) {
			out = append(out, id)
		}
	}
	return out
}
