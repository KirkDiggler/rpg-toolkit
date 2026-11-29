// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package encounter

import (
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// step.go is ONE STEP ON THE MAP, and everything that decides what one is.
//
// A step names a DUNGEON-ABSOLUTE cell and nothing else. That used to be half
// the work: the cell had to be located to a room, compared against the
// stepper's own, and then carried out by one of two mechanisms — a move within
// a room or a traversal between two of them. There is one room now
// (rpg-toolkit#1106), so there is one mechanism, and the dispatch that used to
// live here is gone rather than centralized.
//
// It was centralized first, and that mattered: the session SDK resolved a walk
// itself while the pump made the same decision here, off the raw connection
// inputs (rpg-toolkit#1059). The two agreed only for as long as neither learned
// anything the other had not. Making it one decision is what made it possible
// to see that the decision itself was the artifact of a world model — and to
// delete it.
//
// So there is one implementation, [Encounter.stepMember], and two ways in:
// [Encounter.Step], the public verb a host walks a party with, and
// [Encounter.stepTo], the silent one the pump moves monsters with. They differ
// in whether a refusal is REPORTED or simply means the monster failed to act
// this tick. They cannot differ in what is crossable.

// executedAction is one step that actually happened.
//
// Every cell here is DUNGEON-ABSOLUTE, because that is the frame the canvas
// works in and the frame every report speaks. There is nothing left to project.
type executedAction struct {
	member *memberRecord
	// doors are the doors this step went through, in travel order. These
	// COULD have refused the step — they just did not (rpg-toolkit#1123).
	doors []CrossedDoor
	from  spatial.Position
	to    spatial.Position

	// cause is the effect that MOVED them, when something did — a directive
	// from [Encounter.Direct] and nothing else. The zero Ref is the ordinary
	// case and means exactly what it says: this creature walked because it
	// chose to.
	//
	// kind inherits [MoveStep.Kind]'s zero-value law: a step nobody
	// classified is a walk somebody chose ([MoveKind]).
	//
	// It rides HERE rather than as a parameter on [Encounter.appendMovementBeat]
	// because a step and the beat that narrates it are one thing, and three
	// unrelated call sites passing an empty Ref forever would be ceremony
	// standing in for a fact.
	cause core.Ref
	kind  MoveKind
}

// Step moves a member ONE STEP to a dungeon-absolute cell and says what
// happened. If that cell is on the far side of a doorway, the step goes through
// the doorway — not as a different kind of movement, but because the cell on
// the other side of an opening is simply the next cell along.
//
// ONE STEP, not a walk. Walking is the seam's job, because anything that fires
// because a member entered a PARTICULAR CELL can only be noticed by something
// that visits each of them in turn; this verb is what such a loop calls.
//
// ADJACENCY IS NOT CHECKED, deliberately. Step is the reporting twin of the
// silent stepTo the pump moves monsters with, and a decider's IntentMoveTo has
// never carried an adjacency contract. What "one step" means for a WALK is a
// rule about walking, and it lives with the walk. The same goes for the
// zero-distance step (rpg-toolkit#1060): stepping onto the cell you already
// occupy is a legal, if pointless, placement here and is refused at the seam
// that knows it is a phantom.
//
// Validation order (R5 atomicity): nil input → empty member → closed → not a
// member → the turn gate → the step itself. Returns ErrNilInput, ErrNoMember,
// ErrClosed, ErrNotMember, ErrNotActive for a bubble member whose turn it is
// not (rpg-toolkit#1169), or ErrBadPlacement — for a cell no authored room
// owns (void is not floor), for a wall in the way, or for any other placement
// the canvas refuses.
//
// A BODY IN THE WAY IS NOT AN ERROR (rpg-project#842): a step refused by a
// member's cell, or by a crossing its post holds, writes [BeatBarred], is
// heard by the body at once, and returns its output with
// [StepOutput.Stopped] set and nothing moved or spent.
func (e *Encounter) Step(in *StepInput) (*StepOutput, error) {
	if in == nil {
		return nil, fmt.Errorf("step: %w", ErrNilInput)
	}

	if in.Member == "" {
		return nil, fmt.Errorf("step: %w", ErrNoMember)
	}

	if e.outcome != nil {
		return nil, fmt.Errorf("step: %w", ErrClosed)
	}

	member, ok := e.members[in.Member]
	if !ok {
		return nil, fmt.Errorf("step: %w", ErrNotMember)
	}

	// THE PAUSED MEMBER CANNOT STEP (rpg-project#316 rung 3). Their walk is
	// half-taken and its remainder is held on the encounter; a step from
	// here would move them off the cell the pending window was announced
	// from, and the reaction that window exists for would then be checked
	// for reach against a body that is no longer there.
	//
	// ONLY THEM. Everybody else's step is somebody else's business, and the
	// host's own freeze — not a second, partial copy of it here — decides
	// whether the rest of the table may act while a window is open.
	if e.PausedMember() == in.Member {
		return nil, fmt.Errorf("step %q: %w", in.Member, ErrTurnPaused)
	}

	// HELD BY THE GUARDS (rpg-project#925): a member in custody does not walk
	// away — a dash is a Step on more movement, so it is refused here too.
	if err := e.refuseInCustody("step", in.Member); err != nil {
		return nil, err
	}

	// HELD BY AN EFFECT (rpg-project#990): a member whose sheet says it
	// cannot move under its own power does not step — a dash included. Asked
	// AFTER custody, so a member both in custody and held always hears
	// custody's sentence; nothing has been spent or moved yet.
	if err := e.refuseCannotMove("step", in.Member); err != nil {
		return nil, err
	}

	// The turn gate (rpg-toolkit#1169, ADR-0044). A member on the world
	// clock has no bubble and reaches the step below unconditionally, same
	// as always. A member IN a bubble moves through their OWN turn now
	// rather than never — but only theirs: the fight's turn structure is
	// what a bubble member acts through, and for everyone but the member
	// the clock is waiting on, that structure says wait, not walk.
	bubble, err := e.bubbleFor(in.Member)
	if err != nil && !errors.Is(err, errNotInBubble) {
		return nil, fmt.Errorf("step: %w", err)
	}
	if bubble != nil {
		active, aerr := bubble.Active()
		if aerr != nil {
			return nil, fmt.Errorf("step: %w", aerr)
		}
		if MemberID(active) != in.Member {
			return nil, fmt.Errorf("step: member %q: %w", in.Member, ErrNotActive)
		}
	}

	action, err := e.stepMember(member, in.To, in.EndWalk)
	if err != nil {
		// A BODY STOPS THE STEP AND HEARS IT (rpg-project#842, D1/D5): the
		// bump is answered with output, never an error, and nothing is
		// spent. Every other refusal is what it was.
		var body *bodyRefusalError
		if errors.As(err, &body) {
			return e.stepBumped(in.Member, body)
		}
		return nil, fmt.Errorf("step: %w", err)
	}
	// A player's step is their own: it turns them along it (facing.go).
	e.turnAlong(action)

	// subjectBeat, subject is the mover — v1 still sends everyone
	// (audienceFor's doc).
	audience := e.audienceFor(subjectBeat, in.Member)
	at := uint64(e.clock.ToData().HighWater)

	// The beat BEFORE the sight refresh: the step is the cause, anything
	// trigger detection appends is its effect (the law is stated at
	// refreshSight).
	moved, err := e.appendMovementBeat(action, audience, at)
	if err != nil {
		return nil, fmt.Errorf("step append beat: %w", err)
	}

	// Crossing INTO a concealment is perceiving it (rpg-toolkit#1371,
	// rpg-project#490): a member who just walked through a hidden door, or
	// onto floor a concealment hides, knows the secret now, whatever the
	// witness would have said about the light. After the moved beat (the
	// cause), before the refresh (whose sweep would attribute this to
	// perception or miss it entirely in the dark).
	if err := e.learnCrossedConcealment(in.Member, action.doors, action.to, at); err != nil {
		return nil, fmt.Errorf("step crossed concealment: %w", err)
	}

	// THE WORLD'S PRICE FOR A WALK, paid after the step has landed and before
	// the refresh: one cell of PACE on this member, and a round every time the
	// accrual reaches its own speed (design §5, worldtime.go). Six cells of a
	// thirty-foot walker is one round; five is none. Nothing at all on the
	// turn clock, where the round is what prices time.
	if err := e.spendWorldPace(in.Member); err != nil {
		return nil, fmt.Errorf("step: %w", err)
	}

	// THE STEP COSTS ITS REACH (rpg-project#762): the beat goes to its
	// audience, but the look is only of those within sight of where the mover
	// stood or stands — nobody else could see anything move.
	intelDeltas, formed, err := e.refreshCostingReach([]spatial.Position{action.from, action.to}, in.Member)
	if err != nil {
		return nil, fmt.Errorf("step refresh sight: %w", err)
	}

	// A SIGHTING THIS STEP MADE IS NOTICED IN IT (rpg-project#989, #1356): what
	// the refresh just landed for creatures' machines is matched now, by the
	// world's own pass with nothing raised: no tick, no lapse, nobody asked the
	// time. "Next round" means nothing in free roam, where a guard who sees
	// you has seen you. Only for a mover still on the world's clock, asked of
	// the clock itself AFTER the refresh (it may have formed a fight around
	// the mover: a fight's step waits for a round of the fight, as before);
	// inside a pass the call is a no-op and the outer pass matches (wakePass).
	answered := false
	if len(e.landed) > 0 && e.outcome == nil {
		onWorld, werr := e.onWorldClock(in.Member)
		if werr != nil {
			return nil, fmt.Errorf("step: %w", werr)
		}
		if onWorld {
			pass, err := e.wakePassReport(false, false)
			if err != nil {
				return nil, fmt.Errorf("step notices sighting: %w", err)
			}
			answered = pass.picked
			intelDeltas = mergeIntelDeltas(intelDeltas, pass.deltas)
			if formed == nil {
				formed = pass.formed
			}
		}
	}

	fired, err := e.firedReachedPosition(member, action.to, at)
	if err != nil && !errors.Is(err, errNoEnding) {
		return nil, fmt.Errorf("step ending: %w", err)
	}

	// THE GUARD HAILS (address.go, rpg-project#923): after the step's sight
	// and its ending, so a carrier is asked of the mover where she now
	// stands, and nobody hails into a closed encounter.
	var addressed addressOutput
	if fired == nil && e.outcome == nil {
		addressed, err = e.addressAfterStep(in.Member, in.Reach)
		if err != nil {
			return nil, fmt.Errorf("step address: %w", err)
		}
		intelDeltas = mergeIntelDeltas(intelDeltas, addressed.deltas)
		if addressed.formed != nil {
			formed = addressed.formed
		}
		if e.outcome != nil {
			fired = e.outcome
		}
	}

	// A CREATURE HAILS FOR ITSELF (ownhail.go, rpg-project#1139): after the
	// conversation's hail, under the same conditions, a creature whose own
	// machine hails at a distance the step crossed in to.
	var hailed ownHailOutput
	if fired == nil && e.outcome == nil {
		hailed, err = e.ownHailAfterStep(in.Member, action.from, action.to)
		if err != nil {
			return nil, fmt.Errorf("step own hail: %w", err)
		}
		intelDeltas = mergeIntelDeltas(intelDeltas, hailed.deltas)
		if hailed.formed != nil {
			formed = hailed.formed
		}
		if e.outcome != nil {
			fired = e.outcome
		}
	}

	out := &StepOutput{
		Addressed:   addressed.addressed,
		Hailed:      hailed.hailed,
		Doors:       action.doors,
		IntelDeltas: intelDeltas,
		Seq:         moved.Seq,
		ID:          moved.ID,
		Outcome:     fired,
		Formed:      formed,
		Answered:    answered,
	}
	out.Stepped.Member = in.Member
	out.Stepped.From = action.from
	out.Stepped.To = action.to
	return out, nil
}

// stepBumped is a player's step a body refused, answered (barred.go): the
// [BeatBarred] beat matched on the barrier, and the output of his answer.
// Nothing moved and nothing is spent: no pace, so a bump never raises the
// world, and on the turn clock the refused step is not a step.
func (e *Encounter) stepBumped(mover MemberID, body *bodyRefusalError) (*StepOutput, error) {
	bumped, err := e.bump(bumpInput{mover: mover, barrier: body.barrier, at: body.at})
	if err != nil {
		return nil, fmt.Errorf("step: %w", err)
	}
	here, _ := e.canvas.GetEntityPosition(string(mover))
	out := &StepOutput{
		IntelDeltas: bumped.deltas,
		Seq:         bumped.seq,
		ID:          bumped.id,
		Outcome:     bumped.outcome,
		Formed:      bumped.formed,
		Stopped:     &StepStop{Barrier: body.barrier, Cell: body.at, Reason: body.public},
	}
	out.Stepped.Member = mover
	out.Stepped.From = here
	out.Stepped.To = here

	return out, nil
}

// stepMember executes one step to a DUNGEON-ABSOLUTE cell and says why not
// when it cannot.
//
// Two things decide a step, and neither is a room. FLOOR: some authored
// chamber's footprint has to hold the destination, because the canvas spans the
// field's bounding box and the space between chambers is not floor. WALLS: the
// canvas refuses a move whose ray crosses a movement-blocking boundary, which
// is what the seam between two chambers now is when nobody cut a doorway in it.
//
// That second one used to be the connection list's job — "W2 lets two rooms
// share an edge without a door, so absolute adjacency alone is not permission
// to cross". It was doing that job because a wall on a room's edge could not be
// expressed (see compileCanvas); it can be now, so permission is geometry like
// everything else, and a step into a wall is refused exactly as a step into any
// other wall is.
func (e *Encounter) stepMember(member *memberRecord, to spatial.Position, endWalk bool) (executedAction, error) {
	// Hex fields require integral axial cells (interim tools/spatial#926
	// enforcement — see isIntegralHexCell). Asked BEFORE the floor
	// question so a fractional cell is named as itself: regionAt refuses one
	// too, and refuses it by this very check (rpg-toolkit#1108), but it would
	// report it as "not floor" — sending a caller to the map instead of to its
	// arithmetic.
	if !isIntegralHexCell(to) {
		return executedAction{}, fmt.Errorf("target is not an integral axial cell: %w", ErrBadPlacement)
	}

	// STANDABLE, not merely floor (rpg-project#360). Scenery is floor
	// somebody painted and nobody walks, so the refusal names which of the
	// two it met rather than calling a strip of rubble "not floor".
	//
	// ASKED THROUGH THE FOLD, which is the whole of rpg-toolkit#1652. This
	// used to read the field alone, while the monster route read region
	// ownership and wall edges alone, and neither knew about a pillar
	// standing ON a cell — so the route produced a path the step then
	// refused, and the monster stood still. [Encounter.CellAt] is the one
	// answer both now read, and it subsumes what the field said: a cell the
	// field refuses is a Blocked cell with the field as its contributor, so
	// this refusal keeps the sentence it has always had for scenery and void
	// and gains one for the two contributors the field cannot see.
	//
	// THE CANVAS STILL DECIDES UNDERNEATH. moveMember's own placement check
	// is left in place as the last line of defence; it now agrees with this
	// one by construction rather than by coincidence.
	// Where they are standing, read before the move because it is only knowable
	// while they are still standing there — and needed only to say what
	// stopped them if something does.
	here, placed := e.canvas.GetEntityPosition(string(member.ID))

	// THE CROSSING FOLD (issue #1753): one read for what closes the DIRECT
	// crossing — a movement-blocking boundary (walls, shut doors; the
	// canvas's own answer, still the thing that decides doors) or a placed
	// footprint's interior. The fold answers the boundary first, so a door or
	// wall on the crossing keeps its own law unchanged: the pre-check below
	// stays silent, moveMember refuses, and the shut door is named — never
	// the prop that happens to share the edge.
	//
	// A FOOTPRINT CROSSING IS REFUSED BY NAME, here and before the move,
	// because the canvas's own MoveEntity decides boundaries only and cannot
	// see a rectangle between two cells: left to it, the step would walk
	// through the table.
	//
	// ASKED ONLY FOR A MOVER ON THE MAP, exactly as the boundary read it
	// replaced was: without a here there is no crossing to judge, and the
	// move below refuses the unplaced member as it always has.
	crossingBlocked := false
	if placed {
		// A HELD CROSSING IS REFUSED BY ITS HOLDER, BEFORE ANY DOOR
		// (rpg-project#852, H2/H4): a post bars its opening as a shut door
		// does, open or shut, so the stop names the holder and never the
		// door, even beside him. Per mover, read beside the masquerade and
		// out of the crossing fold every mover shares. Not for a crossing
		// the mover's own atlas draws as wall: the masquerade answers that
		// one below in the canvas's own words.
		if !e.masqueradeBlocks(member.ID, here, to) {
			holders, herr := e.heldOnTheWay(member.ID, here, to)
			if herr != nil {
				return executedAction{}, herr
			}
			if len(holders) > 0 {
				return executedAction{}, &StepObstructedError{cause: e.holdRefusal(member.ID, holders, to)}
			}
		}
		prop, crossed, cerr := e.crossingBlocked(here, to)
		if cerr != nil {
			return executedAction{}, fmt.Errorf("crossing from %v into %v: %w", here, to, cerr)
		}
		if prop != "" {
			// A SHUT DOOR REFUSES AS A DOOR, whichever geometry it stands in
			// (rpg-project#485, R1). A footprint door registers no boundary,
			// so it comes back through the crossing fold as the thing in the
			// way — and a caller told "the crossing is through
			// front-room/cellar-door" cannot tell that the answer is to open
			// it. The sentences and the sentinels are the edge door's own,
			// below; this is the same law reaching the second geometry.
			if door := e.field.doorAcrossCrossing(here, to); door != nil && door.id == prop {
				if e.hiddenDoorTo(member.ID, door.id) {
					return executedAction{}, maskedStepRefusal(maskedStepInput{member: member.ID, from: here, to: to})
				}
				return executedAction{}, &StepObstructedError{cause: shutDoorRefusal(door)}
			}
			return executedAction{}, &StepObstructedError{cause: fmt.Errorf("the crossing from %v into %v is through %q: %w",
				here, to, prop, ErrBadPlacement)}
		}
		crossingBlocked = crossed

		// THE MASQUERADE IS GEOMETRY FOR WHOEVER CANNOT SEE PAST IT
		// (rpg-project#490, E7). A crossing this member's own atlas draws as
		// wall refuses their step as a wall does — with the CANVAS'S OWN
		// SENTENCE, byte for byte, because a refusal that read differently
		// would let a guesser walk the perimeter and find the secret by the
		// error message.
		//
		// BEFORE THE DESTINATION CHECK, which is this file's existing law
		// stated one case wider: what is in the way is answered before what
		// is on the cell, so a creature standing in the hidden room is never
		// named by a refusal the mover earned at its wall.
		//
		// A DRIVEN WALK IS NOT GATED HERE and needs no flag to say so: a
		// push reveals the secret to the mover BEFORE the step it is about
		// to take ([Encounter.walkPath]), so by the time this runs the wall
		// is not a wall to them any more. Being shoved through it is the
		// illusion breaking, which is the whole of what a forced move
		// through a secret means.
		if e.masqueradeBlocks(member.ID, here, to) {
			return executedAction{}, maskedStepRefusal(maskedStepInput{member: member.ID, from: here, to: to})
		}
	}

	// WHAT IS IN THE WAY IS ANSWERED BEFORE WHAT IS ON THE CELL. A shut door
	// with a wight behind it is refused as the door, and the refusal must not
	// mention the wight — the mover cannot see through the door, and a
	// refusal that named its occupant would confirm through a sentence what
	// the map withholds. That is the concealed-door move law (rpg-project#351)
	// applied to the contributors the fold added. SPATIAL STILL DECIDES the
	// crossing: this asks the canvas the same question routeTo asks
	// and adds no second answer, and moveMember below refuses it again either
	// way.
	//
	// A CLOSED CROSSING OUTRANKS THE DESTINATION TOO, for the same reason in
	// the new key: what the crossing runs into is hit before whatever stands
	// on the far cell, so a blocked crossing skips the destination refusal
	// the way a door always has.

	fact, factErr := e.CellAt(CellAtInput{Cell: to, Mover: member.ID})
	if factErr != nil {
		return executedAction{}, factErr
	}
	if endWalk && fact.Passage == PassagePassThrough && !crossingBlocked {
		return executedAction{}, &StepObstructedError{cause: fmt.Errorf("step: destination permits passage but not stopping: %w", ErrBadPlacement)}
	}
	if fact.Passage == PassageBlocked && !crossingBlocked {
		// THE DESTINATION IS A SHUT DOOR'S OWN CELL when a footprint door
		// covers it — the same refusal a crossing through one earns, because
		// it is the same door and the same answer: open it.
		if door := e.field.doorStandingOn(to); door != nil {
			if e.hiddenDoorTo(member.ID, door.id) {
				return executedAction{}, maskedStepRefusal(maskedStepInput{member: member.ID, from: here, to: to})
			}
			return executedAction{}, &StepObstructedError{cause: shutDoorRefusal(door)}
		}
		// A BODY IN THE WAY IS NAMED AS A BODY (rpg-project#836, B6): when
		// the only thing holding the cell is a creature, the stop says who,
		// as a shut door says it is shut. A field, a door or a prop on the
		// same cell keeps its own sentence below.
		if barrier, ok := bodyInTheWay(fact); ok {
			return executedAction{}, &StepObstructedError{cause: e.bodyRefusal(member.ID, barrier, to)}
		}
		refusal := fmt.Errorf("cell %v %s: %w", to, e.blockedBy(fact, to), ErrBadPlacement)
		for _, contrib := range fact.Contribs {
			if contrib.Blocks && contrib.Kind == ContribField {
				return executedAction{}, refusal
			}
		}
		return executedAction{}, &StepObstructedError{cause: refusal}
	}

	from, err := e.moveMember(member, to)
	if err != nil {
		// A SHUT DOOR REFUSES BY NAME (rpg-toolkit#1123). THE CANVAS STILL
		// DECIDES: a closed door's edges are movement-blocking boundaries and
		// spatial stops on them like any wall, so this runs only after that
		// refusal and never instead of it. Deciding here would have been the
		// worse shape twice over — a second answer to "what is crossable", and
		// a door's BlocksMovement flag that nothing on the map ever consulted,
		// which is a mutant no test could kill (measured: it survived until
		// this was turned around).
		//
		// What it adds is the sentence. "Cannot cross movement-blocking
		// boundary" is true and useless: a wall is a fact about the dungeon,
		// while a shut door is a thing with a state, and the state is the part
		// a caller can do something about. Spatial's refusal cannot say which
		// crossing it stopped at, so the door is found here, from the cell they
		// were standing on.
		// The FIRST blocking door in travel order, which is the one spatial
		// stopped at: it refuses on the first blocking crossing along the same
		// ray doorsAlong walks. A step several cells long can pass more than
		// one door, and only the first shut one is what stopped this step.
		if placed {
			for _, door := range e.doorsAlong(here, to) {
				if !door.state.blocks() {
					continue
				}
				// THE MOVE LAW (rpg-project#351, Wave 1b pin): a step
				// stopped by a hidden door the mover has not found is
				// refused with spatial's own sentence — byte-identical to
				// walking into a wall, which is what the mover believes is
				// there. Naming the door, its state, or its DC would
				// confirm a secret to a guessed path. BREAK, not continue:
				// this door is the first blocking crossing, so it IS what
				// stopped the step, and attributing the refusal to some
				// later door would be the story lying.
				if e.hiddenDoorTo(member.ID, door.id) {
					break
				}
				// Three cases, three sentinels (rpg-toolkit#1135): a locked
				// door is a fiction beat and names its stakes, exactly as
				// OpenDoor's refusal does; a merely-shut door is its own
				// answer; and ErrBadPlacement goes back to meaning what its
				// name says — the position itself is not usable.
				return executedAction{}, &StepObstructedError{cause: shutDoorRefusal(door)}
			}
		}

		return executedAction{}, &StepObstructedError{cause: err}
	}

	action := executedAction{member: member, from: from, to: to}
	action.doors = e.crossedDoors(from, to)

	return action, nil
}

// crossedDoors is every door a move from one cell to another passes through,
// as the step reports them — [Encounter.doorsAlong] in the shape a beat and
// the concealment cause both read.
func (e *Encounter) crossedDoors(from, to spatial.Position) []CrossedDoor {
	var out []CrossedDoor
	for _, door := range e.doorsAlong(from, to) {
		out = append(out, CrossedDoor{ID: door.id, State: door.state.Kind()})
	}

	return out
}

type maskedStepInput struct {
	member   MemberID
	from, to spatial.Position
}

// maskedStepRefusal preserves the ordinary wall refusal without naming a
// concealed door or its state. It changes disclosure, never the blocking query.
func maskedStepRefusal(in maskedStepInput) error {
	return &StepObstructedError{cause: fmt.Errorf(
		"movemember: %w: entity %s cannot cross movement-blocking boundary from %v to %v",
		ErrBadPlacement, in.member, in.from, in.to)}
}

// stepTo reports ordinary placement refusals as a stopped walk. Capability
// and query failures remain errors, so callers cannot save a broken read as
// a successful shortened movement.
func (e *Encounter) stepTo(member *memberRecord, to spatial.Position) (executedAction, bool, error) {
	action, err := e.stepMember(member, to, false)
	if err != nil {
		var readErr *passageReadError
		if errors.As(err, &readErr) {
			return executedAction{}, false, err
		}
		if errors.Is(err, ErrBadPlacement) || errors.Is(err, ErrDoorShut) || errors.Is(err, ErrLocked) || errors.Is(err, ErrBodyInTheWay) {
			return executedAction{}, false, nil
		}
		return executedAction{}, false, err
	}
	return action, true, nil
}

// bodyInTheWay is the creature holding a Blocked cell when a creature is the
// only thing that blocks it: no field, door or prop among its blocking
// contributors. The first blocking member in the fold's order otherwise.
func bodyInTheWay(fact CellFact) (MemberID, bool) {
	var barrier MemberID
	for _, c := range fact.Contribs {
		if !c.Blocks {
			continue
		}
		if c.Kind != ContribMember {
			return "", false
		}
		if barrier == "" {
			barrier = MemberID(c.ID)
		}
	}

	return barrier, barrier != ""
}

// bodyRefusalError is a step stopped by a body (rpg-project#836, B6). It
// wraps [ErrBodyInTheWay]; its public sentence was decided when the step was
// refused, from what the mover saw then: the body's name when the mover sees
// it, "someone" when it does not, so a stop never confirms who stands where
// the mover cannot see.
type bodyRefusalError struct {
	barrier MemberID
	at      spatial.Position
	public  string
}

func (e *bodyRefusalError) Error() string {
	return fmt.Sprintf("cell %v is held by %s: %s", e.at, e.barrier, ErrBodyInTheWay)
}

func (e *bodyRefusalError) Unwrap() error { return ErrBodyInTheWay }

// bodyRefusal is the refusal of a step into a body's cell, its public
// sentence naming the body only to a mover who sees it now. A body with no
// name is called by its id. A failed read of the mover's view is told as
// "someone": the refusal stands either way, and a sentence is no place to
// guess at what was seen.
func (e *Encounter) bodyRefusal(mover, barrier MemberID, cell spatial.Position) error {
	who := "someone"
	if sees, err := e.currentlySees(mover, barrier); err == nil && sees {
		who = string(barrier)
		if m, ok := e.members[barrier]; ok && m.Name != "" {
			who = m.Name
		}
	}

	return &bodyRefusalError{barrier: barrier, at: cell, public: who + " stands in the way"}
}
