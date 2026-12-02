// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	json "encoding/json/v2"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
)

// thing_notes.go is A THING KEEPS NOTES (rpg-project#1409, story
// rpg-project#1408): a note a creature's state writes in a prop of the field is
// held in the SAME store a creature's notes live in ([Encounter.intelLog]),
// under the thing's own key ([sightProp]) as observer, on the note's topic,
// about each subject ([sightMember]). There is no second kind of record: it
// is a holding like any other, saved with the rest and judged by the load
// check ([refuseRoomLocalSightings]).
//
// A thing has no machine to wake and tells nobody, so a write is not
// [Encounter.holdTopic]: it keeps that rule for a note already held (the same
// value is kept with its first payload, a different one replaces it) and
// nothing else.

// The statuses the run's record carries for a write or a read that did not
// happen: a [BeatBehaviorWork] record, empty audience, as the behaviour
// trace's own records are (behavior_trace.go).
const (
	writeNotWritten = "not_written"
	readNotRead     = "not_read"
)

// thingReach is the reach a routine writes and reads with: adjacent. A routine
// has no host to say it, so it is fixed (rpg-project#1409).
const thingReach = 0

// writeInThing is a state's note written in a thing by the creature whose
// machine stepped: it writes only when the thing is on the floor, within the
// writer's reach, and the writer is up. Otherwise nothing is written, any
// other consequence of the same state still happens, and the run's record
// says the write did not happen and why.
func (e *Encounter) writeInThing(m *memberRecord, r Recognition, line recognitionLine) error {
	subjects, err := e.landingOf(line).whoNow(WhoInStateGiveAbout, string(r.About))
	if err != nil || len(subjects) == 0 {
		return err
	}
	if why, err := e.whyNotWritable(m.ID, r.In); err != nil {
		return err
	} else if why != "" {
		return e.recordNotDone(m, writeNotWritten, r.In, r, subjects, why, line.at)
	}
	payload, err := json.Marshal(recognitionTestimony{State: line.state, As: r.As, By: m.ID})
	if err != nil {
		return fmt.Errorf("note payload: %w", err)
	}
	thing := sightProp(r.In)
	reports := make([]perception.Presence, 0, len(subjects))
	for _, s := range subjects {
		report := perception.Presence{ID: sightMember(s), Payload: payload}
		// THE KEEP RULE holdTopic has: the same value keeps the first payload.
		if held, err := e.intelLog.AboutOn(thing, sightMember(s), perception.Topic(r.Topic)); err == nil && noteValueOf(held.Payload) == r.As {
			report.Payload = held.Payload
		}
		reports = append(reports, report)
	}
	if _, err := e.intelLog.Report(perception.ReportInput{
		Observer: thing, Channel: perception.Channel(ChannelJudgement), Topic: perception.Topic(r.Topic),
		Reports: reports, At: line.at,
	}); err != nil {
		return fmt.Errorf("%s writes %q in %q: %w", m.ID, r.Topic, r.In, err)
	}
	return nil
}

// whyNotWritable is the reason member cannot write in or read a thing now, in words, or
// empty when it can: the writer is down, the thing is carried, or it is out of
// reach (or not shown to the writer). A carried thing is asked BEFORE reach,
// because the reach rule admits a thing the member carries.
func (e *Encounter) whyNotWritable(member MemberID, thing PropID) (string, error) {
	down, err := e.downNow()
	if err != nil {
		return "", err
	}
	if down[member] {
		return "the writer is down", nil
	}
	if carrier, carried := e.holdings.carrierOf(thing); carried {
		return fmt.Sprintf("the thing is carried by %s", carrier), nil
	}
	switch err := e.PropWithinReach(member, thing, thingReach); {
	case err == nil:
		return "", nil
	case errors.Is(err, ErrOutOfRange):
		return "the thing is out of reach", nil
	case errors.Is(err, ErrNoProp):
		return "the thing is not on the floor within the writer's reach", nil
	default:
		return "", err
	}
}

// recordNotDone says in the run's record that a write or a read did not
// happen, and why: a [BeatBehaviorWork] record naming the give, the thing and
// the reason, with status [writeNotWritten] or [readNotRead].
func (e *Encounter) recordNotDone(m *memberRecord, status string, thing PropID, r Recognition, subjects []MemberID, why string, at uint64) error {
	if err := e.describeBehavior(m); err != nil {
		return err
	}
	_, err := e.appendBehaviorRecord(&behaviorRecordInput{member: m, kind: BeatBehaviorWork, fields: map[string]any{
		"status": status, "reason": why, "thing": thing, "topic": r.Topic, "as": r.As, "about": subjects, "now": at,
	}})
	return err
}

// readFromThing is a state's note read in a thing by the creature whose
// machine stepped (rpg-project#1409): under the one door every write goes
// through ([Encounter.whyNotWritable]: the thing on the floor, within reach 0,
// the reader up), he comes to hold each note the thing holds on the topic,
// about each subject it has one about, through [ChannelRead], with the value
// and the writer it was written with. Each lands through [Encounter.holdTopic],
// so a note he already holds keeps its first payload, a different value
// replaces it, and he wakes as on any note a state gives: when it is new to
// him or its value changed, never on the same value again. Reading takes
// nothing out of the thing.
func (e *Encounter) readFromThing(m *memberRecord, r Recognition, line recognitionLine) error {
	if why, err := e.whyNotWritable(m.ID, r.From); err != nil {
		return err
	} else if why != "" {
		return e.recordNotDone(m, readNotRead, r.From, r, nil, why, line.at)
	}
	// WHAT HE LISTENS FOR IS THE STATE HE IS IN NOW: the step that entered the
	// state relists him only after its outcomes, so a wake for a note he reads
	// on entering would be judged by the state he left. Relisting is a pure
	// read of his machine, so doing it here changes nothing else.
	e.relistBehavior(m)
	held, err := e.intelLog.OnTopic(sightProp(r.From), perception.Topic(r.Topic))
	if err != nil {
		return fmt.Errorf("%s reads %q in %q: %w", m.ID, r.Topic, r.From, err)
	}
	reach, err := e.landingOf(line).sight()
	if err != nil {
		return err
	}
	for _, h := range held {
		subject, ok := subjectID(h.Subject, memberSubjectKind)
		if !ok || subject == m.ID {
			continue
		}
		var written recognitionTestimony
		if err := json.Unmarshal(h.Payload, &written); err != nil {
			return fmt.Errorf("%q holds a note about %q that cannot be read: %w", r.From, subject, err)
		}
		own := line
		own.as, own.by = written.As, written.By
		if err := e.holdTopic(reach, m.ID, []MemberID{subject}, r.Topic, ChannelRead, own); err != nil {
			return err
		}
	}
	return nil
}
