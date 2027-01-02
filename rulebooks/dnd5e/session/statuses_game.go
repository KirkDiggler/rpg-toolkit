// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE GAME PER VERB (statuses-are-data, session task S1).
//
// A game's statuses are the rulebook's and the world's, joined by id
// ([status.NewGame]); there are no site statuses (rpg-project#1932). A site
// names statuses by id only (a line's, a state's, a table game's, a place's,
// a custom item's; [dungeonspec.Compiled].Statuses); their words live solely
// in the world's list, written by the host. The session is the one judge of
// whether the world has each, at the content check and at Launch
// ([CheckContent], [refuseUnlisted]). Nothing authored is saved with a
// session: the session keeps its world's id, and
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

// rulebookGame is the rulebook's half of every verb's game
// ([status.RulebookGame]). A variable only so a black-box test can join
// statuses in the rules' own shape to it ([status.Game.WithShapes]) and
// drive a door through a step no rulebook status has yet; nothing else
// sets it.
var rulebookGame = status.RulebookGame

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
	game, err := rulebookGame().WithWorld(world)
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

// unlistedRefusal is the refusal of a status a site names that neither the
// rulebook nor the world's list has: the first path it is named at, and the
// plain words a host shows ([ErrNotOnWorldList] at a launch). A site names
// the world's statuses and owns none (rpg-project#1932: a site's file names
// a status only; its words live solely in the world's list), so the session
// is the one judge of whether the world has it. Ok is false for an id the
// game has.
func unlistedRefusal(named dungeonspec.NamedStatus, game *status.Game) (StatusRefusal, bool) {
	if game.Has(named.ID) {
		return StatusRefusal{}, false
	}
	at := ""
	if len(named.At) > 0 {
		at = named.At[0]
	}
	return StatusRefusal{StatusID: named.ID, Path: at, Message: fmt.Sprintf(
		"there is no status %q in the rulebook or the world's list; the host writes its words there before the site can launch",
		named.ID)}, true
}

// refuseUnlisted refuses a site naming a status neither the rulebook nor the
// world's list has, the first in id order at its first path
// ([unlistedRefusal], [ErrNotOnWorldList]): a launch refused, not a giving
// that fails when it lands.
//
// Errors: [ErrNotOnWorldList]; the world's list cannot be joined
// ([statusGameOf]).
func refuseUnlisted(dungeon *dungeonspec.Compiled, world string, list map[string]json.RawMessage) error {
	if dungeon == nil {
		return nil
	}
	game, err := statusGameOf(list)
	if err != nil {
		return err
	}
	for _, named := range dungeon.Statuses {
		if r, unlisted := unlistedRefusal(named, game); unlisted {
			return fmt.Errorf("%w: world %q: status %q at %s: %s", ErrNotOnWorldList, world, r.StatusID, r.Path, r.Message)
		}
	}
	return nil
}
