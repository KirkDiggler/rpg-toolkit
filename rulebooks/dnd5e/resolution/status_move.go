// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/contributions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// status_move.go is one step of a walk on the statuses path (courier plan
// R12). The movement chain is not published or folded here; the step is
// raised at the statuses the participants hold:
//
//  1. Can, asked of the mover with what "move": a status that says the
//     mover cannot move refuses a chosen step by name ([ErrCannotMove]). A
//     forced step is not the mover's own movement and is not refused.
//  2. For each participant whose reach (5 feet, one cell) the step leaves
//     — the mover was in it and will not be — who is not down and is
//     readied for the free reactions, in id order: the mover hears
//     LeavingReach with that creature as attacker. A Stop among its answers
//     (disengaging) means the step provokes nothing from that creature.
//  3. Otherwise that creature hears LeftReach with the mover as target and
//     whether it sees the mover (left out when unknown). The opportunity
//     attack's Offer costs the turn's reaction; the door's chooser is the
//     step's [ReactionAttacks]: a swing takes it (the reaction is paid on
//     the yes), no swing declines it (nothing is paid), and an ask pauses
//     it as [PauseOpportunity] in the world before the step (E8), the
//     others going on. The yes's MakeAttack is the reactor's swing at the
//     mover with the attack [ReactionAttacks] names, run inside this
//     interaction as an opportunity attack.
//
// A creature whose sight of the mover is unknown hears nothing: its
// opportunity attack depends on that fact (law 9), and an unknown sight is
// not guessed. A forced step provokes nothing and raises neither event.
//
//  4. Once the step lands, the places it leaves and enters hear Left and
//     Entered (status_move_occupants.go), a forced step's with FacetForced Yes.

// machineMovementStatus is a player asked for an opportunity attack on the
// statuses path.
const machineMovementStatus = "movement.status_opportunity"

func init() {
	resumers[machineMovementStatus] = resumeMovementStatus
}

// ErrCannotMove is a chosen step refused because a status the mover holds
// says it cannot move. The message names the mover and each such status.
var ErrCannotMove = errors.New("resolution: the mover cannot move")

// opportunityAttackStatus is the rulebook's opportunity attack, which every
// combatant holds ([status.FreeReactions]).
var opportunityAttackStatus = status.FreeReactions()[0].ID

// perCallShape marks the step as running on the call's path
// ([callOnStatuses]).
func (m *movementMachine) perCallShape() {}

// onStatuses says whether this step runs on the statuses path: a call on
// that path, and a step not resumed from a legacy pause, which finishes on
// the legacy path it froze on.
func (m *movementMachine) onStatuses(cast *Participants) bool {
	return callShape(cast) == shapeStatuses && m.resumed == nil && !m.answered && !m.stepAsked
}

// statusMove is one step's state on the statuses path.
type statusMove struct {
	m         *movementMachine
	reactors  []string
	next      int
	prevented bool
	reactions []ReactionOutcome
	asked     []Pause
	// swings are the MakeAttacks the hearing in hand asked for.
	swings []pendingSwing
	// chooser is the door's chooser over [MovementInput.Reactions].
	chooser *reactionChooser
	// stepAsked records that the step asked a player before a swing of it
	// paused: the resumed step still reports no step (E8).
	stepAsked bool
	// forced is whether the step is forced ([MovementInput.ForcedBy]).
	forced bool
	// crossings are the occupant events the step raises once it lands, and
	// crossed how many have been heard (status_move_occupants.go).
	crossings []crossing
	crossed   int
}

// pendingSwing is one MakeAttack carried: the reactor, the creature it
// strikes, and the status that made it.
type pendingSwing struct {
	reactor, target string
	by              heldSource
}

// reactionChooser answers the opportunity attack's offer from the step's
// [ReactionAttacks]: a swing takes it, no swing declines it, an ask will not
// answer now. Any other offer made during the step is taken, the default
// chooser of a creature nobody plays (decision Q5). It keeps the attack
// each reactor named, for its swing.
type reactionChooser struct {
	reactions ReactionAttacks
	attacks   map[string]combatActions.Definition
}

// Choose answers ask.
func (r *reactionChooser) Choose(_ context.Context, ask Ask) (Answer, bool) {
	if !ask.Offer.Ref.Equals(status.RefOf(opportunityAttackStatus)) {
		return Take(""), true
	}
	definition, answer := r.reactions.AttackFor(ask.Audience)
	switch answer {
	case ReactionSwing:
		r.attacks[ask.Audience] = definition
		return Take(""), true
	case ReactionAsk:
		r.attacks[ask.Audience] = definition
		return Answer{}, false
	}
	return Decline(), true
}

// statusStart is Start on the statuses path: the Can question, then the
// step's reactors, one hearing each.
//
// Errors: [ErrCannotMove]; the Can question's ([ErrStatusCannotAnswer]).
func (m *movementMachine) statusStart(_ context.Context, cast *Participants) (Step, error) {
	m.cast = cast
	if m.in.ForcedBy == nil {
		if err := cannotMove(cast, string(m.in.Mover)); err != nil {
			return nil, err
		}
	}
	st := &statusMove{m: m, forced: m.in.ForcedBy != nil,
		chooser: &reactionChooser{reactions: m.in.Reactions, attacks: map[string]combatActions.Definition{}}}
	m.cast.courier.useRoller(m.in.Roller)
	return Gather{
		name: fmt.Sprintf("move %s from (%v,%v) to (%v,%v), heard",
			m.in.Mover, m.in.From.X, m.in.From.Y, m.in.To.X, m.in.To.Y),
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			if m.in.ForcedBy != nil {
				st.prevented = true
				return st.land(ctx)
			}
			reactors, err := leftReachOf(ctx, cast, string(m.in.Mover), m.in.From, m.in.To)
			if err != nil {
				return nil, err
			}
			st.reactors = reactors
			return st.react(ctx)
		},
	}, nil
}

// cannotMove refuses holder's own movement when a status it holds answers
// Can for "move" with a Cannot naming it, naming every such status.
//
// Errors: [ErrCannotMove]; the question's.
func cannotMove(cast *Participants, holder string) error {
	said, err := cast.courier.ask(courierEvent{Holder: holder, Event: generic.Event{
		Subject: status.Can, Facts: generic.Facts{status.FacetWhat: status.CanMove},
	}})
	if err != nil {
		return err
	}
	var by []string
	for _, s := range said {
		if c, ok := s.Do.(status.Cannot); ok && slices.Contains(c.What, status.CanMove) && !slices.Contains(by, s.Status) {
			by = append(by, s.Status)
		}
	}
	if len(by) > 0 {
		return fmt.Errorf("%w: %q holds %s", ErrCannotMove, holder, strings.Join(by, ", "))
	}
	return nil
}

// leftReachOf is every participant but mover, in id order, whose reach the
// step from→to leaves (mover within one cell of it before, beyond after),
// who is on the map, not down, and readied for the free reactions.
//
// Errors: no installed room ([ErrBadWorld]); a participant whose sheet
// cannot be read.
func leftReachOf(ctx context.Context, cast *Participants, mover string, from, to spatial.Position) ([]string, error) {
	room, err := gamectx.RequireRoom(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: movement: %w", ErrBadWorld, err)
	}
	grid := room.GetGrid()
	ready := refs.Conditions.OpportunityAttack().String()
	var out []string
	for _, id := range cast.order {
		if id == mover {
			continue
		}
		at, placed := room.GetEntityPosition(id)
		if !placed || grid.Distance(at, from) > combat.DefaultMeleeReach || grid.Distance(at, to) <= combat.DefaultMeleeReach {
			continue
		}
		entity, err := cast.entity(id)
		if err != nil {
			return nil, err
		}
		if member, ok := entity.(combat.Member); ok && combat.IsDown(member) {
			continue
		}
		if !gamectx.IsReactionReady(ctx, id, ready) {
			continue
		}
		out = append(out, id)
	}
	slices.Sort(out)
	return out, nil
}

// react raises the step at each reactor left, from st.next, and swings what
// it takes; with none left it is done.
//
// Errors: a hearing's; a pause that cannot be written.
func (st *statusMove) react(ctx context.Context) (Step, error) {
	m := st.m
	c := m.cast.courier
	mover := string(m.in.Mover)
	for st.next < len(st.reactors) {
		reactor := st.reactors[st.next]
		st.next++
		parts := map[string][]string{"attacker": {reactor}, "target": {mover}}

		leaving, err := statusLeavingReachEvent(m.cast, mover, reactor)
		if err != nil {
			return nil, err
		}
		c.chooser = st.chooser
		h, err := c.hear(ctx, courierEvent{Holder: mover, Event: leaving, Parts: parts})
		if err != nil {
			return nil, err
		}
		if answersStop(h.Answers) {
			st.prevented = true
			continue
		}

		sees, err := reactorSight(ctx, reactor, mover)
		if err != nil {
			return nil, err
		}
		left, err := statusLeftReachEvent(m.cast, mover, reactor, sees)
		if err != nil {
			return nil, err
		}
		st.swings = nil
		c.chooser = st.chooser
		c.makeAttack = st.carryAttack
		_, err = c.hear(ctx, courierEvent{Holder: reactor, Event: left, Parts: parts})
		c.makeAttack = nil
		var paused *courierPaused
		switch {
		case errors.As(err, &paused):
			pause, err := st.ask(paused)
			if err != nil {
				return nil, err
			}
			st.asked = append(st.asked, pause)
			continue
		case err != nil && errors.Is(err, ErrStatusCannotAnswer) && !sightKnown(sees):
			// The reactor cannot say whether it sees the mover; nothing it
			// holds that needs to know is offered (law 9), and it hears
			// nothing.
			continue
		case err != nil:
			return nil, err
		}
		if len(st.swings) > 0 {
			return st.swing(st.swings, thenReact), nil
		}
	}
	return st.land(ctx)
}

// answersStop says whether answers hold a Stop.
func answersStop(answers []sourced) bool {
	for _, a := range answers {
		if _, ok := a.Do.(status.Stop); ok {
			return true
		}
	}
	return false
}

// reactorSight is whether reactor sees mover, as the installed visibility says;
// unknown when it cannot say.
//
// Errors: no installed visibility ([ErrBadWorld]).
func reactorSight(ctx context.Context, reactor, mover string) (contributions.Fact[bool], error) {
	sight, ok := gamectx.Visibility(ctx)
	if !ok {
		return contributions.Fact[bool]{}, fmt.Errorf("%w: movement: no visibility installed", ErrBadWorld)
	}
	if visible, known := sight.SeesWithin(reactor, mover, math.MaxInt); known {
		return contributions.Known(visible), nil
	}
	return contributions.Unknown[bool](), nil
}

// carryAttack is the courier's makeAttack hook while a reactor hears
// LeftReach: the swing is kept, to run once the hearing ends.
//
// Errors: a MakeAttack that is not a melee opportunity attack, which this
// door cannot carry ([ErrStepNotHere]).
func (st *statusMove) carryAttack(_ context.Context, from heldSource, step status.MakeAttack, to string) ([]sourced, error) {
	if step.Reach != status.Melee || !step.Opportunity {
		return nil, fmt.Errorf("%w: %s's %s makes an attack a step cannot carry (reach %q, opportunity %t)",
			ErrStepNotHere, from.Holder, from.Status, step.Reach, step.Opportunity)
	}
	st.swings = append(st.swings, pendingSwing{reactor: from.Holder, target: to, by: from})
	return nil, nil
}

// swing runs each of swings, in order, as an opportunity attack inside this
// interaction, then goes on with then. An offer made during a swing is the
// door's chooser's ([MovementInput.Chooser]); with none it is taken
// (decision Q5). One it does not answer pauses the step inside the swing
// ([statusMove.freezeSwing]).
func (st *statusMove) swing(swings []pendingSwing, then swingThen) Step {
	one := swings[0]
	return st.swingWith(st.strikeOf(one), swings, then)
}

// strikeOf is one's swing, fresh, as an opportunity attack.
func (st *statusMove) strikeOf(one pendingSwing) Machine {
	var chooser StatusChooser = takeEveryOffer{}
	if st.m.in.Chooser != nil {
		chooser = st.m.in.Chooser
	}
	return NewStrike(&StrikeInput{
		AttackerID: one.reactor, TargetID: one.target, Definition: st.chooser.attacks[one.reactor],
		Opportunity: true, Chooser: chooser, Roller: st.m.in.Roller,
	})
}

// swingWith runs machine as swings[0]'s swing, then the rest of swings,
// then then.
func (st *statusMove) swingWith(machine Machine, swings []pendingSwing, then swingThen) Step {
	one := swings[0]
	definition := st.chooser.attacks[one.reactor]
	return Request{
		name:    fmt.Sprintf("%s reacts to %s", one.reactor, one.target),
		machine: machine,
		onPause: func(_ context.Context, pause Pause) (Step, error) {
			return st.freezeSwing(swings, then, pause)
		},
		next: func(ctx context.Context, out Outcome) (Step, error) {
			struck, ok := out.(StrikeOutcome)
			if !ok {
				return nil, fmt.Errorf("%w: reaction by %q produced %T, not a strike", ErrBadMovement, one.reactor, out)
			}
			st.reactions = append(st.reactions, st.reactionOf(one, definition, struck))
			if len(swings) > 1 {
				return st.swing(swings[1:], then), nil
			}
			return st.then(ctx, then)
		},
	}
}

// reactionOf is one swing as the outcome reports it.
func (st *statusMove) reactionOf(one pendingSwing, definition combatActions.Definition, struck StrikeOutcome) ReactionOutcome {
	return ReactionOutcome{
		AttackRef: definition.Ref, AttackName: definition.Name, DamageType: movementDamageType(definition),
		ReactorID:     one.reactor,
		ConditionRef:  status.RefOf(one.by.Status).String(),
		ConditionName: st.m.cast.courier.titleOf(one.by),
		Against:       one.target,
		Struck:        struck,
	}
}

// outcome is the step's result: an ask stops the step (E8), so with one
// standing it reports no step.
func (st *statusMove) outcome() MovementOutcome {
	m := st.m
	out := MovementOutcome{
		Mover: string(m.in.Mover), From: m.in.From, To: m.in.To,
		OAPrevented: st.prevented, Reactions: st.reactions, Asked: st.asked,
	}
	if len(st.asked) > 0 || st.stepAsked {
		out.From, out.To = spatial.Position{}, spatial.Position{}
	}
	return out
}

// frozenMovementStatus is a player asked for an opportunity attack on the
// statuses path: the step, the attack the player named, the turn's price
// of a yes, and the courier stopped at the offer.
type frozenMovementStatus struct {
	Mover      string                   `json:"mover"`
	MoverKind  string                   `json:"mover_kind,omitempty"`
	From       spatial.Position         `json:"from"`
	To         spatial.Position         `json:"to"`
	Reactor    string                   `json:"reactor"`
	Definition combatActions.Definition `json:"definition"`
	Cost       *Cost                    `json:"cost,omitempty"`
	Courier    *frozenCourier           `json:"courier"`
}

// ask freezes the offer paused as a [PauseOpportunity], and clears the
// courier's stack of hearings so the step goes on with the next reactor.
//
// Errors: a courier or state that cannot be written ([ErrBadFrozen]).
func (st *statusMove) ask(paused *courierPaused) (Pause, error) {
	m := st.m
	c := m.cast.courier
	f, err := c.freeze(paused)
	c.frames = c.frames[:0]
	if err != nil {
		return Pause{}, err
	}
	frozen, err := writeFrozen(machineMovementStatus, PauseOpportunity, frozenMovementStatus{
		Mover: string(m.in.Mover), MoverKind: m.in.MoverKind, From: m.in.From, To: m.in.To,
		Reactor: paused.chooser, Definition: st.chooser.attacks[paused.chooser].Clone(),
		Cost: paused.cost, Courier: f,
	})
	if err != nil {
		return Pause{}, err
	}
	return Pause{Kind: PauseOpportunity, Ask: paused.ask, Cost: paused.cost, Frozen: frozen}, nil
}

// resumeMovementStatus answers a player asked for an opportunity attack on
// the statuses path, in the world as it stood before the step. The frozen
// price must be the pause's.
//
// Errors: a blob this build cannot read, or a price that is not the
// pause's ([ErrBadFrozen]).
func resumeMovementStatus(h frozenHeader, in *ResumeInput) (Machine, error) {
	var f frozenMovementStatus
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if err := samePrice(f.Cost, in.Pause.Cost); err != nil {
		return nil, err
	}
	if f.Mover == "" || f.Reactor == "" || f.Courier == nil {
		return nil, fmt.Errorf("%w: invalid opportunity on the statuses path", ErrBadFrozen)
	}
	return &statusOpportunity{frozen: f, answer: in.Answer, roller: in.Roller, chooser: in.Chooser}, nil
}

// statusOpportunity finishes an asked opportunity attack on the statuses
// path: a yes pays the turn's price at the door, the answer is fired back
// at the offering status, and the swing it makes runs; then the step.
type statusOpportunity struct {
	frozen  frozenMovementStatus
	answer  Answer
	roller  dice.Roller
	chooser StatusChooser
}

// doorShape is the statuses path: the pause was made there.
func (o *statusOpportunity) doorShape() doorShape { return shapeStatuses }

// Start takes the frozen offer up again.
//
// Errors: a cast holding no statuses ([ErrBadFrozen]).
func (o *statusOpportunity) Start(_ context.Context, cast *Participants) (Step, error) {
	if cast.courier == nil {
		return nil, fmt.Errorf("%w: an opportunity asked on the statuses path resumed over a cast holding none", ErrBadFrozen)
	}
	f := o.frozen
	m := &movementMachine{
		in: &MovementInput{
			Mover: encounter.MemberID(f.Mover), MoverKind: f.MoverKind, From: f.From, To: f.To,
			Reactions: storedReactionAttacks{f.Reactor: {Definition: f.Definition, Answer: ReactionSwing}},
			Roller:    o.roller,
		},
		cast: cast,
	}
	m.in.Chooser = o.chooser
	st := &statusMove{m: m, chooser: &reactionChooser{
		reactions: m.in.Reactions, attacks: map[string]combatActions.Definition{f.Reactor: f.Definition},
	}}
	return Gather{
		name: fmt.Sprintf("%s answers the opportunity on %s", f.Reactor, f.Mover),
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			if o.answer.Taken() {
				if err := payAtTheDoor(ctx, f.Cost, cast); err != nil {
					return nil, err
				}
			}
			c := cast.courier
			c.chooser = st.chooser
			c.makeAttack = st.carryAttack
			_, err := c.resume(ctx, f.Courier, o.answer)
			c.makeAttack = nil
			if err != nil {
				return nil, err
			}
			if len(st.swings) > 0 {
				return st.swing(st.swings, thenDone), nil
			}
			return st.land(ctx)
		},
	}, nil
}

// sightKnown says whether f is known.
func sightKnown(f contributions.Fact[bool]) bool {
	_, ok := f.Get()
	return ok
}
