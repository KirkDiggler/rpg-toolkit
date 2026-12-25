// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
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
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/equipment"
	dnd5eEvents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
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
// The encounter tells each given receiver at their own condition address.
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

// statusOriginOfGiving is what a giving on the statuses path records it
// came from: a table's sitting for the table's road (source is the
// sitting's id), else the encounter's origin ([statusOriginOf]); the zero
// origin, which records nothing, when neither names one.
func statusOriginOfGiving(g encounter.GrantedStatus, road statusRoad, source string) status.Origin {
	if road == statusFromTable {
		return status.OriginOfTable(source)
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

// statusIDOf is [statusSourceRef] read back: the id of a site status when ref
// names one, false for any other ref (a spell's, an ordinary condition's, a
// thing's) and for a site status with no id.
func statusIDOf(ref core.Ref) (string, bool) {
	if ref.Module != statusRefModule || ref.Type != statusRefType || ref.ID == "" {
		return "", false
	}
	return ref.ID, true
}

// isHeldCondition asks the rules whether this record counts as a holding.
// A condition without that answer is held, as before.
func isHeldCondition(condition dnd5eEvents.ConditionBehavior) bool {
	holding, ok := condition.(dnd5eEvents.ConditionHoldingProvider)
	return !ok || holding.IsHeldByHolder()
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
		if !isHeldCondition(condition) {
			continue
		}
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
		if !isHeldCondition(condition) {
			continue
		}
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
// link, as before.
func statusApplicationID(session, statusID string, member encounter.MemberID, giver string) string {
	return fmt.Sprintf("status:%s:%s:%s:%s", session, statusID, member, giver)
}

// legacyStatusApplicationID is the link a member-ended status is held under
// on the legacy path: one per status and member, whoever gives it. It goes
// with the legacy path at the flip.
func legacyStatusApplicationID(session, statusID string, member encounter.MemberID) string {
	return fmt.Sprintf("status:%s:%s:%s", session, statusID, member)
}

// givingLink is the link giver's giving of statusID to member is held under,
// by the courier's one decision ([resolution.OnStatuses]) over game and
// cast: [statusApplicationID] on the statuses path,
// [legacyStatusApplicationID] on the legacy path.
func givingLink(game *status.Game, cast []resolution.Participant, session, statusID string, member encounter.MemberID, giver string) string {
	if game != nil && resolution.OnStatuses(game, cast) {
		return statusApplicationID(session, statusID, member, giver)
	}
	return legacyStatusApplicationID(session, statusID, member)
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
	// onStatuses is a giving the rules gave on the statuses path
	// ([resolution.OnStatuses]): its count is the status's own, never the grant's
	// until.
	onStatuses bool
	// carried is the giving whose when-given acts this verb carries out
	// ([landing.Carried]).
	carried whenGivenCarried
}

// given reports whether the receiver's answer is carried out. An ignored
// holder and a newcomer the standing giving excludes are both skipped whole.
func (a askedStatus) given() bool {
	return !a.answer.NotGivenGivingStands && (!a.answer.AlreadyHeld || a.answer.StartedOver)
}

// armOrClear starts the clock of a first giving or one that starts over.
// Clear every old count first: an application id can be reused, and arming
// an `until` replaces only the unnamed count, not an old named count.
// An ignored repeat and a status that holds nothing never get here. The
// session does this because only the rules know whether a giving counts.
func armOrClear(enc *encounter.Encounter, grant encounter.StatusGrant, keeper encounter.MemberID, application string) error {
	if err := enc.ClearStatusLapse(&encounter.ClearStatusLapseInput{Application: application}); err != nil {
		return err
	}
	if grant.Until == nil {
		return nil
	}
	return enc.ArmStatusLapse(&encounter.ArmStatusLapseInput{
		Member: keeper, Status: grant.ID, Application: application, Rounds: grant.Until.Rounds,
	})
}

// armGivingRounds arms a giving's own until on the statuses path, if it has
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

// statusIDAtApplication reads the status's site origin from the named sheet.
// A sheet read by its statuses ([readsStatuses]: statuses live and no
// condition held) is read by them alone: the status held under the
// application as its link, its id the label, a site's status and the
// rulebook's alike (a keeper's `<id>-kept` record is labelled by the status
// it keeps, [status.KeptStatusOf]); none held there is
// [errNoStatusAtApplication]. Any
// other sheet is read by its stored conditions alone, as below.
// A giving's own record has the application id as its exact address source;
// the receiver's separate benefit need not. The application id stays opaque.
//
// Only when no record sits at that address is a rulebook condition looked
// for ([ruleRecordAtApplication]): a record kept by itself, such as Dodging,
// whose address source is not its application. Its label is its condition
// ref; the encounter stores a count's label and reads it for nothing.
func (m *Manager) statusIDAtApplication(ctx context.Context, scope *writeScope, member, application string) (string, error) {
	held, stored, err := m.storedHoldingsOf(ctx, scope, member)
	if err != nil {
		return "", err
	}
	game, err := scope.game()
	if err != nil {
		return "", err
	}
	if readsStatuses(game, len(stored) > 0) {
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
	label, err := siteStatusAtApplication(stored, member, application)
	if !errors.Is(err, errNoStatusAtApplication) {
		return label, err
	}
	if ref, found, err := ruleRecordAtApplication(stored, application); err != nil || found {
		return ref, err
	}
	return "", errNoStatusAtApplication
}

// storedConditionsOf is the named member's stored conditions, a monster's
// from the session record and a character's from its sheet.
func (m *Manager) storedConditionsOf(ctx context.Context, scope *writeScope, member string) ([]json.RawMessage, error) {
	if npc, ok := npcSheet(scope.data, member); ok {
		return npc.Conditions, nil
	}
	sheet, err := m.sheetsFor(scope).load(ctx, "count holder", member)
	if err != nil {
		return nil, err
	}
	return sheet.Conditions, nil
}

// storedHoldingsOf is the named member's stored statuses and stored
// conditions, a monster's from the session record and a character's from its
// sheet, read once: which of the two a reader goes by is [readsStatuses]'s
// answer for that sheet.
func (m *Manager) storedHoldingsOf(ctx context.Context, scope *writeScope, member string) ([]status.Data, []json.RawMessage, error) {
	if npc, ok := npcSheet(scope.data, member); ok {
		return npc.Statuses, npc.Conditions, nil
	}
	sheet, err := m.sheetsFor(scope).load(ctx, "count holder", member)
	if err != nil {
		return nil, nil, err
	}
	return sheet.Statuses, sheet.Conditions, nil
}

// ruleRecordAtApplication finds, among stored conditions, a rulebook
// condition that waits under application, by asking each record three
// questions through events alone and no role: its holder holds it
// ([isHeldCondition]); it belongs to that application
// (ConditionApplicationProvider); its origin is not a site status. It
// answers the record's condition ref. A record that does not say which
// application it belongs to belongs to none.
func ruleRecordAtApplication(stored []json.RawMessage, application string) (string, bool, error) {
	for _, blob := range stored {
		record, err := conditions.LoadJSON(blob)
		if err != nil {
			return "", false, err
		}
		if !isHeldCondition(record) {
			continue
		}
		belongs, ok := record.(dnd5eEvents.ConditionApplicationProvider)
		if !ok {
			continue
		}
		if id, ok := belongs.ConditionApplication(); !ok || id != application {
			continue
		}
		if origin, ok := record.(dnd5eEvents.ConditionOriginProvider); ok {
			if _, site := statusIDOf(origin.ConditionOrigin().Ref); site {
				continue
			}
		}
		return record.Ref().String(), true, nil
	}
	return "", false, nil
}

// ruleWaitAt reports whether a wait under application on member belongs to a
// rulebook condition: no record sits at that application's address, and a
// record answers the three questions of [ruleRecordAtApplication].
func (m *Manager) ruleWaitAt(ctx context.Context, scope *writeScope, member, application string) (bool, error) {
	stored, err := m.storedConditionsOf(ctx, scope, member)
	if err != nil {
		return false, err
	}
	// Any other answer from the first look, a site status found, its refusal
	// or a blob that does not decode, means "not a rulebook condition's wait"
	// and no error, on purpose: for a holder on the world clock
	// landStatusRoundCounts asks statusIDAtApplication again and re-raises
	// it, and a fighter's wait never raised it before this read existed.
	if _, err := siteStatusAtApplication(stored, member, application); !errors.Is(err, errNoStatusAtApplication) {
		return false, nil
	}
	_, found, err := ruleRecordAtApplication(stored, application)
	return found, err
}

// siteStatusAtApplication is the first look: the record whose address source
// is the application, read for its site status origin.
func siteStatusAtApplication(stored []json.RawMessage, member, application string) (string, error) {
	for _, blob := range stored {
		record, err := conditions.LoadJSON(blob)
		if err != nil {
			return "", err
		}
		addressed, ok := record.(dnd5eEvents.ConditionAddressProvider)
		if !ok {
			continue
		}
		address := addressed.ConditionAddress()
		if address.MemberID != member || address.SourceID != application {
			continue
		}
		if origin, ok := record.(dnd5eEvents.ConditionOriginProvider); ok {
			if id, ok := statusIDOf(origin.ConditionOrigin().Ref); ok {
				return id, nil
			}
		}
		return "", errors.New("record at that application address has no site status origin")
	}
	return "", errNoStatusAtApplication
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

// untilOf is what the author wrote on a giving, in the rules' words; nil for
// a giving with no end of its own.
func untilOf(u *encounter.StatusUntil) *status.Until {
	if u == nil {
		return nil
	}
	return &status.Until{Rounds: u.Rounds}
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
	_, err := m.giveStatusGroup(ctx, scope, source, granted, statusFromLine)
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
func (m *Manager) giveStatusGroup(
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus, road statusRoad,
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
		asked, refusal, err := m.askGiving(ctx, scope, source, roster, granted[:n], compiled, road)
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

func (m *Manager) landStatus(ctx context.Context, scope *writeScope, grant encounter.StatusGrant, status *statusLanding) error {
	l := &landing{Live: scope.enc, Carried: status.carried}
	if len(status.told) != 0 {
		l.Record = tellGivenRecord(status.told)
	}
	switch {
	case status.holdsNothing:
	case status.onStatuses:
		// TWO OWNERS, TWO KINDS OF COUNT, on the statuses path. What an
		// earlier giving under the same application left running is cleared
		// first, as [armOrClear] clears it, so a stale count cannot end the
		// new holding. A count the status's own words start is the rules',
		// reported as a round count change that land applies next (a giving
		// that starts over has the replaced holding's counts cleared there).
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
	default:
		l.ArmGiving = func(enc *encounter.Encounter) error {
			return armOrClear(enc, grant, status.keeper, status.application)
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
	if a.ID != b.ID || a.To != b.To || !bytes.Equal(a.Status, b.Status) {
		return false
	}
	if a.Until == nil || b.Until == nil {
		return a.Until == b.Until
	}
	return a.Until.Rounds == b.Until.Rounds
}

func compileGrantedStatus(g encounter.StatusGrant) (*status.CompileOutput, error) {
	compiled, err := status.Compile(&status.CompileInput{ID: g.ID, Status: g.Status, Until: untilOf(g.Until)})
	if err != nil {
		return nil, fmt.Errorf("%w: status %q: %w", ErrUnknownContent, g.ID, err)
	}
	return compiled, nil
}

// shapeOfGiving is what a giving of grant is, as askGiving needs it before it
// asks: its name, whether it is kept by its giver, whether it holds nothing.
// With statuses live and the status in the session's game, it is read from
// the game's status, as launch compiled it ([launchStatuses]): its Title, its
// keeper's record ([status.Game.KeptRecordOf]) and Fleeting. Nothing is
// compiled at the giving then, and the answer carries no library. Otherwise
// it is the author's block compiled now ([compileGrantedStatus]).
//
// Errors: the game cannot be built, or gives the status with a refusal; and
// compileGrantedStatus's.
func shapeOfGiving(scope *writeScope, grant encounter.StatusGrant) (*status.CompileOutput, error) {
	game, err := scope.game()
	if err != nil {
		return nil, err
	}
	if game == nil || !game.Has(grant.ID) {
		return compileGrantedStatus(grant)
	}
	_, kept := game.KeptRecordOf(grant.ID)
	// The holes a giving fills are filled with stand-ins: only the status's
	// own words are read here, never what it was given with.
	given, err := game.Give(&status.GiveInput{ID: grant.ID, With: map[string]any{
		status.GiverHole: "giver", status.LinkHole: "giving"}})
	if err != nil {
		return nil, fmt.Errorf("%w: status %q: %w", ErrUnknownContent, grant.ID, err)
	}
	return &status.CompileOutput{Name: given.Status.Title, KeptByGiver: kept, HoldsNothing: given.Status.Fleeting}, nil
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
	ctx context.Context, scope *writeScope, source string, granted []encounter.GrantedStatus, shape *status.CompileOutput,
	road statusRoad, keeper encounter.MemberID, application string, game *status.Game, cast []resolution.Participant,
) (asked []askedStatus, refusal error, err error) {
	g := granted[0]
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
		// or the table's sitting ([statusOriginOfGiving]). No Source: the
		// status is named by its id alone, never as its own origin.
		From:          statusOriginOfGiving(g, road, source),
		ApplicationID: application,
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

// readStatusAnswersOnStatuses is [readStatusAnswers] for a giving on the
// statuses path: every answer, ordinary or kept, is one of out.Receivers, and
// each given receiver is told at the address its answer names, naming its
// giver (source) and what it was given with ([givingTold]).
func readStatusAnswersOnStatuses(
	source string, granted []encounter.GrantedStatus, shape *status.CompileOutput, keeper encounter.MemberID, application string,
	out *resolution.GiveStatusOutput,
) ([]askedStatus, error) {
	if len(out.Receivers) != len(granted) {
		return nil, fmt.Errorf("status %q: rules answered for %d of %d receivers", granted[0].Grant.ID, len(out.Receivers), len(granted))
	}
	landing := &statusLanding{resolved: out.Resolved, keeper: keeper, application: application,
		holdsNothing: shape.HoldsNothing, onStatuses: true,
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
		if !asked[i].given() {
			continue
		}
		if first == -1 {
			first = i
		}
		if !shape.HoldsNothing {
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
) (asked askedStatus, refusal error, err error) {
	compiled, refusal := shapeOfGiving(scope, g.Grant)
	if refusal != nil {
		return askedStatus{}, refusal, nil
	}
	answers, refusal, err := m.askGiving(ctx, scope, source, roster, []encounter.GrantedStatus{g}, compiled, road)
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
	granted []encounter.GrantedStatus, compiled *status.CompileOutput, road statusRoad,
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
	application := givingLink(game, cast, scope.session, g.Grant.ID, g.Member, source)
	if compiled.KeptByGiver && road != statusFromThing {
		keeper = encounter.MemberID(source)
		application = keptStatusApplicationID(scope.session, g.Grant.ID, source)
	}
	// THE PATH IS THE COURIER'S ([resolution.OnStatuses]): a game and no
	// condition held by the cast. Launch gathers every status a site writes
	// into the world's list, so on the statuses path a status the game does
	// not have is one an author took off the list while the run goes on:
	// one name is one status (rpg-project#1932), so the line's block is not
	// given in its place; the giving is refused, naming it.
	if game != nil && !game.Has(g.Grant.ID) && resolution.OnStatuses(game, cast) {
		return nil, fmt.Errorf("%w: status %q is not on this world's list", ErrUnknownContent, g.Grant.ID), nil
	}
	if game != nil && game.Has(g.Grant.ID) && resolution.OnStatuses(game, cast) {
		return m.askGivingOnStatuses(ctx, scope, source, granted, compiled, road, keeper, application, game, cast)
	}
	if game != nil && game.Has(g.Grant.ID) {
		// The shape came from the game ([shapeOfGiving]), and this call is
		// on the legacy path (a participant still holds a condition): the
		// legacy giving names the library, so the author's block is
		// compiled as it always was.
		if compiled, err = compileGrantedStatus(g.Grant); err != nil {
			return nil, err, nil
		}
	}
	in := &resolution.GiveStatusInput{
		Game: game,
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
		ApplicationID: application,
		// What the status does when given (a heal): resolution runs it on a
		// first giving, and on a second only when the status says it starts
		// over (Again, below); the sheet it changed lands with the rest of
		// the give.
		WhenGiven: compiled.WhenGiven,
		// What a second giving does, as the author wrote it: handed in
		// unchanged, so the resolution acts on it. The one place it is handed.
		Again: compiled.Again,
	}
	if compiled.KeptByGiver && road != statusFromThing {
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
	answers, err := readStatusAnswers(granted, compiled, keeper, application, out, cast)
	return answers, nil, err
}

// missingStatusKeeperSheet distinguishes a giver refusal for the table while
// keeping ErrNoSheet as the host-facing error.
type missingStatusKeeperSheet struct{ error }

func (e missingStatusKeeperSheet) Unwrap() error { return e.error }

// secondGivingRefusal is a chosen giving the rules refused because its
// receiver already holds the status ([resolution.ErrSecondGivingRefused]),
// as a held-status refusal of the use ([CannotActivateError]) in the
// rules' words, which follow the sentinel's text.
func secondGivingRefusal(err error) error {
	words := err.Error()
	if at := strings.LastIndex(words, resolution.ErrSecondGivingRefused.Error()+": "); at >= 0 {
		words = words[at+len(resolution.ErrSecondGivingRefused.Error())+2:]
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

func readStatusAnswers(
	granted []encounter.GrantedStatus, compiled *status.CompileOutput, keeper encounter.MemberID, application string,
	out *resolution.GiveStatusOutput, cast []resolution.Participant,
) ([]askedStatus, error) {
	answers := out.Receivers
	if !compiled.KeptByGiver {
		answers = []resolution.GiveStatusReceiverOutcome{{Member: string(granted[0].Member),
			AlreadyHeld: out.AlreadyHeld, StartedOver: out.StartedOver, WhenGiven: out.WhenGiven}}
	}
	if len(answers) != len(granted) {
		return nil, fmt.Errorf("status %q: rules answered for %d of %d receivers", granted[0].Grant.ID, len(answers), len(granted))
	}
	landing := &statusLanding{resolved: out.Resolved, keeper: keeper, application: application, holdsNothing: compiled.HoldsNothing,
		// Its receivers' when-given acts are this verb's to carry out, over
		// their answers ([carryOutTogether]).
		carried: whenGivenCarried{Status: granted[0].Grant.ID}}
	for _, receiver := range granted {
		landing.carried.Holders = append(landing.carried.Holders, string(receiver.Member))
	}
	asked := make([]askedStatus, len(granted))
	first := -1
	for i, answer := range answers {
		g := granted[i]
		if answer.Member != string(g.Member) {
			return nil, fmt.Errorf("status %q: rules answered for %q rather than %q", g.Grant.ID, answer.Member, g.Member)
		}
		asked[i] = askedStatus{grant: g, answer: answer}
		if !asked[i].given() {
			continue
		}
		if first == -1 {
			first = i
		}
		if !compiled.HoldsNothing {
			var told *encounter.ActivationResult
			var err error
			if compiled.KeptByGiver {
				told, err = keptGivingToTell(compiled.Name, g, answer)
			} else {
				told, err = ordinaryGivingToTell(compiled.Name, g, application, answer.StartedOver, out.Effects, cast)
			}
			if err != nil {
				return nil, err
			}
			landing.told = append(landing.told, *told)
		}
	}
	if first >= 0 {
		asked[first].landing = landing
	}
	return asked, nil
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
//
// A GIVING BY ID WITH NO DEFINITION names a status the GAME has: a
// rulebook status (rage's `raging`), which has no author's block to ask
// about and is accepted as it is, or a world's entry, the form a site takes
// once the world's list owns the block, asked of the game like a line's. A
// status the game does not have is refused by name ([refuseUnknownGiving]).
// It asks the game, not the rulebook alone, or a world-by-id giving would
// be refused (rpg-project#1932).
func (m *Manager) refuseThingStatusAhead(
	ctx context.Context, scope *writeScope, roster []encounter.Member, member encounter.MemberID, giving *combatActions.StatusGiving,
	held []status.Data,
) error {
	if err := refuseSecondGivingAhead(scope, held, giving.ID); err != nil {
		return err
	}
	if len(giving.Defined) == 0 {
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
	}
	g := thingStatusGrant(member, giving.ID, giving.Defined, giving.Rounds)
	asked, refusal, err := m.askStatus(ctx, scope, string(member), roster, g, statusFromThing)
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
// refusal ([CannotActivateError]). A member read over conditions (held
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
		for _, group := range dueGroups(due) {
			granted := make([]encounter.GrantedStatus, len(group))
			for i, d := range group {
				granted[i] = d.Status
			}
			given, err := m.giveStatusGroup(ctx, scope, string(group[0].By), granted, statusFromState)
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
func dueGroups(due []encounter.DueStatus) [][]encounter.DueStatus {
	var groups [][]encounter.DueStatus
	for len(due) != 0 {
		unit := dueUnit(due)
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

func dueUnit(due []encounter.DueStatus) []encounter.DueStatus {
	first := due[0]
	if len(due) == 1 || due[1].By != first.By || due[1].State != first.State ||
		!sameStatusGrant(first.Status.Grant, due[1].Status.Grant) {
		return due[:1]
	}
	compiled, err := compileGrantedStatus(first.Status.Grant)
	if err != nil || !compiled.KeptByGiver {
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
	// author's words; nil checks the site against the rulebook alone, as a
	// studio's save with no world does.
	World map[string]json.RawMessage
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
// refuse what a launch would. Every status block the site writes (a line's,
// a state's, a table game's at `games.<game>.<status>`, a custom item's) is
// the world's (rpg-project#1932) and is checked with the world's list
// ([CheckContentInput].World) by [status.CheckAuthored]: a name the
// rulebook has, one name written two ways, a block that does not compile,
// and what the whole game's rules refuse are each one [StatusRefusal]. A
// line's or a table game's status is also compiled with the rules
// ([status.Compile]); one the rules refuse is one [StatusRefusal], in
// status id order. A status that compiles is then asked about the place
// each of its `relocate` pieces names: one that is no region of the site
// (the compiled field's regions) is one more [StatusRefusal] for that
// status, `when_given[N].relocate: "<text>" is not a region of this site`,
// in the order written. If the compiled status is kept by its giver, each
// prop option or table game that gives it is refused, even when a creature
// also gives it. A used thing's giver is its user. This check cannot know
// whether a creature has a stored sheet in a run; play still refuses a kept
// giving when its giver has no sheet. It also checks the site's item grants
// once per id or ref: it compiles custom blocks with [magicitems.Compile]
// and checks rulebook refs against the equipment catalogue. Each refused
// grant yields one [ItemRefusal]. It also asks the rules
// ([monster.CheckLets]) about every stat block that writes `lets`; one the
// rules refuse is one [TemplateRefusal], in template id order. Last it
// reads every table row of the site, a group's rows too, for the words it
// activates, once per distinct word, and asks the rules
// ([features.NamedAbility]); a word that is no ability is one
// [ActivationRefusal], in word order.
//
// Errors: a nil input or dungeon.
func CheckContent(in *CheckContentInput) (*CheckContentOutput, error) {
	if in == nil || in.Dungeon == nil {
		return nil, fmt.Errorf("check content: %w", ErrNilInput)
	}
	out := &CheckContentOutput{}
	authored := siteAuthored(in.Dungeon)
	grants := siteStatusGrants(in.Dungeon)
	sheetless := propStatusGivings(&in.Dungeon.Field)
	for game, given := range gameStatusGivings(in.Dungeon.GameTables) {
		id := given.Status
		sheetless[id] = append(sheetless[id], StatusRefusal{StatusID: id, Path: "games." + game + "." + id,
			Message: fmt.Sprintf("Status %q is kept up by its giver, but the table game %q has no sheet to keep it on. %s",
				id, game, keptStatusAuthorRemedy)})
	}
	// The regions of the site are the ids the compiled field lists
	// ([dungeonspec.Compiled].Field.Regions, each an [encounter.RegionInput]).
	regions := map[string]bool{}
	for _, r := range in.Dungeon.Field.Regions {
		regions[r.ID] = true
	}
	asked, refused := map[string]bool{}, map[string]bool{}
	for _, a := range authored {
		// A line's and a table game's status, once per id: a custom item's
		// is the item's to check ([magicitems.Compile]).
		if strings.HasPrefix(a.At, "items.") || asked[a.ID] {
			continue
		}
		asked[a.ID] = true
		// A STATUS MAY NOT TAKE A RULEBOOK STATUS'S ID (rpg-project#1654):
		// the `status:` word reads a held rulebook status by its id too, so
		// the world's of that id would read true for either.
		if isRulebookStatus(a.ID) {
			out.Refusals = append(out.Refusals, rulebookIDRefusal(a.ID, a.At))
			refused[a.ID] = true
			continue
		}
		compiled, err := status.Compile(&status.CompileInput{ID: a.ID, Status: a.Status, Until: untilOf(grants[a.ID].Until)})
		if errors.Is(err, status.ErrStatusGap) {
			// A WORD ONLY THE STATUSES PATH SAYS ("stacks", "one applies") is
			// not refused for the conditions library's gap: the status is
			// asked of the new shape alone ([status.CheckAuthored] below). On
			// the conditions path its giving is refused when given
			// ([compileGrantedStatus]), never run as something else.
			if shape, shapeErr := status.CompileStatus(&status.CompileInput{ID: a.ID, Status: a.Status}); shapeErr == nil && shape.KeeperID != "" {
				out.Refusals = append(out.Refusals, sheetless[a.ID]...)
			}
			continue
		}
		if err != nil {
			out.Refusals = append(out.Refusals, StatusRefusal{StatusID: a.ID, Path: a.At, Message: err.Error()})
			refused[a.ID] = true
			continue
		}
		// Only a status that compiles is asked about its places: the rules
		// know none, so the site is the one that says which exist.
		for i, act := range compiled.WhenGiven {
			if act.Kind == status.WhenGivenRelocate && !regions[act.Text] {
				out.Refusals = append(out.Refusals, StatusRefusal{StatusID: a.ID, Path: a.At,
					Message: fmt.Sprintf("when_given[%d].relocate: %q is not a region of this site", i, act.Text)})
			}
		}
		if compiled.KeptByGiver {
			out.Refusals = append(out.Refusals, sheetless[a.ID]...)
		}
	}
	// THE WORLD'S CHECK, the one a launch shares: every block the site
	// writes, with the world's list, in one game.
	out.Refusals = append(out.Refusals, authoredRefusals(in.World, authored, refused)...)
	out.Coins = siteCoinRefusals(in.Dungeon)
	items := siteItemGrants(in.Dungeon)
	ids := make([]string, 0, len(items))
	for id := range items {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		grant := items[id]
		if _, rulebook := grant.Ref(); rulebook {
			if _, err := rulebookItemByRef(id); err != nil {
				out.Items = append(out.Items, ItemRefusal{ItemID: id, Message: err.Error()})
			}
			continue
		}
		if _, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: grant.Item}); err != nil {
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

// propStatusGivings keeps the prop and option identity that siteStatusGrants
// loses when it collects bodies by status ID. Both prop shapes carry options.
func propStatusGivings(field *encounter.FieldInput) map[string][]StatusRefusal {
	out := map[string][]StatusRefusal{}
	visit := func(prop string, options []encounter.Option) {
		for _, option := range options {
			for _, row := range option.Grants {
				if given := row.Consequence.ApplyStatus; given != nil {
					id := given.ID
					out[id] = append(out[id], StatusRefusal{StatusID: id, Path: "statuses." + id,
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

func sortedGrantIDs(grants map[string]encounter.StatusGrant) []string {
	ids := make([]string, 0, len(grants))
	for id := range grants {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
