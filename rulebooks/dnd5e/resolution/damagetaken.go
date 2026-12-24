// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/damage"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/saves"
)

// FollowUpOutcome is one save a held status asked for on damage or at turn end.
//
// It rides the outcome that ran the save, such as [StrikeOutcome], [CastOutcome]
// or [BoundaryOutcome], because the save happened inside that interaction.
//
// # It records the ROLL and not what the roll ended
//
// Endings are reported separately, including concentration breaks on
// [Output.ConcentrationBreaks]: a save can leave the status held, and a status
// can end without a save.
type FollowUpOutcome struct {
	// SaverID and Ability are who rolled and what they rolled, carried here
	// because [SaveOutcome] holds the roll and not the question. A saved beat
	// names both, and neither can be recovered from the result.
	SaverID string
	Ability abilities.Ability

	// Source is what asked for the save: its own name and, when known, its ref.
	Source encounter.SpellIdentity

	// Save is the check, whole — roll, total, DC and success.
	Save SaveOutcome

	// Cause is what provoked the check, as the follow-up that asked it said.
	// Its Trigger is what says whether the roll is a concentration check
	// ([dnd5eEvents.SaveTriggerConcentration]) or any other question a held
	// status asked: only the first is told as concentration.
	Cause dnd5eEvents.SaveCause
}

// SaveToTell is one rolled non-concentration follow-up in encounter's record
// shape, independent of whether the roll ended anything.
type SaveToTell struct {
	// Source names what asked the question.
	Source encounter.SpellIdentity
	// Save is the roll and its verdict.
	Save encounter.CastSave
	// Gates says the save decided whether the act after it happened: it
	// was asked before that act, where its result could stop it
	// (Sanctuary's ward, asked of an attacker before the swing or of a
	// caster before the spell reaches its target). A teller puts a gating
	// save before the act it gated, not after it. It is false for a save
	// that followed its act (a save against what a hit or a spell gave).
	Gates bool
}

// ConditionRemoval is a contest's THIRD consequence: the hold that ends when
// the save fails.
//
// # It names the OWNER and nothing else
//
// The children are the owner's to strip. A concentrating condition receiving a
// removal addressed to itself takes its own children off, with the reason that
// arrived, and publishes ONE ended fact naming every address that came off. So
// a delivery that published the children too would strip them before the owner
// received the removal, and the fact would come out naming none of them — the record
// would say a spell ended and took nothing with it.
//
// One publisher per fact, and the owner is the publisher of its own strip.
type ConditionRemoval struct {
	// Owner is the condition that asked for the check and ends with a failure.
	Owner dnd5eEvents.ConditionAddress

	// Reason is why, carried onto the removal fact and through it onto
	// everything the owner strips.
	Reason string
}

// reportDamageInput is the fact one damage-applying machine has to state.
type reportDamageInput struct {
	MemberID      string
	Amount        int
	DamageType    damage.Type
	DroppedToZero bool
	Cause         dnd5eEvents.SaveCause
}

// reportDamage says what landed, on the interaction's own bus, and hands back
// what came of it.
//
// # Why the machine publishes and the sheet does not
//
// Applying damage is bus-free by design — "the sheet's own business" — and the
// bus parked on a sheet is a CAPTURED bus, which every machine here refuses:
// a step publishes only on the bus its Gather is handed. Only the machine
// holds the driver's bus, and only the machine can run what comes back. A
// sheet publish would additionally force the follow-ups back through
// combat.ApplyDamageResult, putting a field shaped like a resolution step on
// an interface both Character and Monster implement.
//
// The invariant that makes this complete rather than partial: DAMAGE REACHES A
// SHEET ONLY INSIDE AN INTERACTION. ApplyDamage has exactly two callers, both
// machines, and both call this. The day something applies damage outside an
// interaction, that is the defect to fix rather than a missing publish to add.
//
// # The pointer is the return channel
//
// [dnd5eEvents.DamageTakenTopic] is defined over *DamageTakenEvent, so what a
// subscriber appends to FollowUps reaches this closure. Publishing a value
// would hand each subscriber a copy and discard everything it wrote.
func reportDamage(
	in reportDamageInput, next func(context.Context, []dnd5eEvents.FollowUp) (Step, error),
) Gather {
	return Gather{
		name: fmt.Sprintf("report %d damage taken by %s", in.Amount, in.MemberID),
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			fact := &dnd5eEvents.DamageTakenEvent{
				MemberID:      in.MemberID,
				Amount:        in.Amount,
				DamageType:    in.DamageType,
				DroppedToZero: in.DroppedToZero,
				Cause:         in.Cause,
			}
			if err := dnd5eEvents.DamageTakenTopic.On(bus).Publish(ctx, fact); err != nil {
				return nil, fmt.Errorf("report damage taken by %q: %w", in.MemberID, err)
			}

			return next(ctx, fact.FollowUps)
		},
	}
}

// runFollowUps answers follow-up i, or hands back to done when they are
// exhausted.
//
// ONE STEP PER FOLLOW-UP rather than one step resolving all of them, for the
// reason [movementMachine.react] yields one per trigger: each is a separate
// thing that happened, and every yield point is a legal suspension point. Two
// concentrating members damaged by one interaction are two follow-ups and two
// nested checks, with no special case.
//
// A nested check cannot suspend — drive refuses a posed sub-machine by name,
// because the requester's continuation is a Go closure on this stack and
// nothing serializes it — so the check is structurally automatic, which is
// also what RAW 2014 says it is.
//
// # Concentration is the one that goes through a contest
//
// A follow-up whose cause's trigger is [dnd5eEvents.SaveTriggerConcentration]
// takes the path it always took, step for step. Every other question a held
// status asks of a hit is answered by [answerSave]: the roll, then the
// consequence that applies, whichever it is.
func runFollowUps(
	ctx context.Context, cast *Participants, ups []dnd5eEvents.FollowUp, i int, roller dice.Roller,
	record func(FollowUpOutcome), done func(context.Context) (Step, error),
) (Step, error) {
	if i >= len(ups) {
		return done(ctx)
	}

	up := ups[i]
	if up.Cause.Trigger != dnd5eEvents.SaveTriggerConcentration {
		if err := refuseAskedSave(up, "a follow-up"); err != nil {
			return nil, err
		}

		return answerSave(cast, roller, up, "follow-up", record, func(inner context.Context) (Step, error) {
			return runFollowUps(inner, cast, ups, i+1, roller, record, done)
		})
	}
	in, err := followUpContest(up, roller)
	if err != nil {
		return nil, err
	}

	return requestContest(in, func(inner context.Context, contest ContestOutcome) (Step, error) {
		source, err := followUpIdentity(cast, up.OnFailure.Owner, up.Cause.EffectRef)
		if err != nil {
			return nil, err
		}
		record(FollowUpOutcome{
			SaverID: up.SaverID, Ability: contest.Ability, Source: source, Save: contest.Save, Cause: up.Cause,
		})

		return runFollowUps(inner, cast, ups, i+1, roller, record, done)
	}), nil
}

// followUpContest turns a follow-up into the contest that answers it.
//
// The gate is the common one — one ability, negated on a success, no
// recurrence — with the DC the follow-up already settled riding as a static
// number. That is slice two's rule applied again: a DC known before the machine
// runs travels as [saves.DCStatic] rather than as a formula the machine
// evaluates, because a DCSource exists for a DC DERIVED at resolution time.
func followUpContest(up dnd5eEvents.FollowUp, roller dice.Roller) (*ContestInput, error) {
	if up.SaverID == "" {
		return nil, fmt.Errorf("%w: a follow-up names nobody to roll it", ErrBadAction)
	}
	if up.OnFailure.Owner.MemberID == "" || up.OnFailure.Owner.ConditionRef == "" {
		return nil, fmt.Errorf(
			"%w: a follow-up by %q names no owner for its failure to end", ErrBadAction, up.SaverID)
	}

	in := &ContestInput{
		Gate: &saves.SaveGate{
			Abilities:  []abilities.Ability{up.Ability},
			DC:         saves.DCStatic(up.DC),
			OnSuccess:  saves.Negated,
			Recurrence: saves.RecurrenceNone,
		},
		SaverID: up.SaverID,
		Cause:   up.Cause,
		Roller:  roller,
		Removal: &ConditionRemoval{Owner: up.OnFailure.Owner, Reason: up.OnFailure.Reason},
	}
	if err := refuseFollowUpDamage(in); err != nil {
		return nil, err
	}

	return in, nil
}

// refuseFollowUpDamage is R2's recursion bound, STATED rather than discovered.
//
// A follow-up's contest that applied damage would republish the damage fact
// from inside a nested contest and collect more follow-ups, without limit.
// It cannot: a consequence in this slice is removal only, and this refuses the
// construction that would make it otherwise. DEPTH IS EXACTLY ONE.
//
// The day a consequence damages — a retaliation aura, a shield of thorns —
// this refusal is what has to move, and it must be REPLACED WITH AN EXPLICIT
// BOUND rather than deleted.
func refuseFollowUpDamage(in *ContestInput) error {
	if len(in.Damage) > 0 {
		return fmt.Errorf(
			"%w: a contest built from a follow-up may not declare damage (%s), "+
				"because a consequence that damages has no depth bound",
			ErrBadAction, describeDamage(in.Damage))
	}

	return nil
}

// primaryDamageType is what the fact calls a blow that landed as several typed
// instances: the first one.
//
// One type on the fact and several on the blow is a real narrowing, and it is
// named rather than hidden. Nothing in this slice reads DamageType — the
// concentration check does not care what hurt — so a richer shape would be a
// field with no reader. The day a subscriber breaks on fire and not on cold,
// this is the line that has to grow into the typed breakdown.
func primaryDamageType(instances []damage.Instance) damage.Type {
	if len(instances) == 0 {
		return ""
	}

	return instances[0].Type
}
