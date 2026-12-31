// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"

	"github.com/KirkDiggler/rpg-toolkit/dice"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
)

// BoundaryInput names the temporal boundaries one clock advance crossed.
//
// Data at the seam (R2), and the composition's own [encounter.Boundary] rather
// than a copy of it: this package already takes that module's EncounterData
// whole, and a second shape for the same three fields would be one more place
// for the two to disagree.
type BoundaryInput struct {
	// Crossed is the boundaries, in the causal order the composition crossed
	// them. Required and non-empty — see [NewBoundary].
	Crossed []encounter.Boundary
	// CombatTurns names the participants currently on a fight clock and its round.
	// The caller supplies clock facts; this interaction initializes cold sheets
	// and refreshes an existing economy only at its owner's TurnStarted boundary.
	// A TurnStarted for a character holding an economy with no round here is
	// a host that did not seed the turn, and is refused ([ErrBadBoundary]).
	CombatTurns map[string]int
	// Lapses are the applications whose rounds are up, as the session's timers
	// name them. They are published after every crossing. May be the only
	// content of the boundary — see [NewBoundary].
	Lapses []Lapse
	// Roller rolls the saving throws a turn's end asks for. OPTIONAL, as the
	// machines that roll carry their own ([ContestInput.Roller],
	// [StrikeInput.Roller]): a boundary nobody asks anything of never rolls, so
	// [NewBoundary] does not require one. A turn's end where a held status DOES
	// ask for a save, given no roller, is refused with [ErrNoRoller] naming the
	// saver, never rolled with hidden randomness.
	Roller dice.Roller
	// Chooser answers a held status's offer met at a crossing or a lapse
	// without pausing, as a strike's does ([StrikeInput.Chooser]). Nil
	// answers as for any offer ([courier.defaultAnswer]): a monster takes
	// it and a hero's pauses the boundary ([PauseStatusOffer]), an offer an
	// occupant event gave included. Read only on the statuses path.
	Chooser StatusChooser
	// WorldRound marks this boundary as one round of the world passing
	// outside a fight. After every crossing and every Lapse (the round's
	// counts lapse FIRST, so a once-a-round marker whose count ran out lets
	// the round in), [status.OccupantRound] is raised at every place the
	// courier holds, for every participant standing in it who is not in
	// CombatTurns, places in the order held and occupants in cast order. It
	// cannot pause: an offer met there is passed over and told on
	// [Output.Passed] ([PassedCannotPause]), as at a rest. May be the only
	// content of the boundary — see [NewBoundary].
	WorldRound bool
}

// Lapse is one count whose rounds are up, as the session names it by holder,
// application and count name. A count nobody holds anymore ends nothing.
// A blank CountName and Cause announce the giving's own count expiring normally.
type Lapse struct {
	Member        string
	ApplicationID string
	// CountName identifies a named count; empty means the giving's own count.
	CountName string
	// Cause echoes the cause of a scale that left no rounds, or is empty
	// when the count ran out on its own.
	Cause string
}

// BoundaryOutcome is what a boundary interaction produced.
//
// Thin, on purpose: a boundary's real output is the DIRTY SHEETS that come
// back on [Output], because everything a boundary does happens inside a
// condition deciding its own turn is over. Announced is here so a caller can
// tell "the interaction ran and published four things" from "the interaction
// ran and published nothing", which is otherwise invisible on a verb that
// changes no hit points and spends no economy.
//
// What a sheet cannot say is WHAT ended, so Ended does: the statuses an author
// declared that ended on someone during this boundary. A short rest says the
// same of what it ended, in the same shape, through the same naming.
type BoundaryOutcome struct {
	// Announced is how many boundaries were published on the bus.
	Announced int
	// Ended are the statuses an author declared (held as a linked condition)
	// that ended on someone during this boundary — rounds up, a fight their
	// holder is in starting or ending, their holder's next turn starting, their
	// holder relocated — each a removal named by the status's own name, once per
	// holder, with the reason it ended. Empty when none did.
	//
	// A condition of the rules that lasts a turn by its own rule (dodging,
	// disengaging, reckless attack, a sneak attack spent, and the like) ends at a
	// boundary every turn and is not here: nobody gave it to its holder by name.
	// A concentration's end is on [Output.ConcentrationBreaks], and what came
	// off with it is not repeated here.
	//
	// On the statuses path every held status that ended in the boundary is
	// here too, once, with the reason its ending gave (raging "expired" on
	// its count's lapse, guiding bolt "emptied"), and not on [Output.Ended].
	Ended []encounter.ActivationResult
	// Saved is every save a held status asked and the courier rolled at a
	// crossing of this boundary, once each and in roll order. [Output.Saved] is empty
	// for a boundary.
	Saved []SaveToTell
	// Given is every status a held status's step gave during this boundary
	// (a status that gives another as it ends, a place that gives its
	// occupant one at a turn start), told as [appliedStatuses] tells a
	// door's: its ref and title, its holder, its address, its giver, and a
	// deepening ([ImposedEffect.Deepened]). A copy a giving replaced is
	// told just ahead of it. A giving stopped before it landed and the
	// rules' bookkeeping are not here ([givenRecord.untold]).
	// [Output.Given] is empty for a boundary, as it is for Ended. Empty is
	// the ordinary case.
	Given []ImposedEffect
}

func (BoundaryOutcome) isOutcome() {}

// NewBoundary returns the machine that publishes one clock advance's
// boundaries.
//
// Effects subscribed to those topics receive them on the interaction's bus, so a
// condition scoped to a turn — dodging, disengaging, raging, reckless attack,
// sneak-attack-used, a death save waiting on its owner's turn — gets its
// chance to expire, tick, or fire, and comes back dirty.
//
// # A boundary is an interaction, and that is the whole shape
//
// The composition NOTICES the boundary; it cannot publish one, because it
// holds no bus (ADR-0038) and the leaf below it *"returns its results as
// values, and never publishes to a bus"*. This package is the only place a bus
// exists. So the composition hands the boundary out through its Announcer
// capability, its host turns that into a call here, and the attached subscribers receive
// it — which is the same journey a swing already makes, with time as the
// declaring actor instead of a player.
//
// # No new step kind
//
// A crossing is "do this on the bus and hand me the next step", which is what
// [Gather] already does for the contest's imposition. Adding a Step case
// against one more example is the mistake [ADR-0007] exists to remember.
//
// It does move the tally this package's own doc keeps, and that is recorded
// rather than left for someone to rediscover — see "The bus-effect tally".
//
// # It says which authored statuses ended
//
// What a sheet cannot say is what came off it, so [BoundaryOutcome.Ended] does,
// for the statuses that lapsed: rounds up, a fight starting or ending, a
// holder's next turn, a relocation. The courier records each ending as it
// happens and tells it ([courier.endedResults]).
//
// # Refuses an empty set
//
// An advance that crossed nothing and lapsed nothing is not an interaction, and running one would
// load every sheet, attach every effect, publish nothing and hand back a clean
// world — an expensive way to do nothing, and a resolution in the registration
// list that no boundary explains. The composition already declines to announce
// an empty set; this refuses one for the same reason from the other side. A
// lapse with a blank member or application is refused too.
func NewBoundary(in *BoundaryInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if len(in.Crossed) == 0 && len(in.Lapses) == 0 && !in.WorldRound {
		return nil, fmt.Errorf("%w: no boundaries, lapses or world round to announce", ErrBadBoundary)
	}
	for i, l := range in.Lapses {
		if strings.TrimSpace(l.Member) == "" || strings.TrimSpace(l.ApplicationID) == "" {
			return nil, fmt.Errorf("%w: lapse %d needs a member and an application", ErrBadBoundary, i)
		}
	}
	for i, b := range in.Crossed {
		if b.Subject == "" {
			return nil, fmt.Errorf("%w: boundary %d has no subject", ErrBadBoundary, i)
		}
		if _, ok := boundaryTopics[b.Kind]; !ok {
			return nil, fmt.Errorf("%w: boundary %d has unknown kind %q", ErrBadBoundary, i, b.Kind)
		}
	}
	crossed := make([]encounter.Boundary, len(in.Crossed))
	copy(crossed, in.Crossed)
	return &boundaryMachine{
		crossed: crossed, lapses: slices.Clone(in.Lapses), combatTurns: maps.Clone(in.CombatTurns), roller: in.Roller,
		chooser: in.Chooser, worldRound: in.WorldRound,
	}, nil
}

// boundaryTopics is the whole map from a crossing to what it publishes.
//
// A SEALED LOOKUP rather than a switch with a default, so a boundary kind this
// build does not know is refused by [NewBoundary] at the door instead of
// silently publishing nothing. The composition's kind set and this one are the
// same set by construction: if one grows, this refuses until the other does.
var boundaryTopics = map[encounter.BoundaryKind]func(
	ctx context.Context, bus events.EventBus, b encounter.Boundary,
) error{
	encounter.TurnStarted: func(ctx context.Context, bus events.EventBus, b encounter.Boundary) error {
		return dnd5eEvents.TurnStartTopic.On(bus).Publish(ctx, dnd5eEvents.TurnStartEvent{
			SubjectID: string(b.Subject),
			Round:     b.Round,
		})
	},
	encounter.TurnEnded: func(ctx context.Context, bus events.EventBus, b encounter.Boundary) error {
		return dnd5eEvents.TurnEndTopic.On(bus).Publish(ctx, dnd5eEvents.TurnEndEvent{
			SubjectID: string(b.Subject),
			Round:     b.Round,
		})
	},
	// No Round on the way out, and that is not an omission. A fight ending is
	// not a coordinate in a clock that no longer exists — play/clock's
	// Turn.Dissolve sets the round back to zero because round numbers are
	// per-fight. Boundary.Round still says WHICH round it ended on, for the
	// record; there is simply nothing on the event for it to become, and
	// inventing a field so the mapping looks symmetrical would be inventing a
	// number subscribers could compare against a later fight's.
	encounter.CombatEnded: func(ctx context.Context, bus events.EventBus, b encounter.Boundary) error {
		return dnd5eEvents.CombatEndTopic.On(bus).Publish(ctx, dnd5eEvents.CombatEndEvent{
			SubjectID: string(b.Subject),
		})
	},
	// A fight starting for one member (rpg-project#990): what ends when its
	// holder's fight starts — an `ends_on: fight starts` status — reacts.
	// No Round, for the fight ending's reason.
	combatStarted: func(ctx context.Context, bus events.EventBus, b encounter.Boundary) error {
		return dnd5eEvents.CombatStartTopic.On(bus).Publish(ctx, dnd5eEvents.CombatStartEvent{
			SubjectID: string(b.Subject),
		})
	},
	// A member out of a fight that goes on (rpg-project#2066): nothing on the
	// bus listens for it, so it publishes nothing; the statuses path hears
	// [status.LeftFight] at its subject ([boundaryMachine.hearCrossing]).
	leftFight: func(context.Context, events.EventBus, encounter.Boundary) error { return nil },
	// A member set down somewhere else (rpg-project#989): what ends when its
	// holder is relocated — an `ends_on: relocated` status — reacts.
	relocated: func(ctx context.Context, bus events.EventBus, b encounter.Boundary) error {
		return dnd5eEvents.RelocatedTopic.On(bus).Publish(ctx, dnd5eEvents.RelocatedEvent{
			SubjectID: string(b.Subject),
		})
	},
}

// relocated is the composition's relocation boundary kind: a member was set
// down somewhere else, crossed once per member moved (rpg-project#989).
//
// Declared HERE, as the encounter's own string type, for combatStarted's
// reason: this module pins an encounter that does not name it yet. The
// spelling is pinned by a test on each side.
const relocated encounter.BoundaryKind = "relocated"

// leftFight is a member leaving a fight that goes on, crossed once per
// leaver, where the encounter tells its MemberLeftFight: dropped out when
// down, stepped back when opposed to nobody, moved out by the host
// (rpg-project#2066). A fight that ends is [encounter.CombatEnded] for each
// member, never this.
//
// Declared HERE, as the encounter's own string type, for combatStarted's
// reason: this module learns of the boundary before it pins an encounter
// that names it. The spelling is pinned by a test on each side.
const leftFight encounter.BoundaryKind = "left_fight"

// combatStarted is the composition's fight-started boundary kind, spelled
// exactly as the encounter spells its own CombatStarted ("combat_started"): a
// fight a member is in has started for them, crossed once per member when the
// fight forms and when a member joins one under way (rpg-project#990).
//
// Declared HERE, as the encounter's own string type, because this module
// learns of the boundary before it pins an encounter that names it; the
// spelling is pinned by a test on each side, so neither can rename it alone.
const combatStarted encounter.BoundaryKind = "combat_started"

type boundaryMachine struct {
	crossed     []encounter.Boundary
	lapses      []Lapse
	combatTurns map[string]int
	roller      dice.Roller
	chooser     StatusChooser
	worldRound  bool
	cast        *Participants

	// resumed is the boundary's pause taken up again, or nil for a fresh
	// boundary ([resumeBoundaryStatus]).
	resumed *boundaryResumed
	// announced is how many crossings a call before this one published:
	// the crossings up to the pause a resumed boundary goes on from.
	announced int
}

// Start is pure preflight: it validates nothing further (NewBoundary already
// refused what it could) and yields the first crossing without publishing.
func (m *boundaryMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	m.cast = cast
	// A save a held status asks at a crossing is the boundary's to roll, with
	// the boundary's own roller, as the legacy turn-end check rolls it.
	if cast.courier != nil {
		// A status whose count runs out at this boundary is asked nothing
		// at its crossings ([courier.unasked]): it ends expired, no die.
		cast.courier.lapsing = map[heldLink]bool{}
		for _, l := range m.lapses {
			cast.courier.lapsing[heldLink{l.Member, l.ApplicationID}] = true
		}
		cast.courier.roller = m.roller
		if m.roller == nil {
			cast.courier.roller = boundaryNoRoller{}
		}
		cast.courier.chooser = m.chooser
	}
	if m.resumed != nil {
		return m.resume(cast)
	}
	if err := m.seeded(cast); err != nil {
		return nil, err
	}
	return Gather{
		name: "initialize combat economies",
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			for _, id := range slices.Sorted(maps.Keys(m.combatTurns)) {
				sheet, ok := cast.Character(id)
				if !ok || sheet.InCombat() {
					continue
				}
				// An entrant has a reaction before their first turn. Stamp the previous
				// round so their first actual turn can refresh a reaction already spent.
				speed, err := cast.speed(id)
				if err != nil {
					return nil, err
				}
				if _, err := sheet.StartTurn(ctx, &character.StartTurnInput{TurnNumber: m.combatTurns[id] - 1, Speed: speed.Feet}); err != nil {
					return nil, err
				}
			}
			return m.at(0), nil
		},
	}, nil
}

// seeded refuses a turn start the host did not seed (rpg-project#2039): a
// TurnStarted whose subject is a character holding an action economy (in a
// fight) with no round in CombatTurns. Run, its economy would not refresh
// for the turn (CombatTurns decides whether [character.Character.RefreshForTurn]
// runs at all; the round it refreshes to is the crossing's own, b.Round),
// a turn-start grant would bank on the last turn's economy,
// and the next cost door would reseed that economy and lose the bank: the
// player would be refused a turn later, in words about a spent capacity
// that are not true. Refused here, at Start, before anything is published,
// refreshed or granted. ONE unseeded subject refuses the WHOLE boundary:
// every other crossing in it, another subject's turn end and what would end
// at it included, is not heard either (for a session, the clock advance's
// announce fails). Running the rest would tell half an advance whose other
// half cannot be told truly. A character with no economy is not in a fight, and
// its turn start needs no round. A resumed boundary was checked when it
// first started.
//
// Errors: [ErrBadBoundary], naming the subject and the round.
func (m *boundaryMachine) seeded(cast *Participants) error {
	for _, b := range m.crossed {
		if b.Kind != encounter.TurnStarted {
			continue
		}
		if _, ok := m.combatTurns[string(b.Subject)]; ok {
			continue
		}
		if sheet, ok := cast.Character(string(b.Subject)); ok && sheet.InCombat() {
			return fmt.Errorf("%w: %s's turn starts in round %d, and %s is in a fight (it holds an action economy) "+
				"with no round in CombatTurns: the host did not seed this turn", ErrBadBoundary, b.Subject, b.Round, b.Subject)
		}
	}
	return nil
}

// at yields the step that publishes crossing i, or Done when they are exhausted.
//
// One step per crossing rather than one step publishing all of them: each is a
// separate thing that happened, and a step log that reads "end alice's turn"
// then "start bob's turn" is the record the composition's causal ordering was
// preserved for.
func (m *boundaryMachine) at(i int) Step {
	if i >= len(m.crossed) {
		return m.lapse(0)
	}
	b := m.crossed[i]
	publish := boundaryTopics[b.Kind]
	return Gather{
		name: fmt.Sprintf("announce %s for %s", b.Kind, b.Subject),
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			if _, fighting := m.combatTurns[string(b.Subject)]; fighting && b.Kind == encounter.TurnStarted {
				if sheet, ok := m.cast.Character(string(b.Subject)); ok {
					speed, err := m.cast.speed(sheet.GetID())
					if err != nil {
						return nil, err
					}
					if _, err := sheet.RefreshForTurn(ctx, &character.RefreshForTurnInput{TurnNumber: b.Round, Speed: speed.Feet}); err != nil {
						return nil, err
					}
				}
			}
			if err := publish(ctx, bus, b); err != nil {
				return nil, fmt.Errorf("announce %s for %q: %w", b.Kind, b.Subject, err)
			}
			return m.heard(ctx, i, 0, nil, false)
		},
	}
}

// heard is crossing i, published, heard from part from on (rest the
// hearers of that part still to hear when resumed), then the next
// crossing.
//
// Errors: a hearing's; a pause that cannot be written.
func (m *boundaryMachine) heard(ctx context.Context, i, from int, rest []string, resumed bool) (Step, error) {
	if err := m.hearCrossing(ctx, i, from, rest, resumed); err != nil {
		return m.pose(err)
	}
	return m.at(i + 1), nil
}

// lapse yields the step that publishes lapse i, or Done when they are
// exhausted. After the crossings: a status whose rounds are up receives the
// boundaries that came with them first.
func (m *boundaryMachine) lapse(i int) Step {
	if i >= len(m.lapses) {
		return m.round()
	}
	l := m.lapses[i]
	return Gather{
		name: fmt.Sprintf("lapse %s for %s", l.ApplicationID, l.Member),
		run: func(ctx context.Context, bus events.EventBus) (Step, error) {
			err := dnd5eEvents.StatusLapsedTopic.On(bus).Publish(ctx, dnd5eEvents.StatusLapsedEvent{
				SubjectID: l.Member, ApplicationID: l.ApplicationID, CountName: l.CountName, Cause: l.Cause,
			})
			if err != nil {
				return nil, fmt.Errorf("lapse %q for %q: %w", l.ApplicationID, l.Member, err)
			}
			return m.lapseHeard(ctx, i, nil, false)
		},
	}
}

// round yields the step that raises the world round at the places when the
// boundary is one ([BoundaryInput.WorldRound]), after every lapse, or Done.
func (m *boundaryMachine) round() Step {
	done := Done{Outcome: BoundaryOutcome{Announced: len(m.crossed) - m.announced}}
	if !m.worldRound {
		return done
	}
	return Gather{
		name: "a world round at the places",
		run: func(ctx context.Context, _ events.EventBus) (Step, error) {
			if err := m.hearWorldRound(ctx); err != nil {
				return nil, err
			}
			return done, nil
		},
	}
}

// lapseHeard is lapse i, published, heard (rest the names still to hear
// when resumed), then the next lapse.
//
// Errors: a hearing's; a pause that cannot be written.
func (m *boundaryMachine) lapseHeard(ctx context.Context, i int, rest []string, resumed bool) (Step, error) {
	// The lapses themselves are heard in full: what was passed over at the
	// crossings was the lapsing statuses' questions there, not here.
	if m.cast.courier != nil {
		m.cast.courier.lapsing = nil
	}
	if err := m.hearLapse(ctx, i, rest, resumed); err != nil {
		return m.pose(err)
	}
	return m.lapse(i + 1), nil
}
