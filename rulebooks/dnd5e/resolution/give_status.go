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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

var (
	// ErrBadStatusLibrary indicates a status library that does not compile:
	// the content an author wrote is wrong, so nothing is given.
	ErrBadStatusLibrary = errors.New("resolution: status library does not compile")

	// ErrUnknownStatus indicates a status id the library does not define.
	ErrUnknownStatus = errors.New("resolution: status is not in its library")

	// ErrSecondGivingRefused is a chosen giving ([GiveStatusInput.Chosen]) of
	// a status whose own again refuses a second giving, to receivers who
	// every one already hold it. Nothing is given; the error carries the
	// rulebook reader's words ([status.Game.RefusesGiving]), "already
	// rested", say.
	ErrSecondGivingRefused = errors.New("resolution: a second giving of the status is refused")
)

// GiveStatusInput gives one authored status to one or more members.
type GiveStatusInput struct {
	// Interaction is the cast, the world and the seams, built exactly as a verb
	// builds them for any other resolution. GiveStatus supplies the machine, so
	// Interaction.Machine must be nil. Every sheet of the run belongs in its
	// Participants: a status is an application, and an application is admitted
	// against everything the run holds.
	Interaction *Input

	// Member is the receiver of an ordinary single-member giving. The
	// receiver holds the benefits; the definition decides whether the giver
	// or receiver holds the coordinator. Set either Member or Members.
	Member string

	// Members lists distinct receivers in giving order. More than one
	// receiver requires a status kept by its giver. All share one application.
	Members []string

	// Library is the authored status library, in the conditions definition
	// library's JSON shape ({parts, benefit_sets, definitions}). It is compiled
	// strictly on every call; a library that does not compile is
	// [ErrBadStatusLibrary].
	Library json.RawMessage

	// StatusID is the status given: on the statuses path the game's id, on the
	// legacy path the definition in Library. An id neither has is
	// [ErrUnknownStatus]. It is the one field that names the status; Source
	// and From name only what gave it.
	StatusID string

	// SourceID is who gave it — the member whose line, item or hand the status
	// came from. It names the origin. A status kept by its giver requires
	// the giver's sheet; other statuses do not.
	SourceID string

	// Source is what gave it, as content names it (a thing, a spell). On the
	// statuses path it is recorded as the status's origin ([status.FromHole],
	// read by [status.FromOf]) unless From names a site's own; it may be left
	// zero, and a giving that names neither records nothing. A Source that is
	// written must be a valid ref. The legacy path requires it: it names the
	// site's status there ([StatusSourceRef]).
	Source core.Ref

	// ApplicationID is the status's identity, chosen by the caller. THE SAME ID
	// MEANS THE SAME STATUS: giving a member an application id they already hold
	// puts nothing new on them and answers [GiveStatusOutput.AlreadyHeld]; what
	// else it does is [GiveStatusInput.Again]'s. Choose one ID per giving,
	// shared by every receiver in Members. A giver-kept repeat is recognized by
	// the keeper's coordinator, even if the request names different receivers.
	ApplicationID string

	// Again is what giving the status to a member who already holds this
	// application does: [status.CompileOutput.Again], passed through unchanged.
	// The zero value and [status.AgainRefused] do nothing, publish no giving,
	// and answer [GiveStatusOutput.AlreadyHeld] alone. [status.AgainStartsOver]
	// does every WhenGiven act again and answers [GiveStatusOutput.AlreadyHeld]
	// and [GiveStatusOutput.StartedOver] with the list. A standing giver-kept
	// giving is ignored or started over as a whole, even for one receiver.
	// An unchanged set retains its records and publishes one
	// [dnd5eEvents.ConditionGivenEvent] per receiver after the acts. A changed
	// set is remade and counts as given through its applied records. Again is
	// not read for a status that holds nothing.
	Again status.Again

	// WhenGiven is what the status does when it is given, in order:
	// [status.CompileOutput.WhenGiven], passed through unchanged. Each act runs
	// after every condition of the status is on the member's sheet. It runs at a
	// first giving and, when [GiveStatusInput.Again] is [status.AgainStartsOver],
	// at a second; an [GiveStatusOutput.AlreadyHeld] give that is not started
	// over runs none of them.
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

	// Game is the game's statuses, built by the host's session. With it and
	// no condition held, the call is on the statuses path ([callOnStatuses]);
	// otherwise it runs legacy and held statuses are carried untouched.
	Game *status.Game

	// From is what gave the status when it is a site's own and no content
	// ref names it: a line's owner, the prop or the creature it was said to
	// ([status.OriginOfProp], [status.OriginOfMember]), or the game table
	// whose play gave it ([status.OriginOfTable]). On the statuses path it
	// is recorded as the status's origin ([status.FromHole]) in place of
	// Source; zero records Source, or nothing when Source is zero too. A
	// From the rules cannot read
	// ([status.Origin.Check]) is [ErrBadAction] before anything is given.
	// The legacy path does not read it.
	From status.Origin

	// Chosen is true when a player chose this giving: a thing used, an
	// ability or a cast, never a line.
	// On the statuses path a chosen giving asks the rules, before anything
	// is given, whether a second giving is refused to each receiver
	// ([status.Game.RefusesGiving]): when every receiver would refuse it,
	// the giving is [ErrSecondGivingRefused] in the reader's words; when
	// only some would, those are answered AlreadyHeld and given nothing,
	// and the rest are given it. A giving nobody chose (a line, a state's
	// status, a grant) leaves it false: it is never refused, and a
	// receiver who holds a refused status, whoever gave it, is answered
	// AlreadyHeld and given nothing, silently. The legacy path does not
	// read it.
	Chosen bool
}

// origin is what the giving records the status came from: From when the
// caller named a site's own origin, else Source, the content that gave it,
// else nothing (the zero Origin, which records none).
func (in *GiveStatusInput) origin() status.Origin {
	if !in.From.IsZero() {
		return in.From
	}
	if in.Source == (core.Ref{}) {
		return status.Origin{}
	}
	source := in.Source
	return status.OriginOfRef(&source)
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
	// Receivers is the ordered answer for Member or Members. With several receivers,
	// the single-receiver fields AlreadyHeld, StartedOver and WhenGiven are
	// not populated; Effects still carries the whole interaction's delivery.
	Receivers []GiveStatusReceiverOutcome

	// AlreadyHeld is true when the member already held the application: nothing
	// new was put on them. It is true of a second giving that started over too.
	AlreadyHeld bool

	// StartedOver is true with AlreadyHeld when the status says a second giving
	// starts over: its WhenGiven acts were done again, and the caller does its
	// part again and starts the status's count of rounds over. Always false for
	// a first giving and for a status that holds nothing.
	StartedOver bool

	// Effects lists the delivered coordinator first, then the deliveries
	// (including replacements) in receiver order. A changed-set restart
	// reports only fresh benefits, not the renewed records.
	Effects []ImposedEffect

	// WhenGiven is the WHOLE list of acts in the author's order: the heals done,
	// the others marked [WhenGivenDone.ForCaller]. Empty when AlreadyHeld unless
	// StartedOver, and when the status has none.
	WhenGiven []WhenGivenDone

	// restartedBy and renewed distinguish the mechanics of remaking a
	// giving from an ending that should be reported to the host.
	restartedBy string
	renewed     []dnd5eEvents.ConditionAddress
}

func (GiveStatusOutcome) isOutcome() {}

// GiveStatusReceiverOutcome reports one requested member's answer and acts.
// Effects are on the giving, with each effect naming its own recipient.
type GiveStatusReceiverOutcome struct {
	// Address is the record a telling names for this receiver, as held after
	// the give. For a status kept by its giver it is the receiver's benefit
	// (the recipient record), even when the receiver is the giver. For an
	// ordinary status it is the receiver's coordinator, whose source is the
	// application ID, so its giving and ending still name the same record.
	// It is zero for NotGivenGivingStands or a status that holds nothing.
	Address dnd5eEvents.ConditionAddress

	Member      string
	AlreadyHeld bool
	StartedOver bool
	WhenGiven   []WhenGivenDone

	// NotGivenGivingStands means the receiver does not hold the status and
	// was not given it because the keeper's giving stands under again: ignored.
	NotGivenGivingStands bool
}

// GiveStatusOutput is the give's answer and the interaction that produced it.
type GiveStatusOutput struct {
	// Receivers reports one answer for Member or one per Members entry, in
	// request order. A caller telling the giving reads each answer's Address
	// here, not from Effects: an address can stand without a fresh delivery.
	// For a status kept by its giver, read these answers even
	// for one receiver: false AlreadyHeld, false StartedOver and nil WhenGiven
	// with NotGivenGivingStands means not given, not a fresh delivery.
	Receivers []GiveStatusReceiverOutcome

	// AlreadyHeld is true when the single receiver already held this
	// application ID. The keeper's coordinator is not receipt. An ignored
	// answer (including NotGivenGivingStands in Receivers) publishes no giving.
	// With StartedOver and no new attachment, the giving is said after its acts
	// via [dnd5eEvents.ConditionGivenEvent]. First and remade attachments use
	// [dnd5eEvents.ConditionAppliedEvent] instead. A status that holds nothing
	// is never AlreadyHeld and says its giving through ConditionGivenEvent
	// after its acts every time. A refusal says nothing.
	AlreadyHeld bool

	// StartedOver is true with AlreadyHeld when the status says a second giving
	// starts over ([GiveStatusInput.Again]): the WhenGiven acts below were done
	// again, so the caller carries out its part again and starts the status's
	// count of rounds over. Always false for a first giving and for a status that
	// holds nothing.
	StartedOver bool

	// Effects lists the applied coordinator and each receiver's deliveries
	// (and any replacements), with their recipient IDs. A changed-set restart
	// reports only fresh benefits, not the renewed records.
	Effects []ImposedEffect

	// WhenGiven is the whole list of the status's acts in the author's order:
	// the heals already applied, and every other act marked
	// [WhenGivenDone.ForCaller] for the caller to carry out in that order.
	// Empty when AlreadyHeld unless StartedOver.
	WhenGiven []WhenGivenDone

	// Resolved is the interaction's own output. The caller saves its dirty
	// sheets exactly as it saves any other verb's, which is how the status
	// becomes durable on the member's record.
	Resolved *Output
}

// GiveStatus gives an authored status on resolution's own bus (ADR-0038).
//
// The status is compiled and bound with the giver as its user, each member as
// a recipient, and the source as its origin. It is admitted against every
// sheet of the run and delivered — one coordinator first, then each benefit,
// finalized as it lands. Then, on a fresh give or a second give
// that starts over ([GiveStatusInput.Again]), each [GiveStatusInput.WhenGiven] act runs in order: a heal is published as the
// same healing every other source uses, sourced to the status, so the sheet
// caps it at its maximum — the one the status may just have raised — clears
// death saves and marks itself changed. How long it lasts is the definition's
// own maintenance; a status whose lifetime is end_on run_end comes off when
// [Depart] departs its holder.
//
// Refusals, each before anything is published: [ErrNilInput] for a missing
// input or interaction, [ErrBadAction] for a missing member, application id,
// source, a machine already supplied, or an unknown or out-of-range when-given
// act, [ErrBadStatusLibrary], [ErrUnknownStatus], and [ErrBadParticipant] for
// a member not in the run. A giver-kept status whose giver has no sheet wraps
// both [ErrNoStatusKeeperSheet] and [ErrBadAction].
//
// A member who already holds the application is answered, not refused: a status
// that says a second giving starts over does its WhenGiven again and answers
// [GiveStatusOutput.StartedOver], and any other answers
// [GiveStatusOutput.AlreadyHeld] alone. A status that heals is refused whole at
// either giving to a member ordinary healing refuses.
//
// Several receivers require a status kept by its giver. They are admitted
// together before replacement, delivery, or any acts. A same-ID giver-kept
// repeat follows Again for the standing giving, even for one receiver;
// ignored newcomers are not given it.
// When a changed set starts over, dropped benefits end, retained receivers
// get StartedOver, and newcomers are given fresh benefits. An error hands
// back no sheets to save.
//
// A single-member status that holds nothing ([GiveStatusInput.HoldsNothing])
// skips the library, binding and delivery: its acts run at every giving,
// then it publishes a [dnd5eEvents.ConditionGivenEvent]. The member is never
// already holding it.
func GiveStatus(ctx context.Context, in *GiveStatusInput) (*GiveStatusOutput, error) {
	machine, err := newGiveStatus(in)
	if err != nil {
		return nil, err
	}

	interaction := *in.Interaction
	interaction.Machine = machine
	if interaction.Game == nil {
		interaction.Game = in.Game
	}
	out, err := Resolve(ctx, &interaction)
	if err != nil {
		return nil, err
	}

	outcome, ok := out.Outcome.(GiveStatusOutcome)
	if !ok {
		return nil, fmt.Errorf("%w: giving %q produced %T", ErrBadStep, in.refusalName(), out.Outcome)
	}

	return &GiveStatusOutput{
		Receivers: outcome.Receivers, AlreadyHeld: outcome.AlreadyHeld, StartedOver: outcome.StartedOver,
		Effects: outcome.Effects, WhenGiven: outcome.WhenGiven, Resolved: out,
	}, nil
}

// projectSingleReceiver preserves legacy fields without flattening away a
// giver-kept answer. The ordinary path still produces the legacy fields first.
func (out *GiveStatusOutcome) projectSingleReceiver(member string) {
	if len(out.Receivers) == 0 {
		out.Receivers = []GiveStatusReceiverOutcome{{
			Member: member, AlreadyHeld: out.AlreadyHeld, StartedOver: out.StartedOver, WhenGiven: out.WhenGiven,
		}}
		return
	}
	answer := out.Receivers[0]
	out.AlreadyHeld, out.StartedOver, out.WhenGiven = answer.AlreadyHeld, answer.StartedOver, answer.WhenGiven
}

// giveStatusMachine is one give, as steps over data.
type giveStatusMachine struct {
	in          *GiveStatusInput
	definitions *conditions.CompiledDefinitions
	receiptRole conditions.LinkedRole
	// linked is whether the statuses path fills the giving's link into
	// the status it gives ([giveStatusMachine.readsLink]).
	linked bool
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
	if in.Game != nil && in.Interaction.Game != nil && in.Game != in.Interaction.Game {
		return nil, fmt.Errorf("%w: a giving names two games", ErrBadAction)
	}
	if in.Interaction.Machine != nil {
		return nil, fmt.Errorf("%w: giving a status is its own machine", ErrBadAction)
	}
	in, err := statusReceivers(in)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return nil, fmt.Errorf("%w: status %q has no application id", ErrBadAction, in.refusalName())
	}
	if strings.TrimSpace(in.SourceID) == "" {
		return nil, fmt.Errorf("%w: status %q was given by nobody", ErrBadAction, in.refusalName())
	}
	legacy := in.HoldsNothing || len(in.Library) > 0
	if source := in.Source; legacy || source != (core.Ref{}) {
		if err := source.IsValid(); err != nil {
			return nil, fmt.Errorf("%w: status %q source: %w", ErrBadAction, in.refusalName(), err)
		}
	}
	if !in.From.IsZero() {
		if err := in.From.Check(); err != nil {
			return nil, fmt.Errorf("%w: status %q from: %w", ErrBadAction, in.refusalName(), err)
		}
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
	if in.HoldsNothing || len(in.Library) == 0 {
		return &giveStatusMachine{in: in}, nil // no library: the statuses path's ([giveStatusMachine.statusStart])
	}
	compiled, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: in.Library})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrBadStatusLibrary, err)
	}
	if err := conditions.ValidateDefinitionReference(&conditions.ValidateDefinitionReferenceInput{Definitions: compiled.Definitions, DefinitionID: in.StatusID}); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnknownStatus, err)
	}

	// A bound coordinator ID cannot distinguish the two authored roles on a
	// self-give. Read the role once from the already validated library, not
	// from the shape of a stored address or the receiver's relation to the giver.
	var library conditions.DefinitionLibrary
	if err := json.Unmarshal(in.Library, &library); err != nil {
		return nil, fmt.Errorf("%w: read status coordinator role: %w", ErrBadStatusLibrary, err)
	}
	role := conditions.LinkedCoordinator
	if library.Definitions[in.StatusID].Coordinator == conditions.DefinitionUser {
		role = conditions.LinkedRecipient
	}
	return &giveStatusMachine{in: in, definitions: compiled.Definitions, receiptRole: role}, nil
}

// Start checks the member, answers a repeated give, and otherwise prepares
// the application against the whole cast and delivers it in bus-owned steps.
func (m *giveStatusMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	if callShape(cast) == shapeStatuses || (m.definitions == nil && !m.in.HoldsNothing) {
		return m.statusStart(cast)
	}
	if len(m.in.Members) > 1 {
		return m.startGroup(cast)
	}
	member := m.in.Member
	if err := admitStatusReceiver(cast, member); err != nil {
		return nil, err
	}
	if m.in.HoldsNothing {
		return m.startHoldingNothing(cast, member)
	}
	if standing := standingStatusGiving(cast, m.in.SourceID, m.in.ApplicationID); standing != nil {
		// With different giver and receiver IDs, binding tells us which role
		// keeps it. In self-use both roles bind to the giver; a coordinator
		// with another live receiver can only be giver-kept. If the giver is
		// the sole receiver, both roles have the ordinary unchanged-set answer.
		if member != m.in.SourceID || hasOtherLiveReceiver(standing, member) {
			origin, bound, err := m.bind(cast, member)
			if err != nil {
				return nil, err
			}
			if bound.CoordinatorID == m.in.SourceID {
				return m.startKeptGiving(cast, origin, bound, []string{member}, standing)
			}
		}
	}
	// Checked BEFORE preparing: admission refuses an application id that is
	// already held, and a repeated give is an answer, not a failure.
	if holdsApplication(cast, member, m.in.ApplicationID) {
		if m.in.Again == status.AgainStartsOver {
			return m.startOver(cast, member)
		}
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

	origin, bound, err := m.bind(cast, member)
	if err != nil {
		return nil, err
	}
	return m.deliverApplication(cast, origin, bound, nil, func(ctx context.Context, bus events.EventBus, effects []ImposedEffect) (Step, error) {
		done, err := m.runWhenGiven(ctx, bus, bound.Spec.Name, member)
		if err != nil {
			return nil, err
		}
		return Done{Outcome: GiveStatusOutcome{Effects: effects, WhenGiven: done}}, nil
	})
}

// deliverApplication prepares the whole application before creating any step
// that replaces or delivers it. The continuation runs after all benefits land.
func (m *giveStatusMachine) deliverApplication(
	cast *Participants, origin dnd5eEvents.ConditionOrigin, bound *conditions.BindDefinitionOutput,
	restart *conditions.LinkedApplicationInfo, finish func(context.Context, events.EventBus, []ImposedEffect) (Step, error),
) (Step, error) {
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{
		ID: m.in.ApplicationID, CoordinatorID: bound.CoordinatorID, Origin: origin,
		Spec: bound.Spec, Existing: statusAdmission(cast, restart),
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
			if m.in.Member != "" {
				return nil, fmt.Errorf("give status %q to %q: %w", m.in.refusalName(), m.in.Member, err)
			}
			return nil, fmt.Errorf("give status %q to %q: %w", m.in.refusalName(), m.in.Members, err)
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
		return finish(ctx, bus, effects)
	}}

	var next Step = deliver
	if old, exists := prepared.Replacement(); exists {
		next = statusRemovalBefore(cast, old, conditions.ConcentrationEndedRecast, next)
	}
	if restart != nil {
		next = statusRemovalBefore(cast, restart.Owner, statusRestarted, next)
	}
	return next, nil
}

func statusRemovalBefore(cast *Participants, owner dnd5eEvents.ConditionAddress, reason string, next Step) Gather {
	return publishRemoval(cast, &ConditionRemoval{Owner: owner, Reason: reason}, func(ImposedEffect) (Step, error) { return next, nil })
}

// bind binds the status to the giver as its user and to the member as its
// recipient, with the source as its origin. It reads only the library: nothing
// is admitted.
//
// # Who keeps it is read from the definition
//
// The definition's coordinator role is the whole answer, and binding already
// gives it: a coordinator that is the USER is the giver, and one that is the
// RECIPIENT is the member. So a status its author marked as kept by its giver
// has its own record put on the giver, and every other status is bound as it
// always was, because the user is never read for it. [GiveStatusInput] carries
// no word about it.
//
// A kept status is refused whole, before anything is admitted or given, when
// its giver is not a member of the cast with a sheet: the record needs a sheet
// to sit on, and the member's is not a substitute for it.
func (m *giveStatusMachine) bind(cast *Participants, member string) (dnd5eEvents.ConditionOrigin, *conditions.BindDefinitionOutput, error) {
	origin := dnd5eEvents.ConditionOrigin{Ref: m.in.Source, EntityID: m.in.SourceID}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{
		Definitions: m.definitions, DefinitionID: m.in.StatusID,
		UserID: m.in.SourceID, RecipientID: member, ApplicationID: m.in.ApplicationID, Origin: origin,
	})
	if err != nil {
		return origin, nil, fmt.Errorf("%w: bind status %q: %w", ErrBadAction, m.in.refusalName(), err)
	}
	if bound.CoordinatorID != member {
		if _, ok := cast.Character(bound.CoordinatorID); !ok {
			if _, ok := cast.Monster(bound.CoordinatorID); !ok {
				// Keep the full sentence while older callers still match it.
				return origin, nil, fmt.Errorf("%w: status %q is kept up by its giver %q, who has %w",
					ErrBadAction, m.in.refusalName(), bound.CoordinatorID, ErrNoStatusKeeperSheet)
			}
		}
	}

	return origin, bound, nil
}

// startOver is a second giving of a status that says it starts over, to a
// member who already holds the application: nothing is bound to the sheet,
// admitted or delivered, so the member still holds the one status, and every
// when-given act is done again by [giveStatusMachine.runWhenGiven], the code a
// first giving uses. A status that heals is refused whole, before anything is
// done, to a member ordinary healing refuses, by the same
// [giveStatusMachine.refuseUnhealable].
func (m *giveStatusMachine) startOver(cast *Participants, member string) (Step, error) {
	if err := m.refuseUnhealable(cast, member); err != nil {
		return nil, err
	}
	_, bound, err := m.bind(cast, member)
	if err != nil {
		return nil, err
	}
	name := bound.Spec.Name

	return Gather{name: "give status " + name + " again", run: func(ctx context.Context, bus events.EventBus) (Step, error) {
		done, err := m.runWhenGiven(ctx, bus, name, member)
		if err != nil {
			return nil, err
		}

		if err := m.sayGivingWithoutAttachment(ctx, bus, member); err != nil {
			return nil, err
		}
		return Done{Outcome: GiveStatusOutcome{AlreadyHeld: true, StartedOver: true, WhenGiven: done}}, nil
	}}, nil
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
		done, err := m.runWhenGiven(ctx, bus, m.in.Name, member)
		if err != nil {
			return nil, err
		}

		if err := m.sayGivingWithoutAttachment(ctx, bus, member); err != nil {
			return nil, err
		}
		return Done{Outcome: GiveStatusOutcome{WhenGiven: done}}, nil
	}}, nil
}

// sayGivingWithoutAttachment is called only after the giving's acts succeed.
// Match the rules' reading of a recipient's applied record: a site status's
// origin ID, otherwise its linked carrier's ref ID. A status that holds
// nothing has no such record, so its source names it directly.
func (m *giveStatusMachine) sayGivingWithoutAttachment(ctx context.Context, bus events.EventBus, member string) error {
	source := m.in.Source
	id := source.ID
	if !m.in.HoldsNothing && source != StatusSourceRef(source.ID) {
		id = refs.Conditions.LinkedEffects().ID
	}
	if err := dnd5eEvents.ConditionGivenTopic.On(bus).Publish(ctx, dnd5eEvents.ConditionGivenEvent{
		MemberID: member, ConditionID: id,
	}); err != nil {
		return fmt.Errorf("announce giving %q to %q: %w", id, member, err)
	}
	return nil
}

// runWhenGiven runs each when-given act on the member, in order, and reports
// what each actually did. A failure is returned as it stands: the interaction
// then fails and hands back no sheet to save, so neither a first giving's
// status nor a second giving's heal is recorded — a retry gives again from the
// record it started with, never on top of a half-done one.
func (m *giveStatusMachine) runWhenGiven(ctx context.Context, bus events.EventBus, name, member string) ([]WhenGivenDone, error) {
	var done []WhenGivenDone
	for i, act := range m.in.WhenGiven {
		if act.Kind != status.WhenGivenHeal {
			done = append(done, WhenGivenDone{Kind: act.Kind, Amount: act.Amount, Text: act.Text, ForCaller: true})
			continue
		}
		healed, err := healMember(ctx, bus, m.in.Source, name, m.in.SourceID, member, act.Amount)
		if err != nil {
			return nil, fmt.Errorf("give status %q to %q: when_given[%d]: %w", m.in.refusalName(), member, i, err)
		}
		healed.Kind = act.Kind
		done = append(done, healed)
	}
	return done, nil
}

// holdsApplication reports whether a member carries any part of an
// application — its coordinator or one of its benefits.
func holdsApplication(cast *Participants, memberID, applicationID string) bool {
	return holdsApplicationRole(cast, memberID, applicationID, "")
}

// holdsApplicationRole distinguishes receipt from coordination: a keeper
// does not receive a group giving merely by holding its coordinator.
func holdsApplicationRole(cast *Participants, memberID, applicationID string, role conditions.LinkedRole) bool {
	for _, condition := range heldConditions(cast, memberID) {
		linked, ok := condition.(interface {
			LinkedApplicationInfo() conditions.LinkedApplicationInfo
		})
		if ok {
			info := linked.LinkedApplicationInfo()
			if info.ID == applicationID && (role == "" || info.Role == role) {
				return true
			}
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
