// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// UnlockReplayCut is a recipient's retained atlas and the sequence of its
// layout beat (cells or concealment). It is not an audience grant.
type UnlockReplayCut struct {
	Recipient           MemberID
	SourceSeq, FloorSeq uint64
	Atlas               Atlas
}

// ReadUnlockReplayCut decodes a private layout receipt, including orientation.
// The caller still matches the source, floor beat, and authorized recipient.
func ReadUnlockReplayCut(entry record.Entry) (*UnlockReplayCut, error) {
	var cut unlockReplayAtlas
	if !decodeReplayEntry(entry, UnlockReplayCutTag, &cut) || cut.Schema != 1 || cut.Recipient == "" ||
		cut.SourceSeq == 0 || cut.FloorSeq <= cut.SourceSeq || cut.FloorSeq >= entry.Seq || cut.Atlas.Atlas == nil || cut.Atlas.Cells == nil {
		return nil, badReplayEntry(UnlockReplayCutTag)
	}
	orientation, err := orientationFromData(string(cut.Atlas.Orientation))
	if err != nil {
		return nil, badReplayEntry(UnlockReplayCutTag)
	}
	cut.Atlas.Atlas.Orientation = orientation
	return &UnlockReplayCut{Recipient: cut.Recipient, SourceSeq: cut.SourceSeq, FloorSeq: cut.FloorSeq, Atlas: *cut.Atlas.Atlas}, nil
}

// ReadUnlockReplaySight decodes private sight coverage; missing flags are not false.
func ReadUnlockReplaySight(entry record.Entry) (*UnlockReplaySight, error) {
	var sight UnlockReplaySight
	wire := struct {
		*UnlockReplaySight
		Swept       *bool `json:"swept"`
		Target      *bool `json:"target_changed"`
		Unsupported *bool `json:"unsupported"`
	}{UnlockReplaySight: &sight}
	if !decodeReplayEntry(entry, UnlockReplaySightTag, &wire) || sight.Schema != 1 || sight.Recipient == "" || sight.SourceSeq == 0 ||
		!unlockLookPhase(sight.Phase) || wire.Swept == nil || wire.Target == nil || wire.Unsupported == nil {
		return nil, badReplayEntry(UnlockReplaySightTag)
	}
	sight.Swept, sight.Target, sight.Unsupported = *wire.Swept, *wire.Target, *wire.Unsupported
	return &sight, nil
}

// ReadUnlockReplayEnd decodes a private closure; it does not establish that
// the listed evidence is still present or applies to this recipient.
func ReadUnlockReplayEnd(entry record.Entry) (*UnlockReplayEnd, error) {
	var end UnlockReplayEnd
	wire := struct {
		*UnlockReplayEnd
		Complete *bool `json:"complete"`
	}{UnlockReplayEnd: &end}
	if !decodeReplayEntry(entry, UnlockReplayEndTag, &wire) || end.Schema != 1 || wire.Complete == nil || end.SourceSeq == 0 {
		return nil, badReplayEntry(UnlockReplayEndTag)
	}
	end.Complete = *wire.Complete
	return &end, nil
}

// ReadUnlockObservation decodes a private keyed look without consulting live sight.
func ReadUnlockObservation(entry record.Entry) (*UnlockObservation, error) {
	var out UnlockObservation
	wire := struct {
		*UnlockObservation
		Visible []replayPoint `json:"visible"`
		Door    *struct {
			UnlockDoorObservation
			At *uint64 `json:"at"`
		} `json:"door"`
	}{UnlockObservation: &out}
	if !decodeReplayEntry(entry, UnlockObservationTag, &wire) || out.Schema != 1 || out.Recipient == "" || out.SourceSeq == 0 ||
		!unlockLookPhase(out.Phase) || (wire.Door == nil && len(wire.Visible) == 0) || (wire.Visible != nil && len(wire.Visible) == 0) {
		return nil, badReplayEntry(UnlockObservationTag)
	}
	var ok bool
	out.Visible, ok = replayPositions(wire.Visible)
	if !ok {
		return nil, badReplayEntry(UnlockObservationTag)
	}
	if wire.Door != nil {
		door := wire.Door.UnlockDoorObservation
		if wire.Door.At == nil || *wire.Door.At > entry.At || door.ID == "" || door.CurrentVia == nil ||
			(door.State != DoorOpen && door.State != DoorClosed && door.State != DoorLocked) ||
			(len(door.CurrentVia) != 0 && !slices.Equal(door.CurrentVia, []perception.Channel{perception.Sight})) {
			return nil, badReplayEntry(UnlockObservationTag)
		}
		door.At = *wire.Door.At
		out.Door = &door
	}
	return &out, nil
}

// ReadWalkReplayCut validates the private receipt without substituting a live
// sighting. The caller still matches its source and Story audience.
func ReadWalkReplayCut(entry record.Entry) (*WalkReplayCut, error) {
	var out WalkReplayCut
	wire := struct {
		*WalkReplayCut
		From    *replayPoint  `json:"from"`
		To      *replayPoint  `json:"to"`
		Own     *bool         `json:"own"`
		Visible []replayPoint `json:"visible"`
		Sight   *struct {
			WalkReplaySight
			Confirmed *uint64 `json:"confirmed_at"`
		} `json:"sight"`
	}{WalkReplayCut: &out}
	if !decodeReplayEntry(entry, WalkReplayCutTag, &wire) || out.Schema != 1 || out.Source == 0 ||
		out.Recipient == "" || out.Mover == "" || !wire.From.present() || !wire.To.present() || wire.Own == nil ||
		*wire.Own != (out.Recipient == out.Mover) {
		return nil, badReplayEntry(WalkReplayCutTag)
	}
	out.From, out.To, out.Own = wire.From.position(), wire.To.position(), *wire.Own
	var ok bool
	out.Visible, ok = replayPositions(wire.Visible)
	if !ok || out.From == out.To {
		return nil, badReplayEntry(WalkReplayCutTag)
	}
	if out.Own {
		if wire.Sight != nil || !slices.Contains(out.Visible, out.To) {
			return nil, badReplayEntry(WalkReplayCutTag)
		}
		return &out, nil
	}
	if wire.Sight == nil || wire.Sight.Confirmed == nil || !slices.Equal(wire.Sight.Via, []perception.Channel{perception.Sight}) {
		return nil, badReplayEntry(WalkReplayCutTag)
	}
	seen, ok := DecodeSightTestimony(wire.Sight.Payload)
	if !ok || seen.State != LocationKnown || seen.Position != out.To || seen.Statuses != nil || seen.HoldsDoor != "" {
		return nil, badReplayEntry(WalkReplayCutTag)
	}
	out.Sight = &wire.Sight.WalkReplaySight
	out.Sight.Confirmed = *wire.Sight.Confirmed
	return &out, nil
}

type replayPoint struct {
	X *float64 `json:"x"`
	Y *float64 `json:"y"`
}

func (p *replayPoint) present() bool             { return p != nil && p.X != nil && p.Y != nil }
func (p replayPoint) position() spatial.Position { return spatial.Position{X: *p.X, Y: *p.Y} }

func replayPositions(points []replayPoint) ([]spatial.Position, bool) {
	if points == nil {
		return nil, true
	}
	out := make([]spatial.Position, 0, len(points))
	for _, point := range points {
		if !point.present() {
			return nil, false
		}
		out = append(out, point.position())
	}
	return out, true
}

func unlockLookPhase(phase string) bool { return phase == "opening" || phase == "wake" }

func decodeReplayEntry(entry record.Entry, tag string, out any) bool {
	dec := json.NewDecoder(bytes.NewReader(entry.Payload))
	dec.DisallowUnknownFields()
	return entry.Tags["tag"] == tag && len(entry.Audience) == 0 && json.Valid(entry.Payload) && dec.Decode(out) == nil
}

func badReplayEntry(tag string) error {
	return fmt.Errorf("invalid %s receipt: %w", tag, ErrInvalidData)
}
