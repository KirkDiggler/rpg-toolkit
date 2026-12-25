// Package character provides D&D 5e character creation and management functionality
package character

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/currency"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/customization"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/languages"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/proficiencies"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/races"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// spellSaveDCBase is the 8 every spell save DC starts from (PHB p.205).
const spellSaveDCBase = 8

// Compile-time check that Character implements CombatAbilityHolder.
var _ combatabilities.CombatAbilityHolder = (*Character)(nil)

// Character represents a playable D&D 5e character
// This is the domain model used during gameplay
type Character struct {
	// Identity
	id         string
	playerID   string
	name       string
	appearance *customization.Appearance

	// levels is the append-only record of the levels this character has
	// taken, in order. It is the sheet's ONE representation of its level:
	// the character level is the number of entries and the proficiency bonus
	// is derived from it, so there is no stored number that can disagree with
	// the record (design §2 R2.2, §5 R5.1).
	levels []LevelEntry

	// experience is the total experience this character has earned. It is
	// cumulative and never debited (design R4.8), and the level it ENTITLES
	// the character to is derived from it — never stored, so the gap between
	// entitlement and the record cannot go stale. See [Character.Experience].
	experience int

	// Race, class, and background
	raceID       races.Race
	subraceID    races.Subrace
	classID      classes.Class
	subclassID   classes.Subclass
	backgroundID backgrounds.Background

	// Metadata
	createdAt time.Time

	// Ability scores (includes racial modifiers)
	abilityScores shared.AbilityScores

	// Combat stats
	hitPoints    int
	maxHitPoints int
	hitDice      int // Size of hit die (d6, d8, d10, d12)

	// Proficiencies and skills
	skills              map[skills.Skill]shared.ProficiencyLevel
	savingThrows        map[abilities.Ability]shared.ProficiencyLevel
	languages           []languages.Language
	armorProficiencies  []proficiencies.Armor
	weaponProficiencies []proficiencies.Weapon
	toolProficiencies   []proficiencies.Tool

	// Equipment and resources
	inventory      []InventoryItem
	wallet         currency.Money
	equipmentSlots EquipmentSlots

	// items are the items this character owns that keep their own record,
	// held as copies and read through Items.
	items []magicitems.Data

	// usedUp are the items this character's own spends removed since it was
	// loaded, in the order they went. It is never saved.
	usedUp []UsedUpItem

	// knownCantrips and knownSpells are the content refs this character knows.
	// Parsed at load and kept as refs so a reader gets an identity rather than
	// a string it has to parse again. See [Data.KnownCantrips].
	knownCantrips []*core.Ref
	knownSpells   []*core.Ref
	resources     map[coreResources.ResourceKey]*combat.RecoverableResource

	// Features (rage, second wind, etc) grant capacity and conditions.
	features []features.Feature

	// Combat abilities (Attack, Dash, Dodge, Disengage) consume action economy to grant capacity.
	combatAbilities []combatabilities.CombatAbility

	// Conditions (raging, poisoned, stunned, etc) - passive effects
	conditions []dnd5eEvents.ConditionBehavior

	// Conditions the load parsed but no bus has seen yet, each still paired
	// with the ref its loader routed on. Attach drains this; a character that
	// was never loaded from data has none.
	pendingEffects []dnd5eEvents.ConditionBehavior

	// statuses are the held statuses as saved, carried unchanged from load
	// to save. See [Data.Statuses].
	statuses []status.Data

	// statusGame is the game the host gave the live sheet to read its
	// statuses in ([Character.ReadStatusesIn]); runtime only, never saved.
	statusGame *status.Game

	// What this sheet does with a persisted blob it cannot read - decided by
	// how it was loaded, and honored again when it is attached.
	policy effectPolicy

	// passedOver are the inventory rows that own something this build could not
	// read and a lenient load passed over. A character that holds any can never
	// be saved: [Character.ToData] refuses, so the sheet is never written back
	// without them. It is on the loaded character only; the saved shape has no
	// field for it.
	passedOver []passedOverRow

	// Death saves (tracked when at 0 HP)
	deathSaveState *saves.DeathSaveState

	// Event handling
	bus             events.EventBus
	subscriptionIDs []string
	keeper          *SheetKeeper

	// Action economy state (nil outside combat)
	actionEconomy *ActionEconomyData

	// Dirty tracking for persistence
	dirty bool
}

// GetID returns the character's unique identifier
func (c *Character) GetID() string {
	return c.id
}

// GetType returns the entity type (implements core.Entity)
func (c *Character) GetType() core.EntityType {
	return "character"
}

// GetName returns the character's name
func (c *Character) GetName() string {
	return c.name
}

// Appearance returns a deep copy of the character's appearance, or nil when
// none has been selected.
func (c *Character) Appearance() *customization.Appearance {
	return customization.CloneAppearance(c.appearance)
}

// GetLevel returns the character's level: the number of levels it has taken.
//
// Derived from the record rather than stored, so a character's level and its
// history cannot disagree. See [Character.Levels] for the record itself, and
// [Character.ClassLevel] for the per-class count that grants are indexed by.
func (c *Character) GetLevel() int {
	return len(c.levels)
}

// Levels returns a copy of this character's level record, oldest first.
//
// A copy, because the record is append-only and a caller holding the sheet's
// own slice could edit history in place. The per-entry Choices slices are
// copied with it for the same reason.
func (c *Character) Levels() []LevelEntry {
	return cloneLevelEntries(c.levels)
}

// ClassLevel returns how many of this character's levels were taken in the
// given class.
//
// This is the number grants and class resources are indexed by (design R4.6):
// a fighter's Action Surge arrives at his second FIGHTER level, not his second
// level. Today every entry names the character's own class (R2.4), so this
// equals [Character.GetLevel] for the character's own class and zero for any
// other — which is exactly why the two are written down as different numbers
// now, while the difference still costs one loop.
func (c *Character) ClassLevel(classID classes.Class) int {
	count := 0
	for _, entry := range c.levels {
		if entry.ClassID == classID {
			count++
		}
	}
	return count
}

// ClassLevels answers the frame's class-levels fact from this character's
// level record: one entry per class it has taken levels in, in the order each
// class was first taken, always known. Resolution fills
// [contributions.Frame.ActorClassLevels] with it for a character actor; a
// monster's sheet answers the same type, known and empty. It is asked each
// time a frame is built and never stored.
func (c *Character) ClassLevels() contributions.ClassLevels {
	var held []contributions.ClassLevel
	for _, entry := range c.levels {
		i := slices.IndexFunc(held, func(level contributions.ClassLevel) bool { return level.Class == entry.ClassID })
		if i < 0 {
			held = append(held, contributions.ClassLevel{Class: entry.ClassID, Levels: 1})
			continue
		}
		held[i].Levels++
	}
	return contributions.KnownClassLevels(held...)
}

var _ combat.SightHolder = (*Character)(nil)

// SightFeet answers the named sight question ([combat.SightHolder]) for this
// character. It returns zero when the character cannot notice or its held
// conditions cannot be read. Otherwise, no race in the race table states a
// sight range today, so it answers [combat.DefaultSightFeet], the rulebook's
// stated 120 feet. When a race does state a range, that number comes from the
// race table here.
//
// Darkvision as a race trait does not change the number: it is a rule about
// seeing in dim light and darkness, and until a light model exists (R10)
// there is no darkness for it to answer against. It is asked each time and
// never stored.
// A host that reads the creature's statuses asks [status.SheetRead.SightFeet]
// with this number: a status that takes noticing away is read there.
func (c *Character) SightFeet() int {
	if !c.canNotice() {
		return 0
	}
	return combat.DefaultSightFeet
}

// cloneLevelEntries deep-copies a level record, including each entry's
// choices, so neither the caller nor the sheet can mutate the other's.
func cloneLevelEntries(entries []LevelEntry) []LevelEntry {
	if entries == nil {
		return nil
	}

	out := make([]LevelEntry, 0, len(entries))
	for _, entry := range entries {
		clone := entry
		if entry.Choices != nil {
			clone.Choices = slices.Clone(entry.Choices)
		}
		out = append(out, clone)
	}
	return out
}

// proficiencyBonusForLevel is the 5e proficiency bonus progression, +2 at
// levels 1-4 and +1 for every four levels after (PHB p.15).
//
// DERIVED, never stored (design R5.1). The literal 2 written at creation was
// invisible while every character was level 1 and wrong the moment one reached
// 5. A level below 1 has no bonus to state, and returns the +2 a level-1
// character has rather than a negative number.
func proficiencyBonusForLevel(level int) int {
	if level < 1 {
		return 2
	}
	return 2 + (level-1)/4
}

// GetSpeed returns the character's base walking speed in feet from their race.
// This is the base speed before condition modifiers (e.g., Unarmored Movement).
// Condition-based speed modifiers are applied through the MovementChain.
func (c *Character) GetSpeed() int {
	// No default: a sheet is made by Load or Finalize, and both refuse a race
	// the catalogue does not hold, so this lookup always resolves.
	return races.GetData(c.raceID).Speed
}

// GetExtraAttacksCount returns the number of extra attacks granted by class features.
// This is used by the Attack combat ability to determine total attacks per action.
// 0 = 1 attack (normal), 1 = 2 attacks (Extra Attack), 2 = 3 attacks, etc.
func (c *Character) GetExtraAttacksCount() int {
	switch c.classID {
	case classes.Fighter:
		switch {
		case c.GetLevel() >= 20:
			return 3
		case c.GetLevel() >= 11:
			return 2
		case c.GetLevel() >= 5:
			return 1
		}
	case classes.Barbarian, classes.Monk, classes.Paladin, classes.Ranger:
		if c.GetLevel() >= 5 {
			return 1
		}
	}
	return 0
}

// GetAbilityScore returns the character's ability score (including racial modifiers)
func (c *Character) GetAbilityScore(ability abilities.Ability) int {
	return c.abilityScores[ability]
}

// GetAbilityModifier returns the modifier for an ability score
func (c *Character) GetAbilityModifier(ability abilities.Ability) int {
	return c.abilityScores.Modifier(ability)
}

// AbilityScores returns all ability scores (implements Combatant interface)
func (c *Character) AbilityScores() shared.AbilityScores {
	return c.abilityScores
}

// ProficiencyBonus returns the character's proficiency bonus (implements Combatant interface).
//
// Derived from the CHARACTER level — the total number of levels taken,
// whatever class each was taken in (design R4.7). That is the 5e rule, and the
// reason character level and class level cannot be collapsed into one number.
func (c *Character) ProficiencyBonus() int {
	return proficiencyBonusForLevel(c.GetLevel())
}

// SkillProficiency answers how well this character is trained in a skill:
// [shared.NotProficient], [shared.Proficient] or [shared.Expert].
//
// A FACT ABOUT THE SHEET, AND ONLY THAT. It states the character's training
// and applies no rule to it — what untrained COSTS at the table is a rules
// question, and it is answered one layer up in
// rulebooks/dnd5e/resolution where the check chain lives
// (rpg-project#457 R2, ideas/shenanigans/front-room-goblin.md). A sheet that
// decided its own disadvantage would be the rule spread across the sheet,
// the check and the offer, which is exactly the build the ruling forbids.
//
// THE ZERO VALUE IS THE ANSWER for a skill the character never took:
// [shared.NotProficient] is what untrained means, so an absent entry needs
// no second return value to be read correctly. That is deliberate — an
// (level, ok) pair would let a caller treat "no entry" as "unknown" and
// invent a third state the sheet does not have.
//
// [Character.GetSkillModifier] is the other half of this pair and stays the
// way to get the NUMBER; this is the way to get the TRAINING, which the
// number cannot be reversed into (a +3 is a trained +1 or an untrained +3).
func (c *Character) SkillProficiency(skill skills.Skill) shared.ProficiencyLevel {
	return c.skills[skill]
}

// GetSkillModifier returns the total modifier for a skill check
func (c *Character) GetSkillModifier(skill skills.Skill) int {
	ability := skills.Ability(skill)
	modifier := c.GetAbilityModifier(ability)

	if level, hasProficiency := c.skills[skill]; hasProficiency {
		switch level {
		case shared.Proficient:
			modifier += c.ProficiencyBonus()
		case shared.Expert:
			modifier += c.ProficiencyBonus() * 2
		}
	}

	return modifier
}

// PassivePerception returns the character's passive Perception score
// (10 + Perception skill modifier), or zero when the character cannot notice
// or its held conditions cannot be read. Implements combat.Combatant.
// A host that reads the creature's statuses asks [status.SheetRead.PassivePerception]
// with this number: a status that takes noticing away is read there.
func (c *Character) PassivePerception() int {
	if !c.canNotice() {
		return 0
	}
	return 10 + c.GetSkillModifier(skills.Perception)
}

// GetSavingThrowModifier returns the total modifier for a saving throw
func (c *Character) GetSavingThrowModifier(ability abilities.Ability) int {
	modifier := c.GetAbilityModifier(ability)

	if level, hasProficiency := c.savingThrows[ability]; hasProficiency && level == shared.Proficient {
		modifier += c.ProficiencyBonus()
	}

	return modifier
}

// ShortRestInput asks for one short rest: how many hit dice to spend and the
// dice to roll them with.
type ShortRestInput struct {
	// HitDice is how many hit dice to spend. Zero is a rest that spends none
	// and still refills what a short rest refills; a negative count is
	// refused.
	HitDice int

	// Roller throws the hit dice. Required when HitDice is above zero; this
	// operation substitutes no hidden randomness. Resolution hands it the
	// interaction's roller, the session the world's.
	Roller dice.Roller
}

// ShortRestOutput is what the rest did.
type ShortRestOutput struct {
	// HitDiceSpent is the number of hit dice spent — exactly the count asked.
	HitDiceSpent int

	// HitDiceRemaining is the hit dice left after the rest.
	HitDiceRemaining int

	// Healing is the sourced roll the spent dice made: one dice component
	// holding every hit die, sourced to the character's class and naming the
	// resting character as the entity that threw it; one Constitution
	// modifier component for the whole count; and, for each die whose roll
	// plus the modifier fell below zero, one hit-die floor line lifting that
	// die back to zero. Its total is never negative. Nil when no die was
	// spent.
	Healing *dnd5eEvents.RollCalculation

	// Requested is the healing asked of the sheet: Healing's total, before
	// the maximum hit point cap. Zero when no die was spent.
	Requested int

	// Healed is the healing that landed: the hit points gained, after the
	// cap.
	Healed int
	// Refilled names every resource the rest refilled: one whose reset kind
	// a short rest satisfies and whose current count rose. See
	// [LongRestOutput.Refilled] for how each is named.
	Refilled []*core.Ref
}

// ShortRest is one short rest, as one character operation (PHB p.186).
//
// Each hit die spent rolls the character's class hit die plus its
// Constitution modifier, each die floored at zero on its own (the letter),
// and heals the sum up to maximum hit points. Then every resource whose own
// reset kind is a short rest refills, and the rest event goes out so anything
// that ends on a
// rest — Rage, a held Bardic Inspiration — ends itself and anything holding
// its own pool refills it. No verb names a feature: Second Wind refills
// because its resource resets on a short rest, and Rage does not because its
// resets on a long one.
//
// # For resolution and session
//
// The character must be on a bus with its sheet keeper attached: the healing
// is published to the sheet as a sourced roll and lands through the keeper,
// like every other heal. Each die names this character as its source
// ("every die knows whose it is", rpg-project#462 R7), so the trace the door
// returns needs no rebuilding. The operation knows nothing of a fight or a
// world clock: refusing a rest mid-fight and advancing the hour are the
// encounter's and session's (rpg-project#542 R5).
//
// # Refusals, each before anything moves
//
//   - nil input, a negative count, or dice to roll with no roller
//   - a character with no bus
//   - a dead character
//   - dice asked of a character with no hit dice pool, or more dice than
//     remain — nothing is rolled and nothing is spent
//
// A roller that fails also leaves the sheet untouched.
func (c *Character) ShortRest(ctx context.Context, input *ShortRestInput) (*ShortRestOutput, error) {
	if input == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "no short rest asked for")
	}
	if input.HitDice < 0 {
		return nil, rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"cannot spend %d hit dice", input.HitDice)
	}
	if input.HitDice > 0 && input.Roller == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "hit dice need a roller")
	}
	if c.bus == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "character has no event bus")
	}
	if c.lifeState() == combat.LifeStateDead {
		return nil, rpgerr.New(rpgerr.CodeInvalidState, "dead characters cannot rest")
	}

	pool := c.GetResource(resources.HitDice)
	if input.HitDice > 0 && pool.Maximum() == 0 {
		return nil, rpgerr.New(rpgerr.CodeNotFound, "character has no hit dice")
	}
	if pool.Current() < input.HitDice {
		return nil, rpgerr.Newf(rpgerr.CodeResourceExhausted,
			"not enough hit dice: have %d, asked to spend %d", pool.Current(), input.HitDice)
	}

	// Read before anything moves, so a feature that cannot report its pool
	// refuses the rest rather than half of it.
	before, err := c.refillSnapshot()
	if err != nil {
		return nil, err
	}

	var healing *dnd5eEvents.RollCalculation
	if input.HitDice > 0 {
		healing, err = c.rollHitDice(ctx, input.HitDice, input.Roller)
		if err != nil {
			return nil, err
		}
		if err := pool.Use(input.HitDice); err != nil {
			return nil, rpgerr.Wrapf(err, "failed to spend hit dice")
		}
	}

	c.recoverOnRest(coreResources.ResetShortRest)

	// Unconditional rather than only when a pool actually moved: the rest event
	// published below also reaches resources and conditions that restore or
	// remove themselves, and a rest that changed nothing costs one redundant
	// write while a rest that changed something silently would cost the party
	// its ki.
	c.poolChanged()

	requested, hpBefore := 0, c.hitPoints
	if healing != nil && healing.Total > 0 {
		requested = healing.Total
		sourceRef := c.hitDieRef()
		err := dnd5eEvents.HealingReceivedTopic.On(c.bus).Publish(ctx, dnd5eEvents.HealingReceivedEvent{
			TargetID:    c.id,
			Amount:      requested,
			Calculation: healing,
			Source:      string(resources.HitDice),
			SourceRef:   &sourceRef,
			SourceName:  "Hit Dice",
		})
		if err != nil {
			return nil, rpgerr.Wrapf(err, "failed to publish hit dice healing")
		}
	}

	err = dnd5eEvents.RestTopic.On(c.bus).Publish(ctx, dnd5eEvents.RestEvent{
		RestType:    coreResources.ResetShortRest,
		CharacterID: c.id,
	})
	if err != nil {
		return nil, rpgerr.Wrapf(err, "failed to publish rest event")
	}

	refilled, err := c.refilledSince(before, coreResources.ResetShortRest)
	if err != nil {
		return nil, err
	}

	return &ShortRestOutput{
		Refilled:         refilled,
		HitDiceSpent:     input.HitDice,
		HitDiceRemaining: pool.Current(),
		Healing:          healing,
		Requested:        requested,
		Healed:           c.hitPoints - hpBefore,
	}, nil
}

// rollHitDice throws count of the character's hit dice and returns the sourced
// calculation: the dice, owned by this character; the Constitution modifier
// once per die; and a floor line for every die whose roll plus the modifier
// fell below zero, so each die heals at least zero on its own (PHB p.186) and
// the record says which die the floor lifted.
func (c *Character) rollHitDice(ctx context.Context, count int, roller dice.Roller) (*dnd5eEvents.RollCalculation, error) {
	faces, err := roller.RollN(ctx, count, c.hitDice)
	if err != nil {
		return nil, rpgerr.Wrapf(err, "failed to roll hit dice")
	}
	if len(faces) != count {
		return nil, rpgerr.Newf(rpgerr.CodeInternal,
			"rolled %d hit dice, asked for %d", len(faces), count)
	}

	subtotal := 0
	for _, face := range faces {
		subtotal += face
	}

	// Fresh copies of the identity refs: the calculation is published, and a
	// receiver must not be able to reach the package singletons through it.
	classRef := c.hitDieRef()
	conRef := *refs.Abilities.Constitution()
	perDie := c.GetAbilityModifier(abilities.CON)
	modifier := perDie * count

	components := []dnd5eEvents.RollComponent{
		{
			Source: dnd5eEvents.RollSource{
				Ref: &classRef, Name: "Hit Dice", Label: "Hit dice", SourceID: c.id,
			},
			Dice: &dnd5eEvents.DiceTrace{
				Notation:      fmt.Sprintf("%dd%d", count, c.hitDice),
				DieSize:       c.hitDice,
				OriginalRolls: faces,
				FinalRolls:    slices.Clone(faces),
				Subtotal:      subtotal,
			},
		},
		{
			Source: dnd5eEvents.RollSource{
				Ref: &conRef, Name: abilities.CON.Display(), Label: "Constitution modifier per hit die",
				SourceID: c.id,
			},
			Modifier: &modifier,
		},
	}
	for i, face := range faces {
		if face+perDie >= 0 {
			continue
		}
		floorRef := *refs.Rules.HitDieFloor()
		lift := -(face + perDie)
		components = append(components, dnd5eEvents.RollComponent{
			Source: dnd5eEvents.RollSource{
				Ref: &floorRef, Name: "Hit die floor",
				Label: fmt.Sprintf("Hit die %d (%d) heals at least zero", i+1, face), SourceID: c.id,
			},
			Modifier: &lift,
		})
	}

	calculation := dnd5eEvents.NewRollCalculation(components)
	if err := dnd5eEvents.ValidateRollCalculation(calculation); err != nil {
		return nil, rpgerr.WrapWithCode(err, rpgerr.CodeInternal, "hit dice calculation is invalid")
	}

	return calculation, nil
}

// hitDieRef is the rule a hit die answers to: the class that grants it. A
// fresh value each call, so nothing published can reach a shared ref.
func (c *Character) hitDieRef() core.Ref {
	return core.Ref{Module: refs.Module, Type: refs.TypeClasses, ID: core.ID(c.classID)}
}

// recoverOnRest refills every character-owned resource the rest satisfies,
// read off the resource's own reset kind. It is the one reset rule both rests
// share: a short rest refills what resets on a short rest; a long rest refills
// that and what resets on a long rest, and returns hit dice by their own rule
// — half the total, at least one (PHB p.186) — rather than to full.
//
// Feature- and condition-owned pools are not here: they hear the rest event
// and refill or end themselves.
func (c *Character) recoverOnRest(rest coreResources.ResetType) {
	for key, resource := range c.resources {
		if !restSatisfies(rest, resource.ResetType) {
			continue
		}

		if key == resources.HitDice {
			resource.Restore(max(1, resource.Maximum()/2))
			continue
		}
		resource.RestoreToFull()
	}
	c.restoreItemPools(rest)
}

// LongRestOutput is what a long rest did.
type LongRestOutput struct {
	// Refilled names every resource the rest refilled: one whose reset kind a
	// long rest satisfies (a short or a long rest) and whose current count
	// rose. A pool a feature reports is named by the feature's ref
	// ("dnd5e:features:second_wind", "dnd5e:features:rage"); a character
	// pool no feature reports, by its key ("dnd5e:resources:spell_slots_1").
	// Hit dice are not listed: their return is counted on its own. Sorted,
	// fresh refs; nil when nothing rose.
	Refilled []*core.Ref
}

// LongRest performs a long rest, restoring HP to maximum and all long-rest resources.
// It publishes RestEvent for conditions to handle their own removal if appropriate,
// then leaves any prior combat turn, and reports which resources refilled.
func (c *Character) LongRest(ctx context.Context) (*LongRestOutput, error) {
	if c.bus == nil {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "character has no event bus")
	}
	// Read before anything moves, so a feature that cannot report its pool
	// refuses the rest rather than half of it.
	before, err := c.refillSnapshot()
	if err != nil {
		return nil, err
	}

	// Restore HP to the effective maximum: a held raise is part of full.
	maximum, err := c.effectiveMaxHitPoints()
	if err != nil {
		return nil, err
	}
	c.hitPoints = maximum

	// Clear death save state (use empty struct for consistency with ResetDeathSaveState)
	c.deathSaveState = &saves.DeathSaveState{}

	// Every resource whose reset kind a long rest satisfies, hit dice by
	// their own half-back rule.
	c.recoverOnRest(coreResources.ResetLongRest)

	// Covers the hit-point, death-save, and resource writes above in one
	// place, because a rest is one change to the sheet.
	c.poolChanged()

	// Publish RestEvent for conditions to react (e.g., composed Raging ends itself)
	restTopic := dnd5eEvents.RestTopic.On(c.bus)
	err = restTopic.Publish(ctx, dnd5eEvents.RestEvent{
		RestType:    coreResources.ResetLongRest,
		CharacterID: c.id,
	})
	if err != nil {
		return nil, rpgerr.Wrapf(err, "failed to publish rest event")
	}

	if _, err := c.ExitCombat(ctx, nil); err != nil {
		return nil, err
	}

	refilled, err := c.refilledSince(before, coreResources.ResetLongRest)
	if err != nil {
		return nil, err
	}
	return &LongRestOutput{Refilled: refilled}, nil
}

// refillPool is one resource as a rest sees it: its name and its count.
type refillPool struct {
	ref     core.Ref
	current int

	// reset is the pool's reset kind where the sheet holds it: every
	// character-owned pool, a shared one a feature reports included. Empty
	// for a pool private to a feature, which refills only through its own
	// rest handler — so a rise across the rest is that kind firing.
	reset coreResources.ResetType
}

// refillSnapshot reads every resource a rest can refill, keyed by resource
// key: the pools features report (named by the feature, shared pools
// included), then the character's own pools no feature reports (named by
// key). Hit dice are left out; a rest counts their return on its own.
func (c *Character) refillSnapshot() (map[coreResources.ResourceKey]refillPool, error) {
	pools := make(map[coreResources.ResourceKey]refillPool)
	for _, f := range c.features {
		out, err := f.Status(&features.StatusInput{Owner: c})
		if err != nil {
			return nil, rpgerr.Wrapf(err, "feature %s reported malformed status", featureID(f))
		}
		if out == nil || out.Status == nil || out.Status.Resource == nil {
			continue
		}
		pool := refillPool{ref: out.Status.Ref, current: out.Status.Resource.Current}
		if shared, ok := c.resources[out.Status.Resource.Key]; ok {
			pool.reset = shared.ResetType
		}
		pools[out.Status.Resource.Key] = pool
	}
	for key, resource := range c.resources {
		if key == resources.HitDice {
			continue
		}
		if _, named := pools[key]; named {
			continue
		}
		pools[key] = refillPool{
			ref:     core.Ref{Module: refs.Module, Type: refs.TypeResources, ID: core.ID(key)},
			current: resource.Current(),
			reset:   resource.ResetType,
		}
	}
	return pools, nil
}

// refilledSince names the pools this rest refilled: those whose count rose
// since the snapshot AND whose reset kind the rest satisfies. A pool that
// rose during the rest for any other reason is not a refill. Keys are read
// in a fixed order and the refs sorted, so the list is stable.
func (c *Character) refilledSince(
	before map[coreResources.ResourceKey]refillPool, rest coreResources.ResetType,
) ([]*core.Ref, error) {
	after, err := c.refillSnapshot()
	if err != nil {
		return nil, err
	}

	keys := slices.Collect(maps.Keys(after))
	slices.Sort(keys)

	var out []*core.Ref
	for _, key := range keys {
		now := after[key]
		was, ok := before[key]
		if !ok || now.current <= was.current {
			continue
		}
		if now.reset != "" && !restSatisfies(rest, now.reset) {
			continue
		}
		ref := now.ref
		out = append(out, &ref)
	}
	slices.SortFunc(out, func(a, b *core.Ref) int { return strings.Compare(a.String(), b.String()) })
	return out, nil
}

// restSatisfies reports whether a rest of one kind refills a pool that resets
// on another: like for like, and a long rest also refills what resets on a
// short one (PHB p.186).
func restSatisfies(rest, reset coreResources.ResetType) bool {
	return reset == rest || (rest == coreResources.ResetLongRest && reset == coreResources.ResetShortRest)
}

// EndCombat used to sit here, and it is gone (rpg-project#319 Phase 6). It
// published CombatEndEvent for one character so combat-scoped conditions could
// remove themselves — RAW, rage ends when combat ends — mirroring
// LongRest/ShortRest's RestEvent publish. That made it a second publisher of
// a topic that has a real one — the composition notices the fight end and
// announces a CombatEnded boundary through its Announcer, once per member
// (rpg-project#295) — and a footgun besides: calling it ended ONE character's
// rage without any fight having ended. Its own doc asked to be deleted in the
// same pass as combat.TurnManager, which held the identical position for the
// turn topics after rpg-project#294, and that is the pass that took both.
//
// A condition still opts into combat-scoped lifetime by subscribing to
// CombatEndTopic in its own Apply (see the Raging recipe); one that
// should outlive combat simply does not subscribe. That was never a lifetime
// taxonomy on Character, and deleting the publisher does not make it one.

// GetFeatures returns all character features
func (c *Character) GetFeatures() []features.Feature {
	return c.features
}

// GetFeature returns a specific feature by ID
func (c *Character) GetFeature(id string) features.Feature {
	for _, f := range c.features {
		if f.GetID() == id {
			return f
		}
	}
	return nil
}

// AddCombatAbility adds a combat ability to the character's available combat abilities.
// Implements combatabilities.CombatAbilityHolder interface.
// Implements combatabilities.CombatAbilityHolder interface.
// Idempotent: skips if an ability with the same ID is already registered.
func (c *Character) AddCombatAbility(ability combatabilities.CombatAbility) error {
	if ability == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "combat ability cannot be nil")
	}
	// Skip if already registered (same ID)
	for _, existing := range c.combatAbilities {
		if existing.GetID() == ability.GetID() {
			return nil
		}
	}
	c.combatAbilities = append(c.combatAbilities, ability)
	return nil
}

// RemoveCombatAbility removes a combat ability by ID.
// Implements combatabilities.CombatAbilityHolder interface.
func (c *Character) RemoveCombatAbility(abilityID string) error {
	for i, a := range c.combatAbilities {
		if a.GetID() == abilityID {
			c.combatAbilities = append(c.combatAbilities[:i], c.combatAbilities[i+1:]...)
			return nil
		}
	}
	return rpgerr.Newf(rpgerr.CodeNotFound, "combat ability %s not found", abilityID)
}

// GetCombatAbilities returns all available combat abilities.
// Implements combatabilities.CombatAbilityHolder interface.
func (c *Character) GetCombatAbilities() []combatabilities.CombatAbility {
	return c.combatAbilities
}

// initStandardCombatAbilities adds universal combat abilities to a character.
// Called during LoadFromData to re-register abilities that are not persisted.
func initStandardCombatAbilities(char *Character) {
	_ = char.AddCombatAbility(combatabilities.NewAttack(char.id + "-attack"))
	_ = char.AddCombatAbility(combatabilities.NewDash(char.id + "-dash"))
	_ = char.AddCombatAbility(combatabilities.NewDodge(char.id + "-dodge"))
	_ = char.AddCombatAbility(combatabilities.NewDisengage(char.id + "-disengage"))
	_ = char.AddCombatAbility(combatabilities.NewHelp(char.id + "-help"))
	_ = char.AddCombatAbility(combatabilities.NewHide(char.id + "-hide"))
}

// GetCombatAbility returns a specific combat ability by ID, or nil if not found.
// Implements combatabilities.CombatAbilityHolder interface.
func (c *Character) GetCombatAbility(id string) combatabilities.CombatAbility {
	for _, a := range c.combatAbilities {
		if a.GetID() == id {
			return a
		}
	}
	return nil
}

// GetConditions returns all active conditions
func (c *Character) GetConditions() []dnd5eEvents.ConditionBehavior {
	return c.conditions
}

// DescribeRollContributions returns the oldest applicable contribution in each
// condition-declared stacking group from a copy of the current persisted order.
func (c *Character) DescribeRollContributions(
	input *dnd5eEvents.DescribeRollContributionsInput,
) (*dnd5eEvents.DescribeRollContributionsOutput, error) {
	current := append([]dnd5eEvents.ConditionBehavior(nil), c.conditions...)
	return conditions.DescribeSelectedRollContributions(
		&conditions.DescribeSelectedRollContributionsInput{Conditions: current, Request: input})
}

// Initiative is everything the character adds to initiative, with each
// source: the rules every creature has (Dexterity), read from this sheet's
// ability scores, then each held effect that adds to initiative. Nothing it
// reads from the rules is on the sheet or in ToData. When it holds no
// condition its held statuses are read instead, over the game
// [Character.ReadStatusesIn] gave it: each status's flat bonus follows the
// rules, by the status's ref and title ([status.InitiativeOf]).
//
// Errors: whatever [status.InitiativeOf] or [conditions.Initiative] refuses; a held status the
// reading game does not have ([status.ErrNotInGame]).
func (c *Character) Initiative() (*status.InitiativeOutput, error) {
	if limits, reads, err := c.statusLimits(); reads {
		if err != nil {
			return nil, err
		}
		return status.InitiativeOf(&status.InitiativeInput{MemberID: c.id, Scores: c.abilityScores, Limits: limits})
	}
	out, err := status.InitiativeOf(&status.InitiativeInput{MemberID: c.id, Scores: c.abilityScores})
	if err != nil {
		return nil, err
	}
	held, err := conditions.Initiative(&conditions.InitiativeInput{MemberID: c.id, Scores: c.abilityScores, Conditions: c.conditions})
	if err != nil {
		return nil, err
	}
	for _, c := range held.Contributions {
		out.Contributions = append(out.Contributions, status.InitiativeContribution{Ref: c.Ref, Source: c.Source, Amount: c.Amount})
	}
	out.Total += held.Total
	return out, nil
}

// CannotMove says whether the character may not move by its own will, and
// the names of the held effects that take moving away. Worked out from this
// sheet's held conditions each time it is asked, or from its statuses when
// it holds no condition (over the game [Character.ReadStatusesIn] gave it);
// nothing about it is in ToData but what is held.
//
// Errors: whatever [conditions.CannotMove] refuses; a held status the
// reading game does not have ([status.ErrNotInGame]), so a caller that
// treats an error as "cannot" fails closed.
func (c *Character) CannotMove() (*status.CannotMoveOutput, error) {
	if limits, reads, err := c.statusLimits(); reads {
		if err != nil {
			return nil, err
		}
		return status.CannotMoveOf(limits), nil
	}
	out, err := conditions.CannotMove(&conditions.CannotMoveInput{Conditions: c.conditions})
	if err != nil {
		return nil, err
	}
	return &status.CannotMoveOutput{CannotMove: out.CannotMove, Sources: out.Sources}, nil
}

// SeenAs says how the character is seen, from everything it holds: the one thing
// its body does (the status given last plays; when it ends the earlier one plays
// again) and everything drawn on it, each once, naming the statuses. It is worked
// out from the held conditions each time it is asked, and is not recorded.
//
// Errors: whatever [conditions.SeenAs] refuses.
func (c *Character) SeenAs() (*conditions.SeenAsOutput, error) {
	return conditions.SeenAs(&conditions.SeenAsInput{Conditions: c.conditions})
}

// CannotAct says whether the character may not act (no action, bonus action or
// reaction of its own), and the names of the held effects that take acting
// away. Worked out from this sheet's held conditions each time it is asked,
// or from its statuses when it holds no condition (over the game
// [Character.ReadStatusesIn] gave it).
//
// Errors: whatever [conditions.CannotAct] refuses; a held status the
// reading game does not have, wrapping [status.ErrNotInGame]: "cannot read"
// rather than "cannot act", which [Character.SlotsLeft] takes as cannot.
func (c *Character) CannotAct() (*status.CannotActOutput, error) {
	if limits, reads, err := c.statusLimits(); reads {
		if err != nil {
			return nil, err
		}
		return status.CannotActOf(limits), nil
	}
	out, err := conditions.CannotAct(&conditions.CannotActInput{Conditions: c.conditions})
	if err != nil {
		return nil, err
	}
	return &status.CannotActOutput{CannotAct: out.CannotAct, Sources: out.Sources}, nil
}

// CannotNotice says whether the character perceives nothing of what happens
// around it, and the names of the held effects that take noticing away. Worked
// out from this sheet's held conditions each time it is asked, or from its
// statuses when it holds no condition ([Character.ReadStatusesIn]).
//
// Errors: whatever [conditions.CannotNotice] refuses; a held status the
// reading game does not have ([status.ErrNotInGame]).
func (c *Character) CannotNotice() (*status.CannotNoticeOutput, error) {
	if limits, reads, err := c.statusLimits(); reads {
		if err != nil {
			return nil, err
		}
		return status.CannotNoticeOf(limits), nil
	}
	out, err := conditions.CannotNotice(&conditions.CannotNoticeInput{Conditions: c.conditions})
	if err != nil {
		return nil, err
	}
	return &status.CannotNoticeOutput{CannotNotice: out.CannotNotice, Sources: out.Sources}, nil
}

// canNotice fails closed for the two sense reads, without changing the sheet.
func (c *Character) canNotice() bool {
	cannot, err := c.CannotNotice()
	return err == nil && !cannot.CannotNotice
}

// CannotSpeak says whether the character may not say a line or answer one, and
// the names of the held effects that take speaking away. Worked out from this
// sheet's held conditions each time it is asked, or from its statuses when
// it holds no condition ([Character.ReadStatusesIn]).
//
// Errors: whatever [conditions.CannotSpeak] refuses; a held status the
// reading game does not have ([status.ErrNotInGame]).
func (c *Character) CannotSpeak() (*status.CannotSpeakOutput, error) {
	if limits, reads, err := c.statusLimits(); reads {
		if err != nil {
			return nil, err
		}
		return status.CannotSpeakOf(limits), nil
	}
	out, err := conditions.CannotSpeak(&conditions.CannotSpeakInput{Conditions: c.conditions})
	if err != nil {
		return nil, err
	}
	return &status.CannotSpeakOutput{CannotSpeak: out.CannotSpeak, Sources: out.Sources}, nil
}

// GetHitPoints returns the character's current hit points
func (c *Character) GetHitPoints() int {
	return c.hitPoints
}

// GetMaxHitPoints returns the character's effective hit point maximum: the
// stored base (what creation and levelling set and ToData persists) plus what
// every held condition raises it by, summed at each read with no cache.
//
// A held raise whose amount cannot be read falls back to the base. That is
// unreachable through the rulebook: the kind refuses any amount but a fixed
// positive whole number when the condition is bound, and the readers that can
// return an error (healing, long rest, the status view, a condition's
// removal) do, through [Character.effectiveMaxHitPoints].
func (c *Character) GetMaxHitPoints() int {
	maximum, err := c.effectiveMaxHitPoints()
	if err != nil {
		return c.maxHitPoints
	}
	return maximum
}

// effectiveMaxHitPoints is the stored base plus every held condition's raise,
// or every held status's when it holds no condition
// ([Character.ReadStatusesIn]); a status the reading game does not have is
// an error, and [Character.GetMaxHitPoints] falls back to the base.
// Every READ of the maximum goes through here; every WRITE (creation,
// levelling, load, save) touches only the base field.
func (c *Character) effectiveMaxHitPoints() (int, error) {
	maximum := c.maxHitPoints
	if limits, reads, err := c.statusLimits(); reads {
		if err != nil {
			return 0, err
		}
		for _, raise := range limits.MaxHitPoints {
			maximum += raise.Amount
		}
		return maximum, nil
	}
	for _, held := range c.conditions {
		raise, err := conditions.HitPointMaximumBonus(&conditions.HeldBonusInput{Condition: held})
		if err != nil {
			return 0, rpgerr.Wrapf(err, "character %s hit point maximum", c.id)
		}
		maximum += raise.Amount
	}
	return maximum, nil
}

// capHitPointsAtMaximum lowers current hit points to the effective maximum
// when a raise has ended, marking the sheet changed. Gaining a raise never
// moves current hit points.
func (c *Character) capHitPointsAtMaximum() error {
	maximum, err := c.effectiveMaxHitPoints()
	if err != nil {
		return err
	}
	if c.hitPoints > maximum {
		c.hitPoints = maximum
		c.dirty = true
	}
	return nil
}

// ApplyDamage reduces the character's HP by the damage amount(s).
// HP cannot go below 0. Returns the result of the damage application.
//
// This method directly mutates the character's HP. The caller is responsible
// for persisting the updated character state.
//
// Implements combat.Combatant interface.
func (c *Character) ApplyDamage(ctx context.Context, input *combat.ApplyDamageInput) *combat.ApplyDamageResult {
	if input == nil {
		return &combat.ApplyDamageResult{
			CurrentHP:  c.hitPoints,
			PreviousHP: c.hitPoints,
		}
	}

	previousHP := c.hitPoints
	totalDamage := 0

	// Instances have already passed the damage fold. Only positive amounts
	// represent applied damage; an empty/finally-immune input lands nothing.
	for _, instance := range input.Instances {
		if instance.Amount > 0 {
			totalDamage += instance.Amount
		}
	}

	if totalDamage > 0 {
		// Damage received while already at zero is an authoritative death-save
		// transition. It is applied here because the direct damage resolution
		// path does not publish DamageReceivedEvent.
		deathSaveChanged := false
		if previousHP == 0 && c.lifeState() != combat.LifeStateDead {
			_, deathSaveChanged, _ = c.applyDeathSaveFailure(ctx, input.IsCritical)
		}

		c.hitPoints -= totalDamage
		if c.hitPoints < 0 {
			c.hitPoints = 0
		}

		// Positive damage either moved hit points or death-save progress. A Dead
		// character already at zero ignores further failures and has no change
		// to report.
		if previousHP > 0 || deathSaveChanged {
			c.dirty = true
		}
	}

	return &combat.ApplyDamageResult{
		TotalDamage:   totalDamage,
		CurrentHP:     c.hitPoints,
		DroppedToZero: c.hitPoints == 0 && previousHP > 0,
		PreviousHP:    previousHP,
	}
}

// IsDirty returns true if the character has been modified since last save.
// Implements combat.Combatant interface.
func (c *Character) IsDirty() bool {
	return c.dirty
}

// poolChanged records that a write landed on the resource pools or on the state
// that moves with them.
//
// GetResourceData feeds Data.Resources, so a spent ki point or a restored hit
// die is state ToData writes — and, like the action economy, state that only
// reaches storage if the sheet reports IsDirty() (#1087). The rests call it for
// everything they touch at once, hit points and death saves included, because a
// rest is one change to the sheet rather than three.
//
// The load paths deliberately do not call this: loadResources and
// LoadResourceData rebuild pools at the values they were read from, so the
// sheet already matches storage, and marking there would make every loaded
// sheet write itself back over what it was read from.
func (c *Character) poolChanged() {
	c.dirty = true
}

// Character.MarkDirty was deleted here (rpg-project#319 Phase 6) with zero
// callers, and the problem it was written for is worth leaving a note about,
// because it is still real and is now solved somewhere else.
//
// A condition keeps turn-scoped memory in its own fields —
// Raging's runtime bag, SneakAttackCondition.UsedThisTurn — and
// those fields serialize as part of THIS character. Nothing else notices when
// one changes, and resolution hands back only participants that report
// IsDirty, so a condition that updates itself in silence has its update
// thrown away. Its doc opened "this is the write half of an effect's owner
// handle", which is what dates it: the handle went in PR A of this same phase.
//
// A condition says so by publishing ConditionStateChangedEvent, and the
// keeper that owns the sheet sets the flag — see onConditionStateChanged. The
// sheet's own dirty marking is [Character.poolChanged] above and the keeper's
// handlers; a condition never reaches in to set it directly, which is the
// same read-law/write-law split the rest of this phase enforces.

// emptyResource is returned when a resource doesn't exist.
// It has 0 maximum and 0 current, so IsEmpty() returns true.
var emptyResource = combat.NewRecoverableResource(combat.RecoverableResourceConfig{
	ID:      "",
	Maximum: 0,
})

// ResourceStatus implements features.ResourceReader by reading the character's
// actual resources map with presence. It never falls back to GetResource's
// absent-key zero value: a key the sheet does not carry reports ok=false so a
// feature's Status (and the StatusView projection) can tell a missing pool
// from an empty one and fail loudly rather than silently reporting zeros.
func (c *Character) ResourceStatus(key coreResources.ResourceKey) (int, int, bool) {
	if c.resources == nil {
		return 0, 0, false
	}
	r, ok := c.resources[key]
	if !ok {
		return 0, 0, false
	}
	return r.Current(), r.Maximum(), true
}

// GetResource returns the resource for the given key.
// If the resource doesn't exist, returns an empty resource (not nil).
// Use IsEmpty() to check if the resource exists and has uses available.
//
// The pool comes back live, not copied. Reading it is free; spending through it
// mutates the sheet without the sheet noticing, and the spend is then dropped
// on the next write-back. Spend through UseResource, which marks the sheet
// dirty (#1087).
func (c *Character) GetResource(key coreResources.ResourceKey) *combat.RecoverableResource {
	if c.resources == nil {
		return emptyResource
	}
	if r, ok := c.resources[key]; ok {
		return r
	}
	return emptyResource
}

// AddResource adds a new recoverable resource to the character
func (c *Character) AddResource(key coreResources.ResourceKey, resource *combat.RecoverableResource) {
	if c.resources == nil {
		c.resources = make(map[coreResources.ResourceKey]*combat.RecoverableResource)
	}
	c.resources[key] = resource
	c.poolChanged()
}

// IsResourceAvailable implements coreResources.ResourceAccessor.
// Returns true if the resource exists and has at least 1 use remaining.
func (c *Character) IsResourceAvailable(key coreResources.ResourceKey) bool {
	if c.resources == nil {
		return false
	}
	r, ok := c.resources[key]
	if !ok {
		return false
	}
	return r.IsAvailable()
}

// UseResource implements coreResources.ResourceAccessor.
// Attempts to consume the specified amount from a resource.
// Returns an error if the resource doesn't exist or has insufficient uses.
func (c *Character) UseResource(key coreResources.ResourceKey, amount int) error {
	if c.resources == nil {
		return rpgerr.Newf(rpgerr.CodeNotFound, "resource %s not found", key)
	}
	r, ok := c.resources[key]
	if !ok {
		return rpgerr.Newf(rpgerr.CodeNotFound, "resource %s not found", key)
	}
	if err := r.Use(amount); err != nil {
		return err
	}

	// The choke point every feature spend goes through — rage charges, ki for
	// Flurry of Blows, Patient Defense, Step of the Wind — so this one line is
	// what makes those spends survive the write-back.
	c.poolChanged()

	return nil
}

// GetResourceData returns serializable resource data for persistence
func (c *Character) GetResourceData() map[coreResources.ResourceKey]RecoverableResourceData {
	if c.resources == nil {
		return nil
	}

	data := make(map[coreResources.ResourceKey]RecoverableResourceData, len(c.resources))
	for key, resource := range c.resources {
		data[key] = RecoverableResourceData{
			Current:   resource.Current(),
			Maximum:   resource.Maximum(),
			ResetType: resource.ResetType,
		}
	}
	return data
}

// LoadResourceData loads character-owned resources from serialized data at
// their persisted values. The context and bus remain for source compatibility;
// resources stay inert because Character.LongRest and Character.ShortRest own
// their recovery directly.
//
// A load path, so it does not mark the sheet dirty: the pools come back at the
// values they were read from, and a sheet that reported itself dirty for
// having been read would write those values straight back over storage.
func (c *Character) LoadResourceData(
	_ context.Context,
	_ events.EventBus,
	data map[coreResources.ResourceKey]RecoverableResourceData,
) {
	if data == nil {
		return
	}

	if c.resources == nil {
		c.resources = make(map[coreResources.ResourceKey]*combat.RecoverableResource)
	}

	for key, resData := range data {
		resource := combat.NewRecoverableResource(combat.RecoverableResourceConfig{
			ID:          string(key),
			Maximum:     resData.Maximum,
			CharacterID: c.id,
			ResetType:   resData.ResetType,
		})

		// Set current value if different from maximum
		if resData.Current != resData.Maximum {
			deficit := resData.Maximum - resData.Current
			_ = resource.Use(deficit) // Ignore error - we know the value is valid
		}

		c.resources[key] = resource
	}
}

// GetEquippedSlot returns the equipped item for a slot.
// Resolves the slot's item ID to the actual equipment from inventory.
// Returns nil if nothing is equipped in that slot or item not found in inventory.
func (c *Character) GetEquippedSlot(slot InventorySlot) *EquippedItem {
	itemID := c.equipmentSlots.Get(slot)
	if itemID == "" {
		return nil
	}

	// Find the item in inventory
	for _, invItem := range c.inventory {
		if invItem.Equipment.EquipmentID() == itemID {
			return &EquippedItem{Item: invItem.Equipment}
		}
	}

	return nil
}

// HasShieldEquipped reports whether a shield occupies either hand slot.
//
// A static equipment fact a condition like Protection ("you must be
// wielding a shield") reads off its own live sheet at fold time — part of
// rpg-toolkit#1178's move away from a context-installed gamectx registry.
// Checking both hands rather than assuming off-hand-only matches
// GetEquippedSlot's own indifference to which hand a caller names.
func (c *Character) HasShieldEquipped() bool {
	for _, slot := range [...]InventorySlot{SlotMainHand, SlotOffHand} {
		equipped := c.GetEquippedSlot(slot)
		if equipped == nil {
			continue
		}
		if a := equipped.AsArmor(); a != nil && a.Category == armor.CategoryShield {
			return true
		}
	}
	return false
}

// EquipItem equips an inventory item to the specified slot, with each occupied
// slot consuming one owned copy. A single copy moves between compatible slots;
// multiple copies can occupy multiple slots, but cannot be overdrawn.
//
// It also enforces two-handed weapon occupancy (rpg-toolkit#811): a two-handed
// weapon always claims main hand and clears the off hand; equipping into the
// off hand while a two-handed weapon is held frees the main hand for the new
// item. Equipping into an occupied slot overwrites the slot mapping — the
// previous occupant remains in inventory, simply no longer equipped.
//
// Returns CodeNotFound if the item is not in inventory, CodeInvalidArgument if
// it cannot occupy the slot, or CodeResourceExhausted if existing occupancy has
// already consumed every owned copy.
func (c *Character) EquipItem(slot InventorySlot, itemID string) error {
	next, err := c.slotsAfterEquip(slot, itemID)
	if err != nil {
		return err
	}

	return c.applySlots(next)
}

// slotsAfterEquip is EquipItem without the write: the slots this character
// would hold after equipping itemID into slot, or the refusal EquipItem would
// return. The equip price reads it so the price is computed from the same
// occupancy rules that will apply the change, never a second copy of them.
func (c *Character) slotsAfterEquip(slot InventorySlot, itemID string) (EquipmentSlots, error) {
	// An owned item with its own record is worn by its own rules.
	if owned, ok := c.ownedItem(itemID); ok {
		return c.slotsAfterWearing(slot, owned)
	}

	// Verify item exists in inventory and count how many copies are owned.
	item, copies := c.ownedEquipment(itemID)
	if item == nil {
		return nil, rpgerr.New(rpgerr.CodeNotFound, "item not found in inventory")
	}

	if !equipmentFitsSlot(item, slot) {
		return nil, rpgerr.New(rpgerr.CodeInvalidArgument, "item cannot be equipped in that slot",
			rpgerr.WithMeta("item_id", itemID),
			rpgerr.WithMeta("slot", slot))
	}

	next := maps.Clone(c.equipmentSlots)
	if next == nil {
		next = make(EquipmentSlots)
	}

	// Count copies already occupying other slots. The requested slot is
	// excluded so equipping an item where it already sits is idempotent.
	equipped := 0
	for equippedSlot, id := range next {
		if equippedSlot != slot && id == itemID {
			equipped++
		}
	}

	if equipped >= copies {
		if copies == 1 {
			// A single copy moves: vacate every old reference before setting the
			// requested slot. Clearing every match also repairs duplicate legacy
			// references for this one-copy item.
			for equippedSlot, id := range next {
				if equippedSlot != slot && id == itemID {
					next.Clear(equippedSlot)
				}
			}
		} else {
			// Today's compatible-slot taxonomy cannot overdraw a multi-copy
			// stack, but future slots or malformed persisted maps can. Refuse
			// rather than manufacture another equipped copy.
			return nil, rpgerr.ResourceExhausted("owned equipment copies",
				rpgerr.WithMeta("item_id", itemID),
				rpgerr.WithMeta("owned", copies),
				rpgerr.WithMeta("equipped", equipped))
		}
	}

	// A two-handed weapon claims main hand and forces the off hand empty.
	// equipmentFitsSlot above already limits two-handed weapons to main
	// hand, so slot == SlotMainHand whenever this branch runs.
	if isTwoHanded(item) {
		next.Clear(SlotOffHand)
		next.Set(SlotMainHand, itemID)
		return next, nil
	}

	// Main hand holding a two-handed weapon blocks the off hand until
	// something is equipped there, which frees the main hand.
	if slot == SlotOffHand {
		if mainHand, _ := c.ownedEquipment(next.Get(SlotMainHand)); mainHand != nil && isTwoHanded(mainHand) {
			next.Clear(SlotMainHand)
		}
	}

	next.Set(slot, itemID)
	return next, nil
}

// ownedEquipment finds an inventory item by id and counts the copies owned.
// A nil item means the inventory holds none.
func (c *Character) ownedEquipment(itemID string) (equipment.Equipment, int) {
	if itemID == "" {
		return nil, 0
	}

	var item equipment.Equipment
	copies := 0
	for _, invItem := range c.inventory {
		if invItem.Equipment.EquipmentID() == itemID {
			if item == nil {
				item = invItem.Equipment
			}
			copies += invItem.Quantity
		}
	}

	return item, copies
}

// applySlots writes a planned occupancy onto the sheet and releases any
// equipment-bound condition whose item left its slot.
//
// It writes in place rather than swapping the map, so the sheet keeps the one
// map it has always held.
func (c *Character) applySlots(next EquipmentSlots) error {
	if c.equipmentSlots == nil {
		c.equipmentSlots = make(EquipmentSlots)
	}

	previous := maps.Clone(c.equipmentSlots)
	clear(c.equipmentSlots)
	maps.Copy(c.equipmentSlots, next)

	c.removeReleasedEquipmentStatuses(previous)
	return c.removeReleasedEquipmentConditions(previous)
}

// UnequipItem removes the item from the specified slot.
func (c *Character) UnequipItem(slot InventorySlot) error {
	c.equipmentSlots.Clear(slot)
	c.removeReleasedEquipmentStatuses(nil)
	return c.removeReleasedEquipmentConditions(nil)
}

// ToData converts the character to its persistent data form.
//
// It returns an error, and no data, when any feature or condition cannot
// serialize itself. It used to skip that entry and return the rest, which
// wrote a sheet that had silently lost an effect — the save-side twin of a
// loader that drops what it cannot read (rpg-toolkit#948, #1965). A record
// missing a condition is not a smaller truth; nothing may persist it.
func (c *Character) ToData() (*Data, error) {
	if len(c.passedOver) > 0 {
		rows := make([]string, 0, len(c.passedOver))
		for _, row := range c.passedOver {
			rows = append(rows, row.String())
		}
		return nil, rpgerr.Newf(rpgerr.CodeInvalidState,
			"character %q was loaded with %d inventory row(s) passed over because this build cannot read them, and can never be saved, because the sheet would be written without them: %s",
			c.id, len(c.passedOver), strings.Join(rows, "; "))
	}
	data := &Data{
		ID:       c.id,
		PlayerID: c.playerID,
		Name:     c.name,
		// Projections of the record, written from it rather than from a
		// stored copy (R2.2). Load refuses a sheet where they disagree.
		Level:               c.GetLevel(),
		ProficiencyBonus:    c.ProficiencyBonus(),
		Levels:              cloneLevelEntries(c.levels),
		Experience:          c.experience,
		RaceID:              c.raceID,
		SubraceID:           c.subraceID,
		ClassID:             c.classID,
		SubclassID:          c.subclassID,
		BackgroundID:        c.backgroundID,
		Appearance:          customization.CloneAppearance(c.appearance),
		Statuses:            cloneStatuses(c.statuses),
		AbilityScores:       c.abilityScores,
		HitPoints:           c.hitPoints,
		MaxHitPoints:        c.maxHitPoints,
		Wallet:              c.wallet,
		DeathSaveState:      cloneDeathSaveState(c.deathSaveState),
		Skills:              maps.Clone(c.skills),
		SavingThrows:        maps.Clone(c.savingThrows),
		ArmorProficiencies:  c.armorProficiencies,
		WeaponProficiencies: c.weaponProficiencies,
		ToolProficiencies:   c.toolProficiencies,
		CreatedAt:           c.createdAt,
		UpdatedAt:           time.Now(),
	}

	// Convert inventory to data
	data.Inventory = make([]InventoryItemData, 0, len(c.inventory))
	for _, item := range c.inventory {
		data.Inventory = append(data.Inventory, item.ToData())
	}

	// Copy equipment slots
	data.EquipmentSlots = c.equipmentSlots

	// Authored things join the one list after the rulebook rows.
	for _, item := range c.Items() {
		authored := item
		data.Inventory = append(data.Inventory, InventoryItemData{Authored: &authored})
	}

	// Copy languages slice
	data.Languages = c.languages

	data.KnownCantrips = spellRefStrings(c.knownCantrips)
	data.KnownSpells = spellRefStrings(c.knownSpells)

	// Convert resources to data
	if len(c.resources) > 0 {
		data.Resources = make(map[coreResources.ResourceKey]RecoverableResourceData, len(c.resources))
		for key, resource := range c.resources {
			data.Resources[key] = RecoverableResourceData{
				Current:   resource.Current(),
				Maximum:   resource.Maximum(),
				ResetType: resource.ResetType,
			}
		}
	}

	// Convert features to persisted JSON
	data.Features = make([]json.RawMessage, 0, len(c.features))
	for _, feature := range c.features {
		// Use the feature's ToJSON method to get the serialized form
		jsonData, err := feature.ToJSON()
		if err != nil {
			return nil, rpgerr.Wrapf(err, "character %s: serialize feature %q", c.id, refString(feature.Ref()))
		}
		// The feature's ToJSON already includes the fully qualified ref
		data.Features = append(data.Features, jsonData)
	}

	// Deep-copy action economy state (nil outside combat) to avoid sharing mutable maps
	if c.actionEconomy != nil {
		aeCopy := *c.actionEconomy
		if c.actionEconomy.Granted != nil {
			aeCopy.Granted = maps.Clone(c.actionEconomy.Granted)
		}
		data.ActionEconomy = &aeCopy
	}

	// Convert conditions to persisted JSON (following same pattern as features)
	data.Conditions = make([]json.RawMessage, 0, len(c.conditions))
	for _, condition := range c.conditions {
		// Use the condition's ToJSON method to get the serialized form
		jsonData, err := condition.ToJSON()
		if err != nil {
			return nil, rpgerr.Wrapf(err, "character %s: serialize condition %q", c.id, refString(condition.Ref()))
		}
		data.Conditions = append(data.Conditions, jsonData)
	}

	return data, nil
}

// refString names an effect by its ref for an error message, saying so when
// the effect has none rather than dereferencing nil.
func refString(ref *core.Ref) string {
	if ref == nil {
		return "<nil ref>"
	}
	return ref.String()
}

// subscribeToEvents subscribes the character to gameplay events on the bus it
// is already holding.
//
// The subscriptions are the [SheetKeeper]'s five sheet handlers, reached the
// way a character that was built rather than loaded reaches them:
// Draft.Finalize wires the bus into the sheet and then asks it to listen.
// Persisted feature lifecycles are attached by the full [SheetKeeper.Apply]
// path used from [Attach]; this helper preserves Finalize's existing self-only
// construction path.
func (c *Character) subscribeToEvents(ctx context.Context) error {
	if c.bus == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "character has no event bus")
	}

	return c.SheetKeeper().subscribeSelf(ctx, c.bus)
}

// onConditionApplied handles ConditionAppliedEvent.
//
// bus is the one the sheet was attached to, handed down from the
// [SheetKeeper] rather than read off the character: a purely loaded sheet has
// no bus of its own, and one that does must not answer on a different bus than
// the one that delivered the event.
func (c *Character) onConditionApplied(
	ctx context.Context, bus events.EventBus, event dnd5eEvents.ConditionAppliedEvent,
) error {
	// Only process events for this character
	if event.Target.GetID() != c.id {
		return nil
	}

	// ONE CONDITION PER IDENTITY. A condition arriving at an address this
	// sheet already holds replaces what is there: the old one comes off
	// through the removal topic, which detaches its subscriptions, before the
	// new one is applied. The address is conditions.ConditionAddressOf —
	// member, ref and source — the identity resolution's replaceSameAddress
	// and the effect rows both use, so a different caster's Bless keeps its
	// own instance. This is the path a directly activated ability (Hide, Help,
	// a feature) takes with nothing in between; resolution's deliveries have
	// already cleared the address and find nothing here.
	//
	// It is an application rule, not an attachment rule: loading an existing
	// effect onto a transient bus never comes through here, so it never
	// removes that effect.
	//
	// A condition that cannot name itself has no address; the door refuses it
	// before anything is replaced or subscribed.
	if err := requireNameable(event.Condition, c.id); err != nil {
		return err
	}
	address := conditions.ConditionAddressOf(c.id, event.Condition)
	for _, existing := range c.conditions {
		if existing == event.Condition || conditions.ConditionAddressOf(c.id, existing) != address {
			continue
		}
		if err := dnd5eEvents.ConditionRemovedTopic.On(bus).Publish(ctx, dnd5eEvents.ConditionRemovedEvent{
			MemberID: c.id, ConditionRef: address.ConditionRef, SourceID: address.SourceID, Reason: "replaced",
		}); err != nil {
			return err
		}
		break
	}

	// Apply the condition (subscribes to events)
	if err := event.Condition.Apply(ctx, bus); err != nil {
		// Clean up any partial subscriptions to avoid resource leaks
		_ = event.Condition.Remove(ctx, bus)
		return rpgerr.Wrapf(err, "failed to apply condition")
	}

	// The sheet's own door decides, so this handler holds no copy of the rule.
	// A refusal here means the condition subscribed and must be unsubscribed:
	// the same rollback the Apply failure above performs.
	if err := c.addCondition(event.Condition); err != nil {
		_ = event.Condition.Remove(ctx, bus)
		return err
	}

	// ToData serializes conditions, so a sheet that gained one and did not go
	// dirty is a sheet whose new condition never gets written down.
	c.dirty = true

	return nil
}

// addCondition is THE DOOR: it is where a condition arrives from outside this
// package, and where the sheet decides whether to keep it.
//
// [dnd5eEvents.ConditionBehavior.Ref]'s contract is that it returns the same
// ref its ToJSON embeds, and "must never return nil". A nil one breaks that in
// a way that is invisible exactly where it matters: removals are matched by
// ref, so a nameless condition would sit here unremovable while every removal
// aimed at it reported success. Checking once, on the way in, is what lets
// onConditionRemoved match on Ref() without asking again. Kirk's ruling: "if
// we protect the construction, we don't need to worry about the nil."
func (c *Character) addCondition(condition dnd5eEvents.ConditionBehavior) error {
	if err := requireNameable(condition, c.id); err != nil {
		return err
	}

	c.conditions = append(c.conditions, condition)

	return nil
}

// requireNameable refuses a condition that cannot name itself.
//
// The type is named in the error because the condition cannot name itself —
// that is the whole defect — so %T is the only identification available.
func requireNameable(condition dnd5eEvents.ConditionBehavior, sheetID string) error {
	if condition == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "nil condition")
	}

	if condition.Ref() == nil {
		return rpgerr.Newf(rpgerr.CodeInvalidArgument,
			"condition %T returns a nil Ref, so it could never be matched by a removal on sheet %s",
			condition, sheetID)
	}

	return nil
}

// onConditionRemoved handles ConditionRemovedEvent.
//
// It asks each condition for its own [dnd5eEvents.ConditionBehavior.Ref]
// rather than round-tripping it through ToJSON to recover the same string.
// The round trip predated conditions being able to name themselves
// (rpg-toolkit#971), and it could fail: a condition whose ToJSON errored
// returned from the middle of the list, so every removal already applied was
// kept, every one after it was skipped, and the removal itself was dropped
// silently. The monster keeper has asked the direct question all along.
//
// It asks WITHOUT CHECKING for nil, because nothing nameless is on the sheet.
// [Character.addCondition] refuses one on the bus path — the only path an
// arbitrary implementation arrives by — and the load path constructs solely
// through conditions.LoadJSON, every type of which is pinned to a non-nil ref
// by TestEveryConditionRefMatchesItsToJSON. A guard here would run once per
// condition per removal to re-establish what those two already settle.
//
// bus is the one the sheet was attached to, handed down from the [SheetKeeper]
// for the reason [Character.onConditionApplied] takes it: a condition detached
// on a different bus than the one that delivered the event would leave its
// subscriptions exactly where they were.
func (c *Character) onConditionRemoved(
	ctx context.Context, bus events.EventBus, event dnd5eEvents.ConditionRemovedEvent,
) error {
	// Only process events for this member
	if event.MemberID != c.id {
		return nil
	}

	filtered := make([]dnd5eEvents.ConditionBehavior, 0, len(c.conditions))
	var detachErrs []error
	for _, cond := range c.conditions {
		// All three identity fields match exactly. An empty source names only a
		// condition that has no source qualifier and is never a wildcard.
		if !conditions.ConditionRemovalMatches(conditions.ConditionRemovalMatchesInput{MemberID: c.id, Condition: cond, Event: event}) {
			filtered = append(filtered, cond)
			continue
		}

		// AND UNSUBSCRIBE IT. Dropping the behavior from this slice is only
		// half of honouring the fact: a condition that stays subscribed keeps
		// answering chains from a list it is no longer in. Invisible while the
		// only publishers were conditions ending THEMSELVES — they call their
		// own Remove right after publishing — and the first thing to trip it
		// is an owner ending somebody else's condition.
		//
		// IsApplied guards the double call, so the self-ending path is
		// unchanged: a condition that already detached reports false and this
		// does nothing.
		if cond.IsApplied() {
			if err := cond.Remove(ctx, bus); err != nil {
				detachErrs = append(detachErrs, err)
			}
		}
	}

	if len(filtered) != len(c.conditions) {
		// Same reason as onConditionApplied: what ToData writes has changed.
		c.dirty = true
	}
	c.conditions = filtered

	// A raise that ended lowers the maximum; current hit points above it are
	// capped there. Read after filtering, so the removed condition is not
	// counted.
	capErr := c.capHitPointsAtMaximum()

	if len(detachErrs) > 0 {
		return rpgerr.Wrapf(errors.Join(append(detachErrs, capErr)...),
			"failed to detach %d removed condition(s) %s from character %s",
			len(detachErrs), event.ConditionRef, c.id)
	}

	return capErr
}

// ConcentrationView is a detached view of the composed maintenance claim.
// Held is explicit; malformed or multiple claims are errors, not absence.
type ConcentrationView struct {
	Held       bool
	SourceRef  string
	SourceName string
	Owner      dnd5eEvents.ConditionAddress
	ChildCount int
}

// Concentration asks the maintenance protocol without asserting a concrete
// condition type or reconstructing state from persisted JSON.
func (c *Character) Concentration() (ConcentrationView, error) {
	out, err := conditions.ConcentrationHeld(&conditions.ConcentrationQueryInput{Conditions: c.conditions})
	if err != nil {
		return ConcentrationView{}, err
	}
	if !out.Held {
		return ConcentrationView{}, nil
	}
	return ConcentrationView{Held: true, SourceRef: out.Info.SourceRef.String(), SourceName: out.Info.SourceName,
		Owner: out.Info.Owner, ChildCount: out.Info.ChildCount}, nil
}

// onConditionStateChanged records that a condition hanging on this sheet
// changed its own persisted state.
//
// Marking dirty is the whole response, and it is the one thing the condition
// could not do for itself: it already wrote the field, on itself, and ToData
// serializes that field as part of this character. What only the sheet knows
// is that it is about to be handed back to resolution, which keeps just the
// participants reporting IsDirty.
//
// Unconditional, unlike onConditionRemoved's guarded set below: a condition
// publishes this only when something actually changed, because the old value
// is still in hand at the publish site and gone by the time it gets here.
func (c *Character) onConditionStateChanged(
	_ context.Context, event dnd5eEvents.ConditionStateChangedEvent,
) error {
	// Only process events for this character
	if event.MemberID != c.id {
		return nil
	}

	c.dirty = true

	return nil
}

// onSpendRequested debits this character's action economy on behalf of an
// effect that cannot reach it.
//
// It APPLIES rather than adjudicates. The publisher checked affordability
// before asking — combat.Pay's contract is that a debit past a passed check
// cannot fail — and SpendSlots itself refuses nothing. Re-running the gate
// here would put one rule in two places and let them disagree.
//
// No dirty set: [Character.SpendSlots] marks the sheet itself, because the
// debit IS the persisted change. Saying so twice would only make it look like
// two facts.
func (c *Character) onSpendRequested(_ context.Context, event dnd5eEvents.SpendRequestedEvent) error {
	// Only process events for this character
	if event.MemberID != c.id {
		return nil
	}

	c.SpendSlots(event.ActionType, event.Amount)

	return nil
}

// onHealingReceived handles HealingReceivedEvent and publishes the actual
// post-clamp result after updating the character's sheet.
func (c *Character) onHealingReceived(
	ctx context.Context, bus events.EventBus, event dnd5eEvents.HealingReceivedEvent,
) error {
	// Only process events for this character
	if event.TargetID != c.id {
		return nil
	}
	if event.Amount < 0 {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "healing amount cannot be negative")
	}
	if c.lifeState() == combat.LifeStateDead {
		return rpgerr.New(rpgerr.CodeInvalidState, "dead characters cannot receive ordinary healing")
	}

	// A calculation-bearing publisher must agree with itself before this sheet
	// moves: the trace is validated and the requested amount must equal the
	// calculation's authoritative total. Both checks precede every mutation so
	// invalid input leaves HP, death saves, and the dirty mark untouched.
	if event.Calculation != nil {
		if err := dnd5eEvents.ValidateRollCalculation(event.Calculation); err != nil {
			return rpgerr.WrapWithCode(err, rpgerr.CodeInvalidArgument, "healing calculation is invalid")
		}
		if event.Amount != event.Calculation.Total {
			return rpgerr.Newf(rpgerr.CodeInvalidArgument,
				"healing amount %d does not match calculation total %d",
				event.Amount, event.Calculation.Total)
		}
	}

	// Healing caps at the effective maximum: a held raise is room to heal into.
	maximum, err := c.effectiveMaxHitPoints()
	if err != nil {
		return err
	}

	hpBefore := c.hitPoints

	// Apply healing: add Amount to hitPoints, cap at the effective maximum
	c.hitPoints += event.Amount
	if c.hitPoints > maximum {
		c.hitPoints = maximum
	}

	// Any healing that raises a Dying or Stabilized character above zero also
	// clears the authoritative death-save progress. Life state is derived from
	// those two facts; no condition gets a second write.
	if hpBefore <= 0 && c.hitPoints > 0 {
		c.deathSaveState = &saves.DeathSaveState{}
	}

	// HP is persisted, and ApplyDamage marks dirty for the same reason. This
	// precedes publication so a failing observer cannot erase the landed heal.
	c.dirty = true

	var sourceRef *core.Ref
	if event.SourceRef != nil {
		clone := *event.SourceRef
		sourceRef = &clone
	}

	// Legacy publishers (Hit Dice) carry their roll facts as scalars with no
	// calculation. The owner mirrors them onto the applied fact only then: a
	// calculation-bearing request leaves both scalars zero, because the
	// calculation clone is the roll record and the two never coexist.
	var appliedRoll, appliedModifier int
	if event.Calculation == nil {
		appliedRoll, appliedModifier = event.Roll, event.Modifier
	}

	return dnd5eEvents.HealingAppliedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingAppliedEvent{
		TargetID:    c.id,
		Requested:   event.Amount,
		Applied:     c.hitPoints - hpBefore,
		HPBefore:    hpBefore,
		HPAfter:     c.hitPoints,
		Roll:        appliedRoll,
		Modifier:    appliedModifier,
		SourceRef:   sourceRef,
		SourceName:  event.SourceName,
		Calculation: dnd5eEvents.CloneRollCalculation(event.Calculation),
	})
}

// dropCondition takes a condition back off the sheet by identity.
//
// By identity rather than by ref because this runs when a condition failed to
// apply, and the sheet may legitimately carry two conditions with the same ref
// — only the one instance that failed should leave.
func (c *Character) dropCondition(behavior dnd5eEvents.ConditionBehavior) {
	for i, cond := range c.conditions {
		if cond == behavior {
			c.conditions = append(c.conditions[:i], c.conditions[i+1:]...)
			return
		}
	}
}

// forgetSubscriptions drops the given subscription IDs from the character's
// list, so that the sheet stops claiming hooks a [SheetKeeper.Remove] already
// revoked.
func (c *Character) forgetSubscriptions(revoked []string) {
	if len(revoked) == 0 || len(c.subscriptionIDs) == 0 {
		return
	}

	gone := make(map[string]struct{}, len(revoked))
	for _, id := range revoked {
		gone[id] = struct{}{}
	}

	kept := make([]string, 0, len(c.subscriptionIDs))
	for _, id := range c.subscriptionIDs {
		if _, ok := gone[id]; !ok {
			kept = append(kept, id)
		}
	}
	c.subscriptionIDs = kept
}

// calculateArmorAC creates an AC component for equipped armor
func calculateArmorAC(armorItem *armor.Armor) combat.ACComponent {
	return combat.ACComponent{
		Type: combat.ACSourceArmor,
		Source: &core.Ref{
			Module: refs.Module,
			Type:   "armor",
			ID:     armorItem.ID,
		},
		Value: armorItem.AC,
	}
}

// calculateDexModifier calculates the DEX modifier to add to AC, respecting armor's MaxDexBonus cap
func (c *Character) calculateDexModifier(armorItem *armor.Armor) int {
	// The cap is the armour catalogue's rule ([armor.ArmorClass]); the
	// character only keeps the base and the DEX part as separate components.
	return armorItem.DexContribution(c.abilityScores.Modifier(abilities.DEX))
}

// calculateShieldAC creates an AC component for an equipped shield
func calculateShieldAC(shieldItem *armor.Armor) combat.ACComponent {
	return combat.ACComponent{
		Type: combat.ACSourceShield,
		Source: &core.Ref{
			Module: refs.Module,
			Type:   "armor",
			ID:     shieldItem.ID,
		},
		Value: shieldItem.AC,
	}
}

// EffectiveAC calculates the character's armor class with detailed breakdown.
//
// # It refuses rather than guesses
//
// The fold rides the bus parked on the sheet, so a sheet that was never
// attached has no subscribers and every AC contributor is silently absent —
// Unarmored Defense, the fighting styles, Shield. The number that comes back
// from that is not a smaller answer, it is a WRONG one, and it is wrong in the
// most plausible direction there is: exactly base armour, which reads like a
// character who simply has no features.
//
// That is how a monk fought at 10+DEX with Unarmored Defense attached and
// nobody noticed, and it is the same shape as rpg-api#842. So an unattached
// sheet is an error here, not a fallback. Chain failures are returned for the
// same reason: this used to swallow both the publish and the execute error and
// return whatever the breakdown happened to hold, which meant a broken
// contributor degraded the total instead of failing the read.
//
// Attached is not always enough. A contributor that reads its holder out of
// the installed cast — Unarmored Defense reads WIS or CON — refuses the fold
// with [gamectx.ErrNotInCast] when no cast holding this character is on ctx,
// and that refusal is returned here. Attaching the sheet to a fresh bus and
// folding on a bare context is therefore an error for a monk or barbarian, not
// base armour (rpg-toolkit#1965). The cast is installed by resolution's one
// door; a caller holding a record asks resolution.ProjectCharacter, which
// loads, attaches, installs the cast and folds in one call.
//
// Callers holding a sheet from the bus-free [Load] must [Attach] it before
// asking. The sheet stores no armour class: this fold is the only answer.
func (c *Character) EffectiveAC(ctx context.Context) (*combat.ACBreakdown, error) {
	if c.bus == nil {
		return nil, rpgerr.New(rpgerr.CodePrerequisiteNotMet,
			"effective AC needs an attached sheet: this character is on no bus, "+
				"so every condition and feature that contributes AC is absent")
	}

	breakdown := c.SheetAC()
	shieldItem := c.GetEquippedSlot(SlotOffHand).AsArmor()

	// Fire ACChain event for conditions and features to modify
	acEvent := &combat.ACChainEvent{
		CharacterID: c.id,
		Breakdown:   breakdown,
		HasArmor:    c.WearsArmor(),
		HasShield:   shieldItem != nil && shieldItem.Category == armor.CategoryShield,
	}

	// Create and publish through AC chain
	acChain := events.NewStagedChain[*combat.ACChainEvent](combat.ModifierStages)
	acTopic := combat.ACChain.On(c.bus)

	modifiedChain, err := acTopic.PublishWithChain(ctx, acEvent, acChain)
	if err != nil {
		return nil, rpgerr.Wrapf(err, "publish AC chain for character %s", c.id)
	}

	finalEvent, err := modifiedChain.Execute(ctx, acEvent)
	if err != nil {
		return nil, rpgerr.Wrapf(err, "fold AC chain for character %s", c.id)
	}

	return finalEvent.Breakdown, nil
}

// SheetAC is this character's armor class from the sheet alone: worn armor
// (or the unarmored base of 10), the Dexterity modifier that armor allows,
// and a shield in the off hand, labelled as [Character.EffectiveAC] labels
// them. It is the breakdown EffectiveAC builds before it folds
// [combat.ACChain], so it needs no bus and cannot fail.
//
// Deliberately left out is everything that arrives on that chain, all of it
// conditions today: Fighting Style (Defense), Shield of Faith and Unarmored
// Defense. A sheet that holds them reads lower here than through
// EffectiveAC, by design: the courier adds the held statuses on top of this
// number. Each call returns a new breakdown the caller may change.
func (c *Character) SheetAC() *combat.ACBreakdown {
	breakdown := &combat.ACBreakdown{
		Total:      0,
		Components: []combat.ACComponent{},
	}

	// Check for equipped armor
	armorItem := c.GetEquippedSlot(SlotArmor).AsArmor()

	// Check for equipped shield (shields are armor type in off-hand)
	shieldItem := c.GetEquippedSlot(SlotOffHand).AsArmor()

	// Calculate base AC
	if armorItem != nil {
		// Wearing armor: use armor's AC
		breakdown.AddComponent(calculateArmorAC(armorItem))

		// Add DEX modifier, respecting armor's MaxDexBonus cap
		dexMod := c.calculateDexModifier(armorItem)
		if dexMod != 0 {
			breakdown.AddComponent(combat.ACComponent{
				Type:   combat.ACSourceAbility,
				Source: refs.Abilities.Dexterity(),
				Value:  dexMod,
			})
		}
	} else {
		// Unarmored: base 10 + full DEX
		breakdown.AddComponent(combat.ACComponent{
			Type:   combat.ACSourceBase,
			Source: nil,
			Value:  10,
		})

		dexMod := c.calculateDexModifier(nil)
		if dexMod != 0 {
			breakdown.AddComponent(combat.ACComponent{
				Type:   combat.ACSourceAbility,
				Source: refs.Abilities.Dexterity(),
				Value:  dexMod,
			})
		}
	}

	// Add shield bonus if equipped
	if shieldItem != nil && shieldItem.Category == armor.CategoryShield {
		breakdown.AddComponent(calculateShieldAC(shieldItem))
	}

	return breakdown
}

// WearsArmor reports whether armor occupies the armor slot: the "wearing
// armor" fact [Character.EffectiveAC] hands the AC chain, which Fighting
// Style (Defense) and Unarmored Defense read. A shield alone is not armor;
// see [Character.HasShieldEquipped] for that.
func (c *Character) WearsArmor() bool {
	return c.GetEquippedSlot(SlotArmor).AsArmor() != nil
}

// SpellSaveDC is the difficulty class of a saving throw against this
// character's spells: 8 + proficiency bonus + spellcasting ability modifier.
//
// # The caster answers it, not a formula over an event
//
// Every other difficulty class in this rulebook is a [saves.DCSource] because
// it derives at resolution time from the blow that triggered the save. A spell
// save DC derives from nothing a machine sees — it is known before the door
// opens — so it is a property of the sheet and travels to a gate as a static
// number. That is also what the player must read: "DC 13", not "some number".
//
// # Zero means this class casts nothing
//
// A fighter has no spellcasting ability and gets 0, which is not a DC anybody
// could roll against: [saves.SaveGate.Validate] refuses a static DC of zero or
// less, so a gate built on this answer fails closed and loudly rather than
// resolving into a silent auto-success.
func (c *Character) SpellSaveDC() int {
	classData := classes.ClassData[c.classID]
	if classData == nil || classData.SpellcastingAbility == "" {
		return 0
	}

	return spellSaveDCBase + c.ProficiencyBonus() + c.GetAbilityModifier(classData.SpellcastingAbility)
}

// KnownCantrips returns the cantrips this character knows, as content refs.
//
// A COPY, refs included. The sheet hands out identities rather than its own
// pointers: a caller that mutated one would rewrite what this character knows
// from the outside, and core.Ref is a mutable struct.
func (c *Character) KnownCantrips() []*core.Ref { return cloneSpellRefs(c.knownCantrips) }

// KnownSpells returns leveled spell access (Cleric preparations plus domain
// grants, or known/spellbook spells for other classes), as content
// refs, under [Character.KnownCantrips]'s copying rule.
func (c *Character) KnownSpells() []*core.Ref { return cloneSpellRefs(c.knownSpells) }

// cloneSpellRefs deep-copies a known-spell list.
func cloneSpellRefs(refList []*core.Ref) []*core.Ref {
	if refList == nil {
		return nil
	}
	out := make([]*core.Ref, 0, len(refList))
	for _, ref := range refList {
		if ref == nil {
			continue
		}
		clone := *ref
		out = append(out, &clone)
	}
	return out
}

// spellRefStrings renders a known-spell list as the canonical strings the
// sheet persists. Nil stays nil, so "knows nothing" and "was never asked" are
// the same absent field rather than an empty list that reads as a decision.
func spellRefStrings(refList []*core.Ref) []string {
	if len(refList) == 0 {
		return nil
	}
	out := make([]string, 0, len(refList))
	for _, ref := range refList {
		if ref == nil {
			continue
		}
		out = append(out, ref.String())
	}
	return out
}
