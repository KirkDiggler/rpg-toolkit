// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// thing_hand.go is A ROW HANDS A HELD THING OVER (rpg-project#1496, story
// #1448): a line's row, said to a creature, may have the creature hand its
// speaker a prop it holds ([Consequence.Prop]), or have the speaker hand the
// creature one they hold ([TakeGrant.Prop]). Two living parties and one thing:
// the prop MOVES, in the one journal fact a transfer writes ([holdings.holdProp],
// the fact [Encounter.Loot] writes), with the cause "handed". It was off the
// floor already, so no held mark is written, and every reader of holding
// ([Encounter.heldPropsOf], [TriggerHolds], [Encounter.HeldKeyFor]) sees it
// with no change.
//
// NO HOST IS ASKED AND NO SHEET IS READ: a held thing is the encounter's, so
// nothing is returned on the verb's output ([SpeakOutput.HandedOver] is for
// what a sheet holds). What the host sees is the `held` beat, naming the new
// holder and, in `from`, the one it came from.
//
// THE LINE REQUIRES WHAT ITS ROWS HAND OVER, the compiler's doing: a take of a
// prop requires [TriggerHolds] of the speaker, a give of one requires
// [TriggerSpokenToHolds] of the creature. Weighed at the offer and again at a
// verdict's landing by the one door ([Encounter.lineDoor]), a line whose
// requirement stopped being true while its roll waited lands nothing.

// handedCause is the cause a hand-over's holding fact names.
const handedCause = "handed"

// errHandOverNotHeld is a hand-over whose giver does not hold the prop: the
// line door weighs the requirement before any grant lands, so this is only
// reachable by a grant a line did not require.
var errHandOverNotHeld = fmt.Errorf("the one handing it over does not hold it: %w", ErrNoOption)

// checkHandOvers refuses, at construction, what a line hands over that nobody
// could ever meet: a prop the field does not have or nobody can pick up, and,
// on a PROP'S own line, any hand-over or any question about who a creature
// holds (a prop holds nothing and has nobody spoken to).
func (f *field) checkHandOvers(owner string, o Option, ownerIsProp bool) error {
	for _, requires := range o.Requires {
		inner, _ := unwrapNot(requires)
		if _, spoken := inner.(TriggerSpokenToHolds); spoken && ownerIsProp {
			return fmt.Errorf("%s option %q asks what the one spoken to holds, and a prop has nobody spoken to: %w",
				owner, o.ID, errNoGrantTarget)
		}
	}
	for i, g := range o.Grants {
		prop := g.Consequence.Prop
		if t := g.Consequence.Take; t != nil && t.Prop != "" {
			prop = t.Prop
		}
		if prop == "" {
			continue
		}
		switch {
		case ownerIsProp:
			return fmt.Errorf("%s option %q grant %d hands over %q, and a prop cannot hand a thing over: %w",
				owner, o.ID, i, prop, errNoGrantTarget)
		case f.propIndexOf(prop) < 0 && f.placedIndexOf(prop) < 0:
			return fmt.Errorf("%s option %q grant %d hands over %q, which is not a prop of this site: %w",
				owner, o.ID, i, prop, errNoGrantTarget)
		case !f.holdable[prop]:
			return fmt.Errorf("%s option %q grant %d hands over %q, which nobody can pick up: %w",
				owner, o.ID, i, prop, errNoGrantTarget)
		}
	}

	return nil
}

// handOver moves one held prop from one living party to the other, as a row's
// grant, and tells whoever saw it by the `held` beat. The beat comes first and
// what the thing teaches after it, as a pick-up's does.
func (e *Encounter) handOver(prop PropID, from, to MemberID, line recognitionLine) error {
	if from == "" || to == "" {
		return fmt.Errorf("hand over %q: a hand-over is between two parties: %w", prop, ErrNoOption)
	}
	if carrier, held := e.holdings.carrierOf(prop); !held || carrier != from {
		return fmt.Errorf("hand over %q: %q: %w", prop, from, errHandOverNotHeld)
	}
	if err := e.holdings.holdProp(to, prop, handedCause); err != nil {
		return fmt.Errorf("hand over %q: %w", prop, err)
	}
	if err := e.writeHeldFromBeat(prop, from, to, line); err != nil {
		return err
	}

	return e.applyPropReveals(to, prop, line.at)
}

// writeHeldFromBeat tells whoever saw the line that the prop is now the new
// holder's, and whose it was: [BeatHeld] with `from`, a key a pick-up's beat
// does not carry. The line's witnesses hear it, and both parties.
func (e *Encounter) writeHeldFromBeat(prop PropID, from, to MemberID, line recognitionLine) error {
	audience := slices.Clone(line.witnesses)
	for _, m := range []MemberID{line.speaker, from, to} {
		if m != "" && !slices.Contains(audience, m) {
			audience = append(audience, m)
		}
	}
	return e.writeHeldBeat(line.at, audience, to, prop, from)
}

// writeHeldBeat is THE ONE WRITER of the `held` beat: a pick-up, a hand-over
// and a loot all tell it, so a host folding a member's holdings reads one
// shape. holder is who holds the prop now; from is who it came from, written
// only when there is one, so a pick-up off the floor is byte-for-byte what it
// always was.
func (e *Encounter) writeHeldBeat(at uint64, audience []MemberID, holder MemberID, prop PropID, from MemberID) error {
	body := map[string]interface{}{"beat": BeatHeld, "holder": string(holder), "prop": string(prop)}
	if from != "" {
		body["from"] = string(from)
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal held beat: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: audience,
		Tags:     map[string]string{"tag": "hold"},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("append held beat: %w", err)
	}

	return nil
}
