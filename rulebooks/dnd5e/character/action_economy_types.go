package character

import (
	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
)

// EconomySlot identifies which action-economy slot a menu entry draws from, so
// a UI can group the action menu by slot without knowing the rules. It is the
// toolkit-authored, rulebook-native enum the game server (rpg-api) projects
// onto the wire field-for-field.
type EconomySlot string

const (
	// EconomySlotUnspecified means the slot was not set — a defect, not a value
	// a caller should reach. Present so the zero value is distinguishable.
	EconomySlotUnspecified EconomySlot = ""
	// EconomySlotAction draws from the standard action (e.g. Attack, Dodge).
	EconomySlotAction EconomySlot = "action"
	// EconomySlotBonusAction draws from the bonus action (e.g. the Monk
	// Martial Arts unarmed strike, Off-Hand Attack).
	EconomySlotBonusAction EconomySlot = "bonus_action"
	// EconomySlotReaction draws from the reaction.
	EconomySlotReaction EconomySlot = "reaction"
	// EconomySlotMovement draws from movement (e.g. the Move action).
	EconomySlotMovement EconomySlot = "movement"
	// EconomySlotFree costs no action-economy slot (a free action).
	EconomySlotFree EconomySlot = "free"
)

// economySlotForActionType maps the two-level model's primary ActionType to the
// menu EconomySlot. Reaction and Free pass through; Standard is the "action"
// slot. This is the single place the mapping lives for abilities and features.
func economySlotForActionType(at coreCombat.ActionType) EconomySlot {
	switch at {
	case coreCombat.ActionStandard:
		return EconomySlotAction
	case coreCombat.ActionBonus:
		return EconomySlotBonusAction
	case coreCombat.ActionReaction:
		return EconomySlotReaction
	case coreCombat.ActionFree:
		return EconomySlotFree
	case coreCombat.ActionMovement:
		return EconomySlotMovement
	default:
		return EconomySlotUnspecified
	}
}

// TargetKind tells a UI what kind of target an action needs, so it raises the
// right prompt (self / single entity / position / area / none) without knowing
// the rules. It is toolkit-authored; the game server projects it field-for-field.
//
// Unspecified (zero value) means the toolkit did not set it — a defect a UI
// should treat as a bug. None means the action is deliberately untargeted (e.g.
// Dash): the UI fires it without raising a target prompt. None is therefore
// distinct from Self, which still names a target (the actor).
type TargetKind string

const (
	// TargetKindUnspecified means the kind was not set — a defect, not a value.
	TargetKindUnspecified TargetKind = ""
	// TargetKindSelf targets the actor itself (e.g. Dodge).
	TargetKindSelf TargetKind = "self"
	// TargetKindSingleEntity targets one other entity (e.g. Attack, Strike).
	TargetKindSingleEntity TargetKind = "single_entity"
	// TargetKindPosition targets a position on the map (e.g. Move).
	TargetKindPosition TargetKind = "position"
	// TargetKindArea targets an area of effect.
	TargetKindArea TargetKind = "area"
	// TargetKindNone is a deliberately untargeted action (e.g. Dash): the UI
	// fires it without a target prompt.
	TargetKindNone TargetKind = "none"
)

// AvailableAbility represents something a character can do that consumes
// primary action economy resources (action, bonus action, reaction).
type AvailableAbility struct {
	Ref  *core.Ref // e.g. "dnd5e:combat_abilities:attack"
	Name string    // e.g. "Attack"; an option's row carries the option's name
	// Option is the key of the feature option this row is, e.g. "disengage"
	// under Step of the Wind's ref; empty for every row that is not an
	// option. Compile it with [Character.AbilityOptionDefinition].
	Option      string
	Description string                // authored prose from the ability or feature; empty when it has none
	ActionType  coreCombat.ActionType // ActionStandard, ActionBonus, ActionReaction
	EconomySlot EconomySlot           // which slot this draws from (menu grouping)
	TargetKind  TargetKind            // what target the UI must prompt for
	CanUse      bool                  // computed from current action economy state
	Reason      string                // why CanUse is false (empty when true)
	// Err is the error Reason is the text of, its chain kept, when an
	// error gave the reason: a grant that could not be described (a
	// status not on the game's list is errors.Is status.ErrNotInGame) or a
	// refusal by a status already held. Nil when the reason is the action
	// economy's or a count's, and when CanUse.
	Err             error
	ResourceCurrent int // current charges (0 if no resource)
	ResourceMax     int // max charges (0 if no resource)

	// Giver is the item that grants this ability. Nil means it is the
	// character's own (a combat ability or a class feature).
	Giver *AbilityGiver
}

// AbilityGiver names the item an ability comes from, a worn item or a thing
// used from the pack.
type AbilityGiver struct {
	ItemID   string // the item, e.g. "cloak-7"
	ItemName string // what a player sees, e.g. "Lieutenant's cloak"
	Grant    string // the grant's name within the item, e.g. "second-wind"
}

// StartTurnInput provides input for initializing the action economy at turn start.
type StartTurnInput struct {
	Speed      int // character's movement speed (30ft default)
	TurnNumber int // current turn number (used to detect stale state)
}

// StartTurnOutput contains the initialized action economy state.
type StartTurnOutput struct {
	Abilities []AvailableAbility
}

// RefreshForTurnInput provides input for filling a stale action economy.
type RefreshForTurnInput struct {
	// TurnNumber is the turn being acted in. An economy stored under any
	// other number is stale.
	TurnNumber int

	// Speed is the movement to seed, in feet — the character's speed after
	// whatever conditions have to say about it, which the caller computes.
	Speed int
}

// RefreshForTurnOutput reports whether the bank was actually filled.
type RefreshForTurnOutput struct {
	// Reseeded is true when the economy was stale and has been replaced with a
	// full one. False means it was already this turn's, and nothing moved.
	Reseeded bool
}

// ActivateAbilityInput provides input for activating a combat ability or feature.
type ActivateAbilityInput struct {
	AbilityRef *core.Ref // which ability to activate

	// TargetID is the target entity ID (for abilities like Help and Bardic
	// Inspiration that give something to another creature).
	TargetID string

	// ObserverPassivePerceptions is the passive Perception of every opposing
	// combatant that could observe this activation (e.g. Hide's Stealth
	// check DC). Gathered by the caller via Combatant.PassivePerception().
	ObserverPassivePerceptions []int

	// Roller is the interaction-scoped dice roller for abilities that roll
	// (e.g. Second Wind's healing d10). Nil retains the production default
	// roller; resolution supplies the interaction's roller so exact traces
	// never depend on process-global randomness.
	Roller dice.Roller
}

// ActivateAbilityOutput contains the result of activating an ability.
type ActivateAbilityOutput struct {
	Success         bool
	Error           string
	GrantedCapacity string // e.g. "1 attack", "30ft movement"
	Abilities       []AvailableAbility
	// Gives is the status this use landed, as the ability says it
	// ([combatabilities.GivingAbility], [features.GivingFeature]): the one
	// signal a courier reads to give a status for the use. It is nil when the
	// use landed none (a failed Hide, Step of the Wind's Dash) and for an
	// ability that gives no status. The use publishes no condition; nothing
	// else says it landed.
	Gives *combatActions.EffectProfile
}

// EndTurnInput provides input for ending a turn.
type EndTurnInput struct{}

// EndTurnOutput contains the result of ending a turn.
type EndTurnOutput struct{}

// ExitCombatInput provides input for exiting combat entirely.
type ExitCombatInput struct{}

// ExitCombatOutput contains the result of exiting combat.
type ExitCombatOutput struct{}

// GrantedActionKey identifies a type of granted capacity in the action
// economy. It is the capacity's own name: GrantedActionKey(capacity) is the
// key the ledger files that capacity under, so the saved economy and the
// gate speak one vocabulary (TestEveryCapacityIsFiledUnderItsOwnName). The
// constants below are kept as names for callers.
type GrantedActionKey string

const (
	// GrantedAttacks tracks the number of attacks remaining (from Attack ability).
	GrantedAttacks = GrantedActionKey(combat.CapacityAttack)

	// GrantedOffHandStrikes tracks off-hand strikes remaining (from two-weapon fighting).
	GrantedOffHandStrikes = GrantedActionKey(combat.CapacityOffHandAttack)

	// GrantedFlurryStrikes tracks flurry strikes remaining (from Flurry of Blows).
	GrantedFlurryStrikes = GrantedActionKey(combat.CapacityFlurryStrike)

	// GrantedMartialArtsBonus tracks martial arts bonus strike (from Martial Arts).
	GrantedMartialArtsBonus = GrantedActionKey(combat.CapacityMartialArtsBonusAttack)

	// GrantedDeathSaves tracks the one death save available to a Dying
	// character during its current turn.
	GrantedDeathSaves = GrantedActionKey(combat.CapacityDeathSave)

	// GrantedObjectInteractions tracks the turn's one free object interaction,
	// seeded at every turn refresh and spent by drawing into an empty hand.
	GrantedObjectInteractions = GrantedActionKey(combat.CapacityObjectInteraction)
)

// ActionEconomyData is the serializable form of the action economy state.
// Lives on Character.Data.ActionEconomy (nil outside combat, omitempty).
type ActionEconomyData struct {
	// Spellcasting has its own turn identity: reactions can happen on another
	// creature's turn without refreshing this character's action economy.
	Spellcasting          combat.SpellTurnState    `json:"spellcasting,omitzero"`
	TurnNumber            int                      `json:"turn_number"`
	ActionsRemaining      int                      `json:"actions_remaining"`
	BonusActionsRemaining int                      `json:"bonus_actions_remaining"`
	ReactionsRemaining    int                      `json:"reactions_remaining"`
	MovementRemaining     int                      `json:"movement_remaining"`
	Granted               map[GrantedActionKey]int `json:"granted,omitempty"`
}
