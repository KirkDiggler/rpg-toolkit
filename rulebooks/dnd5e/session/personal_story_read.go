// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// PersonalStoryInput selects an authenticated seat and the host's private
// evidence key for one already verified public boundary. An empty key means
// explicit Beginning, not the oldest retained entry.
type PersonalStoryInput struct {
	Session, Member, Player string
	AfterEvidenceID         string
}

// PersonalStoryGap is the reason the supported fold stops, with no information
// about the unavailable interval's length or contents.
type PersonalStoryGap string

const (
	// PersonalStoryMissingSource marks absent or unsupported evidence.
	PersonalStoryMissingSource PersonalStoryGap = "missing-source"
	// PersonalStoryExpired marks an interval lost to retention.
	PersonalStoryExpired PersonalStoryGap = "expired"
)

// PersonalStoryOutput is a supported prefix plus an optional terminal gap.
// Deliveries are complete. A gap does not advance across unsupported history.
type PersonalStoryOutput struct {
	Deliveries []PersonalDelivery
	Gap        PersonalStoryGap
	Index      PersonalStoryIndex
}

// PersonalStoryIndex is host-only evidence for stable opaque allocation. An
// allocation is not issuance. Keys span every supported delivery in this
// retained run, including ones unavailable across a gap. The read's Gap,
// rather than index contents, decides which deliveries may actually be sent.
type PersonalStoryIndex struct {
	RunEvidenceID string
	DeliveryKeys  []string
}

// PersonalStory reads retained authorized evidence under one session guard.
// It saves nothing and does not mint public tokens.
func (m *Manager) PersonalStory(ctx context.Context, in *PersonalStoryInput) (*PersonalStoryOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	release, err := m.acquireSession(ctx, in.Session)
	if err != nil {
		return nil, err
	}
	defer release()
	enc, data, err := m.openWithRecord(ctx, in.Session)
	if err != nil {
		return nil, err
	}
	if _, err := m.personalOwner(ctx, &PersonalCheckpointInput{Session: in.Session, Member: in.Member, Player: in.Player}); err != nil {
		return nil, err
	}
	reader, err := personalReplayFor(enc, data, encounter.MemberID(in.Member))
	if err != nil {
		return nil, err
	}
	out := reader.after(in.AfterEvidenceID)
	out.Index = reader.index()
	return out, nil
}

type personalReplay struct {
	recipient encounter.MemberID
	dungeon   string
	record    []record.Entry
	story     []storyEntry
	roster    encounter.RosterView
}

func personalReplayFor(enc *encounter.Encounter, data *SessionData, member encounter.MemberID) (*personalReplay, error) {
	read, err := enc.ReadRecord(&encounter.ReadRecordInput{})
	if err != nil {
		return nil, translate(err)
	}
	var readErr error
	cache := make(map[encounter.MemberID][]record.Entry)
	storyOf := func(id encounter.MemberID) []record.Entry {
		entries, ok := cache[id]
		if !ok {
			var err error
			entries, err = enc.Story(&encounter.StoryInput{Audience: id})
			if err != nil && readErr == nil {
				readErr = err
			}
			cache[id] = entries
		}
		return entries
	}
	roster := enc.RosterView()
	if !slices.ContainsFunc(roster.Members, func(row encounter.RosterMember) bool { return row.ID == member && row.Kind == encounter.KindPlayer }) {
		return nil, ErrNotSeated
	}
	party := rosterParty(enc.Sharing(), roster.Members)
	party.departedFrom(roster.EverMembers, storyOf)
	story := party.storyFor(member, storyOf(member), storyOf)
	if readErr != nil {
		return nil, translate(readErr)
	}
	return &personalReplay{recipient: member, dungeon: data.Dungeon, record: read.Entries, story: story, roster: roster}, nil
}

func (r *personalReplay) head() (string, error) {
	if len(r.record) == 0 {
		return "", ErrUnavailablePersonalCheckpoint
	}
	start, end := r.actionAt(len(r.record) - 1)
	deliveries, err := r.project(start, end)
	if err != nil || len(deliveries) == 0 {
		return "", fmt.Errorf("%w: current head has no supported complete delivery", ErrUnavailablePersonalCheckpoint)
	}
	return deliveries[len(deliveries)-1].EvidenceID, nil
}

func (r *personalReplay) after(id string) *PersonalStoryOutput {
	out := &PersonalStoryOutput{}
	if id == "" {
		// Start/arrivals and Hold do not have complete recorded results in
		// this implementation. Beginning never silently skips past them.
		out.Gap = PersonalStoryMissingSource
		if len(r.record) > 0 && r.record[0].Seq > 1 {
			out.Gap = PersonalStoryExpired
		}
		return out
	}
	idx := slices.IndexFunc(r.record, func(row record.Entry) bool { return row.ID == id })
	if idx < 0 {
		out.Gap = PersonalStoryMissingSource
		if len(r.record) > 0 && r.record[0].Seq > 1 && id < r.record[0].ID {
			out.Gap = PersonalStoryExpired
		}
		return out
	}
	start, end := r.actionAt(idx)
	deliveries, err := r.project(start, end)
	if err != nil {
		out.Gap = PersonalStoryMissingSource
		return out
	}
	boundary := slices.IndexFunc(deliveries, func(delivery PersonalDelivery) bool { return delivery.EvidenceID == id })
	if boundary < 0 {
		out.Gap = PersonalStoryMissingSource
		return out
	}
	out.Deliveries = append(out.Deliveries, deliveries[boundary+1:]...)
	for end < len(r.record) {
		start, end = r.actionAt(end)
		deliveries, err := r.project(start, end)
		if err != nil || len(deliveries) == 0 {
			out.Gap = PersonalStoryMissingSource
			return out
		}
		out.Deliveries = append(out.Deliveries, deliveries...)
	}
	return out
}

func (r *personalReplay) index() PersonalStoryIndex {
	var out PersonalStoryIndex
	if len(r.record) == 0 || r.record[0].Seq != 1 || peekBeat(r.record[0].Payload) != encounter.BeatSceneOpened {
		return out // never mistake a truncated prefix for a new run
	}
	out.RunEvidenceID = r.record[0].ID
	for i := 0; i < len(r.record); {
		start, end := r.actionAt(i)
		i = end
		deliveries, err := r.project(start, end)
		if err != nil {
			continue // allocate only supported keys; the cursor cannot traverse a gap
		}
		for _, delivery := range deliveries {
			out.DeliveryKeys = append(out.DeliveryKeys, delivery.EvidenceID)
		}
	}
	return out
}

func (r *personalReplay) actionAt(idx int) (int, int) {
	act := r.record[idx].Tags[encounter.ActTag]
	start, end := idx, idx+1
	for start > 0 && r.record[start-1].Tags[encounter.ActTag] == act {
		start--
	}
	for end < len(r.record) && r.record[end].Tags[encounter.ActTag] == act {
		end++
	}
	return start, end
}

func (r *personalReplay) project(start, end int) ([]PersonalDelivery, error) {
	if end <= start {
		return nil, errors.New("empty action cut")
	}
	from := r.record[start]
	act := from.Tags[encounter.ActTag]
	switch {
	case strings.HasPrefix(act, "unlock:"):
		return readKeyedDeliveries(keyedOpeningInput{act: act, recipient: r.recipient, record: r.record, story: r.story, roster: r.roster}, r.dungeon)
	case strings.HasPrefix(act, "move:"):
		walk, err := readStandaloneWalk(walkReplayInput{recipient: r.recipient, source: from, entries: r.record[start+1 : end]})
		if err != nil {
			return nil, err
		}
		return []PersonalDelivery{{EvidenceID: from.ID, ActionEvidence: act, At: from.At, Walk: &PersonalWalkDelivery{
			Mover: walk.mover, From: walk.from, To: walk.to, Own: walk.own, Visible: walk.visible, Sight: walk.sight,
		}}}, nil
	default:
		return nil, errors.New("unsupported action cut")
	}
}
