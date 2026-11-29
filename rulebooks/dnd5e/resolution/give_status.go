// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

var (
	// ErrBadStatusLibrary indicates a status library that does not compile:
	// the content an author wrote is wrong, so nothing is given.
	ErrBadStatusLibrary = errors.New("resolution: status library does not compile")

	// ErrUnknownStatus indicates a status id the library does not define.
	ErrUnknownStatus = errors.New("resolution: status is not in its library")
)

// GiveStatusInput is one member receiving one status an author wrote.
type GiveStatusInput struct {
	// Interaction is the cast, the world and the seams, built exactly as a verb
	// builds them for any other resolution. GiveStatus supplies the machine, so
	// Interaction.Machine must be nil. Every sheet of the run belongs in its
	// Participants: a status is an application, and an application is admitted
	// against everything the run holds.
	Interaction *Input

	// Member is who receives the status. They hold all of it: the status is
	// bound with the member as both its user and its recipient.
	Member string

	// Library is the authored status library, in the conditions definition
	// library's JSON shape ({parts, benefit_sets, definitions}). It is compiled
	// strictly on every call; a library that does not compile is
	// [ErrBadStatusLibrary].
	Library json.RawMessage

	// StatusID is the definition in Library to give. An id the library does not
	// define is [ErrUnknownStatus].
	StatusID string

	// SourceID is who gave it — the member whose line, item or hand the status
	// came from. It names the origin and need not have a sheet in the run.
	SourceID string

	// Source is what gave it, as content names it (a site's status, say). It is
	// the origin's ref and must be a valid ref.
	Source core.Ref

	// ApplicationID is the status's identity, chosen by the caller. THE SAME ID
	// MEANS THE SAME STATUS: giving a member an application id they already hold
	// gives nothing and answers [GiveStatusOutput.AlreadyHeld]. Pick one id per
	// status per member; an id another member holds is refused by admission.
	ApplicationID string

	// WhenGiven is what the status does once, when it is first given, in order:
	// [status.CompileOutput.WhenGiven], passed through unchanged. Each act runs
	// after every condition of the status is on the member's sheet, and only on
	// a fresh give — an [GiveStatusOutput.AlreadyHeld] give runs none of them.
	// The resolver knows a sheet, so it does the heal and hands back the other
	// five (fade_out, words, rounds, relocate, fade_in) to its caller in the
	// same list, marked [WhenGivenDone.ForCaller]. An unknown kind, a heal or
	// rounds amount outside 1 to 1000, or a words or relocate act with no text
	// is [ErrBadAction] before anything is given. The order of the fades is the
	// rules' compiler's to check, not the resolver's.
	WhenGiven []status.WhenGivenAct

	// HoldsNothing is [status.CompileOutput.HoldsNothing]: the status is only its
	// WhenGiven. Library and StatusID must then be empty. Nothing is bound,
	// admitted or delivered; the member is never AlreadyHeld; WhenGiven runs at
	// EVERY giving. ApplicationID still names the giving in refusals, and is
	// never recorded.
	HoldsNothing bool

	// Name is the name players see, as the author wrote it
	// ([status.CompileOutput.Name]). REQUIRED for a status that holds nothing:
	// it names the source of its heal. A status that holds something is named
	// by its library, as it always was, and Name is not read.
	Name string
}

// refusalName names the status in a refusal: its StatusID, or, for a status
// that holds nothing and so has none, its source's id (the site's status id).
func (in *GiveStatusInput) refusalName() string {
	if in.HoldsNothing {
		return in.Source.ID
	}

	return in.StatusID
}

// maxWhenGivenAmount is the largest amount one act may carry, the same bound
// the status words put on it.
const maxWhenGivenAmount = 1000

// WhenGivenDone is one act of a status's when-given list, and what the
// resolver actually did with it: a heal is done, any other act is handed back.
type WhenGivenDone struct {
	// Kind is the act that ran.
	Kind status.WhenGivenKind

	// Amount is what the act asked for: the authored number.
	Amount int

	// Applied is what it actually did: for a heal, the hit points restored after
	// the sheet's own cap, which is less than Amount when the member was nearly
	// whole and zero when they were already at their maximum.
	Applied int

	// HitPointsBefore and HitPointsAfter are the member's current hit points on
	// either side of the act, as the sheet reported them.
	HitPointsBefore int
	HitPointsAfter  int

	// Text is a words act's text and a relocate act's place, as authored; empty
	// for every other kind.
	Text string

	// ForCaller is true for an act the resolver did not do: fade_out, words,
	// rounds, relocate and fade_in. They are the caller's to carry out, in the
	// order of this list. Applied and the hit points are zero for them.
	ForCaller bool
}

// GiveStatusOutcome is what one give produced.
type GiveStatusOutcome struct {
	// AlreadyHeld is true when the member already held the application, and
	// nothing was given.
	AlreadyHeld bool

	// Effects is each condition the status put on the member, coordinator
	// first. Empty when AlreadyHeld.
	Effects []ImposedEffect

	// WhenGiven is the WHOLE list of acts in the author's order: the heals done,
	// the others marked [WhenGivenDone.ForCaller]. Empty when AlreadyHeld, and
	// when the status has none.
	WhenGiven []WhenGivenDone
}

func (GiveStatusOutcome) isOutcome() {}

// GiveStatusOutput is the give's answer and the interaction that produced it.
type GiveStatusOutput struct {
	// AlreadyHeld is true when the member already held this application id: the
	// give was a no-op, not an error, and no sheet changed.
	AlreadyHeld bool

	// Effects is what the status put on the member, already applied.
	Effects []ImposedEffect

	// WhenGiven is the whole list of the status's acts in the author's order:
	// the heals already applied, and every other act marked
	// [WhenGivenDone.ForCaller] for the caller to carry out in that order.
	// Empty when AlreadyHeld.
	WhenGiven []WhenGivenDone

	// Resolved is the interaction's own output. The caller saves its dirty
	// sheets exactly as it saves any other verb's, which is how the status
	// becomes durable on the member's record.
	Resolved *Output
}

// GiveStatus gives one member one status an author wrote, on resolution's own
// bus (ADR-0038).
//
// The status is a data-authored condition definition: it is compiled, bound
// with the member as user and recipient and the source as its origin, admitted
// against every sheet of the run, and delivered — coordinator first, then each
// benefit, each finalized as it lands. Then, on a fresh give only, each
// [GiveStatusInput.WhenGiven] act runs in order: a heal is published as the
// same healing every other source uses, sourced to the status, so the sheet
// caps it at its maximum — the one the status may just have raised — clears
// death saves and marks itself changed. How long it lasts is the definition's
// own maintenance; a status whose lifetime is end_on run_end comes off when
// [Depart] departs its holder.
//
// Refusals, each before anything is published: [ErrNilInput] for a missing
// input or interaction, [ErrBadAction] for a missing member, application id,
// source, a machine already supplied, or an unknown or out-of-range when-given
// act, [ErrBadStatusLibrary],
// [ErrUnknownStatus], and [ErrBadParticipant] for a member not in the run.
//
// A status that holds nothing ([GiveStatusInput.HoldsNothing]) skips the
// library, the binding and the delivery: its acts run at every giving and the
// member is never already holding it.
func GiveStatus(ctx context.Context, in *GiveStatusInput) (*GiveStatusOutput, error) {
	machine, err := newGiveStatus(in)
	if err != nil {
		return nil, err
	}

	interaction := *in.Interaction
	interaction.Machine = machine
	out, err := Resolve(ctx, &interaction)
	if err != nil {
		return nil, err
	}

	outcome, ok := out.Outcome.(GiveStatusOutcome)
	if !ok {
		return nil, fmt.Errorf("%w: giving %q produced %T", ErrBadStep, in.refusalName(), out.Outcome)
	}

	return &GiveStatusOutput{
		AlreadyHeld: outcome.AlreadyHeld, Effects: outcome.Effects, WhenGiven: outcome.WhenGiven, Resolved: out,
	}, nil
}

// giveStatusMachine is one give, as steps over data.
type giveStatusMachine struct {
	in          *GiveStatusInput
	definitions *conditions.CompiledDefinitions
}

// newGiveStatus validates the give and compiles the library before any
// interaction is opened.
func newGiveStatus(in *GiveStatusInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Interaction == nil {
		return nil, fmt.Errorf("%w: a status is given inside an interaction", ErrNilInput)
	}
	if in.Interaction.Machine != nil {
		return nil, fmt.Errorf("%w: giving a status is its own machine", ErrBadAction)
	}
	if strings.TrimSpace(in.Member) == "" {
		return nil, fmt.Errorf("%w: a status is given to nobody", ErrBadAction)
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return nil, fmt.Errorf("%w: status %q has no application id", ErrBadAction, in.refusalName())
	}
	if strings.TrimSpace(in.SourceID) == "" {
		return nil, fmt.Errorf("%w: status %q was given by nobody", ErrBadAction, in.refusalName())
	}
	source := in.Source
	if err := source.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: status %q source: %w", ErrBadAction, in.refusalName(), err)
	}
	if in.HoldsNothing {
		if len(in.Library) != 0 || in.StatusID != "" {
			return nil, fmt.Errorf("%w: a status that holds nothing has no library", ErrBadAction)
		}
		if strings.TrimSpace(in.Name) == "" {
			return nil, fmt.Errorf("%w: a status that holds nothing needs its name", ErrBadAction)
		}
		if len(in.WhenGiven) == 0 {
			return nil, fmt.Errorf("%w: a status that holds nothing and does nothing when given is nothing", ErrBadAction)
		}
	}
	for i, act := range in.WhenGiven {
		switch act.Kind {
		case status.WhenGivenHeal, status.WhenGivenRounds:
			if act.Amount < 1 || act.Amount > maxWhenGivenAmount {
				return nil, fmt.Errorf("%w: status %q when_given[%d]: amount %d is outside 1 to %d", ErrBadAction, in.refusalName(), i, act.Amount, maxWhenGivenAmount)
			}
		case status.WhenGivenWords, status.WhenGivenRelocate:
			if strings.TrimSpace(act.Text) == "" {
				return nil, fmt.Errorf("%w: status %q when_given[%d]: %q needs its text", ErrBadAction, in.refusalName(), i, act.Kind)
			}
		case status.WhenGivenFadeOut, status.WhenGivenFadeIn:
		default:
			return nil, fmt.Errorf("%w: status %q when_given[%d]: %q is not something done when given", ErrBadAction, in.refusalName(), i, act.Kind)
		}
	}
	if in.HoldsNothing {
		return &giveStatusMachine{in: in}, nil
	}
	compiled, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: in.Library})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadStatusLibrary, err)
	}
	if err := conditions.ValidateDefinitionReference(&conditions.ValidateDefinitionReferenceInput{Definitions: compiled.Definitions, DefinitionID: in.StatusID}); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnknownStatus, err)
	}

	return &giveStatusMachine{in: in, definitions: compiled.Definitions}, nil
}

// Start checks the member, answers a repeated give, and otherwise prepares
// the application against the whole cast and delivers it in bus-owned steps.
func (m *giveStatusMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	member := m.in.Member
	if _, ok := cast.Character(member); !ok {
		if _, ok := cast.Monster(member); !ok {
			return nil, fmt.Errorf("%w: %q is not in the run", ErrBadParticipant, member)
		}
	}
	if m.in.HoldsNothing {
		return m.startHoldingNothing(cast, member)
	}
	// Checked BEFORE preparing: admission refuses an application id that is
	// already held, and a repeated give is an answer, not a failure.
	if holdsApplication(cast, member, m.in.ApplicationID) {
		return Done{Outcome: GiveStatusOutcome{AlreadyHeld: true}}, nil
	}
	if cast.applications == nil {
		return nil, fmt.Errorf("%w: giving a status requires an interaction binding", ErrBadStep)
	}
	// A status that heals is refused WHOLE, before anything is given, to anyone
	// ordinary healing refuses — the same rule, so a status cannot revive a
	// defeated monster nor land on a dead character without its heal.
	if err := m.refuseUnhealable(cast, member); err != nil {
		return nil, err
	}

	origin := dnd5eEvents.ConditionOrigin{Ref: m.in.Source, EntityID: m.in.SourceID}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{
		Definitions: m.definitions, DefinitionID: m.in.StatusID,
		UserID: member, RecipientID: member, ApplicationID: m.in.ApplicationID, Origin: origin,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: bind status %q: %w", ErrBadAction, m.in.refusalName(), err)
	}
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{
		ID: m.in.ApplicationID, CoordinatorID: bound.CoordinatorID, Origin: origin,
		Spec: bound.Spec, Existing: applicationParticipants(cast),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: admit status %q: %w", ErrBadAction, m.in.refusalName(), err)
	}
	owner, err := conditions.CreateApplication(&conditions.CreateApplicationInput{Prepared: prepared})
	if err != nil {
		return nil, err
	}
	name := bound.Spec.Name

	deliver := Gather{name: "give status " + name, run: func(ctx context.Context, bus events.EventBus) (Step, error) {
		coordinator, err := cast.entity(bound.CoordinatorID)
		if err != nil {
			return nil, err
		}
		if err := dnd5eEvents.ConditionAppliedTopic.On(bus).Publish(ctx, dnd5eEvents.ConditionAppliedEvent{
			Target: coordinator, Source: dnd5eEvents.ConditionSourceSite, Condition: owner.Condition, ApplicationID: m.in.ApplicationID,
		}); err != nil {
			return nil, fmt.Errorf("give status %q to %q: %w", m.in.refusalName(), member, err)
		}
		effects := []ImposedEffect{statusEffect(name, bound.CoordinatorID, owner.Condition)}
		for index := range bound.Spec.Recipients {
			made, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: index})
			if err != nil {
				return nil, err
			}
			recipientID := made.Candidate.Address.MemberID
			target, err := cast.entity(recipientID)
			if err != nil {
				return nil, err
			}
			delivery := preparedCondition{behavior: made.Condition, name: name}
			if made.Candidate.Shared {
				delivery.applicationID = m.in.ApplicationID
				delivery.memberKey = made.Candidate.Key
			}
			replaced, err := publishCondition(ctx, bus, cast, delivery, target, dnd5eEvents.ConditionSourceSite)
			if err != nil {
				return nil, err
			}
			effects = append(effects, replaced...)
			effects = append(effects, statusEffect(name, recipientID, made.Condition))
		}
		// The acts run LAST, with every part of the status already on the
		// sheet: a heal given alongside a raised maximum heals into it.
		done, err := m.runWhenGiven(ctx, bus, name)
		if err != nil {
			return nil, err
		}
		return Done{Outcome: GiveStatusOutcome{Effects: effects, WhenGiven: done}}, nil
	}}

	if old, exists := prepared.Replacement(); exists {
		return publishRemoval(&ConditionRemoval{Owner: old, Reason: conditions.ConcentrationEndedRecast}, func(ImposedEffect) (Step, error) { return deliver, nil }), nil
	}
	return deliver, nil
}

// refuseUnhealable refuses the give whole, before anything is given, when a
// heal among its acts would be refused by ordinary healing.
func (m *giveStatusMachine) refuseUnhealable(cast *Participants, member string) error {
	for _, act := range m.in.WhenGiven {
		if act.Kind == status.WhenGivenHeal {
			if _, err := healable(cast, member); err != nil {
				return fmt.Errorf("give status %q to %q: %w", m.in.refusalName(), member, err)
			}
			return nil
		}
	}

	return nil
}

// startHoldingNothing gives a status that is only its when-given: nothing is
// bound, admitted or delivered, nothing is recorded so the member is never
// already holding it, and the acts run at every giving.
func (m *giveStatusMachine) startHoldingNothing(cast *Participants, member string) (Step, error) {
	if err := m.refuseUnhealable(cast, member); err != nil {
		return nil, err
	}

	return Gather{name: "give status " + m.in.Name, run: func(ctx context.Context, bus events.EventBus) (Step, error) {
		done, err := m.runWhenGiven(ctx, bus, m.in.Name)
		if err != nil {
			return nil, err
		}

		return Done{Outcome: GiveStatusOutcome{WhenGiven: done}}, nil
	}}, nil
}

// runWhenGiven runs each when-given act on the member, in order, and reports
// what each actually did. A failure is returned as it stands: the interaction
// then fails, hands back no sheet to save, and the status with it is not
// recorded — so a retry is a fresh give, not a second heal.
func (m *giveStatusMachine) runWhenGiven(ctx context.Context, bus events.EventBus, name string) ([]WhenGivenDone, error) {
	var done []WhenGivenDone
	for i, act := range m.in.WhenGiven {
		if act.Kind != status.WhenGivenHeal {
			done = append(done, WhenGivenDone{Kind: act.Kind, Amount: act.Amount, Text: act.Text, ForCaller: true})
			continue
		}
		healed, err := m.heal(ctx, bus, name, act.Amount)
		if err != nil {
			return nil, fmt.Errorf("give status %q to %q: when_given[%d]: %w", m.in.refusalName(), m.in.Member, i, err)
		}
		healed.Kind = act.Kind
		done = append(done, healed)
	}
	return done, nil
}

// heal publishes a fixed heal sourced to the status, the same healing event
// every other heal publishes, and reads back what the sheet actually applied.
func (m *giveStatusMachine) heal(ctx context.Context, bus events.EventBus, name string, amount int) (WhenGivenDone, error) {
	member := m.in.Member
	ref := m.in.Source
	var applied *dnd5eEvents.HealingAppliedEvent
	id, err := dnd5eEvents.HealingAppliedTopic.On(bus).Subscribe(ctx, func(_ context.Context, event dnd5eEvents.HealingAppliedEvent) error {
		if event.TargetID == member {
			applied = &event
		}
		return nil
	})
	if err != nil {
		return WhenGivenDone{}, fmt.Errorf("watch healing applied: %w", err)
	}
	fixed := amount
	calculation := &dnd5eEvents.RollCalculation{
		Components: []dnd5eEvents.RollComponent{{
			Source:   dnd5eEvents.RollSource{Ref: &ref, Name: name, SourceID: m.in.SourceID},
			Modifier: &fixed,
		}},
		Total: amount,
	}
	sourceRef := ref
	publishErr := dnd5eEvents.HealingReceivedTopic.On(bus).Publish(ctx, dnd5eEvents.HealingReceivedEvent{
		TargetID: member, Amount: amount, Calculation: calculation,
		Source: ref.ID, SourceRef: &sourceRef, SourceName: name,
	})
	if err := errors.Join(publishErr, bus.Unsubscribe(ctx, id)); err != nil {
		return WhenGivenDone{}, err
	}
	if applied == nil {
		return WhenGivenDone{}, fmt.Errorf("%w: no sheet applied the heal to %q", ErrBadStep, member)
	}
	return WhenGivenDone{
		Amount: amount, Applied: applied.Applied,
		HitPointsBefore: applied.HPBefore, HitPointsAfter: applied.HPAfter,
	}, nil
}

// holdsApplication reports whether a member carries any part of an
// application — its coordinator or one of its benefits.
func holdsApplication(cast *Participants, memberID, applicationID string) bool {
	for _, condition := range heldConditions(cast, memberID) {
		linked, ok := condition.(interface {
			LinkedApplicationInfo() conditions.LinkedApplicationInfo
		})
		if ok && linked.LinkedApplicationInfo().ID == applicationID {
			return true
		}
	}
	return false
}

// statusEffect is one condition a status put on a member, named by the status.
func statusEffect(name, recipientID string, behavior dnd5eEvents.ConditionBehavior) ImposedEffect {
	address := conditions.ConditionAddressOf(recipientID, behavior)
	ref, _ := core.ParseString(address.ConditionRef)
	return ImposedEffect{
		Kind:        ImposedCondition,
		Ref:         ref,
		Description: name,
		RecipientID: recipientID,
		Address:     address,
		Detail:      conditions.InstanceDetailOf(behavior),
	}
}
