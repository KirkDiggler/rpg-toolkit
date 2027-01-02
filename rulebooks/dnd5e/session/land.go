// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/core"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// This file is the only reader of a resolution output's World,
// DirtyCharacters, DirtyMonsters, UsedUp, DueStatuses, OpenedAreas, ClosedAreas,
// ConcentrationChecks, ConcentrationBreaks, Saved, Ended and
// StatusRoundCountChanges. A verb reads Outcome and Posed to choose what it
// records and which window it poses, and hands the rest to [Manager.land].
// land_only_test.go holds the helpers below to this file.

// landing is what one verb or seam asks of an output's landing: where it
// lands, what it records, which windows it poses, and what runs after. The
// order is [Manager.land]'s, never the caller's.
type landing struct {
	// Live is the encounter a seam was called from; nil for a verb, whose scope
	// adopts the encounter it lent the resolution ([Manager.adopt]). A Live landing never commits: the encounter
	// that called the seam is mid-verb, and the calling verb commits.
	Live *encounter.Encounter

	// Carried names the giving whose when-given acts the verb carries out
	// itself after its record ([checkActs]); zero for every landing but a
	// thing's use and a giving's.
	Carried whenGivenCarried
	// Record tells the outcome's beats on enc, given the interaction's
	// concentration, and owns what it tells. Nil records nothing, and then a
	// landing handed concentration tells it itself ([tellConcentrations]).
	Record func(enc *encounter.Encounter, told concentration) error
	// Window poses (and tells) the windows the output leaves. Nil poses none.
	// The window a resume answered was consumed before the resume
	// ([Manager.answerWindow]), so there is nothing to answer here.
	Window func(enc *encounter.Encounter) error
	// ArmGivingAfter arms the giving's own count AFTER the rules' counts are
	// applied, so a count the rules clear in the same landing (the holding a
	// giving that starts over replaces) does not take the new one with it.
	// Nil arms nothing.
	ArmGivingAfter func(enc *encounter.Encounter) error
	// ArmGiving sets or clears the giving's own timer before the counts
	// the rules listed are applied. Nil for landings other than a giving.
	ArmGiving func(enc *encounter.Encounter) error
	// Continue is the verb's follow-on after the windows and counts. Nil does nothing.
	Continue func(enc *encounter.Encounter) error
	// Ended is the removals the outcome itself carries that this landing has
	// no record step to tell: they are told after the record step, before
	// [resolution.Output.Ended], the way an ending is told.
	Ended []encounter.ActivationResult
	// RecordTellsEnded is a record step that tells [resolution.Output.Ended]
	// itself, with its beat and to that beat's audience (an activation's
	// endings ride its record, [activationInput]), so the landing does not
	// tell them a second time.
	RecordTellsEnded bool
	// DueFrom is what gave the statuses the output says are due
	// ([resolution.Output.DueStatuses]): the used thing's ref, else the
	// definition used. Zero for a landing whose output owes none; a due
	// status given with no origin is refused by the rules (rpg-project#1932).
	DueFrom status.Origin
}

// concentration is the interaction's concentration checks and breaks, handed
// to the record step by the landing. No verb reads them off the output.
type concentration struct {
	Checks []encounter.ConcentrationCheck
	Breaks []encounter.ConcentrationBreak
}

// tellConcentrations tells the concentration checks and breaks handed to a
// landing the way a boundary tells its own ([boundaryConcentration]): each
// concentrator's share through the encounter's verb for it, the concentrator
// being the actor, to every member as the encounter tells a concentration.
// A record step that tells no concentration of its own ends with it. Like
// [tellEnded] it tells nothing once the run has closed: the encounter refuses a
// telling then.
func tellConcentrations(enc *encounter.Encounter, told concentration) error {
	if told.empty() {
		return nil
	}
	status, err := enc.Status()
	if err != nil {
		return err
	}
	if !status.Open {
		return nil
	}
	for _, tell := range boundaryConcentration(nil, told) {
		if err := tellConcentration(tell.actor)(enc, tell.told); err != nil {
			return err
		}
	}
	return nil
}

// refusesConcentration is the record step of a landing that can never be
// handed concentration (a strike paused before its roll, a movement with no
// outcome): handed some, it refuses rather than tells or drops it.
func refusesConcentration(what string) func(*encounter.Encounter, concentration) error {
	return func(_ *encounter.Encounter, told concentration) error {
		if told.empty() {
			return nil
		}
		return fmt.Errorf("%w: %d concentration checks and %d breaks handed to %s, which carries none",
			ErrInvalidWorld, len(told.Checks), len(told.Breaks), what)
	}
}

// withoutBroken is the endings less the removals a told break already tells.
// What a concentration break removes reaches each member once, through the
// break; an ending the landing would tell for the same removal (its own
// [landing.Ended], the outcome's carried removals, [resolution.Output.Ended])
// is dropped here, in the one place the list is built.
func withoutBroken(ended []encounter.ActivationResult, told concentration) []encounter.ActivationResult {
	if len(told.Breaks) == 0 {
		return ended
	}
	return slices.DeleteFunc(slices.Clone(ended), func(e encounter.ActivationResult) bool {
		return slices.ContainsFunc(told.Breaks, func(broken encounter.ConcentrationBreak) bool {
			return slices.ContainsFunc(broken.Removed, func(r encounter.ActivationResult) bool {
				return r.Kind == e.Kind && r.Address != nil && e.Address != nil && *r.Address == *e.Address
			})
		})
	})
}

// quiet is what no player is told of, asked of a verb's game of statuses
// ([status.Game.Quiet]): a keeper's or a group's record, a place's marker,
// yet_to_act, and every world status that declares [status.ToldNever]. The
// rulebook's declaration decides; the session keeps no list of its own.
//
// Resolution leaves a quiet status's giving, its ending and its removal under
// a break out of every list it hands back (rpg-toolkit#3294: each door asks
// [status.Game.QuietHeld] of the copy), so the session tells what it is
// handed and filters none of those again. What resolution still names is a
// refused step ([resolution.RefusedStep]): that one door asks here
// ([quiet.refusals]).
type quiet struct{ game *status.Game }

// quietBy is the quietness of game; the rulebook's game when game is nil (a
// verb with no world's list reads the rulebook's statuses alone).
func quietBy(game *status.Game) quiet {
	if game == nil {
		game = rulebookGame()
	}
	return quiet{game: game}
}

// refusals is refused less every step of a status no player is told of. A
// quiet status's refused step (a rider it would have given that its receiver
// cannot hold, a grant its holder's sheet refused) names it to its holder
// ([resolution.RefusedStep.Name]), so it is told nowhere, as its giving and
// its ending are not: the call already went on without the step.
func (q quiet) refusals(refused []resolution.RefusedStep) []resolution.RefusedStep {
	isQuiet := func(r resolution.RefusedStep) bool { return q.game.Quiet(r.Status) }
	if !slices.ContainsFunc(refused, isQuiet) {
		return refused
	}
	return slices.DeleteFunc(slices.Clone(refused), isQuiet)
}

// toldConcentration is the concentration a landing tells: its checks and its
// breaks, as resolution hands them (a quiet removal is in none, [quiet]).
func toldConcentration(checks []encounter.ConcentrationCheck, breaks []encounter.ConcentrationBreak) concentration {
	return concentration{Checks: checks, Breaks: breaks}
}

// empty reports that there is no concentration to tell.
func (c concentration) empty() bool {
	return len(c.Checks) == 0 && len(c.Breaks) == 0
}

// landed is what a committed landing reports. A Live landing commits nothing
// and reports the zero value.
type landed struct {
	Saved    SaveReport
	Delivery DeliveryReport
}

// land lands out on scope in the one order: adopt the world, write the dirty
// sheets, record the outcome, tell saves then endings, land the areas, pose
// windows, arm or clear a giving's timer, apply the rules' counts, run the
// continuation, commit. Every field of out it reads lands
// exactly once, except that saves and endings are told only while the run is
// open: a landing whose own record step closed the run tells neither after it.
//
// A failure in the record, area, window or continuation step happens after
// the sheets are saved, so it passes through [translate] once and is reported
// with what landed ([reportUnrecorded], design ruling R10). On a plain
// repository a sheet written mid-verb is durable on its own; under a fenced
// repository ([FencedEncounterRepository]) the sheets are held and written by
// the verb's one save, so a verb that fails before it leaves the store as it
// found it (checkpoint.go). A failure to save a sheet, and a failure to commit,
// are returned as they are: the first precedes any write of this landing's, and
// commit reports its own.
func (m *Manager) land(ctx context.Context, scope *writeScope, out *resolution.Output, l *landing) (*landed, error) {
	unrecorded := func(err error) error {
		return reportUnrecorded(scope, translate(err))
	}

	// 0. ONE WORLD. Every resolution this package runs is handed the
	// encounter it reads ([resolutionAsk.Live]), so it hands no world back. An
	// output that carries one came from a resolution that loaded its own, and
	// landing it would drop that world without a word: refused instead.
	if !reflect.ValueOf(out.World).IsZero() {
		return nil, fmt.Errorf("%w: a resolution output carries a world; this package lends its encounter",
			ErrInvalidWorld)
	}

	// 0b. EVERY ACT A HELD STATUS ASKED FOR IS LANDED OR REFUSED, before
	// anything is written ([checkActs]); the offers taken are told below, by
	// the one function that tells them ([recordTakes]), where they belong.
	takes, err := checkActs(l.Carried, out.Acts)
	if err != nil {
		return nil, err
	}

	// 1. Adopt: the encounter the verb lent the resolution is the world the
	// interaction ran in. A seam's landing adopts nothing, because the
	// encounter that called it is mid-verb.
	enc := l.Live
	if enc == nil {
		if err := m.adopt(scope); err != nil {
			return nil, err
		}
		enc = scope.enc
	}

	// 1a. WHAT WAS TAKEN is told between the beat it answered and what it
	// caused ([placeTakes]): a take that acts on someone, asked a save or
	// did something follows the record (3a), with its save and results;
	// every other take caused what the record tells and is told now, while
	// the sheets still stand as the reactor took it: a swing that drops her
	// is written in step 2.
	saved, ended, given := out.Saved, out.Ended, out.Given
	if boundary, ok := out.Outcome.(resolution.BoundaryOutcome); ok {
		saved, ended, given = boundary.Saved, boundary.Ended, boundary.Given
	}
	gating, saved := gatingSaves(saved)
	first, after, saved := placeTakes(takes, saved)
	if err := recordTakes(enc, first); err != nil {
		return nil, err
	}
	// A SAVE THAT GATED THE ACT is told before it ([gatingSaves]): the ward's
	// save reads before the swing it let through or stopped, after the take
	// that helped it.
	if err := tellSaved(enc, gating); err != nil {
		return nil, err
	}

	// 1b. WHAT WAS USED UP is worded now, while the sheets still hold the
	// things: step 2 writes the sheets without them.
	used, err := m.usedUpWords(ctx, scope, out)
	if err != nil {
		return nil, err
	}

	// 2. Sheets, before any beat: the record consults who is standing, and
	// standingSeam answers out of exactly these stores.
	if err := m.saveDirty(ctx, scope, out); err != nil {
		return nil, err
	}

	// 2b. A COUNT THE RULES CLEARED STOPS BEFORE THE RECORD. The record step
	// may move the world on (an activation outside a fight is a world step),
	// and a cleared count left running would fire on that step: the count of
	// a holding the interaction renewed (a second Dodge, a giving that
	// starts over) would end the renewed holding. Clearing arms nothing, so
	// it is safe this early; the arms and scales stay with the counts below.
	if err := clearStatusRoundCounts(enc, scope, out); err != nil {
		return nil, unrecorded(err)
	}

	// Validate the new counts against the sheets that created them and make
	// them visible to nested landings. Recording a cast can start a fight and
	// drive a strike that ends the cast before we reach its round count. The
	// strike's clear must cancel that pending start, without moving the timer
	// earlier (onto a different round or clock).
	starts := m.prepareStatusRoundStarts(ctx, scope, out.StatusRoundCountChanges)
	if starts != nil {
		scope.statusRoundStarts = starts
		defer func() { scope.statusRoundStarts = starts.parent }()
	}

	// 3. Record, with the interaction's concentration. A landing with no
	// record step tells it through [tellConcentrations], for the landings that
	// can be handed some (a giving, a compelled turn, a driven Disengage or
	// Dash); a landing that can never be handed any declares
	// [refusesConcentration]. No landing drops it.
	told := toldConcentration(out.ConcentrationChecks, out.ConcentrationBreaks)
	if l.RecordTellsEnded {
		ended = nil
	}
	if l.Record != nil {
		if err := l.Record(enc, told); err != nil {
			return nil, unrecorded(err)
		}
	} else if err := tellConcentrations(enc, told); err != nil {
		return nil, unrecorded(err)
	}

	// 3a. SAVES ARE TOLD before the endings they caused. Resolution gives
	// these in roll order, already converted and without concentration saves.
	// A boundary carries its saves and endings on its outcome, not the output.
	// A take's own save is told inside it (1a), before what it did.
	if err := recordTakes(enc, after); err != nil {
		return nil, unrecorded(err)
	}
	if err := tellSaved(enc, saved); err != nil {
		return nil, unrecorded(err)
	}

	// 3b. WHAT THE INTERACTION ENDED is told the one way endings are told
	// ([tellEnded]): the landing's own removals, the carried removals no
	// converter tells ([removalsCarriedBy]), then the output's (or boundary's)
	// endings, less the removals a told break already tells ([withoutBroken]).
	if err := tellEnded(enc, withoutBroken(slices.Concat(l.Ended, removalsCarriedBy(out.Outcome), ended), told)); err != nil {
		return nil, unrecorded(err)
	}

	// 3b+. WHAT A HELD STATUS'S STEP GAVE that no door told (a status an
	// ending gave, frenzied's exhaustion as its rage ends) is told after the
	// endings, as any giving is ([tellGivings]): a copy a giving replaced is
	// told just ahead of it.
	if err := tellGivings(enc, given); err != nil {
		return nil, unrecorded(err)
	}

	// 3b'. WHAT WAS PASSED OVER is told to its holder, after the record and
	// the saves it went without ([tellPassed]): never dropped.
	if err := tellPassed(enc, out.Passed); err != nil {
		return nil, unrecorded(err)
	}

	// 3b''. WHAT A SHEET REFUSED is told to its holder the same way
	// ([tellRefused]): the call went on without the step, and the step is
	// never dropped (rpg-toolkit#3205).
	game, err := scope.game()
	if err != nil {
		return nil, unrecorded(err)
	}
	if err := tellRefused(enc, game, out.Refused); err != nil {
		return nil, unrecorded(err)
	}

	// 3c. WHAT WAS USED UP is told after the beat of what used it, to the
	// member whose spend used it up, alone.
	if err := tellUsedUp(enc, used); err != nil {
		return nil, unrecorded(err)
	}

	// 3d. WHAT THE USE OWES IS GIVEN, after the paid sheet is saved (2) and the
	// beat of the use is told (3): each status the resolution says is due is
	// given down the one road a line's status takes, which loads the sheet the
	// payment wrote, so the pre-resolution sheet is never written over.
	if err := m.giveDueOf(ctx, scope, out, l.DueFrom); err != nil {
		return nil, unrecorded(err)
	}

	// 4. Areas, after the beats that caused them. Every area an output
	// changed was caused by a unit it tells or concentration it tells, so
	// they always land now.
	if err := m.landAreas(enc, scope, out); err != nil {
		return nil, unrecorded(err)
	}

	// 5. Windows the output leaves.
	if l.Window != nil {
		if err := l.Window(enc); err != nil {
			return nil, unrecorded(err)
		}
		scope.data.Windows = scope.ledger.ToData()
		scope.touched = true
	}

	// 5b. The giving's timer precedes the rules' counts. Apply them before a
	// continuation can advance time or save a pace. A scale to zero announces
	// synchronously on this same encounter and scope, after the causing beat
	// and sheets and without adopting or committing in the nested landing.
	if l.ArmGiving != nil {
		if err := l.ArmGiving(enc); err != nil {
			return nil, unrecorded(err)
		}
	}
	if err := m.landStatusRoundCounts(ctx, enc, scope, out.StatusRoundCountChanges, starts); err != nil {
		return nil, unrecorded(err)
	}
	out.StatusRoundCountChanges = nil // Consumed, even if this output reaches a second landing.
	if l.ArmGivingAfter != nil {
		if err := l.ArmGivingAfter(enc); err != nil {
			return nil, unrecorded(err)
		}
	}

	// 6. The verb's continuation.
	if l.Continue != nil {
		if err := l.Continue(enc); err != nil {
			return nil, unrecorded(err)
		}
	}

	// 7. A seam's landing commits nothing: the calling verb commits.
	if l.Live != nil {
		return &landed{}, nil
	}

	// 8. Commit.
	report, delivery, err := m.commit(ctx, scope)
	if err != nil {
		return nil, err
	}
	return &landed{Saved: report, Delivery: delivery}, nil
}

// statusCountMayLapse reports whether landing an answer may synchronously
// change other sheets: arming and clearing cannot, but scaling a count may
// end a giving.
func statusCountMayLapse(out *resolution.Output) bool {
	return slices.ContainsFunc(out.StatusRoundCountChanges, func(c resolution.StatusRoundCountChange) bool {
		return c.Rounds <= 0 && !c.Cleared
	})
}

type statusRoundCountKey struct {
	member, application, count string
}

func statusRoundKey(change resolution.StatusRoundCountChange) statusRoundCountKey {
	return statusRoundCountKey{member: change.Member, application: change.ApplicationID, count: change.CountName}
}

// pendingStatusRoundStarts tracks the starts waiting in a single landing.
// Only an explicit clearing of the same count supersedes a start. A missing
// application by itself remains an error, even if a nested landing cleared it
// or another landing subsequently made it present.
type pendingStatusRoundStarts struct {
	parent *pendingStatusRoundStarts
	byKey  map[statusRoundCountKey]*statusRoundStart
}

type statusRoundStart struct {
	validationErr error
	cleared       bool
}

func (m *Manager) prepareStatusRoundStarts(
	ctx context.Context, scope *writeScope, changes []resolution.StatusRoundCountChange,
) *pendingStatusRoundStarts {
	var starts *pendingStatusRoundStarts
	for _, change := range changes {
		if change.Rounds <= 0 {
			continue
		}
		if starts == nil {
			starts = &pendingStatusRoundStarts{parent: scope.statusRoundStarts, byKey: make(map[statusRoundCountKey]*statusRoundStart)}
		}
		key := statusRoundKey(change)
		if _, checked := starts.byKey[key]; !checked {
			// Keep the result until arming: an outside-fight count is not
			// required if the holder has entered a fight in the meantime.
			_, err := m.statusIDAtApplication(ctx, scope, change.Member, change.ApplicationID)
			starts.byKey[key] = &statusRoundStart{validationErr: err}
		}
	}
	return starts
}

// clearStatusRoundCounts applies the clearings among out's round count
// changes on enc and to the outer landings, in the rules' order, and leaves
// the rest on out for [Manager.landStatusRoundCounts]. The current landing
// has not registered its own starts yet: a replacement clears before it
// starts again. A count not running is no error.
func clearStatusRoundCounts(enc *encounter.Encounter, scope *writeScope, out *resolution.Output) error {
	if !slices.ContainsFunc(out.StatusRoundCountChanges, func(c resolution.StatusRoundCountChange) bool { return c.Cleared }) {
		return nil
	}
	rest := make([]resolution.StatusRoundCountChange, 0, len(out.StatusRoundCountChanges))
	for _, change := range out.StatusRoundCountChanges {
		if !change.Cleared {
			rest = append(rest, change)
			continue
		}
		if err := enc.ClearStatusLapse(&encounter.ClearStatusLapseInput{
			Application: change.ApplicationID, Member: encounter.MemberID(change.Member), Count: change.CountName,
		}); err != nil {
			return statusRoundCountError(change, err)
		}
		key := statusRoundKey(change)
		for pending := scope.statusRoundStarts; pending != nil; pending = pending.parent {
			if start := pending.byKey[key]; start != nil {
				start.cleared = true
			}
		}
	}
	out.StatusRoundCountChanges = rest
	return nil
}

// landStatusRoundCounts receives starts from prepareStatusRoundStarts for the
// same changes, after clears were removed. Each positive-round change therefore
// has an entry; starts may be nil only when there are no positive-round changes.
func (m *Manager) landStatusRoundCounts(
	ctx context.Context, enc *encounter.Encounter, scope *writeScope, changes []resolution.StatusRoundCountChange, starts *pendingStatusRoundStarts,
) error {
	// Reject unsupported rounding and read the arm labels before changing any
	// timer. A scale earlier in the list may end the status that a later arm
	// belongs to. Then apply the changes in the exact order the rules gave them.
	labels := make([]string, len(changes))
	for i, change := range changes {
		if change.Rounds > 0 && change.OutsideFight {
			inFight, err := inFightTurnOrder(enc, change.Member)
			if err != nil {
				return statusRoundCountError(change, err)
			}
			if inFight { // A count only outside a fight starts nothing in one.
				continue
			}
		}
		if change.Rounds > 0 {
			start := starts.byKey[statusRoundKey(change)]
			if start.validationErr != nil {
				return statusRoundCountError(change, start.validationErr)
			}
			if start.cleared {
				continue
			}
			label, err := m.statusIDAtApplication(ctx, scope, change.Member, change.ApplicationID)
			if err != nil {
				return statusRoundCountError(change, err)
			}
			labels[i] = label
		} else if !change.RoundDown {
			return statusRoundCountError(change, errors.New("a scale must round down"))
		}
	}
	for i, change := range changes {
		if change.Rounds > 0 {
			// A synchronous lapse from an earlier scale can also have
			// cleared this start after the labels were read.
			if labels[i] == "" || starts.byKey[statusRoundKey(change)].cleared {
				continue
			}
			if err := enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
				Member: encounter.MemberID(change.Member), Status: labels[i], Application: change.ApplicationID,
				Count: change.CountName, Rounds: change.Rounds,
			}); err != nil {
				return statusRoundCountError(change, err)
			}
		} else if _, err := enc.ScaleStatusLapse(&encounter.ScaleStatusLapseInput{
			// The holder's own timer: a count is keyed by its holder too
			// (rpg-toolkit#3319), and a scale names which holder's.
			Member:      encounter.MemberID(change.Member),
			Application: change.ApplicationID, Count: change.CountName,
			Times: change.Numerator, Over: change.Denominator, Cause: change.Cause,
		}); err != nil {
			return statusRoundCountError(change, err)
		}
	}
	return nil
}

// inFightTurnOrder reports whether member is in a fight's turn order: on a
// clock that is not the world's. A count the rules start only outside a
// fight (OutsideFight) starts nothing for such a member; whoever keeps world
// time knows which clock the holder is on, and in this stack that is the
// encounter.
func inFightTurnOrder(enc *encounter.Encounter, member string) (bool, error) {
	clock, err := enc.ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	if err != nil {
		return false, err
	}
	return clock.Kind != encounter.ClockWorld, nil
}

func statusRoundCountError(change resolution.StatusRoundCountChange, err error) error {
	return fmt.Errorf("status round count for %q, application %q: %w", change.Member, change.ApplicationID, err)
}

// tellSaved hands resolution's ready-to-tell rolls to the encounter in order.
// Like tellEnded, it tells nothing if the landing's record step closed the run.
func tellSaved(enc *encounter.Encounter, saved []resolution.SaveToTell) error {
	if len(saved) == 0 {
		return nil
	}
	status, err := enc.Status()
	if err != nil {
		return err
	}
	if !status.Open {
		return nil
	}
	entries := make([]encounter.SavedToTell, len(saved))
	for i, entry := range saved {
		entries[i] = encounter.SavedToTell{Source: entry.Source, Save: entry.Save}
	}
	_, err = enc.TellSaved(&encounter.TellSavedInput{Saved: entries})
	return err
}

// giveDueOf gives each status an output says is due, down the one road a
// line's status takes ([Manager.giveStatusGroup]): from a grant built from what
// the output says, to the member the output names, as given by that member,
// recording from as what gave it.
// One group per status, retaining the member-ended ID already checked before
// use. Called by [Manager.land] after the paid sheet is saved.
func (m *Manager) giveDueOf(ctx context.Context, scope *writeScope, out *resolution.Output, from status.Origin) error {
	for _, due := range out.DueStatuses {
		member := encounter.MemberID(due.CharacterID)
		granted := []encounter.GrantedStatus{thingStatusGrant(member, due.ID, due.Rounds)}
		if _, err := m.giveStatusGroup(ctx, scope, due.CharacterID, granted, statusFromThing, from); err != nil {
			return err
		}
	}
	return nil
}

// usedUpShown is one sentence of what a spend used up, worded, to one member.
type usedUpShown struct {
	member encounter.MemberID
	words  string
	cause  core.Ref
}

// usedUpWords words each [resolution.Output.UsedUp] entry: "You use up:
// <Name>." for the member whose spend used the thing up, with the cause the
// other sentences of a thing carry, "You receive:" and "You hand over:":
// `site/items/<the site's item id>`.
//
// THE SESSION READS, IT NEVER WORKS IT OUT (rpg-project#1537): the character
// that paid says what its spend used up and resolution passes that on. An
// entry names the instance, and the instance's own record says where it was
// copied from (its stamp), so the member's sheet as the session held it BEFORE
// this output is read by that id. No two inventories are compared. It runs
// before [Manager.saveDirty], which writes the sheet without the thing.
//
// A thing the sheet does not hold, or one with no site stamp (nothing a door
// reaches today: given and looted things are stamped), is still told, with the
// cause `session/used-up/<instance id>`, which is no `site/items` ref.
func (m *Manager) usedUpWords(ctx context.Context, scope *writeScope, out *resolution.Output) ([]usedUpShown, error) {
	if len(out.UsedUp) == 0 {
		return nil, nil
	}
	sheets := m.sheetsFor(scope)
	told := make([]usedUpShown, 0, len(out.UsedUp))
	for _, used := range out.UsedUp {
		before, err := sheets.load(ctx, "used up", used.CharacterID)
		if err != nil {
			return nil, err
		}
		cause := core.Ref{Module: "session", Type: "used-up", ID: core.ID(used.ItemID)}
		for i := range before.Inventory {
			row := before.Inventory[i].Authored
			if row != nil && row.ID == used.ItemID && row.From.Item != "" {
				cause = core.Ref{Module: "site", Type: "items", ID: core.ID(row.From.Item)}
			}
		}
		told = append(told, usedUpShown{
			member: encounter.MemberID(used.CharacterID), words: "You use up: " + used.Name + ".", cause: cause,
		})
	}
	return told, nil
}

// tellUsedUp shows each worded sentence to its member alone, through the door
// "You receive:" travels ([Manager.landGiven]): a words beat for that one
// member. It runs once per output, after the beat of what used the thing up.
func tellUsedUp(enc *encounter.Encounter, told []usedUpShown) error {
	for _, t := range told {
		if _, err := enc.Show(&encounter.ShowInput{
			Member: t.member, Show: encounter.ShowWords, Words: t.words, Cause: t.cause,
		}); err != nil {
			return err
		}
	}
	return nil
}

// saveDirty writes back every sheet the interaction changed.
//
// Characters go to the host's repository; NPCs live in the session record, so
// they are folded into it and the record is marked touched. This is the first
// verb in the package that writes a character at all — damage has to persist —
// and the no-clobber pin gained a row for it rather than losing its guard.
//
// IT RUNS BEFORE THE OUTCOME IS RECORDED, and that is a correctness ordering
// rather than a convenience: the composition's Record consults who is standing,
// [standingSeam] answers out of exactly these two stores, and a consult run
// against sheets this verb has not written back yet is a consult about a world
// that no longer exists. See [Manager.Attack].
func (m *Manager) saveDirty(ctx context.Context, scope *writeScope, out *resolution.Output) error {
	// The report names what LANDED as well as what did not (S6). A sheet
	// written before the failure is durable, and a caller told only about the
	// failure would retry a write that already succeeded — which is the
	// difference between repair and retry that the report exists to carry.
	//
	// Every entry goes on the SCOPE rather than a local, so it outlives this
	// call: the sheets are durable whether the next write succeeds or fails,
	// and persist opens its report with them either way. Kept in a local, they
	// were reported only when saveDirty itself failed — so a swing whose WORLD
	// save failed named nothing at all, and the host retried a swing whose
	// damage was already on disk (rpg-toolkit#1056).
	for _, data := range out.DirtyCharacters {
		if data == nil {
			continue
		}
		// THE LENT ROUND GOES BACK before the sheet is written: a world-clock
		// actor's economy was the action's, never the sheet's (worldround.go).
		if err := returnWorldRound(scope, data); err != nil {
			return err
		}
		if err := m.sheetsFor(scope).save(ctx, data); err != nil {
			return err
		}
		// The walker's own sheet follows what the interaction did to it, so
		// the NEXT step of the same walk resolves over the damage this one
		// dealt rather than over the sheet the walk started with. See
		// [writeScope.walker].
		if scope.walker != nil && scope.walker.ID == data.ID {
			scope.walker = data
			scope.walkerDirtied = true
		}
	}

	for _, dirty := range out.DirtyMonsters {
		if dirty == nil {
			continue
		}
		if err := scope.replaceMonsterSheet(dirty); err != nil {
			return err
		}
	}
	scope.landPlaces(out.DirtyPlaces)
	return nil
}

// landAreas applies the runtime areas an interaction closed and opened to the
// live encounter, through the encounter's own verbs, and refreshes perception
// over the area set they leave (rpg-project#539, "Who is in an area"). enc is
// the encounter the outcome was recorded on: scope.enc for a verb, the calling
// encounter for a seam the composition drives from inside its own verbs.
//
// IT RUNS AFTER THE OUTCOME IS RECORDED. The encounter tells every member
// inside a changed area the moment the change is applied, so the call order is
// the story order: the cast or the broken concentration first, then who
// entered or who was in the area that ended. A path that records nothing of
// its own calls it straight after [Manager.saveDirty].
//
// Closed before opened, as [resolution.Output.ClosedAreas] states: a recast
// ends the old area under the id the new one takes. No area set is copied
// back; the encounter holds the only one.
//
// IT CONSUMES WHAT IT LANDS: both lists are emptied on out once applied, so a
// path that reaches it twice for one output (a resumed walk's movement arm
// and its caller) lands each change once. A second AddSightArea of the same
// area would be refused as already open.
func (m *Manager) landAreas(enc *encounter.Encounter, scope *writeScope, out *resolution.Output) error {
	if len(out.ClosedAreas) == 0 && len(out.OpenedAreas) == 0 {
		return nil
	}
	for _, source := range out.ClosedAreas {
		// A place's area is told its ending's reason and words; a
		// caster's (the legacy path's) is told "area ended".
		if _, err := enc.RemoveSightArea(placeEnding(out.PlacesEnded, source).removal()); err != nil {
			return translate(err)
		}
	}
	for i := range out.OpenedAreas {
		if err := enc.AddSightArea(&out.OpenedAreas[i]); err != nil {
			return translate(err)
		}
	}
	out.ClosedAreas, out.OpenedAreas = nil, nil
	if err := enc.RefreshPerception(); err != nil {
		return translate(err)
	}
	scope.touched = true
	return nil
}

// liveWorld is the verb's loaded encounter lent to a roll made outside
// Resolve (a check, its resume, a death save, a table's skill or save roll:
// rpg-toolkit#3329), so the rules know who is whose ally, who sees whom and
// whose voice is heard. No room is lent with it: a check installs none
// (resolution's v1 answer), so distance stays unknown; lending the canvas
// is resolution's named follow-up. A nil encounter is lent as NO world,
// never as a typed nil inside the interface (resolution guards one; this
// does not rely on it). TestEveryWorldlessRollIsLentTheEncounter holds every
// such roll to lending it.
func liveWorld(enc *encounter.Encounter) resolution.LiveWorld {
	if enc == nil {
		return nil
	}
	return enc
}
