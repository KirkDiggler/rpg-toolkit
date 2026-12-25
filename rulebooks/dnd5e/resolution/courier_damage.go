// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// courier_damage.go carries the damage a held status deals itself
// ([status.DealDamage]: Wrath of the Storm's 2d8 on the attacker who failed
// its save) so that the hearings inside it pause as a door's do. The blow
// in progress is held on the frame of the hearing carrying the step, as a
// save is ([statusSave]): a pause in the target's dropped_to_zero hearing
// (Undead Fortitude's save, where a held Resistance offers) freezes the
// blow before it lands, and a pause in its hurt hearing (concentration's
// save) freezes it landed; the resume carries it on to the next target.

// blowPhase is the hearing a status's blow stands in while it is held.
type blowPhase string

const (
	// blowDropped is the target's dropped_to_zero hearing, the blow
	// pending.
	blowDropped blowPhase = "dropped_to_zero"
	// blowHurt is the target's hurt hearing, the blow landed.
	blowHurt blowPhase = "hurt"
)

// statusBlow is one DealDamage step being carried: the step, as the status
// that dealt it made it; the targets it has still to deal to; and the
// target it is dealing to now, with the hearing its blow stands in. To is
// "" between targets.
type statusBlow struct {
	Step    sourced
	Targets []string
	To      string
	Phase   blowPhase
	// Landing and HP are the blow pending in [blowDropped] and the
	// target's hit points before it ([blowPaused]).
	Landing *pendingBlow
	HP      int
	// Received is what landed, in [blowHurt].
	Received *receivedDamage
	// savesFrom and goneFrom are where this call's saves and endings
	// stood when the blow began, for [courier.tellDamage]. A thawed blow
	// began in an earlier call: both are 0. Never frozen.
	savesFrom, goneFrom int
}

// frozenReceived is a [receivedDamage] as data, its hurt left out.
type frozenReceived struct {
	Trace       []dnd5eEvents.DamageComponent `json:"trace,omitempty"`
	Calculation *dnd5eEvents.RollCalculation  `json:"calculation,omitempty"`
	Instances   []damage.Instance             `json:"instances,omitempty"`
	Requested   int                           `json:"requested"`
	Applied     *combat.ApplyDamageResult     `json:"applied,omitempty"`
}

// frozenStatusBlow is a [statusBlow] as data.
type frozenStatusBlow struct {
	Step     sourcedData     `json:"step"`
	Targets  []string        `json:"targets,omitempty"`
	To       string          `json:"to,omitempty"`
	Phase    blowPhase       `json:"phase,omitempty"`
	Landing  *pendingBlow    `json:"landing,omitempty"`
	HP       int             `json:"hp,omitempty"`
	Received *frozenReceived `json:"received,omitempty"`
}

// freezeBlow writes sb down.
//
// Errors: a step the status package cannot write ([ErrBadFrozen]).
func freezeBlow(sb *statusBlow) (*frozenStatusBlow, error) {
	step, err := encodeSourced([]sourced{sb.Step})
	if err != nil {
		return nil, err
	}
	f := &frozenStatusBlow{Step: step[0], Targets: sb.Targets, To: sb.To, Phase: sb.Phase, Landing: sb.Landing, HP: sb.HP}
	if r := sb.Received; r != nil {
		f.Received = &frozenReceived{Trace: r.Trace, Calculation: r.Calculation, Instances: r.Instances,
			Requested: r.Requested, Applied: r.Applied}
	}
	return f, nil
}

// thawBlow is what [freezeBlow] wrote, read back.
//
// Errors: a step this build cannot read, one that deals no damage, or a
// blow whose phase does not match what it holds ([ErrBadFrozen]).
func thawBlow(f *frozenStatusBlow) (*statusBlow, error) {
	steps, err := decodeSourced([]sourcedData{f.Step})
	if err != nil {
		return nil, err
	}
	if _, ok := steps[0].Do.(status.DealDamage); !ok {
		return nil, fmt.Errorf("%w: a frozen blow whose step is %s", ErrBadFrozen, status.SayDo(steps[0].Do))
	}
	switch {
	case f.Phase == blowDropped && f.To != "" && f.Landing != nil && f.Received == nil:
	case f.Phase == blowHurt && f.To != "" && f.Landing == nil && f.Received != nil && f.Received.Applied != nil:
	default:
		return nil, fmt.Errorf("%w: a frozen blow at %q to %q that holds what its hearing does not", ErrBadFrozen, f.Phase, f.To)
	}
	sb := &statusBlow{Step: steps[0], Targets: f.Targets, To: f.To, Phase: f.Phase, Landing: f.Landing, HP: f.HP}
	if r := f.Received; r != nil {
		sb.Received = &receivedDamage{Trace: r.Trace, Calculation: r.Calculation, Instances: r.Instances,
			Requested: r.Requested, Applied: r.Applied}
	}
	return sb, nil
}

// dealDamageStep carries a [status.DealDamage] step: the blow is held on
// the frame of the hearing carrying it ([statusBlow]) and dealt to each
// target the step names in turn ([courier.carryBlow]). Nothing is
// returned: a blow brings no answer back.
//
// Errors: [ErrStepNotHere] while no door has set the courier to carry
// damage; a To that names no one; a step outside a hearing ([ErrBadStep]);
// [courier.carryBlow]'s, a pause included.
func (c *courier) dealDamageStep(ctx context.Context, s sourced, step status.DealDamage, at courierEvent) ([]sourced, error) {
	if !c.carriesDamage {
		return nil, fmt.Errorf("%w: %s's %s asks for deal_damage on %q, and this door cannot carry it",
			ErrStepNotHere, s.Holder, s.Status, at.Event.Subject)
	}
	whom, err := c.resolveTo(s, step.To, at.Parts)
	if err != nil {
		return nil, err
	}
	frame := c.top()
	if frame == nil {
		return nil, fmt.Errorf("%w: %s's %s deals damage outside a hearing", ErrBadStep, s.Holder, s.Status)
	}
	frame.Damage = &statusBlow{Step: s, Targets: whom}
	return nil, c.carryBlow(ctx, frame)
}

// carryBlow carries frame's blow on: each target left is dealt to in turn
// ([courier.dealStatusDamage]); a pause leaves the blow on the frame
// where it stands. When no target is left the frame holds no blow.
//
// Errors: [ErrStepLimit]; [courier.dealStatusDamage]'s, a pause included.
func (c *courier) carryBlow(ctx context.Context, frame *courierFrame) error {
	sb := frame.Damage
	for len(sb.Targets) > 0 {
		to := sb.Targets[0]
		sb.Targets = sb.Targets[1:]
		if err := c.spend(sb.Step, frame.Event); err != nil {
			return err
		}
		if err := c.dealStatusDamage(ctx, sb, to); err != nil {
			return err
		}
	}
	frame.Damage = nil
	return nil
}

// resumeBlow takes frame's blow up again at a resume, with joined, what
// the hearing above it gathered: a blow frozen at dropped_to_zero joins
// it and lands ([courier.resumeBlow]), then its target hears hurt; one
// frozen at hurt is told (hurt brings nothing back). Then the blow is
// carried on to the targets left ([courier.carryBlow]).
//
// Errors: the landing's; the hurt hearing's, a new pause included;
// [courier.tellDamage]'s; [courier.carryBlow]'s.
func (c *courier) resumeStatusBlow(ctx context.Context, frame *courierFrame, joined []sourced) error {
	sb := frame.Damage
	if sb.Phase == blowDropped {
		in, err := c.statusBlowInput(sb, sb.To, sb.Landing.Components)
		if err != nil {
			return err
		}
		received, err := c.resumeBlow(ctx, in, sb.Landing, sb.HP, joined)
		if err != nil {
			return err
		}
		sb.Landing = nil
		if err := c.statusBlowLanded(ctx, sb, received); err != nil {
			return err
		}
	} else if err := c.statusBlowTold(sb); err != nil {
		return err
	}
	return c.carryBlow(ctx, frame)
}

// statusBlowInput is the target step sb's status deals to to, of
// components.
//
// Errors: a step that names no type ([ErrBadStep]).
func (c *courier) statusBlowInput(sb *statusBlow, to string, components []dnd5eEvents.DamageComponent) (*targetStepInput, error) {
	step, _ := sb.Step.Do.(status.DealDamage)
	from := sb.Step.source()
	if step.Type == "" {
		return nil, fmt.Errorf("%w: %s's %s deals damage of no type", ErrBadStep, from.Holder, from.Status)
	}
	dealer := c.dealerOf(from)
	cause := dnd5eEvents.SaveCause{EffectRef: status.RefOf(from.Status), InstigatorID: dealer}
	return &targetStepInput{
		Dealt: dnd5eEvents.NewDamageChainEvent(dnd5eEvents.DamageChainInput{
			AttackerID: dealer, TargetID: to, Components: components,
			Frame: contestDamageFrame(c.cast, dealer, to),
		}),
		Cast: c.cast, Cause: cause, Roller: c.roller, Courier: c, DroppedPauses: true, LeaveHurt: true,
	}, nil
}

// dealStatusDamage deals sb's step to to: Amount plus Dice, rolled, of
// Type, halved (rounded down) when Half, through the target step on the
// statuses path, with the status as its cause. Its dropped_to_zero and
// hurt hearings can pause, the blow held on the frame where it stands.
//
// Errors: a step that names no type, or dice that are not NdM
// ([ErrBadStep]); the target step's; a pause.
func (c *courier) dealStatusDamage(ctx context.Context, sb *statusBlow, to string) error {
	step, _ := sb.Step.Do.(status.DealDamage)
	from := sb.Step.source()
	src := c.rollSource(from)
	src.SourceID = c.dealerOf(from)
	component := dnd5eEvents.DamageComponent{
		Source: sourceCategory(src), Roll: dnd5eEvents.RollComponent{Source: src}, DamageType: damage.Type(step.Type),
	}
	if step.Dice != "" {
		trace, err := c.rollDice(ctx, step.Dice, false)
		if err != nil {
			return fmt.Errorf("%s's %s: %w", from.Holder, from.Status, err)
		}
		component.Roll.Dice = trace
	}
	if step.Amount != 0 || step.Dice == "" {
		amount := step.Amount
		component.Roll.Modifier = &amount
	}
	in, err := c.statusBlowInput(sb, to, []dnd5eEvents.DamageComponent{component})
	if err != nil {
		return err
	}
	if step.Half {
		in.Halving = &damageHalving{Cause: in.Cause, SourceName: c.titleOf(from)}
	}
	sb.To, sb.savesFrom, sb.goneFrom = to, len(c.saves), len(c.gone)
	received, err := c.takeBlow(ctx, in)
	var stop *blowPaused
	if errors.As(err, &stop) {
		sb.Phase, sb.Landing, sb.HP = blowDropped, stop.landing, stop.hp
		return stop.stop
	}
	if err != nil {
		return err
	}
	return c.statusBlowLanded(ctx, sb, received)
}

// statusBlowLanded has sb's target hear hurt from received, when it took
// any, in a hearing that can pause (concentration's save), then tells the
// blow.
//
// Errors: the hearing's, a pause included (sb is left at [blowHurt]);
// [courier.statusBlowTold]'s.
func (c *courier) statusBlowLanded(ctx context.Context, sb *statusBlow, received receivedDamage) error {
	hurt := received.Hurt
	received.Hurt = nil
	sb.Phase, sb.Received = blowHurt, &received
	if hurt != nil {
		if _, err := c.hear(ctx, *hurt); err != nil {
			return err
		}
	}
	return c.statusBlowTold(sb)
}

// statusBlowTold records and tells sb's landed blow ([courier.tellDamage])
// and leaves sb between targets.
//
// Errors: [courier.tellDamage]'s.
func (c *courier) statusBlowTold(sb *statusBlow) error {
	step, _ := sb.Step.Do.(status.DealDamage)
	from := sb.Step.source()
	received := *sb.Received
	c.dealt = append(c.dealt, StatusDamage{
		Status: status.RefOf(from.Status).String(), Name: c.titleOf(from), By: c.dealerOf(from), TargetID: sb.To,
		Damage: received.Applied.TotalDamage, DamageInstances: received.Instances, DamageComponents: received.Trace,
	})
	if err := c.tellDamage(from, sb.To, string(step.Type), received, sb.savesFrom, sb.goneFrom); err != nil {
		return err
	}
	sb.To, sb.Phase, sb.Received = "", "", nil
	return nil
}

// dealerOf is who deals what src's status deals: whoever made the place,
// when the status is a place's or a place gave it ([courier.madeBy]);
// otherwise its holder.
func (c *courier) dealerOf(src heldSource) string {
	if maker, ok := c.madeBy(src); ok {
		return maker
	}
	return src.Holder
}
