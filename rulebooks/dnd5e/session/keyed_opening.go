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

// keyedOpeningInput names one unlock act and one player. Record is the
// original retained window (including entries outside this act); story is
// this player's already authorized story from the same window, using the
// normal sharing fold. Roster supplies membership identity, not perception.
// None of these inputs asks the current world for cells or door state.
type keyedOpeningInput struct {
	act       string
	recipient encounter.MemberID
	record    []record.Entry
	story     []storyEntry
	roster    encounter.RosterView
}

type keyedOpening struct {
	// priorFloor is retained layout evidence before the action, in order.
	// Only entries without Via describe the recipient's own floor. Initial
	// layout and trimmed history may not have retained deltas.
	priorFloor []keyedOpeningStep
	steps      []keyedOpeningStep
}

type keyedOpeningStep struct {
	seq       uint64
	at        uint64
	look      *keyedOpeningLook // personal sight only; never shared via Story
	body      ActBody           // authorized DoorAct, Perception or ClockEntry
	perceived *Perceived        // includes Via for a friend's Story evidence
}

type keyedOpeningPhase string

const (
	keyedOpeningLookPhase keyedOpeningPhase = "opening"
	keyedWakeLookPhase    keyedOpeningPhase = "wake"
	unlockObservationTag                    = "unlock_observation"
)

type keyedOpeningLook struct {
	phase   keyedOpeningPhase
	swept   bool               // false retains this opening's previous set
	visible []spatial.Position // nil if this opening has not supplied a set
	door    *keyedOpeningDoor  // nil is no testimony at this cut, not a removal
}

type keyedOpeningDoor struct {
	id         encounter.DoorID
	state      encounter.DoorStateKind
	currentVia []perception.Channel // empty for memory
	at         uint64               // zero is a valid observation time
}

// unlockReceipt is the private wire format of the encounter diagnostic. The
// link authenticates provenance only; no diagnostic field selects an audience
// for the source action or another seat's testimony.
type unlockReceipt struct {
	Schema    int                `json:"schema"`
	Recipient encounter.MemberID `json:"recipient"`
	Source    uint64             `json:"source_seq"`
	Phase     keyedOpeningPhase  `json:"phase"`
	Visible   []struct {
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
	} `json:"visible"`
	Door *struct {
		ID         encounter.DoorID        `json:"id"`
		State      encounter.DoorStateKind `json:"state"`
		CurrentVia []perception.Channel    `json:"current_via"`
		At         *uint64                 `json:"at"`
	} `json:"door"`
}

func readUnlockReceipt(e record.Entry) (unlockReceipt, error) {
	var row unlockReceipt
	dec := json.NewDecoder(bytes.NewReader(e.Payload))
	dec.DisallowUnknownFields()
	if len(e.Audience) != 0 || !json.Valid(e.Payload) || dec.Decode(&row) != nil || row.Schema != 1 ||
		row.Recipient == "" || row.Source == 0 || (row.Phase != keyedOpeningLookPhase && row.Phase != keyedWakeLookPhase) ||
		(row.Door == nil && len(row.Visible) == 0) || (row.Visible != nil && len(row.Visible) == 0) {
		return unlockReceipt{}, fmt.Errorf("keyed opening: invalid observation")
	}
	for _, cell := range row.Visible {
		if cell.X == nil || cell.Y == nil {
			return unlockReceipt{}, fmt.Errorf("keyed opening: incomplete floor coordinate")
		}
	}
	if door := row.Door; door != nil {
		if door.ID == "" || door.At == nil || *door.At > e.At || door.CurrentVia == nil ||
			(door.State != encounter.DoorOpen && door.State != encounter.DoorClosed && door.State != encounter.DoorLocked) ||
			(len(door.CurrentVia) > 0 && !slices.Equal(door.CurrentVia, []perception.Channel{perception.Sight})) {
			return unlockReceipt{}, fmt.Errorf("keyed opening: invalid door testimony")
		}
	}
	return row, nil
}

// keyedSource finds the retained source independently of its audience. The
// action body never leaves this check; a recipient may get a DoorAct only
// from a matching authorized story entry. No fields come from a current door.
func keyedSource(entries []record.Entry, act string) (record.Entry, encounter.DoorID, error) {
	verb, id, ok := strings.Cut(act, ":")
	if !ok || verb != "unlock" || id == "" {
		return record.Entry{}, "", fmt.Errorf("keyed opening: no act for retained source")
	}
	var source record.Entry
	var door encounter.DoorID
	for _, e := range entries {
		if e.Tags[encounter.ActTag] != act || e.Tags["tag"] != encounter.BeatDoor {
			continue
		}
		var head struct {
			Beat    string                  `json:"beat"`
			Door    encounter.DoorID        `json:"door"`
			State   encounter.DoorStateKind `json:"state"`
			Actor   encounter.MemberID      `json:"actor"`
			Beaten  bool                    `json:"beaten"`
			Applied encounter.CheckApproach `json:"applied"`
		}
		if json.Unmarshal(e.Payload, &head) != nil || head.Beat != encounter.BeatDoor {
			return record.Entry{}, "", fmt.Errorf("keyed opening: invalid door source")
		}
		if head.Applied.Key == "" {
			continue
		}
		if source.Seq != 0 || head.Door == "" || head.Actor == "" || !head.Beaten || head.State != encounter.DoorOpen {
			return record.Entry{}, "", fmt.Errorf("keyed opening: invalid or ambiguous retained source")
		}
		source, door = e, head.Door
	}
	if source.Seq == 0 {
		return record.Entry{}, "", fmt.Errorf("keyed opening: missing retained source")
	}
	return source, door, nil
}

// openingPlayers resolves whether an observation's named player actually
// had a seat at that cut. The retained membership history can place departed
// seats; the roster can speak for a starting seat with no retained join.
func openingPlayers(roster encounter.RosterView, entries []record.Entry) func(encounter.MemberID, uint64) bool {
	current := make(map[encounter.MemberID]encounter.MemberKind, len(roster.Members))
	for _, m := range roster.Members {
		current[m.ID] = m.Kind
	}
	moves := map[encounter.MemberID][]membership{}
	for _, m := range membershipsIn(entries) {
		moves[m.member] = append(moves[m.member], m)
	}
	return func(id encounter.MemberID, seq uint64) bool {
		kind := current[id]
		history := moves[id]
		if len(history) > 0 {
			kind = history[0].kind
			for _, m := range history {
				if m.seq > seq {
					break
				}
				kind = m.kind
			}
		}
		return partyMember(kind) && presence(id, history, current[id] != "")(seq)
	}
}

// projectKeyedOpening folds the same original entries before save and after
// reload. Record order, not phase or world time, determines precedence. A
// bad receipt fails closed without handing back even a partial projection.
func projectKeyedOpening(in keyedOpeningInput) (*keyedOpening, error) {
	source, door, err := keyedSource(in.record, in.act)
	if err != nil {
		return nil, err
	}
	playerAt := openingPlayers(in.roster, in.record)
	if !playerAt(in.recipient, source.Seq) {
		return nil, fmt.Errorf("keyed opening: recipient has no player seat at the opening")
	}
	story := make(map[uint64]storyEntry, len(in.story))
	for _, entry := range in.story {
		story[entry.Seq] = entry
	}
	out := &keyedOpening{}
	var visible []spatial.Position
	for _, e := range in.record {
		if e.Tags["tag"] == unlockObservationTag {
			if e.Tags[encounter.ActTag] != in.act {
				if citesOpeningSource(e, source.Seq) {
					return nil, fmt.Errorf("keyed opening: observation names the source under a different act")
				}
				continue
			}
			row, err := readUnlockReceipt(e)
			if err != nil {
				return nil, err
			}
			if err := checkUnlockReceipt(e, row, source, door, playerAt); err != nil {
				return nil, err
			}
			if row.Recipient == in.recipient {
				if row.Visible != nil {
					visible = make([]spatial.Position, len(row.Visible))
					for i, cell := range row.Visible {
						visible[i] = spatial.Position{X: *cell.X, Y: *cell.Y}
					}
				}
				look := &keyedOpeningLook{phase: row.Phase, swept: row.Visible != nil, visible: visible}
				if d := row.Door; d != nil {
					look.door = &keyedOpeningDoor{id: d.ID, state: d.State, currentVia: d.CurrentVia, at: *d.At}
				}
				out.steps = append(out.steps, keyedOpeningStep{seq: e.Seq, at: e.At, look: look})
			}
			continue
		}
		if s, authorized := story[e.Seq]; authorized {
			if err := out.addOpeningStory(in, source, e, s); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// citesOpeningSource catches a receipt that names this opening's source but
// is filed outside its act. It need not decode receipts for other acts.
func citesOpeningSource(e record.Entry, source uint64) bool {
	var head struct {
		Source uint64 `json:"source_seq"`
	}
	return json.Unmarshal(e.Payload, &head) == nil && head.Source == source
}

func checkUnlockReceipt(e record.Entry, row unlockReceipt, source record.Entry, door encounter.DoorID,
	playerAt func(encounter.MemberID, uint64) bool) error {
	if row.Source != source.Seq || e.Seq <= source.Seq || (row.Door != nil && row.Door.ID != door) ||
		(row.Phase == keyedOpeningLookPhase && e.At != source.At) || (row.Phase == keyedWakeLookPhase && e.At <= source.At) {
		return fmt.Errorf("keyed opening: observation does not match its retained source")
	}
	if !playerAt(row.Recipient, e.Seq) {
		return fmt.Errorf("keyed opening: observation does not name a player seat at its cut")
	}
	return nil
}

// addOpeningStory uses the existing piece fold, not a second reader of
// layout/door actions. A direct layout delta is eligible for priorFloor;
// shared layout and shared attributed actions retain their Via in steps.
func (out *keyedOpening) addOpeningStory(in keyedOpeningInput, source, e record.Entry, s storyEntry) error {
	beat := peekBeat(e.Payload)
	floor := isOpeningFloor(beat)
	before := e.Seq < source.Seq
	if before && !floor {
		return nil
	}
	if !before && (e.Tags[encounter.ActTag] != in.act || (!floor && e.Seq != source.Seq && beat != encounter.BeatTick)) {
		return nil
	}
	observer := in.recipient
	if s.via != nil {
		observer = s.observer
		if !slices.Contains(s.via, observer) || slices.Contains(s.via, in.recipient) {
			return fmt.Errorf("keyed opening: invalid shared story association")
		}
	}
	if observer == "" || !slices.Contains(e.Audience, observer) || e.ID != s.ID || e.At != s.At ||
		e.Tags[encounter.ActTag] != s.Tags[encounter.ActTag] || !bytes.Equal(e.Payload, s.Payload) {
		return fmt.Errorf("keyed opening: story entry does not match its recorded audience or content")
	}
	for _, p := range entryPieces(string(in.recipient), in.act, s) {
		if p.undecoded != "" || p.body == nil {
			return fmt.Errorf("keyed opening: unreadable authorized story evidence")
		}
		step := keyedOpeningStep{seq: e.Seq, at: e.At, body: p.body, perceived: p.perceived}
		if before {
			out.priorFloor = append(out.priorFloor, step)
		} else {
			out.steps = append(out.steps, step)
		}
	}
	return nil
}

func isOpeningFloor(beat string) bool {
	switch beat {
	case encounter.BeatCellsRevealed, encounter.BeatConcealmentRevealed,
		encounter.BeatRoomRevealed: //nolint:staticcheck // retained legacy layout
		return true
	}
	return false
}
