// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// announcerSeam is this package's real encounter.Announcer, bound to the live
// scope.enc a write verb is already operating on.
//
// A STRUCT HOLDING A *writeScope RATHER THAN A CLOSURE OVER ONE, for the reason
// strikerSeam's own doc gives one file over: encounter.LoadEncounter needs the
// capability to construct the very *encounter.Encounter this seam's own
// Announce method later receives as a parameter, so scope is allocated with its
// data (and later enc) fields set in the order openForWrite needs, and this
// seam only ever reads scope AT CALL TIME.
type announcerSeam struct {
	m     *Manager
	scope *writeScope
}

// compile-time proof the seam satisfies what it is handed to.
var _ encounter.Announcer = announcerSeam{}

// Announce turns one clock advance's boundaries into an interaction.
//
// This is the sentence the whole slice is about. The composition notices a turn
// boundary and cannot publish one — it holds no bus (ADR-0038), and the clock
// beneath it returns milestones as values and never publishes. This package
// holds no bus either. resolution does, so a boundary becomes a resolution: the
// whole cast is attached (R3), the crossings are published in the order they
// happened, everything is torn down (R5), and whoever changed comes back dirty.
//
// The effects that wait for this are scoped to a turn — dodging lapsing at
// its owner's next turn, disengaging and raging ending at theirs, and
// sneak-attack-used clearing. Death Saves are not boundary side effects: the
// session offers and executes them only through the explicit declaration verb.
//
// NEVER ADOPTS A NEW *encounter.Encounter, exactly as strikerSeam does not:
// enc is the SAME live object the composition is mid-verb over — often mid-
// drive-loop — and swapping it out from inside a call enc itself made would
// orphan that loop. The world resolution returns is read for its dirty sheets
// alone and otherwise discarded, which is sound for the same reason it is
// sound there: conditions live on SHEETS, not on the encounter's own
// story-and-position state.
//
// No cost. A boundary has no declaring actor and nothing to pay: time is what
// caused it. resolution's nil Cost is a free action, which is what this is.
func (a announcerSeam) Announce(
	ctx context.Context, enc *encounter.Encounter, crossed []encounter.Boundary,
) error {
	hearings := hearingsOf(crossed)
	for i, h := range hearings {
		paused, err := a.hear(ctx, enc, h, restOf(hearings[i+1:]))
		if err != nil {
			return err
		}
		// A HEARING THAT PAUSED holds its window ([boundaryLanding] posed
		// it, with the hearings after it as its rest) and the rest of its
		// own crossings, frozen in its pause: the encounter is told so, and
		// keeps an [encounter.PauseBoundary] until the window is answered
		// ([Manager.answerBoundary]). Answering nil here would drop the
		// hearing's own save.
		if paused {
			return fmt.Errorf("announce: %w", encounter.ErrAnnouncePaused)
		}
	}
	return nil
}

// hearing is one courier boundary an Announce call makes: the crossings and
// lapses up to and including one world round, which is heard after them
// ([resolution.BoundaryInput].WorldRound), or the crossings after the last
// round. A count an authored place held that ran out is not a lapse the
// courier hears: the place is closed ([Manager.closePlace]) before the
// hearing of its round.
type hearing struct {
	// boundaries are the encounter's own, in order, as a pause's story keeps
	// them.
	boundaries []encounter.Boundary
	crossings  []encounter.Boundary
	lapses     []resolution.Lapse
	places     []string
	worldRound bool
}

// hearingsOf cuts one Announce call's boundaries after each world round
// ([encounter.WorldRoundPassed]): the encounter sends each round's lapses
// just before it, so each hearing is "what crossed and lapsed, then the
// round". The crossings after the last round are a hearing of their own.
func hearingsOf(crossed []encounter.Boundary) []hearing {
	var out []hearing
	var h hearing
	for _, b := range crossed {
		h.boundaries = append(h.boundaries, b)
		switch {
		case b.Kind == encounter.WorldRoundPassed:
			h.worldRound = true
			out = append(out, h)
			h = hearing{}
		case b.Kind == encounter.StatusLapsed && b.Place != "":
			h.places = append(h.places, b.Place)
		case b.Kind == encounter.StatusLapsed:
			// A LAPSE IS NOT A CROSSING: resolution refuses an unknown kind
			// in Crossed, a refused verb is never saved, and the timer would
			// fire and fail again on every later raise.
			h.lapses = append(h.lapses, resolution.Lapse{
				Member: string(b.Subject), ApplicationID: b.Application, CountName: b.Count, Cause: b.Cause,
			})
		default:
			h.crossings = append(h.crossings, b)
		}
	}
	if len(h.boundaries) > 0 {
		out = append(out, h)
	}
	return out
}

// restOf is the encounter's boundaries of the hearings left, in order.
func restOf(hearings []hearing) []encounter.Boundary {
	var out []encounter.Boundary
	for _, h := range hearings {
		out = append(out, h.boundaries...)
	}
	return out
}

// hear is one hearing ([hearing]): the places whose count ran out are
// closed, and then, unless there is nothing to hear, the crossings, lapses
// and round are one courier boundary, landed on the encounter that crossed
// them. A round is heard only when a standing place has an occupant outside
// a fight ([roundHeard]); a hearing with no crossing, no lapse and no round
// to hear makes no call. paused is whether the hearing stopped on an offer.
func (a announcerSeam) hear(ctx context.Context, enc *encounter.Encounter, h hearing, rest []encounter.Boundary) (bool, error) {
	for _, place := range h.places {
		if err := a.m.closePlace(ctx, a.scope, place, resolution.PlaceCountRanOut); err != nil {
			return false, fmt.Errorf("announce: %w", err)
		}
	}
	// A ROUND ALONE, with nothing held at any place, has nobody to hear it:
	// asked before the roster is read, as most rounds are.
	if len(h.crossings) == 0 && len(h.lapses) == 0 && len(a.scope.data.Places) == 0 {
		return false, nil
	}
	roster, err := enc.Members()
	if err != nil {
		return false, fmt.Errorf("announce: %w", translate(err))
	}
	// Carry the live clock membership, including combatants whose first turn
	// has not arrived. Resolution owns granting their normal reaction budget.
	combatTurns, err := combatTurnsOf(enc, roster)
	if err != nil {
		return false, fmt.Errorf("announce: %w", err)
	}
	worldRound := h.worldRound && roundHeard(enc, a.scope.data, roster, combatTurns)
	if len(h.crossings) == 0 && len(h.lapses) == 0 && !worldRound {
		return false, nil
	}
	cast, passed, err := a.boundaryCastPassing(ctx, roster)
	if err != nil {
		return false, fmt.Errorf("announce: %w", err)
	}
	machine, err := resolution.NewBoundary(&resolution.BoundaryInput{
		Crossed: h.crossings, Lapses: h.lapses, CombatTurns: combatTurns, WorldRound: worldRound,
		// The session's dice, as a strike hands them: a status that asks its
		// holder for a save at each turn's end is rolled here. A failed die
		// comes back as the resolution's error, as it does for a strike; the
		// seam's kept error is not read.
		Roller: &diceSeam{roller: a.m.dice},
		// A held status's offer met here is answered for a creature nobody
		// plays, and pauses the boundary for a seated one ([seatChooser]).
		Chooser: a.m.statusChooser(a.scope),
	})
	if err != nil {
		return false, fmt.Errorf("announce: %w", err)
	}

	// THE VERB'S OWN ENCOUNTER, lent: resolution reads it rather than
	// loading a second one from its data (rpg-project#753, T12).
	// WHO THE BOUNDARY PASSED OVER is named to the courier ([reachOf]): a
	// reach through one is let go of and told to the host's log, never a
	// refusal of time passing.
	out, err := a.m.resolve(ctx, a.scope, resolutionAsk{
		Live:         enc,
		Participants: cast,
		Machine:      machine,
		NotHandedIn:  reachOf(holdersOf(nil, cast, placesOf(a.scope.data)), passed),
	})
	if err != nil {
		return false, fmt.Errorf("announce: %w", translateResolution(err))
	}
	a.m.logReachDropped("boundary", out.ReachDropped)

	// Landed on the encounter that crossed the boundary, which is mid-verb: no
	// adopt and no commit. A boundary has no causing unit, so whatever
	// concentration its effects tested or ended is told through the
	// encounter's own verb (ruling E6), each with the subject of the crossing
	// it belongs to ([boundaryConcentration]). The landing tells the boundary's
	// saves and endings after this record step.
	if _, err := a.m.land(ctx, a.scope, out, boundaryLanding(a.scope, enc, h.boundaries, rest, out)); err != nil {
		return false, err
	}
	return out.Posed != nil, nil
}

// roundHeard is whether a world round has anyone to hear it: a member
// outside a fight standing in a place that holds something. Nobody else
// can, so a round with no such occupant is not sent, and a long rest in an
// empty room makes no courier call per round.
//
// THE PREDICATE IS THE COURIER'S, copied: who hears a world round is
// resolution's [resolution.BoundaryInput].WorldRound (its
// boundaryMachine.hearWorldRound: every participant not in CombatTurns
// standing in a place the courier holds). This copy only spares the call
// when it would hear nothing; the day the courier widens who hears a
// round, this must widen with it or the round is never asked.
// TestPlacesPlayedSuite/TestARoundIsHeardOnlyWhenAPlaceHasAnOccupant pins
// it. (Sending every round instead costs a short rest in an empty room
// about four times as long, measured by TestAShortRestsCostWithAnOccupiedPlace.)
func roundHeard(enc *encounter.Encounter, data *SessionData, roster []encounter.Member, combatTurns map[string]int) bool {
	if len(data.Places) == 0 {
		return false
	}
	for _, member := range roster {
		if _, fighting := combatTurns[string(member.ID)]; fighting {
			continue
		}
		for _, place := range enc.PlacesAt(member.ID) {
			if len(data.Places[place]) > 0 {
				return true
			}
		}
	}
	return false
}

// combatTurnsOf is every member of roster on a fight's clock, with its
// round: the live clock membership a boundary names, combatants whose first
// turn has not arrived included.
func combatTurnsOf(enc *encounter.Encounter, roster []encounter.Member) (map[string]int, error) {
	combatTurns := make(map[string]int)
	for _, member := range roster {
		clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: member.ID})
		if err != nil {
			return nil, fmt.Errorf("clock: %w", translate(err))
		}
		if clock.Kind == encounter.ClockTurn {
			combatTurns[string(member.ID)] = clock.Round
		}
	}
	return combatTurns, nil
}

// boundaryLanding is the one landing of a boundary's output, paused or
// finished, on live (the encounter that crossed, for the announcer; nil
// for a resumed hearing, which lands as a verb): Record tells each
// crossing's subject its share of the concentration, and Window poses the
// hearing's pause, when there is one, as a boundary window that keeps the
// crossings.
func boundaryLanding(
	scope *writeScope, live *encounter.Encounter, crossed, rest []encounter.Boundary, out *resolution.Output,
) *landing {
	l := &landing{
		Live: live,
		Record: func(enc *encounter.Encounter, told concentration) error {
			for _, tell := range boundaryConcentration(crossed, told) {
				if err := tellConcentration(tell.actor)(enc, tell.told); err != nil {
					return err
				}
			}
			return nil
		},
	}
	if out.Posed != nil {
		pause := *out.Posed
		story := windowStory{Kind: storyBoundary, Crossed: append([]encounter.Boundary(nil), crossed...),
			Rest: append([]encounter.Boundary(nil), rest...)}
		l.Window = func(enc *encounter.Encounter) error {
			if _, err := openWindow(enc, scope, pause, story); err != nil && !errors.Is(err, errNoWindow) {
				return err
			}
			return nil
		}
	}
	return l
}

// tellEnded tells each removal through the encounter's own verb, the same
// status-ended entry a rest's ending is told as, to the same audience.
// [Manager.land] calls it after the record step and any saves, for a boundary
// as for any interaction. It tells nothing when nothing ended or when the run has closed: a
// landing whose own record step closed the run tells no ending after it, and
// the encounter refuses a telling once closed.
func tellEnded(enc *encounter.Encounter, ended []encounter.ActivationResult) error {
	ended = withoutBookkeeping(ended)
	if len(ended) == 0 {
		return nil
	}
	status, err := enc.Status()
	if err != nil {
		return err
	}
	if !status.Open {
		return nil
	}
	_, err = enc.TellEnded(&encounter.TellEndedInput{Ended: ended})
	return err
}

// concentrationTell is one actor's share of a boundary's concentration.
type concentrationTell struct {
	actor string
	told  concentration
}

// boundaryConcentration splits what a clock advance's boundaries tested and
// ended by whose it is. One advance can cross several boundaries — the end of
// A's turn and the start of B's — and a concentration lapsing at B's start is
// B's, not A's. Each crossing's subject is told the checks it saved and the
// breaks of its own concentration, in crossing order; anything held by a
// member no crossing names is told with that concentrator as actor. Within a
// share, resolution's order is kept.
func boundaryConcentration(crossed []encounter.Boundary, told concentration) []concentrationTell {
	if told.empty() {
		return nil
	}
	var order []string
	shares := map[string]*concentration{}
	share := func(actor string) *concentration {
		if c, ok := shares[actor]; ok {
			return c
		}
		order = append(order, actor)
		shares[actor] = &concentration{}
		return shares[actor]
	}
	for _, boundary := range crossed {
		share(string(boundary.Subject))
	}
	for _, check := range told.Checks {
		c := share(string(check.Save.Saver))
		c.Checks = append(c.Checks, check)
	}
	for _, broken := range told.Breaks {
		c := share(string(broken.Caster))
		c.Breaks = append(c.Breaks, broken)
	}
	var tells []concentrationTell
	for _, actor := range order {
		if c := shares[actor]; !c.empty() {
			tells = append(tells, concentrationTell{actor: actor, told: *c})
		}
	}
	return tells
}

// boundaryCast gathers everyone in the fight, and TOLERATES one holder it
// cannot hand in: a seated monster whose stat block the session no longer
// holds.
//
// R3 otherwise: everyone in, applicability is the effect's own predicate. A
// boundary is the case where that matters most — which member a turn belongs to
// is exactly the question each condition answers for itself, and deciding it out
// here would put a rule in the wiring.
//
// # Why this is not castFor
//
// castFor refuses a monster with no stat block, and that is right for a
// swing: a cast with a hole in it might be missing the very effect that
// would have changed the number. A clock advance is different — it is not
// anybody's declared action, it is TIME, and it happens to everyone at once.
// The sheetless monster is passed over and named to the courier
// ([announcerSeam.boundaryCastPassing], [reachOf]): a reach through it is let
// go of and told to the host's log ([Manager.logReachDropped]), never a
// refusal of time passing. Nothing is DELETED by the omission: saveDirty
// writes back only what resolution hands over.
//
// A player whose sheet the store cannot produce is refused (the store's own
// error). The guard is the verb's staging, not this: the boundary runs
// inside a write verb, and every write verb stages each seated player when
// it opens and refuses an absent one before any boundary is crossed
// (TestTheBoundaryPathRefuses proves the staging's refusal). This refusal
// is the backstop, failing closed should a boundary ever be cast without
// that staging; no test reaches it, as no verb does.
func (a announcerSeam) boundaryCast(
	ctx context.Context, roster []encounter.Member,
) ([]resolution.Participant, error) {
	cast, _, err := a.boundaryCastPassing(ctx, roster)
	return cast, err
}

// boundaryCastPassing is [announcerSeam.boundaryCast] with who it passed
// over, each with why ([resolution.NotHandedInNoSheet]): a character whose
// sheet is absent and a monster seated with no stat block. The boundary
// names them to the courier ([reachOf]) so a reach through one is let go
// of and told, never a refusal of the boundary.
func (a announcerSeam) boundaryCastPassing(
	ctx context.Context, roster []encounter.Member,
) ([]resolution.Participant, map[status.Origin]resolution.NotHandedInReason, error) {
	passed := map[status.Origin]resolution.NotHandedInReason{}
	npcs := map[string]*monster.Data{}
	for i := range a.scope.data.NPCs {
		npcs[a.scope.data.NPCs[i].ID] = &a.scope.data.NPCs[i]
	}

	cast := make([]resolution.Participant, 0, len(roster))
	for _, member := range roster {
		id := string(member.ID)
		if member.Kind == encounter.MemberKind(KindMonster) {
			sheet, ok := npcs[id]
			if !ok {
				// Content with no stored sheet contributes nothing, and is
				// named as passed over.
				passed[status.OriginOfMember(id)] = resolution.NotHandedInNoSheet
				continue
			}
			cast = append(cast, resolution.Participant{Monster: sheet})
			continue
		}

		if member.Kind == encounter.MemberKind(KindWorld) {
			continue // placed world NPC — no sheet, contributes nothing to the cast
		}

		data, err := a.m.sheetsFor(nil).load(ctx, "participant", id)
		if err != nil {
			return nil, nil, err
		}
		cast = append(cast, resolution.Participant{Character: data})
	}
	return cast, passed, nil
}
