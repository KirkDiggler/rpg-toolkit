// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/cyberphone/json-canonicalization/go/src/webpki.org/jsoncanonicalizer"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What everyone is holding, in the sense of conditions: the third fact of a
// sighting after position and hands (rpg-project#520, ruling R16).
//
// It is answered where the sheets are, by the same seam that answers hands,
// for the same reasons that seam's godoc gives: the composition holds no sheet
// and cannot (law C1), this answer is TRUTH and is not told who is looking, and
// the composition snapshots it into each observer's own sight testimony at
// refresh and never reads it live. Every condition a member holds is reported;
// nothing is filtered as imperceptible (R16).

// COMPILE-TIME PROOF that the seam answers the composition's Conditions
// capability, which an encounter requires beside Equipment.
var _ encounter.Conditions = equipmentSeam{}

// Conditions reports which conditions each of the given members holds, as the
// (ref, source) address each one names itself by, in persisted sheet order.
//
// ONLY ABOUT WHO WAS ASKED, for the reason [equipmentSeam.Equipment] gives.
//
// # Nil means nothing to observe, and an empty set means seen holding none
//
//   - KindWorld — a door holds no conditions to observe. Nil.
//   - A player whose sheet is not found — the ordinary authored-content state.
//     Nil: unknown, never "holds nothing".
//   - A monster with no sheet in this session record. Nil.
//   - A player or monster whose sheet IS found always gets a non-nil set,
//     empty when the sheet holds no conditions, because that is a real
//     observation.
//
// # Statuses, when a sheet is read from them
//
// A sheet [readsStatuses] reads from its statuses (statuses are live and it
// holds no condition) is seen holding its statuses instead: each as the row
// ([seenStatuses]) of its ref ([status.RefOf]), its link as the source, and
// what it was given with ([status.GivenKey]). A sheet still holding a
// condition is seen holding its conditions alone, so no sighting reports both
// systems.
//
// # A trait is a condition, and an unreadable condition is unknown
//
// A monster's stored list also carries its stat-block traits. A trait is a
// condition and is listed beside the rest ([conditions.HeldAddresses]). A
// stored condition that cannot be read still makes the member's holdings
// unknown (nil).
// Refusing that sheet is not this seam's job: every path that loads it to
// play — Join's projection, Resolve — is strict and refuses it there
// (TestARejoinPastACorruptConditionIsRefused). This seam is a read beside
// those, asked during sight refreshes, so it neither repeats that refusal nor
// lists the rest, which would claim the unreadable one is known to be absent.
func (s equipmentSeam) Conditions(
	members []encounter.MemberID,
) (map[encounter.MemberID]*encounter.ConditionSet, error) {
	out := make(map[encounter.MemberID]*encounter.ConditionSet, len(members))
	game, err := s.statusGame()
	if err != nil {
		return nil, err
	}

	for _, id := range members {
		name := string(id)
		kind, ok := s.kinds[name]
		if !ok {
			return nil, fmt.Errorf(
				"conditions member %q has no roster kind: %w", name, ErrInvalidSession)
		}

		var set *encounter.ConditionSet
		switch kind {
		case encounter.KindWorld:
			out[id] = nil
			continue
		case encounter.KindMonster:
			sheet, found := npcSheet(s.data, name)
			if !found {
				out[id] = nil
				continue
			}
			set = seenHolding(name, game, sheet.Conditions, sheet.Statuses)
		case encounter.KindPlayer:
			data, fetchErr := s.sheets.load(s.ctx, "character", name)
			if fetchErr != nil {
				if errors.Is(fetchErr, ErrNoCharacter) {
					out[id] = nil
					continue
				}
				return nil, fetchErr
			}
			set = seenHolding(name, game, data.Conditions, data.Statuses)
		default:
			return nil, fmt.Errorf(
				"conditions member %q has unknown roster kind %q: %w", name, kind, ErrInvalidSession)
		}
		out[id] = set
	}

	return out, nil
}

// COMPILE-TIME PROOF that the seam answers the encounter's optional question
// beside Conditions. The encounter asks it by a type assertion on the value
// installed as the conditions seam, so it must be a method of THIS type.
var _ encounter.StatusShows = equipmentSeam{}

// StatusShows reports what each of the given members' bodies show because of
// the statuses it holds: from the character sheet's own answer
// ([character.Character.SeenAs]) for a player, and the monster sheet's
// ([monster.Monster.SeenAs]) for a creature. The activity is the first of the
// sheet's Body, which the rules already chose (the status given last); the
// visuals are every Drawn visual, in the rules' order.
//
// ONLY ABOUT WHO WAS ASKED, for the reason [equipmentSeam.Equipment] gives, and
// TRUTH that is not told who is looking: the composition snapshots it into
// each observer's sight testimony and never reads it live.
//
// # Who is left out
//
// A member left out of the answer shows nothing, which is also what a member
// holding no such status is. A door (KindWorld), a player whose sheet is not
// found, a monster with no sheet in this session record, a sheet holding no
// conditions, and a sheet that cannot be read are all left out: refusing an
// unreadable sheet is not this seam's job (every path that loads it to play
// is strict and refuses it there), and a refusal here would fail every sight
// refresh of an unrelated verb. A member who shows nothing is never given an
// empty entry.
func (s equipmentSeam) StatusShows(
	members []encounter.MemberID,
) (map[encounter.MemberID]encounter.StatusShown, error) {
	out := make(map[encounter.MemberID]encounter.StatusShown, len(members))
	game, err := s.statusGame()
	if err != nil {
		return nil, err
	}

	for _, id := range members {
		name := string(id)
		kind, ok := s.kinds[name]
		if !ok {
			return nil, fmt.Errorf(
				"status shows member %q has no roster kind: %w", name, ErrInvalidSession)
		}

		var shown encounter.StatusShown
		switch kind {
		case encounter.KindWorld:
			continue
		case encounter.KindMonster:
			sheet, found := npcSheet(s.data, name)
			if !found {
				continue
			}
			answer, known := s.monsterShows(sheet, game)
			if !known {
				continue
			}
			shown = answer
		case encounter.KindPlayer:
			data, fetchErr := s.sheets.load(s.ctx, "character", name)
			if fetchErr != nil {
				if errors.Is(fetchErr, ErrNoCharacter) {
					continue
				}
				return nil, fetchErr
			}
			answer, known := s.characterShows(data, game)
			if !known {
				continue
			}
			shown = answer
		default:
			return nil, fmt.Errorf(
				"status shows member %q has unknown roster kind %q: %w", name, kind, ErrInvalidSession)
		}

		if shown.Activity != "" || len(shown.Visuals) > 0 {
			out[id] = shown
		}
	}

	return out, nil
}

// monsterShows is what a monster's body shows, read from one system
// ([readsStatuses]): its held statuses' answer ([status.SheetRead.Seen])
// when it holds no condition and the verb has a game, its conditions'
// ([monster.Monster.SeenAs]) otherwise. known is false for a sheet that
// shows nothing because it holds nothing, and for one that cannot be read
// (see [equipmentSeam.StatusShows] for why that is not refused here).
func (s equipmentSeam) monsterShows(sheet *monster.Data, game *status.Game) (encounter.StatusShown, bool) {
	statuses := readsStatuses(game, len(sheet.Conditions) > 0)
	if !statuses && len(sheet.Conditions) == 0 {
		return encounter.StatusShown{}, false
	}
	loaded, err := playMonster(s.ctx, sheet, game)
	if err != nil {
		return encounter.StatusShown{}, false
	}
	if statuses {
		read, err := readStatuses(game, sheet.Statuses, loaded.SheetFacts())
		if err != nil {
			return encounter.StatusShown{}, false
		}
		return statusShownFromStatuses(read.read.Seen), true
	}
	answer, err := loaded.SeenAs()
	if err != nil {
		return encounter.StatusShown{}, false
	}
	return statusShownFrom(answer), true
}

// characterShows is monsterShows for a player's sheet
// ([character.Character.SeenAs] on the conditions side).
func (s equipmentSeam) characterShows(data *character.Data, game *status.Game) (encounter.StatusShown, bool) {
	loaded, err := playCharacter(s.ctx, data, game)
	if err != nil {
		return encounter.StatusShown{}, false
	}
	if readsStatuses(game, len(data.Conditions) > 0) {
		read, err := readStatuses(game, data.Statuses, loaded.SheetFacts())
		if err != nil {
			return encounter.StatusShown{}, false
		}
		return statusShownFromStatuses(read.read.Seen), true
	}
	answer, err := loaded.SeenAs()
	if err != nil {
		return encounter.StatusShown{}, false
	}
	return statusShownFrom(answer), true
}

// statusShownFrom reads a sheet's answer to how it is seen as what the
// encounter takes: the activity is the first of Body (the one that plays, the
// rules already chose it), and the visuals are every Drawn visual in order.
func statusShownFrom(seen *conditions.SeenAsOutput) encounter.StatusShown {
	var shown encounter.StatusShown
	if len(seen.Body) > 0 {
		shown.Activity = seen.Body[0].Activity
	}
	for _, drawn := range seen.Drawn {
		shown.Visuals = append(shown.Visuals, drawn.Visual)
	}
	return shown
}

// statusShownFromStatuses is [statusShownFrom] over the held statuses'
// answer ([status.SeenFrom]): the same reading of the rules' own order.
func statusShownFromStatuses(seen status.Seen) encounter.StatusShown {
	var shown encounter.StatusShown
	if len(seen.Body) > 0 {
		shown.Activity = seen.Body[0].Activity
	}
	for _, drawn := range seen.Drawn {
		shown.Visuals = append(shown.Visuals, drawn.Visual)
	}
	return shown
}

// seenConditions reports what a sheet's stored conditions name themselves by,
// through the conditions package's own reader, so this seam names no condition
// type and holds none. The set is non-nil even when empty: a sheet was read.
//
// AN ADDRESS HELD TWICE IS TOLD APART: two stored conditions at one address
// (the animated armor's poison and psychic immunity, no source) each carry
// their stored record, canonical ([jsoncanonicalizer.Transform]), as their
// Given, so no two rows are identical; a row whose address is held once
// carries none, as it always has.
//
// A sheet holding a condition that cannot be read is reported as nil —
// nothing observed — rather than failing the verb or listing the rest: the
// strict loaders refuse that sheet wherever it is played, and a list that
// left the unreadable one out would claim, known, that the member does not
// hold it, and unknown is never read as false.
func seenConditions(member string, raw []json.RawMessage) *encounter.ConditionSet {
	held, err := conditions.HeldAddresses(member, raw)
	if err != nil {
		return nil
	}
	count := make(map[encounter.ConditionKey]int, len(held))
	for _, address := range held {
		count[encounter.ConditionKey{ConditionRef: address.ConditionRef, SourceID: address.SourceID}]++
	}
	set := &encounter.ConditionSet{Conditions: make([]encounter.SeenCondition, 0, len(held))}
	for i, address := range held {
		row := encounter.SeenCondition{ConditionKey: encounter.ConditionKey{
			ConditionRef: address.ConditionRef, SourceID: address.SourceID,
		}}
		if count[row.ConditionKey] > 1 {
			canonical, err := jsoncanonicalizer.Transform(raw[i])
			if err != nil {
				return nil
			}
			row.Given = string(canonical)
		}
		set.Conditions = append(set.Conditions, row)
	}
	return set
}

// statusGame is the verb's game of statuses, the one the sheet seam beside
// this one reads with ([standingSeam.statusGame]); nil while statuses are not
// live. Errors: those of [Manager.statusesGame].
func (s equipmentSeam) statusGame() (*status.Game, error) {
	return standingSeam{data: s.data, facts: s.facts}.statusGame()
}

// seenHolding is what a member with this sheet is seen holding: its statuses
// when [readsStatuses] says so for game, its conditions otherwise.
func seenHolding(member string, game *status.Game, held []json.RawMessage, statuses []status.Data) *encounter.ConditionSet {
	if readsStatuses(game, len(held) > 0) {
		return seenStatuses(statuses)
	}
	return seenConditions(member, held)
}

// seenStatuses is a sheet's held statuses as a sighting carries them, in
// sheet order: each one's ref ([status.RefOf]), its link as the source, and
// what it was given with as [status.GivenKey] spells it, so a reader can give
// it again. The set is non-nil even when empty: a sheet was read. A status
// whose with cannot be written is unknown, as an unreadable condition is
// ([seenConditions]): the member's holdings are reported nil.
func seenStatuses(statuses []status.Data) *encounter.ConditionSet {
	set := &encounter.ConditionSet{Conditions: make([]encounter.SeenCondition, 0, len(statuses))}
	for _, held := range statuses {
		given, err := status.GivenKey(held.With)
		if err != nil {
			return nil
		}
		set.Conditions = append(set.Conditions, encounter.SeenCondition{
			ConditionKey: encounter.ConditionKey{ConditionRef: status.RefOf(held.ID).String(), SourceID: held.Link},
			Given:        given,
		})
	}
	return set
}

// conditionFingerprint is one member's holdings as a comparable string: its
// sorted addresses with what each was given with, so a status given again
// with different values is a changed holding, or a marker no address can
// spell when nothing was observed. Named apart from [encounter.ConditionKey], which is ONE held
// address; this is a member's whole set, flattened for comparison only.
func conditionFingerprint(set *encounter.ConditionSet) string {
	if set == nil {
		return "\x00unobserved"
	}
	parts := make([]string, 0, len(set.Conditions))
	for _, held := range set.Conditions {
		parts = append(parts, held.ConditionRef+"\x1f"+held.SourceID+"\x1f"+held.Given)
	}
	sort.Strings(parts)
	return strings.Join(parts, "\x1e")
}

// recheckChangedConditions is condition freshness (rpg-project#520, R19): a
// CHANGE to a member's conditions refreshes the sightings of that member at
// commit, the same way an equipment change does through [Manager.Recheck],
// because a row must not outlive the condition it describes.
//
// # It is an event, not a standing diff
//
// Only members this verb touched can have changed: a player whose sheet the
// verb wrote ([writeScope.sheetsWritten]), or a monster whose sheet the verb
// replaced with different conditions than it held before
// ([writeScope.npcConditionsBefore]). Both are recorded where the write
// happens; nothing is keyed at the verb's open, and a monster this verb never
// wrote is never fingerprinted. A member the verb never touched is never
// compared, so a sighting that is legitimately stale — a watcher who cannot
// see the member now, or a change no verb declared — draws no re-look, no
// beat and no sheet read on any later commit. For each touched member, what
// it holds now is compared with every observer's current sight of it
// ([encounter.Encounter.ObservedContext], testimony); the members some
// sighting describes differently are re-looked, in sorted order. A sight
// refresh earlier in the verb already wrote the truth into what it refreshed,
// so a touched member already seen afresh draws nothing.
//
// The sheets read here are only those the verb itself wrote, after it acted;
// no sheet is read before the verb has acted, which the verbs' load-order laws
// forbid. A sighting that observed no conditions (testimony from before
// sightings carried them) is unknown rather than stale. A finished encounter
// has no one left to look.
//
// Accepted cost: every condition change a watcher can see sends that watcher a
// sighting "changed" beat naming the member — never the condition.
func (m *Manager) recheckChangedConditions(scope *writeScope) error {
	touched := make(map[encounter.MemberID]bool, len(scope.sheetsWritten))
	for id := range scope.sheetsWritten {
		touched[id] = true
	}
	game, err := scope.standing.statusGame()
	if err != nil {
		return fmt.Errorf("condition freshness: %w", err)
	}
	for id, before := range scope.npcConditionsBefore {
		sheet, found := npcSheet(scope.data, string(id))
		if !found {
			continue
		}
		// A monster read from its statuses has no "before" of them kept
		// (write.go fingerprints conditions), so a replaced one is always
		// compared with what its watchers saw, which is where a change shows.
		if readsStatuses(game, len(sheet.Conditions) > 0) ||
			conditionFingerprint(seenConditions(sheet.ID, sheet.Conditions)) != before {
			touched[id] = true
		}
	}
	if len(touched) == 0 {
		return nil
	}

	roster, err := scope.enc.Members()
	if err != nil {
		return fmt.Errorf("condition freshness: %w", translate(err))
	}
	asked := make([]encounter.MemberID, 0, len(touched))
	for _, member := range roster {
		if touched[member.ID] {
			asked = append(asked, member.ID)
		}
	}
	if len(asked) == 0 {
		return nil
	}
	truth, err := equipmentBeside(scope.standing).Conditions(asked)
	if err != nil {
		return err
	}

	stale := make(map[encounter.MemberID]bool)
	for _, observer := range roster {
		if observer.Kind == encounter.KindWorld {
			continue
		}
		observed, err := scope.enc.ObservedContext(&encounter.ViewInput{Member: observer.ID})
		if err != nil {
			return fmt.Errorf("condition freshness for %q: %w", observer.ID, translate(err))
		}
		for _, seen := range observed.Members {
			now, isTouched := truth[seen.ID]
			if !isTouched || seen.Conditions == nil || stale[seen.ID] {
				continue
			}
			if conditionFingerprint(seen.Conditions) != conditionFingerprint(now) {
				stale[seen.ID] = true
			}
		}
	}
	if len(stale) == 0 {
		return nil
	}
	changed := make([]encounter.MemberID, 0, len(stale))
	for id := range stale {
		changed = append(changed, id)
	}
	sort.Slice(changed, func(i, j int) bool { return changed[i] < changed[j] })
	if _, err := scope.enc.Recheck(&encounter.RecheckInput{Members: changed}); err != nil {
		if errors.Is(err, encounter.ErrClosed) {
			return nil
		}
		return fmt.Errorf("condition freshness: %w", translate(err))
	}
	return nil
}
