// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// damage_status.go is damage on the statuses path (courier plan R7, section
// C). The dealer hears damage once per blow and its bonuses and rerolls
// join the blow ([courier.dealtBlow]); the target is asked damaged per
// component, and its resistance, immunity and vulnerability reach combat's
// settlement as multipliers; a blow that drops the target to 0 is heard as
// dropped_to_zero with the blow pending, and a LeaveAt or a Stop from it
// lessens the blow; after it lands the target hears hurt, once, when it took
// any ([courier.takeBlow]). Neither damage chain is published on this path.

// Labels the lines a status's answer adds to the trace carry.
const (
	leftStandingLabel = "left standing"
	stoppedLabel      = "stopped"
)

// statusRollBlow rolls the strike's damage and has its dealer hear it: the
// blow's components are rolled ([strikeMachine.rollBlow]) and kept pending,
// and the attacker hears damage once. An attack with no damage goes on to its
// riders.
//
// Errors: the roll's; the hearing's (a pause freezes the strike).
func (m *strikeMachine) statusRollBlow(ctx context.Context, bus events.EventBus) (Step, error) {
	if len(m.attack.Damage) == 0 {
		return m.givenOnHit()
	}
	frame, err := m.statusFrame(ctx)
	if err != nil {
		return nil, err
	}
	dealt, primary, err := m.rollBlow(ctx, m.in.Roller, frame)
	if err != nil {
		return nil, err
	}
	st := m.status
	st.blow = &pendingBlow{Components: dealt.Components, Critical: m.outcome.Critical}
	st.primary = primary
	st.phase = strikeDamage
	answers, err := m.statusHearDamage(ctx)
	if err != nil {
		return m.statusPaused(err)
	}
	return m.statusDealBlow(ctx, bus, answers)
}

// statusDealt is the strike's blow as a dealt event over components, under
// the strike's execution frame.
func (m *strikeMachine) statusDealt(ctx context.Context, components []dnd5eEvents.DamageComponent) (*dnd5eEvents.DamageChainEvent, error) {
	frame, err := m.statusFrame(ctx)
	if err != nil {
		return nil, err
	}
	in := dnd5eEvents.DamageChainInput{
		AttackerID: m.in.AttackerID, TargetID: m.in.TargetID,
		Components: components, IsCritical: m.outcome.Critical, Frame: frame,
	}
	for i := range m.attack.Damage {
		if m.attack.Damage[i].HasProperty(primaryDamageProperty) {
			in.WeaponDamageDice, in.WeaponDamageType = m.attack.Damage[i].Dice, m.attack.Damage[i].Type
			break
		}
	}
	return dnd5eEvents.NewDamageChainEvent(in), nil
}

// statusHearDamage raises damage at the attacker, once for the blow.
//
// Errors: the event's; the hearing's, a pause included.
func (m *strikeMachine) statusHearDamage(ctx context.Context) ([]sourced, error) {
	dealt, err := m.statusDealt(ctx, m.status.blow.Components)
	if err != nil {
		return nil, err
	}
	e, err := statusDamageEvent(&statusDamageInput{Dealt: dealt, Attack: m.attack, Mode: m.statusMode(), Cast: m.cast})
	if err != nil {
		return nil, err
	}
	h, err := m.cast.courier.hear(ctx, courierEvent{Holder: m.in.AttackerID, Event: e, Parts: m.statusParts()})
	if err != nil {
		return nil, err
	}
	return h.Answers, nil
}

// statusMode is the mode the strike's d20 was kept by.
func (m *strikeMachine) statusMode() generic.Value {
	return m.status.pending.Die.Mode
}

// statusDealBlow joins what the dealer's damage brought back to the blow,
// works it into components ([courier.dealtBlow]) and hands them to the
// target step on the statuses path.
//
// Errors: [ErrAnswerOutOfPlace]; the dice's; the target step's.
func (m *strikeMachine) statusDealBlow(ctx context.Context, bus events.EventBus, answers []sourced) (Step, error) {
	st := m.status
	c := m.cast.courier
	if err := st.blow.join(answers, phaseDamage); err != nil {
		return nil, err
	}
	components, err := c.dealtBlow(ctx, st.blow, st.primary)
	if err != nil {
		return nil, err
	}
	in, err := m.statusTargetStep(ctx, components)
	if err != nil {
		return nil, err
	}
	next, err := receiveDamage(ctx, bus, in)
	var stop *blowPaused
	if errors.As(err, &stop) {
		st.phase, st.landing, st.hp = strikeDropped, stop.landing, stop.hp
		return m.statusPaused(stop.stop)
	}
	return next, err
}

// statusTargetStep is the target step the strike's blow of components is
// taken through on the statuses path; its dropped_to_zero and its hurt
// can pause.
//
// Errors: the dealt event's.
func (m *strikeMachine) statusTargetStep(ctx context.Context, components []dnd5eEvents.DamageComponent) (targetStepInput, error) {
	dealt, err := m.statusDealt(ctx, components)
	if err != nil {
		return targetStepInput{}, err
	}
	return targetStepInput{
		Dealt:         dealt,
		Cast:          m.cast,
		IsCritical:    m.outcome.Critical,
		Apply:         m.applyDamage,
		Cause:         m.damageCause(),
		Received:      m.receivedBlow,
		Courier:       m.cast.courier,
		Attack:        m.attack,
		Mode:          m.statusMode(),
		Then:          func(context.Context) (Step, error) { return m.givenOnHit() },
		HearHurt:      m.statusHearHurt,
		DroppedPauses: true,
	}, nil
}

// strikeDropped is the target hearing dropped_to_zero with the blow
// pending: a save asked there (Undead Fortitude's) pauses the strike
// before the blow lands, the blow frozen where it stands ([blowPaused]).
const strikeDropped strikePhase = "dropped_to_zero"

// statusResumeDropped takes a strike frozen at its target's
// dropped_to_zero up again: the hearing is carried on with the answer,
// what it gathered joins the blow, and the blow lands; then the target
// hears hurt, or what the hit gives follows.
//
// Errors: the courier's, a new pause included; the landing's.
func (m *strikeMachine) statusResumeDropped(ctx context.Context, frozen *frozenCourier) (Step, error) {
	st := m.status
	c := m.cast.courier
	joined, err := c.resume(ctx, frozen, st.answer)
	if err != nil {
		return m.statusPaused(err)
	}
	in, err := m.statusTargetStep(ctx, st.landing.Components)
	if err != nil {
		return nil, err
	}
	received, err := c.resumeBlow(ctx, &in, st.landing, st.hp, joined)
	if err != nil {
		return nil, err
	}
	st.landing, st.hp = nil, 0
	m.receivedBlow(received)
	if received.Hurt != nil {
		return m.statusHearHurt(ctx, *received.Hurt)
	}
	return m.givenOnHit()
}

// strikeHurt is the target hearing hurt after the blow landed: a
// concentration save asked there pauses the strike, its blow received and
// on the outcome.
const strikeHurt strikePhase = "hurt"

// statusHearHurt is the target hearing hurt at, in a hearing that can
// pause; then what the hit gives ([strikeMachine.givenOnHit]).
//
// Errors: the hearing's (a pause freezes the strike in [strikeHurt]).
func (m *strikeMachine) statusHearHurt(ctx context.Context, at courierEvent) (Step, error) {
	m.status.phase = strikeHurt
	if _, err := m.cast.courier.hear(ctx, at); err != nil {
		return m.statusPaused(err)
	}
	return m.givenOnHit()
}

// receiveStatusDamage is the target step on the statuses path
// ([courier.takeBlow]): what the target received is recorded, then Then
// runs. No damage taken report is made: what happens on damage is heard as
// hurt.
func receiveStatusDamage(ctx context.Context, in targetStepInput) (Step, error) {
	received, err := in.Courier.takeBlow(ctx, &in)
	if err != nil {
		return nil, err
	}
	if in.Received != nil {
		in.Received(received)
	}
	if received.Hurt != nil {
		return in.HearHurt(ctx, *received.Hurt)
	}
	if in.Then == nil {
		return nil, fmt.Errorf("%w: a target step with nothing after it", ErrBadStep)
	}
	return in.Then(ctx)
}

// dealtBlow is b's components with what joined the dealer's damage worked
// in (section C, steps 3 and 4):
//   - each Bonus is tallied ([status.Tally]): its flat amount is a line of the
//     primary component's type; its dice are rolled, doubled on a critical;
//     its kept dice (NoCrit) rolled once; each typed bonus is a component of
//     its own type, its dice doubled on a critical unless NoCrit. Every line
//     names the status that gave it.
//   - the highest Below of the Rerolls rerolls, once, every die at or below
//     it — only the weapon's own (the component at primary) when a reroll
//     says Weapon — each reroll recorded on the die's trace.
//
// Errors: dice a status names that are not NdM, or dice taken away from a
// blow ([ErrBadStep]); the roller's.
func (c *courier) dealtBlow(ctx context.Context, b *pendingBlow, primary int) ([]dnd5eEvents.DamageComponent, error) {
	out := dnd5eEvents.CloneDamageComponents(b.Components)
	var primaryType damage.Type
	switch {
	case primary >= 0 && primary < len(out):
		primaryType = out[primary].DamageType
	case len(out) > 0:
		primaryType = out[0].DamageType
	}
	for _, sb := range b.Bonuses {
		src := c.rollSource(sb.Source)
		tallied := status.Tally([]status.Bonus{sb.Bonus})
		if len(tallied.Minus) > 0 {
			return nil, fmt.Errorf("%w: %s's %s takes dice away from a blow", ErrBadStep, sb.Source.Holder, sb.Source.Status)
		}
		if tallied.Amount != 0 {
			out = append(out, amountLine(src, tallied.Amount, primaryType))
		}
		for _, notation := range tallied.Dice {
			line, err := c.diceLine(ctx, src, notation, primaryType, b.Critical)
			if err != nil {
				return nil, err
			}
			out = append(out, line)
		}
		for _, notation := range tallied.Kept {
			line, err := c.diceLine(ctx, src, notation, primaryType, false)
			if err != nil {
				return nil, err
			}
			out = append(out, line)
		}
		for _, typed := range tallied.Typed {
			kind := damage.Type(typed.Type)
			if typed.Amount != 0 {
				out = append(out, amountLine(src, typed.Amount, kind))
			}
			if typed.Dice != "" {
				line, err := c.diceLine(ctx, src, typed.Dice, kind, b.Critical && !typed.NoCrit)
				if err != nil {
					return nil, err
				}
				out = append(out, line)
			}
		}
	}
	return out, c.reroll(ctx, b, out, primary)
}

// reroll rerolls out's dice at or below the highest Below of b's Rerolls,
// once each: only out[primary]'s when the deciding reroll says Weapon, and
// every component's dice otherwise. A blow nothing rerolls is left alone.
//
// Errors: the roller's.
func (c *courier) reroll(ctx context.Context, b *pendingBlow, out []dnd5eEvents.DamageComponent, primary int) error {
	var by *sourcedReroll
	for i := range b.Rerolls {
		if by == nil || b.Rerolls[i].Reroll.Below > by.Reroll.Below {
			by = &b.Rerolls[i]
		}
	}
	if by == nil || by.Reroll.Below <= 0 {
		return nil
	}
	src := c.rollSource(by.Source)
	for i := range out {
		if by.Reroll.Weapon && i != primary {
			continue
		}
		trace := out[i].Roll.Dice
		if trace == nil {
			continue
		}
		for die, face := range trace.FinalRolls {
			if face > by.Reroll.Below {
				continue
			}
			again, err := c.roller.Roll(ctx, trace.DieSize)
			if err != nil {
				return fmt.Errorf("%s's %s rerolls: %w", by.Source.Holder, by.Source.Status, err)
			}
			trace.Rerolls = append(trace.Rerolls, dnd5eEvents.DiceReroll{DieIndex: die, Before: face, After: again, Source: src})
			trace.FinalRolls[die] = again
			trace.Subtotal += again - face
		}
	}
	return nil
}

// sourceCategory is the damage source category of a line a held status is
// the source of: a monster trait's is [dnd5eEvents.DamageSourceMonsterTrait]
// ([status.IsMonsterTrait]), as the old trait conditions said; every other
// status's is [dnd5eEvents.DamageSourceCondition].
func sourceCategory(src dnd5eEvents.RollSource) dnd5eEvents.DamageSourceType {
	if src.Ref != nil && status.IsMonsterTrait(src.Ref.ID) {
		return dnd5eEvents.DamageSourceMonsterTrait
	}
	return dnd5eEvents.DamageSourceCondition
}

// amountLine is a flat amount a status adds to a blow, of type kind.
func amountLine(src dnd5eEvents.RollSource, amount int, kind damage.Type) dnd5eEvents.DamageComponent {
	return dnd5eEvents.DamageComponent{
		Source: sourceCategory(src), Roll: dnd5eEvents.RollComponent{Source: src, Modifier: &amount}, DamageType: kind,
	}
}

// diceLine rolls notation for the status src as a component of type kind,
// twice the dice when critical.
//
// Errors: notation not NdM ([ErrBadStep]); the roller's.
func (c *courier) diceLine(
	ctx context.Context, src dnd5eEvents.RollSource, notation string, kind damage.Type, critical bool,
) (dnd5eEvents.DamageComponent, error) {
	trace, err := c.rollDice(ctx, notation, critical)
	if err != nil {
		return dnd5eEvents.DamageComponent{}, fmt.Errorf("%s: %w", src.Name, err)
	}
	return dnd5eEvents.DamageComponent{
		Source: sourceCategory(src), Roll: dnd5eEvents.RollComponent{Source: src, Dice: trace},
		DamageType: kind, IsCritical: critical,
	}, nil
}

// rollDice throws notation (NdM), twice as many dice when doubled, and
// returns the trace of the pool as thrown.
//
// Errors: notation not NdM ([ErrBadStep]); the roller's.
func (c *courier) rollDice(ctx context.Context, notation string, doubled bool) (*dnd5eEvents.DiceTrace, error) {
	matches := pureNdMNotation.FindStringSubmatch(notation)
	if matches == nil {
		return nil, fmt.Errorf("%w: dice %q are not NdM", ErrBadStep, notation)
	}
	count := 1
	if matches[1] != "" {
		n, err := strconv.Atoi(matches[1])
		if err != nil {
			return nil, fmt.Errorf("%w: dice %q: %w", ErrBadStep, notation, err)
		}
		count = n
	}
	size, err := strconv.Atoi(matches[2])
	if err != nil {
		return nil, fmt.Errorf("%w: dice %q: %w", ErrBadStep, notation, err)
	}
	if doubled {
		count *= 2
	}
	pool := dice.SimplePool(count, size, 0)
	result := pool.RollContext(ctx, c.roller)
	if result.Error() != nil {
		return nil, fmt.Errorf("roll %s: %w", notation, result.Error())
	}
	faces := flattenDice(result.Rolls())
	subtotal := 0
	for _, f := range faces {
		subtotal += f
	}
	return &dnd5eEvents.DiceTrace{
		Notation: pool.Notation(), DieSize: size,
		OriginalRolls: append([]int(nil), faces...), FinalRolls: append([]int(nil), faces...), Subtotal: subtotal,
	}, nil
}

// takeBlow is the target step on the statuses path (section C, steps 5–7):
//
//  1. A made save's halving, when one met a Half gate ([halveDamage]).
//  2. damaged asked of the target per component, with to_zero once the
//     components' answers settle the blow ([courier.settleBlow]); the
//     answers reach [combat.SettleDamage] as multipliers.
//  3. A blow that drops the target from above 0 to 0 is heard as
//     dropped_to_zero with the blow pending: a Stop from it keeps the blow
//     from landing, a LeaveAt (the lowest, from it or from damaged) leaves
//     the target at that many hit points; the trace explains either.
//  4. The trace must explain the number ([ErrBadAction] otherwise); the
//     sheet applies it.
//  5. The target hears hurt once, when it took any: here, or by its door
//     when the door hears it ([targetStepInput.HearHurt],
//     [targetStepInput.LeaveHurt]).
//
// dropped_to_zero is heard in a hearing that can pause when the door can
// freeze the blow there ([targetStepInput.DroppedPauses]): an offer on a
// save asked in it (Undead Fortitude's, where a held Resistance offers)
// that no chooser answers stops the blow before it lands ([blowPaused]),
// and the door takes it up again with [courier.resumeBlow]. Otherwise,
// and for hurt heard here, the hearing cannot pause: such an offer is
// passed over ([PassedOffer]).
//
// Errors: the halving's; the askings' and hearings'; a settlement combat
// refuses; a trace that does not explain the number; [blowPaused].
func (c *courier) takeBlow(ctx context.Context, in *targetStepInput) (receivedDamage, error) {
	targetID := in.Dealt.TargetID
	if _, err := combatantFor(in.Cast, targetID); err != nil {
		return receivedDamage{}, err
	}
	var err error
	dealt := dnd5eEvents.CloneDamageComponents(in.Dealt.Components)
	if in.Halving != nil {
		if dealt, err = halveDamage(dealt, in.Halving.Cause, in.Halving.SourceName); err != nil {
			return receivedDamage{}, err
		}
	}
	event := *in.Dealt
	event.Components = dealt
	facts := &statusDamageInput{Dealt: &event, Attack: in.Attack, Mode: in.Mode, Cast: in.Cast}
	parts := c.blowParts(in.Dealt.AttackerID, targetID)
	hp, _, _ := sheetHitPoints(in.Cast, targetID)

	blow := &pendingBlow{Components: dealt, Critical: in.IsCritical}
	settlement, err := c.settleBlow(blow, facts, hp, parts)
	if err != nil {
		return receivedDamage{}, err
	}
	_, total := settlement.FinalDamage()

	if hp > 0 && total > 0 && hp-total <= 0 {
		e, err := statusDroppedToZeroEvent(facts, total)
		if err != nil {
			return receivedDamage{}, err
		}
		at := courierEvent{Holder: targetID, Event: e, Parts: parts}
		var h hearing
		if in.DroppedPauses {
			h, err = c.hear(ctx, at)
			var stop *courierPaused
			if errors.As(err, &stop) {
				return receivedDamage{}, &blowPaused{stop: err, landing: blow, hp: hp}
			}
		} else {
			h, err = c.sealedHear(ctx, at)
		}
		if err != nil {
			return receivedDamage{}, err
		}
		if err := blow.join(h.Answers, phaseDroppedToZero); err != nil {
			return receivedDamage{}, err
		}
	}
	return c.landBlow(ctx, in, blow, hp)
}

// blowPaused is a blow stopped at an offer in its dropped_to_zero hearing
// ([targetStepInput.DroppedPauses]): the pause, the blow as it stands
// (its components dealt, halved, and answered on damaged) and the
// target's hit points before it. Nothing of it has landed. The door
// freezes landing and hp and gives them back to [courier.resumeBlow].
type blowPaused struct {
	stop    error
	landing *pendingBlow
	hp      int
}

// Error is the pause's.
func (p *blowPaused) Error() string { return p.stop.Error() }

// Unwrap is the pause.
func (p *blowPaused) Unwrap() error { return p.stop }

// resumeBlow takes up a blow frozen in its dropped_to_zero hearing
// ([blowPaused]) with joined, what the hearing gathered on its resume, and
// lands it as [courier.takeBlow] would have. in is the door's target step
// as it first called it; its components are landing's (dealt and halved
// already), so in's halving is not applied again.
//
// Errors: an answer out of place; [courier.landBlow]'s.
func (c *courier) resumeBlow(ctx context.Context, in *targetStepInput, landing *pendingBlow, hp int, joined []sourced) (receivedDamage, error) {
	if err := landing.join(joined, phaseDroppedToZero); err != nil {
		return receivedDamage{}, err
	}
	return c.landBlow(ctx, in, landing, hp)
}

// landBlow lands blow on in's target (steps 3 to 5 of [courier.takeBlow]
// after dropped_to_zero): its settlement from its components and takings,
// lessened by a Stop or a LeaveAt, explained, applied, and hurt heard or
// left to the door. hp is the target's hit points before it.
//
// Errors: a settlement combat refuses; a trace that does not explain the
// number; the hurt hearing's.
func (c *courier) landBlow(ctx context.Context, in *targetStepInput, blow *pendingBlow, hp int) (receivedDamage, error) {
	targetID := in.Dealt.TargetID
	target, err := combatantFor(in.Cast, targetID)
	if err != nil {
		return receivedDamage{}, err
	}
	dealt := blow.Components
	event := *in.Dealt
	event.Components = dealt
	facts := &statusDamageInput{Dealt: &event, Attack: in.Attack, Mode: in.Mode, Cast: in.Cast}
	parts := c.blowParts(in.Dealt.AttackerID, targetID)
	settlement, err := combat.SettleDamage(&combat.SettleDamageInput{Dealt: dealt, Multipliers: c.multipliers(blow)})
	if err != nil {
		return receivedDamage{}, targetAnswerError(fmt.Errorf("settle damage on %q: %w", targetID, err))
	}
	trace := receivedTrace(dealt, nil, settlement)
	final, total := settlement.FinalDamage()
	keep, by, label := total, heldSource{}, ""
	switch {
	case blow.Stopped != nil:
		keep, by, label = 0, *blow.Stopped, stoppedLabel
	case blow.LeaveAt != nil && hp-total < blow.LeaveAt.HP:
		keep, by, label = max(0, hp-blow.LeaveAt.HP), blow.LeaveAt.By, leftStandingLabel
	}
	if keep < total {
		var lines []dnd5eEvents.DamageComponent
		final, lines = lessen(final, total-keep, c.rollSource(by), label)
		trace = append(trace, lines...)
		total = keep
	}

	calculation, err := damageCalculation(trace)
	if err != nil {
		return receivedDamage{}, err
	}
	if total != calculation.Total {
		return receivedDamage{}, fmt.Errorf("%w: %q settled at %d, and the damage trace explains %d",
			ErrBadAction, targetID, total, calculation.Total)
	}
	received := receivedDamage{Trace: trace, Calculation: calculation, Requested: total}
	instances := make([]combat.DamageInstance, 0, len(final))
	for _, instance := range final {
		received.Instances = append(received.Instances, damage.Instance{Amount: instance.Amount, Type: instance.Type})
		instances = append(instances, combat.DamageInstance{Amount: instance.Amount, Type: string(instance.Type)})
	}
	apply := in.Apply
	if apply == nil {
		apply = applyToSheet
	}
	received.Applied = apply(ctx, target, &combat.ApplyDamageInput{Instances: instances, IsCritical: in.IsCritical})

	if taken := received.Applied.TotalDamage; taken > 0 {
		e, err := statusHurtEvent(facts, taken)
		if err != nil {
			return receivedDamage{}, err
		}
		hurt := courierEvent{Holder: targetID, Event: e, Parts: parts}
		if in.HearHurt != nil || in.LeaveHurt {
			received.Hurt = &hurt
			return received, nil
		}
		if _, err := c.sealedHear(ctx, hurt); err != nil {
			return receivedDamage{}, err
		}
	}
	return received, nil
}

// settleBlow asks the target damaged for each of b's components and
// settles the blow with what they answer. to_zero is first worked out from
// the blow as dealt; when the settled blow says otherwise, the components
// are asked again with the settled answer, and a blow whose answers turn
// on to_zero both ways is refused.
//
// Errors: [ErrStatusCannotAnswer] (an untyped component asked by a status
// that reads type, say); [ErrAnswerOutOfPlace]; a settlement combat
// refuses; answers that never settle to_zero ([ErrBadStep]).
func (c *courier) settleBlow(b *pendingBlow, in *statusDamageInput, hp int, parts map[string][]string) (*combat.SettleDamageOutput, error) {
	raw := 0
	for i := range b.Components {
		raw += b.Components[i].Total()
	}
	toZero := hp-raw <= 0
	for attempt := 0; ; attempt++ {
		b.Takings, b.LeaveAt = nil, nil
		asked, err := statusDamagedEvents(in)
		if err != nil {
			return nil, err
		}
		for i, e := range asked {
			e.Facts[status.FacetToZero] = pick(toZero, status.Yes, status.No)
			said, err := c.ask(courierEvent{Holder: in.Dealt.TargetID, Event: e, Parts: parts})
			if err != nil {
				return nil, err
			}
			if err := b.joinTaken(i, said); err != nil {
				return nil, err
			}
		}
		settlement, err := combat.SettleDamage(&combat.SettleDamageInput{Dealt: b.Components, Multipliers: c.multipliers(b)})
		if err != nil {
			return nil, targetAnswerError(fmt.Errorf("settle damage on %q: %w", in.Dealt.TargetID, err))
		}
		_, total := settlement.FinalDamage()
		if (hp-total <= 0) == toZero {
			return settlement, nil
		}
		if attempt > 0 {
			return nil, fmt.Errorf("%w: %q's answers to damaged turn on to_zero both ways", ErrBadStep, in.Dealt.TargetID)
		}
		toZero = !toZero
	}
}

// multipliers are b's takings as combat settles them: one per type and
// status, each sourced to the status that answered.
func (c *courier) multipliers(b *pendingBlow) []dnd5eEvents.DamageMultiplier {
	type key struct {
		kind   damage.Type
		source heldSource
		taking string
	}
	seen := map[key]bool{}
	var out []dnd5eEvents.DamageMultiplier
	for _, t := range b.Takings {
		kind := b.Components[t.Component].DamageType
		k := key{kind, t.Source, t.Kind}
		if seen[k] {
			continue
		}
		seen[k] = true
		factor := dnd5eEvents.DamageFactorResistance
		switch t.Kind {
		case "immunity":
			factor = dnd5eEvents.DamageFactorImmunity
		case "vulnerability":
			factor = dnd5eEvents.DamageFactorVulnerability
		}
		src := c.rollSource(t.Source)
		out = append(out, dnd5eEvents.DamageMultiplier{
			Category: sourceCategory(src), Source: src, DamageType: kind, Factor: factor,
		})
	}
	return out
}

// lessen takes by off final, from the last instance back, and returns the
// instances left (none at zero) and one trace line per instance it cut,
// sourced to src and labelled label.
func lessen(final []combat.DamageInstanceInput, by int, src dnd5eEvents.RollSource, label string,
) ([]combat.DamageInstanceInput, []dnd5eEvents.DamageComponent) {
	out := append([]combat.DamageInstanceInput(nil), final...)
	var lines []dnd5eEvents.DamageComponent
	for i := len(out) - 1; i >= 0 && by > 0; i-- {
		cut := min(by, out[i].Amount)
		out[i].Amount -= cut
		by -= cut
		lines = append(lines, answerLine(sourceCategory(src), src, label, out[i].Type, -cut))
	}
	kept := out[:0]
	for _, instance := range out {
		if instance.Amount > 0 {
			kept = append(kept, instance)
		}
	}
	return kept, lines
}

// StatusDamage is damage a status's own step dealt ([status.DealDamage]):
// whose status dealt it, to whom, and what landed, explained.
type StatusDamage struct {
	// Status is the status's ref and Name its title; By is who dealt it:
	// its holder, or, for a place's status or one a place gave, whoever
	// made the place ([courier.madeBy]).
	Status string
	Name   string
	By     string
	// TargetID is who took it.
	TargetID string
	// Damage is what landed and DamageInstances the typed amounts.
	Damage          int
	DamageInstances []damage.Instance
	// DamageComponents explain Damage: the dice, the halving on a made
	// save, and the target's reductions and multipliers.
	DamageComponents []dnd5eEvents.DamageComponent
}

// tellDamage is THE ONE PLACE a status's damage is told: from's status
// dealt received, of kind, to to, recorded as an act ([StatusAct.Damage])
// in the call that dealt it, whatever door the step fired from. The
// concentration its hurt tested and ended (the saves and endings since
// savesFrom and goneFrom no earlier act claimed) is the act's own, told
// with it ([StatusAct.ConcentrationChecks]).
//
// Errors: [courier.concentrationFor]'s.
func (c *courier) tellDamage(from heldSource, to string, kind string, received receivedDamage, savesFrom, goneFrom int) error {
	row := &encounter.ActivationResult{
		Kind: encounter.ResultDamageApplied, Target: encounter.MemberID(to),
		Ref: status.RefOf(from.Status).String(), Name: c.titleOf(from), DamageType: kind,
		Requested: received.Requested, Calculation: encounterRollCalculation(received.Calculation),
	}
	if received.Applied != nil {
		row.Amount, row.Before, row.After = received.Applied.TotalDamage, received.Applied.PreviousHP, received.Applied.CurrentHP
	}
	act := len(c.acts) + 1
	for i := savesFrom; i < len(c.saves); i++ {
		if c.saves[i].act == 0 && isConcentrationSave(c.saves[i]) {
			c.saves[i].act = act
		}
	}
	for i := goneFrom; i < len(c.gone); i++ {
		if c.gone[i].act == 0 && c.gone[i].Gone.Status == status.ConcentratingID {
			c.gone[i].act = act
		}
	}
	checks, breaks, err := c.concentrationFor(act)
	if err != nil {
		return err
	}
	c.acts = append(c.acts, StatusAct{Holder: from.Holder, Status: from.Status, Damage: row, Continues: c.continuedTaking(),
		ConcentrationChecks: checks, ConcentrationBreaks: breaks})
	return nil
}

// blowParts are the parts of a blow a step may name: its attacker and its
// target. A place as the attacker is a place dealing as itself, nobody
// having made it ([courier.dealerOf]): the hurt names the place as its
// dealer, but it has no attacker, so "attacker" names no one, an answer
// aimed there is not offered ([PassedNoOneToAnswer]) and a giving to it
// lands on nobody.
func (c *courier) blowParts(attacker, target string) map[string][]string {
	if c.isPlace(attacker) {
		return map[string][]string{"attacker": {}, "target": {target}}
	}
	return map[string][]string{"attacker": {attacker}, "target": {target}}
}
