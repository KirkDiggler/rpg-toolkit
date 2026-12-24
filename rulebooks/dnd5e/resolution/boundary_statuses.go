// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// boundary_statuses.go is the boundaries' statuses path: each crossing, each
// lapse, a rest and a run's end raised at the statuses the participants hold,
// through the courier ([courier.hear]). The table is the plan's E:
//
//	TurnStarted   TurnStart at the subject, OtherTurnStart (whose) at every other
//	TurnEnded     TurnEnd at the subject, OtherTurnEnd (whose) at every other
//	combatStarted FightStart at the subject
//	CombatEnded   FightEnd at the subject
//	relocated     Relocated at the subject
//	a Lapse       Lapsed (count) at the statuses of its link, held by its member
//	a rest        ShortRest / LongRest at the rester ([hearAtEntry])
//	a departure   RunEnd at the leaver ([hearAtEntry], from [endRunThenRead])
//
// None of these hearings can pause: no boundary, rest or departure has a
// resumer, so an offer heard at one is refused by name ([ErrStepNotHere])
// rather than stranded. What ends is recorded by the courier and told on
// [BoundaryOutcome.Ended] (or the rest's and departure's Ended).

// doorShapeFor is the boundary's door shape for cast, decided per call until
// the legacy path is deleted: on the statuses path when anyone in cast holds a
// status, on the legacy path otherwise. The one-flip guard ([requireShape])
// still refuses a cast that carries both systems, in either direction.
func (m *boundaryMachine) doorShapeFor(cast *Participants) doorShape {
	if castHoldsStatuses(cast) {
		return shapeStatuses
	}
	return shapeLegacy
}

// castHoldsStatuses says whether anyone in cast holds a status.
func castHoldsStatuses(cast *Participants) bool {
	if cast == nil || cast.courier == nil {
		return false
	}
	for _, id := range cast.order {
		if len(cast.courier.heldBy(id)) > 0 {
			return true
		}
	}
	return false
}

// hearCrossing raises crossing b at the statuses the participants hold, per
// the table above. A call with no courier hears nothing.
//
// Errors: whatever hearing returns, naming the crossing.
func (m *boundaryMachine) hearCrossing(ctx context.Context, b encounter.Boundary) error {
	c := m.cast.courier
	if c == nil {
		return nil
	}
	subject := string(b.Subject)
	var err error
	switch b.Kind {
	case encounter.TurnStarted:
		err = hearTurn(ctx, c, status.TurnStart, status.OtherTurnStart, subject)
	case encounter.TurnEnded:
		err = hearTurn(ctx, c, status.TurnEnd, status.OtherTurnEnd, subject)
	case combatStarted:
		err = hearPlain(ctx, c, subject, status.FightStart)
	case encounter.CombatEnded:
		err = hearPlain(ctx, c, subject, status.FightEnd)
	case relocated:
		err = hearPlain(ctx, c, subject, status.Relocated)
	}
	if err != nil {
		return fmt.Errorf("%s for %q: %w", b.Kind, subject, err)
	}
	return nil
}

// hearTurn raises own at whose, then other (with whose) at every other
// participant, in cast order. Only holders hear anything.
func hearTurn(ctx context.Context, c *courier, own, other generic.Subject, whose string) error {
	for _, id := range c.cast.order {
		if len(c.heldBy(id)) == 0 {
			continue
		}
		subject := other
		if id == whose {
			subject = own
		}
		e, err := statusTurnEvent(c.cast, subject, whose, id)
		if err != nil {
			return err
		}
		if _, err := c.sealedHear(ctx, courierEvent{Holder: id, Event: e}); err != nil {
			return err
		}
	}
	return nil
}

// hearPlain raises subject, with no facts, at holder alone.
func hearPlain(ctx context.Context, c *courier, holder string, subject generic.Subject) error {
	if len(c.heldBy(holder)) == 0 {
		return nil
	}
	e := generic.Event{Subject: subject, Facts: generic.Facts{}}
	_, err := c.sealedHear(ctx, courierEvent{Holder: holder, Event: e})
	return err
}

// hearLapse fires [status.Lapsed], with count l.CountName, at each status
// l.Member holds under the link l.ApplicationID, one by one, found again by
// its name and link before it hears (a status an earlier one ended hears
// nothing). Nobody else hears it, and a link nobody holds hears nothing: the
// count's status is gone. halved is yes when l.Cause is set, the host's echo
// of a halving that took the count to nothing ([courier.count]), and no
// otherwise.
//
// Errors: whatever hearing returns, naming the lapse.
func (m *boundaryMachine) hearLapse(ctx context.Context, l Lapse) error {
	c := m.cast.courier
	if c == nil {
		return nil
	}
	var names []string
	for _, st := range c.heldBy(l.Member) {
		if st.Link == l.ApplicationID && !slices.Contains(names, st.Name) {
			names = append(names, st.Name)
		}
	}
	e := generic.Event{Subject: status.Lapsed, Facts: generic.Facts{
		status.FacetCount:  generic.Value(l.CountName),
		status.FacetHalved: pick(l.Cause != "", status.Yes, status.No),
	}}
	c.sealed++
	defer func() { c.sealed-- }()
	for _, name := range names {
		if _, err := c.fireBack(ctx, heldSource{Holder: l.Member, Status: name, Link: l.ApplicationID}, e, nil); err != nil {
			return fmt.Errorf("lapse %q of %q for %q: %w", l.CountName, l.ApplicationID, l.Member, err)
		}
	}
	return nil
}

// requireRestShape is the one-flip guard for an entry that is not a machine
// (a rest, a departure): a cast where anyone holds a status is on the
// statuses path, and then nobody may carry a condition blob
// ([ErrLegacyHeld]). A cast holding no statuses stays on the legacy path. It
// runs before anything is spent.
//
// Errors: [ErrLegacyHeld], and a sheet whose blobs cannot be read.
func requireRestShape(cast *Participants) error {
	if !castHoldsStatuses(cast) {
		return nil
	}
	return requireShape(cast, shapeStatuses)
}

// hearAtEntry raises subject ([status.ShortRest], [status.LongRest] or
// [status.RunEnd]) at holder's statuses for an entry that is not a machine,
// and writes what changed back to the sheets, so the entry's own snapshot of
// holder carries it. What ended is the courier's ([courier.endedResults]). A
// call with no courier hears nothing.
//
// Errors: whatever hearing returns, naming the subject and holder; a status
// that cannot be saved.
func hearAtEntry(ctx context.Context, cast *Participants, holder string, subject generic.Subject) error {
	if cast.courier == nil {
		return nil
	}
	if err := hearPlain(ctx, cast.courier, holder, subject); err != nil {
		return fmt.Errorf("resolution: %s for %q: %w", subject, holder, err)
	}
	return cast.courier.writeBack(cast)
}

// boundaryNoRoller is the courier's roller in a boundary given none: a save a
// held status asks at a crossing is refused, never rolled with hidden
// randomness, as the legacy turn-end check refuses it.
type boundaryNoRoller struct{}

// Roll refuses, naming the boundary.
func (boundaryNoRoller) Roll(_ context.Context, size int) (int, error) {
	return 0, fmt.Errorf("%w: a held status asks a d%d at a boundary and the boundary was given no roller", ErrNoRoller, size)
}

// RollN refuses, naming the boundary.
func (boundaryNoRoller) RollN(_ context.Context, count, size int) ([]int, error) {
	return nil, fmt.Errorf("%w: a held status asks %dd%d at a boundary and the boundary was given no roller",
		ErrNoRoller, count, size)
}
