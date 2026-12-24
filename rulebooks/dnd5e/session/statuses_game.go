// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE GAME PER VERB (statuses-are-data, session task S1).
//
// A game's statuses are the rulebook's and the site's, joined by id
// ([status.NewGame]). The two are kept differently, on purpose:
//
//   - the site's are compiled once, at Launch, and saved with the session
//     ([SessionData.Statuses]); nothing writes them again, so a running game
//     keeps the site statuses it started with, and an author's later edit
//     reaches only games launched afterwards;
//   - the rulebook's are never saved: every game is built over
//     [status.Rulebook] as it is now, so a fix to the rules reaches a game
//     already running.
//
// A verb builds its game once, at the first ask ([writeScope.game]), and
// keeps it for that verb alone; no game outlives the verb that built it (S4).
// A read that holds a session but no scope asks [Manager.statusesGame] for
// the same game. While statuses are not live ([Config.StatusesLive]) no verb
// has a game; launch and [Manager.CheckContent] build and check one anyway.

// isRulebookStatus is whether id is one of the rulebook's statuses
// ([status.RulebookGame], [status.Game.Has]). A site status may not take one
// of them: [status.NewGame] refuses the join, and a site's `status:` word
// would read true for either.
func isRulebookStatus(id string) bool {
	return status.RulebookGame().Has(id)
}

// statusGameOf builds the game of a session: the rulebook's statuses as they are
// now, the site's as the session saved them at Launch, and the world's list
// as the host handed it for this verb ([WorldStatusRepository]). A nil
// session, or one launched with no site statuses, has none of the site's; a
// nil world has none of the world's.
//
// It joins and does not check: the site's statuses were checked whole when
// the run launched ([launchStatuses]), a world's entries when they were
// written ([status.CheckWorld]), and checking at every verb would cost
// several milliseconds a verb. A world entry is compiled the first time the
// game is asked for it, not here.
//
// Errors: the join refuses ([status.NewGame]), as [ErrInvalidWorld].
func statusGameOf(data *SessionData, world map[string]json.RawMessage) (*status.Game, error) {
	var site map[string]json.RawMessage
	if data != nil {
		site = data.Statuses
	}
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: site, World: world})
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

	return statusGameOf(data, world)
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

// launchStatuses is the site's statuses as a launch saves them
// ([SessionData.Statuses]): every status a line of the site or one of its
// table games can give, compiled with [status.CompileStatus] in id order and
// joined into one map, checked beside the world's list (nil: none). [CheckContent] compiles them the same way, so a
// studio's save and a launch refuse alike.
//
// Errors: the first refusal, as [ErrUnknownContent] naming the status and
// its path.
func launchStatuses(dungeon *dungeonspec.Compiled, world map[string]json.RawMessage) (map[string]json.RawMessage, error) {
	grants, pathOf := siteStatusesOf(dungeon)
	joined := newSiteStatuses()
	var refusals []StatusRefusal
	for _, id := range sortedGrantIDs(grants) {
		if isRulebookStatus(id) {
			refusals = append(refusals, rulebookIDRefusal(id, pathOf(id)))
			continue
		}
		refusals = append(refusals, joined.add(id, pathOf(id), grants[id])...)
	}
	refusals = append(refusals, joined.check(pathOf, world)...)
	if len(refusals) > 0 {
		r := refusals[0]
		return nil, fmt.Errorf("%w: status %q at %s: %s", ErrUnknownContent, r.StatusID, r.Path, r.Message)
	}

	return joined.site, nil
}

// siteStatusesOf is every status the site can give, by id, and the path a
// refusal about each names: a line's status at `statuses.<id>`, and one only
// a table game gives at `games.<game>.<id>`. One id has one body: a line's,
// or the first game's that gives it.
func siteStatusesOf(dungeon *dungeonspec.Compiled) (map[string]encounter.StatusGrant, func(string) string) {
	grants := siteStatusGrants(dungeon)
	paths := map[string]string{}
	for game, given := range gameStatusGivings(dungeon.GameTables) {
		id := given.Status
		if _, known := grants[id]; !known {
			grants[id] = encounter.StatusGrant{ID: id, Status: given.Block}
			paths[id] = "games." + game + "." + id
		}
	}
	pathOf := func(id string) string {
		if path, ok := paths[id]; ok {
			return path
		}

		return "statuses." + id
	}

	return grants, pathOf
}

// rulebookIDRefusal is the refusal of a site status that takes a rulebook
// status's id (rpg-project#1654).
func rulebookIDRefusal(id, path string) StatusRefusal {
	return StatusRefusal{StatusID: id, Path: path,
		Message: fmt.Sprintf("`%s` is a condition of the rules; a site's own status needs another id", id)}
}

// siteStatuses is the site's statuses being joined: each compiled status's
// entries ([status.CompileStatusOutput].Site), and which status put each
// entry there, so a refusal about an entry names the status the author
// wrote.
type siteStatuses struct {
	site  map[string]json.RawMessage
	owner map[string]string
}

// newSiteStatuses is an empty join.
func newSiteStatuses() *siteStatuses {
	return &siteStatuses{site: map[string]json.RawMessage{}, owner: map[string]string{}}
}

// add compiles one site status and joins its entries. Nothing of a status
// that is refused is joined. An entry another status already put there is
// joined once when it is the same JSON, and refused when it differs.
// An entry under a rulebook id is refused ([status.NewGame] refuses a site
// id that is a rulebook id); CompileStatus writes none, the concentrating
// status a status's concentration applies being the rulebook's own.
//
// A LINE'S UNTIL IS NOT THE STATUS'S. The status compiles once, without any
// giving's until: every status that holds something already ends, expired,
// when its [status.CountRounds] count lapses, whoever started that count, and
// each giving starts its own ([Manager.landStatus]). Two lines giving one
// status for different durations are one status and two counts.
func (s *siteStatuses) add(id, path string, grant encounter.StatusGrant) []StatusRefusal {
	compiled, err := status.CompileStatus(&status.CompileInput{ID: id, Status: grant.Status})
	if err != nil {
		return []StatusRefusal{{StatusID: id, Path: path, Message: err.Error()}}
	}
	entries := map[string]json.RawMessage{}
	var refusals []StatusRefusal
	for _, key := range slices.Sorted(maps.Keys(compiled.Site)) {
		text := compiled.Site[key]
		if isRulebookStatus(key) {
			refusals = append(refusals, StatusRefusal{StatusID: id, Path: path,
				Message: fmt.Sprintf("it compiles a status `%s`, and that id is a status of the rules", key)})
			continue
		}
		if held, ok := s.site[key]; ok && !bytes.Equal(held, text) {
			refusals = append(refusals, StatusRefusal{StatusID: id, Path: path,
				Message: fmt.Sprintf("it compiles a status `%s` that status %q compiles differently", key, s.owner[key])})
			continue
		}
		entries[key] = text
	}
	if len(refusals) > 0 {
		return refusals
	}
	for key, text := range entries {
		if _, ok := s.site[key]; !ok {
			s.site[key], s.owner[key] = text, id
		}
	}

	return nil
}

// check joins the site's statuses with the rulebook's and the world's list
// (nil: none; a studio's check has none) and checks the site's whole
// ([status.NewGame], [status.Game.Check]), since one status may name another,
// a world's among them.
// Each problem is one refusal of the status the author wrote, found by the
// id the problem starts with; one that names no joined entry is refused
// under the empty id.
func (s *siteStatuses) check(pathOf func(string) string, world map[string]json.RawMessage) []StatusRefusal {
	game, err := status.NewGame(&status.GameInput{Rulebook: status.Rulebook(), Site: s.site, World: world})
	if err != nil {
		return []StatusRefusal{s.refusal(err, pathOf)}
	}
	var refusals []StatusRefusal
	for _, problem := range game.Check() {
		refusals = append(refusals, s.refusal(problem, pathOf))
	}

	return refusals
}

// refusal is problem as a refusal of the status whose entry it names.
func (s *siteStatuses) refusal(problem error, pathOf func(string) string) StatusRefusal {
	text := problem.Error()
	for _, key := range slices.Sorted(maps.Keys(s.owner)) {
		if strings.HasPrefix(text, key+":") || strings.Contains(text, fmt.Sprintf("%q", key)) {
			id := s.owner[key]
			return StatusRefusal{StatusID: id, Path: pathOf(id), Message: text}
		}
	}

	return StatusRefusal{Message: text}
}
