// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// pose_boundary_status.go is a boundary on the statuses path paused at a
// status's offer, the strike's way ([machineStrikeStatus]): an offer met at
// a crossing's hearing or a lapse's that the boundary's chooser does not
// answer stops the boundary, which freezes the crossings and lapses, where
// the hearings stand ([boundaryAt]) and the courier, and returns a [Pause]
// of kind [PauseStatusOffer]. What settled before the pause (the crossings
// published, what ended, the turn-end saves rolled) is told with the pause
// as a [BoundaryOutcome]; the resume pays a yes at the door, carries the
// courier on with the answer, hears the hearers after the one that paused,
// and goes on with the crossings and lapses after it. Nothing before the
// pause is published or heard again.

// machineBoundaryStatus is a boundary on the statuses path frozen at a
// status's offer.
const machineBoundaryStatus = "boundary.status_offer"

// init registers the resumer. The file is named to sort after pause.go,
// whose init makes the table: a package's files are initialised in name
// order.
func init() {
	resumers[machineBoundaryStatus] = resumeBoundaryStatus
}

// frozenBoundary is a boundary stopped at an offer: its crossings, lapses,
// whether it is a world round, and fight turns, where its hearings stand, the turn's price of a yes,
// and the courier stopped at the offer.
type frozenBoundary struct {
	Crossed     []encounter.Boundary `json:"crossed,omitempty"`
	Lapses      []Lapse              `json:"lapses,omitempty"`
	CombatTurns map[string]int       `json:"combat_turns,omitempty"`
	WorldRound  bool                 `json:"world_round,omitempty"`
	At          boundaryAt           `json:"at"`
	Cost        *Cost                `json:"cost,omitempty"`
	Courier     *frozenCourier       `json:"courier"`
}

// boundaryResumed is what a resumed boundary goes on from: the frozen
// half and the answer.
type boundaryResumed struct {
	frozen frozenBoundary
	answer Answer
}

// pose freezes the boundary when err is a hearing stopped at an offer
// ([boundaryPaused]), and returns every other error as it is.
//
// Errors: err; a courier or state that cannot be written ([ErrBadFrozen]).
func (m *boundaryMachine) pose(err error) (Step, error) {
	var p *boundaryPaused
	if !errors.As(err, &p) {
		return nil, err
	}
	f, err := m.cast.courier.freeze(p.stop)
	if err != nil {
		return nil, err
	}
	raw, err := writeFrozen(machineBoundaryStatus, p.stop.kind, frozenBoundary{
		Crossed: m.crossed, Lapses: m.lapses, CombatTurns: m.combatTurns, WorldRound: m.worldRound, At: p.at, Cost: p.stop.cost, Courier: f,
	})
	if err != nil {
		return nil, err
	}
	settled := BoundaryOutcome{
		Announced: min(p.at.Crossing+1, len(m.crossed)) - m.announced,
	}
	return Pause{Kind: p.stop.kind, Ask: p.stop.ask, Cost: p.stop.cost, Frozen: raw, settled: settled}, nil
}

// resumeBoundaryStatus rebuilds a boundary frozen at a status's offer. The
// frozen price must be the pause's.
//
// Errors: a state that cannot be read, a place in it that names no
// crossing's or lapse's part, no courier, or a frozen price that is not
// the pause's ([ErrBadFrozen]).
func resumeBoundaryStatus(h frozenHeader, in *ResumeInput) (Machine, error) {
	var f frozenBoundary
	if err := decodeState(h, &f); err != nil {
		return nil, err
	}
	if err := samePrice(f.Cost, in.Pause.Cost); err != nil {
		return nil, err
	}
	if f.Courier == nil {
		return nil, fmt.Errorf("%w: a boundary frozen with no courier", ErrBadFrozen)
	}
	at := f.At.Crossing
	switch {
	case at >= 0 && at < len(f.Crossed):
		if !slices.Contains(partsOf(f.Crossed[at].Kind), f.At.Part) {
			return nil, fmt.Errorf("%w: a boundary paused at %q of a %s", ErrBadFrozen, f.At.Part, f.Crossed[at].Kind)
		}
	case at >= len(f.Crossed) && at < len(f.Crossed)+len(f.Lapses):
		if f.At.Part != partLapse {
			return nil, fmt.Errorf("%w: a boundary paused at %q of a lapse", ErrBadFrozen, f.At.Part)
		}
	default:
		return nil, fmt.Errorf("%w: a boundary paused at %d of %d crossings and %d lapses",
			ErrBadFrozen, at, len(f.Crossed), len(f.Lapses))
	}
	return &boundaryMachine{
		crossed: f.Crossed, lapses: f.Lapses, combatTurns: f.CombatTurns, worldRound: f.WorldRound, roller: in.Roller, chooser: in.Chooser,
		resumed: &boundaryResumed{frozen: f, answer: in.Answer}, announced: min(at+1, len(f.Crossed)),
	}, nil
}

// resume goes on from the pause: a yes that lands pays its price at the
// door ([payIfLands]), the
// courier carries the answer on, and the hearings go on from the hearer
// after the one that paused.
//
// Errors: a cast holding no statuses ([ErrBadFrozen]).
func (m *boundaryMachine) resume(cast *Participants) (Step, error) {
	if cast.courier == nil {
		return nil, fmt.Errorf("%w: a boundary paused on the statuses path resumed over a cast holding none", ErrBadFrozen)
	}
	r := m.resumed
	f := r.frozen
	return Gather{name: "boundary, resumed", run: func(ctx context.Context, bus events.EventBus) (Step, error) {
		if err := payIfLands(ctx, f.Cost, f.Courier, r.answer, cast); err != nil {
			return nil, err
		}
		c := cast.courier
		c.chooser = m.chooser
		_, err := c.resume(ctx, f.Courier, r.answer)
		var stop *courierPaused
		if errors.As(err, &stop) {
			return m.pose(&boundaryPaused{stop: stop, at: f.At})
		}
		if err != nil {
			return nil, err
		}
		i := f.At.Crossing
		if i >= len(m.crossed) {
			return m.lapseHeard(ctx, i-len(m.crossed), f.At.Rest, true)
		}
		return m.heard(ctx, i, slices.Index(partsOf(m.crossed[i].Kind), f.At.Part), f.At.Rest, true)
	}}, nil
}
