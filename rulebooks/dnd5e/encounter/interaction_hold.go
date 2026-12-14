// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/selection"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// interaction_hold.go is THE DOOR A REPLY TO A LINE COMES THROUGH
// ([Encounter.Speak], [Encounter.ChooseOption], [Encounter.Reserve]), the
// offer of a line ([OfferedOption]) and the stale reply refused.
//
// # The offer and the stale reply
//
// A line said to a creature is offered with the revision of what that
// creature has noted about the asker ([Encounter.noteRevision],
// rpg-project#1365), and a reply that carries an older one is REFUSED
// ([ErrStaleOption]) before anything is charged or rolled, and never re-read
// against what the creature has noted now: a reply is judged on the offer it
// answers. A reply that carries NO revision is judged as things are now
// ([SpeakInput.Revision]); a line said to a prop carries none and is never
// revision-checked.
//
// # The doors agree
//
// Speak, [Encounter.ChooseOption] and [Encounter.Reserve] ask ONE door
// ([Encounter.replyDoor]): placement, the line, the revision, witnessing and
// reach. A line with any requirement unmet is absent, never offered: the
// door cannot confirm a gated line exists (the probe law).

// OfferedOption is one line offered to one speaker: the option and the
// revision a reply to it sends back.
type OfferedOption struct {
	Option

	// Revision is what a reply to this line sends back: for a line said to a
	// creature, the revision of what that creature has noted about the asker
	// ([Encounter.noteRevision], rpg-project#1365), never zero; zero for a
	// line said to a prop.
	Revision uint64
}

// hasUnmet reports whether a judged row carries any Unmet requirement: a
// line not offered.
func hasUnmet(row selection.Row) bool {
	return slices.ContainsFunc(row.Requirements, func(r selection.Requirement) bool { return r.Verdict == selection.Unmet })
}

// lineDoor is THE ONE DOOR a reply to an offered line comes through
// ([Encounter.Speak], [Encounter.ChooseOption], [Encounter.Reserve]), in
// this order: the line is on the target and every requirement is Met
// ([ErrNoOption] otherwise, so the door cannot confirm a gated line
// exists); and a line said to a creature carries what that creature has
// noted about the asker now ([ErrStaleOption]).
func (e *Encounter) lineDoor(actor, other MemberID, options []Option, id string, revision uint64, has []HasKey) (Option, error) {
	evaluation, err := e.evaluateOptionsHaving(actor, other, options, has)
	if err != nil {
		return Option{}, err
	}
	inspection, err := evaluation.Inspect()
	if err != nil {
		return Option{}, fmt.Errorf("inspect options: %w", err)
	}
	i := slices.IndexFunc(inspection.Rows, func(r selection.Row) bool { return r.ID == id })
	if i < 0 || hasUnmet(inspection.Rows[i]) {
		return Option{}, fmt.Errorf("%q is not a line this speaker is offered: %w", id, ErrNoOption)
	}
	if other != "" && revision != 0 {
		// A LINE SAID TO A CREATURE is offered at what that creature has
		// noted about the asker ([Encounter.noteRevision]; rpg-project#1365).
		// A reply that carries none is judged as things are now
		// ([SpeakInput.Revision]).
		if want := e.noteRevision(other, actor); revision != want {
			return Option{}, fmt.Errorf(
				"line %q was offered when what %q had noted about the speaker was at %d, which is at %d: %w",
				id, other, revision, want, ErrStaleOption)
		}
	}
	choice, err := selection.Choose(&selection.ChooseInput{Evaluation: evaluation, ID: id})
	if errors.Is(err, selection.ErrUnknownID) {
		return Option{}, fmt.Errorf("%q is not a line this speaker is offered: %w", id, ErrNoOption)
	}
	if err != nil {
		return Option{}, fmt.Errorf("choose option %q: %w", id, err)
	}

	return options[choice.Index], nil
}

// lineSite answers the lines said at one creature or prop for one speaker,
// with the doors every verb asks before a line: exactly one of target and
// prop, the encounter open, and the actor a member. A creature target must
// be another member; the actor must be able to speak, the target must not be
// down, and the target must be able to speak, checked in that order. A prop
// need only be shown to the actor (the probe law), with the cells it stands
// on (nil for one the actor carries).
func (e *Encounter) lineSite(verb string, actor, target MemberID, prop PropID) ([]Option, []spatial.Position, error) {
	if actor == "" {
		return nil, nil, fmt.Errorf("%s: no actor: %w", verb, ErrNoMember)
	}
	if (target == "") == (prop == "") {
		return nil, nil, fmt.Errorf("%s: a line is said to exactly one creature or prop: %w", verb, ErrNoMember)
	}
	if e.outcome != nil {
		return nil, nil, fmt.Errorf("%s: %w", verb, ErrClosed)
	}
	if _, ok := e.members[actor]; !ok {
		return nil, nil, fmt.Errorf("%s: actor %q: %w", verb, actor, ErrNotMember)
	}
	if prop != "" {
		options, cells, err := e.speakableProp(actor, prop)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", verb, err)
		}
		return options, cells, nil
	}
	t, ok := e.members[target]
	if !ok {
		return nil, nil, fmt.Errorf("%s: target %q: %w", verb, target, ErrNotMember)
	}
	// Talking to yourself is not a shenanigan, it is a caller defect — and it
	// would land a deed naming its own holder, which no mind can read as
	// anything.
	if actor == target {
		return nil, nil, fmt.Errorf("%s: actor %q cannot address itself: %w", verb, actor, ErrNotMember)
	}
	speaker, err := e.sheetOf(actor)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", verb, err)
	}
	if len(speaker.CannotSpeak) != 0 {
		return nil, nil, fmt.Errorf("%s %q: %w", verb, actor, &CannotSpeakError{Member: actor, HeldBy: speaker.CannotSpeak})
	}
	// A DOWN CREATURE ANSWERS NOTHING (rpg-project#718). It still carries its
	// lines — a fallen leader's faction lines are on it like every member's —
	// so without this door the body would "yield", learn the fact, and hold
	// the deed. Refused before anything is written.
	down, err := e.isDown(target)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", verb, err)
	}
	if down {
		return nil, nil, fmt.Errorf("%s: %q is down and cannot answer: %w", verb, target, ErrMemberDown)
	}
	listener, err := e.sheetOf(target)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", verb, err)
	}
	if len(listener.CannotSpeak) != 0 {
		return nil, nil, fmt.Errorf("%s: %w", verb, &CannotAnswerError{Target: target, HeldBy: listener.CannotSpeak})
	}
	return t.Options, nil, nil
}

// lineReply is one reply to an offered line, as every door reads it.
type lineReply struct {
	actor    MemberID
	target   MemberID
	prop     PropID
	optionID string
	revision uint64
	reach    int

	// has is the [TriggerHas] keys the speaker meets, told by the host for this
	// call ([SpeakInput.Has]); a landing reads the ones told now.
	has []HasKey

	// landed is the roll window's record this reply is the verdict of
	// (rollscene.go), nil for a reply made now. A landed reply is judged in
	// the scene the record holds: reach and sight are not asked again, and
	// the audience it returns is the recorded one.
	landed *rollWindowRecord
}

// replied is what [Encounter.replyDoor] admitted: the line, and where the
// actor stands with who witnesses them there.
type replied struct {
	option    Option
	where     spatial.Position
	witnesses []MemberID
}

// replyDoor is THE ONE DOOR a reply to a line comes through — [Encounter.Speak],
// [Encounter.ChooseOption] and [Encounter.Reserve] — so none of them can
// disagree. In order: the site ([Encounter.lineSite]) → a line named
// ([ErrNoOption]) → the actor placed ([ErrBadPlacement]) → the line door
// ([Encounter.lineDoor]: offered, current revision) → the actor can act if
// the option rolls a check ([ErrCannotAct]) → a creature target witnesses
// the actor ([ErrUnwitnessed]) → reach, LAST of the doors
// (rpg-project#753, R4), in [Encounter.Hold]'s order: only a target this
// speaker is shown and that witnesses them is measured, so a hidden thing far
// off still answers "no such thing" and never "out of range"
// ([ErrOutOfRange]).
//
// THE CALLER HAS ALREADY SHOWN THE ACTOR (sneaking R7): the witnesses are
// asked as Speak asks them, with the speaker's sneaking ended.
//
// A LANDED REPLY ([lineReply.landed]) skips the witness and reach doors, which
// the roll window's record answered when it was written.
func (e *Encounter) replyDoor(verb string, in lineReply) (replied, error) {
	options, propCells, err := e.lineSite(verb, in.actor, in.target, in.prop)
	if err != nil {
		return replied{}, err
	}
	if in.optionID == "" {
		return replied{}, fmt.Errorf("%s: no line named: %w", verb, ErrNoOption)
	}
	var where spatial.Position
	var witnesses []MemberID
	if in.landed != nil {
		scene := in.landed.scene.live(e)
		where, witnesses = scene.where, scene.witnesses
	} else if where, witnesses, err = e.audienceOf(in.actor); err != nil {
		return replied{}, fmt.Errorf("%s: %w", verb, err)
	}
	option, err := e.lineDoor(in.actor, in.target, options, in.optionID, in.revision, in.has)
	if err != nil {
		return replied{}, fmt.Errorf("%s: %w", verb, err)
	}
	if option.Checked() {
		if err := e.refuseCannotAct(verb, in.actor); err != nil {
			return replied{}, err
		}
	}
	if in.landed == nil {
		// A LINE BEING WEIGHED IS REFUSED where it is not offered
		// ([Encounter.weighedBy], the offer's own rule), after the line door
		// so a line never offered still answers [ErrNoOption].
		if by, weighed := e.weighedBy(in.actor, in.target, in.prop, option); weighed {
			return replied{}, e.weighedRefusal(verb, by, in.optionID)
		}
	}
	if in.landed != nil {
		// THE SCENE WAS READ WHEN THE ROLL WAS MADE: reach and sight passed
		// then, and are the record's to answer, never asked of where
		// everyone stands now.
		return replied{option: option, where: where, witnesses: witnesses}, nil
	}
	if in.target != "" && !slices.Contains(witnesses, in.target) {
		return replied{}, fmt.Errorf("%s: target %q cannot see the actor: %w", verb, in.target, ErrUnwitnessed)
	}
	// A WHISPER IS SAID FROM BESIDE (rpg-project#933, R10): a whispered line
	// is admitted only from a cell adjacent to the creature it is said to,
	// whatever reach the host measures speech within (zero is adjacent).
	reach := option.SaidWithin(in.reach)
	if in.target != "" {
		err = e.refuseOutOfReach(verb, in.actor, in.target, reach)
	} else {
		err = e.refusePropOutOfReach(verb, where, in.prop, propCells, reach)
	}
	if err != nil {
		return replied{}, err
	}

	return replied{option: option, where: where, witnesses: witnesses}, nil
}

// asShown runs a read as though the actor had spoken — sneaking ended, as
// [Encounter.Speak] ends it before it asks the audience (sneaking R7) — and
// puts the mode back afterwards whatever happened: a door asked ahead of the
// line, or about a line waiting on its roll, has not shown anybody.
func (e *Encounter) asShown(actor MemberID, read func() error) error {
	m, ok := e.members[actor]
	if !ok || !m.Sneaking {
		return read()
	}
	verdicts := copySneakVerdicts(e.sneakVerdicts)
	e.endSneaking(actor)
	err := read()
	m.Sneaking = true
	e.sneakVerdicts = verdicts
	return err
}

// ChooseOptionInput names a reply to an offered line: who, to which creature
// or prop, which line, the revision it was offered at, and the reach the
// host measures speech within.
type ChooseOptionInput struct {
	// Actor is the speaker. REQUIRED, a member.
	Actor MemberID

	// Target is the creature the line is said to; EXACTLY ONE of Target and
	// Prop.
	Target MemberID

	// Prop is the prop the line is said to.
	Prop PropID

	// OptionID names the line. REQUIRED.
	OptionID string

	// Revision is the [OfferedOption.Revision] the line was offered at; see
	// [SpeakInput.Revision] for what is read when it is zero.
	Revision uint64

	// Range is the host's reach, exactly [SpeakInput.Range]: zero means
	// adjacent. The door measures it as Speak does, so the two agree.
	Range int

	// Has is [SpeakInput.Has]: the keys the speaker meets, told by the host.
	Has []HasKey
}

// ChooseOptionOutput is the line the reply chose, as offered now.
type ChooseOptionOutput struct {
	// Option is the chosen line, deep-copied, with its revision now.
	Option OfferedOption
}

// ChooseOption is the line door asked BEFORE anything is charged or rolled
// (rpg-project#924): whether [Encounter.Speak] would admit this reply now,
// asked through the door Speak itself asks ([Encounter.replyDoor]), with the
// speaker shown as Speak shows them. A read: it writes nothing.
//
// Validation order: nil input → no actor, or not exactly one of target and
// prop → closed → actor is a member → a creature target is another member,
// the actor can speak, the target is not down and can answer; a prop is
// shown to the actor → no option id → the actor is placed → the line is
// offered ([ErrNoOption]) → its revision is the note revision now
// ([ErrStaleOption]) → the actor can act if the option rolls a check → a
// creature target witnesses the actor → reach.
//
// Errors: ErrNilInput, ErrNoMember, ErrNoOption, ErrClosed, ErrNotMember,
// ErrCannotSpeak, ErrMemberDown, ErrCannotAnswer, ErrNoProp, ErrBadPlacement,
// ErrStaleOption, ErrCannotAct, ErrUnwitnessed, ErrOutOfRange, and errors
// reading sheets or participation.
func (e *Encounter) ChooseOption(in *ChooseOptionInput) (*ChooseOptionOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("choose option: %w", ErrNilInput)
	}
	var admitted replied
	err := e.asShown(in.Actor, func() error {
		var err error
		admitted, err = e.replyDoor("choose option", in.reply())
		return err
	})
	if err != nil {
		return nil, err
	}

	return &ChooseOptionOutput{Option: e.offerOf(admitted.option, in.Actor, in.Target)}, nil
}

// reply is the input as a [lineReply].
func (in *ChooseOptionInput) reply() lineReply {
	return lineReply{
		actor: in.Actor, target: in.Target, prop: in.Prop,
		optionID: in.OptionID, revision: in.Revision, reach: in.Range, has: in.Has,
	}
}

// offerOf is one line as offered: deep-copied, with the revision a reply to
// it sends back.
func (e *Encounter) offerOf(o Option, asker, other MemberID) OfferedOption {
	out := OfferedOption{Option: cloneOption(o)}
	if other != "" {
		// A line said to a creature carries what that creature has noted
		// about the asker (rpg-project#1365).
		out.Revision = e.noteRevision(other, asker)
	}
	return out
}

// ReserveInput names the checked line that paused on its speaker's roll:
// the same reply [ChooseOptionInput] names, at the revision it was offered,
// within the host's reach.
type ReserveInput = ChooseOptionInput

// ReserveOutput reports a line asked through the door before its roll
// pauses. It carries nothing: [Encounter.Reserve] writes nothing.
type ReserveOutput struct{}

// Reserve asks the door a checked line is sent through before its roll
// pauses on a held benefit (rpg-project#924): the host calls it after it
// has asked every door and charged the action. It writes nothing.
//
// Validation order: [Encounter.ChooseOption]'s, whole, then the line must
// roll a check ([ErrNoOption]: a plain line never waits on a roll).
//
// Errors: ErrNilInput and every error [Encounter.ChooseOption] returns.
func (e *Encounter) Reserve(in *ReserveInput) (*ReserveOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("reserve: %w", ErrNilInput)
	}
	var admitted replied
	err := e.asShown(in.Actor, func() error {
		var err error
		admitted, err = e.replyDoor("reserve", in.reply())
		return err
	})
	if err != nil {
		return nil, err
	}
	if !admitted.option.Checked() {
		return nil, fmt.Errorf("reserve: line %q rolls no check and never waits on one: %w", in.OptionID, ErrNoOption)
	}

	return &ReserveOutput{}, nil
}
