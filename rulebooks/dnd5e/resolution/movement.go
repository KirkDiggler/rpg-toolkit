// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ReactionAnswer is what a triggered reactor does: nothing, swing now, or be
// asked.
type ReactionAnswer int

const (
	// ReactionNone is no swing. It is an ANSWER, not a failure: an unarmed
	// caster with no melee attack simply does not get an opportunity attack.
	// It costs the reactor nothing.
	ReactionNone ReactionAnswer = iota

	// ReactionSwing swings now with the definition, charging the reactor's
	// reaction at the one door as it is taken, before the swing. A reactor
	// who cannot pay does not react.
	ReactionSwing

	// ReactionAsk poses a [PauseOpportunity] with the definition. The pause
	// rides [MovementOutcome.Asked] and stops the step; the reactor is billed
	// only if they take it.
	ReactionAsk
)

// ReactionAttacks answers which attack a reactor swings, and whether to ask.
//
// A CAPABILITY, supplied and never defaulted, for the reason every other seam
// on this package's inputs is: what a member attacks with is read off their
// equipped weapon, and who decides — a driven monster or a player at the table
// — is the caller's to know. The caller that owns the sheets owns the answer.
//
// It is asked PER REACTOR at the moment a trigger fires, not handed a
// pre-selected list of who might react. That distinction is the point: a
// caller who had to name the reactors in advance would be deciding which
// effects can notice a step, which is precisely the rule-in-the-wiring this
// machine exists to avoid.
type ReactionAttacks interface {
	// AttackFor returns the attack this reactor swings and what to do with it.
	// The definition is read only on [ReactionSwing] and [ReactionAsk].
	AttackFor(reactorID string) (combatActions.Definition, ReactionAnswer)
}

// MovementInput is one step of a walk, offered to the rules.
type MovementInput struct {
	// Mover is who is stepping. Required.
	Mover encounter.MemberID

	// MoverKind is what the mover is, carried onto the chain event so a
	// subscriber can tell a character's step from a monster's without asking.
	MoverKind string

	// From and To are the step's endpoints, dungeon-absolute — the same
	// coordinates the Atlas draws and every other verb speaks.
	From spatial.Position
	To   spatial.Position

	// Reactions answers what a triggered reactor swings. Required: a movement
	// with no way to resolve a reaction would publish triggers and drop them,
	// which is the failure this whole slice exists to undo.
	Reactions ReactionAttacks

	// Roller rolls the reaction's attack. Required.
	Roller dice.Roller

	// Chooser answers, on the statuses path, an offer made during an
	// opportunity attack's swing (a seated bystander's Warding Flare). One
	// it does not answer pauses the step there, and [Resume] carries the
	// swing and the step on. Nil leaves it to the default: a creature
	// nobody plays takes it, and a hero is asked.
	Chooser StatusChooser

	// ForcedBy names the effect that is moving the mover against their will
	// and, by doing so, suppresses the opportunity attacks this step would
	// otherwise provoke. Nil is an ordinary walk.
	//
	// THE ZERO VALUE IS THE PROVOKING CASE, deliberately: a caller that
	// forgets this field announces a step that provokes, which is what a step
	// does. No forgotten field can silence an opportunity attack.
	//
	// It is seeded into the fold's prevention sources BEFORE the publish
	// rather than written from a chain stage, because there is no condition
	// here to write it — the cause is an effect resolution was handed, and
	// this machine is the only thing that knows the step was not chosen. The
	// existing prevention then drops the triggers; there is no second path.
	//
	// A FORCED MOVE THAT PROVOKES PASSES NIL. Dissonant Whispers sends its
	// target running and the running provokes (rpg-project#431 §0), so the
	// directive's own Provokes flag is what the caller reads to decide
	// whether to name a cause here. This field answers one question — are the
	// opportunity attacks suppressed, and by what — and the cause that
	// travels on the story beat is encounter's to carry, not this one's.
	ForcedBy *core.Ref
}

// MovementOutcome is what one step produced.
type MovementOutcome struct {
	// Mover, From and To echo the step, so a caller reading only the outcome
	// can say what happened without holding the input.
	Mover string
	From  spatial.Position
	To    spatial.Position

	// Prevented reports that a chain subscriber stopped the step, with
	// PreventionReason saying which and why. Nothing sets it today — Sentinel
	// is deferred — and it is carried rather than dropped so the day something
	// does, the caller is already reading it.
	Prevented        bool
	PreventionReason string

	// OAPrevented reports that opportunity attacks were suppressed for this
	// step, which is how Disengage reads from out here.
	OAPrevented bool

	// Reactions are what fired and settled in this output, in reactor order.
	// A resumed step reports only the reactions it settles.
	Reactions []ReactionOutcome

	// Asked are the players this step asks whether to swing, one
	// [PauseOpportunity] each, all standing at once. AN ASK STOPS THE STEP
	// (E8): with Asked set the step has not settled, so From and To are zero
	// and the mover has not moved. Reach is measured in the world as it stands
	// before the step. Each answer is resumed with [Resume] in that pre-step
	// world, and its output tells the swing, if taken, and then the step; the
	// host lands the step once, after the last asked player has answered.
	// Reactions here are the driven swings that settled before the step.
	Asked []Pause
}

func (MovementOutcome) isOutcome() {}

// ReactionOutcome is one reaction that fired during a step.
type ReactionOutcome struct {
	ConcentrationChecks []encounter.ConcentrationCheck
	ConcentrationBreaks []encounter.ConcentrationBreak
	// Attack identity is carried as facts so the host can record a resumed swing.
	AttackRef  core.Ref
	AttackName string
	DamageType string
	// ReactorID is who reacted, StatusRef is what let them — the reaction's
	// source, which the bill no longer carries — StatusName its display
	// name, and Against is who they reacted to.
	ReactorID  string
	StatusRef  string
	StatusName string
	Against    string
	// Origin is what the reacting status came from, as its giving recorded
	// it ([status.OriginOf]): the same origin the offer the reaction took
	// carries ([Offer.Origin]). Zero when the giving recorded none.
	Origin status.Origin

	// Struck is what the reaction's attack produced. A reaction that found no
	// attack to swing does not appear in the outcome at all, so this is always
	// populated.
	Struck StrikeOutcome
}

// NewMovement returns the machine that offers one step of a walk to the rules.
//
// # It is a sibling of NewBoundary and NewActivation
//
// The three share the shape that matters: attach everyone, do ONE thing on the
// interaction's own bus, collect dirty sheets. A boundary is "time happened",
// an activation is "a member used something they carry", and this is "a member
// entered a cell" — none of them is a declared action with a compiled profile,
// so none of them is an arm of [NewAction].
//
// # Why a step needs its own machine at all
//
// Because the alternative was a bus at the call site with a hand-picked cast,
// and that is a rule in the wiring. Kirk ruled it out directly (rpg-project#316,
// 2026-08-28): "a walk should load everything. if there is a trap along the
// path it will need to be loaded. i think the idea we know what to load on the
// bus will hamstring us as we want to add new things in."
//
// Running here means attachment is [attachAll] — the same one every other
// machine uses — so a trap, a hazard aura, a Sentinel feat and an ally's
// Protection are each attached and each answer for themselves. The acceptance
// test is that the NEXT thing to notice a step subscribes to MovementChain and
// needs no change here to receive the event.
//
// # It publishes, and encounter does not
//
// The natural-looking seam is [encounter.Step], which holds both endpoints. It
// is the wrong one: that module never imports events and publishes nothing at
// all, because determinism is its module law. So the step is walked there and
// announced here, which is the same division [announcerSeam] already makes for
// a clock boundary the composition noticed and cannot publish.
//
// # The reaction resolves INSIDE this interaction
//
// A trigger is answered with [Request], on this interaction's own bus and over
// its own cast, rather than handed back for the caller to run separately. That
// sameness is load-bearing twice over: the reactor's condition marked itself
// used during the fold, and a separate interaction would reload that sheet from
// data and find the meter empty; and an effect attached for this step
// contributes to the reaction's attack exactly as it would to a declared one.
//
// # It runs BEFORE the step is taken, and that is a contract not a preference
//
// The reactor swings through the ordinary strike path, which enforces melee
// reach against where the target IS. An opportunity attack fires precisely
// because the mover is LEAVING reach, so a caller that walks the member first
// and announces afterwards hands the strike a target who has already gone: the
// swing is refused as out of range and, because a refused reaction fails the
// interaction, the whole walk dies with it.
//
// So the caller announces the step, then takes it. That is also the order
// combat.MoveEntity used on the old stack — "fires a MovementChain event before
// each step" — and the order MovementPrevented needs to mean anything, since a
// step already taken cannot be prevented.
//
// Refuses a nil input, a mover with no ID, a step that goes nowhere, and a
// missing capability — all before the world is loaded.
func NewMovement(in *MovementInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Mover == "" {
		return nil, fmt.Errorf("%w: no member is moving", ErrBadMovement)
	}
	if in.From == in.To {
		return nil, fmt.Errorf("%w: member %q stepped nowhere", ErrBadMovement, in.Mover)
	}
	if in.Reactions == nil {
		return nil, fmt.Errorf("%w: member %q has no way to resolve a reaction", ErrBadMovement, in.Mover)
	}
	if in.Roller == nil {
		return nil, fmt.Errorf("%w: member %q has no roller", ErrBadMovement, in.Mover)
	}

	// Copied rather than kept by pointer, for the reason NewActivation copies
	// its ref: a caller reusing the struct must not be able to change which
	// step this machine announces after it was constructed. The cause is
	// copied too — a shared pointer would leave the caller holding the ref
	// this step says suppressed its opportunity attacks.
	cloned := *in
	cloned.ForcedBy = cloneCoreRef(in.ForcedBy)

	return &movementMachine{in: &cloned}, nil
}

type movementMachine struct {
	in   *MovementInput
	cast *Participants
}

// Start is pure preflight — NewMovement already refused what it could — and
// yields the fold without publishing.
func (m *movementMachine) Start(ctx context.Context, cast *Participants) (Step, error) {
	if cast == nil || cast.courier == nil {
		return nil, fmt.Errorf("%w: a step is heard by the statuses its cast holds", ErrNoGame)
	}
	return m.statusStart(ctx, cast)
}

func movementDamageType(d combatActions.Definition) string {
	if d.Attack != nil && len(d.Attack.Damage) > 0 {
		return string(d.Attack.Damage[0].Type)
	}
	return ""
}
