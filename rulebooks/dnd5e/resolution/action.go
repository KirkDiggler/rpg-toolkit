package resolution

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ActionInput identifies a shared action definition and the participants it targets.
//
// AttackerID is whoever acts — the swinger of a strike, the CASTER of a cast.
// The name is the strike's and stays the strike's: renaming it is a mechanical
// change across every call site and it should ride a third profile arm rather
// than this one.
type ActionInput struct {
	// ApplicationID is the caller-owned stable invocation key for maintained
	// casts. Native callers supply act identity plus an application ordinal.
	ApplicationID string

	// StatusApplicationID is the application a status effect is given under:
	// the id the session names for "this status, on this member, for this run".
	// REQUIRED when the definition's effect gives a status
	// ([combatActions.EffectProfile.Status]); ignored by every other arm.
	//
	// The id is the session's to make. This package never builds or parses it:
	// it asks whether the user already holds that application (a use is refused
	// while she does, when the status's own again refuses a second giving), and it hands the same id back in
	// [DueStatus.ApplicationID] so the session gives the status under it.
	// It is not [ActionInput.ApplicationID], which keys a maintained cast.
	StatusApplicationID string

	// From is what an effect's description came from when it is not the
	// description itself: the thing whose grant it is (a thing's grant is
	// described as the rulebook's status ability, whose ref names no thing).
	// On the statuses path the status the effect gives records it as its
	// origin ([status.FromHole]); nil records the description's own ref.
	// Read by the effect arm only.
	From *core.Ref

	// AreaCenter is the encounter-validated selected point of a persistent area.
	AreaCenter *spatial.Position

	Definition combatActions.Definition
	AttackerID string

	// TargetID is the legacy single-target spelling.
	//
	// Deprecated: use TargetIDs; put a single target in a one-element slice.
	TargetID string

	// TargetIDs is the canonical ordered target list for every profile arm.
	TargetIDs []string

	// StaleTargetPolicy is required for known-creature casts. The host chooses
	// whether an outdated location refuses the cast or produces a paid miss.
	StaleTargetPolicy StaleTargetPolicy

	// AreaMembers are the recipients a caller DERIVED from the profile's
	// declared footprint, for a [combatActions.CastTargetArea] cast. Ignored by
	// every other arm.
	//
	// A SEPARATE FIELD RATHER THAN TargetIDs, because a derived recipient and a
	// named one are not the same thing and the gates here are right to treat
	// them differently. TargetIDs is what the CALLER asked for: it is bounded
	// by MinTargets/MaxTargets, it was offered to a client, and it is re-checked
	// against the caster's reach because a client may echo a stale selection.
	// None of that is true of a member the engine worked out from a shape —
	// nobody offered it, nobody clicked it, and its membership was already
	// decided by geometry.
	//
	// Sharing one field would force every gate downstream to guess which kind
	// it was holding, and a wrong guess is invisible: an area cast would be
	// refused for naming three targets when its profile permits zero, by a rule
	// that is correct for the list it was written about.
	//
	// EMPTY IS LEGAL. A footprint that catches nobody is an ordinary outcome —
	// the cast pays its price, delivers nothing, and records honestly.
	AreaMembers []string

	// Option is the id of the menu entry the caller chose, for a profile that
	// offers one — Command's word.
	//
	// A CAST-TIME INPUT, the way an aimed cell is: content lists the menu on
	// the profile, the client sends back one id, and the engine writes it into
	// the parameters of every effect that names an OptionKey. It is not part of
	// the definition, so a spell with three words is still one declaration and
	// one selector.
	//
	// CHECKED HERE EVEN THOUGH THE CALLER ALREADY CHECKED IT. The host offers
	// the menu and validates the choice against the offer it drew; this package
	// validates it against the profile it is about to execute, and the two are
	// not the same fact — an offer is a compiled snapshot and a definition is
	// what runs. Empty on a profile with a menu, and an id the menu does not
	// list, are both refused rather than resolved into a condition bound to a
	// word nobody can obey.
	Option string

	// Components are the ACTOR's own action definitions, for a definition
	// carrying a [combatActions.SequenceProfile]. Ignored by every other arm.
	//
	// A SEQUENCE IS A SCRIPT OVER A REPERTOIRE, so the steps name refs and
	// the definitions those refs mean have to arrive from whoever holds the
	// actor — this package loads no sheets and reads no stat blocks. Supply
	// the actor's whole list, the sequence definition included; a missing
	// component is refused at this door rather than skipped mid-swing.
	Components []combatActions.Definition

	Roller dice.Roller

	// Chooser answers, on the statuses path, every offer the action's
	// statuses make: the strike's, and every door a cast or an effect opens
	// (its saves, its targeted hearing). Nil pauses the call at an offer
	// ([Output.Posed]). The legacy path never asks.
	Chooser StatusChooser
}

// NewAction validates an inert definition and dispatches by populated profile arm.
//
// # The word "cast" does not reach a machine
//
// This is the single place content chooses a sequence, and the cast arm adds no
// machine to choose from. A definition whose cast profile carries a gate is a
// [NewContest] — a save, and what a failed one delivers. One without a gate has
// nothing to resolve, so it is a DELIVERY: the conditions are built here and
// published on the interaction's bus by the activation machine's arm, which is
// the collector every activation result already travels through.
//
// Nothing below this function names a spell, a cantrip or a school. It sees a
// profile with a gate or without one (ADR-0045).
func NewAction(in *ActionInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if err := in.Definition.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
	}

	targetIDs, err := normalizeActionTargets(in.Definition.Ref, in.TargetID, in.TargetIDs)
	if err != nil {
		return nil, err
	}
	if in.Definition.Attack != nil {
		if len(targetIDs) != 1 {
			return nil, fmt.Errorf("%w: %s attack requires exactly one target; got %d",
				ErrBadAction, in.Definition.Ref.String(), len(targetIDs))
		}
		if targetIDs[0] == "" {
			return nil, fmt.Errorf("%w: %s attack target 0 is empty",
				ErrBadAction, in.Definition.Ref.String())
		}
		return NewStrike(&StrikeInput{
			AttackerID: in.AttackerID,
			TargetID:   targetIDs[0],
			Definition: in.Definition.Clone(),
			Roller:     in.Roller,
			Chooser:    in.Chooser,
		}), nil
	}
	if in.Definition.Cast != nil {
		return newCast(in, targetIDs)
	}
	if in.Definition.Sequence != nil {
		return newSequence(in, targetIDs)
	}
	if in.Definition.Effect != nil {
		return newEffect(in, targetIDs)
	}
	if in.Definition.OnlyItsPrice() {
		return newGift(in, targetIDs)
	}
	return nil, fmt.Errorf("%w: definition %q has no supported profile", ErrBadAction, in.Definition.Ref.String())
}

// normalizeActionTargets resolves the deprecated scalar at the public door.
// Its result never shares caller-owned slice storage, so a running machine is
// insulated from later edits to the input and normalization never edits it.
func normalizeActionTargets(ref core.Ref, targetID string, targetIDs []string) ([]string, error) {
	if targetID != "" && len(targetIDs) != 0 {
		return nil, fmt.Errorf("%w: %s received both TargetID and TargetIDs",
			ErrBadAction, ref.String())
	}
	if targetID != "" {
		return []string{targetID}, nil
	}

	return append([]string(nil), targetIDs...), nil
}

// newCast reads a cast profile and returns the machine that already exists for
// the shape it declares.
//
// The definition is CLONED first and everything below reads the clone: the
// save cause holds a pointer to its ref, and a caller reusing its definition
// must not be able to rewrite what a running interaction says caused the save.
func newCast(in *ActionInput, normalizedTargetIDs []string) (Machine, error) {
	definition := in.Definition.Clone()
	profile := definition.Cast
	if profile.Target == combatActions.CastTargetKnownCreature {
		if err := in.StaleTargetPolicy.validate(); err != nil {
			return nil, err
		}
	}
	casterID := in.AttackerID
	targetIDs := append([]string(nil), normalizedTargetIDs...)

	if casterID == "" {
		return nil, fmt.Errorf("%w: %s was cast by nobody", ErrBadAction, definition.Ref.String())
	}
	if err := checkCastTargets(profile, definition.Ref, targetIDs); err != nil {
		return nil, err
	}
	if err := checkCastOption(profile, definition.Ref, in.Option); err != nil {
		return nil, err
	}

	if profile.Move != nil {
		move, err := profile.Move.ForOption(in.Option)
		if err != nil && !errors.Is(err, combatActions.ErrZeroDistance) {
			return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
		}
		// Zero distance is the answer, not a failure: the actor chose
		// "nothing moves", and ForOption hands back a nil move for it — a
		// profile with no move says exactly that (#2220).
		profile.Move = move
	}

	cause := dnd5eEvents.SaveCause{
		Trigger:      dnd5eEvents.SaveTriggerSpell,
		EffectRef:    &definition.Ref,
		InstigatorID: casterID,
	}

	// A self-targeted cast resolves against ONE recipient and that recipient is
	// the caster, so the loop below runs once over the caster's own id.
	//
	// The caster rather than an empty sentinel, because the list this produces
	// becomes [CastOutcome.Targets] and each entry carries the effects
	// delivered to it. Downstream, encounter.RecordCastInput is Actor, Spell
	// and Targets and nothing else — there is no caster-side results lane — so
	// a self cast's condition can only be recorded against a target entry, and
	// an empty member is refused there with ErrNoMember AFTER the sheet writes
	// are durable. A sentinel would leave the condition applied and its beat
	// missing.
	//
	// MinTargets and MaxTargets stay zero for a self cast and that is not in
	// tension with this: they bound what the CALLER may name, and a self cast
	// lets the caller name nobody. Who received the spell is a different
	// question, answered here.
	// An area cast's recipients arrive already derived, in their own field, and
	// they replace the caller's list rather than extending it — the caller of an
	// area cast names nobody, which checkCastTargets has just confirmed.
	derived := profile.Target == combatActions.CastTargetArea
	if derived {
		targetIDs = append([]string(nil), in.AreaMembers...)
		if profile.Area.ObscuresSight {
			if in.AreaCenter == nil {
				return nil, fmt.Errorf("%w: persistent area requires its selected centre", ErrBadAction)
			}
			targetIDs = nil
		}
	}

	entries := make([]castTargetMachine, 0, len(targetIDs))
	if profile.Target == combatActions.CastTargetSelf {
		targetIDs = []string{casterID}
	}
	for _, targetID := range targetIDs {
		var inner Machine
		var err error
		switch {
		case profile.Attack != nil:
			inner = newAttackCast(definition, casterID, targetID, in.Roller, in.Chooser)
		case profile.Save != nil:
			inner, err = newGatedCast(definition, casterID, targetID, in.Option, cause, in.Roller, nil)
		default:
			// The compiler still validates shape now; maintained condition instances
			// are prepared against the complete participant universe at Start.
			var bound []preparedDelivery
			if len(profile.Maintenance) > 0 {
				bound = []preparedDelivery{}
			}
			inner, err = newGatelessCast(definition, casterID, targetID, in.Option, in.Roller, bound)
		}
		if err != nil {
			return nil, err
		}
		entries = append(entries, castTargetMachine{targetID: targetID, inner: inner})
	}

	if len(profile.Maintenance) > 0 && strings.TrimSpace(in.ApplicationID) == "" {
		return nil, fmt.Errorf("%w: maintained cast requires application identity", ErrBadAction)
	}
	applicationID := ""
	if len(profile.Maintenance) > 0 {
		applicationID = in.ApplicationID
	}
	return &castMachine{
		spell: definition.Ref, spellName: definition.Name, casterID: casterID, option: in.Option,
		profile: profile.Clone(), applicationID: applicationID, statusLink: in.ApplicationID, targets: entries,
		areaCenter:     in.AreaCenter,
		derivedTargets: derived, staleTargetPolicy: in.StaleTargetPolicy, roller: in.Roller, chooser: in.Chooser,
	}, nil
}

// CastOutcome is what one cast produced, and it is ONE type for both halves of
// the door.
//
// The session switches on [Output.Outcome] once per verb, and a cast that
// answered with a contest here and an activation there would make Cast the only
// verb needing two arms — while [ActivationOutcome] would additionally mean two
// different things depending on which verb asked for it, which is exactly the
// ambiguity a sealed outcome set exists to prevent.
//
// The deciding fact is downstream: a cast's DELIVERIES are one concept. The
// encounter writes one result beat per delivered effect, and reading them off
// two differently-shaped lists would fork every consumer of a cast — the record,
// the wire, and the client — for a difference the player never sees.
//
// CastTargetOutcome is one target's save and delivered consequences. The
// surrounding [CastOutcome.Targets] preserves caller order.
type CastTargetOutcome struct {
	TargetID string
	// Missed reports an attempted delivery to an outdated location. It never
	// carries the recipient's actual position.
	Missed bool
	Save   *ContestOutcome
	// Attack preserves the spell attack roll and its delivered consequences.
	Attack  *StrikeOutcome
	Applied []ImposedEffect

	// Warded is set when this target's own Sanctuary ward stopped the cast
	// from reaching them before any save/effect ran against them — the
	// caster failed a Wisdom save against the warding caster. Save and
	// Applied stay empty; other targets in the same multi-target cast are
	// unaffected. Nil when no ward applied.
	Warded *WardOutcome
}

// CastOutcome is one paid cast with every target outcome in caller order.
type CastOutcome struct {
	// openedArea is the runtime area this cast opens, absent otherwise.
	// [Resolve] reports it as [Output.OpenedAreas]; it is not a second copy
	// on the outcome.
	openedArea *encounter.SightAreaInput

	// AttackDamageType is the authored primary attack damage type, including on a miss.
	AttackDamageType damage.Type
	Spell            core.Ref
	CasterID         string
	Targets          []CastTargetOutcome

	// FollowUps preserves every target's damage follow-ups in target order.
	FollowUps []FollowUpOutcome
}

func (CastOutcome) isOutcome() {}

// castMachine is one cast wrapped around its ordered target machines. It
// preflights the whole list, then runs each already-started machine in order.
//
// # Preflight still happens before the door
//
// Start runs every inner machine's Start itself, rather than letting the driver
// do it when each Request is reached. That ordering is the whole point: a cast
// naming a recipient who is not in the interaction, or content that cannot be
// delivered, must be refused while [Resolve] is still in pure preflight — after
// the door, the bard has paid for a cast that cannot run.
//
// # A cast can pause inside one target
//
// The existing cast continuation freezes the target cursor, declaration and
// application identity. Earlier deliveries stay on their own sheets; unresolved
// recipients remain pending on the coordinator, not in a second membership list.
type castTargetMachine struct {
	targetID string
	missed   bool
	inner    Machine
	first    Step
}

type castMachine struct {
	areaCenter *spatial.Position

	// chooser is [ActionInput.Chooser]: the courier's for the cast, and
	// each attack cast's strike's.
	chooser StatusChooser

	spell           core.Ref
	spellName       string
	casterID        string
	option          string
	profile         combatActions.CastProfile
	targets         []castTargetMachine
	applicationID   string
	statusLink      string // the link a statuses-path cast gives under (cast_status.go)
	applicationSpec *conditions.ApplicationSpec
	application     *conditions.PreparedApplication
	cast            *Participants
	outcome         CastOutcome

	// roller rolls the Sanctuary ward save a hostile target's own condition
	// may force. The cast's own damage/save machinery keeps its roller inside
	// each castTargetMachine's inner machine; this is resolveTarget's own
	// copy for the ward check it runs BEFORE that inner machine.
	roller dice.Roller

	// derivedTargets records that this cast's recipients were worked out from a
	// declared footprint rather than named by a caller. It changes which
	// preflight checks apply — see Start.
	derivedTargets    bool
	staleTargetPolicy StaleTargetPolicy
}

func (m *castMachine) Start(ctx context.Context, cast *Participants) (Step, error) {
	m.cast = cast
	if callShape(cast) == shapeStatuses {
		return m.statusStart(ctx, cast)
	}
	if m.statusOnly() {
		// A status-only effect has no condition for this path to deliver:
		// refused by why the call is here, never run delivering nothing.
		return nil, requireShape(cast, shapeStatuses)
	}
	if len(m.profile.Maintenance) > 0 {
		if _, err := cast.entity(m.casterID); err != nil {
			return nil, fmt.Errorf("%w: maintainer %q is absent: %w", ErrBadActivation, m.casterID, err)
		}
	}
	if err := m.bindApplication(cast, false); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadAction, err)
	}
	m.outcome = CastOutcome{Spell: m.spell, CasterID: m.casterID}
	if m.profile.Area != nil && m.profile.Area.ObscuresSight {
		// The membership label is content's: the spell declares it and the
		// area carries it, and the encounter tells entry and exit by it.
		m.outcome.openedArea = &encounter.SightAreaInput{
			ID: m.casterID + "/concentration", SourceID: m.casterID,
			Ref: m.spell.String(), Name: m.spellName, Center: *m.areaCenter,
			RadiusFeet:     m.profile.Area.Footprint.SizeFeet,
			MembershipRef:  m.profile.Area.MembershipRef,
			MembershipName: m.profile.Area.MembershipName,
		}
		if m.profile.Area.MembershipRef != "" {
			m.outcome.openedArea.MembershipSourceID = areaMembershipSourceID(m.outcome.openedArea.ID)
		}
	}
	if m.profile.Attack != nil && len(m.profile.Attack.Damage) > 0 {
		m.outcome.AttackDamageType = m.profile.Attack.Damage[0].Type
	}

	// Preflight the complete list before returning any executable step. This is
	// intentionally construction-only: no rolls, publishes, spends, or removals.
	for i := range m.targets {
		target := &m.targets[i]
		if m.application != nil {
			inner, err := m.maintainedTarget(i)
			if err != nil {
				return nil, err
			}
			target.inner = inner
		}
		if err := validateRecipientCooldown(&m.profile, cast, target.targetID); err != nil {
			return nil, err
		}
		first, err := target.inner.Start(ctx, cast)
		if err != nil {
			return nil, fmt.Errorf("target %d %q: %w", i, target.targetID, err)
		}
		if target.targetID != "" {
			var err error
			switch {
			case m.profile.Target == combatActions.CastTargetKnownCreature:
				target.missed, err = validateKnownCreatureTarget(ctx, cast, m.casterID, target.targetID, m.profile.RangeFeet, m.staleTargetPolicy)
			case m.profile.Target == combatActions.CastTargetTouch:
				err = validateTouchTarget(ctx, m.casterID, target.targetID)
			case m.profile.Healing != nil:
				err = validateRangedHealingTarget(ctx, m.casterID, target.targetID, m.profile.RangeFeet)
			case m.derivedTargets:
				err = castRecipientIsEligible(cast, target.targetID)
			default:
				err = validateCastTarget(ctx, cast, m.casterID, target.targetID, m.profile.RangeFeet)
			}
			if err != nil {
				return nil, fmt.Errorf("target %d %q: %w", i, target.targetID, err)
			}
		}
		target.first = first
	}

	resolve := m.resolveTarget(0)
	if m.application != nil {
		return m.beginApplication(resolve)
	}
	return resolve, nil
}

func (m *castMachine) resolveTarget(index int) Step {
	if index >= len(m.targets) {
		return Done{Outcome: m.outcome}
	}
	target := m.targets[index]
	if target.missed {
		// Defer recording until the door has paid, just like a delivery.
		return Gather{name: "miss known target", run: func(context.Context, events.EventBus) (Step, error) {
			m.outcome.Targets = append(m.outcome.Targets, CastTargetOutcome{TargetID: target.targetID, Missed: true})
			return m.finishTarget(index, m.resolveTarget(index+1)), nil
		}}
	}
	if m.profile.Attack != nil {
		// The strike owns both Sanctuary checks for an attack cast.
		return m.castRequest(target, index)
	}
	return m.sanctuaryGate(target, index)
}

// castRequest is this target's own cast machine, wrapped in the Request that
// records its shaped outcome and moves on to the next target. Pulled out of
// resolveTarget so sanctuaryGate can insert itself as the step BEFORE this
// one runs, for exactly this target, without touching what happens once it
// does.
func (m *castMachine) castRequest(target castTargetMachine, index int) Step {
	req := Request{
		name:    "cast " + m.spell.String() + " on " + target.targetID,
		machine: startedMachine{first: target.first},
		next: func(_ context.Context, out Outcome) (Step, error) {
			shaped, err := m.shapeTarget(target.targetID, out)
			if err != nil {
				return nil, err
			}
			m.outcome.Targets = append(m.outcome.Targets, shaped)
			if shaped.Attack != nil {
				m.outcome.FollowUps = append(m.outcome.FollowUps, shaped.Attack.FollowUps...)
				if shaped.Attack.Retaliation != nil {
					m.outcome.FollowUps = append(m.outcome.FollowUps, shaped.Attack.Retaliation.Result.FollowUps...)
				}
			}
			if shaped.Save != nil {
				m.outcome.FollowUps = append(m.outcome.FollowUps, shaped.Save.FollowUps...)
			}
			return m.finishTarget(index, m.resolveTarget(index+1)), nil
		},
	}
	// A gateless target's inner machine never poses (there is no save to
	// offer a die on), so onPause here is reached only for a gated cast — the
	// same "opt in where a pose can genuinely arrive" rule [requestSave]
	// follows.
	req.onPause = func(_ context.Context, contest Pause) (Step, error) {
		return poseCast(m, index, contest)
	}
	return req
}

// sanctuaryGate runs Sanctuary's self-break and ward check before this
// target's own cast machine — gated on hostility rather than a per-spell
// harmful/beneficial classification, which does not exist anywhere in this
// content model. RAW's "attack or a harmful spell" maps onto "a spell aimed
// at an enemy": the caster→target stance, read the one way execution reads a
// stance ([authoritativeStance]), the way the strike's frame reads it. A cast
// at a target that is known not hostile (self, an ally, a member of no
// faction — Cure Wounds, Guidance, Healing Word) never reaches the ward check
// at all.
//
// An unknown stance, or no cast to ask, fails the cast (R13): a ward that
// cannot be decided is never silently skipped.
//
// This is still a second predicate beside the strike's, which asks the held
// rule ([strikeWards]). Sanctuary's held rule answers for attack rolls only —
// its gate answers any other roll "does not apply" — so asking it for a save
// or no-roll cast would switch the ward off for Bane silently. Folding this
// gate into the held rule needs the frame to name a harmful cast and the held
// rule to answer for one; both are root's (rpg-toolkit#1958 item 3).
//
// See docs/ideas/cleric/plan.md's Sanctuary section.
func (m *castMachine) sanctuaryGate(target castTargetMachine, index int) Step {
	next := m.castRequest(target, index)
	return Gather{
		name: "sanctuary check " + target.targetID,
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			hostile, err := castIsHostile(ctx, m.casterID, target.targetID)
			if err != nil {
				return nil, err
			}
			if !hostile {
				return next, nil
			}
			if err := endSanctuaryIfHeld(ctx, bus, m.cast, m.casterID); err != nil {
				return nil, err
			}
			pending := pendingSanctuaryWards(m.cast, m.casterID, target.targetID)
			return m.wardCastStep(pending, 0, target, index, next)
		},
	}
}

// castIsHostile answers whether a cast from casterID at targetID is aimed at
// an enemy, from the authoritative stance. Errors: no cast installed
// ([ErrBadWorld]), or a stance the cast cannot answer (wrapping
// [contributions.ErrRuleCannotAnswer]).
func castIsHostile(ctx context.Context, casterID, targetID string) (bool, error) {
	cast, ok := gamectx.CastOf(ctx)
	if !ok {
		return false, fmt.Errorf("%w: sanctuary check: no cast installed", ErrBadWorld)
	}
	return castStanceIsHostile(cast, casterID, targetID)
}

// castStanceIsHostile is [castIsHostile] over a cast already in hand.
func castStanceIsHostile(cast gamectx.Cast, casterID, targetID string) (bool, error) {
	stance, known := authoritativeStance(cast, casterID, targetID).Get()
	if !known {
		return false, fmt.Errorf("sanctuary check on %q: %w: the stance from %q is unknown",
			targetID, contributions.ErrRuleCannotAnswer, casterID)
	}
	return stance == contributions.StanceHostile, nil
}

// wardCastStep is [strikeMachine.wardCheckStep]'s Cast sibling: it works
// through pending Sanctuary wards on ONE target as nested saving throws. The
// difference from Strike is what a failure does — a multi-target cast (Bane,
// up to three creatures) must not let one warded recipient cancel the
// others, so a failed save here records THIS target as warded and moves on
// to resolveTarget(index+1) rather than ending the whole cast. Sets no
// onPause, [strikeMachine.wardCheckStep]'s same documented gap.
//
// Errors: [ErrWardUnreadable] from [wardSaveDC] — the cast fails rather than
// skipping the ward.
func (m *castMachine) wardCastStep(
	pending []*conditions.SanctuaryCondition, wardIndex int, target castTargetMachine, index int, next Step,
) (Step, error) {
	if wardIndex >= len(pending) {
		return next, nil
	}
	ward := pending[wardIndex]
	dc, err := wardSaveDC(target.targetID, ward)
	if err != nil {
		return nil, err
	}
	return requestSave(wardSaveInput(m.casterID, ward, dc, m.roller),
		func(_ context.Context, out SaveOutcome) (Step, error) {
			if !out.Result.Success {
				m.outcome.Targets = append(m.outcome.Targets, CastTargetOutcome{
					TargetID: target.targetID,
					Warded:   &WardOutcome{SourceID: ward.SourceID, Ability: abilities.WIS, Save: out.Result},
				})
				return m.finishTarget(index, m.resolveTarget(index+1)), nil
			}
			return m.wardCastStep(pending, wardIndex+1, target, index, next)
		}), nil
}

// concentrationHeldBy asks the rulebook maintenance capability. Invalid or
// competing claims are errors, never an arbitrary first concrete condition.
func concentrationHeldBy(cast *Participants, memberID string) (*conditions.ConcentrationQueryOutput, error) {
	return conditions.ConcentrationHeld(&conditions.ConcentrationQueryInput{Conditions: heldConditions(cast, memberID)})
}

// startedMachine hands back a step somebody else already preflighted.
//
// It exists so a composition can run its inner machine's Start at its OWN Start
// — before payment — and still give the driver a [Machine] to run, which is
// what [Request] takes. Nothing else implements Machine this way, and nothing
// should: a machine that has already started is not a machine anybody may start
// twice, and this one is unexported and constructed in exactly one place.
type startedMachine struct{ first Step }

func (m startedMachine) Start(context.Context, *Participants) (Step, error) { return m.first, nil }

// shapeTarget turns one inner machine's answer into its ordered target result.
//
// Both arms are exhaustive and the default is a refusal rather than a zero
// CastTargetOutcome: an inner machine producing something unexpected is a defect in
// this file, and an empty cast that reported success would hide it behind a
// record saying the cantrip did nothing.
func (m *castMachine) shapeTarget(targetID string, out Outcome) (CastTargetOutcome, error) {
	outcome := CastTargetOutcome{TargetID: targetID}
	switch inner := out.(type) {
	case StrikeOutcome:
		if m.profile.Attack == nil {
			return CastTargetOutcome{}, fmt.Errorf("%w: non-attack cast produced a strike", ErrBadStep)
		}
		if inner.Warded != nil {
			outcome.Warded = inner.Warded
		} else {
			outcome.Attack = &inner
			if inner.Hit && m.profile.Move != nil {
				move := directiveFor(m.profile.Move, m.casterID)
				ref := m.spell
				outcome.Applied = append(outcome.Applied, ImposedEffect{
					Kind: ImposedMove, Ref: &ref, Description: describeMove(*move),
					RecipientID: targetID, Move: move,
				})
			}
			for _, condition := range inner.Conditions {
				outcome.Applied = append(outcome.Applied, condition.Imposed...)
			}
		}
		return outcome, nil
	case ContestOutcome:
		if m.profile.Save == nil {
			return CastTargetOutcome{}, fmt.Errorf("%w: %s has no gate and contested a save", ErrBadStep, m.spell.String())
		}
		contest := inner
		outcome.Save = &contest
		outcome.Applied = contest.Imposed
		return outcome, nil
	case ActivationOutcome:
		if m.profile.Save != nil {
			return CastTargetOutcome{}, fmt.Errorf("%w: %s has a gate and delivered without contesting it", ErrBadStep, m.spell.String())
		}
		applied, err := deliveredEffects(m.spell, inner.Effects)
		if err != nil {
			return CastTargetOutcome{}, err
		}
		outcome.Applied = applied
		return outcome, nil
	default:
		return CastTargetOutcome{}, fmt.Errorf("%w: %s produced %T", ErrBadStep, m.spell.String(), out)
	}
}

// deliveredConditions reads the gateless delivery's captured facts back as the
// cast's applied effects.
//
// The activation collector validates and owns the applied facts. Translate each
// supported kind without reducing healing to a condition or losing its trace.
func deliveredEffects(spell core.Ref, effects []ActivationEffect) ([]ImposedEffect, error) {
	applied := make([]ImposedEffect, 0, len(effects))
	for _, effect := range effects {
		if effect.Kind == EffectStabilized {
			ref := spell
			applied = append(applied, ImposedEffect{Kind: ImposedStabilized, Ref: &ref,
				Description: effect.Name, RecipientID: effect.TargetID, Stabilization: effect.Stabilization})
			continue
		}
		if effect.Kind == EffectConditionRemoved {
			// effect.Name was read by the activation collector from the holder's
			// own entry before anything ended.
			applied = append(applied, removedEffect(effect.Address, effect.Name, effect.Reason, fmt.Sprintf("%s ended (%s)", effect.Name, effect.Reason)))
			continue
		}
		if effect.Kind == EffectHealingApplied {
			ref, err := core.ParseString(effect.Ref)
			if err != nil {
				return nil, err
			}
			applied = append(applied, ImposedEffect{Kind: ImposedHealing, Ref: ref, Description: effect.Name,
				RecipientID: effect.TargetID, Amount: effect.Amount, Requested: effect.Requested, Before: effect.Before,
				After: effect.After, Calculation: dnd5eEvents.CloneRollCalculation(effect.Calculation)})
			continue
		}
		if effect.Kind != EffectConditionApplied {
			return nil, fmt.Errorf("%w: %s delivered %q, and a gateless cast delivers conditions or healing",
				ErrBadStep, spell.String(), effect.Kind)
		}
		ref, err := core.ParseString(effect.Ref)
		if err != nil {
			return nil, fmt.Errorf("%w: %s delivered an unusable condition ref %q: %w",
				ErrBadStep, spell.String(), effect.Ref, err)
		}
		name, err := conditionDescription(*ref)
		if err != nil {
			return nil, fmt.Errorf("%w: %s delivered %w", ErrBadStep, spell.String(), err)
		}
		applied = append(applied, ImposedEffect{
			Kind:        ImposedCondition,
			Ref:         ref,
			Description: name,
			RecipientID: effect.TargetID,
			Address:     effect.Address,
			Detail:      effect.Detail,
		})
	}

	return applied, nil
}

// castRecipientIsEligible checks one preflighted participant's current
// eligibility without mutating a sheet or consuming randomness.
//
// APPLIES TO EVERY RECIPIENT, named or derived. Being unconscious does not stop
// a thunderclap reaching you, but it is still the rulebook's answer to whether
// this cast may resolve against you, and it is answered from the sheet rather
// than from the map.
func castRecipientIsEligible(cast *Participants, targetID string) error {
	target, err := combatantFor(cast, targetID)
	if err != nil {
		return err
	}
	state := combat.ClassifyLifeState(combat.LifeStateInput{
		Kind: combat.CombatantKindMonster, Down: combat.IsDown(target),
	})
	if character, ok := cast.Character(targetID); ok {
		state = character.ParticipationView().LifeState
	}
	if !combat.ParticipationFor(state).AttackTarget {
		return fmt.Errorf("%w: target is not currently eligible", ErrBadAction)
	}
	return nil
}

// validateCastTarget checks one NAMED target's eligibility and the caster's
// reach to it.
//
// NOT APPLIED TO A DERIVED RECIPIENT, and the distinction is not a shortcut.
// This measures from the CASTER, which answers "could you have aimed there" —
// the right question for a target a client picked, and the wrong one for a
// member the engine found inside a shape. The two coincide only while a
// footprint is centred on the caster and reaches exactly as far as the spell's
// range, which is true of Thunderclap and of nothing after it: a twenty-foot
// burst dropped at a hundred and fifty feet catches creatures a hundred and
// seventy feet away, every one of which this check would refuse. Containment
// was already decided by whoever derived the members; asking a different
// question here would silently constrain what shapes can exist.
func validateCastTarget(
	ctx context.Context, cast *Participants, casterID, targetID string, rangeFeet int,
) error {
	if err := castRecipientIsEligible(cast, targetID); err != nil {
		return err
	}
	room, err := gamectx.RequireRoom(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrBadWorld, err)
	}
	casterPosition, ok := room.GetEntityPosition(casterID)
	if !ok {
		return fmt.Errorf("%w: caster %q has no position", ErrBadWorld, casterID)
	}
	targetPosition, ok := room.GetEntityPosition(targetID)
	if !ok {
		return fmt.Errorf("%w: target %q has no position", ErrBadWorld, targetID)
	}
	maximum := float64(encounter.CellsFromFeet(rangeFeet))
	if distance := room.GetGrid().Distance(casterPosition, targetPosition); distance > maximum {
		return fmt.Errorf("%w: distance %.0f cells exceeds maximum %.0f cells (%d feet)",
			ErrOutOfRange, distance, maximum, rangeFeet)
	}
	return nil
}

func checkCastTargets(profile *combatActions.CastProfile, ref core.Ref, targetIDs []string) error {
	if profile == nil {
		return fmt.Errorf("%w: %s has no cast profile", ErrBadAction, ref.String())
	}
	if len(targetIDs) < profile.MinTargets || len(targetIDs) > profile.MaxTargets {
		return fmt.Errorf("%w: %s requires %d..%d targets, got %d", ErrBadAction,
			ref.String(), profile.MinTargets, profile.MaxTargets, len(targetIDs))
	}
	seen := make(map[string]struct{}, len(targetIDs))
	for i, targetID := range targetIDs {
		if targetID == "" {
			return fmt.Errorf("%w: %s target %d is empty", ErrBadAction, ref.String(), i)
		}
		if _, exists := seen[targetID]; exists {
			return fmt.Errorf("%w: %s target %q is duplicated", ErrBadAction, ref.String(), targetID)
		}
		seen[targetID] = struct{}{}
	}
	return nil
}

// checkCastOption refuses a choice the profile's menu does not answer for,
// before the door charges anybody.
//
// FAIL CLOSED IN BOTH DIRECTIONS, and the two refusals are different bugs. A
// profile that offers a menu and receives nothing has lost the player's choice
// somewhere between the client and here; a profile that offers no menu and
// receives an id has a caller sending a word to a spell that has none. Either
// one resolved rather than refused would land a condition configured by
// whatever the factory defaults to, which for a compulsion is a creature
// obeying an order nobody gave.
//
// It is [combatActions.CastProfile.HasOption] that answers, rather than a scan
// written here: content owns what its menu contains, and an empty menu answers
// false for every id, which is the second refusal for free.
func checkCastOption(profile *combatActions.CastProfile, ref core.Ref, option string) error {
	if len(profile.Options) > 0 && option == "" {
		return fmt.Errorf("%w: %s offers %d options and the cast chose none",
			ErrBadAction, ref.String(), len(profile.Options))
	}
	if option != "" && !profile.HasOption(option) {
		return fmt.Errorf("%w: %s does not offer the option %q",
			ErrBadAction, ref.String(), option)
	}

	return nil
}

// newGatedCast is a save and what failing it costs, which is exactly
// [NewContest]. The saver is the creature the cast named; the damage and the
// condition are the profile's, handed over as the contest's two consequences.
//
// # One condition, on the saver
//
// The contest's scope is one saver, one gate, one condition and one damage set,
// so a profile declaring more than one effect, or one that lands on the caster,
// is REFUSED rather than half-delivered. Neither exists in content today and
// both are real shapes — a spell that damages its target and buffs its caster
// on the same failed save arrives with its own customer, and it will widen the
// contest rather than being smuggled through this branch.
func newGatedCast(
	definition combatActions.Definition, casterID, targetID, option string,
	cause dnd5eEvents.SaveCause, roller dice.Roller, prebuilt *preparedCondition,
) (Machine, error) {
	profile := definition.Cast

	var application combatActions.ConditionApplication
	switch len(profile.Effects) {
	case 0:
	case 1:
		effect := profile.Effects[0]
		if effect.Recipient != combatActions.CastRecipientTarget {
			return nil, fmt.Errorf(
				"%w: %s contests a save and delivers to its caster, which no contest can do",
				ErrBadAction, definition.Ref.String())
		}
		if effect.SaveDCKey != "" {
			// The DC is bound from the caster's sheet when the cast starts, and
			// only the gateless delivery does that today. A contested effect
			// that keeps a DC arrives with its own customer; until then it is
			// refused rather than imposed without the number it declared.
			return nil, fmt.Errorf("%w: %s keeps the caster's save DC on a contested effect, which no contest binds yet",
				ErrBadAction, definition.Ref.String())
		}
		parameters, err := bindCast(effect, casterID, option)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrBadAction, definition.Ref.String(), err)
		}
		application = combatActions.ConditionApplication{Ref: effect.Ref, Parameters: parameters}
	default:
		return nil, fmt.Errorf("%w: %s declares %d conditions on one save, and a contest delivers one",
			ErrBadAction, definition.Ref.String(), len(profile.Effects))
	}

	return NewContest(&ContestInput{
		Gate:            profile.Save,
		SaverID:         targetID,
		Application:     application,
		prepared:        prebuilt,
		Damage:          profile.Damage,
		DamageIfInjured: profile.DamageIfInjured,
		Move:            directiveFor(profile.Move, casterID),
		// The compiled definition is the provenance pair: its ref names the
		// spell and its name is what the player reads on the roll.
		SourceName: definition.Name,
		Cause:      cause,
		Roller:     roller,
	}), nil
}

// directiveFor turns content's declaration into the contest's directive by
// adding the one thing content cannot know: who the move is measured from.
//
// The caster, for everything that moves anybody today. A spell that shoves away
// from somewhere else — a point on the floor, a wall, the creature that was hit
// rather than the one who cast — is a real shape and it arrives with a
// declaration that says so, rather than by reinterpreting this line.
func directiveFor(declared *combatActions.CastMove, casterID string) *MoveDirective {
	if declared == nil {
		return nil
	}

	return &MoveDirective{
		Policy:   declared.Policy,
		AnchorID: casterID,
		Cells:    declared.Cells,
		Speed:    declared.Speed,
		// Always false from a cast — the turn budget belongs to a move that IS
		// somebody's turn, and a cast is never that. Copied anyway, so the day
		// content declares one it is not silently dropped by a field this
		// function forgot to carry.
		Turn:     declared.Turn,
		Pays:     declared.Pays,
		Provokes: declared.Provokes,
	}
}

// statusOnly reports whether the cast carries an effect that gives a
// status and names no condition, which only the statuses path can give.
func (m *castMachine) statusOnly() bool {
	for _, e := range m.profile.Effects {
		if e.Status != nil && e.Ref == (core.Ref{}) {
			return true
		}
	}
	return false
}

// newGatelessCast is a delivery, not a resolution. Nobody resists it, so there
// is nothing to roll and no policy to apply: the conditions are built here —
// pure, before the door charges anybody — and published on the interaction's
// bus by the activation machine's cast arm.
//
// Damage with no gate is refused. Undefended damage is a real shape (a magic
// missile has one) and it is not this one: every consequence in this slice is
// either contested or a condition, and a branch that silently dropped a
// declared damage pool would be the affordance-with-nothing-behind-it this
// stack keeps finding.
func newGatelessCast(definition combatActions.Definition, casterID, targetID, option string, roller dice.Roller, bound []preparedDelivery) (Machine, error) {
	profile := definition.Cast
	if len(profile.Damage) > 0 {
		return nil, fmt.Errorf("%w: %s deals damage with no save, which this module cannot yet deliver",
			ErrBadAction, definition.Ref.String())
	}

	deliveries := bound
	if bound == nil {
		deliveries = make([]preparedDelivery, 0, len(profile.Effects))
		for _, effect := range profile.Effects {
			if effect.Ref == (core.Ref{}) {
				// A status-only effect names no condition: there is nothing to
				// prepare, and only the statuses path gives it. A legacy Start
				// refuses a cast that carries one ([castMachine.Start]).
				continue
			}
			recipientID, counterpartID := casterID, targetID
			if effect.Recipient == combatActions.CastRecipientTarget {
				recipientID, counterpartID = targetID, casterID
			}
			parameters, err := bindCast(effect, counterpartID, option)
			if err != nil {
				return nil, fmt.Errorf("%w: %s: %w", ErrBadAction, definition.Ref.String(), err)
			}
			if effect.SaveDCKey != "" {
				// The caster's DC is on a sheet this constructor cannot see; the
				// condition is built when the cast starts ([pendingDelivery]).
				deliveries = append(deliveries, preparedDelivery{
					recipientID: recipientID,
					pending: &pendingDelivery{
						ref: effect.Ref, parameters: parameters, saveDCKey: effect.SaveDCKey,
						casterID: casterID, sourceRef: definition.Ref.String(),
					},
				})
				continue
			}
			prepared, err := prepareCondition(
				combatActions.ConditionApplication{Ref: effect.Ref, Parameters: parameters},
				recipientID, definition.Ref.String(),
			)
			if err != nil {
				return nil, err
			}
			deliveries = append(deliveries, preparedDelivery{condition: prepared, recipientID: recipientID})
		}

	}
	prepared := &preparedCast{source: definition.Ref, conditions: deliveries}
	if profile.Stabilize {
		prepared.stabilization = &preparedStabilization{targetID: targetID, source: definition.Ref, name: definition.Name}
	}
	if profile.Healing != nil {
		if roller == nil {
			return nil, fmt.Errorf("%w: healing requires a roller", ErrBadAction)
		}
		ref := definition.Ref
		prepared.healing = &preparedHealing{declaration: profile.Healing.Clone(), targetID: targetID,
			source:   dnd5eEvents.RollSource{Ref: &ref, Name: definition.Name, SourceID: casterID},
			excludes: append([]string(nil), profile.HealingExcludes...), roller: roller}
	}
	return NewActivation(&ActivationInput{
		MemberID: casterID,
		TargetID: targetID,
		cast:     prepared,
	})
}

// bindCounterpart writes the cast's OTHER party into the parameter the effect
// names, and hands back the condition's complete configuration.
//
// The key is DECLARED by content rather than conventional here, because the two
// conditions this slice ships spell it differently and mean different things by
// it: True Strike is keyed to the target its advantage is good against, Vicious
// Mockery records the bard who imposed it. Both factories refuse a config
// without it, so a binding this function skipped would fail at build time
// rather than resolving into a condition bound to nobody.
func bindCounterpart(effect combatActions.CastEffect, counterpartID string) (json.RawMessage, error) {
	if effect.CounterpartKey == "" {
		return append(json.RawMessage(nil), effect.Parameters...), nil
	}
	if counterpartID == "" {
		return nil, fmt.Errorf("condition %s binds %q to the cast's other party, and there is none",
			effect.Ref.String(), effect.CounterpartKey)
	}

	return writeParameter(effect.Ref, effect.Parameters, effect.CounterpartKey, counterpartID)
}

// bindCast writes BOTH of a cast's bindings onto one configuration: the other
// party first, then the word the caller chose.
//
// Chained rather than computed side by side, because the two land on the same
// object. Each binding reading the effect's own parameters would hand back a
// configuration carrying one of them and not the other, and the factories
// refuse a config missing either — so the binding that was made would be
// refused as the binding that was not.
func bindCast(effect combatActions.CastEffect, counterpartID, option string) (json.RawMessage, error) {
	bound, err := bindCounterpart(effect, counterpartID)
	if err != nil {
		return nil, err
	}

	return bindOption(effect, bound, option)
}

// bindOption writes the CHOSEN WORD into the parameter the effect names, the
// way bindCounterpart writes the other party into its own.
//
// It takes the parameters rather than reading the effect's, because it is the
// second of two bindings onto one object — see bindCast, which is the only
// caller and the reason this signature differs from its sibling's.
//
// An effect that names a key and receives nothing is REFUSED rather than bound
// to the empty string. The menu was checked at the cast door against the
// profile, so arriving here with no choice means a door was skipped, and a
// compulsion carrying no word is an order the driver cannot read.
func bindOption(
	effect combatActions.CastEffect, parameters json.RawMessage, option string,
) (json.RawMessage, error) {
	if effect.OptionKey == "" {
		return parameters, nil
	}
	if option == "" {
		return nil, fmt.Errorf("condition %s binds %q to the cast's chosen option, and there is none",
			effect.Ref.String(), effect.OptionKey)
	}

	return writeParameter(effect.Ref, parameters, effect.OptionKey, option)
}

// writeParameter puts one value — an id, a word, a DC — under one key in a
// condition's configuration and hands the whole object back.
//
// The parameters it is given may already carry a binding, so it re-reads them
// rather than starting from the effect: what comes back is everything content
// authored plus everything the engine has bound so far.
func writeParameter(ref core.Ref, parameters json.RawMessage, key string, value any) (json.RawMessage, error) {
	fields := map[string]json.RawMessage{}
	if len(parameters) > 0 {
		if err := json.Unmarshal(parameters, &fields); err != nil {
			return nil, fmt.Errorf("condition %s parameters are not an object: %w", ref.String(), err)
		}
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("condition %s %s %v: %w", ref.String(), key, value, err)
	}
	fields[key] = encoded

	bound, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("condition %s parameters: %w", ref.String(), err)
	}

	return bound, nil
}

// newAttackCast delegates a cast's attack delivery to the ordinary strike path.
// Payment belongs to the outer cast; the inner definition declares no cost.
func newAttackCast(
	definition combatActions.Definition, casterID, targetID string, roller dice.Roller, chooser StatusChooser,
) Machine {
	attack := definition.Cast.Attack.Clone()
	return NewStrike(&StrikeInput{AttackerID: casterID, TargetID: targetID,
		Definition: combatActions.Definition{Ref: definition.Ref, Name: definition.Name, Attack: &attack},
		Roller:     roller, Chooser: chooser})
}

// areaMembershipSourceID is the opaque source id an area's membership label
// carries: a digest of the area id, so a member told it entered learns which
// area without learning the caster behind its id.
func areaMembershipSourceID(areaID string) string {
	sum := sha256.Sum256([]byte(areaID))
	return hex.EncodeToString(sum[:16])
}
