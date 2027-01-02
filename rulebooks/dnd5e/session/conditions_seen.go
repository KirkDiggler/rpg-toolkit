// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// What everyone is holding, in the sense of statuses: the third fact of a
// sighting after position and hands (rpg-project#520, ruling R16).
//
// It is answered where the sheets are, by the same seam that answers hands,
// for the same reasons that seam's godoc gives: the composition holds no sheet
// and cannot (law C1), this answer is TRUTH and is not told who is looking, and
// the composition snapshots it into each observer's own sight testimony at
// refresh and never reads it live. Every condition a member holds is reported;
// nothing is filtered as imperceptible (R16).

// COMPILE-TIME PROOF that the seam answers the composition's HeldStatuses
// capability, which an encounter requires beside Equipment.
var _ encounter.HeldStatuses = equipmentSeam{}

// HeldStatuses reports which statuses each of the given members holds, as the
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
//     empty when the sheet holds no statuses, because that is a real
//     observation.
//
// # A sheet is seen holding its statuses
//
// Each as the row ([seenStatuses]) of its ref ([status.RefOf]), its link as
// the source, and what it was given with ([status.GivenKey]). A status whose
// with cannot be written makes the member's holdings unknown (nil).
// Refusing that sheet is not this seam's job: every path that loads it to
// play — Join's projection, Resolve — is strict and refuses it there
// (TestARejoinPastAnUnloadableStatusRefusesAndWritesNothing). This seam is a
// read beside those, asked during sight refreshes, so it neither repeats that
// refusal nor lists the rest, which would claim the unreadable one is known
// to be absent.
func (s equipmentSeam) HeldStatuses(
	members []encounter.MemberID,
) (map[encounter.MemberID]*encounter.StatusSet, error) {
	out := make(map[encounter.MemberID]*encounter.StatusSet, len(members))
	game, err := s.statusGame()
	if err != nil {
		return nil, err
	}

	for _, id := range members {
		name := string(id)
		kind, ok := s.kinds[name]
		if !ok {
			return nil, fmt.Errorf(
				"held statuses member %q has no roster kind: %w", name, ErrInvalidSession)
		}

		var set *encounter.StatusSet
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
			set = seenStatuses(game, sheet.Statuses)
		case encounter.KindPlayer:
			data, fetchErr := s.sheets.load(s.ctx, "character", name)
			if fetchErr != nil {
				if errors.Is(fetchErr, ErrNoCharacter) {
					out[id] = nil
					continue
				}
				return nil, fetchErr
			}
			set = seenStatuses(game, data.Statuses)
		default:
			return nil, fmt.Errorf(
				"statuses member %q has unknown roster kind %q: %w", name, kind, ErrInvalidSession)
		}
		out[id] = set
	}

	return out, nil
}

// COMPILE-TIME PROOF that the seam answers the encounter's optional question
// beside HeldStatuses. The encounter asks it by a type assertion on the value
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

// monsterShows is what a monster's body shows: its held statuses' answer
// ([status.SheetRead.Seen]). known is false for a sheet that cannot be read
// (see [equipmentSeam.StatusShows] for why that is not refused here).
func (s equipmentSeam) monsterShows(sheet *monster.Data, game *status.Game) (encounter.StatusShown, bool) {
	loaded, err := playMonster(s.ctx, sheet, game)
	if err != nil {
		return encounter.StatusShown{}, false
	}
	read, err := readStatuses(game, sheet.Statuses, loaded.SheetFacts())
	if err != nil {
		return encounter.StatusShown{}, false
	}
	return statusShownFromStatuses(read.read.Seen), true
}

// characterShows is monsterShows for a player's sheet.
func (s equipmentSeam) characterShows(data *character.Data, game *status.Game) (encounter.StatusShown, bool) {
	loaded, err := playCharacter(s.ctx, data, game)
	if err != nil {
		return encounter.StatusShown{}, false
	}
	read, err := readStatuses(game, data.Statuses, loaded.SheetFacts())
	if err != nil {
		return encounter.StatusShown{}, false
	}
	return statusShownFromStatuses(read.read.Seen), true
}

// statusShownFromStatuses is how the held statuses' answer
// ([status.SeenFrom]) shows, read in the rules' own order: the activity of
// the first of Body and every Drawn visual.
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

// statusGame is the verb's game of statuses, the one the sheet seam beside
// this one reads with ([standingSeam.statusGame]); nil while statuses are not
// live. Errors: those of [Manager.statusesGame].
func (s equipmentSeam) statusGame() (*status.Game, error) {
	return standingSeam{data: s.data, facts: s.facts}.statusGame()
}

// seenStatuses is a sheet's held statuses as a sighting carries them, in
// sheet order: each one's ref ([status.RefOf]), its link as the source, and
// what it was given with as [status.GivenKey] spells it, so a reader can give
// it again. The set is non-nil even when empty: a sheet was read. A status
// whose with cannot be written is unknown: the member's holdings are
// reported nil.
//
// A copy no player is told of ([status.Game.QuietHeld] in game, the rulebook's
// game when there is none: a keeper's or a group's record, yet_to_act, a world
// status told never) is in no sighting: nobody sees a creature hold it, so a
// watcher's sighting neither names it nor refreshes when it comes and goes.
// A sheet that does not load in game is unknown too (nil), as the
// unwritable with is.
func seenStatuses(game *status.Game, statuses []status.Data) *encounter.StatusSet {
	game = quietBy(game).game
	loaded, err := game.LoadHeld(statuses)
	if err != nil {
		return nil
	}
	set := &encounter.StatusSet{Statuses: make([]encounter.SeenStatus, 0, len(statuses))}
	for i, held := range statuses {
		if game.QuietHeld(loaded[i]) {
			continue
		}
		given, err := status.GivenKey(held.With)
		if err != nil {
			return nil
		}
		set.Statuses = append(set.Statuses, encounter.SeenStatus{
			StatusKey: encounter.StatusKey{StatusRef: status.RefOf(held.ID).String(), Link: held.Link},
			Given:     given,
		})
	}
	return set
}

// conditionFingerprint is one member's holdings as a comparable string: its
// sorted addresses with what each was given with, so a status given again
// with different values is a changed holding, or a marker no address can
// spell when nothing was observed. Named apart from [encounter.StatusKey], which is ONE held
// address; this is a member's whole set, flattened for comparison only.
func conditionFingerprint(set *encounter.StatusSet) string {
	if set == nil {
		return "\x00unobserved"
	}
	parts := make([]string, 0, len(set.Statuses))
	for _, held := range set.Statuses {
		parts = append(parts, held.StatusRef+"\x1f"+held.Link+"\x1f"+held.Given)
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
// replaced ([writeScope.npcSheetsReplaced]). Both are recorded where the
// write happens; nothing is keyed at the verb's open, and a monster this verb
// never wrote is never read. A member the verb never touched is never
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
	// A replaced monster is always compared with what its watchers saw,
	// which is where a change shows.
	for id := range scope.npcSheetsReplaced {
		if _, found := npcSheet(scope.data, string(id)); found {
			touched[id] = true
		}
	}
	if len(touched) == 0 {
		return nil
	}

	roster, err := scope.enc.Members()
	if err != nil {
		return fmt.Errorf("status freshness: %w", translate(err))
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
	truth, err := equipmentBeside(scope.standing).HeldStatuses(asked)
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
			return fmt.Errorf("status freshness for %q: %w", observer.ID, translate(err))
		}
		for _, seen := range observed.Members {
			now, isTouched := truth[seen.ID]
			if !isTouched || seen.Statuses == nil || stale[seen.ID] {
				continue
			}
			if conditionFingerprint(seen.Statuses) != conditionFingerprint(now) {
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
		return fmt.Errorf("status freshness: %w", translate(err))
	}
	return nil
}
