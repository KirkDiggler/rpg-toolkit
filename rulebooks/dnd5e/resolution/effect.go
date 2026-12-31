// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// effectMachine runs an action whose body is an effect on its user: the heal
// its declaration states, delivered by the deliverer a healing spell uses.
//
// # It pays nothing
//
// Payment is the runner's, at the one door every verb pays at. This machine is
// NOT a cast: it is not a [*castMachine], so [payForMachine] hands its cost to
// [payAtTheDoor] alone and no spell rule applies to it.
//
// # Delivery is the activation machine's gateless arm
//
// The heal is a [preparedHealing] handed to that arm, so the effect is
// collected and published exactly as a healing spell's is, and the caller gets
// an [ActivationOutcome] carrying the healing-applied fact: the same shape a
// feature activation reports, so a session projects it without a new one.
//
// # It may wait on a check
//
// A description whose effect carries a test (an [combatActions.EffectTest])
// makes its check after the charge and lands only on a pass
// (effect_check.go). The machine refuses, when it is built, any part of the
// effect it does not read ([readsEffectParts]).
//
// # It asks whether she already holds the status
//
// A description that puts a status on its user is refused while she holds it,
// whoever handed the description out: the door is the one place every
// description is run. The question is the rules' ([features.RefuseHeldStatus]),
// asked in preflight so nothing is charged. This machine is never frozen (it
// has no pause kind), so it holds the description itself and asks again from
// nothing but what it holds.
//
// # A status an effect gives is DUE, never given here
//
// An effect whose body is a status ([combatActions.EffectProfile.Status]) is
// refused while its user already holds the application the session handed in
// ([ActionInput.StatusApplicationID]) and the status's own again says a second
// giving is refused: the rulebook's reader answers, in its words
// ([features.RefuseHeldStatuses], [status.Game.RefusesGiving]), over the
// game the status is named in. Any other again is no
// reason to refuse. Either way it is otherwise paid at the door like any ability, and gives NOTHING: no condition is applied and no status is given by
// this machine. Giving a status is the session's, down the one road a line's
// status takes. What this machine does is SAY, once its step has run to its end
// after the charge, that the status is due: [dueStatuses], which the runner
// reads into [Output.DueStatuses]. A use that was refused, or failed before its
// end, says nothing is due.
//
// The question "does she hold it" is [holdsApplication], the reader
// [GiveStatus] uses, and not [features.RefuseHeldStatus]'s own: that one keys
// on a condition of the rules by ref, and a site's status is held as a linked
// condition under an application. Its answer is handed to the reader as the
// one status she holds. The application's name is never built or parsed here.
type effectMachine struct {
	delivery   Machine
	definition *combatActions.Definition
	actorID    string

	// due is what the use owes when it ends, set when the effect is a status
	// and nil otherwise.
	due *DueStatus
	// ended is true once this machine's step ran to its end; reset by Start.
	ended bool
	// statusLink is [ActionInput.StatusApplicationID], the link the
	// statuses path gives the effect's status under (effect_give_status.go).
	statusLink string
	// priced is true when this machine was built from its description by
	// NewAction, so its payment is held to the description's price
	// ([Input.validateDescribedPrice]).
	priced bool
	// chooser is [ActionInput.Chooser], the courier's for the effect.
	chooser StatusChooser
	// roller is [ActionInput.Roller], the courier's dice for the effect.
	roller dice.Roller

	// from is what the effect came from ([ActionInput.From]), else its
	// description's ref: the origin the status it gives records.
	from status.Origin

	// gate is the check the effect waits on (effect_check.go), nil when it
	// lands without one; watching is who watches its user, worked out in
	// preflight for a check against watchers.
	gate     *combatActions.CheckGate
	watching []gateWatcher
	// arm is which arm the gate's check is against ([combatActions.CheckArm]),
	// read with watching in preflight.
	arm combatActions.CheckArm
}

// newEffect builds the machine for a definition whose body is an effect on its
// user. The actor is [ActionInput.AttackerID]. An empty actor is refused, and
// so is any named target other than the actor: a self effect names nobody, and
// the actor named as the one target is accepted as naming itself. Refusals are
// [ErrBadAction].
func newEffect(in *ActionInput, normalizedTargetIDs []string) (Machine, error) {
	definition := in.Definition.Clone()
	profile := definition.Effect
	if err := readsEffectParts(*profile, profile.Parts()); err != nil {
		return nil, fmt.Errorf("%s: %w", definition.Ref.String(), err)
	}
	if profile.To != combatActions.EffectSelf ||
		(profile.Healing == nil && profile.Status == nil) {
		return nil, fmt.Errorf("%w: %s effect has no supported body", ErrBadAction, definition.Ref.String())
	}
	var gate *combatActions.CheckGate
	if profile.Test != nil {
		check := profile.Test.Check.Clone()
		gate = &check
	}
	actorID := in.AttackerID
	if actorID == "" {
		return nil, fmt.Errorf("%w: %s was used by nobody", ErrBadAction, definition.Ref.String())
	}
	if len(normalizedTargetIDs) > 1 || (len(normalizedTargetIDs) == 1 && normalizedTargetIDs[0] != actorID) {
		return nil, fmt.Errorf("%w: %s lands on its user and names nobody else; got targets %v",
			ErrBadAction, definition.Ref.String(), normalizedTargetIDs)
	}

	ref := definition.Ref
	prepared := &preparedCast{source: ref}
	var due *DueStatus
	switch {
	case profile.Status != nil:
		// Nothing is built and nothing is given: the status is owed, and the
		// application it is owed under is the caller's to name.
		if in.StatusApplicationID == "" {
			return nil, fmt.Errorf("%w: %s gives the status %q and names no application to give it under: "+
				"the caller sets ActionInput.StatusApplicationID", ErrBadAction, ref.String(), profile.Status.ID)
		}
		due = &DueStatus{
			CharacterID:   actorID,
			ID:            profile.Status.ID,
			Rounds:        profile.Status.Rounds,
			ApplicationID: in.StatusApplicationID,
			Name:          definition.Name,
		}
	case profile.Healing != nil:
		if in.Roller == nil {
			return nil, fmt.Errorf("%w: healing requires a roller", ErrBadAction)
		}
		prepared.healing = &preparedHealing{
			declaration: profile.Healing.Clone(),
			targetID:    actorID,
			source:      dnd5eEvents.RollSource{Ref: &ref, Name: definition.Name, SourceID: actorID},
			roller:      in.Roller,
		}
	}
	delivery, err := NewActivation(&ActivationInput{MemberID: actorID, TargetID: actorID, cast: prepared})
	if err != nil {
		return nil, err
	}

	return &effectMachine{delivery: delivery, definition: &definition, actorID: actorID, due: due, priced: true, gate: gate,
		statusLink: in.StatusApplicationID, chooser: in.Chooser, roller: in.Roller, from: effectFrom(in.From, definition.Ref)}, nil
}

// Start is pure preflight: a user who already holds the status this
// description puts on her is refused (nothing is charged), and otherwise the
// actor must be in the run and may receive healing, by the rule healing spells
// use. It yields the step that delivers.
//
// An actor who is not in the cast is left to the delivery's own Start, which
// refuses in its own words.
func (m *effectMachine) Start(ctx context.Context, cast *Participants) (Step, error) {
	m.ended = false
	return m.statusStart(ctx, cast)
}

// dueStatuses is what this use owes, asked by the runner after the charge and
// the run: empty until the machine's step ran to its end, and empty for every
// effect that does not give a status. The status is a copy, so what the caller
// holds shares no byte with the machine.
func (m *effectMachine) dueStatuses() []DueStatus {
	if m.due == nil || !m.ended {
		return nil
	}
	return []DueStatus{*m.due}
}

// effectFrom is the effect's origin: from when the caller named one, else
// the description's own ref.
func effectFrom(from *core.Ref, own core.Ref) status.Origin {
	if from != nil {
		return status.OriginOfRef(from)
	}
	return status.OriginOfRef(&own)
}

// describedUser is the effect's ref and its user, who pays for it
// ([Input.validateDescribedPayer]).
func (m *effectMachine) describedUser() (string, string) {
	return m.definition.Ref.String(), m.actorID
}

// describedPrice is the price an ability with an effect is held to: its
// description's cost, when NewAction built it.
func (m *effectMachine) describedPrice() (string, *combat.SpendProfile, bool) {
	return m.definition.Ref.String(), m.definition.Cost, m.priced
}
