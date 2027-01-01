// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

const (
	// UnlockReplayCutTag identifies a private retained atlas.
	UnlockReplayCutTag = "unlock_replay_cut"
	// UnlockReplaySightTag identifies private observation coverage.
	UnlockReplaySightTag = "unlock_replay_sight"
	// UnlockReplayEndTag identifies the private operation closure.
	UnlockReplayEndTag = "unlock_replay_end"
)

// unlockReplayAtlas belongs to one direct layout change, not to every look.
// The retained Atlas is the existing disclosure at the cut that wrote the
// floor delta, never a second atlas projection or the later world.
type unlockReplayAtlas struct {
	Schema    int           `json:"schema"`
	Recipient MemberID      `json:"recipient"`
	SourceSeq uint64        `json:"source_seq"`
	FloorSeq  uint64        `json:"floor_seq"`
	Atlas     retainedAtlas `json:"atlas"`
}

// The in-memory orientation is a sealed interface. Carry the same spelling
// as the compiled field uses rather than serializing its empty implementation.
type retainedAtlas struct {
	*Atlas
	Orientation OrientationKind
}

func (e *Encounter) retainUnlockAtlas(look *unlockLook, member MemberID, seq, at uint64, atlas Atlas) error {
	if look == nil {
		return nil
	}
	body, err := json.Marshal(unlockReplayAtlas{
		Schema: 1, Recipient: member, SourceSeq: look.sourceSeq, FloorSeq: seq,
		Atlas: retainedAtlas{Atlas: &atlas, Orientation: atlas.Orientation.Kind()},
	})
	if err != nil {
		return fmt.Errorf("retain keyed floor cut: %w", err)
	}
	return e.appendReplayEvidence(look, UnlockReplayCutTag, body, at)
}

// UnlockReplaySight certifies what can be represented by an opening's target
// door testimony and visible-floor result. A change to any other holding is
// not covered by those results. A skipped sweep is an affirmative no-write
// to visibility, not a replacement with an empty set.
type UnlockReplaySight struct {
	Schema      int      `json:"schema"`
	Recipient   MemberID `json:"recipient"`
	SourceSeq   uint64   `json:"source_seq"`
	Phase       string   `json:"phase"`
	MarkerSeq   uint64   `json:"marker_seq,omitempty"`
	Swept       bool     `json:"swept"`
	Target      bool     `json:"target_changed"`
	Unsupported bool     `json:"unsupported"`
}

func (look *unlockLook) inspectReplaySight(member MemberID, delta *perception.Delta, swept, corrected, timeMoved bool) {
	cut := UnlockReplaySight{
		Schema: 1, Recipient: member, SourceSeq: look.sourceSeq, Phase: look.phase,
		Swept: swept, Unsupported: corrected,
	}
	target := sightDoor(look.door)
	changed := func(subject core.EntityID) {
		if subject == target {
			cut.Target = true
		} else {
			cut.Unsupported = true
		}
	}
	for _, first := range delta.FirstContact {
		changed(first.ID)
	}
	for _, subjects := range [][]core.EntityID{delta.Changed, delta.Reacquired, delta.Faded} {
		for _, subject := range subjects {
			changed(subject)
		}
	}
	if timeMoved {
		for _, subject := range delta.Refreshed {
			// Creature sightings publish Confirmed, not only the time their
			// content last changed. Prop and door rows publish Observed.
			if _, creature := subjectID(subject, memberSubjectKind); creature {
				cut.Unsupported = true
			}
		}
	}
	look.replaySight[member] = cut
}

func (e *Encounter) retainReplaySight(look *unlockLook, member MemberID, marker, at uint64) error {
	if look == nil {
		return nil
	}
	cut, ok := look.replaySight[member]
	if !ok {
		return nil
	}
	cut.MarkerSeq = marker
	body, err := json.Marshal(cut)
	if err != nil {
		return fmt.Errorf("retain keyed sight cut: %w", err)
	}
	return e.appendReplayEvidence(look, UnlockReplaySightTag, body, at)
}

// The enclosing operation's closing receipt names all the private observations
// it actually retained, independent of recipient. A consumer can detect a
// missing receipt without mistaking an observation outside the look for a gap.
func (e *Encounter) appendReplayEvidence(look *unlockLook, tag string, body json.RawMessage, at uint64) error {
	entry, err := e.appendBeat(&record.AppendInput{
		At: at, Audience: []MemberID{}, Tags: map[string]string{"tag": tag}, Payload: body,
	})
	if err != nil {
		return err
	}
	*look.replayEvidence = append(*look.replayEvidence, entry.Seq)
	return nil
}

// UnlockReplayEnd identifies a keyed operation and the evidence it retained.
// An incomplete operation may have paused with additional effects pending.
type UnlockReplayEnd struct {
	Schema    int      `json:"schema"`
	SourceSeq uint64   `json:"source_seq"`
	Complete  bool     `json:"complete"`
	Evidence  []uint64 `json:"evidence"`
}

func (e *Encounter) retainUnlockEnd(look *unlockLook) error {
	body, err := json.Marshal(UnlockReplayEnd{
		Schema: 1, SourceSeq: look.sourceSeq, Complete: !e.Paused(), Evidence: *look.replayEvidence,
	})
	if err != nil {
		return fmt.Errorf("retain keyed operation closure: %w", err)
	}
	return e.appendRecordOnly(UnlockReplayEndTag, body, uint64(e.clock.ToData().HighWater))
}
