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
	// pauses the boundary at the first offer ([PauseStatusOffer]), except
	// an offer an occupant event gave, which a creature nobody plays takes
	// ([occupantChooser]). Read only on the statuses path.
	Chooser StatusChooser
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
	// Saved is every non-concentration follow-up save rolled at a turn's end
	// in this boundary, once each and in roll order. [Output.Saved] is empty
	// for a boundary.
	Saved []SaveToTell
	// FollowUps are the saving throws a turn's end asked for and rolled, in the
	// order they were asked: who rolled, against which ability, the roll whole.
	// What a success or a failure ended is not repeated here: it is on Ended,
	// told as any other ending. Empty when nobody asked.
	//
	// They are NOT read by the concentration telling: [followUpsOf] has no arm
	// for a boundary, on purpose, because a turn-end save names a status held
	// and never a spell kept up.
	//
	// GAP on the statuses path: a save a held status asks at a crossing is
	// rolled by the courier with the boundary's [BoundaryInput.Roller] and
	// its result fired back, but it is not recorded here or on Saved yet:
	// the courier keeps no record of the saves it rolls.
	FollowUps []FollowUpOutcome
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
// for the statuses an author declared (linked conditions): rounds up, a fight
// starting or ending, a holder's next turn, a relocation. [Resolve] opens the
// removal subscription on the interaction's bus before the machine runs, because the
// machine only publishes; the names are read before anything ends and the
// telling goes through [endedNames], the naming a short rest uses. The
// conditions of the rules that end every turn are not told.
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
	if len(in.Crossed) == 0 && len(in.Lapses) == 0 {
		return nil, fmt.Errorf("%w: no boundaries or lapses to announce", ErrBadBoundary)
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
		chooser: in.Chooser,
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
	cast        *Participants

	// resumed is the boundary's pause taken up again, or nil for a fresh
	// boundary ([resumeBoundaryStatus]).
	resumed *boundaryResumed
	// announced is how many crossings a call before this one published:
	// the crossings up to the pause a resumed boundary goes on from.
	announced int

	// rolled are the turn-end saves rolled so far, in the order asked. Reset by
	// Start, handed to the outcome by lapse.
	rolled []FollowUpOutcome
}

// endingsHeard records what ended during an interaction: every removal on
// the bus, and the names read BEFORE anything ended (a removal carries no name,
// and the entry that knew it is gone by the time the removal is reported).
//
// It is opened by [Resolve] on the interaction's own bus, never by the machine:
// the machine attaches nothing and only publishes, so that every registration
// on the bus belongs to a participant. The concentration that ended is the
// interaction's own collector, handed in when the statuses are read.
type endingsHeard struct {
	names    *endedNames
	removals []dnd5eEvents.ConditionRemovedEvent
	owners   []dnd5eEvents.ConditionAddress
	stop     func(context.Context) error
}

// hearEndings subscribes to removals on the interaction's bus, for any machine.
func hearEndings(ctx context.Context, bus events.EventBus, cast *Participants) (*endingsHeard, error) {
	names, err := readEndedNames(cast)
	if err != nil {
		return nil, err
	}
	heard := &endingsHeard{names: names}
	for _, id := range cast.IDs() {
		held, err := concentrationHeldBy(cast, id)
		if err != nil {
			return nil, err
		}
		if held.Held {
			heard.owners = append(heard.owners, held.Info.Owner)
		}
	}
	id, err := dnd5eEvents.ConditionRemovedTopic.On(bus).Subscribe(ctx,
		func(_ context.Context, event dnd5eEvents.ConditionRemovedEvent) error {
			// A status installed after the interaction opened is named for the
			// first time here, while its entry can still be read (this
			// subscription was registered before the entry's own).
			heard.nameNewEntries(cast)
			heard.removals = append(heard.removals, event)
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("resolution: hear endings: %w", err)
	}
	heard.stop = func(inner context.Context) error { return bus.Unsubscribe(inner, id) }

	return heard, nil
}

// nameNewEntries adds to the names every linked entry now on a sheet that the
// interaction's opening read did not know. A read that fails adds nothing.
func (h *endingsHeard) nameNewEntries(cast *Participants) {
	now, err := readEndedNames(cast)
	if err != nil {
		return
	}
	for address, held := range now.linked {
		if _, known := h.names.linked[address]; !known && held.name != "" {
			h.names.linked[address] = held
		}
	}
}

// close unsubscribes from removals; there is nothing to stop on a nil collector.
func (h *endingsHeard) close(ctx context.Context) error {
	if h == nil {
		return nil
	}

	return h.stop(ctx)
}

// told is what ended during the interaction, by the status's own name and the
// reason it ended for: the removals of linked entries that no concentration
// that ended accounts for — its breaks tell the hold and what came off with
// it — named and counted by [endedNames.statusesEnded], the one place a short
// rest names them too.
//
// A boundary's outcome carries the list ([BoundaryOutcome.Ended]) and the
// returned list is then nil. For any other outcome the list leaves out the
// endings the outcome itself already carries ([carriedRemovals]), matched by
// the removed condition's address, and a linked status by its holder and
// application ([endedNames.endingOf]), so no ending is told in two lists of
// one interaction. Without a removal subscription there is nothing to report.
func (h *endingsHeard) told(outcome Outcome, holds []dnd5eEvents.ConcentrationEndedEvent) (Outcome, []encounter.ActivationResult, error) {
	if h == nil {
		return outcome, nil, nil
	}
	owned := map[dnd5eEvents.ConditionAddress]bool{}
	for _, hold := range holds {
		for _, owner := range h.owners {
			if owner.MemberID == hold.MaintainerID {
				owned[owner] = true
			}
		}
		for _, child := range hold.Removed {
			owned[child] = true
		}
	}
	giving, _ := outcome.(GiveStatusOutcome)
	var facts []dnd5eEvents.ConditionRemovedEvent
	for _, fact := range h.removals {
		address := fact.Address()
		if owned[address] || (fact.Reason == statusRestarted && slices.Contains(giving.renewed, address)) {
			continue
		}
		facts = append(facts, fact)
	}
	ended, err := h.names.statusesEnded(facts)
	if err != nil {
		return nil, nil, err
	}
	if boundary, ok := outcome.(BoundaryOutcome); ok {
		boundary.Ended = ended

		return boundary, nil, nil
	}

	// What the outcome itself already carries is not told again.
	carried := map[endingKey]bool{}
	for address := range carriedRemovals(outcome) {
		carried[h.names.endingOf(address)] = true
	}
	var told []encounter.ActivationResult
	for _, result := range ended {
		address := dnd5eEvents.ConditionAddress{
			MemberID:     string(result.Address.MemberID),
			ConditionRef: result.Address.ConditionRef,
			SourceID:     result.Address.SourceID,
		}
		if !carried[h.names.endingOf(address)] {
			told = append(told, result)
		}
	}

	return outcome, told, nil
}

// Start is pure preflight: it validates nothing further (NewBoundary already
// refused what it could) and yields the first crossing without publishing.
func (m *boundaryMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	m.cast = cast
	m.rolled = nil
	// A save a held status asks at a crossing is the boundary's to roll, with
	// the boundary's own roller, as the legacy turn-end check rolls it.
	if cast.courier != nil {
		cast.courier.roller = m.roller
		if m.roller == nil {
			cast.courier.roller = boundaryNoRoller{}
		}
		cast.courier.chooser = m.chooser
	}
	if m.resumed != nil {
		return m.resume(cast)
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
				if _, err := sheet.StartTurn(ctx, &character.StartTurnInput{TurnNumber: m.combatTurns[id] - 1, Speed: sheet.GetSpeed()}); err != nil {
					return nil, err
				}
			}
			return m.at(0), nil
		},
	}, nil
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
					if _, err := sheet.RefreshForTurn(ctx, &character.RefreshForTurnInput{TurnNumber: b.Round, Speed: sheet.GetSpeed()}); err != nil {
						return nil, err
					}
				}
			}
			if err := publish(ctx, bus, b); err != nil {
				return nil, fmt.Errorf("announce %s for %q: %w", b.Kind, b.Subject, err)
			}
			return m.heard(ctx, bus, i, 0, nil, false)
		},
	}
}

// heard is crossing i, published, heard from part from on (rest the
// hearers of that part still to hear when resumed), then what the
// crossing owes after its hearings: a turn's end's checks, then the next
// crossing.
//
// Errors: a hearing's; a pause that cannot be written.
func (m *boundaryMachine) heard(ctx context.Context, bus events.EventBus, i, from int, rest []string, resumed bool) (Step, error) {
	if err := m.hearCrossing(ctx, i, from, rest, resumed); err != nil {
		return m.pose(err)
	}
	if b := m.crossed[i]; b.Kind == encounter.TurnEnded {
		return m.turnEndChecks(ctx, bus, b, func() Step { return m.at(i + 1) })
	}
	return m.at(i + 1), nil
}

// lapse yields the step that publishes lapse i, or Done when they are
// exhausted. After the crossings: a status whose rounds are up receives the
// boundaries that came with them first.
func (m *boundaryMachine) lapse(i int) Step {
	if i >= len(m.lapses) {
		return Done{Outcome: BoundaryOutcome{Announced: len(m.crossed) - m.announced, FollowUps: slices.Clone(m.rolled)}}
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

// lapseHeard is lapse i, published, heard (rest the names still to hear
// when resumed), then the next lapse.
//
// Errors: a hearing's; a pause that cannot be written.
func (m *boundaryMachine) lapseHeard(ctx context.Context, i int, rest []string, resumed bool) (Step, error) {
	if err := m.hearLapse(ctx, i, rest, resumed); err != nil {
		return m.pose(err)
	}
	return m.lapse(i + 1), nil
}
