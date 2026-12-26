// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE GAME PER VERB (statuses-are-data, session task S1).
//
// A game's statuses are the rulebook's and the world's, joined by id
// ([status.NewGame]); there are no site statuses (rpg-project#1932). A site
// lists statuses (a line's, a state's, a table game's, a custom item's
// block); they are the world's, written into the world's list by the host
// before a launch ([siteAuthored], [refuseUnlisted]) and checked at Launch
// with the one check a studio's save shares ([CheckContent],
// [status.CheckAuthored]). Nothing
// authored is saved with a session: the session keeps its world's id, and
// every verb asks the host for the list by it. The rulebook's are never
// saved either: every game is built over [status.Rulebook] as it is now.
//
// A verb builds its game once, at the first ask ([writeScope.game]), and
// keeps it for that verb alone; no game outlives the verb that built it (S4).
// A read that holds a session but no scope asks [Manager.statusesGame] for
// the same game.

// isRulebookStatus is whether id is one of the rulebook's statuses
// ([status.RulebookGame], [status.Game.Has]). A world's status may not take
// one of them ([status.CheckAuthored] refuses it).
func isRulebookStatus(id string) bool {
	return status.RulebookGame().Has(id)
}

// statusGameOf builds the game of a session: the rulebook's statuses as they
// are now and the world's list as the host handed it for this verb
// ([WorldStatusRepository]); a nil world has none of the world's.
//
// It joins and does not check: a world's entries are checked when they are
// written ([status.CheckWorld], [status.CheckAuthored] at Launch), and
// checking at every verb would cost several milliseconds a verb. A world
// entry is compiled the first time the game is asked for it, not here.
//
// The rulebook's half is built once and shared ([status.RulebookGame]);
// only the world's list is joined per verb ([status.Game.WithWorld]).
//
// Errors: the join refuses ([status.Game.WithWorld]), as [ErrInvalidWorld].
func statusGameOf(world map[string]json.RawMessage) (*status.Game, error) {
	game, err := status.RulebookGame().WithWorld(world)
	if err != nil {
		return nil, fmt.Errorf("the game's statuses: %w: %v", ErrInvalidWorld, err)
	}

	return game, nil
}

// statusesGame is the game a verb hands resolution: the session's game
// ([statusGameOf]), with the world's list asked of the host once
// ([Manager.worldStatusesOf]). Every verb's game comes through it.
// Errors: those of statusGameOf and of the world's list.
func (m *Manager) statusesGame(ctx context.Context, data *SessionData) (*status.Game, error) {
	world, err := m.worldStatusesOf(ctx, data)
	if err != nil {
		return nil, err
	}

	return statusGameOf(world)
}

// worldStatusesOf is the world's list the session plays in: one get of the
// host's [WorldStatusRepository] by the world id saved on the session
// ([SessionData.World]). Nil with no repository, no session or no world id.
// Errors: the repository's, naming the world.
func (m *Manager) worldStatusesOf(ctx context.Context, data *SessionData) (map[string]json.RawMessage, error) {
	if m.worldStatuses == nil || data == nil || data.World == "" {
		return nil, nil //nolint:nilnil // no world: an empty list, as the repository says nil means
	}
	world, err := m.worldStatuses.GetWorldStatuses(ctx, data.World)
	if err != nil {
		return nil, fmt.Errorf("the statuses of world %q: %w", data.World, err)
	}
	return world, nil
}

// game is the verb's game: the one its standing seam keeps on its facts memo
// ([standingSeam.statusGame]), so a verb builds one game whether a verb or a
// seam asks first. A scope with no standing seam yet has no game (nil), as a
// verb with statuses not live has none. Errors: those of
// [Manager.statusesGame], each time it is asked, since a failed build is not
// kept.
func (s *writeScope) game() (*status.Game, error) {
	return s.standing.statusGame()
}

// forgetGame drops the verb's game, so the next ask builds it afresh over
// what the verb has loaded since.
func (s *writeScope) forgetGame() {
	if s.standing.facts != nil {
		s.standing.facts.game = nil
	}
}

// siteAuthored is every status block the site writes, each where it is
// written: a status the site lists, once, at `statuses.<id>`
// ([dungeonspec.Compiled].Statuses: what a line, a state, a table game, a
// place or a custom item names by id). These are the
// world's ([status.CheckAuthored] checks them together; the host writes
// them into the world's list, [refuseUnlisted]), each under its own id; the
// run saves none of them.
func siteAuthored(dungeon *dungeonspec.Compiled) []status.Authored {
	if dungeon == nil {
		return nil
	}
	var out []status.Authored
	for _, id := range slices.Sorted(maps.Keys(dungeon.Statuses)) {
		out = append(out, status.Authored{ID: id, Status: dungeon.Statuses[id], At: "statuses." + id})
	}
	return out
}

// refuseUnlisted refuses a site listing a status the world's list lacks,
// naming the first by id and where it is written ([ErrNotOnWorldList]): a
// site lists the world's statuses and owns none, so one the world does not
// have is a launch refused, not a giving that fails when it lands. A
// rulebook id is the content check's to refuse ([rulebookIDRefusal]).
func refuseUnlisted(dungeon *dungeonspec.Compiled, world string, list map[string]json.RawMessage) error {
	for _, a := range siteAuthored(dungeon) {
		if _, ok := list[a.ID]; ok || isRulebookStatus(a.ID) {
			continue
		}
		return fmt.Errorf("%w: status %q at %s is not on world %q's list; the host writes it there before launching",
			ErrNotOnWorldList, a.ID, a.At, world)
	}
	return nil
}

// authoredRefusals is [status.CheckAuthored] of authored against world (nil:
// none), each problem a refusal of the status written where the problem
// names; one that names no place is refused under the empty id. An id in
// refused is already refused in the content check's own words and is left
// out of the check, so no status is refused twice for one mistake.
func authoredRefusals(world map[string]json.RawMessage, authored []status.Authored, refused map[string]bool) []StatusRefusal {
	authored = slices.DeleteFunc(slices.Clone(authored), func(a status.Authored) bool { return refused[a.ID] })
	var out []StatusRefusal
	for _, problem := range status.CheckAuthored(world, authored) {
		text := problem.Error()
		refusal := StatusRefusal{Message: text}
		for _, a := range authored {
			if rest, ok := strings.CutPrefix(text, a.At+": "); ok {
				refusal = StatusRefusal{StatusID: a.ID, Path: a.At, Message: rest}
				break
			}
		}
		out = append(out, refusal)
	}
	return out
}

// rulebookIDRefusal is the refusal of a status a site writes under a
// rulebook status's id (rpg-project#1654): the world may not take one
// ([status.CheckAuthored] refuses it too, in the rules' words; the
// content check says it in these, once).
func rulebookIDRefusal(id, path string) StatusRefusal {
	return StatusRefusal{StatusID: id, Path: path,
		Message: fmt.Sprintf("`%s` is a condition of the rules; a site's own status needs another id", id)}
}
