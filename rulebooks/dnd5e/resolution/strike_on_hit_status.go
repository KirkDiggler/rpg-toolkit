// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"
	"strings"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// strike_on_hit_status.go is what a strike's hit gives on the statuses
// path: the attack's OnHitStatuses, given to the target by the attacker
// after the hit's damage, in the order written. When the attack carries
// an OnHitSave, the target saves first through the courier's one save
// mechanism ([courier.gateTest]): a made save gives nothing, a failed one
// gives every status, and the save can pause at an offer like any other
// (the strike freezes in [strikeOnHitSave]). A miss, a hit a status
// stopped and a warded attack never reach here, so they ask for no save.
//
// Who gives: the strike gives only what its own definition carries. An
// attack cast hands its strike the spell's attack stripped of every rider
// ([castMachine.statusStrikeDefinition]) and gives the hit's statuses
// itself ([castMachine.statusStruck]), so one place gives, never both.
//
// The record: each status is one [ConditionOutcome] on the strike's
// outcome, where the legacy rider's contest is told. A gated save is told
// once, on the first, as a [ContestOutcome] with what the hit gave as its
// Imposed. A giving the target's statuses stopped is told with Applied
// false and nothing imposed.

// strikeOnHitSave is the target's save against what the hit gives.
const strikeOnHitSave strikePhase = "on_hit_save"

// statusOnHitCarried refuses, before anything is heard, an on-hit giving
// this path does not carry ([statusGivingCarried]): an author's own
// status, or one given for a count of rounds, which would need a link to
// lapse by and a strike names none.
//
// Errors: [ErrBadAction] naming the attack and the giving.
func (m *strikeMachine) statusOnHitCarried() error {
	refuse := func(what string) error {
		return fmt.Errorf("%w: %s on the statuses path: %s is not carried yet", ErrBadAction, m.in.Definition.Ref.String(), what)
	}
	for _, g := range m.attack.OnHitStatuses {
		if err := statusGivingCarried(g, refuse); err != nil {
			return err
		}
	}
	return nil
}

// statusOnHit is what the strike's hit gives once its damage is dealt
// (or, for an attack with no damage, once it hit): nothing on a miss or
// for an attack that gives nothing; the save first when the attack is
// gated; the giving otherwise.
//
// Errors: the save's ([courier.gateTest], [courier.carryTest], a pause
// freezing the strike); the giving's ([strikeMachine.statusGiveOnHit]).
func (m *strikeMachine) statusOnHit(ctx context.Context) (Step, error) {
	if !m.outcome.Hit || len(m.attack.OnHitStatuses) == 0 {
		return Done{Outcome: m.reported()}, nil
	}
	if m.attack.OnHitSave == nil {
		return m.statusGiveOnHit(ctx, nil)
	}
	door, err := m.statusOnHitSaveDoor()
	if err != nil {
		return nil, err
	}
	st := m.status
	st.phase, st.save = strikeOnHitSave, newOpenTest(door)
	if err := m.cast.courier.carryTest(ctx, door, st.save, nil); err != nil {
		return m.statusPaused(err)
	}
	return m.statusGiveOnHit(ctx, st.save.Test)
}

// statusResumeOnHit carries the on-hit save frozen at an offer on with
// the answer, then gives what a failed save gives.
//
// Errors: [courier.resumeTest]'s (a further pause freezes the strike
// again); the giving's.
func (m *strikeMachine) statusResumeOnHit(ctx context.Context, f *frozenCourier) (Step, error) {
	st := m.status
	if st.save == nil {
		return nil, fmt.Errorf("%w: a strike frozen at its on-hit save with no save", ErrBadFrozen)
	}
	door, err := m.statusOnHitSaveDoor()
	if err != nil {
		return nil, err
	}
	if err := m.cast.courier.resumeTest(ctx, door, st.save, f, st.answer); err != nil {
		return m.statusPaused(err)
	}
	return m.statusGiveOnHit(ctx, st.save.Test)
}

// statusOnHitSaveDoor is the target's save against the attack's
// OnHitSave: its d20 named by the attack and the attacker, its DC read
// with the damage the hit dealt.
//
// Errors: [courier.gateTest]'s.
func (m *strikeMachine) statusOnHitSaveDoor() (*doorTest, error) {
	return m.cast.courier.gateTest(&gateSave{
		Saver: m.in.TargetID, Gate: m.attack.OnHitSave, DC: saves.DCInput{DamageTaken: m.outcome.Damage},
		Source: dnd5eEvents.RollSource{
			Ref: cloneCoreRef(&m.in.Definition.Ref), Name: m.in.Definition.Name, SourceID: m.in.AttackerID,
		},
		Parts: m.statusParts(),
	})
}

// statusGiveOnHit gives the attack's OnHitStatuses to the target, the
// attacker as giver, under no link, each asked Given first
// ([courier.give]); t is the gated save, settled, or nil for an attack
// with no save. A made save gives nothing.
//
// Errors: the giving's ([courier.give]).
func (m *strikeMachine) statusGiveOnHit(ctx context.Context, t *pendingTest) (Step, error) {
	c := m.cast.courier
	var contest *ContestOutcome
	by := status.ByAttackRoll
	if t != nil {
		contest = c.gateOutcome(m.attack.OnHitSave, t)
		by = status.BySave
	}
	from := sourced{Holder: m.in.AttackerID, Status: m.in.Definition.Ref.ID, From: status.OriginOfRef(m.sourceRef)}
	at := courierEvent{Holder: m.in.AttackerID, Parts: m.statusParts(), Event: generic.Event{
		Subject: status.Hit, Facts: generic.Facts{status.FacetBy: by, status.FacetAttacker: generic.Value(m.in.AttackerID)},
	}}
	first := len(m.outcome.Conditions)
	for _, g := range m.attack.OnHitStatuses {
		told := ConditionOutcome{Ref: *status.RefOf(g.ID)}
		if contest == nil || !contest.Succeeded {
			mark := len(c.given)
			apply := status.Apply{Status: g.ID, To: m.in.TargetID, With: maps.Clone(g.With)}
			if _, err := c.giveOne(ctx, from, apply, at); err != nil {
				return nil, err
			}
			told.Imposed = appliedStatuses(c, mark)
			told.Applied = len(told.Imposed) > 0
		}
		m.outcome.Conditions = append(m.outcome.Conditions, told)
	}
	if contest != nil {
		for _, told := range m.outcome.Conditions[first:] {
			contest.Imposed = append(contest.Imposed, told.Imposed...)
		}
		m.outcome.Conditions[first].Contest = contest
	}
	return Done{Outcome: m.reported()}, nil
}

// legacyOnHitCarried refuses, on the legacy path, an attack whose hit
// gives statuses and declares nothing the legacy path gives in their
// place (OnHit): the legacy strike cannot give a status, and a hit that
// silently gave nothing would be a lie. It is refused by why the call is
// on the legacy path ([ErrNoGame], or [ErrLegacyHeld] when a condition is
// held), naming the statuses, before any die. An attack that declares
// both (Guiding Bolt at the stable root: its glow as a condition and as a
// status) gives its condition here, as it always has.
func (m *strikeMachine) legacyOnHitCarried(cast *Participants) error {
	attack := m.in.Definition.Attack
	if attack == nil || len(attack.OnHitStatuses) == 0 || len(attack.OnHit) > 0 {
		return nil
	}
	ids := make([]string, len(attack.OnHitStatuses))
	for i, g := range attack.OnHitStatuses {
		ids[i] = g.ID
	}
	return fmt.Errorf("%s's hit gives %s: %w", m.in.Definition.Name, strings.Join(ids, ", "),
		requireShape(cast, shapeStatuses))
}
