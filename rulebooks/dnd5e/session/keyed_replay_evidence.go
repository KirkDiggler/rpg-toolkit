// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// checkedKeyedReplayEvidence extends the internal projection with the
// encounter's completion receipt. The receipt does not authorize any actor,
// fact or extra audience: those still come only from the original fold.
func checkedKeyedReplayEvidence(in keyedOpeningInput) (*keyedOpening, error) {
	source, _, err := keyedSource(in.record, in.act)
	if err != nil {
		return nil, err
	}
	var end *encounter.UnlockReplayEnd
	var evidence []uint64
	for _, row := range in.record {
		if row.Tags[encounter.ActTag] != in.act {
			continue
		}
		switch row.Tags["tag"] {
		case encounter.UnlockObservationTag, encounter.UnlockReplayCutTag, encounter.UnlockReplaySightTag:
			if end != nil || !privateAfterSource(row, source) ||
				(len(evidence) > 0 && row.Seq <= evidence[len(evidence)-1]) {
				return nil, fmt.Errorf("keyed replay: evidence outside its source and closure")
			}
			evidence = append(evidence, row.Seq)
		case encounter.UnlockReplayEndTag:
			if end != nil || !privateAfterSource(row, source) ||
				(len(evidence) > 0 && row.Seq <= evidence[len(evidence)-1]) {
				return nil, fmt.Errorf("keyed replay: misordered or repeated closure")
			}
			end, err = encounter.ReadUnlockReplayEnd(row)
			if err != nil {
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
