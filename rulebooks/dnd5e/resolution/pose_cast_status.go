// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/events"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
)

// pose_cast_status.go is a cast on the statuses path paused at a status's
// offer (courier plan R9, round 2), the strike's way ([machineStrikeStatus]):
// an offer the door does not answer stops the cast, which freezes what it
// needs to go on and returns a [Pause] of kind [PauseStatusOffer]. Three
// places can pause:
//
//   - a hearing of cast or cast_seen: the courier is frozen beside the
//     participant whose hearing it was; the resume carries it on and hears
//     the participants after them, then every target;
//   - a target's targeted: the courier is frozen beside the target's index;
//     the resume carries it on, and what the target answered (a ward's Stop)
//     goes on as if it had answered at once;
//   - an attack cast's strike: the strike freezes itself
//     ([machineStrikeStatus]) and the cast holds its frozen header whole, as
//     the legacy cast holds a target's ([frozenCast.Inner]); the resume
//     resumes the strike through the one table and goes on from its outcome.
//
//   - a target's saving throw: the save is frozen where it stands
//     ([openTest]) beside the courier, with the damage pools read before
//     it; the resume carries the save on and goes on from what it settled.
//   - a target's hurt from the spell's damage (an offer on hurt, a
//     concentration save asked there): the damage has landed; the target's
//     outcome so far is frozen beside the courier; the resume carries it
//     on and lands the rest of the cast on the target, when a failed save
//     or none leaves any ([castPhaseHurt]).
//   - a target's dropped_to_zero from the spell's damage (Undead
//     Fortitude's save, where a held Resistance offers): the blow is
//     pending, nothing of it landed; it is frozen with the target's outcome
//     so far beside the courier, and the resume lands it, hears the
//     target's hurt, and lands the rest of the cast ([castPhaseDropped]).
//
// The givings are heard in hearings that cannot pause
// ([courier.sealedHear]): an offer made there is passed over
// ([PassedOffer]). The
// targets the cast already reached are in the frozen outcome and are never
// reached again; the targets after the pause are checked again at the
// resume. A cast is one told unit, so nothing settles with the pause; a
// paused strike's concentration checks are told at the pause, as the legacy
// cast tells them.

// machineCastStatus is a cast on the statuses path frozen at a status's
// offer.
const machineCastStatus = "cast.status_offer"

// init registers the resumer. The file is named to sort after pause.go,
// whose init makes the table: a package's files are initialised in name
// order.
func init() {
	resumers[machineCastStatus] = resumeCastStatus
}

// castPhase is where a cast on the statuses path paused.
type castPhase string

const (
	// castPhaseSeen is the hearing of cast (the caster's) or cast_seen.
	castPhaseSeen castPhase = "cast_seen"
	// castPhaseTargeted is a target's hearing of targeted.
	castPhaseTargeted castPhase = "targeted"
	// castPhaseStrike is an attack cast's strike at a target.
	castPhaseStrike castPhase = "strike"
	// castPhaseSave is a target's saving throw against the spell.
	castPhaseSave castPhase = "save"
	// castPhaseHurt is a target's hearing of hurt from the spell's damage,
	// the damage landed.
	castPhaseHurt castPhase = "hurt"
	// castPhaseDropped is a target's hearing of dropped_to_zero from the
	// spell's damage, the blow pending.
	castPhaseDropped castPhase = "dropped_to_zero"
)

// frozenCastStatus is a cast on the statuses path stopped at an offer: what
// rebuilds the cast (its definition, as the cast resolved it, its caster,
// option, link and targets), where it paused (the phase, the participant
// whose cast or cast_seen hearing it was, or the target's index), the
// outcome so far, the turn's price of a yes, and the frozen courier or the
// strike's own frozen header.
type frozenCastStatus struct {
	Definition combatActions.Definition `json:"definition"`
	CasterID   string                   `json:"caster_id"`
	Option     string                   `json:"option,omitempty"`
	Link       string                   `json:"link,omitempty"`
	Targets    []string                 `json:"targets"`
	// Caught is, for each of Targets in order, whether that recipient was
	// caught in the cast's area rather than named ([castTargetMachine.caught]).
	// Always as long as Targets: a frame without it is refused, never read
	// as every recipient named.
	Caught            []bool            `json:"caught"`
	DerivedTargets    bool              `json:"derived_targets,omitempty"`
	StaleTargetPolicy StaleTargetPolicy `json:"stale_target_policy,omitempty"`
	Phase             castPhase         `json:"phase"`
	Hearer            string            `json:"hearer,omitempty"`
	Index             int               `json:"index"`
	Outcome           CastOutcome       `json:"outcome"`
	Cost              *Cost             `json:"cost,omitempty"`
	Courier           *frozenCourier    `json:"courier,omitempty"`
	Inner             json.RawMessage   `json:"inner,omitempty"`
	// Save is a target's save where it stands, for [castPhaseSave].
	Save *openTest `json:"save,omitempty"`
	// Pools are the damage pools read before the save, and NoEffect a
	// heal's exclusion, for [castPhaseSave].
	Pools    []damage.Damage `json:"pools,omitempty"`
	NoEffect string          `json:"no_effect,omitempty"`
	// Hurt is the target's outcome so far (its save and the damage
	// landed), and Deliver whether the cast still lands the rest on it,
	// for [castPhaseHurt]; NoEffect is read too.
	Hurt    *CastTargetOutcome `json:"hurt,omitempty"`
	Deliver bool               `json:"deliver,omitempty"`
	// Landing and HP are the blow pending and the target's hit points
	// before it, and Described the damage line's description, for
	// [castPhaseDropped]; Hurt (the target's outcome so far, its save),
	// Deliver and NoEffect are read too.
	Landing   *pendingBlow `json:"landing,omitempty"`
	HP        int          `json:"hp,omitempty"`
	Described string       `json:"described,omitempty"`
}

// statusFrozen is m as a frozen cast at phase, hearer and index, with the
// outcome so far.
func (m *castMachine) statusFrozen(phase castPhase, hearer string, index int) frozenCastStatus {
	targets := make([]string, len(m.targets))
	caught := make([]bool, len(m.targets))
	for i, t := range m.targets {
		targets[i], caught[i] = t.targetID, t.caught
	}
	profile := m.profile.Clone()
	waiting := m.outcome
	return frozenCastStatus{
		Definition: combatActions.Definition{Ref: m.spell, Name: m.spellName, Cast: &profile},
		CasterID:   m.casterID, Option: m.option, Link: m.statusLink, Targets: targets, Caught: caught,
		DerivedTargets: m.derivedTargets, StaleTargetPolicy: m.staleTargetPolicy,
		Phase: phase, Hearer: hearer, Index: index, Outcome: waiting,
	}
}

// statusPose freezes the cast when err is the courier stopping for an
// offer at phase (hearer's hearing, or target index's), and returns every
// other error as it is.
//
// Errors: err; a state that cannot be written ([ErrBadFrozen]).
func (m *castMachine) statusPose(err error, phase castPhase, hearer string, index int) (Step, error) {
	var stop *courierPaused
	if !errors.As(err, &stop) {
		return nil, err
	}
	var save *castSavePaused
	saving := errors.As(err, &save)
	if saving {
		phase = castPhaseSave
	}
	var hurt *castHurtPaused
	hurting := errors.As(err, &hurt)
	if hurting {
		phase = castPhaseHurt
	}
	var dropped *castDroppedPaused
	dropping := errors.As(err, &dropped)
	if dropping {
		phase = castPhaseDropped
	}
	f, err := m.cast.courier.freeze(stop)
	if err != nil {
		return nil, err
	}
	state := m.statusFrozen(phase, hearer, index)
	state.Cost, state.Courier = stop.cost, f
	ask := stop.ask
	if saving {
		state.Save, state.Pools, state.NoEffect = save.open, save.pools, save.noEffect
		ask = askAt(ask, save.open.Test)
	}
	if hurting {
		result := hurt.result
		state.Hurt, state.Deliver, state.NoEffect = &result, hurt.deliver, hurt.noEffect
	}
	if dropping {
		result := dropped.result
		state.Hurt, state.Deliver, state.NoEffect = &result, dropped.deliver, dropped.noEffect
		state.Landing, state.HP, state.Described = dropped.landing, dropped.hp, dropped.described
	}
	frozen, err := writeFrozen(machineCastStatus, stop.kind, state)
	if err != nil {
		return nil, err
	}
	return Pause{Kind: stop.kind, Ask: ask, Cost: stop.cost, Frozen: frozen}, nil
}

// statusPoseStrike turns target index's strike's own pause into the cast's,
// holding the strike's frozen header whole.
//
// Errors: a state that cannot be written ([ErrBadFrozen]).
//
// A strike that paused after its blow landed settled its hit
// ([Pause.settled]): the cast's pause tells it, beside the targets reached
// before, as the cast's outcome so far, and the resume tells only what came
// after. The frozen outcome holds only the targets reached before the
// strike, and a spell attack has one target (the rulebook's cast profile
// refuses more), so there are none: nothing the pause told is frozen to be
// told again. A cast whose attack reaches several would freeze targets the
// pause told, and the told-once law fails it.
func (m *castMachine) statusPoseStrike(index int, inner Pause) (Step, error) {
	state := m.statusFrozen(castPhaseStrike, "", index)
	state.Inner = json.RawMessage(inner.Frozen)
	var settled Outcome
	if struck, ok := inner.settled.(StrikeOutcome); ok {
		so := m.outcome
		so.Targets = append(slices.Clone(m.outcome.Targets), CastTargetOutcome{TargetID: m.targets[index].targetID, Attack: &struck})
		settled = so
	}
	frozen, err := writeFrozen(machineCastStatus, inner.Kind, state)
	if err != nil {
		return nil, err
	}
	return Pause{Kind: inner.Kind, Ask: inner.Ask, Cost: inner.Cost, Frozen: frozen, settled: settled}, nil
}

// castStatusResumed is a cast on the statuses path taken up again at its
// pause: the cast rebuilt, the frozen half, the answer, and, for a strike's
// pause, the strike resumed through the one table.
type castStatusResumed struct {
	cast   *castMachine
	frozen frozenCastStatus
	answer Answer
	strike Machine
}

// resumeCastStatus rebuilds a cast frozen at a status's offer. The frozen
// price must be the pause's; a strike's pause resumes through the one table.
//
// Errors: a state that cannot be read, a target index out of range, a phase
// it does not know, or a frozen price that is not the pause's
// ([ErrBadFrozen]); the strike's resumer's.
// frozenCastLink checks the frozen cast's link as every other frozen field
// is checked: a cast that gives statuses needs one ([castMachine.statusCarried]),
// and every status the cast has already landed names it. An emptied or
// changed link would give the rest of the cast under a link nothing keeps.
// A giving that deepened a copy already held ([ImposedEffect.Deepened]) is
// told at that copy, under the first giving's link, which the cast's link
// never names; it is not checked against it.
//
// Errors: [ErrBadFrozen], naming what disagrees.
func frozenCastLink(m *castMachine, f frozenCastStatus) error {
	if err := m.statusCarried(); err != nil {
		return fmt.Errorf("%w: %w", ErrBadFrozen, err)
	}
	for _, t := range f.Outcome.Targets {
		for _, a := range t.Applied {
			if a.Kind == ImposedStatusGiven && a.Deepened == nil && a.Address.Link != f.Link {
				return fmt.Errorf("%w: the cast landed %s under link %q and was frozen under %q",
					ErrBadFrozen, a.Address.Status, a.Address.Link, f.Link)
			}
		}
	}
	return nil
}

// castTargetsOf is a frozen cast's recipients, each with whether it was
// caught ([castTargetMachine.caught]), in order. The caller has checked that
// Caught is as long as Targets.
func castTargetsOf(f frozenCastStatus) []castTargetMachine {
	targets := make([]castTargetMachine, len(f.Targets))
	for i, id := range f.Targets {
		targets[i] = castTargetMachine{targetID: id, caught: f.Caught[i]}
	}
	return targets
}

func resumeCastStatus(h frozenHeader, in *ResumeInput) (Machine, error) {
	var f frozenCastStatus
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if f.Definition.Cast == nil || f.CasterID == "" || f.Index < 0 || f.Index >= max(len(f.Targets), 1) {
		return nil, fmt.Errorf("%w: invalid cast continuation", ErrBadFrozen)
	}
	if len(f.Caught) != len(f.Targets) {
		return nil, fmt.Errorf("%w: a frozen cast marks %d of its %d recipients named or caught", ErrBadFrozen, len(f.Caught), len(f.Targets))
	}
	// No profile [combatActions.CastProfile.Validate] admits both names its
	// targets and catches one, so a caught mark on a named cast is a frame
	// this build could not have written. Lift this with the first mixed
	// profile.
	if !f.DerivedTargets && slices.Contains(f.Caught, true) {
		return nil, fmt.Errorf("%w: a frozen cast names its targets and marks one caught", ErrBadFrozen)
	}
	targets := castTargetsOf(f)
	m := &castMachine{
		spell: f.Definition.Ref, spellName: f.Definition.Name, casterID: f.CasterID, option: f.Option,
		profile: f.Definition.Cast.Clone(), statusLink: f.Link, targets: targets,
		derivedTargets: f.DerivedTargets, staleTargetPolicy: f.StaleTargetPolicy, roller: in.Roller,
		chooser: in.Chooser,
	}
	if err := frozenCastLink(m, f); err != nil {
		return nil, err
	}
	resumed := &castStatusResumed{cast: m, frozen: f, answer: in.Answer}
	switch f.Phase {
	case castPhaseStrike:
		if f.Index >= len(f.Targets) {
			return nil, fmt.Errorf("%w: a cast paused at target %d of %d", ErrBadFrozen, f.Index, len(f.Targets))
		}
		strike, err := resumeInner(f.Inner, in, machineStrikeStatus)
		if err != nil {
			return nil, err
		}
		resumed.strike = strike
	case castPhaseSeen, castPhaseTargeted, castPhaseSave, castPhaseHurt, castPhaseDropped:
		if err := samePrice(f.Cost, in.Pause.Cost); err != nil {
			return nil, err
		}
		if f.Courier == nil {
			return nil, fmt.Errorf("%w: a cast frozen at %s with no courier", ErrBadFrozen, f.Phase)
		}
		if f.Phase == castPhaseSave && (f.Save == nil || f.Save.Test == nil || f.Definition.Cast.Save == nil) {
			return nil, fmt.Errorf("%w: a cast frozen at a save with no save", ErrBadFrozen)
		}
		if f.Phase != castPhaseSeen && f.Index >= len(f.Targets) {
			return nil, fmt.Errorf("%w: a cast paused at target %d of %d", ErrBadFrozen, f.Index, len(f.Targets))
		}
		if (f.Phase == castPhaseHurt || f.Phase == castPhaseDropped) && (f.Hurt == nil || f.Hurt.TargetID != f.Targets[f.Index]) {
			return nil, fmt.Errorf("%w: a cast frozen at a target's %s with no target's outcome", ErrBadFrozen, f.Phase)
		}
		if (f.Phase == castPhaseDropped) != (f.Landing != nil) {
			return nil, fmt.Errorf("%w: a cast frozen at %q with a pending blow, or at a target's dropped_to_zero without one",
				ErrBadFrozen, f.Phase)
		}
	default:
		return nil, fmt.Errorf("%w: a cast paused at %q", ErrBadFrozen, f.Phase)
	}
	return resumed, nil
}

// Start checks the targets the cast has still to reach and goes on from
// the pause: the strike resumed, or the courier carried on with the answer
// (a yes that lands paying the turn's price at the door first,
// [payIfLands]).
//
// Errors: a call on the legacy path ([ErrBadFrozen]: the pause was the
// statuses path's); the targets' checks; the strike's preflight.
func (r *castStatusResumed) Start(ctx context.Context, cast *Participants) (Step, error) {
	m, f := r.cast, r.frozen
	m.cast = cast
	cast.courier.chooser = m.chooser
	cast.courier.useRoller(m.roller)
	m.outcome = f.Outcome
	from := f.Index
	switch f.Phase {
	case castPhaseSeen:
		from = 0
	case castPhaseStrike:
		from = f.Index + 1
	}
	targets, err := m.statusPreflight(ctx, cast, from)
	if err != nil {
		return nil, err
	}
	if f.Phase == castPhaseStrike {
		return m.statusStrike(r.strike, targets, f.Index), nil
	}
	return Gather{name: "cast " + m.spell.String() + ", resumed", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		if err := payIfLands(ctx, f.Cost, f.Courier, r.answer, cast); err != nil {
			return nil, err
		}
		c := cast.courier
		if f.Phase == castPhaseDropped {
			targetID := m.targets[f.Index].targetID
			joined, err := c.resume(ctx, f.Courier, r.answer)
			if err != nil {
				if errors.As(err, new(*courierPaused)) {
					err = &castDroppedPaused{stop: err, landing: f.Landing, hp: f.HP, described: f.Described,
						result: *f.Hurt, deliver: f.Deliver, noEffect: f.NoEffect}
				}
				return m.statusPose(err, f.Phase, f.Hearer, f.Index)
			}
			in := m.statusTargetStep(targetID, f.Landing.Components)
			received, err := c.resumeBlow(ctx, &in, f.Landing, f.HP, joined)
			if err != nil {
				return nil, err
			}
			dealt := m.statusImposed(targetID, f.Described, received)
			if err := m.statusLanded(ctx, *f.Hurt, dealt, received.Hurt, f.Deliver, f.NoEffect); err != nil {
				return m.statusPose(err, castPhaseTargeted, "", f.Index)
			}
			return m.statusTarget(targets, f.Index+1), nil
		}
		if f.Phase == castPhaseHurt {
			if _, err := c.resume(ctx, f.Courier, r.answer); err != nil {
				if errors.As(err, new(*courierPaused)) {
					err = &castHurtPaused{stop: err, result: *f.Hurt, deliver: f.Deliver, noEffect: f.NoEffect}
				}
				return m.statusPose(err, f.Phase, f.Hearer, f.Index)
			}
			if err := m.statusDelivered(ctx, *f.Hurt, f.Deliver, f.NoEffect); err != nil {
				return m.statusPose(err, castPhaseTargeted, "", f.Index)
			}
			return m.statusTarget(targets, f.Index+1), nil
		}
		if f.Phase == castPhaseSave {
			targetID := m.targets[f.Index].targetID
			door, err := m.statusSaveDoor(ctx, targetID)
			if err != nil {
				return nil, err
			}
			if err := c.resumeTest(ctx, door, f.Save, f.Courier, r.answer); err != nil {
				var stop *courierPaused
				if errors.As(err, &stop) {
					err = &castSavePaused{stop: err, open: f.Save, pools: f.Pools, noEffect: f.NoEffect}
				}
				return m.statusPose(err, f.Phase, f.Hearer, f.Index)
			}
			if err := m.statusSaved(ctx, targetID, f.NoEffect, f.Pools, f.Save.Test); err != nil {
				return m.statusPose(err, castPhaseTargeted, "", f.Index)
			}
			return m.statusTarget(targets, f.Index+1), nil
		}
		savesBefore, told := len(c.saves), len(cast.saved)
		joined, err := c.resume(ctx, f.Courier, r.answer)
		if err != nil {
			return m.statusPose(err, f.Phase, f.Hearer, f.Index)
		}
		if f.Phase == castPhaseTargeted {
			cast.gateSaves(told)
		}
		if f.Phase == castPhaseSeen {
			return m.statusHearCast(ctx, targets, f.Hearer)
		}
		if err := m.statusReach(ctx, m.targets[f.Index].targetID, targets[f.Index].noEffect, joined, savesBefore); err != nil {
			return m.statusPose(err, f.Phase, f.Hearer, f.Index)
		}
		return m.statusTarget(targets, f.Index+1), nil
	}}, nil
}
