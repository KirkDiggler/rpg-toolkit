// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// compelledDriver answers for a member under a compulsion and hands every
// other turn to the host's driver untouched.
//
// # Compulsion first, brain second
//
// A commanded creature's turn is not its own, so the thing that would normally
// decide it is never asked — which is the whole reason this wrapper exists
// rather than a flag on the view. For a PLAYER there is no brain to ask at
// all, and that is the point: [encounter.TurnParticipationDriven] keeps the
// slot and hands the turn here, so a compelled player is driven by exactly the
// machinery a compelled monster is.
//
// # It decides nothing about the word
//
// The word is read off the sheet and handed to [resolution.Obey], which says
// what the order means; the effects that come back are translated into one
// intent and the composition walks it. This seam contributes the LOOKUP and
// the translation, which is what this package is for — no distance, no policy
// choice, no decision about when the turn ends.
//
// # Bound to the write scope, and only built where one exists
//
// A struct holding the scope rather than a closure over one, for the reason
// [strikerSeam] gives: the capability has to be handed to the very encounter
// it later drives, so the scope is allocated first and read at call time. The
// obeyed word can apply a condition — Grovel leaves the creature prone — and
// that has to reach disk, which is why a driver with no scope to save through
// would be a promise this type cannot keep.
type compelledDriver struct {
	// ctx is the verb's own, captured because the composition calls Act with
	// none to give — [standingSeam]'s reason, one file over.
	ctx context.Context

	m     *Manager
	scope *writeScope
}

// next is the driver reached for every member holding no compulsion: this
// verb's own, off the scope ([writeScope.driver]).
//
// READ FROM THE SCOPE RATHER THAN COPIED ONTO THIS WRAPPER, now that the
// driver is one per session (rpg-toolkit#1734). A field would be a second name
// for the same value, and the only question a reader ever has here — is this
// the same brain the rest of the verb is using — would be answered somewhere
// other than where it is asked.
//
// It is the seam, not the host's own value: a monster's brain is consulted
// through exactly the boundary it was consulted through before this wrapper
// existed.
func (d compelledDriver) next() encounter.Driver {
	return d.scope.driver
}

var _ encounter.BehaviorRouteDriver = compelledDriver{}

// UsesOnlyBehaviorRoutes opts in only for the canonical driver. An imposed
// turn reads Self, not remembered paths. A host driver can inspect them all.
func (d compelledDriver) UsesOnlyBehaviorRoutes() bool {
	_, canonical := d.next().(encounter.BehaviorDriver)
	return canonical
}

// compelledDriverFor wraps one write verb's own driver — the one already on
// its scope ([writeScope.driver]), which is why this takes no driver argument.
func (m *Manager) compelledDriverFor(ctx context.Context, scope *writeScope) compelledDriver {
	return compelledDriver{ctx: ctx, m: m, scope: scope}
}

// Act takes the turn for a compelled member and delegates every other.
//
// THE DELEGATION IS THE COMMON CASE and it is unconditional: a member with no
// compulsion reaches the host's driver having been neither delayed nor
// rewritten. What a lookup costs on every driven turn is one read of records
// this verb is already holding.
// A DELEGATED DECISION CROSSES WHOLE, PICK INCLUDED. The driver underneath may
// be the creature's own table, and the roll that chose its turn is what the
// story log narrates the turn with (rpg-project#465); unwrapping the intent and
// rebuilding the decision here would drop the arithmetic on every uncompelled
// monster in a fight that happened to contain one compelled member.
//
// A COMPELLED TURN ROLLS NOTHING, and its decision says so with a nil pick. The
// creature did not choose this — the word did — so there is no table to show and
// no candidate list to account for. The walk it takes carries the spell's own
// cause instead ([encounter.Routed.Cause]).
func (d compelledDriver) Act(view encounter.MonsterView) (encounter.Decision, error) {
	commanded, held, err := d.compulsionOn(view.Self)
	if err != nil {
		return encounter.Decision{}, err
	}
	if !held {
		return d.next().Act(view)
	}
	if err := d.tellTaken(view.Self, commanded); err != nil {
		return encounter.Decision{}, err
	}

	out, err := d.obey(view.Self, commanded)
	if err != nil {
		return encounter.Decision{}, err
	}
	if refused := out.Refused; refused != nil {
		// A COMPULSION THE RULES CANNOT CARRY OUT STANDS THE CREATURE, told
		// why (rpg-toolkit#3328): the table reads Told, in the world's words,
		// under the held status. The rules' own sentence rides the stand as
		// its Diagnostic (Kirk's ruling 26a): the encounter records it told
		// to nobody ([encounter.BeatStandDiagnostic]), and the host is told it
		// once, from the record, after the verb lands ([Manager.logStands]).
		return encounter.Decision{Intent: encounter.Pass{
			Cause: refused.Cause, Why: refused.Told, Diagnostic: refused.Diagnostic,
		}}, nil
	}
	intent, err := compelledTurn(view.Self, commanded.cause, out.Effects)
	if err != nil {
		return encounter.Decision{}, err
	}

	return encounter.Decision{Intent: intent}, nil
}

// compelledTurn is the intent a compelled turn takes: [compelledIntent]'s
// translation, or, when that failed by the compulsion's content, the stand
// [compelledStand] makes of it. Any other error is returned: a fault.
func compelledTurn(
	member encounter.MemberID, cause core.Ref, effects []resolution.ImposedEffect,
) (encounter.TurnIntent, error) {
	intent, err := compelledIntent(member, cause, effects)
	if stand, ok := compelledStand(cause, err); ok {
		return stand, nil
	}
	return intent, err
}

// compelledStandWhy is the table's sentence for a compelled turn this seam
// cannot translate: the same words resolution tells a compulsion it cannot
// carry out ([resolution.ObeyRefusal.Told]), because to the table it is the
// same fact — the creature is held by a word it cannot follow.
const compelledStandWhy = "it stands, held by a compulsion it cannot follow"

// compelledStand is the stand for a compelled turn whose translation failed by
// the compulsion's CONTENT (Kirk's ruling 26a), or false for anything else.
// The creature stands under the compulsion (cause), told [compelledStandWhy];
// the seam's own sentence is the host's Diagnostic.
//
// SHAPE, and only these ([compelledIntent] marks them): an imposed effect this
// seam was never taught, more than one move, a policy the composition does not
// walk. Each is what the held status says, and would be met again on the
// creature's next turn. A move with no directive is a broken contract between
// resolution and session, not content: a FAULT, and it fails the verb, as
// every other error does.
func compelledStand(cause core.Ref, err error) (encounter.Pass, bool) {
	var shape untranslatable
	if !errors.As(err, &shape) {
		return encounter.Pass{}, false
	}
	return encounter.Pass{Cause: cause, Why: compelledStandWhy, Diagnostic: err.Error()}, true
}

// untranslatable marks a driver's output this seam cannot translate BY ITS
// CONTENT (Kirk's ruling 26a): the same output would come back on the
// creature's next turn, so the turn stands rather than failing every verb
// that reaches it. It changes nothing a caller reads: Error is the wrapped
// error's own, and errors.Is still finds [ErrBadTurnOutcome].
type untranslatable struct{ err error }

// Error is the wrapped error's sentence, unchanged.
func (u untranslatable) Error() string { return u.err.Error() }

// Unwrap is the wrapped error, so errors.Is reads through the mark.
func (u untranslatable) Unwrap() error { return u.err }

// compulsion is the order a compelled turn obeys: the compulsion exactly as
// the sheet read says it ([status.SheetRead.Compelled], handed to
// [resolution.Obey] whole), and the held status that compels it, by its ref
// ([status.RefOf] of the sheet read's CompelledBy): Command's commanded, or
// the rulebook's turned. The cause is what the obeyed word and every cell of
// its walk name.
type compulsion struct {
	compelled status.Compelled
	cause     core.Ref
	// title is the compelling status's title as the holder's sheet reads it
	// ([statusSheet.titles]), for the words a compelled player is told.
	title string
	// player is whether the holder is a character: a player, with a screen
	// to be told on.
	player bool
}

// tellTaken tells a compelled PLAYER, on her own screen alone, that her turn
// is taken and by what (call 21y, ruled: "a compelled player's turn is taken
// for her, told why"): words shown to her ([encounter.Encounter.Show]) naming
// the held status by its title, "You are Commanded; your turn is taken for
// you.", under its ref — the sentence a held status refuses a verb with
// ([heldSentence]), said of the turn. Everybody else is told what their
// characters see of the turn, by the beats the composition appends. A
// monster has no screen and is told nothing.
//
// Errors: the encounter's refusal of a shown line.
func (d compelledDriver) tellTaken(member encounter.MemberID, commanded compulsion) error {
	if !commanded.player {
		return nil
	}
	if _, err := d.scope.enc.Show(&encounter.ShowInput{
		Member: member,
		Show:   encounter.ShowWords,
		Words:  "You are " + commanded.title + "; your turn is taken for you.",
		Cause:  commanded.cause,
	}); err != nil {
		return fmt.Errorf("compelled turn %q: %w", member, translate(err))
	}
	return nil
}

// compulsionOn reads the member's stored sheet and finds the compulsion if
// one is there: what its statuses say compels it ([status.ReadSheet]'s
// Compelled, the first given winning).
func (d compelledDriver) compulsionOn(member encounter.MemberID) (compulsion, bool, error) {
	characters, monsters, err := d.scope.standing.recordsFor([]encounter.MemberID{member})
	if err != nil {
		return compulsion{}, false, fmt.Errorf("compelled turn %q: %w", member, err)
	}
	game, err := d.scope.game()
	if err != nil {
		return compulsion{}, false, fmt.Errorf("compelled turn %q: %w", member, err)
	}
	// One member asked: its one record, a character's or a monster's; a
	// member with no record holds nothing that compels it.
	records := append(slices.Clone(characters), monsters...)
	if len(records) == 0 {
		return compulsion{}, false, nil
	}
	read, err := participantStatuses(d.ctx, records[0], game)
	if err != nil {
		return compulsion{}, false, fmt.Errorf("compelled turn %q: %w", member, err)
	}
	if read.read.Compelled == nil {
		return compulsion{}, false, nil
	}
	return compulsion{
		compelled: *read.read.Compelled,
		cause:     *status.RefOf(read.read.CompelledBy),
		title:     read.titles([]string{read.read.CompelledBy})[0],
		player:    len(characters) == 1,
	}, true, nil
}

// obey asks resolution what the word means, on an interaction built exactly as
// the announcer builds one, and saves whatever it wrote.
//
// # Why the whole interaction
//
// One of the three words applies a condition, and a condition is applied by
// publishing on a bus only resolution may create (ADR-0038). So Obey is handed
// the cast, the world and the seams rather than a thinner bag of sheets, and
// supplies the machine itself. The cast is the WHOLE fight, by
// [announcerSeam.boundaryCast]'s rule: which effects apply is each effect's own
// question, and choosing who to load out here would answer it in the wiring.
//
// NO TEST STANDS BEHIND THAT LAST SENTENCE TODAY, and a reviewer proved it:
// narrowing the cast to the compelled member alone leaves the package green,
// because none of the three words reaches a listener on anybody else's sheet.
// It is the rule this layer should keep rather than a guarantee this layer can
// currently demonstrate, and the first word that touches a second creature is
// what will make it demonstrable.
//
// # The save is not optional
//
// A grovelled creature is prone on its sheet, and a sheet that never reached
// disk is a condition the next verb cannot see. saveDirty writes what came
// back onto the same scope every other verb reports through, so a failure here
// is reported the way a failed swing's is rather than swallowed into a turn
// that looks like it worked.
func (d compelledDriver) obey(
	member encounter.MemberID, commanded compulsion,
) (*resolution.ObeyOutput, error) {
	roster, err := d.scope.enc.Members()
	if err != nil {
		return nil, fmt.Errorf("compelled turn %q: %w", member, translate(err))
	}
	announcer := announcerSeam{m: d.m, scope: d.scope}
	cast, err := announcer.boundaryCast(d.ctx, roster)
	if err != nil {
		return nil, fmt.Errorf("compelled turn %q: %w", member, err)
	}

	// THE VERB'S OWN ENCOUNTER, lent: resolution reads it rather than
	// loading a second one from its data (rpg-project#753, T12).
	lent := d.scope.enc
	interaction, err := d.m.gameInput(d.ctx, d.scope, resolutionAsk{
		// Machine is deliberately absent: the word is the machine, and
		// Obey refuses an interaction that already carries one.
		//
		// The input carries this verb's compelled driver, this wrapper
		// included, because resolutionInput is the one builder. That is
		// safe: resolution never drives a turn. It reads the lent
		// encounter and calls no encounter verb, so neither
		// the driver nor the check resolver it carries is ever invoked.
		Live:         lent,
		Participants: cast,
	})
	if err != nil {
		return nil, fmt.Errorf("compelled turn %q: %w", member, err)
	}
	out, err := resolution.Obey(d.ctx, &resolution.ObeyInput{
		Interaction: interaction,
		Member:      string(member),
		Compulsion:  commanded.compelled,
		Source:      commanded.cause,
	})
	if err != nil {
		return nil, fmt.Errorf("compelled turn %q: %w", member, translateResolution(err))
	}

	// Landed on the encounter the compelled turn is driven from, mid-verb: no
	// adopt and no commit. This path records nothing of its own — the
	// composition records the compelled act after the driver answers — so if
	// a word ever changes an area, the area's beats come BEFORE the
	// composition's record of the act, the reverse of every other path. No
	// word can today: Approach and Flee describe a move the composition walks
	// through the mover seam (which lands its own reaction strikes' areas),
	// and Grovel applies Prone, which ends no concentration. The first word
	// that can close or open an area brings the test that pins this order.
	// This landing has no record step of its own. A word that ends a status
	// kept up by concentration (Grovel applies Prone, which a status may end by
	// name) hands it the break, which [Manager.land] tells as a boundary does.
	if _, err := d.m.land(d.ctx, d.scope, out.Resolved, &landing{Live: d.scope.enc}); err != nil {
		return nil, fmt.Errorf("compelled turn %q: %w", member, err)
	}
	return out, nil
}

// alreadySpent are the imposed effect kinds that ask nothing of the turn:
// resolution has already applied each one by the time the driver is answering,
// so the turn's own question — where does it go — is untouched by them.
//
// # It is an allow-list, and a new kind must be added here on purpose
//
// The set happens to be every kind that exists beside [resolution.ImposedMove]
// today, which is the point rather than a coincidence. A kind added later has
// to be read and placed: does the TURN have to carry it out, or has it already
// happened? A default that waved the unknown one through would answer that
// question by accident, and answer it wrong in the direction nobody notices —
// resolution produces the effects, applies them on the bus, and then the turn
// ends as though nothing had been asked of the creature, with nothing in the
// log saying a translation was skipped.
var alreadySpent = map[resolution.ImposedEffectKind]bool{
	// Grovel's prone, applied on the interaction's own bus and saved before
	// this is reached.
	resolution.ImposedStatusGiven: true,

	// The same word landing on a creature that is already prone: Grovel
	// inherits the same-ref replacement rule rather than restating it, so the
	// old instance's removal rides back beside the new one. That removal is a
	// replaced record at the same address, a restart and not an ending, so it
	// is not told as one.
	resolution.ImposedStatusEnded: true,

	// No word deals damage today. It is listed because a word that did would
	// still be asking nothing of the turn — the sheet has already taken it —
	// so refusing it would be this seam failing on somebody else's arithmetic.
	resolution.ImposedDamage: true,
}

// compelledIntent turns the word's effects into the one intent the composition
// executes.
//
// # One move, or none
//
// Approach and Flee each describe exactly one move and Grovel describes none,
// so those are the only two shapes this translation accepts. A second move
// would be two answers to "where does this turn go", and an effect kind that is
// on neither list is a word this seam was never taught — both are
// ErrBadTurnOutcome, which is what the driver boundary already answers when it
// cannot translate what came back.
//
// Three of them are the compulsion's CONTENT and are marked [untranslatable]
// (an unknown effect, a second move, an unwalked policy): [compelledStand]
// stands the creature for them (Kirk's ruling 26a). A move with no directive
// is left unmarked: a broken contract, a fault.
//
// Nothing here ENDS the turn, and that is not an omission: [encounter.Routed]
// is terminal and Pass ends the turn by being Pass. The text's "and then ends
// its turn" is carried by the intent's nature rather than restated as a step,
// so there is one place that decides it.
//
// The cause is the compulsion (the held status that compels, cause), on
// every beat the walk appends. Required by the
// composition, and required for the honest reason: a creature that spent its
// whole turn walking somewhere it did not choose, narrated with no cause, is
// an observer being told it walked off of its own accord.
func compelledIntent(
	member encounter.MemberID, cause core.Ref, effects []resolution.ImposedEffect,
) (encounter.TurnIntent, error) {
	var move *resolution.MoveDirective
	for i := range effects {
		effect := effects[i]
		if effect.Kind != resolution.ImposedMove {
			if alreadySpent[effect.Kind] {
				continue
			}
			return nil, untranslatable{fmt.Errorf(
				"compelled turn %q: %w: the word imposed %q, which this seam cannot translate",
				member, ErrBadTurnOutcome, effect.Kind)}
		}
		if move != nil {
			return nil, untranslatable{fmt.Errorf(
				"compelled turn %q: %w: the word imposed more than one move",
				member, ErrBadTurnOutcome)}
		}
		if effect.Move == nil {
			return nil, fmt.Errorf(
				"compelled turn %q: %w: an imposed move carried no directive",
				member, ErrBadTurnOutcome)
		}
		move = effect.Move
	}

	if move == nil {
		// Grovel, and every later word whose whole turn is what it left
		// behind. The condition is already applied and saved; the turn has
		// nothing further to spend.
		return encounter.Pass{}, nil
	}

	policy, ok := routePolicy(move.Policy)
	if !ok {
		return nil, untranslatable{fmt.Errorf(
			"compelled turn %q: %w: policy %q is not one this composition walks",
			member, ErrBadTurnOutcome, move.Policy)}
	}
	return encounter.Routed{
		Policy: policy,
		Anchor: encounter.MemberID(move.AnchorID),
		Cause:  cause,
		// THE ONE ROUTED INTENT THAT IS COMPELLED: the creature's own legs,
		// under the caster's word (rpg-project#825, design R1). Every other
		// Routed this package builds (routedToEncounter) is the creature's own.
		Kind: encounter.MoveCompelled,
		// The compulsion's pace and its cornered answer, as resolution read
		// them off it (rpg-project#1949, call 21b): a run spends the action
		// through the Dasher, a cornered Dodge through the Dodger. The board
		// alone decides whether the walker is cornered.
		Dash:     move.Dash,
		Cornered: encounter.CorneredAnswer(move.Cornered),
	}, nil
}
