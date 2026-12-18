// Copyright (C) 2024 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

// Package events provides D&D 5e event system implementation
package events

import (
	"context"
	"encoding/json"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/skills"
)

// ConditionSource identifies where a condition originated
type ConditionSource string

const (
	// ConditionSourceClass indicates condition from class choice (e.g., fighting style)
	ConditionSourceClass ConditionSource = "class"
	// ConditionSourceFeature indicates condition from feature activation (e.g., rage)
	ConditionSourceFeature ConditionSource = "feature"
	// ConditionSourceCombatAbility indicates condition from a universal combat
	// ability activation (e.g., Dodge, Hide, Help)
	ConditionSourceCombatAbility ConditionSource = "combat_ability"
	// ConditionSourceDamage indicates a condition applied as a direct
	// consequence of taking damage (e.g., Unconscious at 0 HP) rather than
	// an actor's own ability activation.
	ConditionSourceDamage ConditionSource = "damage"
	// ConditionSourceSpell indicates a condition delivered by a cast: True
	// Strike's advantage on the caster, Vicious Mockery's rider on whoever
	// failed the save.
	//
	// A KIND, and the condition still names WHICH spell. Every arm here says
	// what sort of thing applied the condition, and the spell that did it is
	// carried by the condition's own source ref — the same split raging makes
	// between "a feature applied this" and "the feature was Rage". Without
	// this arm a cast either left the field unset or borrowed
	// [ConditionSourceFeature], and a cantrip is not a feature activation.
	ConditionSourceSpell ConditionSource = "spell"
	// ConditionSourceSite indicates a status the site's content gave: an
	// author wrote it, and a line's answer or another authored consequence
	// delivered it (well fed after helping the cook). A KIND, like the others:
	// the content that wrote it is the condition's origin ref, and who gave it
	// is the origin's entity.
	ConditionSourceSite ConditionSource = "site"
)

// ConditionBehavior represents the behavior of an active condition.
// Conditions subscribe to events to modify game mechanics.
type ConditionBehavior interface {
	// Ref returns the canonical ref this condition names itself by — the same
	// ref its ToJSON embeds and its loader routes on (rpg-toolkit#971). A live
	// condition can now name itself honestly, so a composition never has to
	// serialize it back to JSON to recover the pairing. Must never return nil.
	Ref() *core.Ref

	// IsApplied returns true if this condition is currently applied.
	// Note: Some conditions may allow stacking (multiple applies), others may not.
	IsApplied() bool

	// Apply subscribes this condition to relevant events on the bus
	Apply(ctx context.Context, bus events.EventBus) error

	// Remove unsubscribes this condition from events
	Remove(ctx context.Context, bus events.EventBus) error

	// ToJSON converts the condition to JSON for persistence
	ToJSON() (json.RawMessage, error)
}

// ConditionOrigin identifies the granting content and the entity that supplied
// it. EntityID may be a character or item instance; it is provenance, not the
// recipient or a source-qualified stacking address.
type ConditionOrigin struct {
	Ref      core.Ref `json:"ref"`
	EntityID string   `json:"entity_id"`
}

// ConditionOriginProvider exposes a condition's immutable granting origin,
// independently of ConditionAddressProvider and its stacking identity.
type ConditionOriginProvider interface {
	ConditionOrigin() ConditionOrigin
}

// ConditionHoldingProvider reports whether a record is its holder's own
// condition or only keeps a giving. A holder's own record answers true,
// including a mark with no parts; a keeping record answers false. If the
// cook gives Alice a status that the cook keeps up, the cook's record answers
// false and Alice's answers true. A condition that does not implement this
// interface is held by its holder.
type ConditionHoldingProvider interface {
	IsHeldByHolder() bool
}

// ConditionApplicationProvider reports which application a record belongs to:
// the id of the giving it was made for, the same on the giving's record and on
// each receiver's record, and on a record kept by itself the id it was made
// with. A record answers false when it belongs to none. A condition that does
// not implement this interface belongs to no application.
type ConditionApplicationProvider interface {
	ConditionApplication() (string, bool)
}

// ConditionAddressProvider is the optional capability for a condition whose
// identity is source-qualified. A condition with no source qualifier (Prone,
// Hidden, Raging) omits it and is addressed with an exact empty SourceID by
// its sheet owner. Dodging is a list of parts and names its holder as its
// source.
type ConditionAddressProvider interface {
	ConditionAddress() ConditionAddress
}

// =============================================================================
// Damage Source Types
// =============================================================================

// DamageSourceType categorizes where damage bonuses come from.
// This is the category only — the specific provider identity (ref and display
// name) lives on [DamageComponent.Roll].Source.
type DamageSourceType string

// Damage source category constants
const (
	DamageSourceWeapon       DamageSourceType = "weapon"        // Damage from a weapon
	DamageSourceAbility      DamageSourceType = "ability"       // Damage from ability modifier
	DamageSourceCondition    DamageSourceType = "condition"     // Damage from an active condition (rage, etc.)
	DamageSourceFeature      DamageSourceType = "feature"       // Damage from a class/racial feature
	DamageSourceSpell        DamageSourceType = "spell"         // Damage from a spell
	DamageSourceItem         DamageSourceType = "item"          // Damage from a magic item
	DamageSourceMonsterTrait DamageSourceType = "monster_trait" // Modifier from monster trait (vulnerability, etc.)
)

// =============================================================================
// Damage Components
// =============================================================================

// DamageComponent represents damage from one source.
//
// Everything roll-shaped lives in [DamageComponent.Roll]: the provider-owned
// [RollSource] (ref and display name), the dice trace when this component
// rolled dice, and the modifier when this component contributed one. The
// remaining fields are damage facts, not roll facts — Roll records who
// provided the component and what its dice did, while these fields describe
// what the damage is and how it lands.
type DamageComponent struct {
	Source DamageSourceType // Category: weapon, ability, condition, etc.

	// Roll carries who provided this component's roll facts and what they
	// were. Roll.Dice records the pool as rolled — original faces, ordered
	// sourced rerolls, final faces, and the authoritative subtotal — and
	// Roll.Modifier is present whenever this component contributed a
	// modifier, even when that modifier's value is zero. Nil means the
	// modifier did not participate; a present zero is a real zero.
	Roll RollComponent

	DamageType damage.Type       // damage.Slashing, damage.Fire, etc.
	Properties []damage.Property // Behavior belonging to this component's declared pool.
	IsCritical bool              // Was this doubled for crit?
	// Multiplier is no longer written by any rule. A target's immunity,
	// resistance and vulnerability are its answers on the incoming fold, as
	// [DamageMultiplier]s settled by combat, and never ride the dealt
	// components. The field remains only because the wire still carries it
	// until the proto field is marked deprecated; [NewIncomingDamageEvent]
	// refuses a dealt component that sets it. Answer on [IncomingDamageChain]
	// with a [DamageMultiplier] instead.
	Multiplier *float64
}

// HasProperty reports whether this component carries a declared damage-pool
// property.
func (dc DamageComponent) HasProperty(property damage.Property) bool {
	for _, got := range dc.Properties {
		if got == property {
			return true
		}
	}

	return false
}

// Total returns the total damage for this component: the dice trace's
// authoritative subtotal plus any present modifier. It reads the trace's
// subtotal and the modifier pointer; it never resums recorded faces, which
// would reconstruct reroll history the provider already settled.
func (dc *DamageComponent) Total() int {
	total := 0
	if dc.Roll.Dice != nil {
		total += dc.Roll.Dice.Subtotal
	}
	if dc.Roll.Modifier != nil {
		total += *dc.Roll.Modifier
	}
	return total
}

// =============================================================================
// Attack Modifier Types
// =============================================================================

// AttackModifierSource tracks the source of an advantage or disadvantage modifier.
// Used by features like Protection fighting style to record what caused the modifier.
type AttackModifierSource struct {
	SourceRef *core.Ref // Reference to the feature/condition (e.g., refs.Conditions.FightingStyleProtection())
	SourceID  string    // ID of the entity that provided the modifier
	Reason    string    // Human-readable explanation
}

// RollSource maps this modifier onto the calculation's sourced-fact type:
// SourceRef->Ref, Reason->Name, SourceID->SourceID. An attack modifier has no
// separate kind word, so Label stays empty. Owned by the type rather than by
// each caller, so a keep record cannot spell the same fact two ways.
func (s AttackModifierSource) RollSource() RollSource {
	source := RollSource{Name: s.Reason, SourceID: s.SourceID}
	if s.SourceRef != nil {
		ref := *s.SourceRef
		source.Ref = &ref
	}
	return source
}

// =============================================================================
// Chain Events (modifier chains)
// =============================================================================

// AttackChainEvent represents an attack flowing through the modifier chain.
// This event fires BEFORE the d20 roll to allow advantage/disadvantage to be collected.
type AttackChainEvent struct {
	// Identity
	AttackerID string // ID of the attacking character
	TargetID   string // ID of the target

	// BeforeRollOffers are optional reactions; collecting them never spends or rolls.
	BeforeRollOffers []AttackRollOffer

	// Advantage/Disadvantage (inputs to the roll)
	AdvantageSources    []AttackModifierSource // Sources granting advantage
	DisadvantageSources []AttackModifierSource // Sources imposing disadvantage

	// Cancellation (attack can be cancelled by conditions like Disengaging)
	CancellationSources []AttackModifierSource // Sources that cancelled this attack

	// Modifiers (applied to attack roll)
	AttackBonus       int // Base bonus before modifiers (can be modified by chain)
	TargetAC          int // Target's armor class (for reference)
	CriticalThreshold int // Roll >= this value is a critical hit (default 20, can be lowered)

	// Frame is the attack-roll frame, built once by resolution from
	// authoritative state before the chain folds, so its Advantage is
	// unknown. A rule asked during the fold reads it and nothing else; an
	// invalid frame fails the fold rather than switching a rule off. The
	// damage fold's frame is this one with Advantage settled.
	//
	// It is never persisted: a frozen fold keeps the event, and a resumed
	// strike rebuilds its frame from current truth (S3). A Fact does not
	// marshal, so a serialized frame would come back hollow — every fact
	// unknown yet still claiming Complete.
	Frame contributions.Frame `json:"-"`
}

// IsCancelled returns true if this attack has been cancelled.
// An attack is cancelled if any cancellation sources have been added to the event.
// When cancelled, the attack should not proceed (no roll, no damage).
func (e *AttackChainEvent) IsCancelled() bool {
	return len(e.CancellationSources) > 0
}

// DamageChainEvent is the dealt fold: what the source deals, folded by the
// source's own rules (a weapon's dice, an ability modifier, Rage's bonus,
// Sneak Attack). It carries nothing the target answers. A target's
// immunity, resistance, vulnerability or reduction is its own answer on
// [IncomingDamageChain], which the target step publishes after this fold and
// the save's halving; TargetID is here so a source rule can ask about its
// target, never so a target rule can answer.
type DamageChainEvent struct {
	AttackerID       string
	TargetID         string
	Components       []DamageComponent // All damage sources; each component owns its damage type.
	WeaponDamageDice string            // Marked primary weapon dice (e.g., "1d8").
	WeaponDamageType damage.Type       // Marked primary weapon damage type.
	IsCritical       bool              // Double damage dice on crit

	// Frame is the action's execution frame, built once by resolution from
	// authoritative state. A rule asked during the fold reads it and nothing
	// else; an invalid frame fails the fold rather than switching a rule off.
	// Never persisted, like AttackChainEvent.Frame: a Fact does not marshal,
	// so a serialized frame would come back hollow yet still claim Complete.
	Frame contributions.Frame `json:"-"`
}

// DamageChainInput contains the facts used to construct a DamageChainEvent.
// Components remain the authoritative typed damage; the primary fields exist
// only for rules that explicitly inherit a marked weapon pool's dice or type.
type DamageChainInput struct {
	AttackerID       string
	TargetID         string
	Components       []DamageComponent
	WeaponDamageDice string
	WeaponDamageType damage.Type
	IsCritical       bool
	Frame            contributions.Frame
}

// NewDamageChainEvent constructs a damage-chain event with explicit primary
// weapon metadata and a detached copy of the frame. It does not derive a damage type from Components because a
// multi-pool attack has no event-wide damage type.
func NewDamageChainEvent(input DamageChainInput) *DamageChainEvent {
	return &DamageChainEvent{
		AttackerID:       input.AttackerID,
		TargetID:         input.TargetID,
		Components:       input.Components,
		WeaponDamageDice: input.WeaponDamageDice,
		WeaponDamageType: input.WeaponDamageType,
		IsCritical:       input.IsCritical,
		Frame:            input.Frame.Clone(),
	}
}

// =============================================================================
// Saving Throw Chain Types
// =============================================================================

// SaveTrigger identifies what caused the saving throw
type SaveTrigger string

const (
	// SaveTriggerSpell indicates the saving throw was caused by a spell
	SaveTriggerSpell SaveTrigger = "spell"
	// SaveTriggerTrap indicates the saving throw was caused by a trap
	SaveTriggerTrap SaveTrigger = "trap"
	// SaveTriggerConcentration indicates the saving throw was for maintaining concentration
	SaveTriggerConcentration SaveTrigger = "concentration"
	// SaveTriggerFeature indicates the saving throw was caused by a class/racial feature
	SaveTriggerFeature SaveTrigger = "feature"
	// SaveTriggerEnvironment indicates the saving throw was caused by environmental effects
	SaveTriggerEnvironment SaveTrigger = "environment"
)

// SaveCause provides context about what caused the saving throw
type SaveCause struct {
	Trigger        SaveTrigger // What type of effect triggered this save
	EffectRef      *core.Ref   // Reference to the spell/trap/feature causing the save
	InstigatorID   string      // ID of entity that caused the save (caster, trap placer, etc)
	InstigatorType string      // Type of instigator ("character", "monster", "trap", etc)
}

// SaveModifierSource tracks the source of a saving throw modifier
type SaveModifierSource struct {
	Name       string    // Display name (e.g., "Dodging", "Bless")
	SourceType string    // Type of source ("condition", "feature", "spell", etc)
	SourceRef  *core.Ref // Reference to the source
	EntityID   string    // ID of entity providing the modifier
}

// RollSource maps this modifier onto the calculation's sourced-fact type, one
// to one: SourceRef->Ref, Name->Name, SourceType->Label, EntityID->SourceID.
func (s SaveModifierSource) RollSource() RollSource {
	source := RollSource{Name: s.Name, Label: s.SourceType, SourceID: s.EntityID}
	if s.SourceRef != nil {
		ref := *s.SourceRef
		source.Ref = &ref
	}
	return source
}

// SaveBonusSource tracks a bonus to the saving throw
type SaveBonusSource struct {
	SaveModifierSource     // Embedded modifier source
	Bonus              int // The bonus amount
}

// SavingThrowChainEvent represents a saving throw flowing through the modifier chain.
// This event fires BEFORE the d20 roll to allow advantage/disadvantage/bonuses to be collected.
type SavingThrowChainEvent struct {
	SaverID string            // ID of the entity making the save
	Ability abilities.Ability // The ability being used (DEX, CON, etc)
	DC      int               // Difficulty class
	Cause   SaveCause         // What caused this saving throw

	AdvantageSources    []SaveModifierSource // Sources granting advantage
	DisadvantageSources []SaveModifierSource // Sources imposing disadvantage
	BonusSources        []SaveBonusSource    // Sources adding bonuses to the roll
}

// HasAdvantage returns true if any advantage sources have been added to this event
func (e *SavingThrowChainEvent) HasAdvantage() bool {
	return len(e.AdvantageSources) > 0
}

// HasDisadvantage returns true if any disadvantage sources have been added to this event
func (e *SavingThrowChainEvent) HasDisadvantage() bool {
	return len(e.DisadvantageSources) > 0
}

// TotalBonus returns the sum of all bonus sources
func (e *SavingThrowChainEvent) TotalBonus() int {
	total := 0
	for _, source := range e.BonusSources {
		total += source.Bonus
	}
	return total
}

// =============================================================================
// Ability Check Chain Types
// =============================================================================

// CheckModifierSource tracks the source of an ability check modifier.
// Mirrors SaveModifierSource.
type CheckModifierSource struct {
	Name       string    // Display name (e.g., "Hidden", "Guidance")
	SourceType string    // Type of source ("condition", "feature", "spell", etc)
	SourceRef  *core.Ref // Reference to the source
	EntityID   string    // ID of entity providing the modifier
}

// RollSource maps this modifier onto the calculation's sourced-fact type, one
// to one: SourceRef->Ref, Name->Name, SourceType->Label, EntityID->SourceID.
// The untrained rule already publishes Name "Untrained" with the rules ref, so
// the word a log prints comes down from here and is never invented by a client.
func (s CheckModifierSource) RollSource() RollSource {
	source := RollSource{Name: s.Name, Label: s.SourceType, SourceID: s.EntityID}
	if s.SourceRef != nil {
		ref := *s.SourceRef
		source.Ref = &ref
	}
	return source
}

// CheckBonusSource tracks a bonus to an ability check.
// Mirrors SaveBonusSource.
type CheckBonusSource struct {
	CheckModifierSource     // Embedded modifier source
	Bonus               int // The bonus amount
}

// AbilityCheckChainEvent represents an ability check flowing through the
// modifier chain. This event fires BEFORE the d20 roll to allow
// advantage/disadvantage/bonuses to be collected. Mirrors SavingThrowChainEvent.
type AbilityCheckChainEvent struct {
	CheckerID string       // ID of the entity making the check
	Skill     skills.Skill // The skill being checked (Stealth, Perception, etc); empty for a bare-ability check
	// Ability is the ability the check is made with: the skill's ability for a
	// skill check, and the named ability for a bare-ability check (a lock's
	// Strength check, say). Empty only when neither was stated.
	Ability abilities.Ability
	DC      int // Difficulty class (or the value being beaten)

	AdvantageSources    []CheckModifierSource // Sources granting advantage
	DisadvantageSources []CheckModifierSource // Sources imposing disadvantage
	BonusSources        []CheckBonusSource    // Sources adding bonuses to the roll
}

// HasAdvantage returns true if any advantage sources have been added to this event
func (e *AbilityCheckChainEvent) HasAdvantage() bool {
	return len(e.AdvantageSources) > 0
}

// HasDisadvantage returns true if any disadvantage sources have been added to this event
func (e *AbilityCheckChainEvent) HasDisadvantage() bool {
	return len(e.DisadvantageSources) > 0
}

// TotalBonus returns the sum of all bonus sources
func (e *AbilityCheckChainEvent) TotalBonus() int {
	total := 0
	for _, source := range e.BonusSources {
		total += source.Bonus
	}
	return total
}

// =============================================================================
// Movement Chain Types
// =============================================================================

// MovementModifierSource tracks the source of a movement modifier.
// This is used by conditions like Disengaging to prevent opportunity attacks,
// or by features like Sentinel to stop movement.
type MovementModifierSource struct {
	Name       string    // Display name (e.g., "Disengaging", "Sentinel")
	SourceType string    // Type of source ("condition", "feature", etc)
	SourceRef  *core.Ref // Reference to the source
	EntityID   string    // ID of entity providing the modifier
}

// MovementChainEvent represents movement flowing through the modifier chain.
// This event fires BEFORE movement completes to allow OA prevention and other
// movement-related effects to be processed.
type MovementChainEvent struct {
	// Identity
	EntityID   string // ID of the moving entity
	EntityType string // Type ("character", "monster")

	// Movement details
	FromPosition Position // Starting position (grid coordinates)
	ToPosition   Position // Ending position (single step)

	// OA Prevention - conditions can add sources here to prevent OA
	OAPreventionSources []MovementModifierSource

	// Movement control - can stop movement entirely
	MovementPrevented bool   // If true, movement is blocked
	PreventionReason  string // Why movement was prevented
}

// IsOAPrevented returns true if opportunity attacks are prevented for this movement.
// A condition like Disengaging adds itself to OAPreventionSources to indicate
// that the moving entity should not provoke opportunity attacks.
func (e *MovementChainEvent) IsOAPrevented() bool {
	return len(e.OAPreventionSources) > 0
}

// Position represents a 2D grid position for movement tracking.
// This mirrors spatial.Position but avoids import cycles.
// Note: This uses float64 for compatibility with spatial.Position, but grid-based
// positions are typically exact integers. Direct equality comparison is safe for
// grid positions that come from exact assignments (not mathematical calculations).
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Equals checks if two positions are equal using direct comparison.
// This is safe for grid-based positions which are typically exact integer values.
// For positions derived from complex calculations, consider epsilon-based comparison.
func (p Position) Equals(other Position) bool {
	return p.X == other.X && p.Y == other.Y
}

// =============================================================================
// Simple Events (pub/sub notifications)
// =============================================================================

// TurnStartEvent is published when a turn begins.
//
// SubjectID is whoever is taking that turn — a player's character or a monster
// the composition drove. It is named for what it denotes rather than for what
// happens to be plugged into it today: monsters take turns, and a fight's
// unplayed members have their turns ended several at a time inside a single
// EndTurn (rpg-toolkit#1162), so a field called CharacterID here would be the
// same character-shaped mistake that got gamectx.CharacterRegistry deleted —
// "character-shaped, so it could not describe a monster at all".
//
// Round is which round of the fight this turn belongs to. It is a COORDINATE,
// not a trigger: 5e measures durations in rounds but resolves every one of them
// on a turn ("until the start of your next turn", "at the end of its turn"),
// which is why there is no round topic beside this one and no publisher wanting
// one. See rpg-project's ideas/session-combat/clock/design.md §3.1.
type TurnStartEvent struct {
	SubjectID string // whoever is taking the turn that is starting
	Round     int    // which round of the fight it belongs to
}

// TurnEndChecksEvent is published, over a pointer, right after a turn's end
// ([TurnEndEvent]): the one whose turn ended, the round, and FollowUps a
// subscriber may append to, as it may to a [DamageTakenEvent]. A held status that
// asks its holder to save at the end of each of its turns appends its question
// here; the machine that published it runs what came back. [TurnEndTopic] and
// [TurnEndEvent] are not changed: every subscriber of them keeps working.
type TurnEndChecksEvent struct {
	// SubjectID is whoever's turn ended.
	SubjectID string
	// Round is which round of the fight it belongs to.
	Round int
	// FollowUps is the return channel: checks appended by subscribers, for the
	// publishing machine to run.
	FollowUps []FollowUp
}

// TurnEndEvent is published when a turn ends. See [TurnStartEvent] for what
// SubjectID and Round mean and why they are named that way.
type TurnEndEvent struct {
	SubjectID string // whoever is taking the turn that is ending
	Round     int    // which round of the fight it belongs to
}

// DamageReceivedEvent is published when a member takes damage
type DamageReceivedEvent struct {
	TargetID   string      // ID of the member taking damage — character or monster
	SourceID   string      // ID of the attacker/source entity
	SourceRef  *core.Ref   // What caused the damage (weapon, spell, condition ref)
	Amount     int         // Amount of damage
	DamageType damage.Type // Type of damage (slashing, fire, etc)
	IsCritical bool        // True if this was a critical hit (unconscious characters take 2 death save failures)
}

// HealingReceivedEvent is published when a member receives healing.
// Source is retained for legacy publishers while SourceRef and SourceName carry
// canonical identity for publishers that have it.
type HealingReceivedEvent struct {
	TargetID   string    // ID of the member receiving healing — character or monster
	Amount     int       // Amount of healing requested before the target's HP cap
	Roll       int       // Legacy scalar dice result, set only by publishers that have not adopted calculations (e.g. Hit Dice)
	Modifier   int       // Legacy scalar modifier, set only by publishers that have not adopted calculations
	Source     string    // Legacy identifier for what caused this healing (e.g., "second_wind")
	SourceRef  *core.Ref // Canonical reference for what caused the healing, when available
	SourceName string    // Toolkit-authored display name for the source, when available

	// Calculation is the publisher-authored sourced roll calculation behind the
	// requested healing, when the publisher rolls through the shared trace
	// primitives. The HP owner validates it against Amount and publishes a deep
	// clone; nil remains legal for non-roll healing, whose publishers keep the
	// legacy scalar path.
	Calculation *RollCalculation
}

// HealingAppliedEvent reports the actual post-clamp healing applied by a
// member's sheet keeper. It carries the requested and applied amounts, the
// target's before/after HP, the healing source identity, and a deep clone of
// the received roll calculation so observers never infer the clamp or rebuild
// the roll from scalars.
//
// Roll and Modifier are legacy-only compatibility fields: the HP owner mirrors
// them from the received event when it carried no calculation (Hit Dice and
// other publishers that have not adopted calculations), and leaves both zero
// whenever the request carried a calculation — the clone is the roll record,
// and a calculation never coexists with the scalars.
type HealingAppliedEvent struct {
	TargetID    string
	Requested   int
	Applied     int
	HPBefore    int
	HPAfter     int
	Roll        int // Legacy scalar dice result, mirrored only when the request carried no calculation
	Modifier    int // Legacy scalar modifier, mirrored only when the request carried no calculation
	SourceRef   *core.Ref
	SourceName  string
	Calculation *RollCalculation // Deep clone of the received calculation, when the request carried one
}

// ConditionAppliedEvent is published when a condition is applied to an entity
type ConditionAppliedEvent struct {
	// ApplicationID tags actual shared delivery, including an adopted payload
	// whose current codec has no backlink. Unlinked independent delivery leaves it empty.
	ApplicationID string
	Target        core.Entity       // Entity receiving the condition
	Source        ConditionSource   // What caused this condition
	Condition     ConditionBehavior // The condition behavior to apply
}

// ConditionGivenEvent says a giving was carried out but nothing new was put on
// the sheet, unlike [ConditionAppliedEvent], which says a condition was put on
// a sheet. Whoever carries out the giving publishes this event if it applies
// no condition, or publishes ConditionAppliedEvent for an attachment, never
// both for the same giving. An ignored giving publishes neither.
type ConditionGivenEvent struct {
	MemberID    string // the recipient of the giving
	ConditionID string // the bare authored status id or rulebook condition ref id
}

// ConditionRemovedEvent is published when a condition ends.
//
// MemberID rather than CharacterID, because both keepers subscribe: every
// condition in this package can hang on a monster as readily as on a
// character, and a monster's attach loads every blob of its sheet through
// conditions.LoadJSON to prove it. Naming the field for one of
// the two kinds is the mistake [CombatEndEvent] documents at length, and the
// reason [ConditionStateChangedEvent] below spells its own choice out. This
// event was the last holdout in this file.
//
// A FACT, NOT A COMMAND, like its neighbours. What the publisher knows is
// that its condition ended; what a keeper does about that — drop it from the
// list, mark the sheet dirty — is the keeper's rule about its own sheet.
type ConditionRemovedEvent struct {
	// ApplicationID identifies the ended linked invocation separately from its
	// reusable replacement address. Linked transport always supplies it; empty
	// is an unversioned exact-address fact from an existing current publisher.
	ApplicationID string
	MemberID      string // whose sheet carried the condition that ended
	ConditionRef  string // which condition ended, as the ref its Ref() returns
	SourceID      string // exact source qualifier; empty names only a condition with none
	Reason        string // why, for a log that wants to say so
}

// Address returns the removal's exact three-field condition identity.
func (e ConditionRemovedEvent) Address() ConditionAddress {
	return ConditionAddress{
		MemberID: e.MemberID, ConditionRef: e.ConditionRef, SourceID: e.SourceID,
	}
}

// ConditionStateChangedEvent is published by a condition whose OWN persisted
// fields changed — "my slice of your sheet changed where you cannot see it."
//
// A condition that keeps turn-scoped memory — was I hit this turn, did I
// already spend my sneak attack, have I used my reaction — stores that memory
// in its own fields, and those fields are serialized as part of the sheet it
// hangs on. Nothing about the sheet itself moves when one changes: the hit
// points are untouched, the economy is untouched, and resolution hands back
// only participants that report IsDirty. So a condition that updates itself in
// silence has its update discarded, and the only party who can see the change
// is the one making it.
//
// A FACT, NOT A COMMAND, which is what the name is for. What the condition
// knows is that its state changed. That this should mark a sheet dirty is the
// KEEPER's rule about its own sheet, not an instruction the condition gets to
// give — the same shape as [ConditionAppliedEvent] and [HealingReceivedEvent],
// which report what happened and leave the response to whoever owns the thing
// responding. A command-shaped name here would have put the keeper's policy in
// the caller, and bound every future keeper to it.
//
// MemberID rather than CharacterID, because both keepers subscribe: a monster
// carrying an opportunity attack publishes this exactly as a character does.
// Naming the field for one of the two kinds is the mistake [CombatEndEvent]
// documents at length. [ConditionRemovedEvent] above used to be the standing
// counter-example in this file and now makes the same choice.
type ConditionStateChangedEvent struct {
	MemberID     string    // whose sheet carries the condition that changed
	ConditionRef *core.Ref // which condition changed, so a log can say so
}

// AttackEvent is published when a character makes an attack (before rolls)
type AttackEvent struct {
	AttackerID string // ID of the attacking character
	TargetID   string // ID of the target
	WeaponRef  string // Reference to the weapon used
	IsMelee    bool   // True for melee attacks, false for ranged
}

// SpendRequestedEvent asks a member's keeper to debit that member's action
// economy.
//
// A REQUEST, unlike its neighbours in this file, and named for it. Everything
// else here reports something that happened; this one asks for something to
// happen, because the asker genuinely cannot do it itself. An effect reads the
// world through the cast, and what the cast hands out
// ([github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat.Member]) has no
// method that writes to a sheet. The member's own keeper holds the ledger.
//
// It is APPLIED, not adjudicated. Affordability is checked before the request
// is published — combat.Pay's contract is that a debit past a passed check
// cannot fail - so a keeper receiving this does not re-run the gate. Being
// request-shaped is only about who performs the write.
//
// BOTH KEEPERS HOLD A ROW FOR IT, and that is new as of 2026-09-11. The
// monster keeper used to have none: a monster carried no action economy, so
// the request truthfully passed it by and a reacting condition metered itself.
// Kirk reversed that when Dissonant Whispers needed to spend a monster's
// reaction from outside any condition it carries. A character's keeper debits
// the slot; a monster's spends the reaction slot of the account its sheet
// holds. Every other slot still passes a monster by, and not for want of an
// account: since 2026-11-26 (rpg-project#1131) a monster has an action and a
// bonus action to run out of, but those are paid at the gate (combat.Pay),
// and the one publisher of this request today names only a reaction.
//
// NEITHER DEBIT GOES BELOW EMPTY. The floor is what replaced the once-per-turn
// flag that used to stop a duplicate bill: a publisher does not have to
// remember that it already asked, because you cannot spend a reaction you do
// not have.
//
// It supersedes a ReactionUsedEvent that had no publisher and no subscriber:
// that one named a single action type in its own topic, carried no amount, and
// identified its subject as a CharacterID, so it could serve neither a second
// currency nor the monster half. Zero users made reshaping it pointless and
// deleting it free.
type SpendRequestedEvent struct {
	MemberID   string                // whose economy is asked to pay
	ActionType coreCombat.ActionType // which slot: reaction, bonus, standard
	Amount     int                   // how many slots to debit
	SourceRef  *core.Ref             // what is asking, so a log can say so
}

// RestEvent is published when a character takes a rest
type RestEvent struct {
	RestType    resources.ResetType // Type of rest (short_rest, long_rest, etc)
	CharacterID string              // ID of the character resting
}

// CombatEndEvent is published when a fight a member was in has ended.
//
// ONE PER MEMBER, never one for the fight. Each subscriber receives every
// publication on the interaction's single bus (R1) and answers "is
// this about me?" by comparing the subject against its own owner — which is
// exactly what the composed Raging recipe does. A subject-less
// "the fight ended" would match nobody and expire nothing.
//
// SubjectID is whoever that fight ended for: a player's character, or a monster
// that was in it. Named for what it denotes rather than for what happens to be
// plugged into it today, for the same reason [TurnStartEvent] is — the
// composition ends a fight for everyone it held, and it holds monsters.
//
// NO ROUND, unlike the turn events. A fight ending is not a coordinate in a
// clock that no longer exists: play/clock's Turn.Dissolve sets the round back
// to zero, because round numbers are per-fight and always were. That fact is
// also why this event has to exist at all — see rpg-project's
// ideas/session-combat/combat-end/design.md §0.
//
// Combat-scoped conditions subscribe to CombatEndTopic in their Apply to remove
// themselves — RAW: rage ends when combat ends. This is an opt-in,
// per-condition lifetime: a condition that should outlive combat (e.g. a curse)
// simply does not subscribe. Mirrors the RestEvent self-termination pattern.
type CombatEndEvent struct {
	SubjectID string // whoever the fight just ended for
}

// CombatStartEvent is published when a fight a member is in has started: the
// fight formed with the member in it, or the member was brought into one
// already under way.
//
// ONE PER MEMBER, for the same reason as [CombatEndEvent]: each subscriber
// receives every publication on the interaction's bus and compares the
// subject against its own holder.
//
// SubjectID is whoever the fight started for — a player's character or a
// monster.
//
// A status meant to last "until a fight its holder is in starts" opts in with
// the effects vocabulary's combat_start beat (an end_on maintenance part); a
// status that should outlive the start of a fight simply does not. Nothing in
// this module publishes it: the party that forms fights does.
type CombatStartEvent struct {
	SubjectID string // whoever the fight just started for
}

// RelocatedEvent is published when a member has just been set down somewhere
// else: whoever was relocated, once the move is done.
//
// ONE PER MEMBER, for the same reason as [CombatStartEvent]: each subscriber
// receives every publication on the interaction's bus and compares the
// subject against its own holder.
//
// SubjectID is whoever was relocated — a player's character or a monster.
//
// A status meant to last "until its holder is relocated" opts in with the
// effects vocabulary's relocated beat (an end_on maintenance part); a status
// that should outlive a relocation simply does not. Nothing in this module
// publishes it: the party that relocates members does.
type RelocatedEvent struct {
	SubjectID string // whoever was just set down somewhere else
}

// RunEndEvent is published when a member's run has ended: the member left
// the run, or the run was ended for everyone it held.
//
// ONE PER MEMBER, for the same reason as [CombatEndEvent]: each subscriber
// receives every publication on the interaction's bus and compares the
// subject against its own holder.
//
// SubjectID is whoever the run ended for — a player's character or a monster.
//
// A status meant to last "until the run ends" opts in with the effects
// vocabulary's run_end beat (an end_on maintenance part); a status that should
// outlive the run simply does not. Nothing in this module publishes it: the
// party that departs members from a run does.
type RunEndEvent struct {
	SubjectID string // whoever the run just ended for
}

// StatusRoundCountChangedEvent is published by a status record on the
// interaction's bus when one round count begins or is scaled. Nothing in
// this module consumes it: the party that keeps world time does.
// For a beginning, the keeper arms the named count for Rounds from now.
// For a scale, the keeper multiplies the unnamed count's remaining rounds
// by Numerator over Denominator, rounding down when RoundDown is set, and
// sends a lapse with Cause at once if nothing remains.
type StatusRoundCountChangedEvent struct {
	SubjectID     string // the holder of the record that asks
	ApplicationID string // the giving the count belongs to
	CountName     string // the part key for a named count; empty for the giver's count
	Rounds        int    // the starting length, positive for a beginning only
	Numerator     int    // the scale's numerator, zero for a beginning
	Denominator   int    // the scale's denominator, zero for a beginning
	RoundDown     bool   // whether the scale rounds down
	Cause         string // for a scale, the id of the status or condition just given
}

// NextTurnAwaitedEvent is published by a held record when its next-turn part
// is first attached, and each time its holder's fight ends while it still waits.
// It does not arm a count. A keeper of world time may count one round under
// the same application and name, only while the holder is outside a fight.
// In a fight, the holder's turn itself can end the wait. No rulebook code
// subscribes to this event.
type NextTurnAwaitedEvent struct {
	SubjectID     string // the holder of the waiting record
	ApplicationID string // the application the part's lapse must name
	CountName     string // the part's declaration key, which its lapse must name
}

// StatusLapsedEvent is published when a status's count of rounds is up.
//
// ONE PER LAPSE, about its holder: each subscriber receives every publication
// on the interaction's bus and compares the subject against its own holder.
// ApplicationID and CountName identify
// the count; empty CountName is the giver's count, not a named count.
//
// Nothing in this module publishes it: the party that keeps world time does.
type StatusLapsedEvent struct {
	SubjectID     string // the holder whose count lapsed
	ApplicationID string // the one application whose count is up
	CountName     string // empty for the giver's count
	Cause         string // the id echoed from a scale that brought the lapse up early, or empty
}

// =============================================================================
// Death Save Events
// =============================================================================

// DeathSaveRolledEvent is published when a death save is rolled for an unconscious character
type DeathSaveRolledEvent struct {
	CharacterID           string // ID of the character who rolled
	Roll                  int    // The d20 roll result (0 if from damage, not a roll)
	IsSuccess             bool   // True if the roll was 10+
	IsCriticalFail        bool   // True if the roll was 1
	IsCriticalSuccess     bool   // True if the roll was 20
	Successes             int    // Total successes after this event
	Failures              int    // Total failures after this event
	Stabilized            bool   // True if character stabilized (3 successes)
	Dead                  bool   // True if character died (3 failures)
	RegainedConsciousness bool   // True if nat 20 regained consciousness
	HPRestored            int    // HP restored (1 on nat 20, 0 otherwise)
}

// CharacterDiedEvent is published when a character accumulates 3 death save failures
type CharacterDiedEvent struct {
	CharacterID string // ID of the dead character
}

// CharacterStabilizedEvent is published when a character accumulates 3 death save successes
type CharacterStabilizedEvent struct {
	CharacterID string // ID of the stabilized character
}

// =============================================================================
// Reaction Trigger Events (Wave 2.11c)
// =============================================================================

// TriggerKind identifies which reaction window is firing.
// Used by the orchestrator (rpg-api) to decide which prompt to show.
type TriggerKind string

const (
	// TriggerKindPostHit is published after the attack chain resolves
	// (roll + hit determination against originalAC) — the Shield window.
	// The reactor may apply an AC bonus that retroactively turns a hit into a miss.
	TriggerKindPostHit TriggerKind = "post_hit"

	// TriggerKindMovementOA is published when a combatant leaves a threatened
	// square — the Opportunity Attack window.
	TriggerKindMovementOA TriggerKind = "movement_oa"

	// TriggerKindPostDamage is published after damage has been applied —
	// the Hellish Rebuke window.
	TriggerKindPostDamage TriggerKind = "post_damage"
)

// ReactionTriggerEvent is published by condition handlers when their predicate
// matches AND gamectx.IsReactionReady(reactorID, conditionRef) returns true.
//
// The chain itself runs to completion regardless; this event is additional
// output that the orchestrator (rpg-api) reads AFTER the chain returns.
//
// Wave 2.11d: per Director ruling, BOTH player AND NPC reactors publish this
// event. The orchestrator (encounter SDK wrapper) iterates the buffered
// triggers, partitions by reactor type, and either resolves NPC reactions
// inline or surfaces player reactions for prompt-driven response. Re-entrant
// chain calls from inside condition handlers are explicitly NOT used.
type ReactionTriggerEvent struct {
	// ReactorID is the character ID of the entity that can react.
	ReactorID string

	// ConditionRef identifies the reaction (e.g.
	// "dnd5e:conditions:opportunity_attack"). Matches the ref used to seed
	// gamectx.ReactionReadinessMap.
	ConditionRef string

	// Name is the offering condition's own display name, e.g.
	// "Opportunity Attack". It lets the machine that surfaces the offer say
	// what is being offered without resolving ConditionRef. It is empty when
	// the offerer is not registered.
	Name string

	// Description is what taking the reaction does, read from the offering
	// condition's display detail. Empty when the offerer authored none.
	Description string

	// TriggerKind identifies which reaction window fired.
	TriggerKind TriggerKind

	// SourceEntity is the entity that triggered this reaction opportunity
	// (the attacker for post-hit, the moving entity for OA, etc.).
	SourceEntity string

	// Payload carries window-specific context. The concrete type depends on
	// TriggerKind and is documented per condition:
	//   - TriggerKindPostHit: PostAttackRollEvent (the post-roll snapshot;
	//     the AttackContext lives on the resolver side and is correlated by
	//     attacker+target)
	//   - TriggerKindMovementOA: MovementChainEvent (read-only copy of the
	//     move event so the orchestrator knows mover, from/to positions)
	Payload any
}

// PostAttackRollEvent is published by Strike resolution AFTER the d20 has been
// rolled and wouldHit has been determined against the original AC, but BEFORE
// the AttackContext is returned to the caller.
//
// This is the subscription point for reactions whose predicate depends on the
// roll value and the would-hit determination — most notably Shield, which
// only fires when the attack would hit AND a +5 AC bonus would deflect it.
//
// Subscribers receive a read-only snapshot. They cannot mutate the in-flight
// roll — the AC modifier is applied in phase 2 via
// ReactionModifier when the reactor takes the reaction. Subscribers may
// publish ReactionTriggerEvents to surface a player prompt or signal the
// orchestrator that an NPC auto-resolve modifier should be applied.
type PostAttackRollEvent struct {
	// AttackerID is the entity making the attack.
	AttackerID string

	// TargetID is the entity being attacked.
	TargetID string

	// OriginalAC is the target's effective AC against this attack BEFORE any
	// reaction modifier (Shield etc.) is applied.
	OriginalAC int

	// AttackRoll is the d20 result (after advantage/disadvantage resolution).
	AttackRoll int

	// AttackBonus is the total bonus added to the roll.
	AttackBonus int

	// TotalAttack is AttackRoll + AttackBonus.
	TotalAttack int

	// WouldHit is true if TotalAttack >= OriginalAC (with natural 1/20 rules).
	WouldHit bool

	// IsNaturalTwenty is true if the natural d20 was 20 (always hits).
	IsNaturalTwenty bool

	// IsNaturalOne is true if the natural d20 was 1 (always misses).
	IsNaturalOne bool

	// HasAdvantage is true if the roll was made with advantage.
	HasAdvantage bool

	// HasDisadvantage is true if the roll was made with disadvantage.
	HasDisadvantage bool

	// AdvantageSources/DisadvantageSources name the condition(s)/feature(s)
	// that granted advantage or imposed disadvantage, for narration.
	AdvantageSources    []*core.Ref
	DisadvantageSources []*core.Ref
}

// =============================================================================
// Monk Feature Events
// =============================================================================

// PatientDefenseActivatedEvent is published when a monk activates Patient Defense
type PatientDefenseActivatedEvent struct {
	CharacterID string // ID of the monk activating the feature
	Source      string // Feature that triggered this (refs.Features.PatientDefense().ID)
}

// StepOfTheWindActivatedEvent is published when a monk activates Step of the Wind
type StepOfTheWindActivatedEvent struct {
	CharacterID string // ID of the monk activating the feature
	Action      string // Action taken: "disengage" or "dash"
	Source      string // Feature that triggered this (refs.Features.StepOfTheWind().ID)
}

// DeflectMissilesTriggerEvent is published when a monk uses its reaction to
// deflect a ranged weapon attack. It carries the reduction the monk rolled,
// asked of the monk's own sheet at activation; whoever applies it to the
// incoming damage compares the two, so the event carries no damage amount.
type DeflectMissilesTriggerEvent struct {
	CharacterID string // ID of the monk deflecting
	Reduction   int    // Amount reduced (1d10 + DEX modifier + monk level)
	Source      string // Feature that triggered this (refs.Features.DeflectMissiles().ID)
}

// DeflectMissilesThrowEvent is published when a monk throws a deflected missile back
type DeflectMissilesThrowEvent struct {
	CharacterID string // ID of the monk throwing the missile
	Source      string // Feature that triggered this (refs.Features.DeflectMissiles().ID)
}

// =============================================================================
// Combat Ability Events
// =============================================================================

// DodgeActivatedEvent is published when a character uses the Dodge action.
// Until the start of their next turn, attacks against them have disadvantage
// (if they can see the attacker), and they make DEX saves with advantage.
// The condition ends if they become incapacitated or their speed drops to 0.
type DodgeActivatedEvent struct {
	CharacterID string // ID of the character who is dodging
}

// DisengageActivatedEvent is published when a character uses the Disengage action.
// Their movement doesn't provoke opportunity attacks for the rest of the turn.
type DisengageActivatedEvent struct {
	CharacterID string // ID of the character who is disengaging
}

// HelpActivatedEvent is published when a character uses the Help action.
// The helper aids an ally: the next ability check or attack roll the ally makes
// (against the helped target, for attacks) gains advantage. The mechanical
// effect (granting advantage) is applied by a subscriber in a later beat; this
// event is the activation signal.
type HelpActivatedEvent struct {
	CharacterID string // ID of the character taking the Help action
	AllyID      string // ID of the ally being helped (the action's target)
}

// HideActivatedEvent is published when a character uses the Hide action.
// The character attempts to become hidden (a Stealth check vs observers' passive
// Perception). The check + the resulting Hidden condition are resolved by a
// subscriber in a later beat; this event is the activation signal.
type HideActivatedEvent struct {
	CharacterID string // ID of the character taking the Hide action
}

// =============================================================================
// Topic Definitions
// =============================================================================

// Simple pub/sub topics
var (
	// TurnStartTopic provides typed pub/sub for turn start events
	TurnStartTopic = events.DefineTypedTopic[TurnStartEvent]("dnd5e.turn.start")

	// TurnEndTopic provides typed pub/sub for turn end events
	TurnEndTopic = events.DefineTypedTopic[TurnEndEvent]("dnd5e.turn.end")

	// TurnEndChecksTopic provides typed pub/sub for the turn-end follow-up
	// channel. Over a POINTER, deliberately, for the reason [DamageTakenTopic]
	// is: a subscriber that appended to a copy would have its follow-up
	// discarded. Published right after [TurnEndTopic]; see [TurnEndChecksEvent].
	TurnEndChecksTopic = events.DefineTypedTopic[*TurnEndChecksEvent]("dnd5e.turn.end_checks")

	// DamageReceivedTopic provides typed pub/sub for damage received events
	DamageReceivedTopic = events.DefineTypedTopic[DamageReceivedEvent]("dnd5e.combat.damage.received")

	// DamageTakenTopic provides typed pub/sub for the post-apply damage fact
	// and its follow-up return channel. Over a POINTER, deliberately: see
	// [DamageTakenEvent].
	DamageTakenTopic = events.DefineTypedTopic[*DamageTakenEvent]("dnd5e.combat.damage.taken")

	// ConcentrationEndedTopic provides typed pub/sub for the fact that one
	// caster stopped holding one spell together, and why. A notification: no
	// return channel, unlike [DamageTakenTopic].
	ConcentrationEndedTopic = events.DefineTypedTopic[ConcentrationEndedEvent](
		"dnd5e.spell.concentration.ended")

	// HealingReceivedTopic provides typed pub/sub for healing received events
	HealingReceivedTopic = events.DefineTypedTopic[HealingReceivedEvent]("dnd5e.combat.healing.received")

	// HealingAppliedTopic provides typed pub/sub for actual post-clamp healing facts
	HealingAppliedTopic = events.DefineTypedTopic[HealingAppliedEvent]("dnd5e.combat.healing.applied")

	// ConditionAppliedTopic provides typed pub/sub for condition applied events
	ConditionAppliedTopic = events.DefineTypedTopic[ConditionAppliedEvent]("dnd5e.condition.applied")

	// ConditionGivenTopic carries givings that apply no condition.
	ConditionGivenTopic = events.DefineTypedTopic[ConditionGivenEvent]("dnd5e.condition.given")

	// ConditionRemovedTopic provides typed pub/sub for condition removed events
	ConditionRemovedTopic = events.DefineTypedTopic[ConditionRemovedEvent]("dnd5e.condition.removed")

	// ConditionStateChangedTopic provides typed pub/sub for a condition
	// reporting a change to its own persisted state
	ConditionStateChangedTopic = events.DefineTypedTopic[ConditionStateChangedEvent](
		"dnd5e.condition.state.changed")

	// AttackTopic provides typed pub/sub for attack events
	AttackTopic = events.DefineTypedTopic[AttackEvent]("dnd5e.combat.attack")

	// SpendRequestedTopic provides typed pub/sub for action-economy debit requests
	SpendRequestedTopic = events.DefineTypedTopic[SpendRequestedEvent]("dnd5e.economy.spend.requested")

	// RestTopic provides typed pub/sub for rest events
	RestTopic = events.DefineTypedTopic[RestEvent]("dnd5e.rest")

	// CombatEndTopic provides typed pub/sub for combat-end events
	CombatEndTopic = events.DefineTypedTopic[CombatEndEvent]("dnd5e.combat.end")

	// CombatStartTopic provides typed pub/sub for a fight a member is in starting
	CombatStartTopic = events.DefineTypedTopic[CombatStartEvent]("dnd5e.combat.start")

	// RelocatedTopic provides typed pub/sub for a member being set down somewhere else
	RelocatedTopic = events.DefineTypedTopic[RelocatedEvent]("dnd5e.relocated")

	// RunEndTopic provides typed pub/sub for a member's run ending
	RunEndTopic = events.DefineTypedTopic[RunEndEvent]("dnd5e.run.end")

	// StatusLapsedTopic provides typed pub/sub for a status's rounds running out.
	StatusLapsedTopic = events.DefineTypedTopic[StatusLapsedEvent]("dnd5e.status.lapsed")

	// StatusRoundCountChangedTopic carries round count changes to the keeper of world time.
	StatusRoundCountChangedTopic = events.DefineTypedTopic[StatusRoundCountChangedEvent]("dnd5e.status.round_count_changed")

	// NextTurnAwaitedTopic reports that a held part is waiting for its holder's next turn.
	NextTurnAwaitedTopic = events.DefineTypedTopic[NextTurnAwaitedEvent]("dnd5e.status.next_turn_awaited")

	// PatientDefenseActivatedTopic provides typed pub/sub for patient defense activation events
	PatientDefenseActivatedTopic = events.DefineTypedTopic[PatientDefenseActivatedEvent](
		"dnd5e.feature.patient_defense.activated")

	// StepOfTheWindActivatedTopic provides typed pub/sub for step of the wind activation events
	StepOfTheWindActivatedTopic = events.DefineTypedTopic[StepOfTheWindActivatedEvent](
		"dnd5e.feature.step_of_the_wind.activated")

	// DeflectMissilesTriggerTopic provides typed pub/sub for deflect missiles trigger events
	DeflectMissilesTriggerTopic = events.DefineTypedTopic[DeflectMissilesTriggerEvent](
		"dnd5e.feature.deflect_missiles.triggered")

	// DeflectMissilesThrowTopic provides typed pub/sub for deflect missiles throw events
	DeflectMissilesThrowTopic = events.DefineTypedTopic[DeflectMissilesThrowEvent]("dnd5e.feature.deflect_missiles.throw")

	// DodgeActivatedTopic provides typed pub/sub for Dodge ability activation
	DodgeActivatedTopic = events.DefineTypedTopic[DodgeActivatedEvent]("dnd5e.ability.dodge.activated")

	// DisengageActivatedTopic provides typed pub/sub for Disengage ability activation
	DisengageActivatedTopic = events.DefineTypedTopic[DisengageActivatedEvent]("dnd5e.ability.disengage.activated")

	// HelpActivatedTopic provides typed pub/sub for Help ability activation
	HelpActivatedTopic = events.DefineTypedTopic[HelpActivatedEvent]("dnd5e.ability.help.activated")

	// HideActivatedTopic provides typed pub/sub for Hide ability activation
	HideActivatedTopic = events.DefineTypedTopic[HideActivatedEvent]("dnd5e.ability.hide.activated")

	// DeathSaveRolledTopic provides typed pub/sub for death save roll events
	DeathSaveRolledTopic = events.DefineTypedTopic[DeathSaveRolledEvent]("dnd5e.death_save.rolled")

	// CharacterDiedTopic provides typed pub/sub for character death events
	CharacterDiedTopic = events.DefineTypedTopic[CharacterDiedEvent]("dnd5e.death_save.died")

	// CharacterStabilizedTopic provides typed pub/sub for character stabilization events
	CharacterStabilizedTopic = events.DefineTypedTopic[CharacterStabilizedEvent]("dnd5e.death_save.stabilized")

	// ReactionTriggerTopic provides typed pub/sub for reaction trigger events.
	// Published by condition handlers when a reactor has a readied reaction
	// whose predicate matched. The orchestrator (encounter SDK wrapper) reads
	// these after the chain returns and either resolves NPC reactions inline
	// or surfaces player reactions for prompt-driven response (Wave 2.11d).
	ReactionTriggerTopic = events.DefineTypedTopic[ReactionTriggerEvent]("dnd5e.combat.reaction.trigger")
)

// PostAttackRollChain is a chained topic published by resolution.Strike
// AFTER the d20 has been rolled and wouldHit has been computed, BEFORE the
// AttackContext is returned. The Shield spell condition subscribes here to
// publish a ReactionTriggerEvent when a hit-but-deflectable attack lands on
// a wizard with Shield readied.
//
// Why a chain topic? The chained-topic pattern propagates the publish-time
// context to subscribers (carrying gamectx values like reaction-readiness
// and room). Typed topics in rpg-toolkit do not propagate context, which
// would cause IsReactionReady to read a stale empty context. Subscribers
// here typically do NOT modify the chain — they inspect the event and
// publish side-effect ReactionTriggerEvents. The chain stage is unused
// (ModifierStages provides the slot machinery; subscribers return the chain
// unchanged).
var PostAttackRollChain = events.DefineChainedTopic[*PostAttackRollEvent]("dnd5e.combat.attack.post_roll")

// Chain topics (for modifier chains)
var (
	// AttackChain provides typed chained topic for attack roll modifiers
	AttackChain = events.DefineChainedTopic[AttackChainEvent]("dnd5e.combat.attack.chain")

	// DamageChain is the dealt fold's topic: the source's rules add what the
	// source deals. No target answer is published here; see IncomingDamageChain.
	DamageChain = events.DefineChainedTopic[*DamageChainEvent]("dnd5e.combat.damage.chain")

	// IncomingDamageChain is the incoming fold's topic: the target's rules
	// answer the damage dealt to it with reductions and multipliers. The
	// target step publishes it after the dealt fold and the save's halving,
	// checks the folded event with IncomingDamageEvent.CheckUnaltered, and
	// hands the answers to combat.SettleDamage. Resolution is its only
	// publisher.
	IncomingDamageChain = events.DefineChainedTopic[*IncomingDamageEvent]("dnd5e.combat.damage.incoming")

	// SavingThrowChain provides typed chained topic for saving throw modifiers
	SavingThrowChain = events.DefineChainedTopic[*SavingThrowChainEvent]("dnd5e.saves.chain")

	// MovementChain provides typed chained topic for movement modifiers.
	// This chain fires BEFORE each step of movement to allow conditions like
	// Disengaging to prevent opportunity attacks, or features like Sentinel
	// to stop movement entirely.
	MovementChain = events.DefineChainedTopic[*MovementChainEvent]("dnd5e.combat.movement.chain")

	// AbilityCheckChain provides typed chained topic for ability check modifiers
	// (advantage/disadvantage/bonuses). Mirrors SavingThrowChain. Fired by
	// every checks.MakeAbilityCheck — the bus is required there, so a full
	// check always consults this chain, whether or not any subscriber exists
	// (rpg-toolkit#1357).
	AbilityCheckChain = events.DefineChainedTopic[*AbilityCheckChainEvent]("dnd5e.checks.chain")
)
