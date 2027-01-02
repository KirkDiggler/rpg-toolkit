// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior/sound"
	"github.com/KirkDiggler/rpg-toolkit/mind/perception"
	"github.com/KirkDiggler/rpg-toolkit/play/clock"
	"github.com/KirkDiggler/rpg-toolkit/play/record"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// ClockKind names which kind of clock a member is on.
//
// It is an enumerated kind rather than a bool because "is this member in
// combat" is the question a caller will be tempted to ask, and it is the wrong
// one: a third clock kind is expressible later, and a bool would have to be
// re-litigated the moment one arrives.
type ClockKind string

const (
	// ClockWorld is the player-driven world clock — every member's home, and
	// where a member is when no fight has pulled them elsewhere. It is not a
	// "free roam mode"; there is no mode.
	ClockWorld ClockKind = "world"

	// ClockTurn is a localized initiative bubble: an ordered clock that
	// advances a turn at a time and holds only the members caught up in one
	// fight. Members elsewhere in the encounter keep running on ClockWorld
	// while it does.
	ClockTurn ClockKind = "turn"
)

// ClockOfInput names the member whose clock is being read.
type ClockOfInput struct {
	// Member is who to look up.
	Member MemberID
}

// ClockOfOutput reports which clock a member is on, and — when that clock is
// ordered — where in it they stand.
//
// There is deliberately no bubble identifier here. A bubble is never addressed
// by name; it is reached through a member, which R6 ("an entity belongs to at
// most one clock") makes a total function.
type ClockOfOutput struct {
	// Kind is which clock the member is on.
	Kind ClockKind

	// Active is whose turn it currently is on that clock. Empty for
	// ClockWorld, which has no turn order — on the world clock everyone acts,
	// and their own movement is what advances it.
	Active MemberID

	// Round is the current round of that clock, or 0 for ClockWorld.
	Round int

	// Order is the full initiative order of that clock, or nil for ClockWorld.
	// Safe to mutate — clock.Turn.Order copies before returning it, so this is
	// already the caller's own slice.
	Order []MemberID
}

// WorldRound is the world clock's high-water mark: the round the free-roaming
// world has reached, which a Move advances every time a walker's pace reaches
// its own speed. A cheap read for a host or a harness that wants the round
// without the record; it never errs.
func (e *Encounter) WorldRound() int { return e.clock.ToData().HighWater }

// ClockOf reports which clock a member is on.
//
// This is the query the composition is expected to be asked constantly, and it
// is deliberately member-first rather than clock-first: "whose turn is it" is
// not a question an encounter can answer, because several clocks may be running
// and each has its own answer. Asking it of the encounter would force a single
// privileged clock to exist, which is exactly the mode model this stack does
// not have.
//
// Errors: ErrNilInput, ErrNotMember (the member is not in this encounter).
func (e *Encounter) ClockOf(in *ClockOfInput) (*ClockOfOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("clock_of: %w", ErrNilInput)
	}
	if _, ok := e.members[in.Member]; !ok {
		return nil, fmt.Errorf("clock_of %q: %w", in.Member, ErrNotMember)
	}

	bubble, err := e.bubbleFor(in.Member)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return nil, fmt.Errorf("clock_of %q: %w", in.Member, err)
	}
	if bubble == nil {
		// Not in a bubble is not the same as being on the world clock, and
		// answering ClockWorld without checking would make the two
		// indistinguishable.
		//
		// This check is the net under the clock verbs. Form, Transfer, and
		// Dissolve move members BETWEEN clocks, and the way that goes wrong is
		// leaving somebody on neither — a failure mid-Dissolve, for example,
		// returns with only some members re-homed to the world clock (doc.go:
		// the mutate phase is not atomic, and the caller's obligation on error
		// is to drop the encounter unsaved). Without this check that bug would
		// report "free roaming", which is a plausible answer and therefore the
		// expensive kind of wrong.
		// TestClockOfReportsAMemberOnNoClockInsteadOfGuessing fabricates the
		// exact defect this nets and pins the rejection.
		onWorld, cerr := e.clock.Contains(&clock.ContainsInput{ID: core.EntityID(in.Member)})
		if cerr != nil {
			return nil, fmt.Errorf("clock_of %q world: %w", in.Member, cerr)
		}
		if !onWorld {
			return nil, fmt.Errorf("clock_of %q: member is on no clock: %w", in.Member, ErrInvalidData)
		}
		return &ClockOfOutput{Kind: ClockWorld}, nil
	}

	active, err := bubble.Active()
	if err != nil {
		return nil, fmt.Errorf("clock_of %q active: %w", in.Member, err)
	}
	round, err := bubble.Round()
	if err != nil {
		return nil, fmt.Errorf("clock_of %q round: %w", in.Member, err)
	}
	order, err := bubble.Order()
	if err != nil {
		return nil, fmt.Errorf("clock_of %q order: %w", in.Member, err)
	}

	// order is already the caller's own slice to keep: clock.Turn.Order copies
	// before returning. Copying it again here would be a second guarantee with
	// no second effect — and mutation testing showed a redundant copy reads, to
	// the next person, as the thing that makes this safe when it is not.
	return &ClockOfOutput{
		Kind:   ClockTurn,
		Active: MemberID(active),
		Round:  round,
		Order:  order,
	}, nil
}

// errNotInBubble is bubbleFor's news that no bubble holds this member. The
// usual reading is the world clock; a member on NO clock — a Dissolve that
// failed half-way — reads the same here, which is why clock_of re-checks
// before believing it (#2220: an error may carry the news, not the blame).
// Unexported because it never crosses the package's API.
var errNotInBubble = errors.New("no bubble holds this member")

// bubbleFor returns the bubble holding this member, or [errNotInBubble] when
// none does. Never two bubbles: R6 is validated on load and upheld by every
// verb that moves a member between clocks.
func (e *Encounter) bubbleFor(id MemberID) (*clock.Turn, error) {
	for _, b := range e.bubbles {
		in, err := b.Contains(&clock.ContainsInput{ID: core.EntityID(id)})
		if err != nil {
			return nil, err
		}
		if in {
			return b, nil
		}
	}
	return nil, errNotInBubble
}

// leaveAnyClock removes a member from whichever clock holds them.
//
// Callers that are removing a member from the encounter entirely (Exit) must
// use this rather than leaving the world clock directly: a member caught in a
// bubble is NOT on the world clock, so a bare tick Leave would fail for exactly
// the members most likely to be leaving — the ones in a fight.
func (e *Encounter) leaveAnyClock(id MemberID) (map[MemberID]*IntelDelta, error) {
	bubble, err := e.bubbleFor(id)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return nil, err
	}
	if bubble != nil {
		// The last member leaving ends the fight ([lastIn]): it is ended
		// through the dissolve path with them in it, so the ending is told,
		// and they leave the world clock below like anyone outside a fight.
		last, lerr := lastIn(bubble, id)
		if lerr != nil {
			return nil, lerr
		}
		if last {
			if _, derr := e.dissolveBubble(bubble, ByDecision()); derr != nil {
				return nil, derr
			}
			bubble = nil
		}
	}
	if bubble != nil {
		if _, rerr := bubble.Remove(&clock.RemoveInput{ID: core.EntityID(id)}); rerr != nil {
			return nil, rerr
		}
		delete(e.initiativeTotals[bubble], id)
		if derr := e.dropBubbleIfIdle(bubble); derr != nil {
			return nil, derr
		}
		// The exiting member may have been active; see driveIfStillRunning
		// (rpg-toolkit#1162) — Exit reaches this the same as a mid-fight
		// Transfer does.
		deltas, derr := e.driveIfStillRunning(bubble)
		if derr != nil && !errors.Is(derr, errNoDrive) {
			return nil, derr
		}

		return deltas, nil
	}
	_, lerr := e.clock.Leave(&clock.LeaveInput{ID: core.EntityID(id)})
	e.disarm(id)
	return nil, lerr
}

// lastIn reports whether id is the only member of bubble. A fight with no
// members has ended, so the member whose leaving would empty it does not
// leave it: the fight ends through [Encounter.dissolveBubble] with them in
// it — one bubble-dissolved beat, combat_ended for them — and a leaving that
// empties a fight is never a silent prune (rpg-project#2074).
func lastIn(bubble *clock.Turn, id MemberID) (bool, error) {
	order, err := bubble.Order()
	if err != nil {
		return false, err
	}
	return len(order) == 1 && order[0] == core.EntityID(id), nil
}

// dropBubbleIfIdle removes b from the bubble list once its order has emptied.
//
// A bubble exists only while a fight does (see Encounter.bubbles). Exit and
// Transfer can each drain a fight one member at a time, and the moment the
// last member is gone the husk must go too: an idle bubble would persist as a
// fight that is not happening, ToData would write it into every blob, and
// LoadEncounter rejects exactly that shape at the trust boundary — the two
// ends of the module must agree on what a bubble in a blob means.
func (e *Encounter) dropBubbleIfIdle(b *clock.Turn) error {
	order, err := b.Order()
	if err != nil {
		return err
	}
	if len(order) > 0 {
		return nil
	}
	for i, x := range e.bubbles {
		if x == b {
			e.bubbles = append(e.bubbles[:i], e.bubbles[i+1:]...)
			delete(e.initiativeTotals, b)
			delete(e.unseen, b)
			break
		}
	}
	return nil
}

// appendClockBeat records one clock-lifecycle story beat, heard by every
// current member and stamped at the world clock's current reading — the same
// audience-and-timestamp convention the membership beats use (Join, Exit).
// Tag "clock" matches Pump's tick beat: one tag family for everything the
// clocks do.
//
// subjects is the bubble's own membership (bubbleBeat, per audienceFor's
// doc) — passed honestly by every caller even though v1 still sends
// everyone; rpg-toolkit#940 is where that changes.
func (e *Encounter) appendClockBeat(payload map[string]interface{}, subjects ...MemberID) (uint64, error) {
	// Unreachable for today's payloads (strings and ID slices marshal
	// unconditionally), but this helper is the one seam every clock beat
	// flows through — a future payload that cannot marshal must fail its
	// verb loudly here, not append a truncated beat and lose the failure.
	// The per-verb beat sites elsewhere in this module predate the seam and
	// keep their own convention.
	beatBytes, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("clock beat payload: %w", err)
	}
	out, err := e.appendBeat(&record.AppendInput{
		At:       uint64(e.clock.ToData().HighWater),
		Audience: e.audienceFor(bubbleBeat, subjects...),
		Tags:     map[string]string{"tag": "clock"},
		Payload:  beatBytes,
	})
	if err != nil {
		return 0, err
	}
	return out.Seq, nil
}

// lastRecordedSeq returns the sequence of the most recently appended story
// entry, or 0 if nothing has ever been appended (unreachable in practice —
// Setup's own scene-opened beat is always first).
//
// Its one caller is driveOneMonsterTurn's own bubble-already-dissolved case:
// a driven member whose killing blow just ended the fight has no
// "turn-ended" beat of its own left to append (there is no bubble left to
// end a turn IN), but the caller still needs an honest answer to "how far
// did the story move," and the dissolution's own beat — already appended,
// several calls down, inside the RecordTrain that noticed the kill — is the
// truthful one.
func (e *Encounter) lastRecordedSeq() uint64 {
	next, err := e.story.NextSeq()
	if err != nil || next == 0 {
		return 0
	}
	return next - 1
}

// driveMonsterTurns advances bubble past every consecutive member with no
// player, starting from its current Active member, stopping at the first
// KindPlayer member.
//
// THE SINGLE CHOKE POINT both EndTurn and form route through, so "who acts
// for a member nobody plays" has exactly one answer regardless of which
// moment discovers it — a turn ending, or a fight forming with an unplayed
// member first in initiative (rpg-toolkit#1162, ADR-0043).
//
// v1's Driver has exactly one outcome (Pass), so every step here is
// bubble.End plus the same "turn-ended" beat EndTurn's own acting-member step
// already produces — the story and the EventTurnEnded stream need no new
// vocabulary to show a monster's pass. wrapped is true if ANY step in the
// chain wrapped the round, and lastSeq is the final beat's sequence; a caller
// that wants every intermediate beat already has it through Story's ordinary
// baseline-and-fan-out mechanism.
//
// A DRIVER ERROR ABORTS THE WHOLE CALL — including whatever the caller
// already did before invoking this (EndTurn's own bubble.End for the acting
// member, form's bubble construction). Nothing here needs to roll that back
// by hand: this SDK's load-mutate-save shape means nothing is persisted until
// the verb's own commit, so an error return simply discards the in-memory
// encounter and leaves the stored world exactly as it was. This mirrors
// the retired Pump's rule for driver errors ("aborts atomically... no clock advance, no
// moves, no beats") using the mechanism this seam already has.
// bubbleHasPlayer reports whether any member of order has a player.
func (e *Encounter) bubbleHasPlayer(order []core.EntityID) bool {
	for _, id := range order {
		if m, ok := e.members[MemberID(id)]; ok && m.Kind == KindPlayer {
			return true
		}
	}
	return false
}

func (e *Encounter) driveMonsterTurns(bubble *clock.Turn) (wrapped bool, lastSeq uint64, deltas map[MemberID]*IntelDelta, err error) {
	// THE PAUSE GUARD, at the outer door as well as the inner one. A fight
	// waiting on a player's answer has exactly one way forward
	// ([Encounter.Resume]), and reassessing participation for a clock
	// whose active member is mid-step is work whose answer nobody may act
	// on.
	if e.Paused() {
		return false, 0, nil, nil
	}
	participation, err := e.participationNow()
	if err != nil {
		return false, 0, nil, fmt.Errorf("drive monster turns: %w", err)
	}
	return e.driveTurnsWithParticipation(bubble, participation)
}

// driveTurnsWithParticipation advances consecutive automatic slots, starting
// from the caller's validated assessment and reassessing after every driven
// interaction before it interprets the next active member. AutoPass and
// unplayed Wait members share the same ordinary boundary/beat path; a
// player-controlled Wait slot stops the loop. The loop remains iterative and
// bounded by the retained order, so consecutive stabilized members cannot
// recurse or grow the stack.
func (e *Encounter) driveTurnsWithParticipation(
	bubble *clock.Turn, participation *participationState,
) (wrapped bool, lastSeq uint64, deltas map[MemberID]*IntelDelta, err error) {
	// THE PAUSE GUARD (rpg-project#316 rung 3). A turn stopped mid-walk still
	// HOLDS the active slot — the clock has not moved and will not until the
	// answer arrives — so driving from here would ask the driver for a fresh
	// turn for a member who is mid-step. A no-op rather than an error: every
	// one of the five entries reaches this incidentally, on its own ordinary
	// business, and none of them is doing anything wrong.
	if e.Paused() {
		return false, 0, nil, nil
	}

	// RE-ENTRANCY GUARD (rpg-toolkit#1207). A driven member's own Strike can
	// cause a nested participation pass. The outer call still owns this clock
	// and will finish it; the nested scheduler is therefore a no-op.
	if e.driving {
		return false, 0, nil, nil
	}
	e.driving = true
	defer func() { e.driving = false }()

	order, err := bubble.Order()
	if err != nil {
		return false, 0, nil, fmt.Errorf("drive monster turns: %w", err)
	}
	if !e.bubbleHasPlayer(order) {
		return false, 0, nil, fmt.Errorf("drive monster turns: %w", ErrNoPlayerInBubble)
	}

	for i := 0; i < len(order); i++ {
		// THE PAUSE GUARD AGAIN, PER ITERATION, AND IT IS A BUG FIX. The
		// guard at the top of this function stops a drive that STARTS on a
		// waiting fight; this one stops the same loop from carrying on after
		// one of its own turns paused.
		//
		// WHAT HAPPENED WITHOUT IT. The clock has not advanced — the paused
		// member still holds the active slot — so the next iteration built a
		// fresh view for the member who is mid-step, asked their driver for a
		// turn they are already taking, and EXECUTED the answer: a second
		// step announced to the [Mover] and taken while the reactor's window
		// was still open, charged against a fresh full budget rather than the
		// one the pause had stored. The stored pause then described a walk
		// from a cell its mover had already left, still owing the announced
		// step into a cell it was already standing on. The outer loop could
		// do that once per remaining iteration.
		//
		// It is not [Routed]'s bug and it did not arrive with Command; it is
		// as old as the mid-walk pause. Command is only what made it visible,
		// because a compelled driver must be asked exactly once per turn.
		//
		// The guard asks turnPaused rather than [Encounter.Paused]
		// because a held DIRECTIVE is not this loop's to care about: the door
		// guard above already refused entry on one, and nothing inside a
		// driven turn can create one.
		//
		// A BOUNDARY PAUSE STOPS IT TOO: the turn that just ended handed
		// to a member whose hearing, or the ending's, is asking somebody,
		// and nobody acts before that answer ([PauseBoundary]).
		if e.turnPaused() || e.boundaryPaused() != nil {
			return wrapped, lastSeq, deltas, nil
		}
		if i > 0 {
			// The previous iteration crossed a boundary after an AutoPass or
			// driven turn. Reassess now, at the top of the next iteration, so a
			// strike or boundary cannot leave a stale Wait/AutoPass/Remove answer
			// governing the newly active slot. noticeDown also applies
			// any fresh consequences; its nested scheduler is stopped by the
			// reentrancy guard held by this outer loop.
			fresh, freshDeltas, ferr := e.noticeDown(participationPassInput{
				newlyActive: []*clock.Turn{bubble},
			})
			if ferr != nil {
				return wrapped, lastSeq, deltas, fmt.Errorf("drive monster turns reassess: %w", ferr)
			}
			participation = fresh
			deltas = mergeIntelDeltas(deltas, freshDeltas)
			if e.outcome != nil {
				return wrapped, lastSeq, deltas, nil
			}
		}

		remaining, oerr := bubble.Order()
		if oerr != nil {
			return wrapped, lastSeq, deltas, fmt.Errorf("drive monster turns: %w", oerr)
		}
		if len(remaining) == 0 {
			break
		}

		active, aerr := bubble.Active()
		if aerr != nil {
			return wrapped, lastSeq, deltas, fmt.Errorf("drive monster turns: %w", aerr)
		}
		activeID := MemberID(active)
		m, ok := e.members[activeID]
		if !ok {
			break
		}

		memberParticipation, ok := participation.members[activeID]
		if !ok {
			return wrapped, lastSeq, deltas, fmt.Errorf(
				"drive monster turns: participation omitted active member %q: %w", activeID, ErrInvalidData)
		}
		switch memberParticipation.Turn {
		case TurnParticipationAutoPass:
			seq, roundWrapped, looked, aerr := e.autoPassTurn(bubble, activeID)
			if aerr != nil {
				return wrapped, lastSeq, deltas, fmt.Errorf("drive auto-pass %q: %w", activeID, aerr)
			}
			deltas = mergeIntelDeltas(deltas, looked)
			wrapped = wrapped || roundWrapped
			lastSeq = seq
			continue
		case TurnParticipationWait:
			if m.Kind == KindPlayer {
				return wrapped, lastSeq, deltas, nil
			}
		case TurnParticipationDriven:
			// NOBODY IS ASKED, WHOEVER THEY ARE — the empty arm IS the
			// behaviour: the switch ends and the loop reaches
			// driveOneMonsterTurn below without the Wait case's player
			// check, so a compelled player's turn is taken by the
			// Driver exactly as a monster's is. The rulebook owns the reason a member is
			// Driven; this module owns only that the clock does not rest
			// here. Every player verb already refuses a member who does
			// not hold the active slot, so a compelled player has no verb
			// that could land while their own turn is being taken for them.
		case TurnParticipationRemove:
			// Removal is applied by the noticeDown participation pass before
			// scheduling. A stale Remove here must not be interpreted as Wait
			// or AutoPass.
			return wrapped, lastSeq, deltas, nil
		}

		seq, roundWrapped, turnDeltas, derr := e.driveOneMonsterTurn(bubble, active, m)
		if derr != nil {
			return wrapped, lastSeq, deltas, fmt.Errorf("drive monster turns %q: %w", activeID, derr)
		}
		wrapped = wrapped || roundWrapped
		lastSeq = seq
		deltas = mergeIntelDeltas(deltas, turnDeltas)
	}

	return wrapped, lastSeq, deltas, nil
}

// autoPassTurn advances one retained slot through the same clock end, story
// beat, and boundary announcement as every explicit or driven turn end.
func (e *Encounter) autoPassTurn(bubble *clock.Turn, member MemberID) (uint64, bool, map[MemberID]*IntelDelta, error) {
	out, err := bubble.End(&clock.EndInput{Actor: core.EntityID(member)})
	if err != nil {
		return 0, false, nil, err
	}
	return e.closeTurnBoundary(bubble, member, out)
}

// driveOneMonsterTurn runs ONE unplayed member's whole turn: build view →
// Act → execute → repeat until [Pass] or the budget is spent, then end the
// turn. Returns the sequence of the terminating "turn-ended" beat.
//
// THE TURN'S OWN COUNT IS THE MEMBER'S SPEED, IN FEET (Kirk, rpg-project#254
// review); WHAT IT CAN STILL PAY FOR IS ITS SHEET'S (rpg-project#1131). A
// driver is asked again after every executed intent — an Attack that lands
// still leaves movement to spend, a Move that only closes half the distance
// still leaves the attack unspent, because the next view is built from the
// sheet — and the inner loop is bounded (movement-in-cells + one terminating
// call) so a driver that never returns Pass cannot spin this forever.
//
// A DRIVER'S OWN Go ERROR ABORTS THE WHOLE CALL, exactly as it always has —
// see [Driver.Act]'s doc. A syntactically valid but unexecutable intent
// does NOT: it is [ErrBadIntent], and this member's turn simply ends as
// [Pass] would, so the caller's own verb (EndTurn, form) still succeeds.
// This is the asymmetry the brief calls for: a driver malfunction is this
// module's problem, a bad decision is the driver's own business, and only
// one of those should cost the whole call.
func (e *Encounter) driveOneMonsterTurn(
	bubble *clock.Turn, active core.EntityID, m *memberRecord,
) (seq uint64, roundWrapped bool, deltas map[MemberID]*IntelDelta, err error) {
	round, rerr := bubble.Round()
	if rerr != nil {
		return 0, false, nil, fmt.Errorf("round: %w", rerr)
	}

	// The speed is the sheet's at the start of this turn (rpg-project#538);
	// once handed to the turn the movement is the turn's own and is spent down,
	// not re-asked. It is the ONLY thing the turn counts: what the creature can
	// still afford of its actions is its sheet's, asked each time a view is
	// built (rpg-project#1131).
	sheet, err := e.sheetOf(m.ID)
	if err != nil {
		return 0, false, nil, fmt.Errorf("turn budget: %w", err)
	}
	budget := TurnBudget{MovementFeet: sheet.SpeedFeet}

	// See the function doc: bounded so a misbehaving driver cannot spin the
	// caller. +2 covers one attack and the terminating Pass a well-behaved
	// driver returns once it has nothing left; the rest is however many
	// cells this member could ever afford to ask for one at a time.
	//
	// AND ONE MORE FOR EACH ABILITY THE SHEET LISTS at the turn's start
	// (ADR-0051): a turn can use each once and still swing, and a host that
	// says an ability is still payable after running it is asked at most that
	// many more times, after which the turn ends as any turn that reaches the
	// bound does. Only a turn: a round of the world pays for no ability, so
	// [intentBound]'s other caller needs no growth.
	innerBound := intentBound(budget) + len(sheet.Abilities)

	return e.runTurnIntents(bubble, active, m, round, &budget, 0, innerBound)
}

// runTurnIntents runs intents [startJ, bound) of one driven member's turn and
// then ends the turn — the body of [Encounter.driveOneMonsterTurn], split out
// so a turn PAUSED mid-walk can be finished from where it stopped
// ([Encounter.Resume]) rather than restarted.
//
// startJ and bound are the anti-spin coordinates driveOneMonsterTurn's own
// doc explains. A resume passes the stored pair, so however many windows one
// turn opens, the driver is still asked at most `bound` times in total.
//
// budget is a POINTER for the reason executeTurnIntent's own doc gives: what
// an intent spends must be visible to the next view, and a resume must charge
// the same one the pause was stored with.
func (e *Encounter) runTurnIntents(
	bubble *clock.Turn, active core.EntityID, m *memberRecord,
	round int, budget *TurnBudget, startJ, bound int,
) (seq uint64, roundWrapped bool, deltas map[MemberID]*IntelDelta, err error) {
	turnDeltas, err := e.runIntents(bubble, active, m, round, budget, startJ, bound, ClockTurn)
	if err != nil {
		return 0, false, nil, err
	}

	// A WINDOW OPENED MID-WALK. The turn is not over — it is waiting on a
	// player, and everything needed to finish it is stored on the encounter.
	// Returning here without ending the turn is the whole point: the clock
	// still says it is this member's turn, because it still is.
	if e.turnPaused() {
		return e.lastRecordedSeq(), false, turnDeltas, nil
	}

	seq, roundWrapped, looked, eerr := e.endDrivenTurn(bubble, active)
	if eerr != nil {
		return 0, false, nil, eerr
	}
	return seq, roundWrapped, mergeIntelDeltas(turnDeltas, looked), nil
}

// runIntents is ONE MEMBER'S TURN'S WORTH OF DOING, on either clock: build the
// view, ask the [Driver], execute what it answers, repeat until [Pass], the
// budget or the bound. It ends no clock and spends no budget — the caller owns
// both, because a fight ends a turn and the world spends a round.
//
// THE CLOCK IS A PARAMETER, and it is the only thing that differs. A fight's
// turn announces every step through [Mover] because that is where a step can
// provoke; a world round takes its steps straight, because nobody is in a
// fight and there is no threatened square to leave. An [Attack] is a legal
// intent on one and [ErrAttackOffTurn] on the other. Everything else — the
// view, the driver, the pick's beat, the bound, the pause — is one body, which
// is what keeps "what a creature does with time" from meaning two things.
//
// bubble is nil on the world clock and non-nil on a turn; startJ and bound are
// the anti-spin coordinates [Encounter.driveOneMonsterTurn]'s own doc explains.
// budget is a POINTER for [Encounter.executeTurnIntent]'s reason: what an
// intent spends must be visible to the next view, and a resume must charge the
// same one the pause was stored with.
func (e *Encounter) runIntents(
	bubble *clock.Turn, active core.EntityID, m *memberRecord,
	round int, budget *TurnBudget, startJ, bound int, kind ClockKind,
) (deltas map[MemberID]*IntelDelta, err error) {
	activeID := MemberID(active)
	var turnDeltas map[MemberID]*IntelDelta

	// A FRESH TURN SPENDS ONE OF A DWELL'S TURNS (dwell.go); a turn resumed
	// after a reaction window starts past its first intent and is the same
	// turn, so it spends none (R18).
	if startJ == 0 {
		e.spendDwell(m)
	}

	for j := startJ; j < bound; j++ {
		view, verr := e.buildMonsterView(m, *budget, round, kind)
		if verr != nil {
			return nil, fmt.Errorf("view: %w", verr)
		}

		now := uint64(e.clock.ToData().HighWater)
		opportunity := worldMoment(beatTurn, tickEv{Round: now}, now, "")
		if kind == ClockWorld {
			opportunity.on = beatTime
			if j == startJ && e.opportunity != nil {
				opportunity = *e.opportunity
			}
		}
		selected, derr := e.selectDecision(m, view, opportunity)
		if derr != nil {
			return nil, fmt.Errorf("act: %w", derr)
		}
		decision := selected.decision
		if opportunity.on != beatTime && opportunity.on != beatTurn && decision.Pick != nil && decision.Pick.Entry >= 0 {
			e.reactionPicked = true
		}

		// THE PICK'S BEAT COMES FIRST, because the roll is the CAUSE of the
		// intent below it — the same cause-before-effect law every verb in
		// this module keeps. A driver that rolled nothing (PassDriver, the
		// compelled-turn driver) returns a nil pick and nothing is written.
		//
		// AND A RE-CONSULT THAT FOUND NOTHING AFFORDABLE WRITES NOTHING. The
		// turn loop asks again after every executed intent, and a creature
		// that has spent its swing and its movement answers the empty hold —
		// no candidates, nothing rolled. The FIRST consult of a turn still
		// writes it, because "it was asked and had nothing to do" is the
		// story; a second one would only repeat that the turn is over, which
		// the turn-ended beat already says (rpg-project#465, ruled on an
		// api-builder finding).
		//
		// THE PICK IS ITS OWN ACT, `time:<seq>` (act.go, design R24): the
		// creature's roll is a driven activation of its own, not part of
		// whichever player verb raised the clock that drew it.
		//
		// A REACTION'S PICK REOPENS ITS TRIGGER'S ACT instead (act.go, Law
		// 2): a bump's answer is part of the verb that bumped
		// ([Encounter.reactAct]), and so is what it does. ONLY ON THE WORLD
		// CLOCK: a fight his answer starts is a fight of its own, and its
		// turns mint their own acts.
		pickVerb, intentAct := "time", ""
		if e.reactAct != "" && kind == ClockWorld {
			pickVerb, intentAct = "", e.reactAct
		}
		writePick := decision.Pick != nil && (j == startJ || len(decision.Pick.Candidates) > 0)
		if writePick || selected.trace != nil {
			if perr := e.inAct(pickVerb, intentAct, func() error {
				if selected.trace != nil {
					if err := e.describeBehavior(m); err != nil {
						return err
					}
				}
				pickRecord := ""
				if writePick {
					var err error
					// A LINE SAID TO SOMEBODY (rpg-project#923): a reaction's
					// line answers the member its wake names; nothing else
					// is said to anyone.
					var to MemberID
					if decision.Pick.Answer.Say != "" {
						to = opportunity.about
					}
					pickRecord, err = e.appendPickBeat(activeID, decision.Pick, pickedFor{target: intentTarget(decision.Intent), to: to}, selected.instance)
					if err != nil {
						return err
					}
				}
				traced, err := e.appendBehaviorDecision(&behaviorDecisionRecordInput{member: m, trace: selected.trace,
					pick: decision.Pick, instance: selected.instance, pickRecord: pickRecord})
				if err != nil {
					return err
				}
				if selected.work != nil {
					selected.work.DecisionRecord = traced.ID
				}
				// The voice/alarm still follows the actual pick, never a diagnostic.
				if writePick {
					var to MemberID
					if decision.Pick.Answer.Say != "" {
						to = opportunity.about
					}
					return e.answerTime(activeID, decision.Pick.Answer, to)
				}
				return nil
			}); perr != nil {
				return turnDeltas, perr
			}
		}

		// ONE ACT PER INTENT (act.go, design R24): a driven walk-then-attack
		// is a move act and an attack act, each named by its intent.
		var (
			done         bool
			intentDeltas map[MemberID]*IntelDelta
			executionAct string
		)
		dexecerr := e.inAct(intentVerb(decision.Intent), intentAct, func() error {
			executionAct = e.CurrentAct()
			if err := e.appendBehaviorWork(&behaviorWorkRecordInput{member: m, work: selected.work, status: behaviorWorkSelected}); err != nil {
				return err
			}
			var xerr error
			done, intentDeltas, xerr = e.executeTurnIntent(
				activeID, m, view, decision.Intent, budget,
				turnCoords{Round: round, Intent: j, Bound: bound, Clock: kind})
			if xerr == nil && e.turnPaused() {
				xerr = e.appendBehaviorWork(&behaviorWorkRecordInput{member: m, work: selected.work, status: behaviorWorkPaused})
			}
			return xerr
		})
		if dexecerr != nil {
			return turnDeltas, fmt.Errorf("execute: %w", dexecerr)
		}
		turnDeltas = mergeIntelDeltas(turnDeltas, intentDeltas)

		// A REACTOR IS BEING ASKED mid-walk. The caller is told by the
		// encounter's own pause rather than a return value, because a
		// resume finishes this same loop from where it stopped.
		if e.turnPaused() {
			e.pause.turn.behavior = workFromData(workDataFrom(selected.work))
			return turnDeltas, nil
		}
		if err := e.completeBehaviorWork(m, selected.work, executionAct); err != nil {
			return turnDeltas, err
		}

		// A BOUNDARY THE INTENT CROSSED IS ASKING SOMEBODY (a fight it
		// ended, a member it brought in): the turn ends here, as it would
		// on a pass, and nothing more is asked of its driver before the
		// answer ([PauseBoundary]). Its end is announced into the pause.
		if done || e.boundaryPaused() != nil {
			break
		}

		// THE FIGHT THIS TURN BELONGS TO CAN END UNDER IT MID-INTENT, and
		// not only on its last one. A Strike's killing blow always could
		// (ByDefeat); since rpg-project#375 a MOVE can too — the chief steps
		// into the yard where the letter's carrier stands, presence teaches
		// him, the stance settles, and the fight dissolves (ByStance) or the
		// run closes on a stance ending. The check below the loop knew this
		// for the last intent; a driver with intents left would otherwise be
		// asked again and swing at a member it is opposed to nobody with, on
		// a fight that no longer exists — or on a closed run, which RecordTrain
		// refuses and turns a caller's EndTurn into ErrClosed (Kirk's walk on
		// the raider camp, 2026-09-05). No more intents once the fight the
		// turn belongs to is gone.
		if e.outcome != nil {
			break
		}
		if bubble == nil {
			continue
		}
		stillIn, cerr := bubble.Contains(&clock.ContainsInput{ID: active})
		if cerr != nil {
			return turnDeltas, fmt.Errorf("contains: %w", cerr)
		}
		if !stillIn {
			break
		}
	}

	return turnDeltas, nil
}

// pickedFor is whom a pick's beat names: the intent's target, and the member
// its line is spoken to.
type pickedFor struct {
	target MemberID
	to     MemberID
}

// qualifiedPick is chosen with its key qualified by the role (behavior
// instance) whose table it came from, `behavior/<len>:<instance>/<key>`:
// the ONE spelling a pick's key is recorded in, by the `answered` beat, the
// table it indexes and a decision trace's selection alike. An empty
// instance (an ordinary table) leaves the key as it is.
func qualifiedPick(chosen *Pick, instance string) *Pick {
	if chosen == nil || instance == "" {
		return chosen
	}
	qualified := *chosen
	qualified.Key = AnswerKey(fmt.Sprintf("behavior/%d:%s/%s", len(instance), instance, chosen.Key))
	return &qualified
}

// appendPickBeat writes the roll a [Driver] made on this member's own table —
// the same [BeatAnswered] a social verdict's answer writes, under the `time`
// key, so a reader has one beat to learn rather than two.
//
// THE AUDIENCE IS THE MEMBER'S OWN SUBJECT AUDIENCE, which v1 still sends to
// everyone ([Encounter.audienceFor]). A social answer's audience is the
// witnesses of the verb that caused it; nothing caused this but time.
//
// TARGET IS WHOM THE PICK'S INTENT ACTS ON ([intentTarget]), written on the
// beat so a reader sees whom `attacker` or `enemy` named (rpg-project#669).
//
// TO IS WHOM ITS LINE IS SPOKEN TO (rpg-project#923): the mover a `barred`
// or `approached` reaction answers, written only when the row says
// something; empty for a `time` pick and every other opportunity.
func (e *Encounter) appendPickBeat(member MemberID, chosen *Pick, named pickedFor, instance string) (string, error) {
	at := uint64(e.clock.ToData().HighWater)
	// THE SYMBOLS FIRST (rpg-project#674): the behavior instance's table for
	// this key, described before the first pick that indexes it. A member
	// holds no table of its own (rpg-toolkit#3120), so a pick named by no
	// instance describes no rows.
	if m, ok := e.members[member]; ok {
		var rows []Answer
		if instance != "" {
			bound := m.behaviors.input.Instances[m.behaviors.byID[instance]]
			rows = bound.Instance.Table[chosen.Key]
			chosen = qualifiedPick(chosen, instance)
		}
		if err := e.describeTable(member, "", chosen.Key, rows, m.Temper, at); err != nil {
			return "", fmt.Errorf("pick beat: %w", err)
		}
	}

	body := answeredBeatBody(answeredBy{creature: member, target: named.target, to: named.to}, chosen)
	// A PICK THAT SAYS SOMETHING TELLS ITSELF TO THOSE WHO SEE THE CREATURE,
	// AND ITS WORDS TO NOBODY HERE (rpg-project#933, R9): the line and whom it
	// was said to travel only in each member's [BeatSpeech] version
	// ([Encounter.answerTime]). A pick that says nothing keeps the shelf
	// every subject beat has.
	blankSpeech(body)
	audience := e.audienceFor(subjectBeat, member)
	if chosen.Answer.Say != "" {
		// A pick that says something names nobody it acts on here either: the
		// one it is said to is named only in the speech versions of those
		// who see them.
		delete(body, "target")
		_, seers, err := e.audienceOf(member)
		if err != nil {
			return "", fmt.Errorf("pick beat: %w", err)
		}
		audience = seers
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("pick beat: %w", err)
	}
	out, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: audience,
		Tags:     map[string]string{"tag": BeatAnswered},
		Payload:  payload,
	})
	if err != nil {
		return "", fmt.Errorf("pick beat: %w", err)
	}
	return out.ID, nil
}

// endDrivenTurn closes one driven member's turn: the clock end, the
// "turn-ended" beat, and the boundary announcement.
//
// SHARED BY THE TWO WAYS A DRIVEN TURN ENDS — the ordinary loop above, and a
// paused turn finished by [Encounter.Resume]. One body, so a resumed turn
// cannot end differently from an uninterrupted one.
func (e *Encounter) endDrivenTurn(bubble *clock.Turn, active core.EntityID) (uint64, bool, map[MemberID]*IntelDelta, error) {
	activeID := MemberID(active)

	// A step just executed (almost always a Strike) can have ended the fight
	// out from under this very turn: [Encounter.noticeDown], reached through
	// RecordTrain, dissolves a bubble that has run out of a side the instant it
	// notices (rpg-toolkit#1078, ByDefeat) — and a driven member's own
	// killing blow notices EXACTLY that. When it does, bubble is the same
	// *clock.Turn this call has held throughout, now idle: there is nothing
	// left to end, and nothing wrong — the "bubble-dissolved" beat that
	// noticing already appended tells the whole story of why this member's
	// own turn never explicitly closed. Calling bubble.End regardless would
	// ask an idle clock to end a turn it no longer has, and play/clock
	// refuses that with ErrIdle exactly as it should — which is what turned
	// a driven monster's own killing blow into an error on the CALLER's
	// verb (rpg-project#254's live walk, round 4) until this check existed.
	stillRunning, cerr := bubble.Contains(&clock.ContainsInput{ID: active})
	if cerr != nil {
		return 0, false, nil, fmt.Errorf("contains: %w", cerr)
	}
	if !stillRunning {
		return e.lastRecordedSeq(), false, nil, nil
	}

	out, eerr := bubble.End(&clock.EndInput{Actor: active})
	if eerr != nil {
		return 0, false, nil, fmt.Errorf("end: %w", eerr)
	}

	// ANNOUNCE HERE, not from the caller once the whole drive is done. This
	// call has just ended one driven member's turn and the clock has already
	// named the next; the loop above will drive that member NEXT. Announcing
	// from out there would publish this member's turn-end and the next one's
	// turn-start after the next one had already swung — the exact ordering
	// [Announcer]'s own doc exists to explain.
	seq, wrapped, looked, aerr := e.closeTurnBoundary(bubble, activeID, out)
	if aerr != nil {
		return 0, false, nil, fmt.Errorf("end: %w", aerr)
	}
	return seq, wrapped, looked, nil
}

// boundariesFrom translates the leaf's milestones into this composition's own
// vocabulary, keeping the two kinds anything publishes.
//
// clock.RoundStarted translates to NOTHING, and loses nothing: clock.Turn.End
// increments the round before stamping the TurnStarted that follows a wrap, so
// the round advancing is already visible as a changed Round on the next turn
// boundary. See [BoundaryKind] for why there is no round boundary at all.
//
// Anything else the leaf may grow — Ticked, MemberJoined, Merged — is skipped
// rather than mapped, so a new milestone kind cannot silently become a boundary
// nobody decided to publish.
func boundariesFrom(ms []clock.Milestone) []Boundary {
	crossed := make([]Boundary, 0, len(ms))
	for _, m := range ms {
		var kind BoundaryKind
		switch m.Kind {
		case clock.TurnStarted:
			kind = TurnStarted
		case clock.TurnEnded:
			kind = TurnEnded
		case clock.Dissolved:
			// NOT dropped for the reasons the default arm drops things, and
			// called out by name so it does not read that way. A fight ending
			// DOES become boundaries — one per member — but it cannot be built
			// here: clock.Turn.Dissolve stamps no Subject, because a clock
			// knows it emptied and not who it emptied of, and the roster
			// arrives BESIDE the milestones rather than inside them. See
			// combatEndBoundaries, which is where this one is translated.
			continue
		default:
			continue
		}
		crossed = append(crossed, Boundary{
			Kind:    kind,
			Subject: MemberID(m.Subject),
			Round:   m.Round,
		})
	}
	return crossed
}

// announce hands one clock advance's boundaries to the Announcer capability,
// at the moment they were crossed — after the composition has noticed what
// the advance itself started: a round a declared ending waits for
// (rpg-project#375, design §3.8; [Encounter.noticeRounds]).
func (e *Encounter) announce(bubble *clock.Turn, ms []clock.Milestone) error {
	if err := e.noticeRounds(bubble, ms); err != nil {
		return err
	}
	return e.announceBoundaries(boundariesFrom(ms))
}

// announceBoundaries is the half of announce that reaches the capability,
// shared by the milestone-translating path above and by producers like the
// fight-ending fan-out and status lapses, which build their own boundaries.
//
// context.Background() for the reason Strike below already uses it: this
// module's verbs take no context.Context, and threading one through every clock
// verb to reach here is a wider change than this slice asks for.
//
// An empty set is not announced. That is not an optimization — an advance that
// crossed nothing is not an event, and calling a capability to tell it nothing
// happened is how a capability learns to ignore its argument.
//
// A HEARING THAT PAUSES IS NOT A MALFUNCTION. An Announcer that answers
// [ErrAnnouncePaused] holds its hearing's window; the encounter keeps a
// [PauseBoundary] and answers nil, so the verb that crossed goes on with
// nothing after the crossing done: every drive and world pass stops at the
// pause, and every LATER announcement — the clock kept crossing — is kept on
// the pause, in order, and handed to the Announcer by [Encounter.Resume]
// rather than now. Nobody hears a crossing before the one paused ahead of it
// is answered.
func (e *Encounter) announceBoundaries(crossed []Boundary) error {
	if len(crossed) == 0 {
		return nil
	}
	if b := e.boundaryPaused(); b != nil {
		b.rest = append(b.rest, append([]Boundary(nil), crossed...))
		return nil
	}
	err := e.announcer.Announce(context.Background(), e, crossed)
	if errors.Is(err, ErrAnnouncePaused) {
		e.pauseAtBoundary(crossed)
		return nil
	}
	return err
}

// combatEndBoundaries fans one fight's ending out to the members it ended for.
//
// NOT part of boundariesFrom, and it cannot be. The leaf's clock.Dissolved
// milestone carries the round but no Subject — a clock knows it emptied, not
// who it emptied of — and the roster arrives beside the milestones rather than
// inside them. Turning "a clock emptied" into "the fight ended for each of
// these members" is this composition's own knowledge, the same kind as MemberID
// rather than core.EntityID, and pushing it down into play/clock would put a
// rulebook's opinion in a package that is not allowed to have one.
//
// PER MEMBER because the only subscriber that exists compares an ending's
// subject against its own owner (dnd5e/conditions.RagingCondition.onCombatEnd).
// A single subject-less ending would match nobody and expire nothing — which is
// the state combat end has actually been in since it was written.
//
// The round comes from the milestone rather than from the caller, so the one
// number in the answer still has exactly one source.
//
// ERRORS rather than returning nothing when the milestones hold no
// clock.Dissolved. bubble.Dissolve has just reported success, so its absence is
// a broken contract and not an empty result — and a silent empty here is
// precisely how CombatEndTopic came to have a subscriber and no publisher.
func combatEndBoundaries(ms []clock.Milestone, members []MemberID) ([]Boundary, error) {
	round, found := 0, false
	for _, m := range ms {
		if m.Kind == clock.Dissolved {
			round, found = m.Round, true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("combat end boundaries: %w", ErrNoDissolveMilestone)
	}

	crossed := make([]Boundary, 0, len(members))
	for _, id := range members {
		crossed = append(crossed, Boundary{Kind: CombatEnded, Subject: id, Round: round})
	}
	return crossed, nil
}

// combatStartBoundaries fans a fight's start out to the members it started
// for — at formation its whole order, at a join the one who joined — on the
// fight's round at that moment ([CombatStarted]). Each member named in
// surprised has its start say so ([Boundary.Surprised]); a join passes none.
func combatStartBoundaries(members, surprised []MemberID, round int) []Boundary {
	crossed := make([]Boundary, 0, len(members))
	for _, id := range members {
		crossed = append(crossed, Boundary{
			Kind: CombatStarted, Subject: id, Round: round, Surprised: slices.Contains(surprised, id),
		})
	}
	return crossed
}

// executeTurnIntent runs one Act call's answer and reports whether this
// member's turn is over — [Pass], an [ErrBadIntent]-refused [Attack] or
// [Move], or a [Move] that made no progress at all all end the turn the same
// way; a successful [Attack] or [Move] leaves it running so the driver is
// asked again against the updated budget and view. A refused Attack and a
// Pass that names its cause say so on the story first ([BeatStayed]).
//
// [Routed] is the one arm that is ALWAYS the end of the turn, however its walk
// went: arrived, stopped by a wall, dropped, or never started. That is the
// intent's own contract rather than a decision made here — a compelled
// creature's turn IS the walk — and it is why the arm has no "still going"
// branch. A Routed walk that PAUSES is the one case that reports the turn not
// over, which is the same thing a paused Move reports and means the same
// thing: the turn is waiting, not finished.
//
// budget is mutated in place: the one thing every branch here shares is that
// what it spends must be visible to the NEXT buildMonsterView call, and a
// return value the caller has to remember to feed back in is exactly the
// kind of two-truths bug this composition's own field.go doc warns against
// elsewhere.
//
// coords locates this call inside its member's turn, and is carried for one
// reason: a [Move] that pauses has to store where to pick the TURN up, not
// just where to pick the WALK up. See [pause].
func (e *Encounter) executeTurnIntent(
	activeID MemberID, m *memberRecord, view MonsterView, intent TurnIntent, budget *TurnBudget,
	coords turnCoords,
) (done bool, deltas map[MemberID]*IntelDelta, err error) {
	if _, pass := intent.(Pass); !pass {
		// Anything but a Pass may change who stands: the wake's one
		// participation assessment is dropped once it has executed.
		defer func() { e.wakeParticipation = nil }()
	}
	switch it := intent.(type) {
	case Delegated:
		return false, nil, fmt.Errorf("unresolved behavior delegation: %w", ErrBadIntent)
	case Pass:
		// A PASS THAT NAMES ITS CAUSE IS TOLD (rpg-toolkit#2001): the word
		// the driver carried out needed no doing, and the story says so
		// rather than going silent. A zero Pass is a creature with nothing
		// to do, and the turn-ended beat already says all of that.
		//
		// A NON-ZERO CAUSE THAT IS NOT A REF IS MALFORMED, not silent — the
		// Routed arm's rule and reason: a cause nobody can read makes the
		// beat unnarratable, and dropping it would be the silence this arm
		// exists to end. It aborts the verb with ErrNoCause.
		//
		// A STAND THE TABLE CANNOT BE TOLD IS MALFORMED TOO (ruling 26a,
		// stand.go): a Diagnostic says the creature stands for a reason, and a
		// stand with no cause or no sentence would be the silence the ruling
		// ends, with the host's words the only ones written.
		if it.Diagnostic != "" && (it.Cause == (core.Ref{}) || it.Why == "") {
			return false, nil, fmt.Errorf("pass %q: a stand with a diagnostic names its cause and its sentence: %w", activeID, ErrNoCause)
		}
		if it.Cause != (core.Ref{}) {
			if cerr := it.Cause.IsValid(); cerr != nil {
				return false, nil, fmt.Errorf("pass %q: %w: %w", activeID, ErrNoCause, cerr)
			}
			if berr := e.appendStayedBeat(activeID, it.Cause, it.Why, uint64(e.clock.ToData().HighWater)); berr != nil {
				return false, nil, berr
			}
		}
		if it.Diagnostic != "" {
			if derr := e.appendStandDiagnostic(activeID, it.Cause, it.Diagnostic); derr != nil {
				return false, nil, derr
			}
		}
		// A PURSUIT THAT FOUND NOBODY (memory.go, rpg-project#668 R3): the
		// creature's own memory of whom it walked after becomes lost.
		if it.Loses != "" {
			if lerr := e.loseMemory(activeID, it.Loses); lerr != nil {
				return false, nil, lerr
			}
		}
		return true, nil, nil

	case Attack:
		// AN ATTACK OFF THE TURN CLOCK IS AN ERROR, NOT A SKIP
		// (rpg-project#465, design §2). An enemy in reach on the world clock
		// is a fight sight that has already formed, so a table that reaches
		// here is describing a world that cannot happen — and quietly
		// passing would leave the author's `attack:` entry looking like it
		// fired and did nothing.
		if coords.Clock == ClockWorld {
			return false, nil, fmt.Errorf("%q swung on the world clock: %w", activeID, ErrAttackOffTurn)
		}
		if why := attackRefusal(view, it); why != "" {
			// ErrBadIntent: not a driver malfunction (see the type's own
			// doc) — this member's turn simply ends, exactly like Pass.
			//
			// AND IT SAYS WHY (rpg-toolkit#2000). This is the one place an
			// attack is judged, so it is the one place that can say why
			// one did nothing — for the table driver's `attack:` and for
			// any other driver's Attack alike. It used to end the turn in
			// silence, and the story went from `answered … attack` to
			// `turn-ended` with nothing between: the author could not tell
			// a goblin that chose to stand from one that could not reach.
			if berr := e.appendStayedBeat(activeID, intentCauseAttack, why, uint64(e.clock.ToData().HighWater)); berr != nil {
				return false, nil, berr
			}
			return true, nil, nil
		}

		// context.Background() rather than a threaded caller context: no
		// verb on this composition accepts one today (EndTurn, form, Step —
		// see this module's CLAUDE.md, "play/* leaves take no
		// context.Context"), and Striker is the first capability that does,
		// by the brief's own design. Plumbing a context through every
		// verb between a host's request and here is a bigger change than
		// this slice asks for; the day Striker's own implementation needs
		// cancellation propagated from the host, that is the day to revisit
		// this rather than the day to speculatively add it everywhere now.
		// AN ATTACK TURNS THE ATTACKER TOWARD ITS TARGET (design R13), before
		// the swing, so the record the striker writes and every sighting it
		// refreshes see the attacker turned. The target's cell as this
		// attacker sees it: attackRefusal above has already required that
		// it is in sight.
		if ferr := e.faceHeld(m, it.Target); ferr != nil {
			return false, nil, ferr
		}

		if serr := e.striker.Strike(context.Background(), e, activeID, it.Target, it.Action); serr != nil {
			if errors.Is(serr, ErrStrikePaused) {
				// NOTHING IS ZEROED: the sheet paid for the swing, and the
				// resumed turn's next view reads it there.
				e.pause = &pause{
					kind:   PauseTurn,
					member: activeID,
					act:    e.CurrentAct(),
					outer:  e.outerActs(),
					turn: &turnPause{
						round: coords.Round, movementFeet: budget.MovementFeet, intent: coords.Intent, bound: coords.Bound,
						afterStrike: true,
					},
				}
				return false, nil, nil
			}
			return false, nil, fmt.Errorf("strike: %w", serr)
		}
		return false, nil, nil

	case Activate:
		// A CREATURE USES AN ABILITY (rpg-project#1131, ADR-0051): judged
		// first and told when refused, then asked of the host, which spends
		// the price on the sheet and tells the story itself. NOT terminal: the
		// loop builds the next view from the sheet, which now says what was
		// spent, and this module counts nothing.
		why, jerr := e.activateRefusal(activeID, it.Ability, coords.Clock)
		if jerr != nil {
			return false, nil, jerr
		}
		if why != "" {
			if berr := e.appendStayedBeat(activeID, intentCauseActivate, why, uint64(e.clock.ToData().HighWater)); berr != nil {
				return false, nil, berr
			}
			return true, nil, nil
		}
		if aerr := e.activator.Activate(context.Background(), e, activeID, it.Ability); aerr != nil {
			return false, nil, fmt.Errorf("activate: %w", aerr)
		}
		return false, nil, nil

	case Move:
		// A HELD MEMBER'S WALK DOES NOT HAPPEN (rpg-project#990): before
		// anything is charged, a run included, it stays where it is, the
		// story says why, and its turn ends. The world round goes on.
		if len(view.CannotMove) > 0 {
			return e.stayHeld(activeID, intentCauseMove, view.CannotMove)
		}
		// A RUN IS CHARGED BEFORE IT IS MEASURED (rpg-project#671, R17): the
		// speed it adds is what makes the longer path affordable. A run the
		// turn cannot pay for ends it, told ([Encounter.refuseUnpaidDash]).
		if it.Dash {
			if refused, rerr := e.refuseUnpaidDash(activeID, budget, view.SpeedFeet, coords.Clock); refused || rerr != nil {
				return refused, nil, rerr
			}
		}
		cellsAffordable := CellsFromFeet(budget.MovementFeet)
		if len(it.Path) == 0 || len(it.Path) > cellsAffordable {
			// ErrBadIntent: a driver asking for more than its own budget, or
			// for nothing at all (that is what Pass is for) — this member's
			// turn ends rather than executing a path it did not fully ask
			// for. A pause facing that is not a bearing is the same
			// malformed ask.
			return true, nil, nil
		}
		if validateWaypointPause(it.Pause) != nil {
			return true, nil, nil
		}

		// NIMBLE BEFORE IT WALKS (rpg-toolkit#2032): a member whose sheet
		// lets it Disengage as a bonus action spends it here, before a first
		// step that would leave a hostile's reach, and the walk below is then
		// the same walk it always was.
		disengageDeltas, derr := e.disengageBeforeWalk(activeID, m, it.Path, coords.Clock)
		if derr != nil && !errors.Is(derr, errNoDisengage) {
			return false, nil, derr
		}

		at := uint64(e.clock.ToData().HighWater)
		audience := e.audienceFor(subjectBeat, activeID)

		// A Move is the member's own decision and its steps name no cause —
		// except a run, which names the word that spent the swing on it, so
		// a reader can tell a creature that ran from one that walked.
		cause := core.Ref{}
		if it.Dash {
			cause = tableCauseDash
		}

		// OWN, Dash or no Dash: a cause names what moved the body, never how.
		res, werr := e.walkFor(coords.Clock, context.Background(), activeID, m, it.Path, audience, at, cause, MoveOwn)
		if werr != nil {
			return false, nil, werr
		}

		// A WALK THAT NAMES ITS TARGET ENDS FACING IT (design R13): the
		// target's cell as this walker holds it, its current sighting first
		// and its memory after — the cell its path was routed to, never a
		// live read of where the target really is. Before the walk's one
		// sight refresh, so every observer sees the turn. Only a walk that
		// finished here: a body is not turning toward anybody, and a paused
		// walk is still walking — its pause keeps the target, and the resume
		// turns it ([Encounter.finishPausedIntent]). A walk that ends on a
		// patrol waypoint with a wait stops there instead, facing the
		// waypoint's facing ([WaypointPause], rpg-project#624).
		if res.paused == nil && !res.dropped && res.moved > 0 {
			face := walkFace{member: it.Target, pause: it.Pause}
			if ferr := e.faceWalkEnd(m, face); ferr != nil {
				return false, nil, ferr
			}
		}

		// CHARGED HERE, once, for whatever the walk actually took — and a
		// walk that paused is charged for its own half NOW rather than on
		// resume, so the stored budget is already true and a reload cannot
		// find a turn that owes movement to a loop that is no longer
		// running.
		budget.MovementFeet -= res.moved * FeetPerCell

		intelDeltas, serr := e.settleWalkOn(coords.Clock, audience, res.moved+res.opened)
		if serr != nil && !errors.Is(serr, errNoSettle) {
			return false, nil, serr
		}
		intelDeltas = mergeIntelDeltas(disengageDeltas, intelDeltas)

		// A REACTOR IS BEING ASKED. The step is announced and not taken; the
		// mover still stands where the announcement said. Everything needed
		// to finish this turn goes onto the encounter, the story gets a beat
		// saying so, and the turn is reported NOT over.
		if res.paused != nil {
			e.pause = &pause{
				kind:      PauseTurn,
				member:    activeID,
				from:      res.from,
				to:        res.to,
				remaining: res.pending,
				moved:     res.moved,
				at:        at,
				audience:  audience,
				cause:     cause,
				act:       e.CurrentAct(),
				outer:     e.outerActs(),
				turn: &turnPause{
					round: coords.Round, movementFeet: budget.MovementFeet, intent: coords.Intent, bound: coords.Bound,
					face: walkFace{member: it.Target, pause: cloneWaypointPause(it.Pause)},
				},
			}
			if _, berr := e.appendWindowOpenedBeat(
				activeID, res.from, res.to, at, res.paused.Windows, cause,
			); berr != nil {
				return false, intelDeltas, fmt.Errorf("window beat: %w", berr)
			}
			return false, intelDeltas, nil
		}

		// A body takes no further intent. The turn ends whatever progress the
		// walk made first, rather than reporting "still going" and asking a
		// downed member what it would like to do next.
		if res.dropped {
			// Whatever the successful cells changed about who can see whom is
			// still true — the walk stopped, it did not un-happen — so the
			// deltas the refresh above produced travel with the ended turn.
			return true, intelDeltas, nil
		}

		// Zero cells succeeded: the driver asked for a path that could not
		// even start from here. Ending the turn rather than re-asking
		// avoids spinning on a request that will not succeed differently
		// next time this same view is built.
		return res.moved == 0, intelDeltas, nil

	case Routed:
		// A MALFORMED INTENT, NOT A BAD DECISION. An unnamed cause makes the
		// walk unnarratable and a policy nobody carries out makes it
		// unroutable; neither is a choice this member could have made
		// differently against a different view, which is the line
		// ErrBadIntent's own doc draws. They abort the caller's verb the way
		// the default arm below aborts it for an intent type nobody wrote.
		if cerr := it.Cause.IsValid(); cerr != nil {
			return false, nil, fmt.Errorf("routed %q: %w: %w", activeID, ErrNoCause, cerr)
		}
		// A TURN WALKS ON ITS OWN LEGS (rpg-project#825, design R1): own (the
		// zero value) or compelled, never displaced. The same malformed-intent
		// class as an unnamed cause, for the same reason.
		if it.Kind.Displaced() || !it.Kind.known() {
			return false, nil, fmt.Errorf("routed %q: kind %q: %w", activeID, it.Kind, ErrBadMoveKind)
		}
		if !it.Cornered.known() {
			return false, nil, fmt.Errorf("routed %q: cornered %q: %w", activeID, it.Cornered, ErrBadCornered)
		}

		// AN ANCHOR NOBODY IS STANDING ON, on the other hand, IS a decision:
		// a driver naming a member who has left the map or was never on it
		// has decided to chase a ghost. ErrBadIntent — this member's turn
		// simply ends, exactly like Pass. So is naming both a member and a
		// cell, or neither: the intent does not say what it is measured from.
		anchorCell, known := e.routedAnchor(it)
		if !known || validateWaypointPause(it.Pause) != nil ||
			(it.GivesUp != "" && (it.AnchorAt == nil || it.Policy != MoveToward)) {
			return true, nil, nil
		}

		// The Move arm's hold (rpg-project#990), for ANY walk on this
		// member's own legs: a compelled one is still the member moving under
		// its own power, and a held creature ordered to flee does not walk.
		if len(view.CannotMove) > 0 {
			return e.stayHeld(activeID, it.Cause, view.CannotMove)
		}

		// A RUN IS ROUTED BEFORE IT IS CHARGED (rpg-project#1949, call 21b),
		// where the Move arm charges first: a Move's path is already known,
		// and a routed walk's is not. The route is asked for the movement the
		// run WOULD add, and the run is charged below only when that route
		// has a step, so a cornered runner never pays for a run it cannot use
		// and still has the action its cornered answer may spend.
		reach := budget.MovementFeet
		if it.Dash {
			reach += view.SpeedFeet
		}

		// THE BUDGET IS THE TURN'S OWN, converted once here. This is what
		// makes "as far as this turn's movement reaches" true of a resumed
		// turn as well as a fresh one: the pause charged what it walked
		// before it stored the budget, so a route asked after a resume is
		// asked for what is left.
		//
		// AN AUTHORED CELL IS WALKED ONTO, NOT UP TO. [MoveToward] stops
		// BESIDE its anchor because the anchor is normally a creature and
		// nobody stands on one; a cell somebody wrote on the map is a place to
		// BE, and stopping one short of it would be the engine reading
		// `toward: { at: [3, 4] }` as "near the front room". So an authored
		// cell routes by the exact-cell search a monster's own path already
		// uses, and only a member anchor goes through the policy.
		route, rerr := e.routedRoute(activeID, it, anchorCell, CellsFromFeet(reach))
		if rerr != nil {
			return false, nil, fmt.Errorf("routed %q: %w", activeID, rerr)
		}

		// NOWHERE TO GO IS STILL THE WHOLE TURN — AND IT SAYS SO NOW. A
		// creature pinned against a wall, or already standing where it was
		// sent, has obeyed; the turn ends with no movement.
		//
		// IT USED TO END IN SILENCE, and that silence cost a walk (Kirk,
		// rpg-project#465): the bandits spent a round of the world each tick
		// and nobody could tell from the log whether they had been asked,
		// had refused, or had been sent somewhere unreachable. A spent round
		// that moved nobody has to be visible, so the route's own sentence
		// goes down the story instead of being dropped.
		at := uint64(e.clock.ToData().HighWater)

		if len(route.Path) == 0 {
			// WHY IT IS STILL decides what it does: a walker that has
			// arrived or cannot move stands, and only a CORNERED one gives
			// the compulsion's answer ([CorneredAnswer]).
			why, cornered := e.whyStill(activeID, it, anchorCell, CellsFromFeet(reach), route.StoppedBy)
			var berr error
			if cornered {
				berr = e.answerCornered(activeID, it, why, coords.Clock, at)
			} else {
				berr = e.appendStayedBeat(activeID, it.Cause, why, at)
			}
			if berr != nil {
				return false, nil, berr
			}
			// A SEARCH WITH NOWHERE LEFT TO GO IS OVER (memory.go, R5): it
			// stands on its search cell, or nothing brings it nearer.
			if it.GivesUp != "" {
				if gerr := e.giveUpSearch(activeID, it.GivesUp); gerr != nil {
					return false, nil, gerr
				}
			}

			return true, nil, nil
		}

		// Somewhere to go: the run is charged now, as the Move arm charges
		// it, and adds the speed the route was already asked for.
		if it.Dash {
			if refused, rerr := e.refuseUnpaidDash(activeID, budget, view.SpeedFeet, coords.Clock); refused || rerr != nil {
				return refused, nil, rerr
			}
		}

		// The Move arm's rule, for the Move arm's reason: a nimble creature
		// sent running still spends its bonus action to get out cleanly. The
		// route is known now, so its steps are too.
		disengageDeltas, derr := e.disengageBeforeWalk(activeID, m, route.Path, coords.Clock)
		if derr != nil && !errors.Is(derr, errNoDisengage) {
			return false, nil, derr
		}

		audience := e.audienceFor(subjectBeat, activeID)

		// THE INTENT'S KIND: this creature IS walking — of its own accord on a
		// table chase (the zero value), or under somebody else's orders
		// (compelled) — and either way it provokes exactly as its own walk
		// would. Being compelled to run is not being shoved.
		res, werr := e.walkFor(coords.Clock, context.Background(), activeID, m, route.Path, audience, at, it.Cause, it.Kind)
		if werr != nil {
			return false, nil, werr
		}

		// The Move arm's facing rule, for a route measured TOWARD a member:
		// it ends facing the anchor's cell, the one the route was asked for.
		// Not a flight — a creature running from something does not end its
		// run turned toward it — and not an authored cell, which names a
		// place and not a target.
		// As the walker holds the anchor, the Move arm's reading, so a
		// resumed walk ends on the same answer.
		face := routedFace(it)
		if res.paused == nil && !res.dropped && res.moved > 0 {
			if ferr := e.faceWalkEnd(m, face); ferr != nil {
				return false, nil, ferr
			}
		}

		// Charged here, once, for what the walk actually took — the Move
		// case's rule, for the Move case's reason.
		budget.MovementFeet -= res.moved * FeetPerCell

		intelDeltas, serr := e.settleWalkOn(coords.Clock, audience, res.moved+res.opened)
		if serr != nil && !errors.Is(serr, errNoSettle) {
			return false, nil, serr
		}
		intelDeltas = mergeIntelDeltas(disengageDeltas, intelDeltas)

		if res.paused != nil {
			// TERMINAL SURVIVES THE WINDOW. The flag and the cause go into
			// the pause because the resume has to finish a walk that ends
			// the turn and names why it happened, and neither fact is
			// re-derivable from the cells left to walk.
			e.pause = &pause{
				kind:      PauseTurn,
				member:    activeID,
				from:      res.from,
				to:        res.to,
				remaining: res.pending,
				moved:     res.moved,
				at:        at,
				audience:  audience,
				cause:     it.Cause,
				moveKind:  it.Kind,
				act:       e.CurrentAct(),
				outer:     e.outerActs(),
				turn: &turnPause{
					round: coords.Round, movementFeet: budget.MovementFeet, intent: coords.Intent, bound: coords.Bound,
					terminal: true, face: face,
				},
			}
			if _, berr := e.appendWindowOpenedBeat(
				activeID, res.from, res.to, at, res.paused.Windows, it.Cause,
			); berr != nil {
				return false, intelDeltas, fmt.Errorf("window beat: %w", berr)
			}
			return false, intelDeltas, nil
		}

		// A SEARCH THAT ARRIVED IS OVER NOW, not on its next turn (memory.go,
		// R5), so the creature's next pick already reads `enemy: none`.
		if it.GivesUp != "" {
			if here, placed := e.canvas.GetEntityPosition(string(activeID)); placed && here == anchorCell {
				if gerr := e.giveUpSearch(activeID, it.GivesUp); gerr != nil {
					return false, intelDeltas, gerr
				}
			}
		}

		// Every other way the walk can end — arrived, dropped, stopped by a
		// wall, stopped without moving at all — ends the turn, because that
		// is what terminal means. There is no arm here for "still going".
		return true, intelDeltas, nil

	default:
		return false, nil, fmt.Errorf("driver returned %T: %w", intent, ErrBadTurnOutcome)
	}
}

// intentBound is how many times one turn's worth of doing may ask its driver
// for an intent ([Encounter.driveOneMonsterTurn]'s anti-spin bound): one
// attack, one terminating Pass, and however many cells the member could ever
// ask for one at a time — TWICE its movement, because a `dash` adds its speed
// once more mid-turn (rpg-project#671) and a bound read before the run must
// not refuse the longer walk the run bought. Read at the turn's start, where
// the movement is the speed, so twice it is the most a turn can walk. On both
// clocks. It does not count abilities: a turn adds one for each its sheet
// lists ([Encounter.driveOneMonsterTurn]) and a round of the world adds none.
func intentBound(budget TurnBudget) int {
	return 2 + 2*CellsFromFeet(budget.MovementFeet)
}

// dashSpent is the sentence a run with the action already spent is refused
// with ([Encounter.refuseUnpaidDash]).
const dashSpent = "its action is spent"

// dashUnpayable is the sentence a run on a turn is refused with when no host
// is wired to pay for it ([Actors.Dasher] is nil).
const dashUnpayable = "nobody can be paid for its run"

// refuseUnpaidDash pays for a run (rpg-project#671, R17), before its walk, or,
// when the turn cannot pay for it, refuses it: [ErrBadIntent], the turn ends,
// and the story says why with a stayed beat naming `encounter:table:dash` and
// the reason. speedFeet is the view's [MonsterView.SpeedFeet], the number the
// driver cut the run to.
//
// THE CREATURE'S SHEET IS THE JUDGE OF COST, as it is of a swing
// ([attackRefusal]; rpg-project#1131). The speed is ADDED to the movement left,
// as a player's Dash adds it (RAW; a creature that walked three cells of six
// and then runs has nine left, not six) — the feet are this module's. What a
// run costs on a turn is an action, and that is the sheet's to spend:
//
//   - On the world clock nobody is asked and nothing is paid: there is no
//     swing to forfeit, and the run is the added speed alone.
//   - On a turn it is ASK, THEN SPEND, THEN TELL, as a Disengage is. The sheet
//     is read now; with no action left the run is refused ([dashSpent]) and
//     the [Dasher] is not asked; with no [Dasher] wired it is refused
//     ([dashUnpayable]) and no speed is added; otherwise the Dasher is asked,
//     and only a success adds the speed. A Dasher that fails aborts the verb
//     (the error is returned) with nothing added and nothing told.
//
// The [TableDriver] never reaches a refusal for want of an action — a run after
// the swing is not on its table ([behavior.Facts.CanDash], set by
// [factsFromView]) — and the backstop is for any other driver, which could
// otherwise run on an action it no longer has.
func (e *Encounter) refuseUnpaidDash(
	member MemberID, budget *TurnBudget, speedFeet int, kind ClockKind,
) (refused bool, err error) {
	if kind == ClockWorld {
		budget.MovementFeet += speedFeet

		return false, nil
	}

	sheet, err := e.sheetOf(member)
	if err != nil {
		return false, fmt.Errorf("run %q: %w", member, err)
	}
	why := ""
	if actions, _ := turnNumbers(sheet, kind); actions <= 0 {
		why = dashSpent
	} else if e.dasher == nil {
		why = dashUnpayable
	}
	if why != "" {
		if berr := e.appendStayedBeat(member, tableCauseDash, why, uint64(e.clock.ToData().HighWater)); berr != nil {
			return false, berr
		}

		return true, nil
	}

	// context.Background() for the Striker call's reason: no verb on this
	// composition takes a caller context today.
	if derr := e.dasher.Dash(context.Background(), e, member); derr != nil {
		return false, fmt.Errorf("run %q: %w", member, derr)
	}
	budget.MovementFeet += speedFeet

	return false, nil
}

// stillArrived and stillNoMovement are the sentences a [Routed] walker with an
// empty route stands with when it is NOT cornered ([Encounter.whyStill]).
const (
	stillArrived    = "already where it was sent"
	stillNoMovement = "cannot move: it has no movement this turn"
)

// whyStill is why a [Routed] walker's route has no step, and whether that is
// being CORNERED ([CorneredAnswer]). Three reasons, in this order:
//
//   - ARRIVED: sent toward its anchor and already within one cell of it (or
//     on the authored cell it was sent to). It has obeyed; it stands.
//   - CANNOT MOVE: the walk could reach no cell at all (a speed of nothing
//     this turn: grappled, restrained). It stands. A creature HELD by its
//     sheet ([SheetFacts.CannotMove]) never routes: it stays held first.
//   - CORNERED: anything else, which is the route's own sentence (nowhere
//     farther, nowhere nearer). The compulsion's answer applies.
//
// No reason is an empty sentence: the two routes that return empty without
// one ([cellQuery.routeToward] beside its anchor, and a budget of nothing)
// are the first two reasons, and every other empty route names why.
func (e *Encounter) whyStill(
	member MemberID, it Routed, anchor spatial.Position, reachCells int, stoppedBy string,
) (string, bool) {
	if it.Policy == MoveToward {
		if from, placed := e.canvas.GetEntityPosition(string(member)); placed && e.Distance(from, anchor) <= 1 {
			return stillArrived, false
		}
	}
	if reachCells <= 0 {
		return stillNoMovement, false
	}
	return stoppedBy, true
}

// dodgeUnpayable is the sentence a cornered Dodge on a turn is refused with
// when no host is wired to pay for it ([Actors.Dodger] is nil).
const dodgeUnpayable = "nobody can be paid for its dodge"

// answerCornered carries out a cornered [Routed] walker's answer
// ([Routed.Cornered]) and tells it: one stayed beat naming the walk's cause
// and stoppedBy, the route's own sentence for why there was nowhere to go.
//
//   - The zero value and [CorneredStand] stand: the beat as it always was.
//   - [CorneredDodge] on the world clock stands: there is no action to pay
//     with and no swing to dodge, and a swing would have formed a fight.
//   - [CorneredDodge] on a turn is ASK, THEN SPEND, THEN TELL, as a run is
//     ([Encounter.refuseUnpaidDash]). With no action left ([dashSpent]) or
//     no [Dodger] wired ([dodgeUnpayable]) it is refused in words — the beat
//     says "<stoppedBy>: it cannot dodge: <why>" — and the walker stands.
//     Otherwise the Dodger is asked, its sheet pays the action and holds the
//     dodging status, and the beat carries `"dodged": true`. A Dodger that
//     fails aborts the verb with nothing told.
func (e *Encounter) answerCornered(
	member MemberID, it Routed, stoppedBy string, kind ClockKind, at uint64,
) error {
	if it.Cornered != CorneredDodge || kind == ClockWorld {
		return e.appendStayedBeat(member, it.Cause, stoppedBy, at)
	}

	sheet, err := e.sheetOf(member)
	if err != nil {
		return fmt.Errorf("dodge %q: %w", member, err)
	}
	why := ""
	if actions, _ := turnNumbers(sheet, kind); actions <= 0 {
		why = dashSpent
	} else if e.dodger == nil {
		why = dodgeUnpayable
	}
	if why != "" {
		return e.appendStayedBeat(member, it.Cause, stoppedBy+": it cannot dodge: "+why, at)
	}

	// context.Background() for the Striker call's reason: no verb on this
	// composition takes a caller context today.
	if derr := e.dodger.Dodge(context.Background(), e, member); derr != nil {
		return fmt.Errorf("dodge %q: %w", member, derr)
	}

	return e.appendStayed(member, it.Cause, stoppedBy, true, at)
}

// meleeReachCells is the v1 reading of "a hostile's melee reach" for the
// bonus-action Disengage decision: one cell, 5 feet — the reach of every
// melee weapon a creature carries without the reach property.
//
// A NUMBER, NOT A SHEET READ, because the sheet cannot tell this module which
// of a creature's actions is melee: [ActionView.Kind] is opaque (C1) and
// [ActionView.RangeFeet] is a ranged action's long range as readily as a
// sword's reach, so "the longest action" would put every archer's 80 feet
// around them. The day a reach weapon or a long-limbed stat block needs the
// 10-foot answer, the sheet gains a melee-reach fact and this constant goes.
const meleeReachCells = 1

// disengageBeforeWalk is the composition's half of a bonus-action Disengage
// (rpg-toolkit#2032): when the walker's sheet names a
// [SheetFacts.BonusDisengage] trait, its sheet says a bonus action is left
// ([SheetFacts.Turn]; rpg-project#1131), a [Disengager] is wired, and ANY step
// of the walk leaves the melee reach of a standing hostile the walker is in
// reach of at that step, it asks the Disengager, whose sheet spends the bonus
// action, and tells the story one [BeatActivated] beat naming the trait.
// Otherwise it does nothing at all. This module counts nothing down: the next
// view, and the next ask, read the sheet again.
//
// THE WALK THAT WILL HAPPEN, NOT THE PATH THAT WAS ASKED. The walk ends where
// its walker can stand ([Encounter.standableEnd], rpg-toolkit#2031), so the
// path is trimmed here the same way [Encounter.walkPath] trims it. A path cut
// to nothing — its only cell an ally's — walks nobody anywhere, and a bonus
// action spent on it would be a disengage the story told for a goblin that
// never moved. The ask moves nobody, so the walk below trims to the same cells.
//
// EVERY STEP, NOT THE FIRST. Any step that leaves a threatening hostile's
// reach provokes: a goblin that slides round a fighter and leaves on its
// second cell is leaving that fighter's reach as surely as one that backs
// straight off. A creature Disengages once, before it moves, and the status
// lasts the turn — so one ask covers the whole walk. Every other body is held
// where it stands for the decision: nobody else moves inside this walk.
//
// THE WORLD CLOCK NEVER REACHES THE ASK. A round of the world carries no action
// economy at all, so it has no bonus action to pay with ([turnNumbers]), and
// nobody on the world clock can stand in a hostile's reach: that is a fight,
// and it would have formed.
//
// ASK, THEN SPEND, THEN TELL. A Disengager that fails aborts the verb with
// nothing spent and nothing told, so the story never claims a disengage the
// sheet did not take.
//
// errNoDisengage is disengageBeforeWalk's news that this walk needs no
// bonus-action Disengage: no disengager is wired, the clock is the world's,
// there is no path, or the sheet has none to spend (#2220: an error may carry
// the news, not the blame).
var errNoDisengage = errors.New("no disengage before this walk")

func (e *Encounter) disengageBeforeWalk(
	member MemberID, m *memberRecord, path []spatial.Position, kind ClockKind,
) (map[MemberID]*IntelDelta, error) {
	if e.disengager == nil || kind == ClockWorld || len(path) == 0 {
		return nil, errNoDisengage
	}
	sheet, err := e.sheetOf(member)
	if err != nil {
		return nil, fmt.Errorf("disengage %q: %w", member, err)
	}
	if sheet.BonusDisengage.Ref == "" {
		return nil, errNoDisengage
	}
	if _, bonus := turnNumbers(sheet, kind); bonus <= 0 {
		return nil, errNoDisengage
	}
	// The cells it will walk, judged as the walk judges them: its own walk,
	// with the doors it opens standing open ([Encounter.walkableEnd]).
	walked, err := e.walkableEnd(member, path, true)
	if err != nil {
		return nil, fmt.Errorf("disengage %q: %w", member, err)
	}
	if len(walked) == 0 {
		return nil, errNoDisengage
	}
	leaves, err := e.walkLeavesHostileReach(member, m, walked)
	if err != nil {
		return nil, fmt.Errorf("disengage %q: %w", member, err)
	}
	if !leaves {
		return nil, errNoDisengage
	}

	// context.Background() for the Striker call's reason: no verb on this
	// composition takes a caller context today.
	if err := e.disengager.Disengage(context.Background(), e, member); err != nil {
		return nil, fmt.Errorf("disengage %q: %w", member, err)
	}

	out, err := e.RecordActivation(&RecordActivationInput{Actor: member, Ability: sheet.BonusDisengage})
	if err != nil {
		return nil, fmt.Errorf("disengage %q: %w", member, err)
	}

	return out.IntelDeltas, nil
}

// walkLeavesHostileReach reports whether any consecutive step of walked —
// from the walker's own cell onward — leaves the melee reach
// ([meleeReachCells]) of a member who is opposed to the walker, standing, and
// in reach of it at the start of that step.
//
// READ FROM THE ENCOUNTER'S OWN TRUTH, not the walker's testimony: whether a
// step provokes is a fact about where bodies are, and a creature that has
// lost sight of the fighter beside it is still beside it.
func (e *Encounter) walkLeavesHostileReach(
	member MemberID, m *memberRecord, walked []spatial.Position,
) (bool, error) {
	from, err := e.cellOf(m)
	if err != nil {
		return false, fmt.Errorf("position: %w", err)
	}
	down, err := e.downNow()
	if err != nil {
		return false, err
	}
	var threats []spatial.Position
	for id := range e.members {
		if id == member || down[id] || !e.opposed(member, id) {
			continue
		}
		if at, placed := e.canvas.GetEntityPosition(string(id)); placed {
			threats = append(threats, at)
		}
	}

	reach := float64(meleeReachCells)
	prev := from
	for _, cell := range walked {
		for _, at := range threats {
			if e.Distance(prev, at) <= reach && e.Distance(cell, at) > reach {
				return true, nil
			}
		}
		prev = cell
	}

	return false, nil
}

// turnCoords locates one Act call inside its member's turn: which round, and
// which of the bounded run of intents this is.
//
// It exists because a pause is not a fact about a walk alone. The walk knows
// which cells are left; only the turn knows how many more times its driver may
// be asked, and a resume that lost the second number would hand a misbehaving
// driver a fresh allowance of intents for every window it opened
// (rpg-project#316 rung 3, finding 4).
type turnCoords struct {
	// Round is the bubble's round, rebuilt into the monster view on resume.
	Round int

	// Intent is the inner loop's counter for THIS call, and Bound its limit.
	Intent int
	Bound  int

	// Clock is which clock this turn's worth of doing is running on —
	// [ClockTurn] inside a fight, [ClockWorld] for a round of the world. It
	// is what decides whether a step is announced to the [Mover] and whether
	// an [Attack] is a legal intent at all.
	Clock ClockKind
}

// walkResult reports what one Move intent's cell loop did.
//
// Three outcomes, and they are exclusive: the walk finished (or a wall
// stopped it), a reaction dropped the mover, or a reactor is being asked.
type walkResult struct {
	// moved is how many cells were actually stepped.
	moved int

	// opened is how many shut doors the walk opened on its way
	// ([Encounter.openAhead]). An opened door changed what somebody can see
	// even when no step followed it, so the walk's settle counts it.
	opened int

	// dropped is true when a reaction put the mover down mid-walk. The
	// mover stands in the cell they were LEAVING (ruling R6).
	dropped bool

	// paused carries the reactors being asked, when a [Mover] returned
	// [ErrStepPaused]. Nil in the ordinary case.
	paused *StepPausedError

	// from and to are the announced-but-untaken step, and pending is the
	// rest of the walk with that cell FIRST. Meaningful only when paused is
	// non-nil.
	from, to spatial.Position
	pending  []spatial.Position
}

// walkPath announces and takes each cell of a path in turn — THE walk, for a
// turn's own Move intent, for a resumed one, and for a directed move
// ([Encounter.Direct]).
//
// ANNOUNCE, THEN STEP, per cell. That order is [Mover]'s contract and the
// reason a reaction can be checked for reach against a mover who is still
// standing where the reaction fired.
//
// ONE BODY, EVERY KIND OF MOVE, and that is deliberate. A push and a stride meet
// the same walls, the same pillars, the same creatures in the way, and the same
// reactions — because they are the same act, differing only in who decided it.
// A second loop for the directed case would be two answers to "what stops a
// step", which is rpg-toolkit#1652 one layer up. What differs is carried as
// data: `mover` need not hold the active turn, `cause` names the effect that
// moved them on every beat this appends, and `kind` ([MoveKind]) tells the
// [Mover] and every beat whether this creature is walking, walking under an
// order, or being walked. A compelled [Routed] turn uses all three at once —
// it IS the mover's turn, it names the compulsion, and the creature is walking
// rather than being walked, so it provokes.
func (e *Encounter) walkPath(
	ctx context.Context, mover MemberID, m *memberRecord,
	path []spatial.Position, audience []MemberID, at uint64, cause core.Ref, kind MoveKind, imposed bool,
) (walkResult, error) {
	var res walkResult
	kind = kind.named()

	// `imposed` means one thing here: the doors. A creature's own walk opens
	// the doors it reaches; a walk an effect imposes ([Encounter.Direct])
	// meets them as they are. Which way the walker faces is the kind's
	// question, not this flag's.
	//
	// THE WALK ENDS WHERE ITS WALKER CAN STAND ([Encounter.walkableEnd]):
	// the tail a budget cut onto an ally is dropped before the first step,
	// judged over the whole walk with the doors a creature's own walk
	// opens standing open, and an imposed walk's doors as they are.
	opens := !imposed
	path, err := e.walkableEnd(mover, path, opens)
	if err != nil {
		return res, err
	}

	for i, cell := range path {
		// Where this member STILL stands, announced before the step is
		// taken. The order is [Mover]'s contract: a reactor's swing is
		// checked for reach against where the mover is, so announcing
		// after the step would hand the reaction a departed target and
		// the swing would refuse as out of range.
		//
		// A member the canvas cannot place has no cell to step FROM,
		// which is not a step at all. It ends the walk exactly as any
		// other refusal does rather than being announced from a
		// fabricated position — and the walk ending here rather than at
		// stepTo costs nothing, because stepTo refuses an unplaced member
		// too.
		from, placed := e.canvas.GetEntityPosition(string(mover))
		if !placed {
			break
		}

		// THE DOOR IN FRONT OPENS BEFORE THE STEP IS ANNOUNCED
		// ([Encounter.openAhead]): a creature opens the door and then steps
		// through it, so a step paused for a reaction resumes through an
		// open door. A walk nobody chose opens nothing.
		if opens {
			opened, oerr := e.openAhead(mover, cell, cause)
			if oerr != nil {
				return res, oerr
			}
			if opened {
				res.opened++
			}
		}

		// THE KIND IS THE CALLER'S ANSWER, carried and not decided here. A
		// creature's own Move intent passes own; a Routed turn passes its
		// intent's kind; [Encounter.Direct] passes its caller's, because
		// whoever decided the walk is the one who knows how the body moved
		// and this loop does not.
		step := MoveStep{Mover: mover, From: from, To: cell, Cause: cause, Kind: kind}
		merr := e.mover.Move(ctx, e, step)
		// THE MOVER IS A MOMENT STANDING CAN CHANGE with no intent ending: a
		// reaction it fires can drop the walker, and the per-cell ask below
		// must see it, inside a wake pass as anywhere else.
		e.wakeParticipation = nil
		if merr != nil {
			// A PAUSE IS NEWS, NOT A MALFUNCTION. Somebody is being asked
			// about this step; it is announced and not taken, and the rest
			// of the path — this cell first — waits with them. Every other
			// error out of a Mover still aborts the caller's whole verb.
			var paused *StepPausedError
			if errors.As(merr, &paused) {
				res.paused = paused
				res.from, res.to = from, cell
				res.pending = append([]spatial.Position(nil), path[i:]...)
				return res, nil
			}
			if errors.Is(merr, ErrStepPaused) {
				// The sentinel without its detail: a Mover said "paused"
				// and named nobody. Pause anyway — the composition cannot
				// tell whose window it is (C1) and refusing here would
				// take the step the Mover explicitly said not to take.
				res.paused = &StepPausedError{}
				res.from, res.to = from, cell
				res.pending = append([]spatial.Position(nil), path[i:]...)
				return res, nil
			}
			return res, fmt.Errorf("move: %w", merr)
		}

		// A REACTION THAT DROPPED THE MOVER STOPS THE WALK, and the mover
		// falls in the cell they were LEAVING rather than the one they
		// were entering (rpg-project#316, ruling R6).
		//
		// That is the rules picture the announcement above creates. An
		// opportunity attack fires BECAUSE its target is leaving reach, so
		// the strike was checked against the cell the mover still stands
		// on — and stepping them afterwards would be moving a body out of
		// the square it fell in.
		//
		// ASKED PER CELL, because the answer changes mid-walk, which is
		// precisely what a reaction does to it. The batched
		// once-per-walk answer elsewhere in this rulebook rests on a move
		// being unable to down anyone; announcing steps is what made that
		// false.
		//
		// session's runWalk must give the SAME answer on the player's
		// path — resolve the movement fold, then stop before Step if the
		// mover went down. Two paths, one rule: a walk that continued on
		// one of them would be the asymmetry [Mover] exists to prevent.
		down, derr := e.downNow()
		if derr != nil {
			return res, fmt.Errorf("move standing: %w", derr)
		}
		if down[mover] {
			res.dropped = true
			break
		}

		// THE ILLUSION BREAKS BEFORE THE PUSH LANDS (rpg-project#490, E7).
		// A creature shoved at a wall that is not a wall learns it is not a
		// wall — and learns it FIRST, because that is what lets the shove
		// land at all: [Encounter.stepMember] refuses a crossing the mover's
		// own atlas draws as wall, and this is the one walk that is nobody's
		// choice. Ordinary walks never reach it: a creature's own route is
		// gated by the same rule ([cellQuery.floodFrom]), so it plans no
		// path through a secret, and a concealment already known reveals
		// nothing here.
		//
		// BEFORE THE MOVEMENT BEAT rather than after it, which inverts the
		// order [Encounter.Step] keeps — deliberately, and it is the honest
		// order for this cause. On a step the reveal is a CONSEQUENCE of
		// having walked through; on a push it is the PRECONDITION of the
		// push landing, and narrating the shove first would be telling the
		// story backwards.
		if lerr := e.learnCrossedConcealment(mover, e.crossedDoors(from, cell), cell, at); lerr != nil {
			return res, fmt.Errorf("move crossed concealment: %w", lerr)
		}

		action, stepped, stepErr := e.stepTo(m, cell)
		if stepErr != nil {
			return res, stepErr
		}
		action.cause = cause
		action.kind = kind
		// FACING FOLLOWS THE LEGS (rpg-project#829): a step the creature's
		// legs take turns it, its own or compelled; a displaced body keeps
		// the facing it had (facing.go). It is the kind, never `imposed`:
		// a compelled directive is imposed for its doors and walked all
		// the same.
		if stepped && !kind.Displaced() {
			e.turnAlong(action)
		}
		if !stepped {
			// The same silent-refusal contract stepTo already has for
			// the pump: a wall stops the WALK, not the turn — whatever
			// cells succeeded before it are kept (rpg-project#254,
			// "the same refusals a player's walk meets").
			break
		}
		if _, berr := e.appendMovementBeat(action, audience, at); berr != nil {
			return res, fmt.Errorf("move beat: %w", berr)
		}
		res.moved++
	}

	return res, nil
}

// routedAnchor resolves a [Routed] intent's anchor to the cell the policy is
// measured from: a member's current cell, or the authored one.
//
// EXACTLY ONE OF THE TWO, and both-or-neither answers false. A Routed that
// names a member AND a cell does not say which the walk is about, and one
// that names neither does not say anything at all; both are decisions a driver
// could have made differently, which is [ErrBadIntent]'s own line — the turn
// ends, exactly like Pass.
//
// A HEARD ROUTED NAMES A CELL ([Routed.Heard]), and one that names a member
// instead answers false for the same reason: a sound is a place it rang, and
// a member is not one.
func (e *Encounter) routedAnchor(it Routed) (spatial.Position, bool) {
	named := it.Anchor != ""
	authored := it.AnchorAt != nil
	if named == authored || (it.Heard && !authored) {
		return spatial.Position{}, false
	}
	if authored {
		return *it.AnchorAt, true
	}

	anchorRecord, known := e.members[it.Anchor]
	if !known {
		return spatial.Position{}, false
	}
	cell, err := e.cellOf(anchorRecord)
	if err != nil {
		return spatial.Position{}, false
	}

	return cell, true
}

// appendStayedBeat says that a driven creature's word did nothing — a routed
// walk that moved nobody, an attack the encounter refused, a `toward` already
// in reach — and why, as far as the one who judged it could tell.
//
// A FACT ABOUT THE WORLD, NOT A MALFUNCTION, which is why it is a beat rather
// than an error: a creature with a wall at its back has obeyed its orders and
// the turn is over. What was wrong before was that the story could not tell
// that apart from a creature nobody asked.
//
// For a routed walk `why` is [RouteOutput.StoppedBy] — the fold's own refusal
// phrase ("is blocked by dnd5e:props:pillar") — and empty when the route
// simply had nowhere strictly nearer to offer, which is its own answer. For a
// refused attack it is [attackRefusal]'s reason, and for a [Pass] that names
// its cause it is the Pass's own Why.
func (e *Encounter) appendStayedBeat(member MemberID, cause core.Ref, why string, at uint64) error {
	return e.appendStayed(member, cause, why, false, at)
}

// appendStayed is [Encounter.appendStayedBeat] for a walker that may have
// dodged where it stood ([Encounter.answerCornered]): `"dodged": true` is
// written only when it did, so every other stayed beat is the bytes it was.
func (e *Encounter) appendStayed(member MemberID, cause core.Ref, why string, dodged bool, at uint64) error {
	beat := map[string]interface{}{
		"beat":   BeatStayed,
		"member": string(member),
		"cause":  cause.String(),
		"why":    why,
	}
	if dodged {
		beat["dodged"] = true
	}
	payload, err := json.Marshal(beat)
	if err != nil {
		return fmt.Errorf("stayed beat: %w", err)
	}
	if _, err := e.appendBeat(&record.AppendInput{
		At:       at,
		Audience: e.audienceFor(subjectBeat, member),
		Tags:     map[string]string{"tag": BeatStayed},
		Payload:  payload,
	}); err != nil {
		return fmt.Errorf("stayed beat: %w", err)
	}

	return nil
}

// routedRoute is the cells a [Routed] intent walks: the exact-cell route to an
// AUTHORED cell, or the policy's own answer for a member anchor.
//
// See the Routed case for why the two differ. Both are truncated to the turn's
// own budget, and both read the same walls, doors and floor every other route
// in this module reads.
func (e *Encounter) routedRoute(
	mover MemberID, it Routed, anchor spatial.Position, budget int,
) (RouteOutput, error) {
	// AWAY FROM A CELL IS THE POLICY'S OWN ANSWER, exactly as away from a
	// member is: a creature fleeing a sound (`away: sound`) runs from where
	// it rang, and an exact-cell search would walk it ONTO the place it is
	// fleeing. Every other authored cell takes the exact-cell route, as it
	// always has.
	if it.AnchorAt == nil || it.Policy == MoveAway {
		return e.route(RouteInput{Mover: mover, Policy: it.Policy, Anchor: anchor, Budget: budget}, true)
	}
	if budget <= 0 {
		return RouteOutput{}, nil
	}

	from, placed := e.canvas.GetEntityPosition(string(mover))
	if !placed {
		return RouteOutput{}, nil
	}

	// ONTO THE CELL IF IT CAN BE, TOWARD IT IF IT CANNOT — and the fallback is
	// the whole of Kirk's walk (rpg-project#465).
	//
	// The exact-cell search is what makes `toward: { at: [3, 4] }` mean "go
	// THERE" rather than "get near there", which is what an author writing a
	// cell means. But its goal must be STANDABLE, and a cell with a creature
	// on it is not: on the walk the bandits were sent at the front room's
	// (3,3) with a goblin already standing on it, found no route at all, and
	// took not one step of the twelve they could have walked. An order that
	// cannot be completed is not an order to stand still.
	//
	// So a cell nobody can stop on falls through to [MoveToward], whose own
	// answer is "the reached cell nearest the anchor, strictly nearer than
	// where I stand" — which is what "walk to the front room" meant all
	// along.
	path, _, err := e.routeWithin(mover, from, anchor, 0)
	if err != nil {
		return RouteOutput{}, err
	}
	if len(path) == 0 {
		out, err := e.route(RouteInput{Mover: mover, Policy: MoveToward, Anchor: anchor, Budget: budget}, true)
		if err != nil || from == anchor || len(out.Path) > 0 {
			return out, err
		}
		// A LOCKED DOOR IS A REASON, AND THE RECORD SAYS IT (lane
		// rpg-project#722, D5): a march whose only way is through a lock
		// does not merely find "nowhere nearer" — it is stopped by that
		// door, and the stayed beat names it in the lock refusal's own
		// words ([Encounter.lockedDoorInTheWay]).
		//
		// ASKED ONLY WHEN THE CREATURE STAYS. StoppedBy is read only off an
		// empty route (the stayed beat); a fallback that still walks it
		// nearer says nothing, so the second flood is paid only by the round
		// that writes the sentence.
		door, locked, lerr := e.lockedDoorInTheWay(mover, from, anchor)
		if lerr != nil {
			return RouteOutput{}, lerr
		}
		if locked {
			out.StoppedBy = lockedDoorPhrase(door)
		}

		return out, nil
	}
	if len(path) > budget {
		path = path[:budget]
	}

	return RouteOutput{Path: path}, nil
}

// walkFor is THE walk, chosen by the clock the walker is on.
//
// A TURN'S WALK IS ANNOUNCED, A WORLD'S WALK IS NOT, and the asymmetry is the
// one the retired Pump already stated: "This is the world clock: nobody is in
// a fight, so there is no threatened square to leave and no reaction to
// spend." The day a hazard wants to notice a wanderer — a trap in a corridor
// nobody is fighting in — this is the line that changes, and it changes to the
// same call the turn clock already makes.
func (e *Encounter) walkFor(
	kind ClockKind, ctx context.Context, mover MemberID, m *memberRecord,
	path []spatial.Position, audience []MemberID, at uint64, cause core.Ref, moveKind MoveKind,
) (walkResult, error) {
	if kind == ClockWorld {
		return e.walkWorld(mover, m, path, audience, at, cause, moveKind)
	}

	return e.walkPath(ctx, mover, m, path, audience, at, cause, moveKind, false)
}

// walkWorld takes each cell of a path on the world clock: no announcement, no
// reaction, no pause — the step and its beat, and a wall stops the walk
// exactly as it stops a turn's.
//
// NO down CONSULT PER CELL either, unlike [Encounter.walkPath]'s. That consult
// exists because an announced step can be answered with a swing that drops the
// mover mid-walk; nothing here can swing, so asking would be asking a question
// whose answer cannot change inside the loop. [Encounter.wake] asks it
// once, before it steps anybody.
func (e *Encounter) walkWorld(
	mover MemberID, m *memberRecord,
	path []spatial.Position, audience []MemberID, at uint64, cause core.Ref, kind MoveKind,
) (walkResult, error) {
	var res walkResult

	// THE WALK ENDS WHERE ITS WALKER CAN STAND ([Encounter.walkableEnd]),
	// with the doors it opens standing open: a world round's walk is the
	// creature's own.
	path, err := e.walkableEnd(mover, path, true)
	if err != nil {
		return res, err
	}

	for _, cell := range path {
		if _, placed := e.canvas.GetEntityPosition(string(mover)); !placed {
			break
		}
		// The door in front opens before the step ([Encounter.openAhead]).
		opened, oerr := e.openAhead(mover, cell, cause)
		if oerr != nil {
			return res, oerr
		}
		if opened {
			res.opened++
		}
		action, stepped, stepErr := e.stepTo(m, cell)
		if stepErr != nil {
			return res, stepErr
		}
		action.cause = cause
		action.kind = kind
		if !stepped {
			break
		}
		e.turnAlong(action) // a world round's walk is the creature's own
		if _, berr := e.appendMovementBeat(action, audience, at); berr != nil {
			return res, fmt.Errorf("world move beat: %w", berr)
		}
		res.moved++

		// A DECLARED ENDING STILL FIRES UNDER A CREATURE'S OWN FEET, which
		// the retired Pump evaluated per executed step and this walk has to
		// as well: a monster walking onto the tile closes the run exactly as
		// a player does, subject to the ending's own filter (a monster never
		// fires an UNFILTERED one — "any player member" is what an empty
		// filter means). The walk stops there: a closed run records nothing
		// more.
		fired, ferr := e.firedReachedPosition(m, cell, at)
		if ferr != nil && !errors.Is(ferr, errNoEnding) {
			return res, fmt.Errorf("world move ending: %w", ferr)
		}
		if fired != nil {
			break
		}
	}

	return res, nil
}

// settleWalkOn refreshes sight after a walk on the TURN clock, and deliberately
// not after one on the world clock.
//
// THE WORLD'S VERB OWNS THE REFRESH. A round of the world happens inside the
// verb that raised the clock, and that verb runs exactly one sight refresh of
// its own afterwards — which is where a creature that walked into an opposed
// member's sight forms or joins a fight. Refreshing per walked member instead
// would run the whole sweep once per creature the world thought for, and would
// form a fight in the middle of the world's own pass, before the rest of the
// creatures had moved.
// errNoSettle is the settle seams' news that nothing was settled: settleWalkOn
// for a world round — its verb owns the refresh — and settleWalk for a walk
// that moved nobody. Either way the caller keeps its verb and its deltas,
// which stay nil (#2220: an error may carry the news, not the blame).
var errNoSettle = errors.New("nothing was settled here")

func (e *Encounter) settleWalkOn(kind ClockKind, audience []MemberID, moved int) (map[MemberID]*IntelDelta, error) {
	if kind == ClockWorld {
		return nil, errNoSettle
	}

	return e.settleWalk(audience, moved)
}

// settleWalk refreshes what a completed walk changed about who can see whom.
//
// ONCE FOR THE WHOLE INTENT, not per cell — the same batching Pump uses for
// its own multi-member tick, and what makes the NEXT buildMonsterView call in
// this same turn see where this member actually ended up. A straggler this
// move brings into contact JOINS the running bubble rather than starting a
// second one (trigger.go's classify: "a fight already running is joined, not
// started again") — the one-bubble policy is not at risk here.
//
// RUN AT A PAUSE TOO, for the cells walked before it. The cells happened;
// what they revealed is true whether or not the rest of the walk ever
// happens, and holding the refresh back until the resume would mean a fight
// frozen on a window shows the party a map from before the monster moved.
// The resume runs it again for its own cells, which is the ordinary
// incremental answer rather than a second copy of the first one.
//
// A GHOST ON A CELL A PLAYER SEES IS CORRECTED IN THE PASS ITSELF
// (rpg-project#961, [Encounter.correctEmptyMember]): the refresh's look, not
// this function, holds a player's sighting of a member as unknown once that
// player sees the remembered cell with nobody on it — the mover arriving on
// it included. A creature's ghost keeps the position it last saw: its search
// reads it, and a search that finds nothing ends in unknown on its own
// ([Encounter.giveUpSearch]).
func (e *Encounter) settleWalk(audience []MemberID, moved int) (map[MemberID]*IntelDelta, error) {
	if moved == 0 {
		return nil, errNoSettle
	}
	intelDeltas, _, serr := e.refreshSight(audience)
	if serr != nil {
		return nil, fmt.Errorf("refresh sight: %w", serr)
	}
	return intelDeltas, nil
}

// intentCauseAttack is the cause a refused [Attack]'s [BeatStayed] carries:
// the attack word itself, whoever's driver said it. It names the INTENT
// rather than the table because this is told where every driver's attack is
// judged, and a hand-written driver's swing is not the table's.
var intentCauseAttack = core.Ref{Module: "encounter", Type: "intent", ID: "attack"}

// intentCauseActivate is the cause a refused [Activate]'s [BeatStayed]
// carries, for intentCauseAttack's reason: it names the intent, not the table,
// because a hand-written driver's activation is not the table's.
var intentCauseActivate = core.Ref{Module: "encounter", Type: "intent", ID: "activate"}

// activateRefusal is why member's [Activate] cannot be carried out, or "" when
// it can. IT IS THE BACKSTOP FOR ANY DRIVER BUT THE TABLE'S, as
// [Encounter.refuseUnpaidDash] is for a run: the table driver never reaches a
// refusal, because a row it cannot pay for is not on its table
// ([behavior.Facts.CanActivate]). The sheet is read now, not taken from the
// view, so the judge is the sheet's word at the moment of the ask. The first
// reason that holds is the one told.
func (e *Encounter) activateRefusal(member MemberID, word string, kind ClockKind) (string, error) {
	if kind == ClockWorld {
		return "an ability is used on a turn, and this is a round of the world", nil
	}
	if e.activator == nil {
		return "nobody can run an ability for it", nil
	}
	sheet, err := e.sheetOf(member)
	if err != nil {
		return "", fmt.Errorf("activate %q: %w", member, err)
	}
	for _, a := range sheet.Abilities {
		if a.Word != word {
			continue
		}
		if !a.Payable {
			return fmt.Sprintf("it cannot pay for %s now", a.Name), nil
		}

		return "", nil
	}

	return fmt.Sprintf("it has no ability %q", word), nil
}

// The sentences a refused attack's stayed beat carries, one per reason the
// attack is refused, in the order they are asked.
const (
	attackRefusedNobody   = "names nobody"
	attackRefusedSpent    = "no attack left"
	attackRefusedUnseen   = "target not in sight"
	attackRefusedDown     = "target is down"
	attackRefusedOutReach = "target out of reach"
)

// attackRefusal is why intent cannot be carried out against this view, or ""
// when it can: Target is a currently Seen, Standing member within intent's own
// Action's reach, and the view says the creature has an attack left — which is
// its sheet's word as the view was built ([MonsterView.Budget],
// rpg-project#1131), not a count kept here.
//
// THE FIRST REASON THAT HOLDS IS THE ONE TOLD. Nobody named comes before an
// empty budget because a selector that named nobody is the author's news
// whatever the budget says; sight before standing before reach because each
// is the question the next one presumes.
//
// ONE MAP LOOKUP ANSWERS BOTH REACH AND OWNERSHIP, deliberately: SeenMember's
// InReach is only ever populated for THIS member's own [MonsterView.Actions]
// (see [Encounter.buildMonsterView]), so a Ref that does not name one of
// this member's own actions is simply absent from the map — Go's zero value
// for a missing key is false, which is exactly "not in reach" for an action
// this member does not have.
func attackRefusal(view MonsterView, intent Attack) string {
	if intent.Target == "" {
		return attackRefusedNobody
	}
	if view.Budget.AttacksLeft <= 0 {
		return attackRefusedSpent
	}
	for _, sm := range view.Seen {
		if sm.ID != intent.Target {
			continue
		}
		if !sm.Standing {
			return attackRefusedDown
		}
		if !sm.InReach[intent.Action] {
			return attackRefusedOutReach
		}
		return ""
	}
	return attackRefusedUnseen
}

// buildMonsterView projects member's own static facts, its currently active
// sight intel, and the turn's remaining budget — the movement this turn counts
// and the actions its sheet says are left ([turnNumbers]) — into the shape a [Driver]
// is allowed to see — the same anti-wall-hack contract [Decider]'s Snapshot
// keeps (C2), extended to a turn's own questions.
func (e *Encounter) buildMonsterView(
	m *memberRecord, budget TurnBudget, round int, kind ClockKind,
) (MonsterView, error) {
	ownCell, err := e.cellOf(m)
	if err != nil {
		return MonsterView{}, fmt.Errorf("position: %w", err)
	}

	// The member's own holdings and nothing else (C2) — the same call
	// Pump's own Decider consult makes for a Snapshot, one seam over, and
	// the view hands the result straight to the driver. Held's copy-out is
	// intel's documented contract (HeldBy returns payloads deep-copied and
	// CurrentVia rebuilt per call), carried through mind/perception — no
	// redundant defensive copy here; TestPumpMutatingDeciderCannotCorrupt
	// pins the composed guarantee.
	holdings, err := e.memberIntel(m.ID)
	if err != nil {
		return MonsterView{}, fmt.Errorf("held by: %w", err)
	}
	sounds, err := sound.Held(holdings)
	if err != nil {
		return MonsterView{}, fmt.Errorf("heard by: %w", err)
	}

	// The member's actions and targeting are its sheet's, asked as this view
	// is built (rpg-project#538): a view built after a weapon swap reaches
	// with the new weapon.
	sheet, err := e.sheetOf(m.ID)
	if err != nil {
		return MonsterView{}, fmt.Errorf("view: %w", err)
	}

	// WHAT IT CAN STILL AFFORD IS THE SHEET'S, asked here and nowhere else
	// (rpg-project#1131): the view's two counts are the one function's answer,
	// and nothing in this module assigns, zeroes or decrements either.
	actions, bonus := turnNumbers(sheet, kind)

	// bestRangeCells is the farthest this member's own actions can reach,
	// in cells — the arithmetic max of authored RangeFeet values, not a
	// rules opinion about which action is "best" in play (this module
	// still cannot import the rulebook, C1: it takes the number, not the
	// meaning). Floored at 1 (5 feet, a bare cell) even for a member with
	// no actions at all: the floor is a SPATIAL fact independent of combat
	// capability — nobody's own Path should ever walk onto another
	// member's occupied cell, whether or not this member has anything to
	// do once it arrives.
	bestRangeCells := 1
	for _, a := range sheet.Actions {
		if c := CellsFromFeet(a.RangeFeet); c > bestRangeCells {
			bestRangeCells = c
		}
	}

	var seen []SeenMember
	var remembered []RememberedMember
	var lost []LostMember
	var query *cellQuery
	// ROUTES ARE SEARCHED WHEN A ROW CAN READ THEM (rpg-project#879 S3, R4):
	// a view used to search a route toward and a route away from every
	// member it saw, on every opportunity, and in a keep of posts and patrols
	// not one of those searches was read (F13: 930 per op). Canonical
	// attachments supply a conservative union of their row requirements;
	// selection has not happened yet. Only canonical drivers or wrappers
	// promising the same route use can narrow paths within that projection.
	routes := m.behaviorRoutes(e.driver)
	for _, h := range holdings {
		// Only location testimony from the sight channel is meaningful here.
		// Unknown testimony deliberately populates neither collection.
		if h.Channel != perception.Sight {
			continue
		}
		subjectID := MemberID(h.Subject)
		other, ok := e.members[subjectID]
		if !ok {
			continue
		}
		location, ok := DecodeSightTestimony(h.Payload)
		if !ok || location.State == LocationUnknown {
			continue
		}
		pos := location.Position
		// One participation assessment serves all route searches in this
		// immutable view. A later view after a strike acquires a fresh one.
		if query == nil {
			query, err = e.cellQuery()
			if err != nil {
				return MonsterView{}, fmt.Errorf("view passage: %w", err)
			}
		}

		// A LOST GHOST IS NOT A PLACE TO GO (rpg-project#668 R3): the member
		// went there and they were gone. What it keeps is where to search
		// from, and which way.
		if location.State == LocationLost {
			trails, terr := query.searchTrails(m.ID, pos, searchHeadings(location, m.Facing))
			if terr != nil {
				return MonsterView{}, terr
			}
			lost = append(lost, LostMember{
				ID:            subjectID,
				Opposed:       e.opposed(m.ID, subjectID),
				Position:      pos,
				DistanceCells: e.Distance(ownCell, pos),
				Trails:        trails,
			})
			continue
		}

		// A holding not current ON SIGHT is a GHOST — a subject remembered
		// from before rather than one being watched now. The channel is
		// named because currency is now per-channel: the filter above asks
		// what last LANDED (provenance), and this asks what is delivering
		// it right now, which are different questions the moment a second
		// channel or a Report exists.
		if !h.CurrentOn(perception.Sight) {
			opposed, allied := e.opposed(m.ID, subjectID), e.alliedAcross(m.ID, subjectID)
			var path []spatial.Position
			if routes.remembered(opposed, allied) {
				var reachable bool
				var routeErr error
				path, reachable, routeErr = query.routeToRemembered(m.ID, ownCell, pos)
				if routeErr != nil {
					return MonsterView{}, routeErr
				}
				if !reachable {
					path = nil
				}
			}
			remembered = append(remembered, RememberedMember{
				ID:            subjectID,
				Kind:          other.Kind,
				Opposed:       opposed,
				Allied:        allied,
				Position:      pos,
				DistanceCells: e.Distance(ownCell, pos),
				Path:          path,
				ReachTail:     e.reachTail(ownCell, pos, path, bestRangeCells),
			})
			continue
		}

		dist := e.Distance(ownCell, pos)
		// AN ALLY IS SOMEBODY TO WALK UP TO, NEVER INTO RANGE OF
		// (rpg-project#717): nothing about it is in reach, and its route
		// ends beside it ([SeenMember.Allied]).
		allied := e.alliedAcross(m.ID, subjectID)
		closeTo := bestRangeCells
		inReach := make(map[core.Ref]bool, len(sheet.Actions))
		if allied {
			closeTo = 1
		} else {
			for _, a := range sheet.Actions {
				inReach[a.Ref] = dist <= float64(CellsFromFeet(a.RangeFeet))
			}
		}

		// Path ends on the NEAREST WALKABLE cell (to this member's own
		// position — the shortest route BY STEPS, not "however far along
		// the route to pos happens to land") from which the sighting is
		// within bestRangeCells (Kirk, rpg-project#254 review — this also
		// removes the "already in reach, don't bother moving" workaround
		// behavior.Basic carried before this truncation existed).
		//
		// SEARCHED AS ITS OWN GOAL, NOT TRUNCATED FROM A ROUTE TO pos
		// (Copilot, PR #1191 review): a route to pos and a route to "any
		// cell within reach of pos" are different questions the moment a
		// movement-blocking boundary makes them different — a
		// geometrically closer in-range cell can be a walkable dead end
		// relative to the far side of a wall, reachable in fewer steps
		// than continuing on toward pos itself, and InReach never checked
		// walkability to begin with (it is distance-only, matching 5e's
		// own reach rule). The route's goal is ANY cell — including this
		// member's own starting position, handling "already in reach" for
		// free — within bestRangeCells of pos, which is the actual nearest
		// walkable answer rather than a proxy for it. One search per
		// sighting, every Act call, toward pos and settling the cells near
		// its path rather than the floor (rpg-project#762, R10).
		var path, awayPath []spatial.Position
		if routes != 0 {
			var routeErr error
			path, _, routeErr = query.routeWithin(m.ID, ownCell, pos, float64(closeTo))
			if routeErr != nil {
				return MonsterView{}, routeErr
			}
			away, routeErr := query.routeAway(m.ID, ownCell, pos, 1, true)
			if routeErr != nil {
				return MonsterView{}, routeErr
			}
			awayPath = away.Path
		}

		seen = append(seen, SeenMember{
			ID:            subjectID,
			Kind:          other.Kind,
			Opposed:       e.opposed(m.ID, subjectID),
			Allied:        allied,
			Standing:      !query.down[subjectID],
			Position:      pos,
			DistanceCells: dist,
			InReach:       inReach,
			Path:          path,
			AwayPath:      awayPath,
		})
	}
	// C8: a driver asked twice against unchanged data must see the same
	// order, not whatever order the intel map happened to range in.
	sort.Slice(seen, func(i, j int) bool { return seen[i].ID < seen[j].ID })
	sort.Slice(remembered, func(i, j int) bool { return remembered[i].ID < remembered[j].ID })
	sort.Slice(lost, func(i, j int) bool { return lost[i].ID < lost[j].ID })

	// WHERE EACH FOE COULD STRIKE FROM NEXT TURN (rpg-project#671, R18), only
	// for a table that asks `threat`: in sight and standing, or remembered,
	// from where this monster believes it stands.
	var threats []ThreatZone
	if m.behaviorNamesThreat() {
		if query == nil {
			if query, err = e.cellQuery(); err != nil {
				return MonsterView{}, fmt.Errorf("view threats: %w", err)
			}
		}
		placed := make([]struct {
			id  MemberID
			pos spatial.Position
		}, 0, len(seen)+len(remembered))
		for _, s := range seen {
			if s.Opposed && s.Standing {
				placed = append(placed, struct {
					id  MemberID
					pos spatial.Position
				}{s.ID, s.Position})
			}
		}
		for _, r := range remembered {
			if r.Opposed {
				placed = append(placed, struct {
					id  MemberID
					pos spatial.Position
				}{r.ID, r.Position})
			}
		}
		for _, foe := range placed {
			zone, zerr := query.threatZone(m.ID, foe.id, foe.pos)
			if zerr != nil {
				return MonsterView{}, fmt.Errorf("view threats: %q: %w", foe.id, zerr)
			}
			threats = append(threats, zone)
		}
	}

	return MonsterView{
		Self:       m.ID,
		Key:        e.pickKey,
		Position:   ownCell,
		Actions:    sheet.Actions,
		Targeting:  sheet.Targeting,
		Temper:     m.Temper,
		Deeds:      heldDeedsAgainst(holdings, m.ID),
		AllyDeeds:  heldDeedsAgainstSide(e, holdings, m.ID),
		OwnDeeds:   heldDeedsBy(holdings, m.ID),
		Sounds:     sounds,
		Known:      e.world.knownFacts(m.ID),
		Holdings:   holdings,
		At:         uint64(e.clock.ToData().HighWater),
		Seen:       seen,
		Remembered: remembered,
		Lost:       lost,
		Budget:     TurnBudget{AttacksLeft: actions, MovementFeet: budget.MovementFeet, BonusActions: bonus},
		Abilities:  e.abilitiesOf(sheet, kind),
		HitPoints:  sheet.HitPoints, MaxHitPoints: sheet.MaxHitPoints,
		Clock:      kind,
		SpeedFeet:  sheet.SpeedFeet,
		CannotMove: sheet.CannotMove,
		Statuses:   sheet.readStatuses(),
		Round:      round,
		Dwelling:   e.dwelling(m),
		Threats:    threats,
	}, nil
}

// abilitiesOf is the sheet's abilities as a driver's view shows them, nil for a
// sheet with none. A view's Payable is the sheet's AND a turn AND a wired
// [Activator]: a round of the world "carries no action economy at all"
// ([turnNumbers]), so nothing is payable there, and with nobody to run it
// nothing is payable anywhere.
func (e *Encounter) abilitiesOf(sheet SheetFacts, kind ClockKind) []AbilityView {
	if len(sheet.Abilities) == 0 {
		return nil
	}
	out := make([]AbilityView, 0, len(sheet.Abilities))
	for _, a := range sheet.Abilities {
		out = append(out, AbilityView{
			Word: a.Word, Name: a.Name,
			Payable: a.Payable && kind != ClockWorld && e.activator != nil,
		})
	}

	return out
}

// routeTo is the search [Encounter.buildMonsterView]'s reach-aware Path runs
// on: the shortest route for `mover` from `from` to the nearest cell it may
// STOP on that satisfies `goal`.
//
// IT READS [Encounter.CellAt] FOR EVERY CELL, which is the whole of
// rpg-toolkit#1652. The breadth-first search this replaced filtered on three
// things — visited, region ownership, and wall edges — so it knew about
// boundaries BETWEEN cells and nothing at all about what stands ON one. A
// pillar was invisible to it. It handed a monster a route through the pillar,
// [Encounter.Step] refused the step, the walk broke, and the monster stood
// still. A route and a step that read the same fold cannot disagree.
//
// CROSSING AND CONTENTS ARE BOTH ASKED, and of their own owners: the canvas
// answers whether the edge between two cells may be crossed, exactly as the
// old search asked it, and the fold answers whether the cell may be entered.
//
// MAY CROSS IS NOT MAY STOP (2014's rule for moving around other creatures).
// The flood passes through anything not Blocked — an ally's cell included —
// while the goal cell must be Standable, so a route ends beside a friend
// rather than inside one.
//
// goal(from) is checked FIRST: a caller whose own starting cell already
// satisfies the goal gets an EMPTY path with ok=true, not a one-element path
// naming its own position, and not a pointless step to some other in-range
// cell. That is what makes "already in reach, do not bother moving" free
// (rpg-project#254).
//
// Returns the path EXCLUDING `from` and INCLUDING the chosen cell, or
// ok=false when no reachable cell satisfies the goal.
//
// DETERMINISTIC (C8): a driver asked twice against unchanged geometry must
// get the same answer, not merely an equally good one. spatial.Field visits
// neighbours in a fixed order and breaks equal-cost ties the same way every
// time; the goal scan below breaks its own ties by distance, then X, then Y,
// so ranging over the field's map cannot leak iteration order into the answer.
//
// THIS IS THE FLOOD, for a goal with no anchor. A goal that is "within so
// many cells of one cell" — every route a creature's own view or march asks —
// goes through [cellQuery.routeWithin], which searches toward the anchor and
// gives this function's answer cell for cell (rpg-project#762, R10).
func (e *cellQuery) routeTo(
	mover MemberID, from spatial.Position, goal func(spatial.Position) bool,
) ([]spatial.Position, bool, error) {
	if goal(from) {
		return nil, true, nil
	}

	field, err := e.floodFrom(mover, mover, from, nil, 0, true)
	if err != nil {
		return nil, false, err
	}

	best, found, err := e.nearestStop(field, mover, from, goal)
	if err != nil {
		return nil, false, err
	}
	if !found {
		return nil, false, nil
	}

	path, found := field.PathTo(best)
	return path, found, nil
}

// routeToRemembered is the route to ONE remembered cell, and it is a different
// question from [Encounter.routeTo] in exactly one way: the mover may finish on
// the remembered cell even when a creature is standing there.
//
// A MEMORY IS TESTIMONY, NOT A LIVE READ. `Remembered` holds what this member
// was told and has not re-checked; that somebody is standing on that cell right
// now is a fact the mover does not have, so letting it cut the route would be
// the composition answering a memory out of live state — the one thing
// per-observer intel exists to prevent. Its contract says so already
// ([RememberedMember.Path]: an exact-cell route, empty only when the cell is
// unreachable), and a nil here would put the monster back where #1652 found it:
// standing still because the route it was handed said there was nowhere to go.
//
// THE MAP STILL RULES. Only a creature is forgiven on the target cell. A wall,
// a sealed cell or a pillar closes it exactly as it closes any other, because
// those are facts about the floor that no memory of it gets to overrule.
func (e *cellQuery) routeToRemembered(
	mover MemberID, from, target spatial.Position,
) ([]spatial.Position, bool, error) {
	if from == target {
		return nil, true, nil
	}

	forgiven := func(cell spatial.Position) (bool, error) {
		if cell != target {
			return false, nil
		}
		return e.blockedOnlyByCreatures(mover, cell)
	}
	// ONE CELL IS ONE GOAL (rpg-project#762, R10): searched toward, not
	// flooded for — the flood's path, by [cellQuery.searchToward]'s promise.
	if e.searchable() {
		return e.searchToward(mover, mover, from, target, 0, forgiven, true, func(cell spatial.Position) (bool, error) {
			return cell == target, nil
		})
	}
	field, err := e.floodFrom(mover, mover, from, forgiven, 0, true)
	if err != nil {
		return nil, false, err
	}
	if _, reached := field.Dist[target]; !reached {
		return nil, false, nil
	}

	path, found := field.PathTo(target)
	return path, found, nil
}

// floodFrom is the one distance field every route here reads: outward from
// `from`, crossing only edges the canvas allows and entering only cells the
// fold does not call Blocked. `forgiven` names cells whose blockage does not
// stop the flood, and may be nil.
//
// `walker` is WHOSE OWN PICTURE gates the masquerade (rpg-project#490, E7):
// a crossing their atlas draws as wall stops this flood exactly as it stops
// their step, so a creature's own route never plans through a secret it has
// not found and then stands still when the step refuses — rpg-toolkit#1652's
// lesson, kept for the one thing a route and a step could newly disagree
// about. EMPTY MEANS UNGATED, which is what a walk nobody chose is: the two
// directive routes pass it, because being pushed at a wall that is not a wall
// is the illusion breaking rather than a path anybody planned.
//
// `opens` is whether the walk this flood plans OPENS DOORS (rpg-project#715):
// a creature's own walk does, so a closed, unlocked door the walker can see
// is passable to it at the price of the step onto it — the door
// [cellQuery.doorToOpen] says the step would open. Every walk nobody chose
// (a directive, the public [Encounter.Route]) and every estimate of somebody
// else's reach (a threat zone) passes false and is closed by a shut door
// exactly as before.
//
// `limit` bounds the flood to cells within that many steps, and ZERO MEANS
// UNBOUNDED — [spatial.FieldInput.Limit]'s own contract, carried through
// rather than reinterpreted here. A caller with a real budget of zero has
// nowhere to go and must say so before it asks, because asking with zero is
// asking for the whole floor.
//
// A flood with no `forgiven` is memoized for the query's read (see
// [cellQuery]): the same origin, mover, walker and limit are flooded once and
// the field is shared, read-only, by every caller in the read. A flood with a
// `forgiven` predicate is computed every time, because a predicate cannot be
// a key.
func (e *cellQuery) floodFrom(
	mover, walker MemberID, from spatial.Position, forgiven func(spatial.Position) (bool, error), limit int, opens bool,
) (spatial.FieldOutput, error) {
	if forgiven != nil {
		return e.computeFlood(mover, walker, from, forgiven, limit, opens)
	}
	key := floodKey{mover: mover, walker: walker, from: from, limit: limit, opens: opens}
	if field, ok := e.floods[key]; ok {
		return field, nil
	}
	field, err := e.computeFlood(mover, walker, from, nil, limit, opens)
	if err != nil {
		return spatial.FieldOutput{}, err
	}
	if e.floods == nil {
		e.floods = map[floodKey]spatial.FieldOutput{}
	}
	e.floods[key] = field

	return field, nil
}

// computeFlood is [cellQuery.floodFrom] without the memo: one flood, counted
// on the run's floodsComputed.
func (e *cellQuery) computeFlood(
	mover, walker MemberID, from spatial.Position, forgiven func(spatial.Position) (bool, error), limit int, opens bool,
) (spatial.FieldOutput, error) {
	e.floodsComputed++
	passable, crossingErr := e.walkerEdge(mover, walker, forgiven, opens)
	field, err := spatial.Field(e.canvas.GetGrid(), spatial.FieldInput{
		Sources:  []spatial.Position{from},
		Limit:    limit,
		Passable: passable,
	})
	if err != nil {
		return spatial.FieldOutput{}, err
	}

	if *crossingErr != nil {
		return spatial.FieldOutput{}, *crossingErr
	}
	return field, nil
}

// walkerEdge is the one edge rule every route here walks by — the flood's
// ([cellQuery.computeFlood]) and the goal-directed search's
// ([cellQuery.searchToward]) — so the two cannot disagree about a step:
// crossing only edges the canvas allows, entering only cells the fold does
// not call Blocked, a door the walk would open passable at the price of the
// step onto it, and `forgiven` (may be nil) naming cells whose blockage does
// not stop the walk.
//
// The first error any edge meets is held in the returned pointer and closes
// every edge after it: a search that cannot judge a crossing does not walk
// through it, and its caller reads the error once the search is done.
func (e *cellQuery) walkerEdge(
	mover, walker MemberID, forgiven func(spatial.Position) (bool, error), opens bool,
) (func(a, b spatial.Position) bool, *error) {
	var crossingErr error
	return func(a, b spatial.Position) bool {
		// THE CROSSING FOLD (issue #1753): boundaries AND placed footprint
		// interiors, the same read [Encounter.stepMember] makes, so a
		// route and a step cannot disagree about a thin blocker. A trace
		// error fails the edge closed — a flood that cannot judge a
		// crossing does not walk through it.
		if crossingErr != nil {
			return false
		}
		// A HELD CROSSING IS CLOSED TO THIS MOVER (rpg-project#852, H2),
		// open door or shut, before the door pass is asked: a route never
		// plans through a post it would be refused at, and a walk never
		// opens a held door. Per mover, so out of the shared crossing memo.
		if e.heldEdge(mover, a, b) {
			return false
		}
		// A DOOR THIS WALK WOULD OPEN is not in its way: the step onto
		// it is the step through it, and costs what any step costs. Asked
		// only of a step something closes, so an open floor pays nothing
		// for the question.
		var door *doorRecord
		prop, blocked, err := e.crossingBlocked(a, b)
		if err != nil {
			crossingErr = err
			return false
		}
		if blocked {
			if !opens {
				return false
			}
			d, ok, err := e.doorPast(mover, a, b, prop, true)
			if err != nil {
				crossingErr = err
				return false
			}
			if !ok {
				return false
			}
			door = d
		}
		if e.masqueradeBlocks(walker, a, b) {
			return false
		}
		fact, err := e.cellAt(CellAtInput{Cell: b, Mover: mover})
		if err != nil {
			crossingErr = err
			return false
		}
		if fact.Passage != PassageBlocked {
			return true
		}
		if opens && door == nil && standsADoor(fact) {
			d, ok, err := e.doorPast(mover, a, b, "", false)
			if err != nil {
				crossingErr = err
				return false
			}
			if ok {
				door = d
			}
		}
		if door != nil && blockedOnlyBy(fact, door) {
			return true
		}
		if forgiven == nil {
			return false
		}
		allowed, err := forgiven(b)
		if err != nil {
			crossingErr = err
			return false
		}
		return allowed
	}, &crossingErr
}

// blockedOnlyByCreatures reports whether the single reason a cell is closed to
// `mover` is somebody standing on it — no wall, no seal, no prop.
func (e *cellQuery) blockedOnlyByCreatures(mover MemberID, cell spatial.Position) (bool, error) {
	fact, err := e.cellAt(CellAtInput{Cell: cell, Mover: mover})
	if err != nil {
		return false, err
	}
	if fact.Passage != PassageBlocked {
		return false, nil
	}
	for _, contrib := range fact.Contribs {
		if contrib.Blocks && contrib.Kind != ContribMember {
			return false, nil
		}
	}

	return true, nil
}

// nearestStop is the cell satisfying goal that `mover` may stop on and reach
// in the fewest steps — ties broken by X then Y, so the answer does not depend
// on map iteration order (C8).
func (e *cellQuery) nearestStop(
	field spatial.FieldOutput, mover MemberID, from spatial.Position, goal func(spatial.Position) bool,
) (spatial.Position, bool, error) {
	var best spatial.Position
	bestDist, found := 0, false

	for cell, dist := range field.Dist {
		if cell == from || !goal(cell) {
			continue
		}
		// May cross an ally, may not stop on one.
		fact, err := e.cellAt(CellAtInput{Cell: cell, Mover: mover})
		if err != nil {
			return spatial.Position{}, false, err
		}
		if fact.Passage != PassageStandable {
			continue
		}
		if !found || dist < bestDist || (dist == bestDist && beforeInScanOrder(cell, best)) {
			best, bestDist, found = cell, dist, true
		}
	}

	return best, found, nil
}

// beforeInScanOrder is the tie-break between two equally near goal cells: X
// then Y, the same order spatial.Field visits neighbours in.
func beforeInScanOrder(a, b spatial.Position) bool {
	if a.X != b.X {
		return a.X < b.X
	}
	return a.Y < b.Y
}

// driveIfStillRunning calls driveMonsterTurns on bubble if it still holds any
// members after whatever removal the caller just made — a no-op if that
// removal emptied it (the fight is over, not stuck) and a no-op if the
// member left active already has a player.
//
// THE SECOND CHOKE POINT, alongside EndTurn and form: a member leaving a
// bubble mid-fight (Transfer to the world clock, or Exit) can hand the active
// slot to whoever was next in the order, exactly as ending a turn does — and
// if that member has no player, the fight would stall on them just as surely
// (rpg-toolkit#1162). Both callers reach this through the SAME
// driveMonsterTurns, so there remains exactly one place that decides what an
// unplayed member does.
// errNoDrive is driveIfStillRunning's news that nothing was driven: the
// fight is paused waiting on an answer, or its order ran out of members to
// act. Either way the caller keeps its deltas and its verb (#2220: an error
// may carry the news, not the blame).
var errNoDrive = errors.New("nothing was driven")

func (e *Encounter) driveIfStillRunning(bubble *clock.Turn) (map[MemberID]*IntelDelta, error) {
	// The pause guard, as above: a fight waiting on an answer advances only
	// through Resume.
	if e.Paused() {
		return nil, errNoDrive
	}
	order, err := bubble.Order()
	if err != nil {
		return nil, fmt.Errorf("drive if still running: %w", err)
	}
	if len(order) == 0 {
		return nil, errNoDrive
	}

	// UNLIKE EndTurn and form, a player-free bubble IS reachable here: Exit
	// (and Transfer to the world clock) can drain a fight's last player one
	// member at a time, leaving a fight of monsters alone as a legitimate,
	// tolerated intermediate state — TestADrainedBubbleIsPruned pins exactly
	// this ("a fight of one is still a fight"). Nobody is left to hand a
	// driven-through turn back to, so this is a no-op rather than the defect
	// ErrNoPlayerInBubble names for EndTurn/form's unreachable case.
	if !e.bubbleHasPlayer(order) {
		return nil, errNoDrive
	}

	_, _, deltas, err := e.driveMonsterTurns(bubble)
	return deltas, err
}

// FormInput carries the rulebook-rolled initiative order a new bubble starts
// with. Built by trigger detection; see form.
type FormInput struct {
	// Order is the complete initiative order for the fight, first-to-act
	// first. It comes from OUTSIDE: play/clock holds no randomness (R7) and
	// this composition holds none either — the rulebook rolls initiative and
	// hands the result in.
	Order []MemberID

	// Surprised names the members entering this fight unaware, and is carried
	// rather than derived because awareness is a fact about the moment the
	// bubble formed: a member surprised at formation stays surprised through
	// their first turn however the fight then develops.
	//
	// A subset of Order. Nobody outside the order can be surprised by a fight
	// they are not in.
	Surprised []MemberID

	// Rolls are the rolls behind Order, optional; only entries with a
	// Calculation are recorded.
	Rolls []InitiativeRoll
}

// FormOutput reports what forming the bubble appended to the story.
type FormOutput struct {
	// IntelDeltas maps member IDs to their updated percepts after any driven
	// monster turns started by formation.
	IntelDeltas map[MemberID]*IntelDelta

	// Seq is the story sequence of the formation beat.
	Seq uint64

	// Paused is true when a driven monster's walk stopped mid-step to ask a
	// player whether they react (rpg-project#316 rung 3). The fight is
	// waiting: Next has NOT advanced past the paused member, no further turn
	// will be driven, and the way forward is [Encounter.Resume] once the
	// answer is in. The story's [BeatWindowOpened] beat says who was asked.
	Paused bool
}

// Form starts a fight: the named members leave the world clock together and
// become a turn bubble in the given order. Everyone NOT named stays on the
// world clock and keeps free-roaming while the fight runs — a fight is
// localized, and the rest of the encounter is not paused by it.
//
// UNEXPORTED as of rpg-toolkit#964, and the doc this replaces predicted it:
// "Form does not decide WHEN a fight starts. Trigger detection is a later step
// and is deliberately absent here... something else decides to call it." That
// something else now exists. The verb was scaffolding until its decider
// arrived, and a caller-driven Form beside an automatic one would be two
// systems deciding the same thing (ADR-0032) — with the caller always losing,
// because trigger detection reaches the contact first.
//
// The public story of "a fight exists" is unchanged and lives elsewhere:
// [Encounter.Transfer] moves members in and out, [Encounter.ClockOf] and
// [Encounter.Status] report who is on which clock, [Encounter.Dissolve] ends
// it, and [FormedBubble] on the move-path outputs announces the start with its
// order and who was surprised. What went away is the ability to start a fight
// that nothing noticed.
//
// Policy today is ONE bubble per encounter — fights stay linear and the
// party stays together. A second Form while a bubble runs is rejected with
// ErrInBubble whether or not the two fights share a member; when that policy
// lifts, the per-member overlap check below becomes the load-bearing one
// (overlapping bubbles merge via a Merge verb then, but they never form).
//
// Errors: ErrNilInput, ErrClosed, ErrNoMember (an empty order names no
// member), ErrInvalidData (a duplicated entry; two rolls for one member; a
// roll whose Calculation disagrees with its Roll or Total), ErrNotMember (the
// order names somebody not in this encounter, or a roll is for somebody not in
// the order), ErrInBubble.
func (e *Encounter) form(in *FormInput) (*FormOutput, error) {
	return e.formWithParticipation(in, nil)
}

// formWithParticipation forms a bubble and schedules its first automatic
// slots. Trigger detection supplies the assessment it already asked for, so
// first light remains one participation pass rather than asking twice.
func (e *Encounter) formWithParticipation(
	in *FormInput, participation *participationState,
) (*FormOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("form: %w", ErrNilInput)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("form: %w", ErrClosed)
	}
	if len(in.Order) == 0 {
		return nil, fmt.Errorf("form: order is empty: %w", ErrNoMember)
	}
	seen := make(map[MemberID]bool, len(in.Order))
	for _, id := range in.Order {
		if seen[id] {
			return nil, fmt.Errorf("form: %q appears twice in the order: %w", id, ErrInvalidData)
		}
		seen[id] = true
		if _, ok := e.members[id]; !ok {
			return nil, fmt.Errorf("form: %q: %w", id, ErrNotMember)
		}
		bubble, err := e.bubbleFor(id)
		if err != nil && !errors.Is(err, errNotInBubble) {
			return nil, fmt.Errorf("form %q: %w", id, err)
		}
		if bubble != nil {
			return nil, fmt.Errorf("form: %q: %w", id, ErrInBubble)
		}
	}
	if len(e.bubbles) > 0 {
		return nil, fmt.Errorf("form: a bubble is already running and policy is one per encounter: %w", ErrInBubble)
	}
	// Surprise is a fact about members of THIS fight. Somebody outside the
	// order cannot be surprised by it, and accepting that quietly would put a
	// name in the story that the order does not explain.
	for _, id := range in.Surprised {
		if !seen[id] {
			return nil, fmt.Errorf("form: %q is surprised but not in the order: %w", id, ErrNotMember)
		}
	}

	rolled := make(map[MemberID]bool, len(in.Rolls))
	for _, roll := range in.Rolls {
		if roll.Calculation == nil {
			continue
		}
		id := roll.Member
		if !seen[id] {
			return nil, fmt.Errorf("form: %q rolled initiative but is not in the order: %w", id, ErrNotMember)
		}
		if rolled[id] {
			return nil, fmt.Errorf("form: %q rolled initiative twice: %w", id, ErrInvalidData)
		}
		rolled[id] = true
		if err := validateRecordedD20(roll.Calculation, roll.Roll, roll.Total); err != nil {
			return nil, fmt.Errorf("form: %q initiative roll: %w", id, err)
		}
	}

	// Mutate. Validation above guarantees every named member is on the world
	// clock (member + not-in-a-bubble + R6), so these cannot fail against a
	// coherent encounter — but a failure here still returns, and the caller's
	// obligation is doc.go's: drop the encounter unsaved.
	for _, id := range in.Order {
		// A FIGHT ENGAGING A SNEAKER ENDS THE MODE (sneaking R7), here and
		// before any turn budget below asks for the member's speed, so a
		// caught sneaker fights at full speed.
		e.endSneaking(id)
		if _, lerr := e.clock.Leave(&clock.LeaveInput{ID: core.EntityID(id)}); lerr != nil {
			return nil, fmt.Errorf("form member %q world clock: %w", id, lerr)
		}
		// The fight prices its time now: off the due heap until the
		// dissolve that returns it (machine.go).
		e.disarm(id)
	}
	bubble := &clock.Turn{}
	formed, serr := bubble.SetOrder(&clock.SetOrderInput{Order: in.Order})
	if serr != nil {
		return nil, fmt.Errorf("form set order: %w", serr)
	}
	e.bubbles = append(e.bubbles, bubble)
	// Each validated roll's total is the fight's to keep: a creature that
	// joins later is placed against these (join.go).
	for _, roll := range in.Rolls {
		if roll.Calculation != nil {
			e.keepInitiativeTotal(bubble, roll.Member, roll.Total)
		}
	}

	beat := map[string]interface{}{
		"beat":  BeatFightStarted,
		"order": in.Order,
	}
	// Recorded rather than merely returned: surprise is consumed a turn later
	// (a surprised creature loses its first turn), so the story has to carry
	// it for a reader reconstructing the fight from beats alone.
	if len(in.Surprised) > 0 {
		beat["surprised"] = in.Surprised
	}
	// Each member's initiative roll, in the order they act. Absent when
	// nobody rolled, so a placing roller's record is what it always was.
	if len(rolled) > 0 {
		byMember := make(map[MemberID]InitiativeRoll, len(rolled))
		for _, roll := range in.Rolls {
			if roll.Calculation != nil {
				byMember[roll.Member] = roll
			}
		}
		recorded := make([]InitiativeRoll, 0, len(byMember))
		for _, id := range in.Order {
			if roll, ok := byMember[id]; ok {
				recorded = append(recorded, roll)
			}
		}
		beat["rolls"] = recorded
	}
	seq, err := e.appendClockBeat(beat, in.Order...)
	if err != nil {
		return nil, fmt.Errorf("form append beat: %w", err)
	}
	// THE FIGHT HAS STARTED FOR EACH OF ITS MEMBERS (rpg-project#990), told
	// before its first turn starts below: what ends when its holder's fight
	// starts is over before anybody in it acts.
	startRound, rerr := bubble.Round()
	if rerr != nil {
		return nil, fmt.Errorf("form round: %w", rerr)
	}
	// Each member's counts now run on this fight's rounds (status_lapse.go).
	world := uint64(e.clock.ToData().HighWater)
	for _, id := range in.Order {
		if cerr := e.carryLapses(id, world, uint64(startRound), true); cerr != nil { //nolint:gosec // a fight's round is never negative
			return nil, fmt.Errorf("form carry counts %q: %w", id, cerr)
		}
	}
	if aerr := e.announceBoundaries(combatStartBoundaries(in.Order, in.Surprised, startRound)); aerr != nil {
		return nil, fmt.Errorf("form announce start: %w", aerr)
	}

	// The first turn of the fight starts here, and until this line nothing
	// ever said so: SetOrder has always returned TurnStarted for whoever won
	// initiative, and this composition has always dropped it. A status
	// carried into the fight — one applied while exploring — would wait for a
	// turn-start that only arrived after somebody else's turn had already
	// ended.
	if aerr := e.announce(bubble, formed.Milestones); aerr != nil {
		return nil, fmt.Errorf("form announce: %w", aerr)
	}

	// If initiative rolled an unplayed member first, nobody has reached this
	// fight's clock yet to end their turn for them — the fight-start half of
	// rpg-toolkit#1162. Driven AFTER the formation beat, deliberately: a
	// reader replaying the story must see the fight announced before anyone's
	// turn inside it can end, and a client reading FIGHT_STARTED sees a
	// PLAYED member active by the time this verb returns either way.
	if participation == nil {
		participation, err = e.participationNow()
		if err != nil {
			return nil, fmt.Errorf("form: %w", err)
		}
	}
	// A train landing a deed forms the fight in place but drives nothing: the
	// first slot is parked and driven by the train's single post-train pass,
	// after the fallen have been removed, so no driven strike runs a nested
	// train between two units.
	if e.holdEndings {
		e.deferredDrives = append(e.deferredDrives, bubble)
		return &FormOutput{Seq: seq, Paused: e.Paused()}, nil
	}
	_, _, intelDeltas, derr := e.driveTurnsWithParticipation(bubble, participation)
	if derr != nil {
		return nil, fmt.Errorf("form: %w", derr)
	}

	return &FormOutput{IntelDeltas: intelDeltas, Seq: seq, Paused: e.Paused()}, nil
}

// TransferInput moves one member between the world clock and the running
// bubble, in either direction.
type TransferInput struct {
	// Member is who is being moved.
	Member MemberID

	// To names the DESTINATION clock kind explicitly. It is not inferred
	// from where the member currently is: that would make the verb a
	// toggle, and under load-act-save a toggle applied to stale state
	// silently moves somebody the WRONG way instead of failing.
	To ClockKind

	// Pos is the slot the member lands at in the bubble's order, 0-based,
	// and is only read when To is ClockTurn — the world clock is unordered,
	// the same convention as the Membership seam's own JoinMember on a Tick.
	Pos int

	// Roll is the roll that placed the member, read only when To is ClockTurn.
	// Its Member must be Member. With a Calculation it is validated, recorded
	// on the transferred entry and its Total kept with the fight's totals.
	Roll *InitiativeRoll

	// NextRound says the member has no turn in the fight's current round. Read
	// only when To is ClockTurn.
	NextRound bool
}

// TransferOutput reports what the transfer appended to the story.
type TransferOutput struct {
	// IntelDeltas maps member IDs to their updated percepts after any driven
	// monster turns started by the transfer.
	IntelDeltas map[MemberID]*IntelDelta

	// Seq is the story sequence of the transfer beat — or, when the member
	// moved to the world clock was the fight's last, of the bubble-dissolved
	// beat that ended it (a fight with no members has ended).
	Seq uint64

	// Paused is true when a driven monster's walk stopped mid-step to ask a
	// player whether they react (rpg-project#316 rung 3). The fight is
	// waiting: Next has NOT advanced past the paused member, no further turn
	// will be driven, and the way forward is [Encounter.Resume] once the
	// answer is in. The story's [BeatWindowOpened] beat says who was asked.
	Paused bool
}

// Transfer moves a member between the world clock and the running bubble at
// a caller-chosen slot, and someone the fight is done with steps back out
// without ending it — unless they are its last member: a fight with no
// members has ended, and it ends as every fight does, cause [ByDecision]. It is the caller-placed verb: a straggler or a walker
// joining a fight comes in through joinFight, which rolls its initiative and
// places it by the rule (join.go).
// R6 holds through the move: the underlying play/clock Transfer joins first
// and compensates on failure, so a rejected transfer leaves both clocks
// exactly as they were.
//
// The destination bubble is unambiguous while policy holds one bubble per
// encounter; addressing a specific fight (through one of its members — a
// bubble is never named) arrives with multiple bubbles.
//
// Errors: ErrNilInput, ErrClosed, ErrNoMember, ErrNotMember, ErrBadClock
// (To names neither kind), ErrInBubble (To is ClockTurn but the member is
// already fighting), ErrNoBubble (To is ClockTurn with no fight running, or
// To is ClockWorld for a member not in one), and play/clock's own rejections
// — an out-of-range Pos propagates clock.ErrBadPosition.
func (e *Encounter) Transfer(in *TransferInput) (*TransferOutput, error) {
	return e.transfer(in, true, ByDecision())
}

// transfer performs Transfer, optionally scheduling the active slot inherited
// after a removal. A participation pass removes every supplied Remove member
// first and then schedules once from its one assessment, so that caller sets
// driveAfterRemove false; the public verb preserves the ordinary immediate
// scheduling behavior.
//
// emptied is why the fight ended when the member moved to the world clock
// is its last ([lastIn]): the host's verb is a decision, a participation
// pass removing a fallen last member is defeat. The fight then ends through
// the dissolve path and the answer's Seq is its bubble-dissolved beat; no
// transferred beat is written, since its member is named on the ending.
func (e *Encounter) transfer(in *TransferInput, driveAfterRemove bool, emptied DissolveCause) (*TransferOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("transfer: %w", ErrNilInput)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("transfer: %w", ErrClosed)
	}
	if in.Member == "" {
		return nil, fmt.Errorf("transfer: %w", ErrNoMember)
	}
	member, ok := e.members[in.Member]
	if !ok {
		return nil, fmt.Errorf("transfer %q: %w", in.Member, ErrNotMember)
	}
	// A world NPC never enters a fight (design.md N4, rpg-toolkit#1404). This
	// path is unreachable today — classify() only ever transfers a member it
	// found on a side, and a KindWorld member is on neither — but Transfer is
	// a public verb with no other kind check, so this guards the law
	// directly rather than leaving it an emergent property of one caller.
	//
	// ErrBadMember is the refusal the construction checks carry for who may
	// hold a seat in a fight, not an unknown id — the member exists and is
	// refused as no fighter.
	if in.To == ClockTurn && member.Kind == KindWorld {
		return nil, fmt.Errorf("transfer %q: world npc cannot enter a fight: %w", in.Member, ErrBadMember)
	}
	bubble, err := e.bubbleFor(in.Member)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return nil, fmt.Errorf("transfer %q: %w", in.Member, err)
	}
	var intelDeltas map[MemberID]*IntelDelta
	var joinRound, firstRound int

	switch in.To {
	case ClockTurn:
		if bubble != nil {
			return nil, fmt.Errorf("transfer %q: %w", in.Member, ErrInBubble)
		}
		if len(e.bubbles) == 0 {
			return nil, fmt.Errorf("transfer %q: no fight is running: %w", in.Member, ErrNoBubble)
		}
		if in.Roll != nil {
			if in.Roll.Member != in.Member {
				return nil, fmt.Errorf("transfer %q: the roll is for %q: %w", in.Member, in.Roll.Member, ErrInvalidData)
			}
			if in.Roll.Calculation != nil {
				if verr := validateRecordedD20(in.Roll.Calculation, in.Roll.Roll, in.Roll.Total); verr != nil {
					return nil, fmt.Errorf("transfer %q initiative roll: %w", in.Member, verr)
				}
			}
		}
		if _, terr := clock.Transfer(&clock.TransferInput{
			From:      e.clock,
			To:        e.bubbles[0],
			ID:        core.EntityID(in.Member),
			Pos:       in.Pos,
			NextRound: in.NextRound,
		}); terr != nil {
			return nil, fmt.Errorf("transfer %q into bubble: %w", in.Member, terr)
		}
		if in.Roll != nil && in.Roll.Calculation != nil {
			e.keepInitiativeTotal(e.bubbles[0], in.Member, in.Roll.Total)
		}
		// Off the due heap: the fight prices its time (machine.go).
		e.disarm(in.Member)
		// A straggler joining a fight is engaged by it too (sneaking R7).
		e.endSneaking(in.Member)
		// The fight has started for the one who joined it (rpg-project#990),
		// and for nobody else: everyone already in it heard theirs at form.
		round, rerr := e.bubbles[0].Round()
		if rerr != nil {
			return nil, fmt.Errorf("transfer %q round: %w", in.Member, rerr)
		}
		// The joiner's counts now run on this fight's rounds (status_lapse.go).
		if cerr := e.carryLapses(in.Member, uint64(e.clock.ToData().HighWater), uint64(round), true); cerr != nil { //nolint:gosec // a fight's round is never negative
			return nil, fmt.Errorf("transfer %q carry counts: %w", in.Member, cerr)
		}
		if aerr := e.announceBoundaries(combatStartBoundaries([]MemberID{in.Member}, nil, round)); aerr != nil {
			return nil, fmt.Errorf("transfer %q announce start: %w", in.Member, aerr)
		}
		joinedAt := e.bubbles[0].ToData()
		joinedIdx := slices.Index(joinedAt.Order, core.EntityID(in.Member))
		joinRound, firstRound = round, round
		if in.NextRound || joinedIdx < joinedAt.ActiveIdx {
			firstRound = round + 1
		}
	case ClockWorld:
		if bubble == nil {
			return nil, fmt.Errorf("transfer %q: %w", in.Member, ErrNoBubble)
		}
		last, lerr := lastIn(bubble, in.Member)
		if lerr != nil {
			return nil, fmt.Errorf("transfer %q: %w", in.Member, lerr)
		}
		if last {
			ended, derr := e.dissolveBubble(bubble, emptied)
			if derr != nil {
				return nil, fmt.Errorf("transfer %q ends the fight: %w", in.Member, derr)
			}
			return &TransferOutput{Seq: ended.Seq, Paused: e.Paused()}, nil
		}
		// Read BEFORE the clock-level move: whether the departing member
		// was the one whose slot is about to need rescuing is a fact about
		// the bubble as it stood a moment ago, not after (rpg-toolkit#1207).
		wasActive, aerr := bubble.Active()
		if aerr != nil {
			return nil, fmt.Errorf("transfer %q: %w", in.Member, aerr)
		}
		departedWasActive := wasActive == core.EntityID(in.Member)
		// The round the leaver's counts are carried from, read while it
		// still belongs to the fight the leaver is in.
		leftRound, rerr := bubble.Round()
		if rerr != nil {
			return nil, fmt.Errorf("transfer %q round: %w", in.Member, rerr)
		}

		if _, terr := clock.Transfer(&clock.TransferInput{
			From: bubble,
			To:   e.clock,
			ID:   core.EntityID(in.Member),
		}); terr != nil {
			return nil, fmt.Errorf("transfer %q out of bubble: %w", in.Member, terr)
		}
		delete(e.initiativeTotals[bubble], in.Member)
		// Back on the due heap at the world's now (machine.go).
		e.armAt(in.Member, uint64(e.clock.ToData().HighWater))
		// And its counts back on the world's rounds (status_lapse.go).
		if cerr := e.carryLapses(in.Member, uint64(leftRound), uint64(e.clock.ToData().HighWater), false); cerr != nil { //nolint:gosec // a fight's round is never negative
			return nil, fmt.Errorf("transfer %q carry counts: %w", in.Member, cerr)
		}
		if derr := e.dropBubbleIfIdle(bubble); derr != nil {
			return nil, fmt.Errorf("transfer %q prune bubble: %w", in.Member, derr)
		}
		// The departing member may have been active; whoever inherited the
		// slot is driven forward if they have no player (rpg-toolkit#1162) —
		// this is how noticeDown's splice of a fallen body stays safe, since
		// it reaches this same branch through Transfer.
		//
		// ONLY WHEN THE DEPARTING MEMBER GENUINELY WAS ACTIVE, though
		// (rpg-toolkit#1207). A member spliced out of a bubble whose active
		// slot belongs to somebody else — most commonly a driven monster
		// still mid-turn, reached here through its own Strike's noticeDown
		// — leaves nothing stalled to rescue: the active member's own turn
		// is already running and will end itself in the ordinary way.
		// Driving again here would hand that still-running turn a second,
		// undocumented one under a second, fresh budget — the exact defect
		// TestADownedTeammateDoesNotHandTheDrivenMonsterASecondTurn found,
		// reproduced directly against the composition in
		// rulebooks/dnd5e/encounter/monsterturn_test.go (encounter_test
		// package) after first surfacing while writing the session
		// package's own rpg-toolkit#1205. driveMonsterTurns' own
		// re-entrancy guard (its doc) makes the same mistake impossible a
		// second, structural way; this is the semantic one — the call
		// this branch would otherwise be making is simply the wrong one to
		// make at all when nothing is actually stalled.
		if departedWasActive && driveAfterRemove {
			var derr error
			intelDeltas, derr = e.driveIfStillRunning(bubble)
			if derr != nil && !errors.Is(derr, errNoDrive) {
				return nil, fmt.Errorf("transfer %q: %w", in.Member, derr)
			}
		}
	default:
		return nil, fmt.Errorf("transfer %q to %q: %w", in.Member, in.To, ErrBadClock)
	}

	// The bubble's own membership (bubbleBeat, per audienceFor's doc): the
	// one just entered for ClockTurn, the one just left for ClockWorld.
	var subjects []MemberID
	if in.To == ClockTurn {
		subjects, err = e.bubbles[0].Order()
	} else {
		subjects, err = bubble.Order()
	}
	if err != nil {
		return nil, fmt.Errorf("transfer %q: %w", in.Member, err)
	}

	beat := map[string]interface{}{
		"beat":   BeatTransferred,
		"member": string(in.Member),
		"to":     string(in.To),
	}
	if in.To == ClockTurn {
		// The round the member joined in and the round of its first turn, and
		// the roll that placed it when it rolled (rpg-project#1068).
		beat["round"] = joinRound
		beat["first_round"] = firstRound
		if in.Roll != nil && in.Roll.Calculation != nil {
			beat["rolls"] = []InitiativeRoll{*in.Roll}
		}
	}
	seq, err := e.appendClockBeat(beat, subjects...)
	if err != nil {
		return nil, fmt.Errorf("transfer append beat: %w", err)
	}
	return &TransferOutput{IntelDeltas: intelDeltas, Seq: seq, Paused: e.Paused()}, nil
}

// EndTurnInput names the member ending their own turn in the fight they are
// in.
type EndTurnInput struct {
	// Member is whose turn is ending. It must actually BE their turn —
	// ending somebody else's is rejected by the bubble itself.
	Member MemberID
}

// EndTurnOutput reports who acts next and whether the round wrapped.
type EndTurnOutput struct {
	// Next is whose turn it now is in the same bubble — ALWAYS a member with
	// a player. If the clock would otherwise have landed on one or more
	// unplayed members, this call already drove them forward via Driver
	// before returning (rpg-toolkit#1162): the caller never receives a Next
	// nobody can act for.
	//
	// EXCEPT when a driven member's own turn ends the fight (its killing
	// blow — rpg-toolkit#1078, ByDefeat — noticed while THIS call was still
	// driving it forward): there is then no bubble left to name a Next
	// turn IN, and Next reports Member instead — the caller who ended their
	// own turn, now free again. A caller learns the fight actually ended,
	// as it always has, from the "bubble-dissolved" beat this same call's
	// own fan-out carries, not from a distinguishable value here.
	Next MemberID

	// RoundWrapped is true when this end, OR any unplayed member's pass this
	// call drove through on the way to Next, closed the round — the order
	// cycled back to its first member and the bubble's round advanced.
	RoundWrapped bool

	// Seq is the story sequence of the LAST beat this call recorded — its own
	// turn-ended beat, or the final unplayed member's pass beat if any were
	// driven. Every beat in between is in the story too; a caller that wants
	// each one reads Story from its own baseline, the same way every other
	// verb's fan-out works.
	Seq uint64

	// IntelDeltas maps member IDs to their updated percepts after any driven
	// monster turns this end advanced through.
	IntelDeltas map[MemberID]*IntelDelta

	// Paused is true when a driven monster's walk stopped mid-step to ask a
	// player whether they react (rpg-project#316 rung 3). The fight is
	// waiting: Next has NOT advanced past the paused member, no further turn
	// will be driven, and the way forward is [Encounter.Resume] once the
	// answer is in. The story's [BeatWindowOpened] beat says who was asked.
	Paused bool
}

// EndTurn advances the fight past the member's turn — and past every
// consecutive member after them with no player, so the turn this call hands
// back to its caller is always somebody who can actually receive it
// (rpg-toolkit#1162, ADR-0043). This is the bubble's own advancement — the
// world clock is untouched, and members outside the fight never appear in
// it.
//
// Errors: ErrNilInput, ErrClosed, ErrNoMember, ErrNotMember, ErrNoBubble
// (the member is not in a fight), ErrNotActive when it is not this member's
// turn (with no state change — translated from play/clock's own sentinel,
// rpg-toolkit#1169, the same refusal Step now shares), and whatever
// driveMonsterTurns can return (ErrNoPlayerInBubble, ErrBadTurnOutcome, or a
// Driver's own error) if an unplayed member follows. A driver error here
// means NOTHING this call did is persisted — not even the acting member's
// own end — since nothing is saved until the caller's commit; see
// driveMonsterTurns's own doc.
func (e *Encounter) EndTurn(in *EndTurnInput) (*EndTurnOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("end turn: %w", ErrNilInput)
	}
	if e.outcome != nil {
		return nil, fmt.Errorf("end turn: %w", ErrClosed)
	}
	// A TURN IS PAUSED MID-WALK. The clock still says it is the paused
	// member's turn, because it still is — ending anybody's turn from here
	// would either refuse as not-active or, for the paused member, advance
	// past a walk this composition is still holding half of.
	if e.Paused() {
		return nil, fmt.Errorf("end turn: %w", ErrTurnPaused)
	}
	if in.Member == "" {
		return nil, fmt.Errorf("end turn: %w", ErrNoMember)
	}
	if _, ok := e.members[in.Member]; !ok {
		return nil, fmt.Errorf("end turn %q: %w", in.Member, ErrNotMember)
	}
	bubble, err := e.bubbleFor(in.Member)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return nil, fmt.Errorf("end turn %q: %w", in.Member, err)
	}
	if bubble == nil {
		return nil, fmt.Errorf("end turn %q: %w", in.Member, ErrNoBubble)
	}

	active, err := bubble.Active()
	if err != nil {
		return nil, fmt.Errorf("end turn: %w", err)
	}
	if active != core.EntityID(in.Member) {
		return nil, fmt.Errorf("end turn: %w", ErrNotActive)
	}
	query, err := e.cellQuery()
	if err != nil {
		return nil, fmt.Errorf("end turn passage: %w", err)
	}
	if !query.down[in.Member] {
		placed, err := e.placementOf(e.members[in.Member])
		if err != nil {
			return nil, err
		}
		fact, err := query.cellAt(CellAtInput{Mover: in.Member, Cell: placed.Position})
		if err != nil {
			return nil, err
		}
		if fact.Passage == PassagePassThrough {
			return nil, fmt.Errorf("leave the occupied cell before ending your turn: %w", ErrBadPlacement)
		}
	}

	out, err := bubble.End(&clock.EndInput{Actor: core.EntityID(in.Member)})
	if err != nil {
		// play/clock's own sentinel is translated here, not passed through —
		// the same discipline every other leaf-module error crossing this
		// boundary already keeps, and until now the one refusal that had not
		// (rpg-toolkit#1169): a host could only ever have matched on
		// clock.ErrNotActive, two layers down.
		if errors.Is(err, clock.ErrNotActive) {
			return nil, fmt.Errorf("end turn %q: %w", in.Member, ErrNotActive)
		}
		return nil, fmt.Errorf("end turn %q: %w", in.Member, err)
	}

	// The caller's own turn end, announced BEFORE any unplayed member is
	// driven below — same ordering rule as driveOneMonsterTurn's.
	seq, wrapped, looked, aerr := e.closeTurnBoundary(bubble, in.Member, out)
	if aerr != nil {
		return nil, fmt.Errorf("end turn %q: %w", in.Member, aerr)
	}

	var next MemberID
	lastSeq := seq
	intelDeltas := looked
	var settle []*clock.Turn
	if running, _ := bubble.Order(); len(running) > 0 {
		settle = []*clock.Turn{bubble}
	}

	// Reassess at the boundary just crossed. This one pass applies Remove,
	// retains Wait, automatically advances AutoPass, and then drives any
	// consecutive unplayed Wait members. The caller receives the first slot
	// that genuinely waits for player input.
	participation, moreDeltas, nerr := e.noticeDown(participationPassInput{
		newlyActive: settle,
	})
	if nerr != nil {
		return nil, fmt.Errorf("end turn %q: %w", in.Member, nerr)
	}
	wrapped = wrapped || participation.scheduledWrapped
	intelDeltas = mergeIntelDeltas(intelDeltas, moreDeltas)
	if participation.scheduledLastSeq != 0 {
		lastSeq = participation.scheduledLastSeq
	}

	remaining, oerr := bubble.Order()
	if oerr != nil {
		return nil, fmt.Errorf("end turn %q: %w", in.Member, oerr)
	}
	if len(remaining) == 0 || e.outcome != nil {
		next = in.Member
	} else {
		active, aerr := bubble.Active()
		if aerr != nil {
			return nil, fmt.Errorf("end turn %q: %w", in.Member, aerr)
		}
		next = MemberID(active)
	}

	return &EndTurnOutput{
		Next:         next,
		RoundWrapped: wrapped,
		Seq:          lastSeq,
		IntelDeltas:  intelDeltas,
		Paused:       e.Paused(),
	}, nil
}

// routeWithin is [cellQuery.routeWithin] on a fresh read.
func (e *Encounter) routeWithin(mover MemberID, from, anchor spatial.Position, within float64) ([]spatial.Position, bool, error) {
	q, err := e.cellQuery()
	if err != nil {
		return nil, false, err
	}
	return q.routeWithin(mover, from, anchor, within)
}

// routeDemand describes possible readers, not a cached stance or route.
type routeDemand uint8

const (
	enemyRoutes routeDemand = 1 << iota
	allyRoutes
	identityRoutes
	allRoutes = enemyRoutes | allyRoutes | identityRoutes
)

func (d routeDemand) remembered(opposed, allied bool) bool {
	return d&identityRoutes != 0 || (opposed && d&enemyRoutes != 0) || (allied && d&allyRoutes != 0)
}

// tableRoutes reports which rows, including those inside bundles,
// can read a route off the view: `toward` or `dash` naming a member by a
// selector word (a sound is a place, routed when the row fires), or an
// `enemy` band measured in steps (walk, dash, far). An attack reads reach,
// a search reads trails and an `away` routes itself when it fires, so none
// of them needs a route in the view. A member with no table is driven by
// something this package cannot see, and keeps every route.
func tableRoutes(rows []Answer) routeDemand {
	var demand routeDemand
	for i := range rows {
		r := &rows[i]
		for _, sel := range []*Selector{r.Toward, r.Dash} {
			if sel == nil || sel.Word == "" || sel.Word == SelectorSound {
				continue
			}
			switch sel.Word {
			case SelectorEnemy:
				demand |= enemyRoutes
			case SelectorAlly:
				demand |= allyRoutes
			default:
				return allRoutes // actor, attacker, or a selector we cannot narrow
			}
		}
		for j := range r.When {
			for w := &r.When[j]; w != nil; w = w.Not {
				switch w.Enemy {
				case EnemyWalk, EnemyDash, EnemyFar:
					demand |= enemyRoutes
				}
			}
		}
		demand |= tableRoutes(r.Rows)
	}
	return demand
}
