// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/gamectx"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// status_move_occupants.go is the occupant events (rpg-project#1932, A3): a
// place hears a creature cross into it, out of it, and start its turn in
// it, with the creature as the part [status.PartOccupant], so a step the
// place's status carries reaches the creature with To "occupant".
//
//   - [status.Left] then [status.Entered], at the end of a walk's step on
//     the statuses path, once the step lands: Left at each place the step's
//     from cell is in and its to cell is not, then Entered at each place
//     the to cell is in and the from cell is not, each in id order, with
//     [status.FacetForced] Yes for a forced step. An offer nobody answers
//     pauses the step there as [PauseStatusOffer]; the resume answers it
//     and goes on with the crossings after it, then lands the step.
//   - [status.OccupantTurnStart] at a turn's start, after the subject's own
//     TurnStart: each place the subject stands in hears it. A boundary
//     cannot pause, so an offer is passed over and told ([PassedOffer]).
//
// Which places hold a cell is the encounter's answer, asked of the run the
// interaction is lent ([LiveWorld.PlacesAtCell], [LiveWorld.PlacesAt]); a
// place the courier does not hold for (none handed in, or a legacy area)
// hears nothing, and a call with no run raises none.

// machineMovementOccupant is a walk's step paused at an offer a place's
// occupant event gave.
const machineMovementOccupant = "movement.status_occupant"

func init() {
	resumers[machineMovementOccupant] = resumeMovementOccupant
}

// liveOf is the run this interaction is lent, or nil when it has none.
func liveOf(ctx context.Context) LiveWorld {
	view, ok := gamectx.CastOf(ctx)
	if !ok {
		return nil
	}
	cv, ok := view.(*castView)
	if !ok || isNil(cv.run) {
		return nil
	}
	return cv.run
}

// crossing is one occupant event a step raises: the place, and whether
// the occupant entered or left it.
type crossing struct {
	Place   string `json:"place"`
	Subject string `json:"subject"`
}

// stepCrossings is the occupant events a step from→to raises at the places
// c holds for: Left at each the step leaves, then Entered at each it
// enters, each in id order. None without a run or a place.
func stepCrossings(live LiveWorld, c *courier, from, to spatial.Position) []crossing {
	if live == nil || c == nil || len(c.places.order) == 0 {
		return nil
	}
	before, after := c.heldPlaces(live.PlacesAtCell(from)), c.heldPlaces(live.PlacesAtCell(to))
	var out []crossing
	for _, id := range before {
		if !slices.Contains(after, id) {
			out = append(out, crossing{Place: id, Subject: string(status.Left)})
		}
	}
	for _, id := range after {
		if !slices.Contains(before, id) {
			out = append(out, crossing{Place: id, Subject: string(status.Entered)})
		}
	}
	return out
}

// heldPlaces is ids less any the courier does not hold for, sorted.
func (c *courier) heldPlaces(ids []string) []string {
	var out []string
	for _, id := range ids {
		if c.isPlace(id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// occupantEvent is subject heard at place with occupant as its part.
func (c *courier) occupantEvent(place string, subject generic.Subject, occupant string, facts generic.Facts) courierEvent {
	if facts == nil {
		facts = generic.Facts{}
	}
	return courierEvent{Holder: place, Parts: map[string][]string{status.PartOccupant: {occupant}},
		Event: generic.Event{Subject: subject, Facts: facts, Numbers: statusHolderNumbers(c.cast, place)}}
}

// hearOccupantTurnStart raises OccupantTurnStart at each place whose
// subject starts its turn in, sealed: an offer is passed over.
//
// Errors: whatever hearing returns.
func hearOccupantTurnStart(ctx context.Context, c *courier, subject string) error {
	live := liveOf(ctx)
	if live == nil || len(c.places.order) == 0 {
		return nil
	}
	for _, place := range c.heldPlaces(live.PlacesAt(encounter.MemberID(subject))) {
		if len(c.heldBy(place)) == 0 {
			continue
		}
		if _, err := c.sealedHear(ctx, c.occupantEvent(place, status.OccupantTurnStart, subject, nil)); err != nil {
			return fmt.Errorf("place %q: %w", place, err)
		}
	}
	return nil
}

// occupantChooser answers an offer an occupant event gave: the door's
// chooser when it has one, and with none the offer is taken, as for a
// creature nobody plays (decision Q5).
type occupantChooser struct{ door StatusChooser }

// Choose answers ask through the door's chooser, or takes it.
func (o occupantChooser) Choose(ctx context.Context, ask Ask) (Answer, bool) {
	if o.door == nil {
		return Take(""), true
	}
	return o.door.Choose(ctx, ask)
}

// forcedFacts is the occupant event's facts for a step forced or not.
func forcedFacts(forced bool) generic.Facts {
	return generic.Facts{status.FacetForced: pick(forced, status.Yes, status.No)}
}

// land is the step's end once its reactions are done: the occupant events
// it raises when the step lands in this call (none when an ask stopped
// it, E8), then its outcome.
//
// Errors: a hearing's; a pause that cannot be written.
func (st *statusMove) land(ctx context.Context) (Step, error) {
	if len(st.asked) > 0 || st.stepAsked {
		return Done{Outcome: st.outcome()}, nil
	}
	m := st.m
	if st.crossings == nil {
		st.crossings = stepCrossings(liveOf(ctx), m.cast.courier, m.in.From, m.in.To)
	}
	err := st.cross(ctx)
	var paused *courierPaused
	if errors.As(err, &paused) {
		return st.freezeCrossing(paused)
	}
	if err != nil {
		return nil, err
	}
	return Done{Outcome: st.outcome()}, nil
}

// cross hears each crossing from st.crossed on, the mover as occupant.
// An offer nobody answers stops it there, the crossing heard, with the
// courier's pause as its error.
//
// Errors: the pause ([courierPaused]); a hearing's, naming the crossing.
func (st *statusMove) cross(ctx context.Context) error {
	m := st.m
	c := m.cast.courier
	mover := string(m.in.Mover)
	for st.crossed < len(st.crossings) {
		cr := st.crossings[st.crossed]
		st.crossed++
		if len(c.heldBy(cr.Place)) == 0 {
			continue
		}
		prev := c.chooser
		c.chooser = occupantChooser{door: m.in.Chooser}
		_, err := c.hear(ctx, c.occupantEvent(cr.Place, generic.Subject(cr.Subject), mover, forcedFacts(st.forced)))
		c.chooser = prev
		var paused *courierPaused
		if errors.As(err, &paused) {
			return err
		}
		if err != nil {
			return fmt.Errorf("%s %s place %q: %w", mover, cr.Subject, cr.Place, err)
		}
	}
	return nil
}

// frozenMovementOccupant is a step stopped at an offer an occupant event
// gave: the step, whether it was forced and whether a reaction was
// prevented, the crossings and how far they were heard, the offer's price,
// and the courier stopped at it. The reactions that settled before were
// told with the pause.
type frozenMovementOccupant struct {
	Mover     string           `json:"mover"`
	MoverKind string           `json:"mover_kind,omitempty"`
	From      spatial.Position `json:"from"`
	To        spatial.Position `json:"to"`
	Forced    bool             `json:"forced,omitempty"`
	Prevented bool             `json:"prevented,omitempty"`
	Crossings []crossing       `json:"crossings"`
	Crossed   int              `json:"crossed"`
	Cost      *Cost            `json:"cost,omitempty"`
	Courier   *frozenCourier   `json:"courier"`
}

// freezeCrossing pauses the step at paused as a [PauseStatusOffer]: the
// step has not landed, and what settled before (its reactions) is told
// with the pause.
//
// Errors: a courier or state that cannot be written ([ErrBadFrozen]).
func (st *statusMove) freezeCrossing(paused *courierPaused) (Step, error) {
	m := st.m
	f, err := m.cast.courier.freeze(paused)
	if err != nil {
		return nil, err
	}
	raw, err := writeFrozen(machineMovementOccupant, PauseStatusOffer, frozenMovementOccupant{
		Mover: string(m.in.Mover), MoverKind: m.in.MoverKind, From: m.in.From, To: m.in.To,
		Forced: st.forced, Prevented: st.prevented,
		Crossings: st.crossings, Crossed: st.crossed, Cost: paused.cost, Courier: f,
	})
	if err != nil {
		return nil, err
	}
	settled := st.outcome()
	settled.From, settled.To = spatial.Position{}, spatial.Position{}
	var told Outcome
	if len(settled.Reactions) > 0 {
		told = settled
	}
	return Pause{Kind: PauseStatusOffer, Ask: paused.ask, Cost: paused.cost, Frozen: raw, settled: told}, nil
}

// resumeMovementOccupant answers an offer an occupant event gave. The
// frozen price must be the pause's.
//
// Errors: a blob this build cannot read, or a price that is not the
// pause's ([ErrBadFrozen]).
func resumeMovementOccupant(h frozenHeader, in *ResumeInput) (Machine, error) {
	var f frozenMovementOccupant
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if err := samePrice(f.Cost, in.Pause.Cost); err != nil {
		return nil, err
	}
	if f.Mover == "" || f.Courier == nil || f.Crossed < 1 || f.Crossed > len(f.Crossings) {
		return nil, fmt.Errorf("%w: invalid occupant event on the statuses path", ErrBadFrozen)
	}
	return &statusOccupant{frozen: f, answer: in.Answer, roller: in.Roller, chooser: in.Chooser}, nil
}

// statusOccupant finishes a step paused at an occupant event's offer: a
// yes pays its price at the door, the answer is fired back at the offering
// status, the crossings after it are heard, and the step lands.
type statusOccupant struct {
	frozen  frozenMovementOccupant
	answer  Answer
	roller  dice.Roller
	chooser StatusChooser
}

// doorShape is the statuses path: the pause was made there.
func (o *statusOccupant) doorShape() doorShape { return shapeStatuses }

// Start takes the frozen offer up again.
//
// Errors: a cast holding no statuses ([ErrBadFrozen]).
func (o *statusOccupant) Start(_ context.Context, cast *Participants) (Step, error) {
	if cast.courier == nil {
		return nil, fmt.Errorf("%w: an occupant event paused on the statuses path resumed over a cast holding none", ErrBadFrozen)
	}
	f := o.frozen
	m := &movementMachine{in: &MovementInput{
		Mover: encounter.MemberID(f.Mover), MoverKind: f.MoverKind, From: f.From, To: f.To,
		Roller: o.roller, Chooser: o.chooser,
	}, cast: cast}
	st := &statusMove{m: m, forced: f.Forced, prevented: f.Prevented, crossings: f.Crossings, crossed: f.Crossed,
		chooser: &reactionChooser{attacks: map[string]combatActions.Definition{}}}
	cast.courier.useRoller(o.roller)
	return Gather{
		name: fmt.Sprintf("%s answers what %s's crossing offered", f.Mover, f.Crossings[f.Crossed-1].Place),
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			if o.answer.Taken() {
				if err := payAtTheDoor(ctx, f.Cost, cast); err != nil {
					return nil, err
				}
			}
			c := cast.courier
			c.chooser = occupantChooser{door: o.chooser}
			_, err := c.resume(ctx, f.Courier, o.answer)
			c.chooser = nil
			var paused *courierPaused
			if errors.As(err, &paused) {
				return st.freezeCrossing(paused)
			}
			if err != nil {
				return nil, err
			}
			return st.land(ctx)
		},
	}, nil
}
