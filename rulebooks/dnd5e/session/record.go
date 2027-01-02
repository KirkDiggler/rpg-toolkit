// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// record.go is THE RECORD STREAM'S SDK HALF (rpg-project#628,
// ideas/event-stream R5, R12, R13, R15, R27, Law 5): every beat the
// encounter writes, as written, for the debug panel.
//
// THE RECORD IS NOT PER RECIPIENT. A [RecordEvent] has no recipient and no
// per-member number: before release every seated client receives the whole
// record, per-observer beats included (R13, R26). It is not typed either —
// the beat's name and its fields are handed over whole; a typed reading of a
// beat is the act projection's job (E3). Its whole contract is that a reader
// can narrow it by act id and by beat name (R8).
//
// THE ID IS THE RECORD'S OWN, an ordering key and not a counter (R27): a gap
// between two ids means nothing, and loss is the transport's to report (R28).
//
// ONE ACT ID. [RecordEvent.Act] is the act's `<verb>:<id>`, which the
// encounter mints at the act's open and stamps on each beat as its
// correlation and as the record tag [encounter.ActTag]. E1's
// `<verb>:<first seq>` form left with the v1alpha1 stream (rpg-project#631,
// R27).

// RecordEvent is one record beat as written.
//
// IT CARRIES NO SEQ. The record's internal sequence is dense and global, so a
// viewer holding two of them could count the beats it was not sent (R30); the
// wire id is the only order a RecordEvent names.
type RecordEvent struct {
	// Session is the session the beat belongs to — what a host's stream
	// routes by, since the record is per session, not per recipient.
	Session string

	// ID is the record's wire id: a ULID-style ordering key, compared as a
	// string. Never a count.
	ID string

	// At is the world-clock reading in rounds when the beat was written.
	At uint64

	// Act is the beat's v1alpha2 act id, `<verb>:<id>`, or "" for a beat
	// outside any act (or of an act reopened from before v2 ids existed).
	Act string

	// Beat is the payload's `beat` value verbatim — the encounter's word,
	// verbatim. "" when the payload names none.
	Beat string

	// Fields is the encounter's payload, whole.
	Fields json.RawMessage

	// Audience is who the entry was told to, by member: the record's own roster
	// for the entry, carried out instead of dropped. Empty means the entry is in
	// the record only and was told to no one; an entry told to the whole table
	// names every member who was at it. THE RECORD IS THE AUTHOR'S and is read in
	// development only, so this is the one place a viewer-less reader learns who
	// was told what; no player path returns it.
	Audience []string
}

// RecordStream is the live channel for the record. Required on [Config].
//
// Publishing is best effort, exactly as [ActStream]'s is (S10): it runs
// after the save has landed, a failure does not fail the verb, and a
// subscriber that missed beats catches up with [Manager.Record] after the
// last id it holds.
type RecordStream interface {
	// PublishRecord delivers one commit's beats, in id order.
	PublishRecord(ctx context.Context, events []RecordEvent) error
}

// DiscardRecord is a RecordStream that delivers nothing — a stated "no
// record stream" for tests and headless runs, as [DiscardActs] is for acts.
type DiscardRecord struct{}

// PublishRecord discards the batch and reports success.
func (DiscardRecord) PublishRecord(_ context.Context, _ []RecordEvent) error { return nil }

// RecordReadInput names a record catch-up read.
type RecordReadInput struct {
	// Session is the session whose record is read.
	Session string

	// AfterID is the last record id the caller holds; the read returns beats
	// with a greater id. Empty reads from the oldest retained beat.
	AfterID string

	// Limit caps the events returned, oldest first. Zero or less is no cap
	// here; a host applies its own page maximum and passes it as Limit.
	Limit int
}

// RecordReadOutput is the retained record after the requested id.
type RecordReadOutput struct {
	// Events are the beats after AfterID, in id order, at most Limit.
	Events []RecordEvent

	// Restarted is true when AfterID is older than retention: Events then
	// start at the oldest retained beat, and the caller replaces what it
	// holds rather than appending (R25).
	Restarted bool

	// More is true when Limit cut the read short: retained beats after the
	// last returned one remain. It is the only end signal; read again after
	// the last returned id while it is true.
	More bool
}

// Record reads the session's retained record after an id (R15). It is a
// read: it saves nothing and trims nothing. Who may read it is the host's
// gate (R13); the SDK names no member.
//
// Errors: ErrNilInput; ErrBadRecordID for an AfterID that is not a record
// id; a session or world load failure.
func (m *Manager) Record(ctx context.Context, in *RecordReadInput) (*RecordReadOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("record: %w", ErrNilInput)
	}
	release, lockErr := m.acquireSession(ctx, in.Session)
	if lockErr != nil {
		return nil, lockErr
	}
	defer release()
	data, err := m.loadSessionData(ctx, in.Session)
	if err != nil {
		return nil, fmt.Errorf("record: %w", err)
	}
	enc, err := m.loadWorld(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("record: %w", err)
	}
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{AfterID: in.AfterID})
	if errors.Is(err, encounter.ErrInvalidData) {
		// The encounter refused the AfterID: the caller's mistake, not a
		// stored world that cannot answer (which translate would say).
		return nil, fmt.Errorf("record: after id %q: %w", in.AfterID, ErrBadRecordID)
	}
	if err != nil {
		return nil, fmt.Errorf("record: %w", translate(err))
	}
	entries := read.Entries
	more := in.Limit > 0 && len(entries) > in.Limit
	if more {
		entries = entries[:in.Limit]
	}
	return &RecordReadOutput{Events: recordEvents(in.Session, entries), Restarted: read.Restarted, More: more}, nil
}

// recordEvents is the one mapping from record entries to record events —
// live publish and catch-up read alike, so the two are byte-equal for the
// same id.
func recordEvents(session string, entries []record.Entry) []RecordEvent {
	if len(entries) == 0 {
		return nil
	}
	out := make([]RecordEvent, len(entries))
	for i, e := range entries {
		var peek struct {
			Beat string `json:"beat"`
		}
		_ = json.Unmarshal(e.Payload, &peek) // an unreadable payload names no beat
		out[i] = RecordEvent{
			Session: session,
			ID:      e.ID,
			At:      e.At,
			Act:     e.Tags[encounter.ActTag],
			Beat:    peek.Beat,
			Fields:  append(json.RawMessage(nil), e.Payload...),
		}
		if len(e.Audience) > 0 {
			out[i].Audience = make([]string, len(e.Audience))
			for j, member := range e.Audience {
				out[i].Audience[j] = string(member)
			}
		}
	}
	return out
}

// commitRecord is the record batch of one commit: every beat appended at or
// after from (the scope's commit cursor, [writeScope.deltaFrom]), read from
// the LIVE record before the save-point ToData trims it (see
// [Manager.commit]). next is the first seq the batch does not hold: where the
// cursor moves once this commit's save lands; with nothing read, it is from.
// newest is the newest record id the save will hold, "" for an empty record.
func commitRecord(scope *writeScope, from uint64) (events []RecordEvent, next uint64, newest string) {
	read, err := scope.enc.ReadRecord(&encounter.ReadRecordInput{})
	if err != nil {
		return nil, from, "" // best effort: the record is still the truth, and readable
	}
	next = from
	if n := len(read.Entries); n > 0 {
		newest = read.Entries[n-1].ID
		if read.Entries[n-1].Seq+1 > next {
			next = read.Entries[n-1].Seq + 1
		}
	}
	cut := len(read.Entries)
	for i, e := range read.Entries {
		if e.Seq >= from {
			cut = i
			break
		}
	}
	return recordEvents(scope.session, read.Entries[cut:]), next, newest
}

// deliverRecord hands one commit's record batch to the record stream, after
// the save (S9) and best effort (S10).
func (m *Manager) deliverRecord(ctx context.Context, events []RecordEvent) error {
	if len(events) == 0 {
		return nil
	}
	return m.record.PublishRecord(ctx, events) // best effort; catch-up is Record after the last id
}

// logStands tells the host, one warning per stand on its Logger, what the
// encounter recorded for it and told to nobody ([encounter.BeatStandDiagnostic],
// Kirk's ruling 26a): the member, the cause the table was told under, and the
// engine's own sentence. It reads the commit's own batch ([commitRecord], the
// entries after the commit cursor), after the save lands, so each stand is
// told exactly once and only a stand that happened is told. This is the only
// place the host hears of a stand: no driver logs one itself.
func (m *Manager) logStands(batch []RecordEvent) {
	for _, e := range batch {
		if e.Beat != encounter.BeatStandDiagnostic {
			continue
		}
		var stand struct {
			Member     string `json:"member"`
			Cause      string `json:"cause"`
			Diagnostic string `json:"diagnostic"`
		}
		if err := json.Unmarshal(e.Fields, &stand); err != nil {
			m.log().Warn("creature stands", "session", e.Session, "record", e.ID, "unreadable", err.Error())
			continue
		}
		m.log().Warn("creature stands", "session", e.Session, "member", stand.Member,
			"cause", stand.Cause, "diagnostic", stand.Diagnostic)
	}
}
