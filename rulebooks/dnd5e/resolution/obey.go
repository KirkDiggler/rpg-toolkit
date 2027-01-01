// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE COMPULSION IS DATA (rpg-project#1949, call 21b). A Direction drives
// the turn; without one, the Word is an act. So the walk is read from the
// compulsion's Direction, Pace and Cornered, and the word switch holds only
// acts: Grovel (it falls prone), the one act any status compels today.
//
// DECLARED HERE RATHER THAN IMPORTED FROM CONTENT, and the direction is the
// point: what an act MEANS is a rule, and rules are this package's (ADR-0045
// puts the declaration in content and the execution here). Unexported
// because Obey is the only door onto them.
const wordGrovel = "grovel"

// bridgeWords are the shipped walks' old words, which the rulebook still
// writes beside their data until its own last step drops them
// (rpg-project#1949 comment 8290048814, follow-on 4). Obey reads the DATA;
// a bridge word is only checked against it, because a compulsion whose two
// halves disagree would otherwise be obeyed by whichever half was read. Any
// other word beside a Direction is an act beside a walk, and refused. When
// the rulebook drops the words this list goes, and a Word beside a Direction
// is refused outright.
var bridgeWords = map[string]effects.Value{
	"approach": status.CompelToward,
	"flee":     status.CompelAway,
	"turned":   status.CompelAway,
}

// ObeyInput is one compelled creature's turn: who is compelled, the
// compulsion it holds, what holds it there, and the interaction the turn
// happens inside.
type ObeyInput struct {
	// Interaction is the cast, the world and the seams, built exactly as a verb
	// builds them for any other resolution. Obey supplies the machine, so
	// Interaction.Machine must be nil: the word IS the machine here.
	//
	// A WHOLE INTERACTION RATHER THAN A BAG OF SHEETS, because an act
	// (Grovel) applies a status, and a status is given by publishing on a
	// bus that only this package may create (ADR-0038). A walk publishes
	// nothing and would be happy with less; a second, thinner door for it
	// would be a second answer to "what does the compulsion do".
	Interaction *Input

	// Member is the compelled creature, and the recipient of anything the word
	// leaves behind.
	Member string

	// Compulsion is the compulsion the member's sheet holds, exactly as
	// [status.ReadSheetOf] reads it ([status.SheetRead.Compelled]): the
	// rulebook's own type, so a caller hands it over whole and translates
	// nothing. By is whom a walk is measured from: stored rather than derived
	// later, because the giver may be dead, unconscious or across the map by
	// the time the turn comes round, and the anchor is still the anchor.
	// Direction, Pace and Cornered are the walk; Word is an act. A compulsion
	// this package cannot carry out is refused rather than passed over,
	// because a compelled creature whose turn did nothing would look exactly
	// like a creature that was never compelled.
	Compulsion status.Compelled

	// Source is what the effects name as their cause: the held status that
	// compels the member ([status.SheetRead.CompelledBy]), turned for a
	// turned creature, commanded for a commanded one, an author's own for
	// theirs. REQUIRED, and never defaulted to Command: this package does
	// not guess what put somebody under an order, and a walk narrated with
	// the wrong cause tells an observer the wrong story.
	Source core.Ref
}

// ObeyOutcome is what one obeyed word produced.
type ObeyOutcome struct {
	// Effects is what the word imposed, in the order the rules imposed them.
	Effects []ImposedEffect
}

func (ObeyOutcome) isOutcome() {}

// ObeyOutput is the obeyed word's effects and the interaction that produced
// them.
type ObeyOutput struct {
	// Effects is what the word imposed. A move is DESCRIBED here and walked by
	// whoever owns the board; a condition is already applied by the time this
	// comes back.
	Effects []ImposedEffect

	// Resolved is the interaction's own output: the world, the dirty sheets and
	// the hooks. The caller saves it exactly as it saves any other verb's, which
	// is how a grovelled creature's prone condition becomes durable.
	Resolved *Output
}

// Obey is what a compelled creature does on its turn, in the same vocabulary a
// cast's consequences travel in.
//
// # It moves nobody
//
// Exactly as imposeMove moves nobody. A walk (any compulsion with a
// Direction: Command's approach and flee, turned, an author's own) comes back
// as an [ImposedMove] naming a policy, an anchor, a budget, whether it runs
// and what it does cornered, and the cells are read
// from the field under encounter's own fold — so a compelled walk obeys the
// same refusals a chosen step does and there is no second author of passability
// (rpg-project#431 §2). Grovel is the exception, and it is the one this package
// already owns: a condition is APPLIED here, on the interaction's bus, the way
// a cast's is.
//
// # Every word ends the turn, and that is not one of these effects
//
// The text ends the turn for every compulsion, and nothing below says so. Ending
// a turn is the composition's, and it reaches it as the terminal nature of the
// intent the driver returns rather than as a fourth kind of consequence this
// package would then be describing without owning.
//
// # A walk is data; only an act is a word
//
// A Direction drives the turn; without one, the Word is an act
// (rpg-project#1949, call 21b). What a walk means, "toward or away from By,
// walking or running, on this turn's movement, provoking", is read from the
// compulsion's data, so an author's compulsion with no word is obeyed like a
// shipped one. An act is a RULE this package holds in a closed switch
// (ADR-0045): an act with no arm is [ErrBadAction] naming the word; Halt is
// deliberately absent (design §7.4). A compulsion whose word and data
// disagree is refused ([checkCompulsion]).
func Obey(ctx context.Context, in *ObeyInput) (*ObeyOutput, error) {
	machine, err := newObey(in)
	if err != nil {
		return nil, err
	}

	interaction := *in.Interaction
	interaction.Machine = machine
	out, err := Resolve(ctx, &interaction)
	if err != nil {
		return nil, err
	}

	outcome, ok := out.Outcome.(ObeyOutcome)
	if !ok {
		return nil, fmt.Errorf("%w: obeying %q produced %T", ErrBadStep, in.Source.ID, out.Outcome)
	}

	return &ObeyOutput{Effects: outcome.Effects, Resolved: out}, nil
}

// obeyMachine is one word, as steps over data.
type obeyMachine struct {
	in *ObeyInput
}

// statusGrovel is Grovel on the statuses path: the rulebook's prone is
// GIVEN to the creature through the courier, the compulsion as its source
// and the caster as its giver, under no link, as a hit's prone is
// ([strikeMachine.statusGiveOnHit]). So every status of the creature's
// hears prone given (Given), and one that ends when prone is given ends,
// by the one road every ending takes: recorded, its link told, a hold's
// break and its removal on the output, as any giving's. Publishing the
// legacy prone condition here instead left the creature's statuses deaf
// to it, and put a condition on a sheet the call reads by its statuses.
func (m *obeyMachine) statusGrovel(cast *Participants) (Step, error) {
	if _, err := cast.entity(m.in.Member); err != nil {
		return nil, err
	}
	return Gather{name: "impose prone", run: func(ctx context.Context, _ events.EventBus) (Step, error) {
		c := cast.courier
		mark := len(c.given)
		from := sourced{Holder: m.in.Compulsion.By, Status: m.in.Source.ID, From: status.OriginOfRef(&m.in.Source)}
		apply := status.Apply{Status: proneStatus, To: m.in.Member}
		if _, err := c.giveOne(ctx, from, apply, courierEvent{Holder: m.in.Compulsion.By}); err != nil {
			return nil, err
		}
		return Done{Outcome: ObeyOutcome{Effects: appliedStatuses(c, mark)}}, nil
	}}, nil
}

// proneStatus is the rulebook's prone, as Grovel gives it on the statuses
// path.
var proneStatus = refs.Statuses.Prone().ID

// newObey validates the order and refuses a compulsion nothing can carry
// out, before any interaction is opened.
func newObey(in *ObeyInput) (Machine, error) {
	if in == nil {
		return nil, ErrNilInput
	}
	if in.Interaction == nil {
		return nil, fmt.Errorf("%w: obeying a word happens inside an interaction", ErrNilInput)
	}
	if in.Interaction.Machine != nil {
		return nil, fmt.Errorf("%w: an obeyed word is its own machine", ErrBadAction)
	}
	if in.Member == "" {
		return nil, fmt.Errorf("%w: nobody was compelled", ErrBadAction)
	}
	if err := checkCompulsion(in.Compulsion); err != nil {
		return nil, fmt.Errorf("%w: %q %w", ErrBadAction, in.Member, err)
	}
	if in.Source.ID == "" {
		return nil, fmt.Errorf("%w: %q's compelled turn names no cause: the held status that compels it is its source", ErrBadAction, in.Member)
	}

	return &obeyMachine{in: in}, nil
}

// checkCompulsion refuses, in words, a compulsion this package cannot carry
// out. The rulebook's Game.Check refuses the same shapes at the giving; this
// package does not trust that, because what it is handed may come from
// anywhere, and a contradiction obeyed by whichever half was read is worse
// than a refusal. The sentences are the rulebook's, so a person reads one
// story wherever it is refused.
func checkCompulsion(c status.Compelled) error {
	if c.By == "" {
		return errors.New("was compelled by nobody")
	}
	if c.Word == "" && c.Direction == "" {
		return errors.New("compels nothing: it names no word and no direction")
	}
	sets := []struct {
		field string
		value effects.Value
		set   []effects.Value
		say   string
	}{
		{"direction", c.Direction, []effects.Value{status.CompelToward, status.CompelAway}, "toward or away"},
		{"pace", c.Pace, []effects.Value{status.PaceWalk, status.PaceDash}, "walk or dash"},
		{"cornered", c.Cornered, []effects.Value{status.CorneredDodge, status.CorneredStand}, "dodge or stand"},
	}
	for _, one := range sets {
		if one.value != "" && !slices.Contains(one.set, one.value) {
			return fmt.Errorf("is compelled, and its %s cannot be %q: %s", one.field, one.value, one.say)
		}
	}
	if c.Direction == "" {
		if c.Pace != "" || c.Cornered != "" {
			return fmt.Errorf("is compelled, says a pace (%q) or what it does cornered (%q) and no direction to go in", c.Pace, c.Cornered)
		}
		if c.Word == wordGrovel {
			return nil
		}
		if _, walks := bridgeWords[c.Word]; walks {
			return fmt.Errorf("is compelled, and %q is not an act anything knows how to obey: a walk is read from its direction, and it has none", c.Word)
		}
		return fmt.Errorf("is compelled, and %q is not an act anything knows how to obey", c.Word)
	}
	if c.Pace == "" || c.Cornered == "" {
		return fmt.Errorf("is compelled, goes %s and does not say both its pace (%q) and what it does cornered (%q): a direction needs both",
			c.Direction, c.Pace, c.Cornered)
	}
	if c.Word == "" {
		return nil
	}
	goes, walks := bridgeWords[c.Word]
	if !walks {
		return fmt.Errorf("is compelled, and the word %q is an act and it also goes %s: a direction drives the turn, so an act takes none", c.Word, c.Direction)
	}
	if goes != c.Direction {
		return fmt.Errorf("is compelled, and the word %q goes %s and its direction says %s: the word and the data must agree", c.Word, goes, c.Direction)
	}
	return nil
}

// Start is pure: a walk describes itself and finishes, and the act that
// leaves something behind builds it here and publishes it in a step. A
// Direction drives the turn, whatever word stands beside it; without one,
// the word is an act.
func (m *obeyMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	c := m.in.Compulsion
	if c.Direction != "" {
		return Done{Outcome: ObeyOutcome{Effects: []ImposedEffect{m.walk(c)}}}, nil
	}
	switch c.Word {
	case wordGrovel:
		return m.grovel(cast)
	default:
		// newObey closed the acts before the interaction opened, so this
		// is a defect in this file rather than a bad order. It refuses instead
		// of finishing empty, because a compelled turn that imposed nothing
		// looks exactly like a turn nobody was compelled on.
		return nil, fmt.Errorf("%w: %q reached the machine with no arm", ErrBadAction, c.Word)
	}
}

// walk describes the move the compulsion's data asks for.
//
// The budget is the TURN, because the whole of a compelled turn is the walk:
// "moves toward you by the shortest and most direct route" and "spends its turn
// moving away from you" are both the creature's movement, not a shove's fixed
// distance and not a second speed's worth of it.
//
// Provokes, because the creature is walking on its own legs. Compelled is not
// forced in the sense the opportunity-attack fold means: a creature marched out
// of a reach by an order is leaving that reach the way a frightened creature
// does, and the reach gets its swing.
//
// Pays nothing, because the turn IS the price. There is no PaysTurn and no arm
// in payForMove for one. A run's Dash is the creature's action, charged by
// whoever walks it (the encounter, before it routes), not a price this
// package pays.
//
// Dash and Cornered are the compulsion's Pace and Cornered, carried for the
// board. Whether the creature IS cornered is not decided here: only the
// board knows the room, so it reads Cornered when its route has nowhere
// farther to go.
func (m *obeyMachine) walk(c status.Compelled) ImposedEffect {
	policy := combatActions.MoveToward
	if c.Direction == status.CompelAway {
		policy = combatActions.MoveAway
	}
	source := m.in.Source
	directive := &MoveDirective{
		Policy:   policy,
		AnchorID: c.By,
		Turn:     true,
		Pays:     combatActions.PaysNothing,
		Provokes: true,
		Dash:     c.Pace == status.PaceDash,
		Cornered: c.Cornered,
	}

	return ImposedEffect{
		Kind:        ImposedMove,
		Ref:         &source,
		Description: describeMove(*directive),
		RecipientID: m.in.Member,
		Move:        directive,
	}
}

// grovel puts the creature prone, here, on this interaction's bus.
//
// APPLIED RATHER THAN DESCRIBED, and the asymmetry with a walk
// is the division this package already draws: a condition is finished when this
// package is done with it and a move is not. "Falls prone and then ends its
// turn" is a condition landing, so it lands the way every other condition
// lands — through the same publish, with the same replacement rule, on the same
// bus.
//
// The SOURCE handed to the factory is the compulsion rather than Command
// itself, because the order is what put the creature on the floor: the spell
// chose the word a turn earlier and may have ended by now. Prone keeps no
// source of its own today, so nothing on the sheet reads it back — the
// statement is what the next word to apply a condition that DOES keep one will
// inherit, rather than a guarantee this one can make.
func (m *obeyMachine) grovel(cast *Participants) (Step, error) {
	return m.statusGrovel(cast)
}
