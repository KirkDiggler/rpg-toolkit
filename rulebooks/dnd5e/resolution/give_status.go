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
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

var (
	// ErrUnknownStatus indicates a status id the Game does not have.
	ErrUnknownStatus = errors.New("resolution: status is not in its library")

	// ErrSecondGivingRefused is a chosen giving ([GiveStatusInput.Chosen]) of
	// a status whose own again refuses a second giving, to receivers who
	// every one already hold it. Nothing is given; the error carries the
	// rulebook reader's words ([status.Game.RefusesGiving]), "already
	// rested", say.
	ErrSecondGivingRefused = errors.New("resolution: a second giving of the status is refused")
)

// SecondGivingRefusedError is [ErrSecondGivingRefused] with the words of
// the status that refuses the giving ([status.Game.RefusesGiving]): what a
// host shows the player as they are, read with errors.As and never cut out
// of the error's text. errors.Is matches ErrSecondGivingRefused.
type SecondGivingRefusedError struct {
	// Words is the refusing status's own sentence ("already guided").
	Words string
}

// Error is ErrSecondGivingRefused's text, then the words.
func (e *SecondGivingRefusedError) Error() string {
	return ErrSecondGivingRefused.Error() + ": " + e.Words
}

// Unwrap is ErrSecondGivingRefused.
func (e *SecondGivingRefusedError) Unwrap() error { return ErrSecondGivingRefused }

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

	// Library is the legacy path's authored status library. Every giving is
	// on the statuses path, which refuses it ([ErrBadAction]): an author's
	// statuses come from the world's list in the Game.
	Library json.RawMessage

	// StatusID is the status given, by the game's id. An id the Game does
	// not have is [ErrUnknownStatus]. It is the one field that names the status; Source
	// and From name only what gave it.
	StatusID string

	// SourceID is who gave it — the member whose line, item or hand the status
	// came from. It names the origin. A status kept by its giver requires
	// the giver's sheet; other statuses do not.
	SourceID string

	// Source is what gave it, as content names it (a thing, a spell). On the
	// statuses path it is recorded as the status's origin ([status.FromHole],
	// read by [status.FromOf]) unless From names a site's own. It may be left
	// zero when From is named; a giving on the statuses path that names
	// neither is refused ([ErrBadAction]), because every held status records
	// its origin (rpg-project#1932). A Source that is written must be a
	// valid ref. The legacy path requires it: it names the
	// site's status there ([StatusSourceRef]).
	Source core.Ref

	// ApplicationID is the status's identity, chosen by the caller. THE SAME ID
	// MEANS THE SAME STATUS: giving a member an application id they already hold
	// puts nothing new on them and answers [GiveStatusOutput.AlreadyHeld]; what
	// else it does is [GiveStatusInput.Again]'s. Choose one ID per giving,
	// shared by every receiver in Members. A giver-kept repeat is recognized by
	// the keeper's coordinator, even if the request names different receivers.
	//
	// THE ID NAMES THE GIVING, for a status that deepens (Again
	// [generic.Deepen], exhaustion): an id equal to the link of the copy a
	// member holds is that giving again, answered AlreadyHeld, and changes
	// nothing; any other id is a new giving, which deepens the held copy and
	// is answered [GiveStatusReceiverOutcome.Deepened] at that copy's
	// address. The copy keeps the first giving's id as its link. Nothing
	// remembers a giving: only an id equal to the held copy's link is
	// recognised, so any other id deepens it again, including one that
	// already deepened it once. A retry under the same id as an earlier
	// deepening deepens again (dose-0, dose-1, dose-1, dose-1 reads 1, 2, 3,
	// 4; TestARetryUnderAnIDThatDeepenedOnceDeepensAgain). Whether a caller
	// mints one id per occurrence is rpg-project#2000's call.
	// That is not an answer to each giving's share of a deepened count: ending
	// the first giving's link ends the whole status, and ending a later
	// giving's link takes nothing back (rpg-project#1999 names the gap).
	ApplicationID string

	// Again is what giving the status to a member who already holds this
	// application does: [status.CompileOutput.Again], passed through unchanged.
	// The zero value and [status.AgainRefused] do nothing, publish no giving,
	// and answer [GiveStatusOutput.AlreadyHeld] alone. [status.AgainStartsOver]
	// does every WhenGiven act again and answers [GiveStatusOutput.AlreadyHeld]
	// and [GiveStatusOutput.StartedOver] with the list. A standing giver-kept
	// giving is ignored or started over as a whole, even for one receiver.
	// An unchanged set retains its records and is told given again after
	// the acts. A changed set is remade and counts as given through its
	// applied records. Again is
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
	// rounds amount outside 1 to 1000, or a words act with no text is
	// [ErrBadAction] before anything is given. A relocate act carries no
	// text: its place is the giving's ([GiveStatusInput.Place]). The order of the fades is the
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

	// Game is the game's statuses, built by the host's session: what every
	// participant holds is loaded from it. REQUIRED: a call with none is
	// refused ([ErrNoGame]).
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

	// Place is where a status that relocates its holder when given sets
	// them down: the giving's, never the status's ([status.PlaceHole]), so
	// one world status sets down wherever each giving says. A site's
	// giving names one of its regions, checked there. Empty gives no
	// place; a status that relocates is then refused by the rules with
	// their words ([status.ErrNothingGiven]) before anything is given. A
	// place given to a status that does not relocate is refused the same
	// way, as any value with no hole for it. The legacy path does not
	// read it.
	Place string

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
// caller named a site's own origin, else Source, the content that gave it.
// A giving naming neither is refused before this is read ([newGiveStatus]).
func (in *GiveStatusInput) origin() status.Origin {
	if !in.From.IsZero() {
		return in.From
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

	// Text is a words act's text, as authored, and a relocate act's place,
	// as its giving named it ([GiveStatusInput.Place]); empty for every
	// other kind.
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

	// Deepened is the single receiver's [GiveStatusReceiverOutcome.Deepened].
	Deepened *generic.Deepened

	// Effects lists the delivered coordinator first, then the deliveries
	// (including replacements) in receiver order. A changed-set restart
	// reports only fresh benefits, not the renewed records.
	Effects []ImposedEffect

	// WhenGiven is the WHOLE list of acts in the author's order: the heals done,
	// the others marked [WhenGivenDone.ForCaller]. Empty when AlreadyHeld unless
	// StartedOver, and when the status has none.
	WhenGiven []WhenGivenDone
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
	Address status.Address

	Member      string
	AlreadyHeld bool
	StartedOver bool
	WhenGiven   []WhenGivenDone

	// Deepened is the third answer, beside a first giving and AlreadyHeld:
	// the status deepens (Again [generic.Deepen]), the receiver held a copy
	// under another application, and this giving filled that copy's count
	// rather than putting a copy on. It is the leaf's own report
	// ([generic.Held.Deepens]): the held copy by name and link, its
	// resource, the count before and after, and its Max. At Max it is
	// [generic.Deepened.Unchanged] and nothing changed; one that brought
	// the count to Max is [generic.Deepened.Reached]. Address is then the
	// held copy's, under the first giving's application; AlreadyHeld and
	// StartedOver are false, and WhenGiven is empty, since no copy was
	// taken. The giving is told in Effects as an [ImposedStatusGiven]
	// carrying the same report. Nil for every other answer.
	Deepened *generic.Deepened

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
	// answer (including NotGivenGivingStands in Receivers) tells no giving.
	// A status that holds nothing is never AlreadyHeld. A refusal says
	// nothing.
	AlreadyHeld bool

	// StartedOver is true with AlreadyHeld when the status says a second giving
	// starts over ([GiveStatusInput.Again]): the WhenGiven acts below were done
	// again, so the caller carries out its part again and starts the status's
	// count of rounds over. Always false for a first giving and for a status that
	// holds nothing.
	StartedOver bool

	// Deepened is the single receiver's [GiveStatusReceiverOutcome.Deepened].
	Deepened *generic.Deepened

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
// act, [ErrUnknownStatus], and [ErrBadParticipant] for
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
// skips the library, binding and delivery: its acts run at every giving.
// The member is never already holding it.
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
		Deepened: outcome.Deepened, Effects: outcome.Effects, WhenGiven: outcome.WhenGiven, Resolved: out,
	}, nil
}

// giveStatusMachine is one give, as steps over data.
type giveStatusMachine struct {
	in *GiveStatusInput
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
	// Every held status records its origin (rpg-project#1932): a giving
	// that names neither Source nor From has none to record, and gives
	// nothing rather than a status with no origin.
	if in.Source == (core.Ref{}) && in.From.IsZero() {
		return nil, fmt.Errorf("%w: status %q names nothing that gave it: a giving names its Source or From, its origin",
			ErrBadAction, in.refusalName())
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
		case status.WhenGivenRelocate:
		case status.WhenGivenWords:
			if strings.TrimSpace(act.Text) == "" {
				return nil, fmt.Errorf("%w: status %q when_given[%d]: %q needs its text", ErrBadAction, in.refusalName(), i, act.Kind)
			}
		case status.WhenGivenFadeOut, status.WhenGivenFadeIn:
		default:
			return nil, fmt.Errorf("%w: status %q when_given[%d]: %q is not something done when given", ErrBadAction, in.refusalName(), i, act.Kind)
		}
	}
	return &giveStatusMachine{in: in}, nil // the statuses path's ([giveStatusMachine.statusStart]), which refuses a legacy word
}

// Start checks the member, answers a repeated give, and otherwise prepares
// the application against the whole cast and delivers it in bus-owned steps.
func (m *giveStatusMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	return m.statusStart(cast)
}
