// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/mind/machine"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
)

// status_landing.go is A CREATURE'S OWN MACHINE HEARING OF A STATUS AT ONCE
// (rpg-project#1656, ruling 38 on rpg-project#851). The session reads what a
// verb changed on a creature's sheet and calls [Encounter.LandStatusChanges]
// with it, before anything is saved: each change steps his machine on
// `status_given:<id>` or `status_ended:<id>` AT ONCE, as a told topic does
// ([Encounter.react]), and a row of his on the moment may answer, carried out
// as the world carries out any of his answers. THE TWO MACHINES NEVER TOUCH:
// nothing here reads a status; the session is the courier.

// StatusChange is one status given to or ended on a member in a verb: its id
// (a site status's, or a rulebook condition's), which way, and who gave it
// when anybody did.
type StatusChange struct {
	// ID is the status's id.
	ID string
	// Ended is true for a status that ended, false for one given.
	Ended bool
	// Giver is the member who gave it, empty when nothing did (an end, a lapse).
	// A moment about no one names no one: a row's answer is then said to nobody.
	Giver MemberID
}

// LandStatusChangesInput is what changed for one member.
type LandStatusChangesInput struct {
	// Member is the creature whose machine is told.
	Member MemberID
	// Changes are what changed on his sheet over the verb.
	Changes []StatusChange
}

// The reasons a change is skipped, in the output and the record.
const (
	// StatusSkipNoMachine: the member runs no machine (a player's character,
	// or a creature with no behaviours).
	StatusSkipNoMachine = "no_machine"
	// StatusSkipNobodyListens: no step of his waits on the moment.
	StatusSkipNobodyListens = "nobody_listens"
	// StatusSkipCannotStep: he is down or in a fight, so the world does not
	// step him ([Encounter.Land]'s rule); he reads the status at his next step.
	StatusSkipCannotStep = "cannot_step"
)

// StatusSkipped is a change that landed nothing and why.
type StatusSkipped struct {
	Change StatusChange
	Why    string
}

// LandStatusChangesOutput is what landed and what did not.
type LandStatusChangesOutput struct {
	// Landed are the changes his machine was told, in the order landed.
	Landed []StatusChange
	// Skipped are the changes that landed nothing, in order, each with its
	// reason.
	Skipped []StatusSkipped
	// GivenDuring are the statuses given while carrying out the answers of
	// these landings (a state that gives one on entering): still due for the
	// session to apply as always ([Encounter.TakeDueStatuses]), and landed as
	// no moment in this verb: the loop guard, one pass per verb. Each is named
	// in a record-only [BeatStatusLandingCut] entry.
	GivenDuring []DueStatus
}

// LandStatusChanges steps one member's machine on each status change: ends
// before gives, each by id, once per status. A change nothing waits on, for a
// creature with no machine, or for one down or in a fight lands nothing and
// refuses nothing: it is reported in [LandStatusChangesOutput.Skipped] (and
// traced, record only, when it is a creature the world would not step).
//
// A STATUS STANDS WHATEVER THE LANDING DOES: this verb never takes a status
// back. A status given while carrying out an answer is the session's to apply
// as always and lands no moment in this call.
//
// Errors: [ErrNilInput], [ErrNotMember] for an unknown member or giver,
// [ErrInvalidData] for a change with no id, and what a machine's step refuses.
func (e *Encounter) LandStatusChanges(in *LandStatusChangesInput) (*LandStatusChangesOutput, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	m, ok := e.members[in.Member]
	if !ok {
		return nil, fmt.Errorf("land status changes: %q: %w", in.Member, ErrNotMember)
	}
	for _, c := range in.Changes {
		if strings.TrimSpace(c.ID) == "" {
			return nil, fmt.Errorf("land status changes: names a status with no id: %w", ErrInvalidData)
		}
		if c.Giver != "" {
			if _, ok := e.members[c.Giver]; !ok {
				return nil, fmt.Errorf("land status changes: the giver %q: %w", c.Giver, ErrNotMember)
			}
		}
	}
	out := &LandStatusChangesOutput{}
	before := len(e.dueStatuses)
	for _, c := range orderedStatusChanges(in.Changes) {
		why, err := e.landStatusChange(m, c)
		if err != nil {
			return out, err
		}
		if why != "" {
			out.Skipped = append(out.Skipped, StatusSkipped{Change: c, Why: why})
			continue
		}
		out.Landed = append(out.Landed, c)
	}
	if len(e.dueStatuses) > before {
		out.GivenDuring = slices.Clone(e.dueStatuses[before:])
		for _, due := range out.GivenDuring {
			if err := e.appendStatusLandingCut(m.ID, due); err != nil {
				return out, err
			}
		}
	}

	return out, nil
}

// appendStatusLandingCut records, to nobody, a status given while a landing's
// answer was carried out and so not landed in its verb.
func (e *Encounter) appendStatusLandingCut(member MemberID, due DueStatus) error {
	payload, err := json.Marshal(map[string]interface{}{
		"beat": BeatStatusLandingCut, "member": string(member), "status": due.Status.Grant.ID, "to": string(due.Status.Member),
	})
	if err != nil {
		return fmt.Errorf("status landing cut: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{At: uint64(e.clock.ToData().HighWater),
		Tags: map[string]string{"tag": BeatStatusLandingCut}, Payload: payload}); err != nil {
		return fmt.Errorf("status landing cut: %w", err)
	}

	return nil
}

// orderedStatusChanges is changes with ends first, each group by id, a status
// once.
func orderedStatusChanges(changes []StatusChange) []StatusChange {
	type key struct {
		id    string
		ended bool
	}
	seen := map[key]bool{}
	var out []StatusChange
	for _, c := range changes {
		k := key{c.ID, c.Ended}
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Ended != out[j].Ended {
			return out[i].Ended
		}
		return out[i].ID < out[j].ID
	})

	return out
}

// statusBeatOf is the beat a change lands under.
func statusBeatOf(c StatusChange) machine.Beat {
	if c.Ended {
		return machine.Beat(StatusEndedBeat + c.ID)
	}

	return machine.Beat(StatusGivenBeat + c.ID)
}

// isStatusBeat reports whether a beat is `status_given:<id>` or
// `status_ended:<id>`.
func isStatusBeat(b machine.Beat) bool {
	s := string(b)

	return (strings.HasPrefix(s, StatusGivenBeat) && len(s) > len(StatusGivenBeat)) ||
		(strings.HasPrefix(s, StatusEndedBeat) && len(s) > len(StatusEndedBeat))
}

// landStatusChange lands one change; why is the reason it was skipped, empty
// when it landed.
func (e *Encounter) landStatusChange(m *memberRecord, c StatusChange) (string, error) {
	if m.behaviors == nil || len(m.behaviors.input.Instances) == 0 {
		return StatusSkipNoMachine, nil
	}
	beat := statusBeatOf(c)
	scope, listens := e.listensFor(m.ID, beat)
	if !listens {
		return StatusSkipNobodyListens, nil
	}
	on, err := e.onWorldClock(m.ID)
	if err != nil {
		return "", fmt.Errorf("land status changes: %w", err)
	}
	down, err := e.downNow()
	if err != nil {
		return "", fmt.Errorf("land status changes: %w", err)
	}
	now := uint64(e.clock.ToData().HighWater) //nolint:gosec // the world round is never negative
	if !on || down[m.ID] {
		if _, err := e.appendBehaviorDecision(&behaviorDecisionRecordInput{member: m, landing: map[string]any{
			"sender": string(SenderWorld), "moment": string(beat), "about": string(c.Giver), "result": StatusSkipCannotStep},
			trace: &behaviorDecisionTrace{on: beat, now: now, operation: behaviorTraceLand}}); err != nil {
			return "", fmt.Errorf("land status changes: trace: %w", err)
		}

		return StatusSkipCannotStep, nil
	}
	if err := e.react(m.ID, wakeBeat{Beat: beat, Subject: c.Giver, Member: m.ID, At: now}, scope); err != nil {
		return "", fmt.Errorf("land status changes: %w", err)
	}

	return "", nil
}
