// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// stand.go is Kirk's ruling 26a (rpg-project#1949): ONE NAMED ANSWER the
// encounter accepts from any creature's turn, "this creature stands, and here
// is why" — a sentence for the table and a diagnostic for the host.
//
// THE ANSWER IS A [Pass] THAT NAMES ITS CAUSE, ITS SENTENCE AND ITS
// DIAGNOSTIC. A Pass that names its cause was already the told stand (a
// [BeatStayed] with Cause and Why); the ruling adds the host's half, so the
// stand grew one field rather than a second intent beside it that would tell
// the same stayed beat by another road. A driver that hits a problem that
// would repeat every time it is asked returns this stand; the turn ends, and
// the fight goes on.
//
// NOT "ANY DRIVER ERROR STANDS". An error from [Driver.Act] still fails the
// caller's verb, because a driver's error can be a fault (a store that cannot
// be read, no dice), and standing a creature on a fault is failing silent.
// Only a driver that KNOWS its problem is a deterministic shape problem
// returns the stand, and the encounter's own drivers do so for exactly one
// shape: an answer that cannot be carried out ([unworkableStand]).
//
// THE HOST'S DIAGNOSTIC IS A RECORD BEAT TOLD TO NOBODY ([BeatStandDiagnostic]),
// the seam the encounter already gives the host for what no player may read:
// the behaviour records (`behavior_config`, `behavior_decision`,
// `behavior_work`) are written the same way, and [Encounter.ReadRecord] is
// the host's read of them. The encounter keeps no logger; the host reads the
// record after the verb and logs what it finds.

// standUnworkable is the cause a creature's stand names when the encounter's
// own driver could not work its turn out.
var standUnworkable = core.Ref{Module: "encounter", Type: "turn", ID: "unworkable"}

// standUnworkableWhy is the table's sentence for that stand: plain words, no
// ids, no field names, no coordinates.
const standUnworkableWhy = "it stands, unable to work out what to do"

// unworkableStand is the stand for an answer that was picked and cannot be
// carried out, or false when err is anything else. driver names who asked
// ("table driver \"goblin\"", "behaviors \"m-lost\""), pick is what fired
// (never nil: both callers hold a pick that fired).
//
// THE ONE SHAPE, AND ONLY IT: [IntentForAnswer]'s [ErrBadAnswer], an
// answer with no word it can translate under `time`. Every door refuses such
// a row ([validateTable]), so it arrives only as a blob past them, or from a
// word the dialect gained without a translation, and it would be refused in
// the same words every time the creature's turn came round. Everything else a
// driver can fail with is a fault, and fails.
func unworkableStand(driver string, pick *behavior.PickOutput, err error) (Pass, bool) {
	if !errors.Is(err, ErrBadAnswer) {
		return Pass{}, false
	}

	return Pass{
		Cause: standUnworkable,
		Why:   standUnworkableWhy,
		Diagnostic: fmt.Sprintf("%s: its %q table, entry %s: %q under `time` cannot be carried out",
			driver, pick.Key, entryAt(pick), answerWord(pick.Answer)),
	}, true
}

// entryAt is where in its table a pick's row sits, as "3" or "3.1" down
// through groups: its Path, which every pick that fired has.
func entryAt(pick *behavior.PickOutput) string {
	parts := make([]string, len(pick.Path))
	for i, at := range pick.Path {
		parts[i] = strconv.Itoa(at)
	}

	return strings.Join(parts, ".")
}

// appendStandDiagnostic writes the host's half of a stand: one record entry
// told to nobody ([BeatStandDiagnostic]).
func (e *Encounter) appendStandDiagnostic(member MemberID, cause core.Ref, diagnostic string) error {
	payload, err := json.Marshal(map[string]any{
		"beat":       BeatStandDiagnostic,
		"member":     string(member),
		"cause":      cause.String(),
		"diagnostic": diagnostic,
	})
	if err != nil {
		return fmt.Errorf("stand diagnostic: %w", err)
	}
	// EMPTY AUDIENCE IS THE POINT: the host's words, for the host's read.
	if _, err := e.appendBeat(&record.AppendInput{
		At:      uint64(e.clock.ToData().HighWater),
		Tags:    map[string]string{"tag": BeatStandDiagnostic},
		Payload: payload,
	}); err != nil {
		return fmt.Errorf("stand diagnostic: %w", err)
	}

	return nil
}
