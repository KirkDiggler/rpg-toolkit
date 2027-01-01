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
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/backgrounds"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character/choices"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/classes"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combatabilities"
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

	// resources are the character's own pools, by resource key: one engine
	// pool (pools.Pool). A class pool is built from its row with its size
	// resolved and its refill lines copied from the row; a rest raises its
	// event at the whole pool (recoverOnRest). Read through ResourceStatus,
	// spent through UseResource; never handed out.
	resources pools.Pool

	// Features (rage, second wind, etc) grant capacity and conditions.
	features []features.Feature

	// Combat abilities (Attack, Dash, Dodge, Disengage) consume action economy to grant capacity.
	combatAbilities []combatabilities.CombatAbility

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

// Subclass returns this character's subclass, or empty below the level its
// class chooses one: a cleric's domain from creation, a fighter's Martial
// Archetype from the level 3 [Character.Advance] chose it at. It is the
// value [Data.SubclassID] saves.
func (c *Character) Subclass() classes.Subclass {
	return c.subclassID
}

// ClassLevels answers the frame's class-levels fact from this character's
// level record: one entry per class it has taken levels in, in the order each
// class was first taken, always known. Resolution fills
// [contributions.Frame.ActorClassLevels] with it for a character actor; a
// monster's sheet answers the same type, known and empty. It is asked each
// time a frame is built and never stored.
func (c *Character) ClassLevels() contributions.ClassLevels {
	return classLevelsOf(c.levels)
}

// classLevelsOf is the class-levels fact of a level record
// ([Character.ClassLevels]).
func classLevelsOf(levels []LevelEntry) contributions.ClassLevels {
	var held []contributions.ClassLevel
	for _, entry := range levels {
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
		if len(entry.Choices) > 0 {
			clone.Choices = cloneChoices(entry.Choices)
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

// GetSpeed returns the character's base walking speed in feet from their
// race and subrace ([races.Speed]: a Wood Elf's 35): the speed before any
// status. The speed the character has now (Unarmored
// Movement added, exhaustion's halving) is a question its statuses answer:
// [status.SheetRead].Speed, read with [Character.SheetFacts].
//
// A sheet made by Load or Finalize always has a race the catalogue holds.
// One built in place (a test's &Character{}, a nil sheet) has none, and
// knows no speed: it answers 0, never a nil dereference.
func (c *Character) GetSpeed() int {
	if c == nil {
		return 0
	}
	return races.Speed(c.raceID, c.subraceID)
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
// and applies no rule to it. Rules stay in resolution, where the check
// chain lives (rulebooks/dnd5e/resolution); the sheet answers only
// questions about itself. What training means at the table (today: an
// untrained check adds no bonus, and nothing more) is the check's to apply.
// A sheet that decided a rule from its training would spread the rule
// across the sheet, the check and the offer.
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

// ReadPassivePerception is the character's passive Perception score: 10
// plus her Perception modifier, with what her held statuses add to a
// Perception check (Jack of All Trades when she is untrained in it, the
// same number [Character.SkillChecks] shows), or zero when a held status
// takes noticing away. What only the roll can say is not in it, and is
// named on the Perception row ([SkillCheck].Left).
//
// Errors: her held statuses cannot be read (one the reading game does not
// have, [status.ErrNotInGame]; a step reading a number the sheet lacks). A
// caller that uses the score as a number to beat refuses in words on it:
// a zero would let every Stealth beat her.
//
// A host that reads the creature's statuses asks [status.SheetRead.PassivePerception]
// with this number: a status that takes noticing away is read there.
func (c *Character) ReadPassivePerception() (int, error) {
	cannot, err := c.CannotNotice()
	if err != nil {
		return 0, err
	}
	if cannot.CannotNotice {
		return 0, nil
	}
	read, err := c.skillBonuses(skills.Perception)
	if err != nil {
		return 0, err
	}
	return 10 + c.GetSkillModifier(skills.Perception) + sumSourced(read.Bonuses), nil
}

// PassivePerception is [Character.ReadPassivePerception] without its
// error, as [combat.Combatant] asks it: zero when her held statuses cannot
// be read, which is a silent blindness to a caller that uses it as the
// number to beat (resolution's watcher, session's listening). It stays only
// while the interface needs it: every caller moves to
// ReadPassivePerception and refuses in words, and then it goes.
func (c *Character) PassivePerception() int {
	passive, err := c.ReadPassivePerception()
	if err != nil {
		return 0
	}
	return passive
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
	// Refilled names every resource the rest refilled: one with a refill
	// line on the short rest whose current count rose. See
	// [LongRestOutput.Refilled] for how each is named.
	Refilled []*core.Ref
}

// ShortRest is one short rest, as one character operation (PHB p.186).
//
// Each hit die spent rolls the character's class hit die plus its
// Constitution modifier, each die floored at zero on its own (the letter),
// and heals the sum up to maximum hit points. Then the short rest's event is
// raised once at the character's pools, each pool filling by its line on
// that event, and the rest event goes out to whoever subscribes (no pool
// does). A pool fills on the events its lines name and on no other: no verb
// names a pool, so Second Wind refills because its pool has a short rest
// line, and Rage does not because its pool has only a long rest line.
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

	hitDiceLeft, hitDiceMax, _ := c.ResourceStatus(resources.HitDice)
	if input.HitDice > 0 && hitDiceMax == 0 {
		return nil, rpgerr.New(rpgerr.CodeNotFound, "character has no hit dice")
	}
	if hitDiceLeft < input.HitDice {
		return nil, rpgerr.Newf(rpgerr.CodeResourceExhausted,
			"not enough hit dice: have %d, asked to spend %d", hitDiceLeft, input.HitDice)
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
		if err := c.drainPool(resources.HitDice, input.HitDice); err != nil {
			return nil, rpgerr.Wrapf(err, "failed to spend hit dice")
		}
	}

	c.recoverOnRest(status.ShortRest, coreResources.ResetShortRest)

	// Unconditional rather than only when a pool actually moved: the rest event
	// published below may reach a subscriber that changes the sheet, and a
	// rest that changed nothing costs one redundant write while a rest that
	// changed something silently would cost the party its ki.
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

	refilled, err := c.refilledSince(before, status.ShortRest)
	if err != nil {
		return nil, err
	}

	hitDiceLeft, _, _ = c.ResourceStatus(resources.HitDice)
	return &ShortRestOutput{
		Refilled:         refilled,
		HitDiceSpent:     input.HitDice,
		HitDiceRemaining: hitDiceLeft,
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
	// Asked before a die is thrown, so a status the sheet cannot read
	// refuses the rest before anything is rolled or spent.
	answers, err := c.hitDiceAnswers()
	if err != nil {
		return nil, err
	}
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

	components, err = c.hitDiceStatusLines(ctx, components, answers, roller)
	if err != nil {
		return nil, err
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

// recoverOnRest raises the rest's event once at the character's pools
// (pools.Pool.Raised), with the character's named numbers
// ([classes.Numbers]): each pool with a refill line on that event fills by
// its line, and every other pool is left as it was. The verb asks no pool
// what kind it is and holds no rule about any pool by name; the lines came
// from the rulebook's rows when the pool was built. event is the word the
// status rulebook raises for the rest (status.ShortRest, status.LongRest).
// Item pools refill by their own restore_on (restoreItemPools), told rest.
//
// Every pool a feature spends (Second Wind, Action Surge, Rage, ki, Bardic
// Inspiration) is a character-owned pool, so this refills it. A held
// status's own uses are not here: they refill or end on status.ShortRest or
// status.LongRest, which resolution's courier carries to the status.
func (c *Character) recoverOnRest(event effects.Subject, rest coreResources.ResetType) {
	c.resources = c.resources.Raised(string(event), c.poolNumbers())
	c.restoreItemPools(rest)
}

// poolNumbers is the character's named numbers ([classes.Numbers]) at its
// own levels: its level in each class of its record, its character level,
// and its ability modifiers.
func (c *Character) poolNumbers() map[string]int {
	return numbersAt(c, "", 0, c.GetLevel())
}

// LongRestOutput is what a long rest did.
type LongRestOutput struct {
	// Refilled names every resource the rest refilled: one with a refill
	// line on the long rest whose current count rose. A pool a feature reports is named by the feature's ref
	// ("dnd5e:features:second_wind", "dnd5e:features:rage"); a character
	// pool no feature reports, by its key ("dnd5e:resources:spell_slots_1").
	// Hit dice are not listed: their return is counted on its own. Sorted,
	// fresh refs; nil when nothing rose.
	Refilled []*core.Ref
}

// LongRest performs a long rest, restoring HP to maximum and raising the
// long rest once at the sheet's pools: each pool with a refill line on the
// long rest fills by that line, and a pool with none is left as it is. It
// publishes RestEvent for whoever subscribes (no pool does), then
// leaves any prior combat turn, and reports which resources refilled.
// A held status's rest ending is not this: it is the status's own ending
// on status.LongRest, which the courier carries to it.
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

	// The long rest is raised at the pools; each fills by its own line.
	c.recoverOnRest(status.LongRest, coreResources.ResetLongRest)

	// Covers the hit-point, death-save, and resource writes above in one
	// place, because a rest is one change to the sheet.
	c.poolChanged()

	// Publish RestEvent for whoever subscribes; no pool does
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

	refilled, err := c.refilledSince(before, status.LongRest)
	if err != nil {
		return nil, err
	}
	return &LongRestOutput{Refilled: refilled}, nil
}

// refillPool is one resource as a rest sees it: its name and its count.
type refillPool struct {
	ref     core.Ref
	current int

	// held is true where the sheet holds the pool: every character-owned
	// pool, a shared one a feature reports included. False for a pool
	// private to a feature, which refills only through its own rest
	// handler — so a rise across the rest is that handler firing.
	held bool
	// refills are the held pool's refill lines.
	refills []pools.Refill
}

// listensFor reports whether the pool's rise across a rest raising event
// is that rest's refill: a pool the sheet holds only when it has a line on
// event; a pool private to a feature always.
func (p refillPool) listensFor(event effects.Subject) bool {
	if !p.held {
		return true
	}
	return slices.ContainsFunc(p.refills, func(line pools.Refill) bool { return line.On == string(event) })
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
		if shared, ok := c.resources[string(out.Status.Resource.Key)]; ok {
			pool.held, pool.refills = true, shared.Refills
		}
		pools[out.Status.Resource.Key] = pool
	}
	for name, resource := range c.resources {
		key := coreResources.ResourceKey(name)
		if key == resources.HitDice {
			continue
		}
		if _, named := pools[key]; named {
			continue
		}
		pools[key] = refillPool{
			ref:     core.Ref{Module: refs.Module, Type: refs.TypeResources, ID: core.ID(key)},
			current: resource.Have,
			held:    true,
			refills: resource.Refills,
		}
	}
	return pools, nil
}

// refilledSince names the pools this rest refilled: those whose count rose
// since the snapshot AND that have a refill line on the rest's event. A pool
// that rose during the rest for any other reason is not a refill. Keys are read
// in a fixed order and the refs sorted, so the list is stable.
func (c *Character) refilledSince(
	before map[coreResources.ResourceKey]refillPool, event effects.Subject,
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
		if !now.listensFor(event) {
			continue
		}
		ref := now.ref
		out = append(out, &ref)
	}
	slices.SortFunc(out, func(a, b *core.Ref) int { return strings.Compare(a.String(), b.String()) })
	return out, nil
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

// Initiative is everything the character adds to initiative, with each
// source: the rules every creature has (Dexterity), read from this sheet's
// ability scores, then each held status's flat bonus, over the game
// [Character.ReadStatusesIn] gave it, by the status's ref and title
// ([status.InitiativeOf]). Nothing it reads from the rules is on the sheet
// or in ToData.
//
// Errors: whatever [status.InitiativeOf] refuses; a held status the
// reading game does not have ([status.ErrNotInGame]).
func (c *Character) Initiative() (*status.InitiativeOutput, error) {
	limits, err := c.StatusLimits()
	if err != nil {
		return nil, err
	}
	return status.InitiativeOf(&status.InitiativeInput{MemberID: c.id, Scores: c.abilityScores, Limits: limits})
}

// CannotMove says whether the character may not move by its own will, and
// the names of the held effects that take moving away. Worked out from this
// sheet's held statuses each time it is asked, over the game
// [Character.ReadStatusesIn] gave it; nothing about it is in ToData but what
// is held.
//
// Errors: a held status the
// reading game does not have ([status.ErrNotInGame]), so a caller that
// treats an error as "cannot" fails closed.
func (c *Character) CannotMove() (*status.CannotMoveOutput, error) {
	limits, err := c.StatusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotMoveOf(limits), nil
}

// CannotAct says whether the character may not act (no action, bonus action or
// reaction of its own), and the names of the held effects that take acting
// away. Worked out from this sheet's held statuses each time it is asked, over
// the game [Character.ReadStatusesIn] gave it.
//
// Errors: a held status the
// reading game does not have, wrapping [status.ErrNotInGame]: "cannot read"
// rather than "cannot act", which [Character.SlotsLeft] takes as cannot.
func (c *Character) CannotAct() (*status.CannotActOutput, error) {
	limits, err := c.StatusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotActOf(limits), nil
}

// CannotNotice says whether the character perceives nothing of what happens
// around it, and the names of the held effects that take noticing away. Worked
// out from this sheet's held statuses each time it is asked
// ([Character.ReadStatusesIn]).
//
// Errors: a held status the
// reading game does not have ([status.ErrNotInGame]).
func (c *Character) CannotNotice() (*status.CannotNoticeOutput, error) {
	limits, err := c.StatusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotNoticeOf(limits), nil
}

// canNotice fails closed for the two sense reads, without changing the sheet.
func (c *Character) canNotice() bool {
	cannot, err := c.CannotNotice()
	return err == nil && !cannot.CannotNotice
}

// CannotSpeak says whether the character may not say a line or answer one, and
// the names of the held effects that take speaking away. Worked out from this
// sheet's held statuses each time it is asked ([Character.ReadStatusesIn]).
//
// Errors: a held status the
// reading game does not have ([status.ErrNotInGame]).
func (c *Character) CannotSpeak() (*status.CannotSpeakOutput, error) {
	limits, err := c.StatusLimits()
	if err != nil {
		return nil, err
	}
	return status.CannotSpeakOf(limits), nil
}

// GetHitPoints returns the character's current hit points
func (c *Character) GetHitPoints() int {
	return c.hitPoints
}

// GetMaxHitPoints returns the character's effective hit point maximum: the
// stored base (what creation and levelling set and ToData persists) plus what
// every held status raises it by, summed at each read with no cache.
//
// A held status the reading game does not have falls back to the base; the
// readers that can return an error (healing, long rest, the status view) do,
// through [Character.effectiveMaxHitPoints]. A level and creation never grow
// current hit points from this fallback: they refuse a maximum they cannot
// read ([Character.maximumGrowth]).
func (c *Character) GetMaxHitPoints() int {
	maximum, err := c.effectiveMaxHitPoints()
	if err != nil {
		return c.maxHitPoints
	}
	return maximum
}

// effectiveMaxHitPoints is the stored base plus every held status's raise
// ([Character.ReadStatusesIn]); a status the reading game does not have is
// an error, and [Character.GetMaxHitPoints] falls back to the base.
// Every READ of the maximum goes through here; every WRITE (creation,
// levelling, load, save) touches only the base field.
func (c *Character) effectiveMaxHitPoints() (int, error) {
	return c.maximumOf(maximumSheet{base: c.maxHitPoints, levels: c.levels, held: c.statuses})
}

// maximumSheet is what the effective hit point maximum is read from: the
// stored base, the level record (which names the numbers a raise reads,
// "sorcerer_level") and the held statuses. A level builds the sheet it will
// make once, reads its maximum before anything is committed, and commits
// that same value ([Character.commitLevel]), so what was read is what is
// written.
type maximumSheet struct {
	base   int
	levels []LevelEntry
	held   []status.Data
}

// maximumOf is the effective hit point maximum of sheet: its base plus every
// held status's raise, read over the game the host gave the character, or
// the rulebook's when it gave none ([Character.StatusLimits]).
//
// Errors: a held status the reading game cannot read, a world's status with
// no game given first among them; the raise it would add is unknown, so no
// maximum is answered.
func (c *Character) maximumOf(sheet maximumSheet) (int, error) {
	limits, err := c.limitsOf(sheet.held, c.numbersAt(sheet.levels))
	if err != nil {
		return 0, err
	}
	maximum := sheet.base
	for _, raise := range limits.MaxHitPoints {
		maximum += raise.Amount
	}
	return maximum, nil
}

// maximumGrowth is how much the effective hit point maximum grows from
// before to after, each read with [Character.maximumOf]: the one measure
// [Character.hitPointsFollowTheMaximum] applies.
//
// Errors: either maximum cannot be read (a world's status held and the
// character not given its game, [Character.ReadStatusesIn]), coded
// [rpgerr.CodeInternal]. Growth is then
// unknown, and a caller refuses rather than move current hit points by a
// guess: the base-only fallback of [Character.GetMaxHitPoints] would drop
// a raise's growth for good.
func (c *Character) maximumGrowth(before, after maximumSheet) (int, error) {
	from, err := c.maximumOf(before)
	if err != nil {
		return 0, unreadableMaximum(err)
	}
	to, err := c.maximumOf(after)
	if err != nil {
		return 0, unreadableMaximum(err)
	}
	return to - from, nil
}

// unreadableMaximum is [Character.maximumGrowth]'s refusal, coded
// [rpgerr.CodeInternal]: the host did not give the character the game its
// statuses play in ([Character.ReadStatusesIn]), a wiring fault and not the
// player's bad request.
func unreadableMaximum(err error) error {
	return rpgerr.WrapWithCode(err, rpgerr.CodeInternal,
		"the hit point maximum cannot be read, so its growth is unknown")
}

// hitPointsFollowTheMaximum is the one rule for current hit points when the
// sheet's own growth raises the maximum: current rises by grew, as much as
// the effective maximum grew ([Character.maximumGrowth], which refuses a
// maximum it cannot read). Creation applies it once from the base maximum
// it set current to, so a raise held from the start is full (a Draconic
// sorcerer's 9 of 9); each level applies it from the maximum before the
// level, so the level's gain and any raise that grew with it (one more for
// a sorcerer level) both reach current. A damaged character rises by the
// growth, not to full.
//
// It never lifts a character off zero: one at zero hit points is dying, and
// standing them up while their death saves stay on the sheet would be
// healing dressed as arithmetic. A maximum that did not grow changes
// nothing. A raise gained any other way (a status given in play) does not
// come through here and does not move current; a raise that ends lowers it
// ([Character.capHitPointsAtMaximum]).
func (c *Character) hitPointsFollowTheMaximum(grew int) {
	if grew <= 0 || c.hitPoints <= 0 {
		return
	}
	c.hitPoints += grew
}

// capHitPointsAtMaximum lowers current hit points to the effective maximum
// when a raise has ended, marking the sheet changed. A raise gained in play
// never moves current hit points; the sheet's own growth does, through
// [Character.hitPointsFollowTheMaximum].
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
// The load path deliberately does not call this: loadResources rebuilds
// pools at the values they were read from, so the sheet already matches
// storage, and marking there would make every loaded
// sheet write itself back over what it was read from.
func (c *Character) poolChanged() {
	c.dirty = true
}

// ResourceStatus implements features.ResourceReader by reading the
// character's own pool with presence: what is left, the size, and whether
// the sheet holds the pool at all. A key the sheet does not carry reports
// ok=false, so a feature's Status (and the StatusView projection) can tell
// a missing pool from an empty one and fail loudly rather than silently
// reporting zeros. It is the one way to read a pool; the sheet hands none
// out.
func (c *Character) ResourceStatus(key coreResources.ResourceKey) (int, int, bool) {
	r, ok := c.resources[string(key)]
	if !ok {
		return 0, 0, false
	}
	return r.Have, r.Max, true
}

// IsResourceAvailable implements coreResources.ResourceAccessor.
// Returns true if the resource exists and has at least 1 use remaining.
func (c *Character) IsResourceAvailable(key coreResources.ResourceKey) bool {
	have, _, ok := c.ResourceStatus(key)
	return ok && have > 0
}

// UseResource implements coreResources.ResourceAccessor: it drains exactly
// amount from the pool through pools.Pool.Apply and marks the sheet dirty.
// It refuses, spending nothing, a negative amount, a key the sheet does not
// hold (CodeNotFound), and an amount larger than what is left.
func (c *Character) UseResource(key coreResources.ResourceKey, amount int) error {
	if err := c.drainPool(key, amount); err != nil {
		return err
	}

	// The choke point every feature spend goes through — rage charges, ki for
	// Flurry of Blows, Patient Defense, Step of the Wind — so this one line is
	// what makes those spends survive the write-back.
	c.poolChanged()

	return nil
}

// drainPool takes exactly amount from the pool under key, or nothing: a
// negative amount, a key the sheet does not hold and an amount larger than
// what is left are refused with the pool unchanged.
func (c *Character) drainPool(key coreResources.ResourceKey, amount int) error {
	if amount < 0 {
		return fmt.Errorf("cannot use negative amount: %d", amount)
	}
	if _, ok := c.resources[string(key)]; !ok {
		return rpgerr.Newf(rpgerr.CodeNotFound, "resource %s not found", key)
	}
	after, err := c.resources.Apply(pools.Change{Drain: map[string]pools.Amount{string(key): {N: amount}}}, nil)
	if err != nil {
		var short *pools.Short
		if errors.As(err, &short) {
			return fmt.Errorf("insufficient %s: have %d, need %d", key, short.Have, short.Want)
		}
		return rpgerr.Wrapf(err, "failed to use %s", key)
	}
	c.resources = after
	return nil
}

// GetResourceData returns serializable resource data for persistence: each
// pool's count and size. What fills a pool is never saved; it comes from the
// rulebook when the sheet is built or loaded.
func (c *Character) GetResourceData() map[coreResources.ResourceKey]RecoverableResourceData {
	if c.resources == nil {
		return nil
	}

	data := make(map[coreResources.ResourceKey]RecoverableResourceData, len(c.resources))
	for name, resource := range c.resources {
		data[coreResources.ResourceKey(name)] = RecoverableResourceData{
			Current: resource.Have,
			Maximum: resource.Max,
		}
	}
	return data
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

	c.applySlots(next)
	return nil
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
// equipment-bound status whose item left its slot.
//
// It writes in place rather than swapping the map, so the sheet keeps the one
// map it has always held.
func (c *Character) applySlots(next EquipmentSlots) {
	if c.equipmentSlots == nil {
		c.equipmentSlots = make(EquipmentSlots)
	}

	previous := maps.Clone(c.equipmentSlots)
	clear(c.equipmentSlots)
	maps.Copy(c.equipmentSlots, next)

	c.removeReleasedEquipmentStatuses(previous)
}

// UnequipItem removes the item from the specified slot, and any status bound
// to the item it held. It refuses nothing.
func (c *Character) UnequipItem(slot InventorySlot) {
	c.equipmentSlots.Clear(slot)
	c.removeReleasedEquipmentStatuses(nil)
}

// ToData converts the character to its persistent data form.
//
// It returns an error, and no data, when any feature cannot serialize
// itself. It used to skip that entry and return the rest, which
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
		Statuses:            status.CloneAll(c.statuses),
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
		data.Resources = c.GetResourceData()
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
// The subscriptions are the [SheetKeeper]'s two sheet handlers, reached the
// way a character that was built rather than loaded reaches them:
// Draft.Finalize wires the bus into the sheet and then asks it to listen.
func (c *Character) subscribeToEvents(ctx context.Context) error {
	if c.bus == nil {
		return rpgerr.New(rpgerr.CodeInvalidArgument, "character has no event bus")
	}

	return c.SheetKeeper().subscribeSelf(ctx, c.bus)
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

// SheetAC is this character's armor class from the sheet alone: worn armor
// (or the unarmored base of 10), the Dexterity modifier that armor allows,
// and a shield in the off hand. It needs no bus and cannot fail.
//
// Deliberately left out is everything a held status gives: Fighting Style
// (Defense), Shield of Faith and Unarmored Defense. The courier adds the held
// statuses on top of this number. Each call returns a new breakdown the
// caller may change.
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
// armor" fact Fighting Style (Defense) and Unarmored Defense read. A shield alone is not armor;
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

// SubclassNotAvailable is the line the sheet says in place of a subclass
// the character has reached the level for and could not choose, because
// none of its class's subclasses plays yet ([choices.SubclassNotAvailable],
// rpg-project#2062): "Choosing your Arcane Tradition is not available
// yet." Empty when the character holds a subclass, has not reached the
// level that asks, or its class offers one. Derived each time and never
// stored: nothing is owed later (a character is created new to get one).
func (c *Character) SubclassNotAvailable() string {
	data := classes.ClassData[c.classID]
	if c.subclassID != "" || data == nil || data.SubclassLevel == 0 || c.ClassLevel(c.classID) < data.SubclassLevel {
		return ""
	}
	return choices.SubclassNotAvailable(c.classID)
}
