// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
)

// ActivationInput names one member using something they already carry.
type ActivationInput struct {
	// MemberID is who is activating. Required. Without [ActivationInput.Driven]
	// it must be a CHARACTER in the cast: a monster's abilities are driven by
	// its behaviour, not declared by a player. With Driven it must be a
	// MONSTER. (Until 2026-11-26 this line also said a monster's economy was
	// not on its sheet; it is now, rpg-project#1131.)
	MemberID string

	// Driven says the activation was DECIDED by whoever drives a monster's
	// turn. It lands the ability's outcome on the monster, through the monster
	// side of the cast, exactly as the player arm lands the same ability on a
	// character.
	//
	// Changed 2026-11-26 (rpg-project#1131): Driven no longer means "and paid
	// for". A driven activation may carry an [Input.Cost], which the door
	// charges to the monster's own sheet before the step runs, like every other
	// machine; one sent with no Cost charges nothing. Until the session's slice
	// lands, encounter's TurnBudget still spends the bonus action and sends no
	// Cost, so the bonus action is counted beside the sheet, not on it (the
	// state between two slices).
	//
	// A driven activation is a monster's door and nobody else's: a character
	// sent through it is refused ([ErrBadActivation], "characters declare"),
	// because the player arm declares and charges a character from its sheet.
	// An ability with no driven arm yet is refused by name rather than run some
	// other way. Driven today: Disengage (refs.CombatAbilities.Disengage), the
	// half of Nimble Escape that has a use case (rpg-toolkit#2032), and Dash
	// (refs.CombatAbilities.Dash), which is only its payment: the sheet is
	// charged one action at the door and nothing else lands, because an NPC's
	// movement is the encounter's (rpg-project#1131, 2026-11-27, rpg-project#1207).
	// The next driven ability adds its arm in [activationMachine.startDriven].
	Driven bool

	// Ability is which of the things they carry. Required. A ref rather than
	// an index or a name, because the sheet's own lookup is by ref and a
	// second addressing scheme would be a second place for the two to
	// disagree.
	Ability *core.Ref

	// TargetID is who it lands on, for the one ability of the seven that takes
	// somebody: Help. Empty for Dodge, Dash, Disengage, Hide, Rage and Second
	// Wind, and a populated ID for one of those is a caller defect rather than
	// a value quietly ignored.
	TargetID string

	// ObserverPassivePerceptions is the passive Perception of everyone who
	// could notice this, which Hide's Stealth check is rolled against.
	//
	// Carried rather than computed, for [encounter.ErrNoSight]'s reason: who can see
	// whom is the composition's question, and a package that answered it here
	// would be deciding a rule about light it cannot see. Empty for six of the
	// seven — and empty is a legitimate answer for Hide too (nobody is
	// watching), so this cannot be validated by presence.
	ObserverPassivePerceptions []int

	// Roller is the dice roller this activation rolls with. REQUIRED, and
	// refused at [NewActivation] before the world is loaded or anything is
	// paid — the same rule resolve.Input holds: a machine that rolls carries
	// its own roller. Second Wind is the one of the seven that rolls, and a
	// nil here would otherwise fall back to process-global randomness mid-
	// interaction (rpg-toolkit#1427).
	Roller dice.Roller

	// ApplicationID is the link an activation's givings go under on the
	// statuses path (activate_status.go). A status that counts rounds needs
	// one, since a count is lapsed by its link; none of today's activations'
	// statuses counts, so empty gives them with no link. The legacy path
	// ignores it.
	ApplicationID string

	// Chooser answers, on the statuses path, every offer the activation's
	// statuses make. Nil pauses the call at an offer ([Output.Posed]). The
	// legacy path never asks.
	Chooser StatusChooser

	// cast is the CAST DOOR'S ARM, and the reason it is unexported is the
	// reason [ContestInput.prepared] is: it is conditions already built, by
	// the one caller in this package that can build them ([NewAction]), rather
	// than a declaration an outside caller could hand over half-formed.
	//
	// The cast door prepares either conditions or healing before payment.
	// This arm resolves and publishes the prepared delivery inside Gather,
	// under the same collector as ordinary feature activations. A healing
	// delivery carries its own required roller; Ability and Roller here are
	// only used by the feature-activation arm.
	cast *preparedCast
}

// preparedCast is one gateless cast's whole delivery: what ran, and the
// conditions, healing or stabilization it delivers to its recipients.
type preparedCast struct {
	healing       *preparedHealing
	stabilization *preparedStabilization
	// source is the spell, echoed into the outcome so a caller learns what ran
	// without parsing a declaration id.
	source core.Ref

	// conditions are built and bound before the door charges anybody.
	conditions []preparedDelivery

	// conditionSource is the kind the conditions are published as. The zero
	// value is a spell's, which every cast says; an ability's status is a
	// feature's ([dnd5eEvents.ConditionSourceFeature]), as Rage publishes it.
	conditionSource dnd5eEvents.ConditionSource
}

// publishedAs is the source kind this delivery's conditions carry.
func (p *preparedCast) publishedAs() dnd5eEvents.ConditionSource {
	if p.conditionSource == "" {
		return dnd5eEvents.ConditionSourceSpell
	}

	return p.conditionSource
}

// preparedDelivery is one built condition and the member it lands on.
//
// The recipient travels beside the condition rather than being derived from it
// because a cast has two parties and either may receive: True Strike names a
// creature and puts its condition on the CASTER.
type preparedDelivery struct {
	condition   preparedCondition
	recipientID string

	// pending is set for an effect that keeps the caster's save DC
	// ([combatActions.CastEffect.SaveDCKey]); condition is built from it when
	// the cast starts, because the DC is on the caster's sheet.
	pending *pendingDelivery
}

// pendingDelivery is a condition whose configuration still needs the caster's
// spell save DC: everything else is already bound.
type pendingDelivery struct {
	ref        core.Ref
	parameters json.RawMessage
	saveDCKey  string
	casterID   string
	sourceRef  string
}

// build writes the caster's spell save DC under the effect's key and builds
// the condition, so the effect owns the number it was cast with — a ward
// rolled against long after the cast, by whoever targets its holder, does not
// go back to a caster who may have left (rpg-toolkit#1965).
//
// Errors: [ErrBadAction] when the caster is not a character in the cast or
// its sheet has no spell save DC — a creature that cannot cast this is refused
// at the door rather than imposing an effect with DC 0, which every save beats.
func (p *pendingDelivery) build(cast *Participants, recipientID string) (preparedCondition, error) {
	caster, ok := cast.Character(p.casterID)
	if !ok {
		return preparedCondition{}, fmt.Errorf("%w: %s keeps its caster's save DC, and %q is not a character in the cast",
			ErrBadAction, p.sourceRef, p.casterID)
	}
	dc := caster.SpellSaveDC()
	if dc <= 0 {
		return preparedCondition{}, fmt.Errorf("%w: %s keeps its caster's save DC, and %q has none to keep",
			ErrBadAction, p.sourceRef, p.casterID)
	}
	bound, err := writeParameter(p.ref, p.parameters, p.saveDCKey, dc)
	if err != nil {
		return preparedCondition{}, fmt.Errorf("%w: %s: %w", ErrBadAction, p.sourceRef, err)
	}

	return prepareCondition(combatActions.ConditionApplication{Ref: p.ref, Parameters: bound}, recipientID, p.sourceRef)
}

// ActivationEffectKind identifies one closed kind of fact produced while an
// ability runs on its interaction bus.
type ActivationEffectKind string

const (
	// EffectHealingApplied is actual post-clamp healing applied to a target.
	EffectHealingApplied ActivationEffectKind = "healing-applied"
	// EffectStabilized records an instantaneous character stabilization.
	EffectStabilized ActivationEffectKind = "stabilized"

	// EffectConditionApplied is a condition attached to a target.
	EffectConditionApplied ActivationEffectKind = "condition-applied"

	// EffectConditionRemoved is a condition that ended on a target.
	EffectConditionRemoved ActivationEffectKind = "condition-removed"

	// EffectCapacityGranted is capacity banked by an ability, such as Dash's movement.
	EffectCapacityGranted ActivationEffectKind = "capacity-granted"
)

// ActivationEffect is one typed, display-ready fact produced by an activation.
// Fields not used by its Kind remain at their zero value.
type ActivationEffect struct {
	Kind     ActivationEffectKind
	TargetID string
	Ref      string
	Name     string
	Address  dnd5eEvents.ConditionAddress

	// GiverID is who gave the status an [EffectConditionApplied] names,
	// beside its Address, as [ImposedEffect.GiverID] says: the giver the
	// status was given with, empty when nothing gave it and on the legacy
	// condition path.
	GiverID string

	// Given is what the status an [EffectConditionApplied] names was given
	// with, beside its Address, as [ImposedEffect.Given] says.
	Given string

	// Detail is the instance's own detail for EffectConditionApplied.
	Detail string

	// Stabilization is the authoritative result for EffectStabilized.
	Stabilization character.StabilizeOutput

	Amount    int
	Requested int
	Before    int
	After     int

	// Calculation is the complete sourced roll behind a healing fact — dice
	// trace, sourced modifiers, authoritative total — deep-cloned at capture.
	// It is the one representation of the roll's facts: the legacy scalar
	// Roll/Modifier projection is gone, and a heal published without a
	// calculation (legacy, non-Activate healing such as Hit Dice) is not an
	// activation result and is not captured at all.
	Calculation *dnd5eEvents.RollCalculation

	Description string
	Reason      string
}

// ActivationOutcome is what an activation produced.
//
// Dirty sheets remain the durable rules state. Effects are the interaction
// facts a caller cannot recover from those final sheets: a clamped heal's roll,
// a condition that was removed, and the order in which those facts happened.
type ActivationOutcome struct {
	// Ability is the ref that ran, echoed back. A caller that dispatched by
	// selector rather than by ref gets to learn what the selector meant
	// without parsing it.
	Ability string

	// GrantedCapacity is the ability's own description of what it banked —
	// "1 attack", "30ft movement" — or empty when it banked nothing. Display
	// text authored by the ability, never parsed: Dash's effect on the ledger
	// is already in the ledger.
	GrantedCapacity string

	// Effects are the typed facts emitted on this activation's interaction bus,
	// in publication order, followed by GrantedCapacity when one was produced.
	Effects []ActivationEffect

	// StartedOver is true on the statuses path when the status the
	// activation gave was held already and its giving started it over
	// (its again is replace): the holding was renewed, not ended, so no
	// ending of it is told ([Output.Ended]); the caller starts its count
	// over and shows its words again, as a regiving's
	// ([GiveStatusOutcome.StartedOver]). Always false on the legacy path.
	StartedOver bool

	// WhenGiven is what the given status did when it was given, in the
	// author's order, as a giving's ([GiveStatusOutcome.WhenGiven]): the
	// heals done, the words and the other pieces marked
	// [WhenGivenDone.ForCaller]. The words are the status's own, as the
	// root compiled them. Empty when the status has none, when nothing
	// was given, and on the legacy path.
	WhenGiven []WhenGivenDone
}

func (ActivationOutcome) isOutcome() {}

// activationEffectCollector observes only the bus handed to one activation
// step. It owns exactly the subscriptions it records in subscriptionIDs.
// These subscriptions pass through resolution's instrumented root surface, so
// successful resolutions include them in [Output.Hooks] with empty Participant
// and Effect attribution; closing the collector revokes them without erasing
// that record of what the resolution granted.
type activationEffectCollector struct {
	bus events.EventBus

	mu      sync.Mutex
	effects []ActivationEffect

	// names is what the cast's holders call the linked statuses they carry,
	// read before anything ended. Nil names every removal by the catalogue.
	names *endedNames

	subscriptionIDs []string
	closeOnce       sync.Once
	closeErr        error
}

// newNamedActivationEffectCollector is the collector with the cast's linked
// statuses already read, so a removal is named by what its holder calls it.
func newNamedActivationEffectCollector(
	ctx context.Context, bus events.EventBus, cast *Participants,
) (*activationEffectCollector, error) {
	names, err := readEndedNames(cast)
	if err != nil {
		return nil, err
	}
	collector, err := newActivationEffectCollector(ctx, bus)
	if err != nil {
		return nil, err
	}
	collector.names = names

	return collector, nil
}

func newActivationEffectCollector(
	ctx context.Context, bus events.EventBus,
) (*activationEffectCollector, error) {
	if bus == nil {
		return nil, errors.New("activation effect collector: event bus is required")
	}

	collector := &activationEffectCollector{bus: bus}

	id, err := dnd5eEvents.HealingAppliedTopic.On(bus).Subscribe(ctx, collector.captureHealingApplied)
	if err != nil {
		return nil, fmt.Errorf("activation effect collector: subscribe to healing applied: %w", err)
	}
	collector.subscriptionIDs = append(collector.subscriptionIDs, id)

	id, err = dnd5eEvents.ConditionAppliedTopic.On(bus).Subscribe(ctx, collector.captureConditionApplied)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("activation effect collector: subscribe to condition applied: %w", err),
			collector.Close(ctx),
		)
	}
	collector.subscriptionIDs = append(collector.subscriptionIDs, id)

	id, err = dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(ctx, collector.captureConditionRemoved)
	if err != nil {
		return nil, errors.Join(
			fmt.Errorf("activation effect collector: subscribe to condition removed: %w", err),
			collector.Close(ctx),
		)
	}
	collector.subscriptionIDs = append(collector.subscriptionIDs, id)

	return collector, nil
}

func (c *activationEffectCollector) captureHealingApplied(
	_ context.Context, event dnd5eEvents.HealingAppliedEvent,
) error {
	if event.SourceRef == nil {
		return errors.New("activation effect collector: healing source ref is required")
	}

	// Clone before validation and projection. A publisher retaining its mutable
	// ref cannot rewrite the identity already captured by this interaction.
	source := *event.SourceRef
	if err := source.IsValid(); err != nil {
		return fmt.Errorf("activation effect collector: healing source ref is invalid: %w", err)
	}
	if strings.TrimSpace(event.SourceName) == "" {
		return errors.New("activation effect collector: healing source name is required")
	}

	// A heal with no calculation is legacy, non-Activate healing — Hit Dice's
	// scalar-only shape. It is not a fact an ability activated, so it is not
	// captured: neither the clamp facts nor the publisher's own scalars are
	// mirrored onto an activation effect.
	//
	// The skip presupposes the identity above is VALID — the source-ref and
	// source-name checks already ran, so a heal with a malformed identity fails
	// closed even with no calculation. Real Hit Dice currently carries neither
	// a calculation nor that canonical identity, and it does not cross an
	// activation bus; this branch exists for whatever legacy publisher might.
	if event.Calculation == nil {
		return nil
	}

	// Validate, then deep-clone. An invalid trace is refused whole — no partial
	// effect — and a valid one is owned from here on: a publisher mutating its
	// calculation after publication cannot rewrite what this interaction
	// captured.
	if err := dnd5eEvents.ValidateRollCalculation(event.Calculation); err != nil {
		return fmt.Errorf("activation effect collector: healing calculation is invalid: %w", err)
	}

	c.append(ActivationEffect{
		Kind: EffectHealingApplied, TargetID: event.TargetID,
		Ref: source.String(), Name: event.SourceName,
		Amount: event.Applied, Requested: event.Requested,
		Before: event.HPBefore, After: event.HPAfter,
		Calculation: dnd5eEvents.CloneRollCalculation(event.Calculation),
	})
	return nil
}

func (c *activationEffectCollector) captureConditionApplied(
	_ context.Context, event dnd5eEvents.ConditionAppliedEvent,
) error {
	if event.Target == nil {
		return errors.New("activation effect collector: applied condition target is required")
	}
	if event.Condition == nil {
		return errors.New("activation effect collector: applied condition is required")
	}

	ref, name, err := activationConditionIdentity(event.Condition.Ref())
	if err != nil {
		return fmt.Errorf("activation effect collector: applied condition: %w", err)
	}

	c.append(ActivationEffect{
		Kind: EffectConditionApplied, TargetID: event.Target.GetID(), Ref: ref, Name: name,
		Address: conditions.ConditionAddressOf(event.Target.GetID(), event.Condition),
		Detail:  conditions.InstanceDetailOf(event.Condition),
	})
	return nil
}

func (c *activationEffectCollector) captureConditionRemoved(
	_ context.Context, event dnd5eEvents.ConditionRemovedEvent,
) error {
	address := dnd5eEvents.ConditionAddress{
		MemberID: event.MemberID, ConditionRef: event.ConditionRef, SourceID: event.SourceID,
	}
	if _, err := core.ParseString(event.ConditionRef); err != nil {
		return fmt.Errorf("activation effect collector: removed condition ref is invalid: %w", err)
	}
	canonical, name, err := c.names.identity(address)
	if err != nil {
		return fmt.Errorf("activation effect collector: removed condition: %w", err)
	}

	c.append(ActivationEffect{
		Kind: EffectConditionRemoved, TargetID: event.MemberID,
		Ref: canonical, Name: name, Reason: event.Reason,
		Address: dnd5eEvents.ConditionAddress{
			MemberID: event.MemberID, ConditionRef: event.ConditionRef, SourceID: event.SourceID,
		},
	})
	return nil
}

// givenID is the status a giving names, or "a status" for none.
func givenID(p *combatActions.EffectProfile) string {
	if p.Status == nil {
		return "a status"
	}
	return p.Status.ID
}

func activationConditionIdentity(ref *core.Ref) (string, string, error) {
	if ref == nil {
		return "", "", errors.New("condition ref is required")
	}

	clone := *ref
	if err := clone.IsValid(); err != nil {
		return "", "", fmt.Errorf("condition ref is invalid: %w", err)
	}
	display, ok := conditions.DisplayFor(clone)
	if !ok {
		return "", "", fmt.Errorf("condition ref %s has no display catalog entry", clone.String())
	}

	return clone.String(), display.Name, nil
}

func (c *activationEffectCollector) append(effect ActivationEffect) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.effects = append(c.effects, effect)
}

// Effects returns an independently owned snapshot in synchronous publication order.
//
// Independent all the way down: the slice is copied and each effect's
// calculation is deep-cloned, so a caller mutating the snapshot cannot rewrite
// what this interaction stored, and two calls never share a trace.
func (c *activationEffectCollector) Effects() []ActivationEffect {
	c.mu.Lock()
	defer c.mu.Unlock()
	effects := c.toldOnce(slices.Clone(c.effects))
	for i := range effects {
		effects[i].Calculation = dnd5eEvents.CloneRollCalculation(effects[i].Calculation)
	}
	return effects
}

// toldOnce drops the removals that tell a status a second time: one status
// ending on one holder is one effect.
func (c *activationEffectCollector) toldOnce(effects []ActivationEffect) []ActivationEffect {
	var addresses []dnd5eEvents.ConditionAddress
	for _, effect := range effects {
		if effect.Kind == EffectConditionRemoved {
			addresses = append(addresses, effect.Address)
		}
	}
	told := map[dnd5eEvents.ConditionAddress]bool{}
	for _, address := range c.names.once(addresses) {
		told[address] = true
	}
	kept := effects[:0:0]
	for _, effect := range effects {
		if effect.Kind == EffectConditionRemoved && !told[effect.Address] {
			continue
		}
		kept = append(kept, effect)
	}

	return kept
}

// Close revokes every subscription the collector recorded. It is idempotent,
// attempts every revocation newest-first, and preserves all cleanup failures.
func (c *activationEffectCollector) Close(ctx context.Context) error {
	c.closeOnce.Do(func() {
		var errs []error
		for i := len(c.subscriptionIDs) - 1; i >= 0; i-- {
			if err := c.bus.Unsubscribe(ctx, c.subscriptionIDs[i]); err != nil {
				errs = append(errs, err)
			}
		}
		c.closeErr = errors.Join(errs...)
	})
	return c.closeErr
}

// NewActivation returns the machine that uses one thing a character carries.
//
// # It is a sibling of NewBoundary, not an arm of NewAction
//
// [NewAction] dispatches on a populated profile of an authored
// actions.Definition, and validates one before it does anything else. The
// abilities and features a character carries have no such definition and do
// not need one: each already declares its own ActionType and enforces its own
// resources, which is the price the door actually charges. Minting a
// Definition for Dodge purely so a dispatcher recognised it would be a
// compiled price nothing charges — the exact fiction Afford's "read the price
// off the same profile" rule exists to prevent (rpg-project#300 §4).
//
// What it shares with [NewBoundary] is the shape that matters: attach
// everyone, do ONE thing on the interaction's own bus, collect dirty sheets.
//
// # Why the bus is the whole point
//
// A feature does not attach its own condition. Rage builds a RagingCondition
// and PUBLISHES it on ConditionAppliedTopic; the owner's SheetKeeper is
// subscribed and applies it. Dodge, Disengage, Hide, Help and Reckless Attack
// all take the same path.
//
// So an activation run off the bus is not an error — it is worse. The publish
// succeeds, returns nil, and the sheet is persisted with no condition on it.
// EffectiveAC silently falls back to base and nothing in the call stack says
// anything happened (the shape that bit the equip path, rpg-api#842). Running
// here means the actor was attached by [attachAll] through
// [character.Attach], so the subscription that applies the condition is live
// for exactly as long as the activation is.
//
// # It charges nothing at the door
//
// [Input.Cost] must stay NIL for an activation, and that is a real constraint
// rather than an omission. The ability spends its own slot — activateFeature
// calls consumeActionType, and a combat ability spends through the toolkit
// economy it is handed — so a Cost passed alongside would charge the same
// ledger twice and the second charge would look exactly like the first.
// "Free action" in Cost's own doc means "this package charges nothing", not
// "this costs nothing".
//
// THE CAST ARM IS THE EXCEPTION, and for the reason the rule exists rather
// than despite it. A cast has nothing underneath it: no ActivateAbility, no
// feature-owned spend, no second currency. So the door charges once and the
// machine is never told, which is the ignorance [Input.Cost] asks for — see
// [ActivationInput.cast].
//
// # A monster comes through the driven arm
//
// With [ActivationInput.Driven] set the activator is a monster whose driver
// decided the ability; see [activationMachine.startDriven]. Its price, when
// the input carries a Cost, is charged at the door like any other. Without
// Driven a monster is refused at Start, as it always was.
//
// Refuses a nil input, a member with no ID, a missing or invalid ability ref,
// and a nil roller, all before the world is loaded. The driven arm holds the
// same door: a driven ability that rolls nothing today still carries a roller,
// because the next driven ability (Hide) rolls.
func NewActivation(in *ActivationInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.MemberID == "" {
		return nil, fmt.Errorf("%w: no member is activating", ErrBadActivation)
	}
	if in.cast != nil {
		// Nothing below applies: the conditions are already built, so there is
		// no ability to look up and no dice to roll.
		return &activationMachine{
			member:   in.MemberID,
			targetID: in.TargetID,
			cast:     in.cast,
		}, nil
	}
	if in.Ability == nil {
		return nil, fmt.Errorf("%w: member %q named no ability", ErrBadActivation, in.MemberID)
	}
	if err := in.Ability.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: member %q named an unusable ability: %w",
			ErrBadActivation, in.MemberID, err)
	}
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: member %q rolls with no roller", ErrBadActivation, in.MemberID)
	}

	// BOTH pieces of caller-owned material are copied, not just the obvious
	// one. core.Ref is a mutable struct, so keeping the caller's pointer would
	// let a reused ref change WHICH ABILITY this machine activates after it was
	// constructed — a worse version of the observer-slice hazard, and one that
	// is easy to miss precisely because the slice copy right beside it looks
	// like the defence was already made.
	ability := *in.Ability

	observers := make([]int, len(in.ObserverPassivePerceptions))
	copy(observers, in.ObserverPassivePerceptions)

	return &activationMachine{
		member:    in.MemberID,
		ability:   &ability,
		targetID:  in.TargetID,
		observers: observers,
		roller:    in.Roller,
		driven:    in.Driven,
		link:      in.ApplicationID,
		chooser:   in.Chooser,
	}, nil
}

type activationMachine struct {
	member    string
	ability   *core.Ref
	targetID  string
	observers []int
	roller    dice.Roller

	// driven is [ActivationInput.Driven]: the monster's driver decided the
	// ability, and Start takes the driven arm instead of the player's.
	driven bool

	// cast is set for a gateless cast and nil for every activation. It is the
	// one branch this machine takes, and it is taken in Start.
	cast *preparedCast

	// link is [ActivationInput.ApplicationID] (activate_status.go).
	link string

	// chooser is [ActivationInput.Chooser], the courier's for the
	// activation.
	chooser StatusChooser

	// world is the loaded cast, kept at Start so a step can read what its
	// holders call the statuses they carry.
	world *Participants
}

// Start is pure preflight and runs before payment: it finds the actor and the
// target in the cast and yields the step that does the work, without touching
// either.
//
// The cast lookups happen HERE rather than inside the step for the reason
// Start exists — a member who was never passed in is a caller defect, and
// discovering it after the door has been paid at would charge somebody for an
// interaction that cannot run. It is the same preflight [strikeMachine] does
// for a combatant it was never handed.
func (m *activationMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	m.world = cast
	if m.cast == nil && callShape(cast) == shapeStatuses {
		cast.courier.chooser = m.chooser
		cast.courier.useRoller(m.roller)
		return m.statusStart(cast)
	}
	if m.cast != nil {
		return m.startCast(cast)
	}
	if m.driven {
		return m.startDriven(cast)
	}

	actor, ok := cast.Character(m.member)
	if !ok {
		// Named separately from "not in the cast at all" because a monster IS
		// in the cast and still cannot be here: its abilities are driven, not
		// declared. Its driver reaches what the driver itself decides (Disengage,
		// Dash) through [ActivationInput.Driven] and
		// [activationMachine.startDriven]. A described ability its stat block
		// lets it use is not an activation at all: it takes the action door, an
		// action definition run by [NewAction], and reaches the cast branch
		// above (rpg-project#1231).
		if _, isMonster := cast.Monster(m.member); isMonster {
			return nil, fmt.Errorf("%w: %q is a monster; its abilities are driven, not declared",
				ErrBadActivation, m.member)
		}
		return nil, fmt.Errorf("%w: %q is not a participant", ErrBadActivation, m.member)
	}

	if err := m.checkTargetContract(actor); err != nil {
		return nil, err
	}

	var target core.Entity
	if m.targetID != "" {
		found, err := memberEntity(cast, m.targetID)
		if err != nil {
			return nil, err
		}
		target = found
	}

	return m.step(actor, target), nil
}

// checkTargetContract enforces what ActivationInput.TargetID promises: required
// when the ability takes somebody, empty when it does not.
//
// # The rulebook answers, this does not decide
//
// Which abilities take a target is rules knowledge, and re-stating it here
// would be a second table to disagree with the first. So it ASKS: the sheet's
// own AvailableAbilities carries each ability's TargetKind, authored by the
// same table Afford projects into a declaration. This reads that answer and
// enforces it; it does not have an opinion about Help.
//
// # It stays quiet when the sheet cannot answer
//
// AvailableAbilities is empty for a character who is not in combat, and an
// ability this character does not carry is simply absent. NEITHER is a
// malformed call — the first is an actor-state refusal and the second is
// "unknown ability", and both belong to ErrActivationRefused. Refusing them
// here would report a barbarian out of combat as a caller defect, which is the
// exact confusion the two sentinels exist to prevent.
func (m *activationMachine) checkTargetContract(actor *character.Character) error {
	var kind character.TargetKind
	found := false
	for _, available := range actor.AvailableAbilities() {
		if available.Ref != nil && available.Ref.ID == m.ability.ID {
			kind, found = available.TargetKind, true
			break
		}
	}
	if !found {
		return nil
	}

	wantsTarget := kind == character.TargetKindSingleEntity
	switch {
	case wantsTarget && m.targetID == "":
		return fmt.Errorf("%w: %s needs a target and none was named",
			ErrBadActivation, m.ability.String())
	case !wantsTarget && m.targetID != "":
		// Refused rather than ignored. A target quietly dropped is a client
		// that believes it aimed Dodge at somebody and a server that knows
		// better, which is a disagreement nobody finds until it matters.
		return fmt.Errorf("%w: %s takes no target, but %q was named",
			ErrBadActivation, m.ability.String(), m.targetID)
	}
	return nil
}

// step is the one thing this machine does.
//
// A Gather rather than a new Step kind: "do this on the bus and hand me the
// next step" is what Gather already means, and adding a case against one
// example is the mistake this package's own step vocabulary keeps refusing to
// make.
func (m *activationMachine) step(actor *character.Character, target core.Entity) Step {
	return Gather{
		name: fmt.Sprintf("activate %s for %s", m.ability.String(), m.member),
		run: func(ctx context.Context, bus events.EventBus) (next Step, err error) {
			// Subscribe after every participant is attached but before the
			// ability publishes. This bus exists for this Resolve call alone,
			// so the collector cannot observe another interaction's facts.
			collector, err := newNamedActivationEffectCollector(ctx, bus, m.world)
			if err != nil {
				return nil, fmt.Errorf("activate %s for %q: collect effects: %w",
					m.ability.String(), m.member, err)
			}
			defer func() {
				if closeErr := collector.Close(ctx); closeErr != nil {
					next = nil
					err = errors.Join(err,
						fmt.Errorf("activate %s for %q: close effect collector: %w",
							m.ability.String(), m.member, closeErr))
				}
			}()

			out, err := actor.ActivateAbility(ctx, &character.ActivateAbilityInput{
				AbilityRef:                 m.ability,
				TargetID:                   m.targetID,
				Target:                     target,
				ObserverPassivePerceptions: m.observers,
				Roller:                     m.roller,
			})
			if err != nil {
				return nil, fmt.Errorf("activate %s for %q: %w", m.ability.String(), m.member, err)
			}

			// THE TRANSLATION, and it happens here rather than three layers
			// up. The sheet answers a refusal as (output{Success:false}, nil):
			// "not in combat", "unknown ability", "no rage charges left", and
			// every feature's own precondition come back as a SUCCESSFUL call
			// carrying a false. A machine that returned Done on that would
			// hand its caller a finished interaction that did nothing, and the
			// dirty sheets would be saved to prove it.
			//
			// Distinct sentinel from ErrBadActivation for ErrCannotPay's
			// reason: one is an actor who cannot do this right now and wants a
			// different verb, the other is content or wiring being wrong and
			// wants a developer. A single sentinel would send the first one
			// looking at the wrong sheet.
			if !out.Success {
				return nil, fmt.Errorf("%w: %s", ErrActivationRefused, out.Error)
			}
			if out.Gives != nil {
				// The use landed a status, and this path has no game to give
				// it from: refused by why the call is here (no game, or a
				// condition held), never finished having given nothing. The
				// sheet's spend is discarded with the call.
				return nil, fmt.Errorf("activate %s for %q gives %s: %w", m.ability.String(), m.member,
					givenID(out.Gives), requireShape(m.world, shapeStatuses))
			}

			effects := collector.Effects()
			if out.GrantedCapacity != "" {
				// Capacity is returned as a value rather than published. It follows
				// every bus fact because those facts happened during activation.
				effects = append(effects, ActivationEffect{
					Kind: EffectCapacityGranted, TargetID: m.member,
					Description: out.GrantedCapacity,
				})
			}

			return Done{Outcome: ActivationOutcome{
				Ability:         m.ability.String(),
				GrantedCapacity: out.GrantedCapacity,
				Effects:         effects,
			}}, nil
		},
	}
}

// startDriven is the driven arm's preflight: the activator must be a monster in
// the cast, and the ability must be one this arm knows how to land.
//
// # It mirrors the player arm, it does not replace it
//
// The player arm asks the character's sheet to ActivateAbility, and the
// ability spends the character's economy and publishes its condition. A
// monster has no sheet method for it, and its price is charged at the door,
// before this arm runs (2026-11-26, rpg-project#1131), so this arm does the one
// thing left: it publishes the SAME condition the player's ability publishes,
// on this interaction's bus, through the monster side of the cast. It charges
// nothing itself and never sees the price.
//
// # The abilities it knows are a closed list
//
// Disengage and Dash are the two. Disengage landed first, because Nimble
// Escape's Disengage was the first use case (rpg-toolkit#2032); Dash joined on
// 2026-11-27 (rpg-project#1207), a run paid at the door that lands nothing on
// the sheet. Anything else is refused by name — fail closed: a
// driven Hide routed through some other arm, or silently landing nothing,
// would report success for an interaction that did not happen. The next
// driven ability (Hide, Aggressive, Rampage…) adds its case here.
func (m *activationMachine) startDriven(cast *Participants) (Step, error) {
	if _, isCharacter := cast.Character(m.member); isCharacter {
		return nil, fmt.Errorf("%w: %q is a character; characters declare, and a driven activation is a monster's",
			ErrBadActivation, m.member)
	}
	mon, ok := cast.Monster(m.member)
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a participant", ErrBadActivation, m.member)
	}

	switch m.ability.String() {
	case refs.CombatAbilities.Disengage().String():
		if m.targetID != "" {
			return nil, fmt.Errorf("%w: %s takes no target, but %q was named",
				ErrBadActivation, m.ability.String(), m.targetID)
		}
		return m.drivenStep(cast, mon, conditions.NewDisengagingCondition(mon.GetID())), nil
	case refs.CombatAbilities.Dash().String():
		if m.targetID != "" {
			return nil, fmt.Errorf("%w: %s takes no target, but %q was named",
				ErrBadActivation, m.ability.String(), m.targetID)
		}
		// A driven Dash is only its payment. A character's Dash charges the
		// action and banks the character's speed as MovementRemaining on the
		// character's sheet; a monster's movement is not on its sheet, the
		// encounter walks an NPC one cell at a time and adds the run's speed to
		// the movement it has left itself (ruled 2026-11-27, "I agree A":
		// https://github.com/KirkDiggler/rpg-project/issues/1131#issuecomment-7200191665).
		// So this step lands NOTHING and publishes nothing: the one action was
		// charged at the door, and Input.Validate refuses a driven Dash sent
		// without that payment. The day an NPC's movement is on its sheet, this
		// arm banks it there as a player's Dash does.
		return Gather{
			name: fmt.Sprintf("driven %s for %s", m.ability.String(), m.member),
			run: func(context.Context, events.EventBus) (Step, error) {
				return Done{Outcome: ActivationOutcome{Ability: m.ability.String()}}, nil
			},
		}, nil
	default:
		return nil, fmt.Errorf("%w: %s is not yet driven for a monster; Disengage and Dash are the driven abilities",
			ErrBadActivation, m.ability.String())
	}
}

// drivenStep lands one built condition on a monster, inside the collector
// every activation result travels through, so the outcome is the player arm's
// shape: the ability's ref echoed back and the condition facts in publication
// order.
//
// It goes through [publishCondition], the cast arm's landing, rather than a
// bare publish, for rpg-toolkit#1946: the character keeper replaces a
// condition already at the same address before applying a new one, and the
// monster keeper does not. publishCondition's replaceSameAddress supplies that
// rule here, so a second driven Disengage in a turn replaces the first exactly
// as a player's second Disengage does — a "replaced" removal, then the
// application — instead of stacking two instances on the sheet.
//
// The source is [dnd5eEvents.ConditionSourceCombatAbility], the one the
// player's Disengage publishes with. Its DisengageActivated telemetry is NOT
// published: that event names a CharacterID, and the composition already
// tells the beat (encounter's activated beat, rpg-toolkit#2036).
func (m *activationMachine) drivenStep(
	cast *Participants, mon core.Entity, condition dnd5eEvents.ConditionBehavior,
) Step {
	return Gather{
		name: fmt.Sprintf("driven %s for %s", m.ability.String(), m.member),
		run: func(ctx context.Context, bus events.EventBus) (next Step, err error) {
			collector, err := newNamedActivationEffectCollector(ctx, bus, cast)
			if err != nil {
				return nil, fmt.Errorf("driven %s for %q: collect effects: %w",
					m.ability.String(), m.member, err)
			}
			defer func() {
				if closeErr := collector.Close(ctx); closeErr != nil {
					next = nil
					err = errors.Join(err,
						fmt.Errorf("driven %s for %q: close effect collector: %w",
							m.ability.String(), m.member, closeErr))
				}
			}()

			landing := preparedCondition{
				declaration: combatActions.ConditionApplication{Ref: *condition.Ref()},
				behavior:    condition,
			}
			if _, err := publishCondition(
				ctx, bus, cast, landing, mon, dnd5eEvents.ConditionSourceCombatAbility,
			); err != nil {
				return nil, fmt.Errorf("driven %s for %q: %w", m.ability.String(), m.member, err)
			}

			return Done{Outcome: ActivationOutcome{
				Ability: m.ability.String(),
				Effects: collector.Effects(),
			}}, nil
		},
	}
}

// memberEntity finds one member of the cast as an entity, character or monster.
//
// Help is the only one of the seven that takes a target, and it aids an ally —
// which in a dungeon can be a summoned or allied monster as easily as another
// character, so this does not assume the party. An ID that is neither is a
// caller defect and says so rather than passing a nil Target into an ability
// that will dereference it.
func memberEntity(cast *Participants, id string) (core.Entity, error) {
	if ch, ok := cast.Character(id); ok {
		return ch, nil
	}
	if mon, ok := cast.Monster(id); ok {
		return mon, nil
	}
	return nil, fmt.Errorf("%w: target %q is not a participant", ErrBadActivation, id)
}

// startCast is the gateless cast's preflight: every recipient is found in the
// cast before anything is published or paid for, which is the same reason the
// activation path looks its actor up here.
func (m *activationMachine) startCast(cast *Participants) (Step, error) {
	recipients := make([]core.Entity, len(m.cast.conditions))
	for index, delivery := range m.cast.conditions {
		if delivery.pending != nil {
			built, err := delivery.pending.build(cast, delivery.recipientID)
			if err != nil {
				return nil, err
			}
			m.cast.conditions[index].condition = built
		}
		recipient, err := cast.entity(delivery.recipientID)
		if err != nil {
			return nil, fmt.Errorf("%w: %s delivers to %q: %w",
				ErrBadActivation, m.cast.source.String(), delivery.recipientID, err)
		}
		recipients[index] = recipient
	}

	noEffect := ""
	if m.cast.stabilization != nil {
		if err := m.cast.stabilization.prepare(cast); err != nil {
			return nil, err
		}
	}
	if m.cast.healing != nil {
		var err error
		noEffect, err = m.cast.healing.prepare(cast)
		if err != nil {
			return nil, err
		}
	}
	return m.deliverCast(cast, recipients, noEffect), nil
}

// deliverCast applies what the cast delivers, inside the collector every
// activation result already travels through.
// Instantaneous stabilization contributes its authoritative returned fact
// directly; it does not manufacture a healing or death-save event.
//
// ONE Gather for the whole delivery, not one per condition, and the collector
// is the reason: it is opened and closed around the publishes, so the effects
// it captures are this cast's in publication order. A Gather per condition
// would give each its own collector and split one cast's record across several.
//
// # The source says a spell did it, and the condition says which one
//
// [dnd5eEvents.ConditionSourceSpell] is the KIND, and it is all the event
// carries: WHICH spell travels with the condition itself, as the source ref it
// was built with. That is the split raging already makes between "a feature
// applied this" and "the feature was Rage".
func (m *activationMachine) deliverCast(cast *Participants, recipients []core.Entity, noEffect string) Step {
	return Gather{
		name: fmt.Sprintf("cast %s for %s", m.cast.source.String(), m.member),
		run: func(ctx context.Context, bus events.EventBus) (next Step, err error) {
			collector, collectErr := newNamedActivationEffectCollector(ctx, bus, cast)
			if collectErr != nil {
				return nil, fmt.Errorf("cast %s for %q: collect effects: %w",
					m.cast.source.String(), m.member, collectErr)
			}
			defer func() {
				if closeErr := collector.Close(ctx); closeErr != nil {
					next = nil
					err = errors.Join(err,
						fmt.Errorf("cast %s for %q: close effect collector: %w",
							m.cast.source.String(), m.member, closeErr))
				}
			}()

			if m.cast.healing != nil {
				if err := m.cast.healing.deliver(ctx, bus, noEffect); err != nil {
					return nil, err
				}
			}
			if m.cast.stabilization != nil {
				fact, err := m.cast.stabilization.deliver(cast)
				if err != nil {
					return nil, err
				}
				collector.append(fact)
			}

			for index, delivery := range m.cast.conditions {
				if _, publishErr := publishCondition(
					ctx, bus, cast, delivery.condition, recipients[index], m.cast.publishedAs(),
				); publishErr != nil {
					return nil, fmt.Errorf("cast %s for %q: %w",
						m.cast.source.String(), m.member, publishErr)
				}
			}

			return Done{Outcome: ActivationOutcome{
				Ability: m.cast.source.String(),
				Effects: collector.Effects(),
			}}, nil
		},
	}
}
