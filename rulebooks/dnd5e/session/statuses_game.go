// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
// block); they are the world's, gathered into the world's list at Launch
// ([siteAuthored], [RunWorldStatuses]) and checked there with the one check
// a studio's save shares ([CheckContent], [status.CheckAuthored]). Nothing
// authored is saved with a session: the session keeps its world's id, and
// every verb asks the host for the list by it. The rulebook's are never
// saved either: every game is built over [status.Rulebook] as it is now.
//
// A verb builds its game once, at the first ask ([writeScope.game]), and
// keeps it for that verb alone; no game outlives the verb that built it (S4).
// A read that holds a session but no scope asks [Manager.statusesGame] for
// the same game. While statuses are not live ([Config.StatusesLive]) no verb
// has a game; launch and [Manager.CheckContent] check the site anyway.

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
// Errors: the join refuses ([status.NewGame]), as [ErrInvalidWorld].
func statusGameOf(world map[string]json.RawMessage) (*status.Game, error) {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), World: world})
	if err != nil {
		return nil, fmt.Errorf("the game's statuses: %w: %v", ErrInvalidWorld, err)
	}

	return game, nil
}

// statusesGame is the game a verb hands resolution: nil while statuses are
// not live ([Config.StatusesLive]), so no call leaves the legacy path, and
// the session's game ([statusGameOf]) once they are, with the world's list
// asked of the host once ([Manager.worldStatusesOf]). It is the one place
// the setting is read; every verb's game comes through it.
// Errors: those of statusGameOf and of the world's list.
func (m *Manager) statusesGame(ctx context.Context, data *SessionData) (*status.Game, error) {
	if !m.statusesLive {
		return nil, nil //nolint:nilnil // no game is the answer while statuses are not live
	}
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

// forgetGame drops the verb's game, so the next ask builds it afresh: a verb
// that has just added to the world's list ([Manager.gatherWorld]) plays the
// list it added to.
func (s *writeScope) forgetGame() {
	if s.standing.facts != nil {
		s.standing.facts.game = nil
	}
}

// siteAuthored is every status block the site writes, each where it is
// written: a line's or a state's grant at `statuses.<id>`, a table game's
// giving at `games.<game>.<id>`, a custom item's grant at `items.<item>`.
// These are the world's ([status.CheckAuthored] checks them together;
// [RunWorldStatuses] gathers them), each under its own id. A rulebook
// giving (no block) is not authored and is left out.
func siteAuthored(dungeon *dungeonspec.Compiled) []status.Authored {
	if dungeon == nil {
		return nil
	}
	var out []status.Authored
	grants := siteStatusGrants(dungeon)
	for _, id := range sortedGrantIDs(grants) {
		if len(bytes.TrimSpace(grants[id].Status)) == 0 {
			continue
		}
		out = append(out, status.Authored{ID: id, Status: grants[id].Status, At: "statuses." + id})
	}
	for game, given := range gameStatusGivings(dungeon.GameTables) {
		if len(bytes.TrimSpace(given.Block)) == 0 {
			continue
		}
		out = append(out, status.Authored{ID: given.Status, Status: given.Block, At: "games." + game + "." + given.Status})
	}
	out = append(out, siteItemsAuthored(dungeon)...)
	return out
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
