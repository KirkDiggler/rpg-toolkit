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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/ammunition"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/armor"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/items"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/packs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resolution"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tools"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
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
// A receiver-kept status is named by session, status and receiver. A status
// kept by its giver is named by session, status and giver, and all receivers
// of one row or state share that application. The rules answer `again` for
// that application: ignored answers are skipped whole; a restart is told,
// runs its when-given pieces and replaces the count at the keeper.
//
// The encounter tells each given receiver at their own status address.
// The giver's coordinator is not a received benefit. This seam passes facts
// to the encounter, including each piece, and never selects an audience.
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
// [statusSourceRef] builds it.
const (
	statusRefModule = "site"
	statusRefType   = "statuses"
)

// statusSourceRef is the ref a giving's shown pieces name as their Cause
// ([carryOutTogether]): the status by id, under `site:statuses`. A site
// writes no status words (rpg-project#1932); this names the giving, not a
// status the site holds.
func statusSourceRef(id string) core.Ref {
	return core.Ref{Module: statusRefModule, Type: statusRefType, ID: id}
}

// statusOriginOfGiving is what a giving on the statuses path records it
// came from: from, the origin its caller states for a road the encounter
// names none on (a thing's ref, a table's sitting), else the encounter's
// origin ([statusOriginOf]). A giving that names neither is refused by the
// rules, which record no status without its origin (rpg-project#1932).
func statusOriginOfGiving(g encounter.GrantedStatus, from status.Origin) status.Origin {
	if !from.IsZero() {
		return from
	}
	return statusOriginOf(g.From)
}

// statusOriginOf is the rules' origin of the encounter's ([status.Origin]
// of [encounter.StatusOrigin]), kind for kind: a prop, a member; the zero
// origin for none. A kind the rules do not know passes through as written
// and is refused by the rules, naming it.
func statusOriginOf(from encounter.StatusOrigin) status.Origin {
	switch from.Kind {
	case "":
		return status.Origin{}
	case encounter.StatusOriginProp:
		return status.OriginOfProp(from.ID)
	case encounter.StatusOriginMember:
		return status.OriginOfMember(from.ID)
	default:
		return status.Origin{Kind: status.OriginKind(from.Kind), ID: from.ID}
	}
}

// RulebookStatusNames is the rulebook's readable statuses, id to the name players
// see, for a host to pass as readback.OfInput.RulebookStatuses beside its
// senders (rpg-project#1654), so a read-back names a rulebook status as
// players see it. A plain map, which that field takes as it is.
func RulebookStatusNames() map[string]string {
	statuses := rulebookStatuses()
	out := make(map[string]string, len(statuses))
	for id, st := range statuses {
		out[id] = st.Title
		if st.Title == "" {
			out[id] = st.Name
		}
	}

	return out
}

// ToolNames returns a fresh map from full rulebook tool refs to display names.
// Hosts pass it as dungeonspec.LoadInput.Tools and readback.OfInput.Tools:
// a rolled lock's tool is a full tool ref or an item the site declares.
func ToolNames() map[string]string {
	out := make(map[string]string, len(tools.All))
	for id, tool := range tools.All {
		ref := core.Ref{Module: refs.Module, Type: refs.TypeTools, ID: id}
		out[ref.String()] = tool.Name
	}

	return out
}

// ItemNames returns a fresh map from full rulebook item refs to display names,
// for dungeonspec's item validation and read-back. Tools have both a tools
// ref and the equipment ref used by the character's carried inventory.
func ItemNames() map[string]string {
	out := make(map[string]string)
	add := func(entry equipment.Equipment) {
		for _, kind := range equipmentRefTypes[entry.EquipmentType()] {
			ref := core.Ref{Module: refs.Module, Type: kind, ID: entry.EquipmentID()}
			out[ref.String()] = entry.EquipmentName()
		}
	}
	for _, row := range weapons.All {
		add(&row)
	}
	for _, row := range armor.All {
		add(&row)
	}
	for _, row := range tools.All {
		add(&row)
	}
	for _, row := range packs.All {
		add(&row)
	}
	for _, row := range items.All {
		add(&row)
	}
	for _, row := range ammunition.StandardAmmunition {
		add(row)
	}
	return out
}

// equipmentRefTypes is the same agreement for advertised and resolved refs.
var equipmentRefTypes = map[shared.EquipmentType][]core.Type{
	shared.EquipmentTypeWeapon:     {refs.TypeWeapons},
	shared.EquipmentTypeArmor:      {refs.TypeArmor},
	shared.EquipmentTypeTool:       {refs.TypeTools, refs.TypeEquipment},
	shared.EquipmentTypePack:       {refs.TypeEquipment},
	shared.EquipmentTypeItem:       {refs.TypeEquipment},
	shared.EquipmentTypeAmmunition: {refs.TypeEquipment},
}

// rulebookItemByRef resolves the inventory entry; matching its id alone is
// not enough. Refusals name the whole ref the caller supplied.
func rulebookItemByRef(raw string) (equipment.Equipment, error) {
	ref, err := core.ParseString(raw)
	if err != nil {
		return nil, fmt.Errorf("item %q: %w: %v", raw, ErrBadRef, err)
	}
	if ref.Module != refs.Module {
		return nil, fmt.Errorf("item %q: %w: not a %s ref", raw, ErrUnknownContent, refs.Module)
	}
	entry, err := equipment.GetByID(ref.ID)
	if err != nil {
		return nil, fmt.Errorf("item %q: %w: %v", raw, ErrUnknownContent, err)
	}
	if !slices.Contains(equipmentRefTypes[entry.EquipmentType()], ref.Type) {
		return nil, fmt.Errorf("item %q: %w: %s is not a ref type for %s", raw, ErrUnknownContent, ref.Type, entry.EquipmentType())
	}
	return entry, nil
}

// relocationCause is the ref a relocation names to those who watch it: the
// one a row's own `relocate:` names (encounter/passage.go, `relocateCause`).
// It is told to every observer of either end, so it never spells the
// destination or the status: the status's own ref would tell someone who only
// saw a member leave where they went.
var relocationCause = core.Ref{Module: "dnd5e", Type: "consequences", ID: "relocate"}

// statusApplicationID is one giver's giving of one status to one member for
// one run: the link a member-ended status is held under on the statuses
// path. It names the GIVER (the origin a giving records: a member, a prop, a
// table, a thing's user), so two givers' givings are two holdings and the
// status's own again decides what the second does (stacks, one applies,
// starts over, refused); the same giver giving again gives under the same
// link, as before. A deepening status is the one exception: each giving of
// it is its own occurrence ([writeScope.givingApplicationID]).
func statusApplicationID(session, statusID string, member encounter.MemberID, giver string) string {
	return fmt.Sprintf("status:%s:%s:%s:%s", session, statusID, member, giver)
}

// keptStatusApplicationID is disjoint from every member-ended status ID;
// length prefixes make even delimiter-bearing names unambiguous.
func keptStatusApplicationID(session, statusID, giver string) string {
	return fmt.Sprintf("kept-status:%d:%s:%d:%s:%s", len(session), session, len(statusID), statusID, giver)
}

// askedStatus is one receiver's answer. One landing belongs to each giving,
// carried on its first given receiver, not copied to the rest of the party.
type askedStatus struct {
	grant   encounter.GrantedStatus
	answer  resolution.GiveStatusReceiverOutcome
	landing *statusLanding
}

type statusLanding struct {
	resolved     *resolution.Output
	told         []encounter.ActivationResult
	application  string
	keeper       encounter.MemberID
	holdsNothing bool
	// deepened says the keeper's answer deepened a copy it already held
	// ([resolution.GiveStatusReceiverOutcome.Deepened]): this giving holds
	// nothing under its own application, so it arms no rounds of its own.
	deepened bool
	// carried is the giving whose when-given acts this verb carries out
	// ([landing.Carried]).
	carried whenGivenCarried
}

// given reports whether the receiver's answer is carried out. An ignored
// holder and a newcomer the standing giving excludes are both skipped whole.
func (a askedStatus) given() bool {
	return !a.answer.NotGivenGivingStands && (!a.answer.AlreadyHeld || a.answer.StartedOver)
}

// armGivingRounds arms a giving's own until, if it has
// one, as the [status.CountRounds] count on its keeper, labelled by the
// status's id ([landing.ArmGivingAfter]).
func armGivingRounds(enc *encounter.Encounter, grant encounter.StatusGrant, keeper encounter.MemberID, application string) error {
	if grant.Until == nil || grant.Until.Rounds <= 0 {
		return nil
	}
	return enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
		Member: keeper, Status: grant.ID, Application: application, Count: status.CountRounds, Rounds: grant.Until.Rounds,
	})
}

var errNoStatusAtApplication = errors.New("no site status record at that application address")

// statusIDAtApplication reads, from the named sheet's statuses, the status
// held under application as its link: its id is the label, a site's status
// and the rulebook's alike (a keeper's `<id>-kept` record is labelled by the
// status it keeps, [status.KeptStatusOf]); none held there is
// [errNoStatusAtApplication]. The application id stays opaque.
func (m *Manager) statusIDAtApplication(ctx context.Context, scope *writeScope, member, application string) (string, error) {
	held, err := m.storedStatusesOf(ctx, scope, member)
	if err != nil {
		return "", err
	}
	for _, d := range held {
		if d.Link != application {
			continue
		}
		// A keeper holds the giving's `<id>-kept` record under its link:
		// the count is the status it keeps, labelled by that status's id.
		if kept, ok := status.KeptStatusOf(d.ID); ok {
			return kept, nil
		}
		return d.ID, nil
	}
	return "", errNoStatusAtApplication
}

// storedStatusesOf is the named member's stored statuses, a monster's from
// the session record and a character's from its sheet.
func (m *Manager) storedStatusesOf(ctx context.Context, scope *writeScope, member string) ([]status.Data, error) {
	if npc, ok := npcSheet(scope.data, member); ok {
		return npc.Statuses, nil
	}
	sheet, err := m.sheetsFor(scope).load(ctx, "count holder", member)
	if err != nil {
		return nil, err
	}
	return sheet.Statuses, nil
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
		for _, act := range a.answer.WhenGiven {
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
	pieces := callerPieces(party[0].answer.WhenGiven)
	for _, a := range party[1:] {
		if !slices.Equal(callerPieces(a.answer.WhenGiven), pieces) {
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

// giveStatuses gives what a row landed, on the verb's scope. source is who or
// what the line was said to or done to.
//
// An ordinary party's distinct, receiver-only answers are asked together,
// before any land (rpg-project#990). One kept giving is also all or nothing
// for its receivers, through one ask. Nothing is asked against stale sheets:
// a repeated receiver or an earlier answer changing another member's sheet
// cuts the ordinary batch. A kept giving can read or change its giver and
// members it does not name, so it lands by itself between asks.
// A pending scale also cuts the batch: it can end a benefit on another sheet.
// A plain store keeps any earlier landing if a later ask refuses.
func (m *Manager) giveStatuses(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus,
) error {
	_, err := m.giveStatusGroup(ctx, scope, source, granted, statusFromLine, status.Origin{})
	return err
}

// errNotGiven is a due giving the ahead-checks refused: it is never an
// answer to a verb, only the word giveStatusGroup uses inside itself.
var errNotGiven = errors.New("session: a due status was not given")

// statusRoad is the way a giving came: a line said, a creature's state, a
// thing used, or a table game's sitting. A table's giving is given as a
// line's is; it differs only in what it records it came from.
type statusRoad uint8

const (
	statusFromLine statusRoad = iota
	statusFromState
	statusFromThing
	statusFromTable
)

// giveStatusGroup gives the batch and answers whether any giving landed.
//
// A LINE'S STATUS is all or nothing and refuses the line. A STATE'S STATUS
// comes due inside a player's walk or a fight's
// turn, and a creature's machine must never be able to refuse a player's verb
// or wedge a fight: one the rules refuse, one with no room, one whose pieces
// the encounter would refuse (rounds or a set down for a receiver in a fight
// or while a walk is held) is NOT GIVEN, checked ahead so that nothing of it
// is shown or landed, and the answer is false with no error. A failure after
// a landing began is an error in both.
//
// A STATUS THE RULES CANNOT GIVE AT ALL (its world entry broken or gone,
// [ErrUnknownContent]; the world's list is live, so it can break after launch)
// keeps that law on a state's road: the player's verb goes on and the giving
// does not happen, for it is not the player's doing and they cannot fix it.
// It is never silent: the fault is told to the host, naming the creature, the
// status and the rules' words ([Manager.logStatusNotGiven], rpg-project#1932).
// Every other road refuses it as the verb's own failure.
func (m *Manager) giveStatusGroup(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus, road statusRoad,
	from status.Origin,
) (bool, error) {
	due := road == statusFromState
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
				// The first given receiver carries the one landing. Restarts
				// tell retained benefits here and dropped benefits in land's
				// ordinary Resolved.Ended path.
				if a.landing == nil {
					continue
				}
				landedAny = true
				if err := m.landStatus(ctx, scope, a.grant.Grant, a.landing); err != nil {
					return err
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
	asRefusal := func(err error) (bool, error) {
		if due && ctx.Err() == nil {
			if errors.Is(err, ErrUnknownContent) {
				m.logStatusNotGiven(source, granted[0].Grant.ID, err)
			}
			return landedAny, nil
		}
		return landedAny, err
	}
	for len(granted) != 0 {
		compiled, err := shapeOfGiving(scope, granted[0].Grant)
		if err != nil {
			return asRefusal(err)
		}
		n := 1
		if compiled.KeptByGiver && road != statusFromThing {
			n = len(keptReceivers(granted))
		}
		if len(answered) != 0 && (compiled.KeptByGiver || pendingStatusConflicts(answered, granted[0].Member)) {
			if err := landAll(); err != nil {
				return notGiven(err)
			}
		}
		asked, refusal, err := m.askGiving(ctx, scope, source, roster, granted[:n], compiled, road, from)
		if err != nil {
			return landedAny, err
		}
		if refusal != nil {
			return asRefusal(refusal)
		}
		answered = append(answered, asked...)
		if compiled.KeptByGiver {
			if err := landAll(); err != nil {
				return notGiven(err)
			}
		}
		granted = granted[n:]
	}
	return notGiven(landAll())
}

// logStatusNotGiven tells the host, as an error on its Logger, that a
// creature's state could not give status: the rules cannot give it at all
// (its world entry broken or gone), so the player's verb went on without it
// ([Manager.giveStatusGroup]). It names the creature, the status, whether
// its entry is on the world's list and does not compile ([status.ErrBroken];
// false for one gone from the list) and the rules' words (cause); players are
// told nothing.
func (m *Manager) logStatusNotGiven(creature, statusID string, cause error) {
	m.log().Error("status not given",
		"creature", creature, "status", statusID, "broken", errors.Is(cause, status.ErrBroken), "cause", cause.Error())
}

func (m *Manager) landStatus(ctx context.Context, scope *writeScope, grant encounter.StatusGrant, status *statusLanding) error {
	l := &landing{Live: scope.enc, Carried: status.carried}
	if len(status.told) != 0 {
		l.Record = tellGivenRecord(status.told)
	}
	// A deepened giving filled the copy the first giving holds, and holds
	// nothing under its own application: there is no count of its own to
	// clear or arm (rpg-project#2000).
	if !status.holdsNothing && !status.deepened {
		// TWO OWNERS, TWO KINDS OF COUNT. What an earlier giving under the
		// same application left running is cleared first (an application id
		// can be reused), so a stale count cannot end the new holding. A
		// count the status's own words start is the rules', reported as a
		// round count change that land applies next (a giving that starts
		// over has the replaced holding's counts cleared there).
		// Then THIS GIVING'S OWN UNTIL, which is the line's and never the
		// status's (launch compiles the status without it,
		// [siteStatuses.add]), is armed after them under [status.CountRounds],
		// the count every status ends on: at a first giving and at one that
		// starts over alike. The session owns that count; the rules arm none
		// for it, since the status they hold names no until.
		l.ArmGiving = func(enc *encounter.Encounter) error {
			return enc.ClearStatusLapse(&encounter.ClearStatusLapseInput{Application: status.application})
		}
		l.ArmGivingAfter = func(enc *encounter.Encounter) error {
			return armGivingRounds(enc, grant, status.keeper, status.application)
		}
	}
	if _, err := m.land(ctx, scope, status.resolved, l); err != nil {
		return fmt.Errorf("status %q for %q: %w", grant.ID, status.keeper, err)
	}
	return nil
}

// pendingStatusConflicts checks the ordinary batch. The next ask may reuse a
// receiver, or read some other member an earlier ordinary answer changed or
// whose benefit that answer's scale could end.
func pendingStatusConflicts(asked []askedStatus, next encounter.MemberID) bool {
	for _, a := range asked {
		if a.grant.Member == next {
			return true
		}
		if a.landing == nil {
			continue
		}
		out := a.landing.resolved
		if statusCountMayLapse(out) {
			return true
		}
		member := string(a.grant.Member)
		if slices.ContainsFunc(out.DirtyCharacters, func(c *character.Data) bool { return c != nil && c.ID != member }) ||
			slices.ContainsFunc(out.DirtyMonsters, func(m *monster.Data) bool { return m != nil && m.ID != member }) {
			return true
		}
	}
	return false
}

// keptReceivers is the contiguous delivery of the same grant, in encounter
// order. A repeat receiver begins a different delivery rather than appearing
// twice in one resolution ask.
func keptReceivers(granted []encounter.GrantedStatus) []encounter.GrantedStatus {
	first := granted[0]
	seen := map[encounter.MemberID]bool{first.Member: true}
	for i, g := range granted[1:] {
		if seen[g.Member] || !sameStatusGrant(first.Grant, g.Grant) {
			return granted[:i+1]
		}
		seen[g.Member] = true
	}
	return granted
}

func sameStatusGrant(a, b encounter.StatusGrant) bool {
	if a.ID != b.ID || a.To != b.To || !reflect.DeepEqual(a.With, b.With) {
		return false
	}
	if a.Until == nil || b.Until == nil {
		return a.Until == b.Until
	}
	return a.Until.Rounds == b.Until.Rounds
}

// shapeOfGiving is what a giving of grant is, as askGiving needs it before it
// asks: its name, whether it is kept by its giver, whether it holds nothing.
// It is read from the game's status, as launch compiled it
// ([launchStatuses]): its Title, its keeper's record
// ([status.Game.KeptRecordOf]) and Fleeting. Nothing is compiled at the
// giving.
//
// Errors: the game cannot be built, does not have the status
// ([ErrUnknownContent]), or gives it with a refusal.
func shapeOfGiving(scope *writeScope, grant encounter.StatusGrant) (*givingShape, error) {
	game, err := scope.game()
	if err != nil {
		return nil, err
	}
	if !game.Has(grant.ID) {
		return nil, fmt.Errorf("%w: status %q is not the game's", ErrUnknownContent, grant.ID)
	}
	_, kept := game.KeptRecordOf(grant.ID)
	// The holes a giving fills are filled with stand-ins, and the place
	// with the giving's own ([givingPlace]): only the status's own words are
	// read here, never what it was given with.
	place, err := givingPlace(grant)
	if err != nil {
		return nil, err
	}
	with := map[string]any{status.GiverHole: "giver", status.LinkHole: "giving"}
	if place != "" {
		with[status.PlaceHole] = place
	}
	given, err := game.Give(&status.GiveInput{ID: grant.ID, With: with})
	if err != nil {
		return nil, fmt.Errorf("%w: status %q: %w", ErrUnknownContent, grant.ID, err)
	}
	return &givingShape{Name: given.Status.Title, KeptByGiver: kept, HoldsNothing: given.Status.Fleeting}, nil
}

// givingShape is what a giving is, as [shapeOfGiving] reads it off the
// game's status.
type givingShape struct {
	// Name is the status's title, what its telling names it by.
	Name string
	// KeptByGiver says the giver keeps a record of it ([status.Game.KeptRecordOf]).
	KeptByGiver bool
	// HoldsNothing says it is fleeting: given, it holds nothing to tell.
	HoldsNothing bool
}

// askGivingOnStatuses is [Manager.askGiving] on the statuses path: the
// status is given by id from the session's game under the giving's
// application as its link ([resolution.GiveStatusInput]: StatusID,
// ApplicationID, the giver as SourceID), and what a second giving does is
// the status's own again, answered by the rules. A kept status's receivers
// share the application, and the rules give the keeper's record to the giver
// once a receiver took it. Each receiver's answer carries the address it
// holds the status at, which is what is told.
func (m *Manager) askGivingOnStatuses(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus, shape *givingShape,
	road statusRoad, from status.Origin, keeper encounter.MemberID, application string, game *status.Game,
	cast []resolution.Participant,
) (asked []askedStatus, refusal error, err error) {
	g := granted[0]
	place, err := givingPlace(g.Grant)
	if err != nil {
		return nil, nil, err
	}
	in := &resolution.GiveStatusInput{
		Game: game,
		Interaction: m.resolutionInput(ctx, scope, resolutionAsk{
			// Machine is absent: giving a status is its own machine.
			Live:         scope.enc,
			Participants: cast,
		}),
		Member:   string(g.Member),
		StatusID: g.Grant.ID,
		SourceID: source,
		// WHAT GAVE IT is recorded on the status ([status.FromHole]): the
		// line's owner or the state's creature, as the encounter named it,
		// or what the caller states, a used thing's ref or the table's
		// sitting ([statusOriginOfGiving]). No Source: the status is named
		// by its id alone, never as its own origin.
		From:          statusOriginOfGiving(g, from),
		ApplicationID: application,
		// WHERE A RELOCATING STATUS SETS ITS HOLDER DOWN is the giving's
		// ([givingPlace]): one world status sets down wherever each site's
		// giving says. Whether the status needs one is the rules'.
		Place: place,
		// A THING A PLAYER USED IS A CHOSEN GIVING: when every receiver
		// would refuse it, the rules refuse it in their words
		// ([resolution.ErrSecondGivingRefused]). A state's giving is never
		// chosen and stays silent. A line's road is not marked yet: its
		// giving is the creature's answer, landed after the line is said.
		Chosen: road == statusFromThing,
	}
	if shape.KeptByGiver && road != statusFromThing {
		in.Member = ""
		in.Members = make([]string, len(granted))
		for i, receiver := range granted {
			in.Members[i] = string(receiver.Member)
		}
	}
	out, giveErr := resolution.GiveStatus(ctx, in)
	if giveErr != nil {
		return nil, statusGivingRefusal(giveErr, g, len(granted)), nil
	}
	answers, err := readStatusAnswersOnStatuses(source, granted, shape, keeper, application, out)
	return answers, nil, err
}

// readStatusAnswersOnStatuses reads a giving's answers: every answer, ordinary or kept, is one of out.Receivers, and
// each given receiver is told at the address its answer names, naming its
// giver (source) and what it was given with ([givingTold]).
func readStatusAnswersOnStatuses(
	source string, granted []encounter.GrantedStatus, shape *givingShape, keeper encounter.MemberID, application string,
	out *resolution.GiveStatusOutput,
) ([]askedStatus, error) {
	if len(out.Receivers) != len(granted) {
		return nil, fmt.Errorf("status %q: rules answered for %d of %d receivers", granted[0].Grant.ID, len(out.Receivers), len(granted))
	}
	landing := &statusLanding{resolved: out.Resolved, keeper: keeper, application: application,
		holdsNothing: shape.HoldsNothing,
		// Its receivers' when-given acts are this verb's to carry out, over
		// their answers ([carryOutTogether]).
		carried: whenGivenCarried{Status: granted[0].Grant.ID}}
	for _, receiver := range granted {
		landing.carried.Holders = append(landing.carried.Holders, string(receiver.Member))
	}
	asked := make([]askedStatus, len(granted))
	first := -1
	for i, answer := range out.Receivers {
		g := granted[i]
		if answer.Member != string(g.Member) {
			return nil, fmt.Errorf("status %q: rules answered for %q rather than %q", g.Grant.ID, answer.Member, g.Member)
		}
		asked[i] = askedStatus{grant: g, answer: answer}
		if answer.Deepened != nil && g.Member == keeper {
			landing.deepened = true
		}
		if !asked[i].given() {
			continue
		}
		if first == -1 {
			first = i
		}
		// A giving at the top of a deepening status changed nothing (the
		// rules' report, [generic.Deepened.Unchanged]). With no level on
		// the beat (G5), telling it would read as a real dose, so it is
		// landed (nothing changes) and not told.
		unchanged := answer.Deepened != nil && answer.Deepened.Unchanged()
		if !shape.HoldsNothing && !unchanged {
			told, err := addressedGivingToTell(shape.Name, g, answer)
			if err != nil {
				return nil, err
			}
			told.Giver, told.Given = givingTold(source, *told.Address, out.Effects)
			landing.told = append(landing.told, *told)
		}
	}
	if first >= 0 {
		asked[first].landing = landing
	}
	return asked, nil
}

// askStatus is the single-receiver preview used by a table or a used thing.
func (m *Manager) askStatus(
	ctx context.Context, scope *writeScope, source string, roster []encounter.Member, g encounter.GrantedStatus, road statusRoad,
	from status.Origin,
) (asked askedStatus, refusal error, err error) {
	compiled, refusal := shapeOfGiving(scope, g.Grant)
	if refusal != nil {
		return askedStatus{}, refusal, nil
	}
	answers, refusal, err := m.askGiving(ctx, scope, source, roster, []encounter.GrantedStatus{g}, compiled, road, from)
	if err != nil || refusal != nil {
		return askedStatus{}, refusal, err
	}
	return answers[0], nil, nil
}

// askGiving asks the rules for one application without landing, showing or
// arming it. A rules refusal is translated separately from a fault reading
// the cast or preparing an address to tell.
func (m *Manager) askGiving(
	ctx context.Context, scope *writeScope, source string, roster []encounter.Member,
	granted []encounter.GrantedStatus, compiled *givingShape, road statusRoad, from status.Origin,
) (asked []askedStatus, refusal error, err error) {
	g := granted[0]
	keeper := g.Member
	// THE CAST NOW, per status: what was landed a moment ago is on the
	// sheet the next one is admitted against.
	cast, castErr := announcerSeam{m: m, scope: scope}.boundaryCast(ctx, roster)
	if castErr != nil {
		return nil, nil, castErr
	}
	game, err := scope.game()
	if err != nil {
		return nil, nil, err
	}
	application, err := scope.givingApplicationID(game, g.Grant.ID, g.Member, source)
	if err != nil {
		return nil, nil, err
	}
	if compiled.KeptByGiver && road != statusFromThing {
		keeper = encounter.MemberID(source)
		application = keptStatusApplicationID(scope.session, g.Grant.ID, source)
	}
	// Launch gathers every status a site writes into the world's list, so a
	// status the game does not have is one an author took off the list
	// while the run goes on: one name is one status (rpg-project#1932), so
	// the line's block is not given in its place; the giving is refused,
	// naming it.
	if !game.Has(g.Grant.ID) {
		return nil, fmt.Errorf("%w: status %q is not on this world's list", ErrUnknownContent, g.Grant.ID), nil
	}
	return m.askGivingOnStatuses(ctx, scope, source, granted, compiled, road, from, keeper, application, game, cast)
}

// missingStatusKeeperSheet distinguishes a giver refusal for the table while
// keeping ErrNoSheet as the host-facing error.
type missingStatusKeeperSheet struct{ error }

func (e missingStatusKeeperSheet) Unwrap() error { return e.error }

// secondGivingRefusal is a chosen giving the rules refused because its
// receiver already holds the status ([resolution.ErrSecondGivingRefused]),
// as a held-status refusal of the use ([CannotActivateError]) in the
// rules' words, carried on [resolution.SecondGivingRefusedError]. A refusal
// that carries none (no such door today) reads as the error's whole text,
// never as an empty sentence.
//
// A BACKSTOP: both doors that make a chosen giving ask the rules first and
// refuse in their words before anything is paid ([refuseSecondGivingAhead]
// for a thing, the cast's offered refusal for a spell, both
// [status.Game.RefusesGiving]), so no verb reaches this; its reading is
// pinned by TestASecondGivingRefusalReadsTheRulesWords.
func secondGivingRefusal(err error) error {
	words := err.Error()
	var refused *resolution.SecondGivingRefusedError
	if errors.As(err, &refused) {
		words = refused.Words
	}
	return &CannotActivateError{Reason: words, cause: fmt.Errorf("%w: %w", resolution.ErrActivationRefused, err)}
}

func statusGivingRefusal(err error, first encounter.GrantedStatus, receivers int) error {
	if errors.Is(err, resolution.ErrSecondGivingRefused) {
		return secondGivingRefusal(err)
	}
	if errors.Is(err, resolution.ErrNoStatusKeeperSheet) {
		err = missingStatusKeeperSheet{fmt.Errorf("%w: %v", ErrNoSheet, err)}
	} else {
		err = translateResolution(err)
	}
	if receivers > 1 {
		return fmt.Errorf("giving status %q: %w", first.Grant.ID, err)
	}
	return fmt.Errorf("status %q for %q: %w", first.Grant.ID, first.Member, err)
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
// line's giving is made of: the status's id, which the game's world list owns
// the words of, and the rounds it lasts (none: no count of its own), to the
// member who used the thing. The same [encounter.GrantedStatus] a line's row
// lands as.
func thingStatusGrant(member encounter.MemberID, id string, rounds int) encounter.GrantedStatus {
	grant := encounter.StatusGrant{ID: id}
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
//
// A thing's giving names a status the GAME has, by id: a rulebook status
// (rage's `raging`), accepted as it is, or a world's entry, asked of the
// game like a line's. A status the game does not have is refused by name
// ([refuseUnknownGiving]). It asks the game, not the rulebook alone, or a
// world-by-id giving would be refused (rpg-project#1932).
func (m *Manager) refuseThingStatusAhead(
	ctx context.Context, scope *writeScope, roster []encounter.Member, member encounter.MemberID, giving *combatActions.StatusGiving,
	held []status.Data, from status.Origin,
) error {
	if err := refuseSecondGivingAhead(scope, held, giving.ID); err != nil {
		return err
	}
	game, err := scope.game()
	if err != nil {
		return err
	}
	if err := refuseUnknownGiving(game, giving.ID); err != nil {
		return err
	}
	if isRulebookStatus(giving.ID) {
		return nil
	}
	g := thingStatusGrant(member, giving.ID, giving.Rounds)
	asked, refusal, err := m.askStatus(ctx, scope, string(member), roster, g, statusFromThing, from)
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

// refuseSecondGivingAhead refuses a thing's giving of status id to a member
// who holds held (their sheet's statuses), before anything is paid, when the
// session's game says a second giving of it is refused
// ([status.Game.RefusesGiving]), in the rules' words, as a held-status
// refusal ([CannotActivateError]). A member who holds no statuses (held
// empty) is answered by the rules' own refusal of the row instead.
//
// Errors: the refusal; the game's failure to read the status.
func refuseSecondGivingAhead(scope *writeScope, held []status.Data, id string) error {
	if len(held) == 0 {
		return nil
	}
	game, err := scope.game()
	if err != nil || game == nil || !game.Has(id) {
		return err
	}
	words, refused, err := game.RefusesGiving(held, id)
	if err != nil {
		return fmt.Errorf("status %q: %w", id, err)
	}
	if !refused {
		return nil
	}
	return &CannotActivateError{Reason: words, cause: fmt.Errorf("%w: %s", resolution.ErrActivationRefused, words)}
}

// refuseUnknownGiving is the ahead-check of a giving that names a status by
// id alone: nil when the game has that id, the rulebook's or the world's
// ([status.Game.Has]; the rulebook's alone with no game), and
// [ErrUnknownContent] naming it when it does not. The giving itself is the
// courier's; the session only refuses a use that names a status nobody
// wrote.
func refuseUnknownGiving(game *status.Game, id string) error {
	has := isRulebookStatus(id)
	if game != nil {
		has = game.Has(id)
	}
	if !has {
		return fmt.Errorf("%w: the status %q is no status of this game and the use defines none", ErrUnknownContent, id)
	}
	return nil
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
		for _, act := range a.answer.WhenGiven {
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
		game, err := scope.game()
		if err != nil {
			return gave, err
		}
		kept := func(id string) bool { _, kept := game.KeptRecordOf(id); return kept }
		for _, group := range dueGroups(due, kept) {
			granted := make([]encounter.GrantedStatus, len(group))
			for i, d := range group {
				granted[i] = d.Status
			}
			given, err := m.giveStatusGroup(ctx, scope, string(group[0].By), granted, statusFromState, status.Origin{})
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

// dueGroups keeps the existing cut on a repeat receiver: a later group asks
// against the sheets preceding groups landed. For a kept grant, first take
// the whole adjacent party so an overlap with a different earlier grant
// cuts between givings, never inside a kept party.
//
// kept says whether the game's status of an id is kept by its giver
// ([status.Game.KeptRecordOf]): a grant carries only the id, and the game
// owns the words.
func dueGroups(due []encounter.DueStatus, kept func(id string) bool) [][]encounter.DueStatus {
	var groups [][]encounter.DueStatus
	for len(due) != 0 {
		unit := dueUnit(due, kept)
		due = due[len(unit):]
		last := len(groups) - 1
		if last >= 0 && groups[last][0].By == unit[0].By && groups[last][0].State == unit[0].State &&
			!dueReceiversOverlap(groups[last], unit) {
			groups[last] = append(groups[last], unit...)
			continue
		}
		groups = append(groups, slices.Clone(unit))
	}
	return groups
}

func dueUnit(due []encounter.DueStatus, kept func(id string) bool) []encounter.DueStatus {
	first := due[0]
	if len(due) == 1 || due[1].By != first.By || due[1].State != first.State ||
		!sameStatusGrant(first.Status.Grant, due[1].Status.Grant) {
		return due[:1]
	}
	if !kept(first.Status.Grant.ID) {
		return due[:1]
	}
	seen := map[encounter.MemberID]bool{first.Status.Member: true}
	for i, d := range due[1:] {
		if d.By != first.By || d.State != first.State || seen[d.Status.Member] || !sameStatusGrant(first.Status.Grant, d.Status.Grant) {
			return due[:i+1]
		}
		seen[d.Status.Member] = true
	}
	return due
}

// givingPlace is the place a site's giving names for the status it gives
// (rpg-project#1932): its With's `place` ([status.PlaceHole]), the region a
// relocating status sets its holder down in, which the site's compiler
// already checked is one of the site's regions. "" when the giving names
// none. The giving's With is carried unread by the encounter; `place` is
// the one hole a site fills, so any other name, or a place that is not
// text, is refused rather than dropped.
//
// Errors: [ErrInvalidWorld], naming the status and the name.
func givingPlace(grant encounter.StatusGrant) (string, error) {
	var place string
	for name, value := range grant.With {
		if name != status.PlaceHole {
			return "", fmt.Errorf("%w: a giving of status %q fills %q, and a site's giving fills only %q",
				ErrInvalidWorld, grant.ID, name, status.PlaceHole)
		}
		text, ok := value.(string)
		if !ok {
			return "", fmt.Errorf("%w: a giving of status %q names its place as %T, not a region's id",
				ErrInvalidWorld, grant.ID, value)
		}
		place = text
	}
	return place, nil
}

func dueReceiversOverlap(before, next []encounter.DueStatus) bool {
	for _, d := range next {
		if slices.ContainsFunc(before, func(c encounter.DueStatus) bool { return c.Status.Member == d.Status.Member }) {
			return true
		}
	}
	return false
}

// StatusRefusal is a refusal of a status or of a giving of that status.
type StatusRefusal struct {
	// StatusID is the status's id, as the site writes it.
	StatusID string
	// Path is where the site writes it: `statuses.<id>`, for a game's giving
	// `games.<game>.<id>`, for a custom item's `items.<item>`.
	Path string
	// Message says what the rules or the site check refuse and why.
	Message string
}

// CheckContentInput is a compiled site to check, as dungeonspec returns it.
type CheckContentInput struct {
	Dungeon *dungeonspec.Compiled
	// World is the world's list the site is checked against, by id in the
	// author's words. Nil is a world with no list: every id the site names
	// that the rulebook lacks is refused, unless NoWorldYet says otherwise.
	World map[string]json.RawMessage

	// NoWorldYet says the site belongs to no world yet, so no world's list
	// is known to check it against. ONLY for a host loading content that
	// belongs to no world until it is launched in one (a shipped site loaded
	// at the server's boot); NEVER for a save into a world, which checks
	// against that world's World. It must come with a nil World (a refusal
	// otherwise, [ErrInvalidWorld]).
	//
	// Every check still runs, against the rulebook's statuses, except what
	// needs a world's list: an id the rulebook lacks is not refused as off the
	// list, and nothing is asked of its words (whether its giver keeps it,
	// whether it sets its holder down where its giving says, whether a place
	// may hold it), and a custom item that gives such a status is not
	// compiled. All of that is left to Launch, which checks the site against
	// the world it is launched in and refuses an id that world lacks
	// ([ErrNotOnWorldList]) and a giving that names no place where its
	// status needs one. A rulebook status is checked as ever, and so is what
	// the site's compiler checks itself (a giving's `place` is a region of
	// the site).
	NoWorldYet bool
}

// CheckContentOutput is every refusal the content check found; empty when
// the site would launch.
type CheckContentOutput struct {
	Refusals []StatusRefusal

	// Items is every item grant the rules refuse, ordered by id or ref.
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

// ItemRefusal is one item grant in a site that the rules refuse.
type ItemRefusal struct {
	// ItemID is the custom item id or full rulebook ref.
	ItemID string
	// Path is `customItems.<id>` for a custom item. A compiled rulebook
	// grant no longer carries its source path, so Path is empty for a ref.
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
// refuse what a launch would. A site names statuses by id and writes none of
// their words (rpg-project#1932); the session is the one judge of the world.
// Every id the site names ([dungeonspec.Compiled].Statuses: a line's, a
// state's, a table game's, a place's, a read's, a custom item's) that
// neither the rulebook nor the world's list ([CheckContentInput].World) has
// is one [StatusRefusal] at the first path it is named at, in id order. A
// status the world's words keep by its giver ([status.Game.KeptRecordOf]):
// each prop option or table game that gives it is refused, even when a
// creature also gives it. A used thing's giver is its user. This check
// cannot know whether a creature has a stored sheet in a run; play still
// refuses a kept giving when its giver has no sheet. A site's places are
// asked of the same game ([placeRefusals]): a place holding a status the
// game lacks or a creature's status, and a place's status given to a
// creature, are each one [StatusRefusal] at its path. It also checks the
// site's item grants once per id or ref: it compiles custom blocks with
// [magicitems.Compile] against the same game and checks rulebook refs
// against the equipment catalogue. Each refused grant yields one
// [ItemRefusal]. It also asks the rules ([monster.CheckLets]) about every
// stat block that writes `lets`; one the rules refuse is one
// [TemplateRefusal], in template id order. Last it reads every table row of
// the site, a group's rows too, for the words it activates, once per
// distinct word, and asks the rules ([features.NamedAbility]); a word that
// is no ability is one [ActivationRefusal], in word order.
//
// Errors: a nil input or dungeon.
func CheckContent(in *CheckContentInput) (*CheckContentOutput, error) {
	if in == nil || in.Dungeon == nil {
		return nil, fmt.Errorf("check content: %w", ErrNilInput)
	}
	if in.NoWorldYet && in.World != nil {
		return nil, fmt.Errorf("check content: %w: a site that belongs to no world yet is checked with no world's list", ErrInvalidWorld)
	}
	out := &CheckContentOutput{}
	// Every path a status is given at ([creatureGivings]): a compiled
	// option keeps no path of its own, so a refusal is placed by these.
	givings := creatureGivings(in.Dungeon)
	sheetless := propStatusGivings(&in.Dungeon.Field, givings)
	for game, given := range gameStatusGivings(in.Dungeon.GameTables) {
		id := given.Status
		sheetless[id] = append(sheetless[id], StatusRefusal{StatusID: id, Path: gameGivingAt(givings, game, id),
			Message: fmt.Sprintf("Status %q is kept up by its giver, but the table game %q has no sheet to keep it on. %s",
				id, game, keptStatusAuthorRemedy)})
	}
	// THE WORLD IS THE ONE JUDGE (rpg-project#1932): a site names statuses by
	// id and writes none of their words, so every id it names is asked of the
	// game the site plays in, the rulebook's and the world's list. A game
	// that cannot be joined is refused once, under no status.
	game, err := statusGameOf(in.World)
	if err != nil {
		out.Refusals = append(out.Refusals, StatusRefusal{Message: err.Error()})
	}
	// unknown is every status the site names that no world is known to
	// write yet ([CheckContentInput].NoWorldYet): left to Launch.
	unknown := map[string]bool{}
	for _, named := range in.Dungeon.Statuses {
		if game == nil {
			break
		}
		if in.NoWorldYet && !game.Has(named.ID) {
			unknown[named.ID] = true
			continue
		}
		if r, unlisted := unlistedRefusal(named, game); unlisted {
			out.Refusals = append(out.Refusals, r)
			continue
		}
		// A STATUS KEPT BY ITS GIVER needs a giver with a sheet: the
		// world's words say whether it is kept ([status.Game.KeptRecordOf]).
		if _, kept := game.KeptRecordOf(named.ID); kept {
			out.Refusals = append(out.Refusals, sheetless[named.ID]...)
		}
		// A STATUS THAT SETS ITS HOLDER DOWN where its giving says needs
		// every giving to name the place ([unplacedRefusals]).
		out.Refusals = append(out.Refusals, unplacedRefusals(named, game)...)
	}
	// THE SITE'S PLACES, against the same game ([placeRefusals]).
	placed, err := placeRefusals(in.Dungeon, in.World)
	if err != nil {
		placed = []StatusRefusal{{Message: err.Error()}}
	}
	out.Refusals = append(out.Refusals, placed...)
	out.Coins = siteCoinRefusals(in.Dungeon)
	// An item's `give` names a status of the game by id: the item is
	// compiled against the game the site plays in, so one naming a status
	// it cannot give is refused at its path. A game that cannot be joined
	// is refused above; its items compile against none.
	itemGame := game
	items := siteItemGrants(in.Dungeon)
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		grant := items[id]
		if itemGivesUnknown(in.Dungeon, id, unknown) {
			continue // its status's words are a world's, not known yet.
		}
		if _, rulebook := grant.Ref(); rulebook {
			if _, err := rulebookItemByRef(id); err != nil {
				out.Items = append(out.Items, ItemRefusal{ItemID: id, Message: err.Error()})
			}
			continue
		}
		if _, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: grant.Item, Statuses: itemGame}); err != nil {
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
func refuseLaunchContent(dungeon *dungeonspec.Compiled, world map[string]json.RawMessage) error {
	checked, err := CheckContent(&CheckContentInput{Dungeon: dungeon, World: world})
	if err != nil {
		return err
	}
	if len(checked.Refusals) > 0 {
		r := checked.Refusals[0]
		return fmt.Errorf("%w: status %q at %s: %s", ErrUnknownContent, r.StatusID, r.Path, r.Message)
	}
	if len(checked.Items) > 0 {
		r := checked.Items[0]
		if r.Path == "" {
			return fmt.Errorf("%w: %s", ErrUnknownContent, r.Message)
		}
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

const keptStatusAuthorRemedy = "Remove kept_by, or have a creature give it."

// gameGivingAt is the path the table game named gives id at: its first
// giving among givings under `games.<game>.`; `games.<game>` when the site
// names none there.
func gameGivingAt(givings []creatureGiving, game, id string) string {
	for _, given := range givings {
		if given.id == id && strings.HasPrefix(given.at, "games."+game+".") {
			return given.at
		}
	}
	return "games." + game
}

// propStatusGivings is, by status id, the refusal of each prop option that
// gives a status, naming the prop and the option: what a status kept by
// its giver refuses, a prop having no sheet. Both prop shapes carry
// options. A compiled option keeps no path of its own, so each refusal is
// placed at the prop's first giving of the status ([propGivingAt]).
func propStatusGivings(field *encounter.FieldInput, givings []creatureGiving) map[string][]StatusRefusal {
	out := map[string][]StatusRefusal{}
	visit := func(prop string, options []encounter.Option) {
		for _, option := range options {
			for _, row := range option.Grants {
				if given := row.Consequence.ApplyStatus; given != nil {
					id := given.ID
					out[id] = append(out[id], StatusRefusal{StatusID: id, Path: propGivingAt(givings, prop, id),
						Message: fmt.Sprintf("Status %q is kept up by its giver, but the prop %q has no sheet to keep it on (its option %q gives it). %s",
							id, prop, option.ID, keptStatusAuthorRemedy)})
				}
			}
		}
	}
	for _, prop := range field.Props {
		visit(prop.ID, prop.Options)
	}
	for _, prop := range field.Placed {
		visit(prop.ID, prop.Options)
	}
	return out
}

// itemGivesUnknown is whether the custom item id gives a status in unknown
// (one no world is known to write yet): a giving of it under the item's own
// path (`customItems.<id>.`).
func itemGivesUnknown(dungeon *dungeonspec.Compiled, id string, unknown map[string]bool) bool {
	if len(unknown) == 0 {
		return false
	}
	for _, named := range dungeon.Statuses {
		if !unknown[named.ID] {
			continue
		}
		for _, giving := range named.Givings {
			if strings.HasPrefix(giving.At, "customItems."+id+".") {
				return true
			}
		}
	}
	return false
}

// unplacedRefusals is the refusal of each giving of named, at the
// giving's own path, that names no place when the world's words set the
// holder down where the giving says (a bare `relocate`, [status.PlaceHole]):
// a row's or a state's `apply_status` that left out its `place`, and a
// giving that cannot name one at all (a thing's or a game's `give`, an
// area's `holds`). Whether the words relocate is the rules' answer: the
// status is given with stand-ins and no place, and refused as giving
// nothing ([status.ErrNothingGiven]), where the same giving with a place is
// not. A status the rules give either way, or refuse either way, draws no
// refusal here; nor does an area holding a creature's status, which
// [placeRefusals] refuses at the same path for what it is.
func unplacedRefusals(named dungeonspec.NamedStatus, game *status.Game) []StatusRefusal {
	forPlaces, _ := game.ForPlaces(named.ID)
	var unplaced []dungeonspec.StatusGiving
	for _, giving := range named.Givings {
		if giving.Place != "" || (strings.HasSuffix(giving.At, ".holds") && !forPlaces) {
			continue
		}
		unplaced = append(unplaced, giving)
	}
	if len(unplaced) == 0 || !setsDownWhereGiven(game, named.ID) {
		return nil
	}
	out := make([]StatusRefusal, 0, len(unplaced))
	for _, giving := range unplaced {
		says := "this giving names no place: write `place: <region>` on it"
		if !strings.HasSuffix(giving.At, ".apply_status.status") {
			says = "this giving cannot name a place: give it from a line's or a state's `apply_status` with `place: <region>`"
		}
		out = append(out, StatusRefusal{StatusID: named.ID, Path: giving.At, Message: fmt.Sprintf(
			"status %q sets its holder down where its giving says, and %s", named.ID, says)})
	}
	return out
}

// setsDownWhereGiven is whether the game's status id needs its giving to
// name a place: given with stand-ins and no place it is refused as giving
// nothing ([status.ErrNothingGiven]), and given with one it is not.
func setsDownWhereGiven(game *status.Game, id string) bool {
	with := map[string]any{status.GiverHole: "giver", status.LinkHole: "giving"}
	if _, err := game.Give(&status.GiveInput{ID: id, With: with}); err == nil || !errors.Is(err, status.ErrNothingGiven) {
		return false
	}
	with[status.PlaceHole] = "place"
	_, err := game.Give(&status.GiveInput{ID: id, With: with})
	return err == nil
}

// propGivingAt is where prop gives the status id: its first giving under
// the prop's binding (`room.room.propBindings.<prop>.`), or, for a prop
// whose options are written elsewhere (a conversation it uses), the first
// path the status is given at anywhere.
func propGivingAt(givings []creatureGiving, prop, id string) string {
	first := ""
	for _, given := range givings {
		if given.id != id {
			continue
		}
		if strings.HasPrefix(given.at, "room.room.propBindings."+prop+".") {
			return given.at
		}
		if first == "" {
			first = given.at
		}
	}
	return first
}

// siteItemGrants is every item grant the compiled site carries, by id or ref: a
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
