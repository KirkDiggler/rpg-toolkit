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

	roster, err := enc.Members()
	if err != nil {
		return fmt.Errorf("announce: %w", translate(err))
	}

	cast, passed, err := a.boundaryCastPassing(ctx, roster)
	if err != nil {
		return fmt.Errorf("announce: %w", err)
	}

	// Carry the live clock membership, including combatants whose first turn
	// has not arrived. Resolution owns granting their normal reaction budget.
	combatTurns := make(map[string]int)
	for _, member := range roster {
		clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: member.ID})
		if err != nil {
			return fmt.Errorf("announce clock: %w", translate(err))
		}
		if clock.Kind == encounter.ClockTurn {
			combatTurns[string(member.ID)] = clock.Round
		}
	}
	// A LAPSE IS NOT A CROSSING: resolution refuses an unknown kind in
	// Crossed, a refused verb is never saved, and the timer would fire and
	// fail again on every later raise. Lapses go in their own list.
	var crossings []encounter.Boundary
	var lapses []resolution.Lapse
	for _, b := range crossed {
		if b.Kind == encounter.StatusLapsed {
			lapses = append(lapses, resolution.Lapse{
				Member: string(b.Subject), ApplicationID: b.Application, CountName: b.Count, Cause: b.Cause,
			})
			continue
		}
		crossings = append(crossings, b)
	}
	machine, err := resolution.NewBoundary(&resolution.BoundaryInput{
		Crossed: crossings, Lapses: lapses, CombatTurns: combatTurns,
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
		return fmt.Errorf("announce: %w", err)
	}

	// THE VERB'S OWN ENCOUNTER, lent: resolution reads it rather than
	// loading a second one from its data (rpg-project#753, T12).
	lent := enc
	// WHO THE BOUNDARY PASSED OVER is named to the courier ([reachOf]): a
	// reach through one is let go of and told to the host's log, never a
	// refusal of time passing.
	out, err := a.m.resolve(ctx, a.scope, resolutionAsk{
		Live:         lent,
		Participants: cast,
		Machine:      machine,
		NotHandedIn:  reachOf(holdersOf(nil, cast, placesOf(a.scope.data)), passed),
	})
	if err != nil {
		return fmt.Errorf("announce: %w", translateResolution(err))
	}
	a.m.logReachDropped("boundary", out.ReachDropped)

	// Landed on the encounter that crossed the boundary, which is mid-verb: no
	// adopt and no commit. A boundary has no causing unit, so whatever
	// concentration its effects tested or ended is told through the
	// encounter's own verb (ruling E6), each with the subject of the crossing
	// it belongs to ([boundaryConcentration]). The landing tells the boundary's
	// saves and endings after this record step.
	if _, err := a.m.land(ctx, a.scope, out, boundaryLanding(a.scope, enc, crossed, out)); err != nil {
		return err
	}
	// A HEARING THAT PAUSED holds its window ([boundaryLanding] posed it) and
	// the rest of the crossings it was handed, frozen in its pause: the
	// encounter is told so, and keeps an [encounter.PauseBoundary] until the
	// window is answered ([Manager.answerBoundary]). Answering nil here would
	// drop the hearing's own save.
	if out.Posed != nil {
		return fmt.Errorf("announce: %w", encounter.ErrAnnouncePaused)
	}
	return nil
}

// boundaryLanding is the one landing of a boundary's output, paused or
// finished, on live (the encounter that crossed, for the announcer; nil
// for a resumed hearing, which lands as a verb): Record tells each
// crossing's subject its share of the concentration, and Window poses the
// hearing's pause, when there is one, as a boundary window that keeps the
// crossings.
func boundaryLanding(scope *writeScope, live *encounter.Encounter, crossed []encounter.Boundary, out *resolution.Output) *landing {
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
		story := windowStory{Kind: storyBoundary, Crossed: append([]encounter.Boundary(nil), crossed...)}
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
// condition-removed entry a rest's ending is told as, to the same audience.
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

// boundaryCast gathers everyone in the fight, and TOLERATES a member the
// repository does not hold.
//
// R3 otherwise: everyone in, applicability is the effect's own predicate. A
// boundary is the case where that matters most — which member a turn belongs to
// is exactly the question each condition answers for itself, and deciding it out
// here would put a rule in the wiring.
//
// # Why this is not castFor
//
// castFor refuses a character the repository cannot produce, and that is right
// for a swing: a cast with a hole in it might be missing the very effect that
// would have changed the number. A clock advance is different in a way that
// matters — it is not anybody's declared action, it is TIME, and it happens to
// everyone at once. Refusing it would freeze the whole fight for every member
// because one character's sheet is missing.
//
// The stack already made that call and pinned it:
// TestUnreadableCharacterBlocksAttackAndMoveButNotEndTurn says an unreadable
// character blocks Attack and Move — there is nothing to compile a swing
// from — while EndTurn, "governed by the clock alone", stays available. Failing
// the announcement would quietly retract that.
//
// What it costs is honest and worth stating: an absent character's turn-scoped
// conditions do not expire on this boundary. That is a real gap, and it is
// bounded by the fact that the same character can neither attack nor move —
// they are already not participating. Nothing is DELETED by the omission:
// saveDirty writes back only what resolution hands over, so a sheet that never
// went in cannot come out empty.
//
// ONLY ErrNoCharacter is tolerated. A repository that fails some other way — or
// reports success with no data (ErrBadRepository) — is a broken repository
// rather than an absent member, and that still fails the verb rather than
// quietly shrinking the cast.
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
			if errors.Is(err, ErrNoCharacter) {
				passed[status.OriginOfMember(id)] = resolution.NotHandedInNoSheet
				continue
			}
			return nil, nil, err
		}
		cast = append(cast, resolution.Participant{Character: data})
	}
	return cast, passed, nil
}
