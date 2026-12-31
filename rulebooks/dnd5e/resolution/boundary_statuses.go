// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	generic "github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// boundary_statuses.go is the boundaries' statuses path: each crossing, each
// lapse, a rest and a run's end raised at the statuses the participants hold,
// through the courier ([courier.hear]). The table is the plan's E:
//
//	TurnStarted   TurnStart at the subject, OtherTurnStart (whose) at every other,
//	              then OccupantTurnStart at each place the subject stands in
//	TurnEnded     TurnEnd at the subject, OtherTurnEnd (whose) at every other
//	combatStarted FightStart at the subject, then the start's givings at it:
//	              yet_to_act, and surprised when the start says so
//	CombatEnded   FightEnd at the subject, then LeftFight at it
//	leftFight     LeftFight at the subject
//	relocated     Relocated at the subject
//	a Lapse       Lapsed (count) at the statuses of its link, held by its member
//	a world round OccupantRound at each place, for each occupant outside a fight,
//	              after every lapse, sealed ([boundaryMachine.hearWorldRound])
//	a rest        ShortRest at the rester; or LongRest, then LongRestFinished,
//	              each carried before the next ([hearAtEntry], [LongRest])
//	a departure   RunEnd at the leaver ([hearAtEntry], from [endRunThenRead])
//
// A boundary's hearings pause as a strike's do: an offer heard at a
// crossing or a lapse that the boundary's chooser does not answer stops the
// boundary there ([PauseStatusOffer], [machineBoundaryStatus]), the
// crossings before it published and heard, and the resume hears the rest.
// A rest and a departure are entries, no machine, with no resumer: an offer
// heard there is passed over and told on [Output.Passed] ([PassedOffer]),
// never refused and never stranded. What ends is recorded by the courier
// and told on [BoundaryOutcome.Ended] (or the rest's and departure's Ended).

// boundaryPart is one round of hearings a crossing or a lapse raises, in
// the table's order: a turn's own and other hearings, the occupant turn
// start at the places its subject stands in, a plain subject, or a lapse.
type boundaryPart string

const (
	// partTurn is TurnStart or TurnEnd at the subject and its other at
	// every other holder, in cast order; its hearers are member ids.
	partTurn boundaryPart = "turn"
	// partOccupant is OccupantTurnStart at each place the subject starts
	// its turn in; its hearers are place ids.
	partOccupant boundaryPart = "occupant"
	// partPlain is a crossing's one subject at the subject alone.
	partPlain boundaryPart = "plain"
	// partLapse is Lapsed at each status of the lapse's link its member
	// holds; its hearers are status names.
	partLapse boundaryPart = "lapse"
	// partGive is a fight's start giving its subject what a start gives
	// ([startGivings]); its hearers are the ids of the statuses to give, so
	// a giving paused part-way resumes with the rest.
	partGive boundaryPart = "give"
	// partLeft is [status.LeftFight] at the subject alone: out of the fight
	// it was in, whether it left one that goes on or the fight ended.
	partLeft boundaryPart = "left"
)

// boundaryAt is where a boundary's hearings stopped: the crossing (or
// len(crossed)+i for lapse i), the part of it, and the hearers of that
// part still to hear, the one that paused heard already.
type boundaryAt struct {
	Crossing int          `json:"crossing"`
	Part     boundaryPart `json:"part"`
	Rest     []string     `json:"rest,omitempty"`
}

// boundaryPaused is a boundary's hearing stopped at an offer: the
// courier's pause and where the hearings stand.
type boundaryPaused struct {
	stop *courierPaused
	at   boundaryAt
}

// Error is the courier's pause's.
func (p *boundaryPaused) Error() string { return p.stop.Error() }

// Unwrap is the courier's pause.
func (p *boundaryPaused) Unwrap() error { return p.stop }

// partsOf is the parts crossing kind raises, in order.
func partsOf(kind encounter.BoundaryKind) []boundaryPart {
	switch kind {
	case encounter.TurnStarted:
		return []boundaryPart{partTurn, partOccupant}
	case encounter.TurnEnded:
		return []boundaryPart{partTurn}
	case combatStarted:
		return []boundaryPart{partPlain, partGive}
	case encounter.CombatEnded:
		return []boundaryPart{partPlain, partLeft}
	case leftFight:
		return []boundaryPart{partLeft}
	case relocated:
		return []boundaryPart{partPlain}
	}
	return nil
}

// startGivings is what a fight's start b gives its subject, by status id,
// in order (rpg-project#2066, #2069): yet_to_act to every member a fight
// starts for — formed with it, or joined under way, neither has taken a
// turn in it — and surprised to each the encounter says the start
// surprised ([encounter.Boundary.Surprised]; a joiner never is).
func startGivings(b encounter.Boundary) []string {
	ids := []string{string(refs.Statuses.YetToAct().ID)}
	if b.Surprised {
		ids = append(ids, string(refs.Statuses.Surprised().ID))
	}
	return ids
}

// giveAtStart gives the status id to the subject of the fight's start, as
// a fight's start gives it: by the subject itself (nobody gives a fight's
// start), from the status's own ref (no origin kind names a fight), under
// no link (neither counts rounds nor reaches anyone). It lands through the
// courier's one landing ([courier.giveOne]), so the rulebook may refuse it
// ([status.Holdable]); a status already held is given again as its Again
// says (both ignore a second giving).
//
// A subject the call was not handed is given nothing, as it hears nothing:
// a host passes over a creature with no sheet (a monster with no stat
// block, a world NPC), which has nowhere to hold a status, and time passing
// is never refused for it.
//
// Errors: the giving's (a pause as [courierPaused]).
func (m *boundaryMachine) giveAtStart(ctx context.Context, b encounter.Boundary, id string) error {
	c := m.cast.courier
	subject := string(b.Subject)
	if !slices.Contains(c.cast.order, subject) {
		return nil
	}
	ref := refs.Statuses.YetToAct()
	if id == string(refs.Statuses.Surprised().ID) {
		ref = refs.Statuses.Surprised()
	}
	from := sourced{Holder: subject, Status: id, From: status.OriginOfRef(ref)}
	_, err := c.giveOne(ctx, from, status.Apply{Status: id, To: subject}, courierEvent{Holder: subject})
	return err
}

// plainSubject is the one subject a crossing of kind raises at its
// subject ([partPlain]).
func plainSubject(kind encounter.BoundaryKind) generic.Subject {
	switch kind {
	case combatStarted:
		return status.FightStart
	case encounter.CombatEnded:
		return status.FightEnd
	}
	return status.Relocated
}

// hearCrossing raises crossing i at the statuses the participants hold,
// per the table above, from part from on; rest, when resumed, is the
// hearers of part from still to hear. A call with no courier hears
// nothing. An offer nobody answers stops it ([boundaryPaused]).
//
// Errors: the pause; whatever hearing returns, naming the crossing.
func (m *boundaryMachine) hearCrossing(ctx context.Context, i, from int, rest []string, resumed bool) error {
	c := m.cast.courier
	if c == nil {
		return nil
	}
	b := m.crossed[i]
	subject := string(b.Subject)
	parts := partsOf(b.Kind)
	for p := from; p < len(parts); p++ {
		part := parts[p]
		hearers := rest
		if p != from || !resumed {
			hearers = m.hearersOf(ctx, part, subject)
			if part == partGive {
				hearers = startGivings(b)
			}
		}
		for k, who := range hearers {
			err := m.hearOne(ctx, part, b, who)
			var stop *courierPaused
			if errors.As(err, &stop) {
				return &boundaryPaused{stop: stop, at: boundaryAt{Crossing: i, Part: part, Rest: hearers[k+1:]}}
			}
			if err != nil {
				return fmt.Errorf("%s for %q: %w", b.Kind, subject, err)
			}
		}
	}
	return nil
}

// hearersOf is who hears part of subject's crossing, read as the part
// begins: every participant for a turn (only holders hear, checked as
// each hears), the places subject stands in for its turn start, subject
// alone for a plain subject.
func (m *boundaryMachine) hearersOf(ctx context.Context, part boundaryPart, subject string) []string {
	c := m.cast.courier
	switch part {
	case partTurn:
		return slices.Clone(c.cast.order)
	case partOccupant:
		live := liveOf(ctx)
		if live == nil || len(c.places.order) == 0 {
			return nil
		}
		return c.heldPlaces(live.PlacesAt(encounter.MemberID(subject)))
	}
	return []string{subject}
}

// hearOne raises part of crossing b at who: own or other turn at a
// member, OccupantTurnStart at a place (the subject its occupant, an
// offer answered by the door's chooser, or with none by the courier's
// default, as a step's is), or the plain
// subject. Only holders hear anything.
//
// Errors: the hearing's (a pause as [courierPaused]).
func (m *boundaryMachine) hearOne(ctx context.Context, part boundaryPart, b encounter.Boundary, who string) error {
	c := m.cast.courier
	if part == partGive {
		return m.giveAtStart(ctx, b, who)
	}
	if len(c.heldBy(who)) == 0 {
		return nil
	}
	subject := string(b.Subject)
	switch part {
	case partTurn:
		own, other := status.TurnStart, status.OtherTurnStart
		if b.Kind == encounter.TurnEnded {
			own, other = status.TurnEnd, status.OtherTurnEnd
		}
		said := other
		if who == subject {
			said = own
		}
		e, err := statusTurnEvent(c.cast, said, subject, who)
		if err != nil {
			return err
		}
		_, err = c.hear(ctx, courierEvent{Holder: who, Event: e})
		return err
	case partOccupant:
		prev := c.chooser
		c.chooser = m.chooser
		_, err := c.hear(ctx, c.occupantEvent(who, status.OccupantTurnStart, subject, nil))
		c.chooser = prev
		if err != nil && !errors.As(err, new(*courierPaused)) {
			return fmt.Errorf("place %q: %w", who, err)
		}
		return err
	}
	said := plainSubject(b.Kind)
	if part == partLeft {
		said = status.LeftFight
	}
	_, err := c.hear(ctx, courierEvent{Holder: who, Event: generic.Event{Subject: said, Facts: generic.Facts{}}})
	return err
}

// hearPlain raises subject, with no facts, at holder alone, sealed: an
// entry that is no machine cannot pause ([hearAtEntry]).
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
// otherwise. rest, when resumed, is the names still to hear. An offer
// nobody answers stops it ([boundaryPaused]).
//
// Errors: the pause; whatever hearing returns, naming the lapse.
func (m *boundaryMachine) hearLapse(ctx context.Context, i int, rest []string, resumed bool) error {
	c := m.cast.courier
	if c == nil {
		return nil
	}
	l := m.lapses[i]
	names := rest
	if !resumed {
		names = nil
		for _, st := range c.heldBy(l.Member) {
			if st.Link == l.ApplicationID && !slices.Contains(names, st.Name) {
				names = append(names, st.Name)
			}
		}
	}
	e := generic.Event{Subject: status.Lapsed, Facts: generic.Facts{
		status.FacetCount:  generic.Value(l.CountName),
		status.FacetHalved: pick(l.Cause != "", status.Yes, status.No),
	}}
	for k, name := range names {
		_, err := c.fireBack(ctx, heldSource{Holder: l.Member, Status: name, Link: l.ApplicationID}, e, nil)
		var stop *courierPaused
		if errors.As(err, &stop) {
			return &boundaryPaused{stop: stop, at: boundaryAt{Crossing: len(m.crossed) + i, Part: partLapse, Rest: names[k+1:]}}
		}
		if err != nil {
			return fmt.Errorf("lapse %q of %q for %q: %w", l.CountName, l.ApplicationID, l.Member, err)
		}
	}
	return nil
}

// hearWorldRound raises [status.OccupantRound] at every place the courier
// holds, in the order held, for each participant standing in it who is not
// on a fight's clock (CombatTurns), in cast order: a round of the world
// passing outside a fight ([BoundaryInput.WorldRound]). It runs after the
// round's lapses, so a place's once-a-round marker whose count ran out is
// gone and the place gives it again. The hearings are sealed: an offer met
// in them is passed over ([PassedCannotPause]), never a pause. A call with
// no courier, no live world or no place hears nothing.
//
// Errors: whatever hearing returns, naming the place and occupant.
func (m *boundaryMachine) hearWorldRound(ctx context.Context) error {
	c := m.cast.courier
	if c == nil || len(c.places.order) == 0 {
		return nil
	}
	live := liveOf(ctx)
	if live == nil {
		return nil
	}
	inside := roundOccupants(live, c.cast.order, m.combatTurns, c.isPlace)
	for _, place := range slices.Clone(c.places.order) {
		for _, who := range inside[place] {
			if len(c.heldBy(place)) == 0 {
				break
			}
			if _, err := c.sealedHear(ctx, c.occupantEvent(place, status.OccupantRound, who, nil)); err != nil {
				return fmt.Errorf("a world round at place %q for %q: %w", place, who, err)
			}
		}
	}
	return nil
}

// WorldRoundHeardInput is what [WorldRoundHeard] reads: the same live
// world, places, members and fight clocks a [BoundaryInput] with WorldRound
// would carry.
type WorldRoundHeardInput struct {
	// Live is the host's encounter, which says what place each member
	// stands in.
	Live LiveWorld
	// Places is every place the call would be handed, with what each holds.
	Places []Place
	// Members is every member the call would be handed.
	Members []string
	// CombatTurns names the members on a fight's clock, as
	// [BoundaryInput.CombatTurns] does.
	CombatTurns map[string]int
}

// WorldRoundHeard says whether a world round outside a fight has anyone
// to hear it ([BoundaryInput.WorldRound]): a member not on a fight's clock
// standing in a place that holds something. It is the rule the boundary
// itself hears a round by ([roundOccupants]), asked before a cast is
// built, so a host sends no boundary for a round nobody hears (a long rest
// in an empty room makes no call per round). A nil input or no live world
// hears nothing.
func WorldRoundHeard(in *WorldRoundHeardInput) bool {
	if in == nil || in.Live == nil {
		return false
	}
	holding := make(map[string]bool, len(in.Places))
	for _, p := range in.Places {
		if len(p.Statuses) > 0 {
			holding[p.ID] = true
		}
	}
	return len(roundOccupants(in.Live, in.Members, in.CombatTurns, func(place string) bool { return holding[place] })) > 0
}

// roundOccupants is, by place, each of members standing in it who is not
// on a fight's clock (combatTurns), in members' order: who hears a world
// round at each place isPlace admits. It is the one rule a world round is
// heard by ([WorldRoundHeard], [boundaryMachine.hearWorldRound]).
func roundOccupants(live LiveWorld, members []string, combatTurns map[string]int, isPlace func(string) bool) map[string][]string {
	inside := map[string][]string{}
	for _, who := range members {
		if _, fighting := combatTurns[who]; fighting {
			continue
		}
		for _, place := range live.PlacesAt(encounter.MemberID(who)) {
			if isPlace(place) {
				inside[place] = append(inside[place], who)
			}
		}
	}
	return inside
}

// hearAtEntry raises subject ([status.ShortRest], [status.LongRest],
// [status.LongRestFinished] or [status.RunEnd]) at holder's statuses for an
// entry that is not a machine, and writes what changed back to the sheets,
// so the entry's own snapshot of holder carries it. What ended is the courier's ([courier.endedResults]). A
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
