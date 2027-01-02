// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// status_landing.go is A CREATURE'S MACHINE REACTS TO A STATUS AT ONCE
// (rpg-project#1656, ruling 38 on rpg-project#851), the session's half. THE TWO
// MACHINES NEVER TOUCH: nothing in the effect machine or the conditions learns
// of a creature's behaviour machine, and nothing in the encounter reads a
// status. The session is the courier: it reads what a verb changed on a
// creature's sheet and asks the encounter to land the moment
// ([encounter.Encounter.LandStatusChanges]).
//
// WHAT LANDS IS WHAT CHANGED over the verb, whatever road gave it (a line, a
// machine state, a thing, a table, a cast, a lapse, a rest): the held list the
// status word reads (site statuses and the rulebook's conditions) of a monster
// sheet the verb wrote, before and after, COPY BY COPY: a status held twice (two
// givers, or a status that stacks) is two holdings, told apart by its id, its
// link and what it was given with ([statusCopies]), so a second giving lands
// its own moment with its own giver and one copy ending while the other stays
// lands its ended. A player's character has no machine and lands nothing.
//
// ONE PASS PER VERB, ACROSS COMMITS: after landing, what a creature holds NOW
// is what it has been told of, and a status given while those answers are
// carried out is taken in as already seen, so no status lands twice in a verb
// and two creatures cannot pass statuses back and forth. A creature down or in
// a fight is not stepped and not told afterwards either (it reads the status
// itself, with `status:<id>`, once it can act). NOTHING NEW IS SAVED: if the
// run stops between the sheets' save and the encounter's, the status stands
// and the moment is lost.
//
// A LANDING NEVER FAILS THE VERB and never takes a status back: a fault is
// reported on the save report and the verb goes on.

// heldCopy is one holding a creature is told of: the status's id and who
// gave it.
type heldCopy struct {
	id    string
	giver string
}

// statusCopies is what a sheet holds,
// copy by copy: each held status (a site's and the rulebook's alike, as the
// status word reads them) keyed by its id, its link and what it was given
// with ([status.GivenKey]), the same three that tell two copies apart in
// [conditionFingerprint], with who gave it, its [status.GiverHole]. Two
// copies of one status are two holdings. A copy no player is told of
// ([status.Game.QuietHeld] asked of game: a keeper's record of a status kept
// for its giver, a group's record, yet_to_act, a world status told never) is
// no holding. ok is false when the sheet does not load in game, or what a
// status was given with cannot be written: the sheet is then not compared.
func statusCopies(game *status.Game, saved []status.Data) (map[string]heldCopy, bool) {
	game = quietBy(game).game
	loaded, err := game.LoadHeld(saved)
	if err != nil {
		return nil, false
	}
	held := map[string]heldCopy{}
	for i, d := range saved {
		if game.QuietHeld(loaded[i]) {
			continue
		}
		given, err := status.GivenKey(d.With)
		if err != nil {
			return nil, false
		}
		giver, _ := d.With[status.GiverHole].(string)
		held[d.ID+"\x1f"+d.Link+"\x1f"+given] = heldCopy{id: d.ID, giver: giver}
	}
	return held, true
}

// heldNow is what a monster sheet holds now as the status word reads it:
// its statuses copy by copy ([statusCopies]). ok is false when the sheet
// cannot be read so, in the verb's game.
func heldNow(scope *writeScope, sheet *monster.Data) (map[string]heldCopy, bool) {
	game, err := scope.game()
	if err != nil {
		return nil, false
	}
	return statusCopies(game, sheet.Statuses)
}

// seeStatusesBefore takes in, the first time a verb replaces a monster
// sheet, what it held before as already seen: that is the "before"
// [Manager.landStatusChanges] compares with.
func (s *writeScope) seeStatusesBefore(id encounter.MemberID, before *monster.Data) {
	if _, known := s.statusSeen[id]; !known {
		if held, ok := heldNow(s, before); ok {
			s.noteStatusSeen(id, held)
		}
	}
}

func (m *Manager) landStatusChanges(ctx context.Context, scope *writeScope) {
	ids := make([]encounter.MemberID, 0, len(scope.npcSheetsReplaced))
	for id := range scope.npcSheetsReplaced {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		sheet, found := npcSheet(scope.data, string(id))
		if !found {
			continue
		}
		now, ok := heldNow(scope, sheet)
		if !ok {
			continue
		}
		// What it held before this verb was taken in as seen when the verb
		// first replaced its sheet ([writeScope.seeStatusesBefore]); a sheet
		// whose holdings could not be read then is compared with nothing.
		seen := scope.statusSeen[id]
		var changes []encounter.StatusChange
		for _, key := range heldKeys(now) {
			if _, told := seen[key]; !told {
				changes = append(changes, encounter.StatusChange{ID: now[key].id, Giver: m.perceivedGiver(scope, id, now[key].giver)})
			}
		}
		for _, key := range heldKeys(seen) {
			if _, still := now[key]; !still {
				changes = append(changes, encounter.StatusChange{ID: seen[key].id, Ended: true})
			}
		}
		scope.noteStatusSeen(id, now)
		if len(changes) == 0 {
			continue
		}
		_, err := scope.enc.LandStatusChanges(&encounter.LandStatusChangesInput{Member: id, Changes: changes})
		if err != nil {
			scope.faults = append(scope.faults, fmt.Sprintf("a creature did not hear of its status change: %s", id))
		}
	}
}

// absorbStatusChanges takes in what the creatures hold now as seen, after the
// statuses a landing's answers made due were given: they land no moment in this
// verb (the loop guard: one pass per verb).
func (m *Manager) absorbStatusChanges(scope *writeScope) {
	for id := range scope.npcSheetsReplaced {
		sheet, found := npcSheet(scope.data, string(id))
		if !found {
			continue
		}
		if now, ok := heldNow(scope, sheet); ok {
			scope.noteStatusSeen(id, now)
		}
	}
}

// noteStatusSeen records the holdings a creature has been told of.
func (s *writeScope) noteStatusSeen(id encounter.MemberID, held map[string]heldCopy) {
	if s.statusSeen == nil {
		s.statusSeen = map[encounter.MemberID]map[string]heldCopy{}
	}
	s.statusSeen[id] = held
}

// heldKeys is held's keys in order, so the changes a creature is told are
// built the same way every run.
func heldKeys(held map[string]heldCopy) []string {
	keys := make([]string, 0, len(held))
	for key := range held {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// perceivedGiver is the giver a moment names to a creature: the member who gave
// the status, only when the creature could perceive them (the encounter's own
// sense rule for who it sees); otherwise empty, and a row answers to the room.
// Knowledge is carried by a sense, never magic. Nobody names themselves.
func (m *Manager) perceivedGiver(scope *writeScope, creature encounter.MemberID, giver string) encounter.MemberID {
	if giver == "" || encounter.MemberID(giver) == creature {
		return ""
	}
	observed, err := scope.enc.ObservedContext(&encounter.ViewInput{Member: creature})
	if err != nil {
		return ""
	}
	if !slices.ContainsFunc(observed.Members, func(seen encounter.ObservedContextMember) bool { return seen.ID == encounter.MemberID(giver) }) {
		return ""
	}
	return encounter.MemberID(giver)
}
