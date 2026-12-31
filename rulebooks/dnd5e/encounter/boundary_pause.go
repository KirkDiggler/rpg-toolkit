// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
)

// boundaryPause is what a [PauseBoundary] carries: everything the verb that
// crossed the paused boundary had still to do, kept until the host's window
// is answered.
//
// NOTHING OF THE PAUSED CROSSINGS THEMSELVES. The [Announcer] that paused
// holds its own hearing's window and the crossings it was handed after it,
// and hears them when its window is answered; the encounter keeps only what
// comes AFTER that announcement:
//
//   - rest is every later announcement, in the order it was made, each one
//     [Announcer] call. A clock that kept advancing after the pause (the
//     turn the paused one handed to) announces into it rather than to the
//     host ([Encounter.announceBoundaries]).
//   - rounds is the world's rounds a relocation or a pass still owed
//     ([Encounter.payRounds]) when a lapse it raised paused.
//   - wake is a world pass stopped before its creatures were asked
//     ([Encounter.wakePassInto]); wakeWorld is whether that pass was the
//     world clock's own (it lands `clock: world`).
//   - fightLeft is a leaving that paused ([LeftFight]): the member the
//     pause names is in no fight now, and the fight it left is the one to go
//     on with, owed the drive the pause held back when the leaver held its
//     turn ([Encounter.driveIfStillRunning]), and whose turn it is is that
//     fight's.
//
// The member the pause names is the first subject of the paused
// announcement, so [Encounter.Resume] can find the fight to drive on: the
// fight that member is in, or, for fightLeft, the fight running, which the
// member left (one fight runs at a time, rpg-toolkit#963).
type boundaryPause struct {
	rest      [][]Boundary
	rounds    *roundsLeft
	wake      bool
	wakeWorld bool
	fightLeft bool
}

// roundsLeft is the world's rounds still owed members when a boundary
// paused mid-payment.
type roundsLeft struct {
	members []MemberID
	left    int
}

// BoundaryPauseData is the persistent representation of what a
// [PauseBoundary] carries — see [boundaryPause].
type BoundaryPauseData struct {
	// Rest is every announcement made after the paused one, in order, each
	// one [Announcer] call.
	Rest [][]CrossingData `json:"rest,omitempty"`

	// Rounds is the world's rounds still owed when a lapse paused the
	// payment; absent when none are.
	Rounds *RoundsLeftData `json:"rounds,omitempty"`

	// Wake is true when a world pass stopped before its creatures were asked,
	// and WakeWorld when that pass was the world clock's own.
	Wake      bool `json:"wake,omitempty"`
	WakeWorld bool `json:"wake_world,omitempty"`

	// FightLeft is true when the paused announcement was a member's leaving
	// of a fight, so the resume goes on with the fight it left.
	FightLeft bool `json:"fight_left,omitempty"`
}

// RoundsLeftData is the persistent representation of the world's rounds
// still owed when a boundary paused mid-payment.
type RoundsLeftData struct {
	// Members are who the rounds pass for, in payment order.
	Members []MemberID `json:"members"`
	// Left is how many rounds are still to pay: one or more.
	Left int `json:"left"`
}

// CrossingData is the persistent representation of one crossed [Boundary].
type CrossingData struct {
	Kind        BoundaryKind `json:"kind"`
	Subject     MemberID     `json:"subject"`
	Round       int          `json:"round,omitempty"`
	Application string       `json:"application,omitempty"`
	Count       string       `json:"count,omitempty"`
	Cause       string       `json:"cause,omitempty"`
	WorldRound  uint64       `json:"world_round,omitempty"`
	Place       string       `json:"place,omitempty"`
	// Surprised is [Boundary.Surprised]: a paused formation's starts still
	// owed keep who the fight surprised.
	Surprised bool `json:"surprised,omitempty"`
}

// boundaryPauseDataFrom renders b for the blob; nil for nil.
func boundaryPauseDataFrom(b *boundaryPause) *BoundaryPauseData {
	if b == nil {
		return nil
	}
	d := &BoundaryPauseData{Wake: b.wake, WakeWorld: b.wakeWorld, FightLeft: b.fightLeft}
	for _, batch := range b.rest {
		rendered := make([]CrossingData, len(batch))
		for i, c := range batch {
			rendered[i] = CrossingData(c)
		}
		d.Rest = append(d.Rest, rendered)
	}
	if b.rounds != nil {
		d.Rounds = &RoundsLeftData{Members: append([]MemberID(nil), b.rounds.members...), Left: b.rounds.left}
	}
	return d
}

// boundaryPauseFrom rebuilds a validated d; nil for nil.
func boundaryPauseFrom(d *BoundaryPauseData) *boundaryPause {
	if d == nil {
		return nil
	}
	b := &boundaryPause{wake: d.Wake, wakeWorld: d.WakeWorld, fightLeft: d.FightLeft}
	for _, batch := range d.Rest {
		rebuilt := make([]Boundary, len(batch))
		for i, c := range batch {
			rebuilt[i] = Boundary(c)
		}
		b.rest = append(b.rest, rebuilt)
	}
	if d.Rounds != nil {
		b.rounds = &roundsLeft{members: append([]MemberID(nil), d.Rounds.Members...), left: d.Rounds.Left}
	}
	return b
}

// validateBoundaryPauseEnvelope is [validatePause] for a [PauseBoundary]:
// a member it names, no walk, and a boundary arm this build could write.
func validateBoundaryPauseEnvelope(d *PauseData, members map[core.EntityID]struct{}) error {
	if d.Member == "" {
		return fmt.Errorf("load encounter pause: names no member: %w", ErrInvalidData)
	}
	if _, ok := members[core.EntityID(d.Member)]; !ok {
		return fmt.Errorf("load encounter pause: %q is not a member: %w", d.Member, ErrInvalidData)
	}
	if d.Turn != nil || len(d.Remaining) != 0 || d.Moved != 0 || d.Cause != "" || d.MoveKind != "" || d.Forced {
		return fmt.Errorf("load encounter pause %q: a boundary pause carries a walk: %w", d.Member, ErrInvalidData)
	}
	return validateBoundaryPause(d, members)
}

// validateBoundaryPause refuses a stored boundary pause this build could
// not have written: one with no boundary arm, an empty announcement, a
// crossing naming nobody here, a crossing other than a fight's start saying
// surprised, or rounds owed to nobody or zero rounds.
func validateBoundaryPause(d *PauseData, members map[core.EntityID]struct{}) error {
	b := d.Boundary
	if b == nil {
		return fmt.Errorf("load encounter pause %q: a boundary pause carries no boundary: %w", d.Member, ErrInvalidData)
	}
	for _, batch := range b.Rest {
		if len(batch) == 0 {
			return fmt.Errorf("load encounter pause %q: an empty announcement: %w", d.Member, ErrInvalidData)
		}
		for _, c := range batch {
			// A world round is about nobody, and a place's lapse names its
			// place instead of a member; every other crossing names somebody.
			aboutNobody := c.Kind == WorldRoundPassed || (c.Kind == StatusLapsed && c.Place != "")
			if c.Kind == "" || (c.Subject == "" && !aboutNobody) {
				return fmt.Errorf("load encounter pause %q: a crossing names no kind or subject: %w", d.Member, ErrInvalidData)
			}
			// Only a fight's start says who it surprised ([Boundary.Surprised]).
			if c.Surprised && c.Kind != CombatStarted {
				return fmt.Errorf("load encounter pause %q: a %s crossing says surprised: %w", d.Member, c.Kind, ErrInvalidData)
			}
		}
	}
	if r := b.Rounds; r != nil {
		if r.Left < 1 || len(r.Members) == 0 {
			return fmt.Errorf("load encounter pause %q: rounds owed: %w", d.Member, ErrInvalidData)
		}
		for _, m := range r.Members {
			if _, ok := members[core.EntityID(m)]; !ok {
				return fmt.Errorf("load encounter pause %q: rounds owed %q, no member: %w", d.Member, m, ErrInvalidData)
			}
		}
	}
	if b.WakeWorld && !b.Wake {
		return fmt.Errorf("load encounter pause %q: a world pass that did not stop: %w", d.Member, ErrInvalidData)
	}
	return nil
}

// boundaryPaused is the encounter's boundary pause, or nil when the one
// pause is none or another kind's.
func (e *Encounter) boundaryPaused() *boundaryPause {
	if e.pause == nil || e.pause.kind != PauseBoundary {
		return nil
	}
	return e.pause.boundary
}

// pauseAtBoundary keeps a [PauseBoundary] for the announcement crossed,
// whose hearing the host is holding: the first crossing's subject is the
// member it names, and the act open now is the act it resumes in.
func (e *Encounter) pauseAtBoundary(crossed []Boundary) {
	e.pause = &pause{
		kind:     PauseBoundary,
		member:   crossed[0].Subject,
		act:      e.CurrentAct(),
		outer:    e.outerActs(),
		boundary: &boundaryPause{},
	}
}

// stopWake marks the boundary pause, when one is held, as having stopped a
// world pass before its creatures were asked, and reports whether it did.
func (e *Encounter) stopWake(world bool) bool {
	b := e.boundaryPaused()
	if b == nil {
		return false
	}
	b.wake, b.wakeWorld = true, b.wakeWorld || world
	return true
}

// resumeBoundary goes on from a [PauseBoundary] once the host has answered
// the paused hearing (and heard the rest of the crossings its [Announcer]
// was handed): the later announcements, in order; the world pass the pause
// stopped; the rounds still owed; then the fight the paused member is in
// (or the one it left, [boundaryPause]'s fightLeft), driven on exactly as
// [Encounter.EndTurn] drives it. Any of them may pause
// again, and then the rest waits on the new pause.
//
// Errors: whatever an announcement, the world pass, a round or the drive
// returns.
func (e *Encounter) resumeBoundary(_ context.Context) (*ResumeOutput, error) {
	p := e.pause
	b := p.boundary
	e.pause = nil
	defer e.pushActs(append(append([]string(nil), p.outer...), p.act)...)()

	for _, batch := range b.rest {
		if err := e.announceBoundaries(batch); err != nil {
			return nil, fmt.Errorf("resume boundary: %w", err)
		}
	}
	if b.wake {
		if e.Paused() {
			e.stopWake(b.wakeWorld)
		} else {
			e.wakeContinues = true
			err := e.wakePass(true, b.wakeWorld)
			e.wakeContinues = false
			if err != nil {
				return nil, fmt.Errorf("resume boundary: %w", err)
			}
		}
	}
	if r := b.rounds; r != nil {
		if paused := e.boundaryPaused(); paused != nil {
			paused.rounds = r
		} else if err := e.payRounds(r.members, r.left); err != nil {
			return nil, fmt.Errorf("resume boundary: %w", err)
		}
	}

	out := &ResumeOutput{Kind: PauseBoundary, Next: p.member, Seq: e.lastRecordedSeq()}
	bubble, err := e.bubbleFor(p.member)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return nil, fmt.Errorf("resume boundary %q: %w", p.member, err)
	}
	if bubble == nil && b.fightLeft && len(e.bubbles) > 0 {
		bubble = e.bubbles[0]
	}
	if bubble == nil || e.outcome != nil {
		out.Paused = e.Paused()
		return out, nil
	}
	participation, deltas, err := e.noticeDown(participationPassInput{newlyActive: []*clock.Turn{bubble}})
	if err != nil {
		return nil, fmt.Errorf("resume boundary %q: %w", p.member, err)
	}
	out.RoundWrapped, out.IntelDeltas = participation.scheduledWrapped, deltas
	if participation.scheduledLastSeq != 0 {
		out.Seq = participation.scheduledLastSeq
	}
	order, err := bubble.Order()
	if err != nil {
		return nil, fmt.Errorf("resume boundary %q: %w", p.member, err)
	}
	if len(order) > 0 && e.outcome == nil {
		active, err := bubble.Active()
		if err != nil {
			return nil, fmt.Errorf("resume boundary %q: %w", p.member, err)
		}
		out.Next = MemberID(active)
	}
	out.Paused = e.Paused()
	return out, nil
}
