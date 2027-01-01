// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

const walkReplayCutTag = "walk_replay_cut"

type walkReplayInput struct {
	recipient encounter.MemberID
	source    record.Entry   // the original authorized direct movement beat
	entries   []record.Entry // all original entries for the same action after it
}

type standAloneWalk struct {
	mover   string
	from    spatial.Position
	to      spatial.Position
	own     bool
	visible []spatial.Position
	sight   *Sighting
}

type walkCutPoint struct {
	X *float64 `json:"x"`
	Y *float64 `json:"y"`
}

func (p *walkCutPoint) position() (spatial.Position, error) {
	if p == nil || p.X == nil || p.Y == nil {
		return spatial.Position{}, fmt.Errorf("walk replay: missing position")
	}
	return spatial.Position{X: *p.X, Y: *p.Y}, nil
}

type retainedWalkCut struct {
	Schema    int                `json:"schema"`
	Recipient encounter.MemberID `json:"recipient"`
	Source    uint64             `json:"source_seq"`
	Mover     string             `json:"mover"`
	From      *walkCutPoint      `json:"from"`
	To        *walkCutPoint      `json:"to"`
	Own       *bool              `json:"own"`
	Visible   []walkCutPoint     `json:"visible"`
	Sight     *struct {
		Seen      json.RawMessage      `json:"seen"`
		Confirmed *uint64              `json:"confirmed_at"`
		Via       []perception.Channel `json:"current_via"`
	} `json:"sight"`
}

// readStandaloneWalk refuses all other same-action effects rather than
// reporting an apparently complete delivery. An authorized legacy landing
// without a matching direct recipient receipt cannot supply its origin.
func readStandaloneWalk(in walkReplayInput) (*standAloneWalk, error) {
	act := in.source.Tags[encounter.ActTag]
	var moved struct {
		Beat   string        `json:"beat"`
		Member string        `json:"member"`
		To     *walkCutPoint `json:"position"`
	}
	if in.recipient == "" || !strings.HasPrefix(act, "move:") || !slices.Contains(in.source.Audience, in.recipient) ||
		!decodeWalkObject(in.source.Payload, &moved) || moved.Beat != encounter.BeatMoved || moved.Member == "" {
		return nil, fmt.Errorf("walk replay: missing direct stand-alone landing")
	}
	destination, err := moved.To.position()
	if err != nil {
		return nil, err
	}
	var cut *retainedWalkCut
	seen := make(map[encounter.MemberID]bool)
	last := in.source.Seq
	for _, row := range in.entries {
		var receipt retainedWalkCut
		if row.Seq != last+1 || row.At != in.source.At || len(row.Audience) != 0 || row.Tags[encounter.ActTag] != act ||
			row.Tags["tag"] != walkReplayCutTag || !decodeWalkObject(row.Payload, &receipt) || receipt.Schema != 1 ||
			receipt.Source != in.source.Seq || receipt.Mover != moved.Member || receipt.Recipient == "" || seen[receipt.Recipient] ||
			!slices.Contains(in.source.Audience, receipt.Recipient) {
			return nil, fmt.Errorf("walk replay: unsupported or mislinked landing result")
		}
		last = row.Seq
		seen[receipt.Recipient] = true
		if receipt.Recipient == in.recipient {
			cut = &receipt
		}
	}
	if cut == nil || cut.Own == nil || *cut.Own != (cut.Mover == string(in.recipient)) {
		return nil, fmt.Errorf("walk replay: no complete result for this seat")
	}
	return projectStandaloneWalk(cut, destination)
}

func projectStandaloneWalk(cut *retainedWalkCut, destination spatial.Position) (*standAloneWalk, error) {
	from, fromErr := cut.From.position()
	to, toErr := cut.To.position()
	if fromErr != nil || toErr != nil || from == to || to != destination {
		return nil, fmt.Errorf("walk replay: invalid witnessed endpoints")
	}
	out := &standAloneWalk{mover: cut.Mover, from: from, to: to, own: *cut.Own}
	for _, raw := range cut.Visible {
		cell, err := raw.position()
		if err != nil {
			return nil, err
		}
		out.visible = append(out.visible, cell)
	}
	if out.own {
		if cut.Sight != nil || !slices.Contains(out.visible, to) {
			return nil, fmt.Errorf("walk replay: incomplete owner result")
		}
		return out, nil
	}
	if cut.Sight == nil || cut.Sight.Confirmed == nil || !slices.Equal(cut.Sight.Via, []perception.Channel{perception.Sight}) {
		return nil, fmt.Errorf("walk replay: incomplete witness result")
	}
	projected := projectSeen(perception.Sight, cut.Sight.Seen)
	if projected == nil || projected.Position != to {
		return nil, fmt.Errorf("walk replay: witness position disagrees with landing")
	}
	out.sight = &Sighting{Subject: cut.Mover, At: *cut.Sight.Confirmed, Status: "current", Channel: string(perception.Sight),
		CurrentVia: []string{string(perception.Sight)}, Seen: projected}
	return out, nil
}

func decodeWalkObject[T any](payload []byte, out *T) bool {
	dec := json.NewDecoder(bytes.NewReader(payload))
	dec.DisallowUnknownFields()
	return json.Valid(payload) && dec.Decode(out) == nil
}
