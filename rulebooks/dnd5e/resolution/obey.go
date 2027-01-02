// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"fmt"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/events"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE COMPULSION IS DATA (rpg-project#1949, call 21b). A Direction drives
// the turn; without one, the Word is an act. The rule is the rulebook's,
// and there is ONE: [status.Compelled.Check], which the giving, the load
// and Obey all call. So the walk is read from the compulsion's Direction,
// Pace and Cornered, and [compelArms] holds an arm for each act in the
// rulebook's closed set ([status.CompelActs]); what an act MEANS is this
// package's to carry out (ADR-0045), and a test holds that every act named
// there has an arm here.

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
	// this package cannot carry out stands TOLD WHY ([ObeyRefusal]) rather
	// than passed over in silence, because a compelled creature whose turn
	// did nothing would look exactly like a creature that was never
	// compelled.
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

	// Refused is set when the compulsion could not be carried out, and
	// then Effects is empty ([ObeyOutput.Refused]).
	Refused *ObeyRefusal
}

// ObeyRefusal is a compulsion this package could not carry out, and the
// turn's answer to it: the creature STANDS, its turn done.
//
// A REFUSAL, NOT AN ERROR, and the line is drawn at whose mistake it is.
// The compulsion's SHAPE is the sheet's: a hole never filled, a shape
// [status.Compelled.Check] refuses, an act the rulebook names with no arm
// here. Each is deterministic, so an error would fail the verb that reached
// the turn and every retry with it; the turn would never end and the status
// that compels it would never drain on its count. What a creature does
// when its compulsion cannot be carried out is part of what a compulsion
// means, so it is answered here, and never left to each caller to invent.
// A CALLER'S mistake is still an error ([Obey]'s doc): no Member, no
// Source, no interaction.
//
// TOLD, NEVER SILENT (fail closed, not fail silent): a compelled creature
// that stood for no reason anyone could read would hide the bad status.
// TWO READERS, TWO SENTENCES. The table reads the stand in the world's
// words (Told), and the host reads what is wrong with the status
// (Diagnostic). The two are kept apart by name, because the diagnostic
// speaks of holes, fields and what an author should write, and a stayed
// beat goes to the members of the story. Words only, as [RefusedStep.Why]
// is: for a reader to show, not to branch on.
type ObeyRefusal struct {
	// Cause is the held status that compels the creature ([ObeyInput.Source]),
	// what the stand is told under: a driver's [encounter.Pass] Cause.
	Cause core.Ref
	// Told is the table's sentence, the same for every refusal: it stands,
	// held by a compulsion it cannot follow. THIS is what a driver puts in
	// [encounter.Pass] Why, and so in the stayed beat every member reads.
	Told string
	// Diagnostic is the host's sentence: the refusal as the rules made it
	// ("its compulsion is not filled: its direction is still the hole
	// ..."), to find the bad status. It goes only where nobody is told it:
	// the host's log, or [encounter.Pass] Diagnostic, a record entry told
	// to nobody. Never in a beat anyone reads.
	Diagnostic string
}

// standsTold is [ObeyRefusal.Told]: a stand in the world's words, with no
// hole, no field and nothing an author is told to write.
const standsTold = "it stands, held by a compulsion it cannot follow"

func (ObeyOutcome) isOutcome() {}

// ObeyOutput is the obeyed word's effects and the interaction that produced
// them.
type ObeyOutput struct {
	// Effects is what the word imposed. A move is DESCRIBED here and walked by
	// whoever owns the board; a condition is already applied by the time this
	// comes back.
	Effects []ImposedEffect

	// Refused is set, and Effects empty, when the compulsion could not be
	// carried out ([ObeyRefusal]): the creature stands. A driver carries it
	// as a pass that names its cause, [encounter.Pass]{Cause: Refused.Cause,
	// Why: Refused.Told}, so the turn ends told why, and gives the host
	// Refused.Diagnostic.
	Refused *ObeyRefusal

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
// shipped one. An act is carried out here, one arm per act in the
// rulebook's set ([status.CompelActs]). Whether a compulsion can be carried
// out at all is the rulebook's one rule, [status.Compelled.Check]: a word
// and data that disagree, an act beside a way, a word that is no act, a way
// without its pace or cornered. A hole left unfilled is refused too
// ([refuseHoles]), and so is an act with no arm here.
//
// # A compulsion that cannot be carried out stands
//
// Each of those is the compulsion's own shape, and none is an error: the
// creature stands, told why ([ObeyOutput.Refused]), so the turn ends and
// the status drains on its own count.
//
// Errors: [ErrNilInput] with no input or no interaction; [ErrBadAction]
// for a machine already chosen, nobody compelled, or a Source that is
// empty or not a ref (a stand is told under it); whatever resolving the
// act returns.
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

	return &ObeyOutput{Effects: outcome.Effects, Refused: outcome.Refused, Resolved: out}, nil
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
	if in.Source.ID == "" {
		return nil, fmt.Errorf("%w: %q's compelled turn names no cause: the held status that compels it is its source", ErrBadAction, in.Member)
	}
	if err := in.Source.IsValid(); err != nil {
		return nil, fmt.Errorf("%w: %q's compelled turn names a cause that is not a ref: %w", ErrBadAction, in.Member, err)
	}

	return &obeyMachine{in: in}, nil
}

// cannotObey is why c cannot be carried out, in words, or "" when it can:
// a hole never filled, a shape the rulebook's one rule refuses, or an act
// with no arm here. The first found is the one told.
func cannotObey(c status.Compelled) string {
	if err := refuseHoles(c); err != nil {
		return "its compulsion " + err.Error()
	}
	if err := c.Check(); err != nil {
		return "its compulsion cannot be carried out: " + err.Error()
	}
	if _, armed := compelArms[c.Word]; c.Direction == "" && !armed {
		return fmt.Sprintf("its compulsion's act %q has no arm here: nothing carries it out", c.Word)
	}
	return ""
}

// compelArms carries out each act in the rulebook's set
// ([status.CompelActs]), one arm per act: what an act MEANS is this
// package's (ADR-0045). TestEveryActTheRulebookNamesHasAnArm and
// TestEveryArmIsAnActTheRulebookNames hold the two lists together. A
// variable so a test can stand in for a rulebook act added before its arm.
var compelArms = map[string]func(*obeyMachine, *Participants) (Step, error){
	status.CompelGrovel: (*obeyMachine).grovel,
}

// refuseHoles finds a compulsion with a hole left in any of its five
// fields. [status.Compelled.Check] passes a hole as open, because it also
// checks a status as written, before a giving fills it; Obey is handed what
// a holder's sheet holds, where every hole a giving had was filled. A hole
// still there would be read as a value (a "$direction" walked toward), so
// it is refused ([cannotObey]), naming the field and the hole.
func refuseHoles(c status.Compelled) error {
	for _, f := range []struct{ field, value string }{
		{"word", c.Word}, {"by", c.By}, {"direction", string(c.Direction)},
		{"pace", string(c.Pace)}, {"cornered", string(c.Cornered)},
	} {
		if strings.HasPrefix(f.value, "$") {
			return fmt.Errorf("is not filled: its %s is still the hole %q: a giving fills a hole, and this one was never filled", f.field, f.value)
		}
	}
	return nil
}

// Start is pure: a walk describes itself and finishes, and the act that
// leaves something behind builds it here and publishes it in a step. A
// Direction drives the turn, whatever word stands beside it; without one,
// the word is an act.
func (m *obeyMachine) Start(_ context.Context, cast *Participants) (Step, error) {
	c := m.in.Compulsion
	if why := cannotObey(c); why != "" {
		return Done{Outcome: ObeyOutcome{Refused: &ObeyRefusal{Cause: m.in.Source, Told: standsTold, Diagnostic: why}}}, nil
	}
	if c.Direction != "" {
		return Done{Outcome: ObeyOutcome{Effects: []ImposedEffect{m.walk(c)}}}, nil
	}
	return compelArms[c.Word](m, cast)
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
