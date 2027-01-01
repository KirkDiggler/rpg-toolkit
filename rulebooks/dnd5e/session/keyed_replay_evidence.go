// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

const (
	unlockReplayCutTag   = "unlock_replay_cut"
	unlockReplaySightTag = "unlock_replay_sight"
	unlockReplayEndTag   = "unlock_replay_end"
)

type keyedReplayEnd struct {
	Schema    int      `json:"schema"`
	SourceSeq uint64   `json:"source_seq"`
	Complete  bool     `json:"complete"`
	Evidence  []uint64 `json:"evidence"`
}

// checkedKeyedReplayEvidence extends the internal projection with the
// encounter's completion receipt. The receipt does not authorize any actor,
// fact or extra audience: those still come only from the original fold.
func checkedKeyedReplayEvidence(in keyedOpeningInput) (*keyedOpening, error) {
	source, _, err := keyedSource(in.record, in.act)
	if err != nil {
		return nil, err
	}
	var end *keyedReplayEnd
	var evidence []uint64
	for _, row := range in.record {
		if row.Tags[encounter.ActTag] != in.act {
			continue
		}
		switch row.Tags["tag"] {
		case unlockObservationTag, unlockReplayCutTag, unlockReplaySightTag:
			if end != nil || !privateAfterSource(row, source) ||
				(len(evidence) > 0 && row.Seq <= evidence[len(evidence)-1]) {
				return nil, fmt.Errorf("keyed replay: evidence outside its source and closure")
			}
			evidence = append(evidence, row.Seq)
		case unlockReplayEndTag:
			if end != nil || !privateAfterSource(row, source) ||
				(len(evidence) > 0 && row.Seq <= evidence[len(evidence)-1]) {
				return nil, fmt.Errorf("keyed replay: misordered or repeated closure")
			}
			end = &keyedReplayEnd{}
			if err := decodeReplayEnd(row, end); err != nil {
				return nil, err
			}
		}
	}
	if end == nil || end.SourceSeq != source.Seq || !end.Complete || !slices.Equal(end.Evidence, evidence) {
		return nil, fmt.Errorf("keyed replay: missing or incomplete operation evidence")
	}
	return projectKeyedOpening(in)
}

func privateAfterSource(row, source record.Entry) bool {
	return row.Seq > source.Seq && row.At >= source.At && len(row.Audience) == 0
}

func decodeReplayEnd(row record.Entry, end *keyedReplayEnd) error {
	dec := json.NewDecoder(bytes.NewReader(row.Payload))
	dec.DisallowUnknownFields()
	if !json.Valid(row.Payload) || dec.Decode(end) != nil || end.Schema != 1 {
		return fmt.Errorf("keyed replay: invalid operation closure")
	}
	return nil
}
