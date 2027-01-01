// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// WalkReplayCutTag identifies private standalone movement evidence.
const WalkReplayCutTag = "walk_replay_cut"

// walkReplayCapture lasts only for one opted-in step. The before holdings
// are used to prove an uninterrupted sightline and check coverage; they do
// not travel with the step. The existing refresh supplies swept visibility.
type walkReplayCapture struct {
	before   map[MemberID][]perception.Holding
	audience []MemberID
	visible  map[MemberID][]spatial.Position
}

func (e *Encounter) beginWalkReplay() (*walkReplayCapture, error) {
	out := &walkReplayCapture{before: make(map[MemberID][]perception.Holding)}
	for _, member := range e.rosterIDs() {
		if !e.revealsTo(member) {
			continue
		}
		held, err := e.intelLog.Held(sightMember(member))
		if err != nil {
			return nil, fmt.Errorf("retain walk origin: %w", err)
		}
		out.before[member] = held
	}
	return out, nil
}

// WalkReplayCut is the retained origin and result of a standalone step.
type WalkReplayCut struct {
	Schema    int                `json:"schema"`
	Recipient MemberID           `json:"recipient"`
	Source    uint64             `json:"source_seq"`
	Mover     MemberID           `json:"mover"`
	From      spatial.Position   `json:"from"`
	To        spatial.Position   `json:"to"`
	Own       bool               `json:"own"`
	Visible   []spatial.Position `json:"visible,omitempty"`
	Sight     *WalkReplaySight   `json:"sight,omitempty"`
}

// WalkReplaySight is the delivered sight of a witness of both endpoints.
type WalkReplaySight struct {
	Payload   json.RawMessage      `json:"seen"`
	Confirmed uint64               `json:"confirmed_at"`
	Via       []perception.Channel `json:"current_via"`
}

// retainWalkReplay covers one unchanged-clock voluntary landing. Any other
// beat, clock change, door crossing, or unsupported holding delta leaves no
// delivery receipt. A reader cannot treat the bare legacy moved as complete.
func (e *Encounter) retainWalkReplay(action executedAction, source, at uint64) error {
	replay := action.replay
	if replay == nil || !strings.HasPrefix(e.CurrentAct(), "move:") || e.Paused() ||
		e.outcome != nil || len(action.doors) != 0 || action.from == action.to ||
		uint64(e.clock.ToData().HighWater) != at {
		return nil
	}
	next, err := e.NextStorySeq()
	if err != nil {
		return err
	}
	if next != source+1 {
		return nil
	}
	mover := action.member.ID
	for _, member := range replay.audience {
		prior, seat := replay.before[member]
		visible, looked := replay.visible[member]
		if !seat || !looked {
			continue
		}
		after, err := e.intelLog.Held(sightMember(member))
		if err != nil {
			return fmt.Errorf("retain walk landing: %w", err)
		}
		oldMover, otherBefore := splitWalkSight(prior, mover)
		newMover, otherAfter := splitWalkSight(after, mover)
		if !reflect.DeepEqual(otherBefore, otherAfter) {
			continue
		}
		cut := WalkReplayCut{Schema: 1, Recipient: member, Source: source, Mover: mover, From: action.from, To: action.to,
			Own: member == mover, Visible: visible}
		if cut.Own && len(visible) == 0 {
			continue // cannot certify own visibility after a placement changed
		}
		if !cut.Own {
			if !continuousWalkSight(oldMover, newMover, action) {
				continue
			}
			payload, err := deliveredSightPayload(newMover.Payload)
			if err != nil {
				return fmt.Errorf("retain witnessed landing: %w", err)
			}
			cut.Sight = &WalkReplaySight{Payload: payload, Confirmed: newMover.Confirmed, Via: newMover.CurrentVia}
		}
		body, err := json.Marshal(cut)
		if err != nil {
			return fmt.Errorf("encode walk cut: %w", err)
		}
		if err := e.appendRecordOnly(WalkReplayCutTag, body, at); err != nil {
			return err
		}
	}
	return nil
}

func splitWalkSight(holdings []perception.Holding, mover MemberID) (perception.Holding, []perception.Holding) {
	others := make([]perception.Holding, 0, len(holdings))
	var found perception.Holding
	for _, row := range holdings {
		if row.Channel == perception.Sight && row.Subject == sightMember(mover) {
			found = row
		} else {
			others = append(others, row)
		}
	}
	return found, others
}

func continuousWalkSight(before, after perception.Holding, action executedAction) bool {
	if !before.CurrentOn(perception.Sight) || !after.CurrentOn(perception.Sight) ||
		!reflect.DeepEqual(before.CurrentVia, after.CurrentVia) {
		return false
	}
	origin, okBefore := DecodeSightTestimony(before.Payload)
	landing, okAfter := DecodeSightTestimony(after.Payload)
	if !okBefore || !okAfter || origin.State != LocationKnown || landing.State != LocationKnown ||
		origin.Position != action.from || landing.Position != action.to {
		return false
	}
	// The step itself turns the walker; other changes to their observed
	// equipment, passage inputs or presentation are not covered by this
	// one-position result. They need separate facts before replay is safe.
	origin.Position, origin.Facing, origin.Heading = landing.Position, landing.Facing, landing.Heading
	return reflect.DeepEqual(origin, landing)
}
