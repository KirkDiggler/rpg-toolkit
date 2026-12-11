// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// turnEndChecks asks, right after a turn's end was published, what the turn's
// end owes: it publishes [dnd5eEvents.TurnEndChecksTopic] over a pointer, so a
// held status that asks its holder for a saving throw can append its question
// to FollowUps, and then rolls each question asked, in the order asked.
//
// # The same shape as a damage fact's follow-ups, and one difference
//
// [runFollowUps] rolls a damage follow-up through a contest whose removal is
// delivered on a FAILURE only. A turn-end question is the other way round — a
// held status that is thrown off by a SUCCESS — and a contest cannot deliver
// that, so each question is one saving throw ([requestSave]) and then the
// consequence that applies: [dnd5eEvents.FollowUp.OnSuccess] on a success,
// [dnd5eEvents.FollowUp.OnFailure] on a failure, each delivered as the owner's
// removal by [publishRemoval], the path a concentration break takes. The
// damage path is not changed.
//
// # The roll cannot stop to offer anything
//
// A reroll or an inspiration would have to pose, and the question's
// continuation is a Go closure on this stack that nothing serializes, so the
// driver refuses a posed save by name: the roll is automatic, as a
// concentration check is.
//
// # Nobody asking is today's turn end
//
// With no question appended this returns the next crossing's step at once, so
// the step log, the events and the outcome are exactly what they were. Every
// question is checked BEFORE the first is rolled for everything that can be
// checked up front: no roller is [ErrNoRoller] naming the saver, and a
// question whose neither answer names an owner is refused as the damage path
// refuses a follow-up with no failure owner. An error that only a later step
// can meet (a ref that fails to parse, an unregistered condition, a saver
// nobody holds) can still come after earlier saves were rolled and their
// removals published, as on the damage path's [runFollowUps]: the turn end is
// not delivered atomically.
//
// The raw rolls are recorded on [BoundaryOutcome.FollowUps]. What to tell is
// on [BoundaryOutcome.Saved] for rolls and [BoundaryOutcome.Ended] for endings.
func (m *boundaryMachine) turnEndChecks(
	ctx context.Context, bus events.EventBus, b encounter.Boundary, next func() Step,
) (Step, error) {
	fact := &dnd5eEvents.TurnEndChecksEvent{SubjectID: string(b.Subject), Round: b.Round}
	if err := dnd5eEvents.TurnEndChecksTopic.On(bus).Publish(ctx, fact); err != nil {
		return nil, fmt.Errorf("announce turn end checks for %q: %w", b.Subject, err)
	}
	for _, up := range fact.FollowUps {
		if err := m.refuseTurnEndCheck(up); err != nil {
			return nil, err
		}
	}

	return m.rollCheck(fact.FollowUps, 0, next)
}

// refuseTurnEndCheck is every refusal a question gets before anything rolls.
func (m *boundaryMachine) refuseTurnEndCheck(up dnd5eEvents.FollowUp) error {
	if err := refuseAskedSave(up, "a turn-end check"); err != nil {
		return err
	}
	if m.roller == nil {
		return fmt.Errorf("%w: a turn end asks %q for a %s saving throw and the boundary was given no roller",
			ErrNoRoller, up.SaverID, up.Ability.Display())
	}

	return nil
}

// refuseAskedSave is what is refused about a question before it is rolled,
// whoever asked it: nobody to roll it, neither answer ending anything, an
// answer that does not say why. The noun names the asker in the sentence.
func refuseAskedSave(up dnd5eEvents.FollowUp, what string) error {
	if up.SaverID == "" {
		return fmt.Errorf("%w: %s names nobody to roll it", ErrBadAction, what)
	}
	if !namesOwner(up.OnSuccess) && !namesOwner(up.OnFailure) {
		return fmt.Errorf("%w: %s by %q names no owner for either answer to end", ErrBadAction, what, up.SaverID)
	}
	for _, answer := range []dnd5eEvents.Consequence{up.OnSuccess, up.OnFailure} {
		if namesOwner(answer) {
			if err := validateRemoval(&ConditionRemoval{Owner: answer.Owner, Reason: answer.Reason}); err != nil {
				return err
			}
		}
	}

	return nil
}

// namesOwner is whether a consequence ends a status at all.
func namesOwner(answer dnd5eEvents.Consequence) bool {
	return answer.Owner.MemberID != "" || answer.Owner.ConditionRef != ""
}

// rollCheck rolls question i, records it, delivers what its answer says, and
// moves to question i+1; after the last it hands back to next.
func (m *boundaryMachine) rollCheck(ups []dnd5eEvents.FollowUp, i int, next func() Step) (Step, error) {
	if i >= len(ups) {
		return next(), nil
	}

	return answerSave(m.cast, m.roller, ups[i], "turn-end check",
		func(rolled FollowUpOutcome) { m.rolled = append(m.rolled, rolled) },
		func(context.Context) (Step, error) { return m.rollCheck(ups, i+1, next) })
}

// answerSave rolls the saving throw one question asks and delivers the
// consequence that applies: the question's OnSuccess on a success, its
// OnFailure on a failure, each as its owner's removal by [publishRemoval], the
// path a concentration break takes. A consequence that names no owner does
// nothing. The roll is handed to record, then the step to next.
//
// It is the one place a question that is not concentration is answered, for a
// turn's end and for a hit alike. The save cannot stop to offer anything, as a
// concentration check cannot: a save that would pose is refused by the driver.
func answerSave(
	cast *Participants, roller dice.Roller, up dnd5eEvents.FollowUp, what string,
	record func(FollowUpOutcome), next func(context.Context) (Step, error),
) (Step, error) {
	source, err := askedSaveSource(up, what)
	if err != nil {
		return nil, err
	}

	return requestSave(&SaveInput{
		SaverID: up.SaverID, Ability: up.Ability, DC: up.DC, Cause: up.Cause,
		D20Source: source, Roller: roller,
	}, func(inner context.Context, save SaveOutcome) (Step, error) {
		identity, err := followUpIdentity(cast, askedSaveOwner(up), up.Cause.EffectRef)
		if err != nil {
			return nil, err
		}
		rolled := FollowUpOutcome{SaverID: up.SaverID, Ability: up.Ability, Source: identity, Save: save, Cause: up.Cause}
		record(rolled)
		// Capture the roll once here, before the outcome can be nested or
		// flattened. A resumed interaction only collects newly rolled saves.
		if !isConcentration(rolled) {
			cast.saved = append(cast.saved, SaveToTell{Source: rolled.Source, Save: castSave(rolled)})
		}
		answer := up.OnFailure
		if save.Result.Success {
			answer = up.OnSuccess
		}
		if !namesOwner(answer) {
			return next(inner)
		}

		// A status that already ended inside this interaction has nothing left
		// to end: the question was asked and rolled, and its consequence finds
		// nothing to do.
		if endedHere(cast, answer.Owner) {
			return next(inner)
		}

		return publishRemoval(cast, &ConditionRemoval{Owner: answer.Owner, Reason: answer.Reason},
			func(ImposedEffect) (Step, error) { return next(inner) }), nil
	}), nil
}

// askedSaveOwner is the asking condition's address, independent of the roll's
// result: the owner is named by the consequence that can end it.
func askedSaveOwner(up dnd5eEvents.FollowUp) dnd5eEvents.ConditionAddress {
	if namesOwner(up.OnSuccess) {
		return up.OnSuccess.Owner
	}

	return up.OnFailure.Owner
}

// askedSaveSource is what the saving throw says rolled it: what asked, which
// is the cause's effect when it names one and the owner it would end otherwise.
// The noun names the asker in a refusal ("turn-end check", "follow-up").
func askedSaveSource(up dnd5eEvents.FollowUp, what string) (dnd5eEvents.RollSource, error) {
	ref := cloneCoreRef(up.Cause.EffectRef)
	if ref == nil {
		parsed, err := core.ParseString(askedSaveOwner(up).ConditionRef)
		if err != nil {
			return dnd5eEvents.RollSource{}, fmt.Errorf("%w: %s source: %v", ErrBadAction, what, err)
		}
		ref = parsed
	}

	return dnd5eEvents.RollSource{Ref: ref, Name: ref.ID, SourceID: up.Cause.InstigatorID}, nil
}
