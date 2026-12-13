// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// statuses.go is A LINE'S ANSWER GIVES ITS STATUS EFFECT (rpg-project#1024).
//
// The encounter carries a status in the author's words and never applies it:
// a landed row returns it ([encounter.SpeakOutput.Statuses]). This file is the
// courier the encounter cannot be (C1): it compiles the author's block with
// the rules' [status.Compile], gives it with [resolution.GiveStatus] on the
// verb's own scope, and lands what that changed — exactly as the compelled
// driver hands a word to [resolution.Obey]. It owns no rule: what a status
// does, and whether a second giving changes anything, are the rules'.
//
// THE SAME ID IS THE SAME STATUS, FOR THE RUN: the application id is the
// session, the status and the member, so a second giving of one status to one
// member answers "already held". What a second giving does is the status's
// own word, `again`: `ignored` is skipped whole (nothing landed, shown or
// armed), and `starts over` is a giving again: its when-given pieces are
// carried out again for the caller and its count of rounds is the second
// giving's, armed through [armOrClear] as at a first giving; the member still
// holds one status.
//
// NO RECORD ENTRY OF ITS OWN. The composition's record has no beat for "a
// member was given a status by a line": the line's own answer is already in
// the record, and the sheet shows the status. Inventing a beat here would be
// a second author of the record; the day the composition has one, this is
// where it is written. That stays true of the GIVING: the pieces of a status
// below write their own entries, through the encounter's verbs.
//
// THE PIECES OF A STATUS ARE CARRIED OUT, IN THE ORDER WRITTEN
// (rpg-project#989, slice 6d2). A status's `when_given` is a list of pieces,
// each doing one thing, and the status is their combination. The resolver does
// the heals and hands back the whole list, every other piece marked for the
// caller; this file is that caller. For each member given the status, after
// the give is landed, each piece is one call on the verb's encounter: a fade
// or words is [encounter.Encounter.Show] (told to that member alone, its cause
// the status's own ref), `rounds` is [encounter.Encounter.PassRounds], and
// `relocate` sets the member down on the first free cell of the region
// ([encounter.Encounter.FreeCellsIn], then [encounter.Encounter.Relocate]).
// NO ORDER IS ENFORCED AND NO ARRANGEMENT JUDGED: the pieces run as written.
// A fight the rounds or the set down form, and the sight they change, are
// told by the encounter's own record entries; as the social verbs do for a
// row's own `relocate:`, nothing here reads them.
//
// THE RECEIVERS OF ONE GIVING ARE CARRIED OUT TOGETHER (rpg-project#989, slice
// 7h): everyone given the same status in one batch is landed first, then each
// piece is carried out for all of them before the next: everyone fades out,
// everyone is shown the words, the rounds pass once, everyone is set down,
// everyone fades in. See [carryOutTogether].
//
// A PIECE THE ENCOUNTER REFUSES ENDS ITS GIVING, NOT THE VERB: see [carryOutTogether].
//
// A status that HOLDS NOTHING is given every time: there is no application
// to remember and no timer to arm or clear.

// The two words of a given status's source ref, the one place they are spelled:
// [statusSourceRef] builds it and [statusIDOf] reads it back.
const (
	statusRefModule = "site"
	statusRefType   = "statuses"
)

// statusSourceRef is the ref a given status names as its source: the site's
// status, in the `site:` namespace site content already uses for its refs.
func statusSourceRef(id string) core.Ref {
	return core.Ref{Module: statusRefModule, Type: statusRefType, ID: id}
}

// statusIDOf is [statusSourceRef] read back: the id of a site status when ref
// names one, false for any other ref (a spell's, an ordinary condition's, a
// thing's) and for a site status with no id.
func statusIDOf(ref core.Ref) (string, bool) {
	if ref.Module != statusRefModule || ref.Type != statusRefType || ref.ID == "" {
		return "", false
	}
	return ref.ID, true
}

// heldStatusIDs is the ids of the site statuses a sheet holds, each once, in
// id order (rpg-project#1561): a held condition whose origin ref is a site
// status's ([statusSourceRef]). A condition with no origin, or another's, is
// not one. Read off the loaded sheet, so a status that has ended is not listed.
//
// A STATUS THAT HOLDS NOTHING stores no condition ([askStatus]), so it is never
// listed: there is nothing on the sheet to read.
func heldStatusIDs(held []dnd5eEvents.ConditionBehavior) []string {
	seen := map[string]bool{}
	var ids []string
	for _, condition := range held {
		origin, ok := condition.(dnd5eEvents.ConditionOriginProvider)
		if !ok {
			continue
		}
		id, isStatus := statusIDOf(origin.ConditionOrigin().Ref)
		if !isStatus || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	sort.Strings(ids)

	return ids
}

// heldConditionIDs is the ids of the rulebook's readable conditions a sheet
// holds ([conditions.StatusNames], rpg-project#1654), each once, in id order.
// READ, NEVER TOLD: it feeds [encounter.SheetFacts.HeldConditions], which a
// guard's `status:` word and a row's `status` condition read; the statuses a
// member is told it holds ([heldStatusIDs]) are the site's alone. A condition
// held twice, or kept up by another member, is held once, while it is held:
// the read is of the loaded sheet.
func heldConditionIDs(held []dnd5eEvents.ConditionBehavior) []string {
	seen := map[string]bool{}
	var ids []string
	for _, condition := range held {
		ref := condition.Ref()
		if ref == nil || ref.Module != refs.Module || ref.Type != refs.TypeConditions || !readableConditions[ref.ID] || seen[ref.ID] {
			continue
		}
		seen[ref.ID] = true
		ids = append(ids, ref.ID)
	}
	sort.Strings(ids)

	return ids
}

// readableConditions is the rulebook's readable conditions by ref id.
var readableConditions = func() map[string]bool {
	ids := map[string]bool{}
	for _, name := range conditions.StatusNames() {
		ids[name.ID] = true
	}

	return ids
}()

// ConditionNames is the rulebook's readable conditions, id to the name players
// see, for a host to pass as dungeonspec.LoadInput.Conditions and
// readback.OfInput.Conditions beside its senders (rpg-project#1654). A plain
// map, which those fields take as they are. A host that fills nothing here
// still cannot let a site status take a condition's id: [CheckContent], which
// every launch asks, refuses it.
func ConditionNames() map[string]string {
	names := conditions.StatusNames()
	out := make(map[string]string, len(names))
	for _, name := range names {
		out[name.ID] = name.Name
	}

	return out
}

// relocationCause is the ref a relocation names to those who watch it: the
// one a row's own `relocate:` names (encounter/passage.go, `relocateCause`).
// It is told to every observer of either end, so it never spells the
// destination or the status: the status's own ref would tell someone who only
// saw a member leave where they went.
var relocationCause = core.Ref{Module: "dnd5e", Type: "consequences", ID: "relocate"}

// statusApplicationID is one status's identity on one member for one run.
func statusApplicationID(session, statusID string, member encounter.MemberID) string {
	return fmt.Sprintf("status:%s:%s:%s", session, statusID, member)
}

// giveStatuses gives each status a landed row returned to its member, on the
// verb's scope, mid-verb: the sheets it changed are saved, and the calling
// verb commits. source is who or what the line was said to or done to.
//
// SEVERAL RECEIVERS, ALL OR NOTHING (rpg-project#990): a row may give one
// status to each member of the speaker's party in sight. Every give is asked
// of the rules FIRST, and nothing is landed until all of them answered: a
// receiver the rules refuse (one with no sheet in the cast, say) refuses the
// whole line before any sheet is written, on a plain repository as on a
// fenced one. A receiver who already holds it answers "already held": for a
// status that is ignored at a second giving it is skipped whole, for one that
// starts over it is a giving again; the others are still given it. Only then is each give landed. A failure
// while landing is a save failing: on a fenced repository nothing lands,
// because the verb never commits; on a plain one the sheets already saved
// stay saved and the [SaveError] names them, as for every verb that saves
// more than one sheet there.
//
// A member given two statuses by one row is the one exception to asking
// every give first: the second is asked against the sheet the first changed,
// so what was asked before it is landed first. Authored content never does
// this (a row gives one status), but the encounter allows it.
//
// A status that does not compile is refused here as it is at launch
// ([ErrUnknownContent]); launch refuses it first, so this is a site changed
// under a running session.
// askedStatus is one give the rules answered, not yet landed.
type askedStatus struct {
	grant encounter.GrantedStatus
	out   *resolution.GiveStatusOutput
	// holdsNothing is the status's own: it has no timer to arm or clear.
	holdsNothing bool
	// told is the giving as the encounter is told it: nil for a status that
	// holds nothing, and for an answer that is not a giving ([askedStatus.given]).
	told *encounter.ActivationResult
}

// given reports whether the answer is a giving the session carries out: a
// first giving, or a second one the status says starts over
// ([resolution.GiveStatusOutput.StartedOver]). An answer that is held and not
// started over is skipped whole: nothing is landed, shown or armed.
func (a askedStatus) given() bool {
	return !a.out.AlreadyHeld || a.out.StartedOver
}

// armOrClear is a giving arming or clearing its timer: a first giving, and a
// second one that starts over (the count is the second giving's: a count
// replaces the first's, no count clears it). A second giving that is ignored
// never gets here. The session does this, not the encounter, because only the
// rules know whether a giving counts. Clearing matters: a status ended early
// by another ending (a fight starting) leaves its timer behind, and the
// application id is reused when it is given again, so a stale timer would end
// the new giving early. A status that holds nothing is never asked: it has no
// timer.
func armOrClear(scope *writeScope, g encounter.GrantedStatus) error {
	application := statusApplicationID(scope.session, g.Grant.ID, g.Member)
	if g.Grant.Until != nil {
		if err := scope.enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
			Member: g.Member, Status: g.Grant.ID,
			Application: application, Rounds: g.Grant.Until.Rounds,
		}); err != nil {
			return fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, translate(err))
		}
	} else if err := scope.enc.ClearStatusLapse(&encounter.ClearStatusLapseInput{Application: application}); err != nil {
		return fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, translate(err))
	}
	return nil
}

// refuseNoRoomAhead is the one ahead-check of the pieces: before the first of
// these gives is landed, each region a `relocate` piece sets members down in
// is asked whether it holds the members who will be set down in it, and a
// region with too little room refuses the WHOLE line as [ErrNoRoom] (the
// refusal a row's own relocation gets), before any sheet is written and
// before anything is shown. A member already holding a status that says a
// second giving is ignored is carried out nothing, so is not counted; one
// whose status starts over is counted as at a first giving. Several pieces of one
// member setting them down in one region count that member once.
func refuseNoRoomAhead(scope *writeScope, answered []askedStatus) error {
	holders := map[encounter.RegionID]map[encounter.MemberID]struct{}{}
	var regions []encounter.RegionID
	for _, a := range answered {
		if !a.given() {
			continue
		}
		for _, act := range a.out.WhenGiven {
			if !act.ForCaller || act.Kind != status.WhenGivenRelocate {
				continue
			}
			region := encounter.RegionID(act.Text)
			if holders[region] == nil {
				holders[region] = map[encounter.MemberID]struct{}{}
				regions = append(regions, region)
			}
			holders[region][a.grant.Member] = struct{}{}
		}
	}
	for _, region := range regions {
		if _, err := scope.enc.FreeCellsIn(region, len(holders[region])); err != nil {
			return fmt.Errorf("status room in %q: %w", region, spokenRefusal(err))
		}
	}
	return nil
}

// grantedParty is the receivers of ONE giving of one status, carried out
// together: given the same status ([encounter.GrantedStatus.Grant]'s id), next
// to each other in the answered group, each one a giving ([askedStatus.given]):
// none of them already holding a status that is ignored at a second giving.
type grantedParty []askedStatus

// carryOutTogether carries out the pieces of one status for the party that was
// given it, TOGETHER and in the order written (rpg-project#989, slice 7h):
// everyone fades out, everyone is shown the words, the rounds pass ONCE for
// everyone, everyone is set down, everyone fades in. A piece that is already
// done (a heal) is skipped. A party of one is carried out exactly as one
// receiver alone: this is the only carrying out, there is no second path.
//
//   - fade out, words and fade in are one [encounter.Encounter.Show] per member
//     still in, in the party's order;
//   - rounds is one [encounter.Encounter.PassRounds] with every member still in;
//   - relocate is one [encounter.Encounter.FreeCellsIn] for the members still
//     in and one [encounter.Encounter.Relocate] of them, in the party's order,
//     to those cells.
//
// The pieces are the same list for every member (one status, compiled once per
// member): a party whose lists differ is an error, never carried out.
//
// A PIECE THE ENCOUNTER REFUSES ENDS THAT MEMBER'S GIVING THERE AND DOES NOT
// FAIL THE VERB (rpg-project#989, amendment 1 of slice 6j): the pieces before
// it happened, the pieces after it are not carried out for that member, and a
// fade out already shown to them is closed with one fade in (itself unwritten
// if the encounter refuses that too, a closed run). A fight is always a way
// out: rounds that form a fight around a member leave her in it where she
// stood, not set down. It holds for a line's status and for a state's.
//
// A refused group call (rounds, free cells, relocate) is the encounter
// refusing for a member, and it refuses whole: it is tried again one member at
// a time, in the party's order, for that same piece. Each member it is
// refused for is out; each it works for stays in. The next piece is then
// carried out for those still in, together again.
//
// SWALLOWED: the error of [encounter.Encounter.Show], [encounter.Encounter.PassRounds],
// [encounter.Encounter.FreeCellsIn] and [encounter.Encounter.Relocate] when a
// piece calls them. RETURNED: a piece this build does not know
// ([ErrUnknownContent]), and a party whose members' pieces differ.
func carryOutTogether(scope *writeScope, party grantedParty) error {
	if len(party) == 0 {
		return nil
	}
	pieces := callerPieces(party[0].out.WhenGiven)
	for _, a := range party[1:] {
		if !slices.Equal(callerPieces(a.out.WhenGiven), pieces) {
			return fmt.Errorf("status %q: members %q and %q were given different pieces", a.grant.Grant.ID, party[0].grant.Member, a.grant.Member)
		}
	}
	shown := statusSourceRef(party[0].grant.Grant.ID)
	in := make([]encounter.MemberID, 0, len(party))
	for _, a := range party {
		in = append(in, a.grant.Member)
	}
	faded := map[encounter.MemberID]bool{}
	// out ends one member's giving there, closing a fade out already shown.
	out := func(m encounter.MemberID) {
		if faded[m] {
			// Closed once; if this is refused too nothing more is done.
			_, _ = scope.enc.Show(&encounter.ShowInput{Member: m, Show: encounter.ShowFadeIn, Cause: shown})
		}
		in = slices.DeleteFunc(in, func(x encounter.MemberID) bool { return x == m })
	}
	// each runs one call for every member still in, in the party's order.
	each := func(call func(m encounter.MemberID) error) {
		for _, m := range slices.Clone(in) {
			if err := call(m); err != nil {
				out(m)
			}
		}
	}
	for _, piece := range pieces {
		if len(in) == 0 {
			return nil
		}
		switch piece.Kind {
		case status.WhenGivenFadeOut:
			each(func(m encounter.MemberID) error {
				_, err := scope.enc.Show(&encounter.ShowInput{Member: m, Show: encounter.ShowFadeOut, Cause: shown})
				faded[m] = err == nil
				return err
			})
		case status.WhenGivenWords:
			each(func(m encounter.MemberID) error {
				_, err := scope.enc.Show(&encounter.ShowInput{Member: m, Show: encounter.ShowWords, Words: piece.Text, Cause: shown})
				return err
			})
		case status.WhenGivenFadeIn:
			each(func(m encounter.MemberID) error {
				_, err := scope.enc.Show(&encounter.ShowInput{Member: m, Show: encounter.ShowFadeIn, Cause: shown})
				faded[m] = faded[m] && err != nil
				return err
			})
		case status.WhenGivenRounds:
			if _, err := scope.enc.PassRounds(&encounter.PassRoundsInput{Members: slices.Clone(in), Rounds: piece.Amount}); err != nil && len(in) > 1 {
				each(func(m encounter.MemberID) error {
					_, err := scope.enc.PassRounds(&encounter.PassRoundsInput{Members: []encounter.MemberID{m}, Rounds: piece.Amount})
					return err
				})
			} else if err != nil {
				out(in[0])
			}
		case status.WhenGivenRelocate:
			region := encounter.RegionID(piece.Text)
			if err := relocateAll(scope, in, region); err != nil && len(in) > 1 {
				each(func(m encounter.MemberID) error { return relocateAll(scope, []encounter.MemberID{m}, region) })
			} else if err != nil {
				out(in[0])
			}
		default:
			return fmt.Errorf("%w: status %q: when_given act %q is not carried out here", ErrUnknownContent, party[0].grant.Grant.ID, piece.Kind)
		}
	}
	return nil
}

// callerPieces is the pieces the caller carries out, in the order written.
func callerPieces(done []resolution.WhenGivenDone) []resolution.WhenGivenDone {
	var pieces []resolution.WhenGivenDone
	for _, piece := range done {
		if piece.ForCaller {
			pieces = append(pieces, piece)
		}
	}
	return pieces
}

// relocateAll sets members down on the first free cells of a region, in the
// order given, asked after the last member set down, with NO words and NO
// rounds of their own (those are pieces of their own) and the fixed
// [relocationCause].
func relocateAll(scope *writeScope, members []encounter.MemberID, region encounter.RegionID) error {
	cells, err := scope.enc.FreeCellsIn(region, len(members))
	if err != nil {
		return spokenRefusal(err)
	}
	moves := make([]encounter.Relocation, len(members))
	for i, m := range members {
		moves[i] = encounter.Relocation{Member: m, To: cells[i]}
	}
	_, err = scope.enc.Relocate(&encounter.RelocateInput{
		Moves: moves,
		Cause: encounter.RelocationCause{Ref: relocationCause},
		Reach: InteractionReach,
	})
	return err
}

// untilOf is what the author wrote on a giving, in the rules' words; nil for
// a giving with no end of its own.
func untilOf(u *encounter.StatusUntil) *status.Until {
	if u == nil {
		return nil
	}
	return &status.Until{Rounds: u.Rounds}
}

func (m *Manager) giveStatuses(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus,
) error {
	_, err := m.giveStatusGroup(ctx, scope, source, granted, false)
	return err
}

// errNotGiven is a due giving the ahead-checks refused: it is never an
// answer to a verb, only the word giveStatusGroup uses inside itself.
var errNotGiven = errors.New("session: a due status was not given")

// giveStatusGroup is [Manager.giveStatuses] told whether the givings are a
// state's (due true) and answering whether any was landed.
//
// A LINE'S STATUS (due false) is all or nothing and refuses the line. A
// STATE'S STATUS (due true) comes due inside a player's walk or a fight's
// turn, and a creature's machine must never be able to refuse a player's verb
// or wedge a fight: one the rules refuse, one with no room, one whose pieces
// the encounter would refuse (rounds or a set down for a receiver in a fight
// or while a walk is held) is NOT GIVEN, checked ahead so that nothing of it
// is shown or landed, and the answer is false with no error. A failure after
// a landing began is an error in both.
func (m *Manager) giveStatusGroup(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus, due bool,
) (bool, error) {
	if len(granted) == 0 {
		return false, nil
	}
	roster, err := scope.enc.Members()
	if err != nil {
		return false, translate(err)
	}
	var answered []askedStatus
	landedAny := false
	landAll := func() error {
		// ROOM IS ASKED FIRST, before the first of these is landed.
		if due {
			if notGiven, err := refuseDueAhead(scope, answered); err != nil {
				return err
			} else if notGiven {
				return errNotGiven
			}
		} else if err := refuseNoRoomAhead(scope, answered); err != nil {
			return err
		}
		// THE RECEIVERS OF ONE STATUS ARE ONE PARTY (rpg-project#989, slice
		// 7h): next to each other in answered, given the same status, none
		// already holding a status that is ignored at a second giving. Every
		// member of a party is landed first, in order; then its pieces are
		// carried out together.
		for i := 0; i < len(answered); {
			if !answered[i].given() {
				i++
				continue
			}
			end := i + 1
			for end < len(answered) && answered[end].given() && answered[end].grant.Grant.ID == answered[i].grant.Grant.ID {
				end++
			}
			party := grantedParty(answered[i:end])
			for _, a := range party {
				landedAny = true
				// Landed on the verb's encounter, mid-verb: the sheets are saved,
				// and the verb commits. A break the giving causes (a status it ends by
				// name, kept up by concentration) is told after it by the giving's
				// record step ([tellGivenRecord]). The giving is
				// told in the landing's record step, after the sheets are saved,
				// once, whichever road gave it (a line, a state, a used thing).
				// A second giving that starts over lands what the rules changed
				// (a heal), arms its count as a first giving does, and is told.
				// A removal the giving's own outcome carries is the receiver's
				// record at the same address being replaced by the fresh delivery
				// (reason replaced): a restart, not an ending, so it is not told
				// as one. What a giving ends elsewhere rides
				// [resolution.Output.Ended], told by land.
				l := &landing{Live: scope.enc}
				if a.told != nil {
					l.Record = tellGivenRecord(*a.told)
				}
				if _, err := m.land(ctx, scope, a.out.Resolved, l); err != nil {
					return fmt.Errorf("status %q for %q: %w", a.grant.Grant.ID, a.grant.Member, err)
				}
				if !a.holdsNothing {
					if err := armOrClear(scope, a.grant); err != nil {
						return err
					}
				}
			}
			if err := carryOutTogether(scope, party); err != nil {
				return err
			}
			i = end
		}
		answered = nil
		return nil
	}
	// notGiven ends the group a state's status was refused ahead for: nothing
	// of it was shown or landed, and the verb goes on.
	notGiven := func(err error) (bool, error) {
		if errors.Is(err, errNotGiven) {
			return landedAny, nil
		}
		return landedAny, err
	}
	for _, g := range granted {
		if slices.ContainsFunc(answered, func(a askedStatus) bool { return a.grant.Member == g.Member }) {
			if err := landAll(); err != nil {
				return notGiven(err)
			}
		}
		asked, refusal, err := m.askStatus(ctx, scope, source, roster, g)
		if err != nil {
			return landedAny, err
		}
		if refusal != nil {
			if due && ctx.Err() == nil {
				// THE RULES REFUSE THIS RECEIVER, or its block does not
				// compile: the group is not given.
				return landedAny, nil
			}
			return landedAny, refusal
		}
		answered = append(answered, asked)
	}
	return notGiven(landAll())
}

// askStatus is the ask half of one giving, shared by every road a status takes:
// the status's block is compiled with the rules ([status.Compile]), and the
// rules are asked whether the receiver takes it ([resolution.GiveStatus]) under
// the application [statusApplicationID] names for this session, status and
// member. Nothing is landed, shown or armed: what it answers is held until the
// caller lands it, or is dropped by a caller that only asked.
//
// Two failures are different things. REFUSAL is the status itself being
// refused: a block that does not compile ([ErrUnknownContent]; launch refuses
// it first, so this is a site changed under a running session) or a receiver
// the rules refuse (one with no sheet in the cast, say), in
// [translateResolution]'s words. ERR is the session's own read of the cast
// failing.
func (m *Manager) askStatus(
	ctx context.Context, scope *writeScope, source string, roster []encounter.Member, g encounter.GrantedStatus,
) (asked askedStatus, refusal error, err error) {
	compiled, compileErr := status.Compile(&status.CompileInput{ID: g.Grant.ID, Status: g.Grant.Status, Until: untilOf(g.Grant.Until)})
	if compileErr != nil {
		return askedStatus{}, fmt.Errorf("%w: status %q: %w", ErrUnknownContent, g.Grant.ID, compileErr), nil
	}
	// THE CAST NOW, per status: what was landed a moment ago is on the
	// sheet the next one is admitted against.
	cast, castErr := announcerSeam{m: m, scope: scope}.boundaryCast(ctx, roster)
	if castErr != nil {
		return askedStatus{}, nil, castErr
	}
	out, giveErr := resolution.GiveStatus(ctx, &resolution.GiveStatusInput{
		Interaction: m.resolutionInput(ctx, scope, resolutionAsk{
			// Machine is absent: giving a status is its own machine.
			Live:         scope.enc,
			Participants: cast,
		}),
		Member:        string(g.Member),
		Library:       compiled.Library,
		StatusID:      compiled.DefinitionID,
		HoldsNothing:  compiled.HoldsNothing,
		Name:          compiled.Name,
		SourceID:      source,
		Source:        statusSourceRef(g.Grant.ID),
		ApplicationID: statusApplicationID(scope.session, g.Grant.ID, g.Member),
		// What the status does when given (a heal): resolution runs it on a
		// first giving, and on a second only when the status says it starts
		// over (Again, below); the sheet it changed lands with the rest of
		// the give.
		WhenGiven: compiled.WhenGiven,
		// What a second giving does, as the author wrote it: handed in
		// unchanged, so the resolution acts on it. The one place it is handed.
		Again: compiled.Again,
	})
	if giveErr != nil {
		return askedStatus{}, fmt.Errorf("status %q for %q: %w", g.Grant.ID, g.Member, translateResolution(giveErr)), nil
	}
	asked = askedStatus{grant: g, out: out, holdsNothing: compiled.HoldsNothing}
	if asked.given() && !compiled.HoldsNothing {
		// ASKED NOW, with the sheets as the rules answered, and told when it lands.
		// A failure here is the session's own and is never a refusal: a state's
		// giving must not be quietly skipped for want of a name.
		told, tellErr := givingToTell(compiled.Name, g,
			statusApplicationID(scope.session, g.Grant.ID, g.Member), compiled.KeptByGiver, out, cast)
		if tellErr != nil {
			return askedStatus{}, nil, tellErr
		}
		asked.told = told
	}
	return asked, nil, nil
}

// statusGivingOf is the status a definition's effect gives its user, or nil
// for one that gives none: the only thing the session reads inside a
// description before a use is paid, to name the application.
func statusGivingOf(definition *combatActions.Definition) *combatActions.StatusGiving {
	if definition == nil || definition.Effect == nil {
		return nil
	}
	return definition.Effect.Status
}

// thingStatusGrant is what a thing's status giving says to give, in the words a
// line's giving is made of: the status's id and block, and the rounds it lasts
// (none: no count of its own), to the member who used the thing. The same
// [encounter.GrantedStatus] a line's row lands as.
func thingStatusGrant(member encounter.MemberID, id string, defined json.RawMessage, rounds int) encounter.GrantedStatus {
	grant := encounter.StatusGrant{ID: id, Status: defined}
	if rounds > 0 {
		grant.Until = &encounter.StatusUntil{Rounds: rounds}
	}
	return encounter.GrantedStatus{Member: member, Grant: grant}
}

// refuseThingStatusAhead asks, BEFORE a use is paid, what a line's giving of
// the same status to the same member would be asked after: the block compiles,
// the rules take it for the member, and a `relocate` piece has room
// ([refuseNoRoomAhead]). The answer is dropped; the use is paid and the status
// is given from what the resolution says is due, never from this. A member who
// already holds a status that says a second giving is ignored is not refused
// here: the resolution refuses a held status in its own sentence, and nothing
// is charged. One whose status starts over is asked room as at a first giving.
func (m *Manager) refuseThingStatusAhead(
	ctx context.Context, scope *writeScope, roster []encounter.Member, member encounter.MemberID, giving *combatActions.StatusGiving,
) error {
	g := thingStatusGrant(member, giving.ID, giving.Defined, giving.Rounds)
	asked, refusal, err := m.askStatus(ctx, scope, string(member), roster, g)
	if err != nil {
		return err
	}
	if refusal != nil {
		return refusal
	}
	if !asked.given() {
		return nil
	}
	return refuseNoRoomAhead(scope, []askedStatus{asked})
}

// maxDuePasses is how many times [Manager.giveDueStatuses] takes what is due
// and gives it in one call. Giving can make more come due (rounds pass,
// creatures wake, a relocation is seen), and two creatures whose states give
// each other's status would otherwise never stop.
const maxDuePasses = 8

// refuseDueAhead is the ahead-check of a state's status, asked before the
// first landing of a group: it answers true when the group is not given.
// Room is asked of every region a `relocate` piece names, as a line's is
// ([refuseNoRoomAhead]); and for a status with a `rounds` or a `relocate`
// piece, every receiver must be outside a fight and the encounter must not be
// paused, because the encounter refuses both there ([encounter.ErrInBubble],
// [encounter.ErrTurnPaused]). A receiver already holding a status that is
// ignored at a second giving is carried out nothing, so is not asked. Errors: only those that
// are not a refusal of the group.
func refuseDueAhead(scope *writeScope, answered []askedStatus) (bool, error) {
	if e := refuseNoRoomAhead(scope, answered); e != nil {
		return true, nil
	}
	for _, a := range answered {
		if !a.given() {
			continue
		}
		for _, act := range a.out.WhenGiven {
			if !act.ForCaller || (act.Kind != status.WhenGivenRounds && act.Kind != status.WhenGivenRelocate) {
				continue
			}
			if scope.enc.Paused() {
				return true, nil
			}
			clock, err := scope.enc.ClockOf(&encounter.ClockOfInput{Member: a.grant.Member})
			if err != nil || ClockKind(clock.Kind) == ClockTurn {
				return true, nil
			}
		}
	}
	return false, nil
}

// giveDueStatuses gives what a creature's machine made due, at once: the
// statuses its states gave on entering them (rpg-project#989, slice 6j), taken
// from the verb's encounter and given as a line's status is, with the
// creature as the source. Givings from one creature entering one state are
// one group, given together as one row's are. Giving can make more come due,
// so it takes and gives again until nothing is due, at most [maxDuePasses]
// times; what is still due then is taken and NOT given.
//
// A due giving that cannot be carried out is not given and the verb goes on
// ([Manager.giveStatusGroup]). The answer is whether anything was given: a
// walk that gave stops there. A failure after a landing began is an error.
func (m *Manager) giveDueStatuses(ctx context.Context, scope *writeScope) (bool, error) {
	gave := false
	for pass := 0; pass < maxDuePasses; pass++ {
		due := scope.enc.TakeDueStatuses()
		if len(due) == 0 {
			return gave, nil
		}
		for _, group := range dueGroups(due) {
			granted := make([]encounter.GrantedStatus, len(group))
			for i, d := range group {
				granted[i] = d.Status
			}
			given, err := m.giveStatusGroup(ctx, scope, string(group[0].By), granted, true)
			if err != nil {
				return gave, err
			}
			gave = gave || given
		}
	}
	// THE BOUND: what is still due is taken, so a save cannot lose it, and not given.
	scope.enc.TakeDueStatuses()
	return gave, nil
}

// dueGroups splits what is due into the groups it is given in: adjacent
// givings from the same creature entering the same state, cut again where a
// receiver would repeat, so a group is asked of the rules whole before any of
// it is landed (the mid-group landing a line's row allows never happens here).
func dueGroups(due []encounter.DueStatus) [][]encounter.DueStatus {
	var groups [][]encounter.DueStatus
	for _, d := range due {
		last := len(groups) - 1
		if last >= 0 {
			cur := groups[last]
			if cur[0].By == d.By && cur[0].State == d.State &&
				!slices.ContainsFunc(cur, func(c encounter.DueStatus) bool { return c.Status.Member == d.Status.Member }) {
				groups[last] = append(cur, d)
				continue
			}
		}
		groups = append(groups, []encounter.DueStatus{d})
	}
	return groups
}

// StatusRefusal is one status a site's line can give that the rules refuse.
type StatusRefusal struct {
	// StatusID is the status's id under the site's `statuses:`.
	StatusID string
	// Path is where the status is set in the site file: `statuses.<id>`.
	Path string
	// Message is the rules' refusal, which names the place inside the status
	// (for example `changes[0].when.skill`) and the words allowed there.
	Message string
}

// CheckContentInput is a compiled site to check, as dungeonspec returns it.
type CheckContentInput struct {
	Dungeon *dungeonspec.Compiled
}

// CheckContentOutput is every refusal the content check found; empty when
// the site would launch.
type CheckContentOutput struct {
	Refusals []StatusRefusal

	// Items is every custom item the rules refuse, in item id order.
	Items []ItemRefusal

	// Coins is every sum a row gives whose unit is no coin the rules know.
	Coins []CoinsRefusal

	// Templates is every stat block whose `lets` the rules refuse, in template
	// id order. A stat block that writes no `lets` is not asked about.
	Templates []TemplateRefusal

	// Activations is every word a table row activates that the rules have no
	// ability for, in word order. A word that IS an ability is never refused,
	// whoever runs the table: a row for an ability its creature lacks is
	// simply never offered.
	Activations []ActivationRefusal
}

// ActivationRefusal is one word a table row says after `activate` that names
// no ability the rules describe.
//
// It has no Path, on purpose: a compiled row no longer knows which line of the
// site file it came from (one behaviour definition compiles into every
// creature that uses it). The host that holds the file places the refusal on
// the row.
type ActivationRefusal struct {
	// Word is the word the row wrote.
	Word string
	// Message says so and lists the words that are abilities.
	Message string
}

// TemplateRefusal is one stat block whose `lets` the rules refuse.
type TemplateRefusal struct {
	// TemplateID is the block's id under the site's `templates:`.
	TemplateID string
	// Path is where it is set in the site file: `templates.<id>.lets`.
	Path string
	// Message is the rules' refusal, which names the stat block and the word.
	Message string
}

// ItemRefusal is one custom item a site can give that the rules refuse.
type ItemRefusal struct {
	// ItemID is the item's id under the site's `customItems:`.
	ItemID string
	// Path is where the item is set in the site file: `customItems.<id>`.
	Path string
	// Message is the rules' refusal, which names the item and the word.
	Message string
}

// CoinsRefusal is one sum of coins a row gives, or a line requires
// (rpg-project#1448), that the rules cannot read.
type CoinsRefusal struct {
	// OptionID is the line or thing the row belongs to.
	OptionID string
	// Amount is the sum as the author wrote it.
	Amount string
	// Message is the refusal, naming the line and the amount.
	Message string
}

// CheckContent is the content check: what [Manager.Launch] refuses in a
// site's content, asked without launching anything, so a studio's save can
// refuse what a launch would. Today it is every status a line of the site
// can give, compiled with the rules ([status.Compile]); a status the rules
// refuse is one [StatusRefusal], in status id order. A status only a game gives
// (a written game's `on[].give`) is read too, its
// path `games.<game>.<status>`. A status that
// compiles is then asked about the place each of its `relocate` pieces names:
// one that is no region of the site (the compiled field's regions) is one more
// [StatusRefusal] for that status, `when_given[N].relocate: "<text>" is not a
// region of this site`, in the order written. It also reads every
// custom item the site carries, on a creature's equipment or on a prop, once
// per item id, with [magicitems.Compile]; an item the rules refuse is one
// [ItemRefusal], in item id order. It also asks the rules ([monster.CheckLets])
// about every stat block that writes `lets`; one the rules refuse is one
// [TemplateRefusal], in template id order. Last it reads every table row of the
// site, a group's rows too, for the words it activates, once per distinct word,
// and asks the rules ([features.NamedAbility]); a word that is no ability is one
// [ActivationRefusal], in word order.
//
// Errors: a nil input or dungeon.
func CheckContent(in *CheckContentInput) (*CheckContentOutput, error) {
	if in == nil || in.Dungeon == nil {
		return nil, fmt.Errorf("check content: %w", ErrNilInput)
	}
	out := &CheckContentOutput{}
	grants := siteStatusGrants(in.Dungeon)
	// THE STATUSES A GAME GIVES are read by the same check, as a line's are: the
	// one reading of what a game gives is [gameStatusesOf]. A status a line also
	// gives is the same status (one id, one body), so the line's stands.
	paths := map[string]string{}
	for _, given := range gameStatusesOf(in.Dungeon.GameTables) {
		if _, byLine := grants[given.ID]; byLine {
			continue
		}
		grants[given.ID] = given
		paths[given.ID] = "games." + gameGiving(in.Dungeon.GameTables, given.ID) + "." + given.ID
	}
	pathOf := func(id string) string {
		if path, ok := paths[id]; ok {
			return path
		}

		return "statuses." + id
	}
	// The regions of the site are the ids the compiled field lists
	// ([dungeonspec.Compiled].Field.Regions, each an [encounter.RegionInput]).
	regions := map[string]bool{}
	for _, r := range in.Dungeon.Field.Regions {
		regions[r.ID] = true
	}
	for _, id := range sortedGrantIDs(grants) {
		// A SITE STATUS MAY NOT TAKE A CONDITION'S ID (rpg-project#1654): the
		// `status:` word reads a held condition by its id too, so a status of
		// the site's own with that id would read true for either. Refused here,
		// the one place every launch and every studio save asks, whether or not
		// the loader was handed the rulebook's names.
		if readableConditions[id] {
			out.Refusals = append(out.Refusals, StatusRefusal{StatusID: id, Path: pathOf(id),
				Message: fmt.Sprintf("`%s` is a condition of the rules; a site's own status needs another id", id)})
			continue
		}
		compiled, err := status.Compile(&status.CompileInput{ID: id, Status: grants[id].Status, Until: untilOf(grants[id].Until)})
		if err != nil {
			out.Refusals = append(out.Refusals, StatusRefusal{StatusID: id, Path: pathOf(id), Message: err.Error()})
			continue
		}
		// Only a status that compiles is asked about its places: the rules
		// know none, so the site is the one that says which exist.
		for i, act := range compiled.WhenGiven {
			if act.Kind == status.WhenGivenRelocate && !regions[act.Text] {
				out.Refusals = append(out.Refusals, StatusRefusal{StatusID: id, Path: pathOf(id),
					Message: fmt.Sprintf("when_given[%d].relocate: %q is not a region of this site", i, act.Text)})
			}
		}
	}
	out.Coins = siteCoinRefusals(in.Dungeon)
	items := siteItemGrants(in.Dungeon)
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: items[id].Item}); err != nil {
			out.Items = append(out.Items, ItemRefusal{ItemID: id, Path: "customItems." + id, Message: err.Error()})
		}
	}
	templateIDs := make([]string, 0, len(in.Dungeon.Templates))
	for id, spec := range in.Dungeon.Templates {
		if len(spec.Lets) > 0 {
			templateIDs = append(templateIDs, id)
		}
	}
	sort.Strings(templateIDs)
	for _, id := range templateIDs {
		lets, err := letsOf(in.Dungeon.Templates[id])
		if err == nil {
			err = monster.CheckLets(&monster.CheckLetsInput{ID: id, Lets: lets})
		}
		if err != nil {
			out.Templates = append(out.Templates, TemplateRefusal{TemplateID: id, Path: "templates." + id + ".lets", Message: err.Error()})
		}
	}
	for _, word := range siteActivations(in.Dungeon) {
		if _, ok := features.NamedAbility(word); !ok {
			out.Activations = append(out.Activations, ActivationRefusal{
				Word: word,
				Message: fmt.Sprintf("a table row says `activate: %s`, and the rules describe no ability by that word; it is one of %s",
					word, strings.Join(features.NamedAbilities(), ", ")),
			})
		}
	}
	return out, nil
}

// refuseLaunchContent is the content check as launch asks it: the first
// refusal, statuses before items, then a table row's activation, as
// [ErrUnknownContent] naming the status, item or word and the rules' words.
// A stat block the rules cannot run is refused later, when its creature is
// assembled, as [ErrInvalidWorld]: that refusal is not this function's.
func refuseLaunchContent(dungeon *dungeonspec.Compiled) error {
	checked, err := CheckContent(&CheckContentInput{Dungeon: dungeon})
	if err != nil {
		return err
	}
	if len(checked.Refusals) > 0 {
		r := checked.Refusals[0]
		return fmt.Errorf("%w: status %q at %s: %s", ErrUnknownContent, r.StatusID, r.Path, r.Message)
	}
	if len(checked.Items) > 0 {
		r := checked.Items[0]
		return fmt.Errorf("%w: item %q at %s: %s", ErrUnknownContent, r.ItemID, r.Path, r.Message)
	}
	if len(checked.Coins) > 0 {
		r := checked.Coins[0]
		return fmt.Errorf("%w: coins %q at line %q: %s", ErrUnknownContent, r.Amount, r.OptionID, r.Message)
	}
	if len(checked.Activations) > 0 {
		r := checked.Activations[0]
		return fmt.Errorf("%w: %s", ErrUnknownContent, r.Message)
	}
	return nil
}

// siteActivations is every word a table row of the compiled site activates,
// once each, in word order. Rows are found by walking the compiled form for
// [encounter.Answer]; the walk does not descend into a match, so the rows
// inside a group row, to any depth, are walked by hand.
func siteActivations(dungeon *dungeonspec.Compiled) []string {
	words := map[string]struct{}{}
	var visit func(row encounter.Answer)
	visit = func(row encounter.Answer) {
		if row.Activate != "" {
			words[row.Activate] = struct{}{}
		}
		for _, inner := range row.Rows {
			visit(inner)
		}
	}
	walkCompiled(dungeon, reflect.TypeOf(encounter.Answer{}), func(v reflect.Value) {
		visit(v.Interface().(encounter.Answer))
	})
	return slices.Sorted(maps.Keys(words))
}

// gameGiving is the id of the first game that gives the status: the name a
// refusal's path says. gameStatusesOf finds what is given; this finds who gives it.
func gameGiving(tables []dungeonspec.CompiledGameTable, status string) string {
	for _, table := range tables {
		if written := table.Game.Written; written != nil {
			for _, effect := range written.On {
				if effect.Give != nil && effect.Give.Status == status {
					return table.Game.ID
				}
			}
		}
	}

	return ""
}

// siteStatusGrants is every status any line of the compiled site can give,
// by id: found by walking the compiled form for [encounter.StatusGrant], so a
// line on a creature, a faction or a thing is never missed.
func siteStatusGrants(dungeon *dungeonspec.Compiled) map[string]encounter.StatusGrant {
	found := map[string]encounter.StatusGrant{}
	walkCompiled(dungeon, reflect.TypeOf(encounter.StatusGrant{}), func(v reflect.Value) {
		g := v.Interface().(encounter.StatusGrant)
		found[g.ID] = g
	})
	return found
}

// siteItemGrants is every custom item the compiled site carries, by id: a
// creature's equipment and a placed prop's item, found the same way as the
// statuses. An item named twice is one entry.
func siteItemGrants(dungeon *dungeonspec.Compiled) map[string]encounter.ItemGrant {
	found := map[string]encounter.ItemGrant{}
	walkCompiled(dungeon, reflect.TypeOf(encounter.ItemGrant{}), func(v reflect.Value) {
		g := v.Interface().(encounter.ItemGrant)
		found[g.ID] = g
	})
	return found
}

// walkCompiled calls found for every value of type grantType in the compiled
// site, without descending into it.
func walkCompiled(dungeon *dungeonspec.Compiled, grantType reflect.Type, found func(reflect.Value)) {
	walkValue(reflect.ValueOf(dungeon), grantType, found)
}

// walkValue is [walkCompiled] from any value: found is called for every value
// of type grantType inside root, without descending into it.
func walkValue(root reflect.Value, grantType reflect.Type, found func(reflect.Value)) {
	seen := map[uintptr]bool{}
	var walk func(v reflect.Value)
	walk = func(v reflect.Value) {
		switch v.Kind() {
		case reflect.Pointer:
			if v.IsNil() || seen[v.Pointer()] {
				return
			}
			seen[v.Pointer()] = true
			walk(v.Elem())
		case reflect.Interface:
			if !v.IsNil() {
				walk(v.Elem())
			}
		case reflect.Struct:
			if v.Type() == grantType {
				found(v)
				return
			}
			for i := 0; i < v.NumField(); i++ {
				if v.Type().Field(i).IsExported() {
					walk(v.Field(i))
				}
			}
		case reflect.Slice, reflect.Array:
			for i := 0; i < v.Len(); i++ {
				walk(v.Index(i))
			}
		case reflect.Map:
			iter := v.MapRange()
			for iter.Next() {
				walk(iter.Value())
			}
		}
	}
	walk(root)
}

func sortedGrantIDs(grants map[string]encounter.StatusGrant) []string {
	ids := make([]string, 0, len(grants))
	for id := range grants {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
