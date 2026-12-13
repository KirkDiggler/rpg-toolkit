// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// rollscene.go is A ROLL WINDOW REMEMBERS ITS SCENE (rpg-project#989).
//
// A checked line is said, and its roll made, at one moment; the verdict of
// that line may land at a later one, because a roll that stopped to ask
// whether a held benefit is spent waits on an answer. What carries "the
// speaker stood in reach and the target saw them" from the first moment to the
// second is a record THIS COMPOSITION wrote at the first: it never takes a
// host's word for where anyone stood.
//
// # What is written, and when
//
// [Encounter.RecordRollWindow], given a [RollFor], asks the line's own doors
// (the ones [Encounter.Speak], [Encounter.Interact] and [Encounter.Unlock]
// ask), refuses with the door's own error before it writes anything, reads
// the scene the line was said in, appends the opened beat and keeps a record
// of both under the beat's Seq. Without a [RollFor] it is what it always
// was: a beat, and nothing kept.
//
// # How the verdict lands
//
// An input on the three verbs, [SpeakInput.RollWindow],
// [InteractInput.RollWindow] and [UnlockInput.RollWindow], names the window.
// The verb then asks every door it asked before EXCEPT reach and sight, which
// the record answers, and writes the line's beats for the recorded hearers
// and witnesses. A verb that names a window with no record behind it, or the
// record of another line, is refused ([ErrNoRollWindow]).
//
// # The words are heard when they are said
//
// While a record stands, its line is being weighed by those who caught it:
// [Encounter.weighedBy] hides it from every other member's offer at them and
// the doors refuse it ([ErrLineWeighed]). The record is READ for that, never
// a reservation: nothing is stored beside it, the line follows its ordinary
// rules again when the record is gone, and the asked member's own roll is the
// host's to hold.
//
// # What leaves the record
//
// [Encounter.CloseRollWindow] writes a [BeatRollWindowClosed] and removes the
// record. A verdict is landed BEFORE its window is closed.

// BeatRollWindowClosed is the "beat" value of the story beat that says a roll
// window closed: answered (the offer taken or declined) or withdrawn with no
// verdict. It names the audience and the window, as [BeatRollWindowOpened]
// does.
const BeatRollWindowClosed = "roll_window_closed"

// RollFor names what a roll window's roll is for. EXACTLY ONE of Target, Prop
// and Door.
type RollFor struct {
	// Target is the creature a line is said to.
	Target MemberID

	// Prop is the prop a line is said to, or a thing is done to.
	Prop PropID

	// Door is the door whose lock is being tried: an Unlock's window.
	Door DoorID

	// OptionID names the line, for a Target or a Prop. Empty for a Door.
	OptionID string

	// Revision is the [OfferedOption.Revision] the line was offered at:
	// zero for a prop or a door, and for a creature, read as
	// [SpeakInput.Revision] reads it.
	Revision uint64

	// Range is the reach the host measures the line within, [SpeakInput.Range]'s.
	Range int
}

// sceneRecord is the scene the encounter read when a roll window opened: where
// the actor stood, who saw them, and (for a line) every member's part of it.
type sceneRecord struct {
	where     spatial.Position
	witnesses []MemberID
	facets    []facet
}

// rollWindowRecord is what an open roll window's roll was for, and the scene
// it was read in.
type rollWindowRecord struct {
	audience MemberID
	target   MemberID
	prop     PropID
	door     DoorID
	option   string
	revision uint64
	reach    int
	scene    sceneRecord
}

// RollWindowData is a saved open roll window, found again by the opened
// beat's Seq.
type RollWindowData struct {
	// Seq is the opened beat's sequence: how the window is named.
	Seq uint64 `json:"seq"`
	// Audience is the member asked, and the actor of the line.
	Audience MemberID `json:"audience"`
	// Target, Prop and Door are what the roll is for: exactly one.
	Target MemberID `json:"target,omitempty"`
	Prop   PropID   `json:"prop,omitempty"`
	Door   DoorID   `json:"door,omitempty"`
	// Option and Revision are the line and the revision it was offered at.
	Option   string `json:"option,omitempty"`
	Revision uint64 `json:"revision,omitempty"`
	// Reach is the reach the line was said within.
	Reach int `json:"reach,omitempty"`
	// Where is the cell the actor stood on.
	Where PositionData `json:"where"`
	// Witnesses is who saw the actor, in member order.
	Witnesses []MemberID `json:"witnesses,omitempty"`
	// Facets is every member's part of the line, in member order: empty for
	// a door and for a thing done.
	Facets []SceneFacetData `json:"facets,omitempty"`
}

// SceneFacetData is one member's part of a recorded line: what they saw and
// what they caught.
type SceneFacetData struct {
	Member  MemberID `json:"member"`
	Sees    bool     `json:"sees,omitempty"`
	Words   bool     `json:"words,omitempty"`
	Noticed bool     `json:"noticed,omitempty"`
	SeesTo  bool     `json:"sees_to,omitempty"`
	Hops    int      `json:"hops,omitempty"`
}

// readRollFor asks the doors a roll window's line is sent through, as they
// stand now, and reads the scene it is said in. It writes nothing.
//
// Errors: every error [Encounter.Speak]'s door returns for a line, or
// [Encounter.Unlock]'s for a door, and [ErrNoOption] for a line that rolls no
// check, [ErrInvalidData] for a malformed [RollFor].
func (e *Encounter) readRollFor(audience MemberID, f *RollFor, has []HasKey) (*rollWindowRecord, error) {
	named := 0
	for _, set := range []bool{f.Target != "", f.Prop != "", f.Door != ""} {
		if set {
			named++
		}
	}
	if named != 1 {
		return nil, fmt.Errorf("record roll window: a roll is for exactly one creature, prop or door: %w", ErrInvalidData)
	}
	rec := &rollWindowRecord{
		audience: audience, target: f.Target, prop: f.Prop, door: f.Door,
		option: f.OptionID, revision: f.Revision, reach: f.Range,
	}
	if f.Door != "" {
		if f.OptionID != "" || f.Revision != 0 {
			return nil, fmt.Errorf("record roll window: a door names no line: %w", ErrInvalidData)
		}
		door, err := e.doorOf(f.Door)
		if err != nil {
			return nil, fmt.Errorf("record roll window: %w", err)
		}
		if err := e.probeDoor(door, audience); err != nil {
			return nil, fmt.Errorf("record roll window: %w", err)
		}
		if audience == "" {
			return nil, fmt.Errorf("record roll window: audience: %w", ErrNoMember)
		}
		if err := e.refuseCannotAct("record roll window", audience); err != nil {
			return nil, err
		}
		if err := e.refuseOutOfDoorReach("record roll window", door, audience); err != nil {
			return nil, err
		}
		if by, worked := e.lockWorkedBy(audience, door.id); worked {
			return nil, e.lockWorkedRefusal("record roll window", door.id, by)
		}
		where, ok := e.canvas.GetEntityPosition(string(audience))
		if !ok {
			return nil, fmt.Errorf("record roll window: member %q: %w", audience, ErrBadPlacement)
		}
		witnesses, err := e.mutableWitnesses(sightDoor(door.id), audience)
		if err != nil {
			return nil, fmt.Errorf("record roll window: %w", err)
		}
		rec.scene = sceneRecord{where: where, witnesses: slices.Clone(witnesses)}

		return rec, nil
	}

	err := e.asShown(audience, func() error {
		admitted, err := e.replyDoor("record roll window", lineReply{
			actor: audience, target: f.Target, prop: f.Prop, optionID: f.OptionID, revision: f.Revision, reach: f.Range, has: has,
		})
		if err != nil {
			return err
		}
		if !admitted.option.Checked() {
			return fmt.Errorf("record roll window: line %q rolls no check and never waits on one: %w", f.OptionID, ErrNoOption)
		}
		rec.scene = sceneRecord{where: admitted.where, witnesses: slices.Clone(admitted.witnesses)}
		if admitted.option.Does() {
			return nil
		}
		facets, err := e.perceive(utterance{
			speaker: audience, to: f.Target, prop: f.Prop, words: admitted.option.Say,
			option: admitted.option.ID, loudness: loudnessWord(admitted.option.Loudness),
		})
		if err != nil {
			return fmt.Errorf("record roll window: %w", err)
		}
		rec.scene.facets = facets

		return nil
	})
	if err != nil {
		return nil, err
	}

	return rec, nil
}

// continueRollFor is the record of a second question on one roll: a copy of
// the earlier open record's line and scene, with nothing about reach or sight
// read again. The earlier window must be open and for the same actor and the
// same line at the same revision. The doors a landing asks that are not about
// reach or sight are asked now, as a landing asks them. It writes nothing.
//
// Errors: [ErrInvalidData] (no For), [ErrNoRollWindow] (the earlier window is
// not open, or is for another line), and every refusal [Encounter.askLanding]
// returns.
func (e *Encounter) continueRollFor(in *RollWindowInput) (*rollWindowRecord, error) {
	if in.For == nil {
		return nil, fmt.Errorf("record roll window: a continuing window names its line: %w", ErrInvalidData)
	}
	earlier, ok := e.rollWindows[in.Continues]
	if !ok {
		return nil, fmt.Errorf("record roll window: continues window %d: %w", in.Continues, ErrNoRollWindow)
	}
	f := in.For
	if earlier.audience != in.Audience || earlier.target != f.Target || earlier.prop != f.Prop || earlier.door != f.Door ||
		earlier.option != f.OptionID || earlier.revision != f.Revision {
		return nil, fmt.Errorf("record roll window: window %d is not for this line: %w", in.Continues, ErrNoRollWindow)
	}
	rec := *earlier
	rec.scene = sceneRecord{
		where:     earlier.scene.where,
		witnesses: slices.Clone(earlier.scene.witnesses),
		facets:    slices.Clone(earlier.scene.facets),
	}
	if err := e.askLanding(&rec, in.Has); err != nil {
		return nil, err
	}

	return &rec, nil
}

// landedWindow is the record a verb that names a roll window lands in, or
// [ErrNoRollWindow]: there is none open under that seq, or it is the record of
// another actor's or another line. A revision the verb carries must be the
// recorded one; zero says "the recorded one".
func (e *Encounter) landedWindow(
	verb string, window uint64, actor, target MemberID, prop PropID, door DoorID, option string, revision uint64,
) (*rollWindowRecord, error) {
	rec, ok := e.rollWindows[window]
	if !ok {
		return nil, fmt.Errorf("%s: roll window %d: %w", verb, window, ErrNoRollWindow)
	}
	if rec.audience != actor || rec.target != target || rec.prop != prop || rec.door != door || rec.option != option ||
		(revision != 0 && revision != rec.revision) {
		return nil, fmt.Errorf("%s: roll window %d is not for this line: %w", verb, window, ErrNoRollWindow)
	}

	return rec, nil
}

// live is the scene as it can be told now: the recorded witnesses and facets
// of the members still in the encounter, in the order they were recorded.
func (s sceneRecord) live(e *Encounter) sceneRecord {
	out := sceneRecord{where: s.where}
	for _, w := range s.witnesses {
		if _, ok := e.members[w]; ok {
			out.witnesses = append(out.witnesses, w)
		}
	}
	for _, f := range s.facets {
		if _, ok := e.members[f.member]; ok {
			out.facets = append(out.facets, f)
		}
	}

	return out
}

// RollWindowFate is what a roll window's line can still do.
type RollWindowFate string

const (
	// RollWindowStands says the line can still land and its speaker and
	// target are still in reach and in sight: the window may wait.
	RollWindowStands RollWindowFate = "stands"

	// RollWindowKept says reach or sight was lost, and nothing else: the
	// roll is kept, and its verdict lands now, in the scene it was said in.
	RollWindowKept RollWindowFate = "kept"

	// RollWindowUnlandable says the line cannot land for a reason that is not
	// reach or sight: the window closes with no verdict.
	RollWindowUnlandable RollWindowFate = "unlandable"
)

// RollWindowCheckInput names the window asked about.
type RollWindowCheckInput struct {
	// Window is the opened beat's Seq. REQUIRED, open.
	Window uint64

	// Has is [SpeakInput.Has]: the keys the member meets NOW, told by the
	// host. A line whose `has` requirement no longer holds is unlandable,
	// as any requirement that stopped holding is.
	Has []HasKey
}

// RollWindowCheckOutput is what a roll window's line can still do.
type RollWindowCheckOutput struct {
	// Fate says which of the three it is; it is the one word a host acts on.
	Fate RollWindowFate

	// Lands is whether the verdict can land in the recorded scene.
	Lands bool

	// Refusal is why it cannot, when Lands is false: the landing door's own
	// error. Nil otherwise.
	Refusal error

	// InScene is whether the actor and the target are in reach and in sight
	// NOW: whether the ordinary door would admit the line.
	InScene bool

	// Lost is the ordinary door's refusal when InScene is false:
	// [ErrOutOfRange] or [ErrUnwitnessed] for a line or a door out of reach,
	// and what else it said otherwise. Nil when InScene.
	Lost error
}

// CheckRollWindow answers, for an open roll window, whether its line can
// still land and whether its actor and target are still in reach and in
// sight now. It writes nothing.
//
// A refusal that is not about reach or sight makes the window
// [RollWindowUnlandable]; a line that lands in its scene but would be refused
// where everyone stands now is [RollWindowKept]; one that lands in both is
// [RollWindowStands]. The host never sorts this encounter's refusals into
// kinds itself.
//
// Errors: ErrNilInput, ErrNoRollWindow (none open under that seq).
func (e *Encounter) CheckRollWindow(in *RollWindowCheckInput) (*RollWindowCheckOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("check roll window: %w", ErrNilInput)
	}
	rec, ok := e.rollWindows[in.Window]
	if !ok {
		return nil, fmt.Errorf("check roll window: window %d: %w", in.Window, ErrNoRollWindow)
	}
	if err := e.askLanding(rec, in.Has); err != nil {
		return &RollWindowCheckOutput{Fate: RollWindowUnlandable, Refusal: err}, nil
	}
	out := &RollWindowCheckOutput{Lands: true}
	if err := e.askNow(rec, in.Has); err != nil {
		out.Fate, out.Lost = RollWindowKept, err
		return out, nil
	}
	out.Fate, out.InScene = RollWindowStands, true

	return out, nil
}

// askLanding asks the doors a verdict lands through, in the recorded scene.
func (e *Encounter) askLanding(rec *rollWindowRecord, has []HasKey) error {
	if e.outcome != nil {
		return fmt.Errorf("check roll window: %w", ErrClosed)
	}
	if rec.door != "" {
		door, err := e.doorOf(rec.door)
		if err != nil {
			return err
		}
		if err := e.probeDoor(door, rec.audience); err != nil {
			return err
		}
		if err := e.doorActorOf(rec.audience); err != nil {
			return err
		}
		if err := e.refuseCannotAct("check roll window", rec.audience); err != nil {
			return err
		}
		if _, locked := door.state.Lock(); !locked {
			return fmt.Errorf("check roll window: %q is %s, not locked: %w", door.id, door.state.Kind(), ErrBadDoor)
		}

		return nil
	}

	return e.asShown(rec.audience, func() error {
		_, err := e.replyDoor("check roll window", lineReply{
			actor: rec.audience, target: rec.target, prop: rec.prop, optionID: rec.option,
			revision: rec.revision, reach: rec.reach, has: has, landed: rec,
		})
		return err
	})
}

// askNow asks the ordinary doors, as they stand now: reach and sight
// included.
func (e *Encounter) askNow(rec *rollWindowRecord, has []HasKey) error {
	if rec.door != "" {
		door, err := e.doorOf(rec.door)
		if err != nil {
			return err
		}
		return e.refuseOutOfDoorReach("check roll window", door, rec.audience)
	}

	return e.asShown(rec.audience, func() error {
		_, err := e.replyDoor("check roll window", lineReply{
			actor: rec.audience, target: rec.target, prop: rec.prop, optionID: rec.option,
			revision: rec.revision, reach: rec.reach, has: has,
		})
		return err
	})
}

// RollWindowEnd is how a roll window ended.
type RollWindowEnd string

const (
	// RollWindowTaken is an answered window whose offer was taken.
	RollWindowTaken RollWindowEnd = "taken"

	// RollWindowDeclined is an answered window whose offer was declined.
	RollWindowDeclined RollWindowEnd = "declined"

	// RollWindowWithdrawn is a window closed with no verdict: it carries a
	// reason.
	RollWindowWithdrawn RollWindowEnd = "withdrawn"
)

// RollWindowClosedInput names the window closed and how.
type RollWindowClosedInput struct {
	// Window is the opened beat's Seq. REQUIRED, open.
	Window uint64

	// End is how it ended. REQUIRED.
	End RollWindowEnd

	// Reason says why a window was withdrawn. REQUIRED for
	// [RollWindowWithdrawn], and refused for the others.
	Reason string
}

// RollWindowClosedOutput reports the closed beat.
type RollWindowClosedOutput struct {
	// Seq is the story sequence of the appended beat.
	Seq uint64
}

// CloseRollWindow appends the beat that says a roll window closed, and drops
// the record the window kept. The window's verdict, if it has one, is landed
// BEFORE this: a closed window's line lands nothing.
//
// A window that is not a check (it kept no record) closes the same way: it
// must still be open, which is read from the story's opened beat.
//
// Errors: ErrNilInput, ErrInvalidData (an unknown end, a withdrawal with no
// reason, a reason on another end), ErrClosed, ErrNoRollWindow (no such
// window, or already closed).
func (e *Encounter) CloseRollWindow(in *RollWindowClosedInput) (*RollWindowClosedOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("close roll window: %w", ErrNilInput)
	}
	switch in.End {
	case RollWindowTaken, RollWindowDeclined:
		if in.Reason != "" {
			return nil, fmt.Errorf("close roll window: only a withdrawal has a reason: %w", ErrInvalidData)
		}
	case RollWindowWithdrawn:
		if in.Reason == "" {
			return nil, fmt.Errorf("close roll window: a withdrawal says why: %w", ErrInvalidData)
		}
	default:
		return nil, fmt.Errorf("close roll window: end %q: %w", in.End, ErrInvalidData)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("close roll window: %w", ErrClosed)
	}
	audience, err := e.openWindowAudience(in.Window)
	if err != nil {
		return nil, err
	}
	appended, err := e.appendWindowClosed(in.Window, audience, in.End, in.Reason)
	if err != nil {
		return nil, err
	}
	delete(e.rollWindows, in.Window)

	return &RollWindowClosedOutput{Seq: appended.Seq}, nil
}

// appendWindowClosed writes the beat that says a roll window closed.
func (e *Encounter) appendWindowClosed(
	window uint64, audience MemberID, end RollWindowEnd, reason string,
) (*record.AppendOutput, error) {
	body := map[string]interface{}{
		"beat": BeatRollWindowClosed, "window": window, "audience": audience, "answer": string(end),
	}
	if reason != "" {
		body["reason"] = reason
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("close roll window: marshal beat: %w", err)
	}
	appended, err := e.appendBeat(&record.AppendInput{
		At:       uint64(e.clock.ToData().HighWater),
		Audience: e.audienceFor(subjectBeat, audience),
		Tags:     map[string]string{"tag": "window"},
		Payload:  payload,
	})
	if err != nil {
		return nil, fmt.Errorf("close roll window: append beat: %w", err)
	}

	return appended, nil
}

// RollWindowRunEnded is the reason a roll window is recorded withdrawn with
// when the run ended while it was open.
const RollWindowRunEnded = "the run ended"

// RollWindowMemberLeft is the reason a roll window is recorded withdrawn with
// when the member it asked left the run.
const RollWindowMemberLeft = "the member left"

// closeRollWindowsForEnd closes every roll window still open in the story,
// each withdrawn with [RollWindowRunEnded], and drops every record. It is
// called in the step that closes the encounter, so a closed encounter holds
// no open question and is written to no more. The die is kept by whoever
// holds it: no verdict lands.
func (e *Encounter) closeRollWindowsForEnd() error {
	return e.closeRollWindows("", RollWindowRunEnded)
}

// closeRollWindowsOf closes the roll windows asked of one member, each
// withdrawn with [RollWindowMemberLeft]: a question is asked of someone who is
// there. The other members' windows stand.
func (e *Encounter) closeRollWindowsOf(member MemberID) error {
	return e.closeRollWindows(member, RollWindowMemberLeft)
}

// closeRollWindows closes the open windows asked of one member, or of
// everyone when member is empty.
func (e *Encounter) closeRollWindows(member MemberID, reason string) error {
	entries, err := e.story.All(&record.AllInput{})
	if err != nil {
		return fmt.Errorf("close roll windows: story: %w", err)
	}
	var open []uint64
	audiences := map[uint64]MemberID{}
	for _, entry := range entries {
		var beat struct {
			Beat     string   `json:"beat"`
			Audience MemberID `json:"audience"`
			Window   uint64   `json:"window"`
		}
		if json.Unmarshal(entry.Payload, &beat) != nil {
			continue
		}
		switch beat.Beat {
		case BeatRollWindowOpened:
			open = append(open, entry.Seq)
			audiences[entry.Seq] = beat.Audience
		case BeatRollWindowClosed:
			delete(audiences, beat.Window)
		}
	}
	// A record is an open window even when a bounded story no longer holds its
	// opened beat.
	for seq, rec := range e.rollWindows {
		if _, seen := audiences[seq]; !seen {
			open = append(open, seq)
			audiences[seq] = rec.audience
		}
	}
	slices.Sort(open)
	for _, seq := range open {
		audience, still := audiences[seq]
		if !still || (member != "" && audience != member) {
			continue
		}
		if _, err := e.appendWindowClosed(seq, audience, RollWindowWithdrawn, reason); err != nil {
			return err
		}
		delete(e.rollWindows, seq)
	}

	return nil
}

// openWindowAudience is who a window asked, when the window is open: a
// record the encounter keeps, or else the story's opened beat with no closed
// beat after it.
func (e *Encounter) openWindowAudience(window uint64) (MemberID, error) {
	if rec, ok := e.rollWindows[window]; ok {
		return rec.audience, nil
	}
	entries, err := e.story.All(&record.AllInput{FromSeq: window})
	if err != nil {
		return "", fmt.Errorf("close roll window: story: %w", err)
	}
	var audience MemberID
	found := false
	for _, entry := range entries {
		var beat struct {
			Beat     string   `json:"beat"`
			Audience MemberID `json:"audience"`
			Window   uint64   `json:"window"`
		}
		if json.Unmarshal(entry.Payload, &beat) != nil {
			continue
		}
		switch {
		case entry.Seq == window && beat.Beat == BeatRollWindowOpened:
			audience, found = beat.Audience, true
		case beat.Beat == BeatRollWindowClosed && beat.Window == window:
			return "", fmt.Errorf("close roll window: window %d is already closed: %w", window, ErrNoRollWindow)
		}
	}
	if !found {
		return "", fmt.Errorf("close roll window: window %d: %w", window, ErrNoRollWindow)
	}

	return audience, nil
}

// rollWindowsData is every open record, sorted by seq. Nil when none is open,
// so a save with no open window writes no key.
func (e *Encounter) rollWindowsData() []RollWindowData {
	if len(e.rollWindows) == 0 {
		return nil
	}
	out := make([]RollWindowData, 0, len(e.rollWindows))
	for seq, rec := range e.rollWindows {
		d := RollWindowData{
			Seq: seq, Audience: rec.audience, Target: rec.target, Prop: rec.prop, Door: rec.door,
			Option: rec.option, Revision: rec.revision, Reach: rec.reach,
			Where:     PositionData{X: rec.scene.where.X, Y: rec.scene.where.Y},
			Witnesses: slices.Clone(rec.scene.witnesses),
		}
		for _, f := range rec.scene.facets {
			d.Facets = append(d.Facets, SceneFacetData{
				Member: f.member, Sees: f.sees, Words: f.words, Noticed: f.noticed, SeesTo: f.seesTo, Hops: f.hops,
			})
		}
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b RollWindowData) int {
		switch {
		case a.Seq < b.Seq:
			return -1
		case a.Seq > b.Seq:
			return 1
		}
		return 0
	})

	return out
}

// restoreRollWindows loads the saved records. Refused with [ErrInvalidData]:
// a seq of 0 or listed twice, an audience not in the roster, or a record that
// is for no one thing. A save from before this field has none.
func (e *Encounter) restoreRollWindows(saved []RollWindowData) error {
	e.rollWindows = nil
	for _, d := range saved {
		if d.Seq == 0 {
			return fmt.Errorf("a roll window is saved at seq 0: %w", ErrInvalidData)
		}
		if _, dup := e.rollWindows[d.Seq]; dup {
			return fmt.Errorf("roll window %d is saved twice: %w", d.Seq, ErrInvalidData)
		}
		if _, ok := e.members[d.Audience]; !ok {
			return fmt.Errorf("roll window %d asks %q who is not in the run: %w", d.Seq, d.Audience, ErrInvalidData)
		}
		named := 0
		for _, set := range []bool{d.Target != "", d.Prop != "", d.Door != ""} {
			if set {
				named++
			}
		}
		if named != 1 {
			return fmt.Errorf("roll window %d is for %d things, not one: %w", d.Seq, named, ErrInvalidData)
		}
		rec := &rollWindowRecord{
			audience: d.Audience, target: d.Target, prop: d.Prop, door: d.Door, option: d.Option,
			revision: d.Revision, reach: d.Reach,
			scene: sceneRecord{where: spatial.Position{X: d.Where.X, Y: d.Where.Y}, witnesses: slices.Clone(d.Witnesses)},
		}
		for _, f := range d.Facets {
			rec.scene.facets = append(rec.scene.facets, facet{
				member: f.Member, sees: f.Sees, words: f.Words, noticed: f.Noticed, seesTo: f.SeesTo, hops: f.Hops,
			})
		}
		if e.rollWindows == nil {
			e.rollWindows = make(map[uint64]*rollWindowRecord)
		}
		e.rollWindows[d.Seq] = rec
	}

	return nil
}

// weighedBy says whether a checked line is being weighed against this asker:
// another member's roll on the same line waits, and the line was said to the
// creature (or prop) asked, or to one whose recorded facets caught its words.
// It returns who said it. THE ONE RULE, asked twice: [Encounter.offered] leaves
// the line out of the offer, and [Encounter.replyDoor] refuses it, so what is
// offered and what is allowed cannot disagree.
//
// It reads the roll windows' records and nothing else: an attack's window and
// a door's keep none or name no line, and a record leaves with its window, so
// a line follows its ordinary rules again once the last question on it
// closes. A line with no check never has a roll waiting. The asked member's own
// roll is the session's to hold, so a record of the asker's own is not read.
// The lowest seq answers when several hold the line.
func (e *Encounter) weighedBy(actor, target MemberID, prop PropID, option Option) (MemberID, bool) {
	if !option.Checked() {
		return "", false
	}
	var by MemberID
	held := uint64(0)
	for seq, rec := range e.rollWindows {
		if rec.door != "" || rec.option != option.ID || rec.audience == actor || (held != 0 && seq > held) {
			continue
		}
		if !rec.holdsAt(target, prop) {
			continue
		}
		by, held = rec.audience, seq
	}

	return by, held != 0
}

// holdsAt is whether this record's line is held at a creature or a prop: the
// one it was said to, or one that caught its words; for a prop, the prop it
// was said to.
func (r *rollWindowRecord) holdsAt(target MemberID, prop PropID) bool {
	if prop != "" {
		return r.prop == prop
	}
	if target == "" || r.target == "" {
		return false
	}
	if r.target == target {
		return true
	}

	return slices.ContainsFunc(r.scene.facets, func(f facet) bool { return f.member == target && f.words })
}

// weighedRefusal is the refusal a line being weighed earns, in a sentence an
// author or a player can read.
func (e *Encounter) weighedRefusal(verb string, by MemberID, optionID string) error {
	name := string(by)
	if m, ok := e.members[by]; ok && m.Name != "" {
		name = m.Name
	}

	return fmt.Errorf("%s: %q is being weighed: %s has just said it: %w", verb, optionID, name, ErrLineWeighed)
}

// lockWorkedBy says whether another member is working a door's lock: a roll
// on an Unlock of it waits in an open window's record. It returns who is at
// it. THE ONE RULE for a lock, asked three times: by [Encounter.LockWorkedBy]
// (the host's offer), by [Encounter.Unlock] (the attempt) and by
// [Encounter.RecordRollWindow] (a second window on the lock), so what is
// offered and what is allowed cannot disagree. It reads the open records
// and nothing else: a line's record names no door, and a record leaves with
// its window, so the lock follows its ordinary rules again. The asked
// member's own roll is the host's to hold, and an unattributed hand (the
// host's own) is never held against. The lowest seq answers.
func (e *Encounter) lockWorkedBy(actor MemberID, door DoorID) (MemberID, bool) {
	if actor == "" {
		return "", false
	}
	var by MemberID
	held := uint64(0)
	for seq, rec := range e.rollWindows {
		if rec.door != door || rec.audience == actor || (held != 0 && seq > held) {
			continue
		}
		by, held = rec.audience, seq
	}

	return by, held != 0
}

// lockWorkedRefusal is the refusal a lock being worked earns, in a sentence
// an author or a player can read.
func (e *Encounter) lockWorkedRefusal(verb string, door DoorID, by MemberID) error {
	name := string(by)
	if m, ok := e.members[by]; ok && m.Name != "" {
		name = m.Name
	}

	return fmt.Errorf("%s %q: that lock is being worked: %s is at it: %w", verb, door, name, ErrLockWorked)
}

// LockWorkedBy is the host's offer of a lock, asked before it offers an
// Unlock of a door to a member or rolls one for them: whether ANOTHER member
// is working the lock, a roll on its Unlock waiting, and who. [Encounter.Unlock]
// and [Encounter.RecordRollWindow] refuse a lock someone else is working by
// the same function.
//
// The door and the actor are asked as [Encounter.DoorHeldFor] asks them: the
// probe law first, so an unknown door and a secret door the actor has not found
// both answer [ErrNoDoor], byte for byte, then the actor. Reach and the actor's
// sheet are not asked. It writes nothing.
//
// Errors: [ErrNoDoor], [ErrNotMember].
func (e *Encounter) LockWorkedBy(actor MemberID, door DoorID) (by MemberID, worked bool, err error) {
	d, err := e.doorOf(door)
	if err != nil {
		return "", false, fmt.Errorf("lock worked: %w", err)
	}
	if err := e.probeDoor(d, actor); err != nil {
		return "", false, fmt.Errorf("lock worked: %w", err)
	}
	if err := e.doorActorOf(actor); err != nil {
		return "", false, fmt.Errorf("lock worked %q: %w", d.id, err)
	}
	by, worked = e.lockWorkedBy(actor, d.id)

	return by, worked, nil
}
