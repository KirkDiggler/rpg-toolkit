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

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE WORLD'S LIST OF STATUSES (rpg-project#1932).
//
// A game's statuses come from three lists, joined by id in the root
// ([status.NewGame]): the rulebook's, never saved, a fix reaching every
// game; the site's, compiled at Launch and saved with the session
// ([SessionData.Statuses]); and the WORLD'S, the statuses an author made for
// things, handed in by the host on every verb and never saved, so an edit
// to it reaches running games. There are no site statuses: what a site
// writes is the world's, under its own id (rpg-project#1932); a world id
// the rulebook has is refused where it is written ([status.CheckAuthored]).
//
// The session's part is the seam and nothing else: it reads the world id
// saved on the session ([SessionData.World]), asks the host's
// [WorldStatusRepository] once per verb, and hands the author's words to the
// root as [status.GameInput].World. It compiles nothing and decides nothing.
//
// A THING'S STATUS IS THE WORLD'S. A thing gives a status by id
// ([combatActions.StatusGiving].ID) and carries none of its words, so its
// holder reads it from the world's list, whoever holds the thing now; in a
// world whose list lacks it, the thing has nothing to give.
//
// A HELD WORLD STATUS WHOSE ENTRY IS GONE, CHANGED OR BROKEN loads inert
// in the root ([status.InertOf]): it does nothing, its holder and everyone
// else act as ever, and the sheet's row says why ([StatusRow].Inert).
// Missing is simply missing.

// WorldStatusRepository is the host's world list of statuses, key-value:
// one get, by world id, of the whole list as the author wrote it.
//
// Optional ([Config.WorldStatuses]): nil, or an empty world id on the
// session, is an empty list. A host may cache it as it likes; the session
// asks once per verb. [RunWorldStatuses] is the toolkit's interim one.
type WorldStatusRepository interface {
	// GetWorldStatuses returns the world's statuses by id, each in the
	// author's words (the words [status.CompileStatus] reads), each under
	// its own id. A world with no list returns an empty map and no error.
	GetWorldStatuses(ctx context.Context, world string) (map[string]json.RawMessage, error)
}

// worldEntry is one author's block a site lists: the status's world id,
// its words, and where it is written (for a clash's sentence).
type worldEntry struct {
	id    string
	words json.RawMessage
	where string
}

// worldGatherer is the interim list's own door ([RunWorldStatuses]): it
// gathers the author's blocks the session finds in play. A host's real
// list does not have it, and then nothing is gathered.
type worldGatherer interface {
	// gatherWorldStatuses adds found to world's list. An entry whose id the
	// list has with other words refuses the whole gathering, naming it
	// ([ErrUnknownContent]); nothing is written then. Launch's world check
	// ([status.CheckAuthored]) refuses such a site first, so this is the
	// list's own guard.
	gatherWorldStatuses(ctx context.Context, world string, found []worldEntry) error
}

// gatherWorld hands found to the host's list when it gathers
// ([worldGatherer]); nothing otherwise, and nothing for an empty world id.
func (m *Manager) gatherWorld(ctx context.Context, world string, found []worldEntry) error {
	gatherer, ok := m.worldStatuses.(worldGatherer)
	if !ok || world == "" || len(found) == 0 {
		return nil
	}
	return gatherer.gatherWorldStatuses(ctx, world, found)
}

// worldEntriesOfAuthored is authored as the interim list gathers it: each
// block under its own id, the place it is written naming it in a clash.
func worldEntriesOfAuthored(authored []status.Authored) []worldEntry {
	out := make([]worldEntry, 0, len(authored))
	for _, a := range authored {
		out = append(out, worldEntry{id: a.ID, words: bytes.Clone(a.Status), where: a.At})
	}
	return out
}

// RunWorldStatuses is the toolkit's interim [WorldStatusRepository], until
// the host has a world list of its own: it is kept in the host's session
// repository under a key of its own ([runWorldStatusesKey]), never inside a
// session's [SessionData], and it GATHERS the author's blocks the session
// finds in play: every status the site lists ([siteAuthored]), at Launch.
// Each is kept under its own id. A launch with no world id plays in
// a world of its own, keyed by the session's id ([LaunchInput.World]); it
// is also the list a host with none of its own is given
// ([Config.WorldStatuses]).
//
// What it falls short of: a list gathered per launch does not hear an
// author's edit to a site's status until a run is launched afresh; a site
// writing a status of an id the world has with other words is refused at
// launch, by the world's check; and a thing carried into a world whose
// sites never listed its status has nothing to give there.
//
// A host's real list replaces it by one line of configuration; nothing else
// in the toolkit changes.
func RunWorldStatuses(sessions SessionRepository) WorldStatusRepository {
	return runWorldStatuses{sessions: sessions}
}

// runWorldStatuses is [RunWorldStatuses].
type runWorldStatuses struct {
	sessions SessionRepository
}

// runWorldStatusesKey is the key the interim list of world is kept under
// in the session repository: no session id the host mints has the prefix.
func runWorldStatusesKey(world string) string {
	return "world-statuses/" + world
}

// GetWorldStatuses is the list gathered for world; empty when nothing has
// been. Errors: the repository fails.
func (r runWorldStatuses) GetWorldStatuses(ctx context.Context, world string) (map[string]json.RawMessage, error) {
	kept, err := r.sessions.GetSession(ctx, runWorldStatusesKey(world))
	if errors.Is(err, ErrNotFound) {
		return map[string]json.RawMessage{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("the world's statuses: %w", err)
	}
	if kept == nil {
		return nil, fmt.Errorf("the world's statuses: %w: no data and no error", ErrBadRepository)
	}
	return maps.Clone(kept.Statuses), nil
}

// gatherWorldStatuses adds found to the list of world and saves it when it
// grew. The same words under an id the list has are kept once; other words
// refuse the gathering, naming where they are written.
func (r runWorldStatuses) gatherWorldStatuses(ctx context.Context, world string, found []worldEntry) error {
	list, err := r.GetWorldStatuses(ctx, world)
	if err != nil {
		return err
	}
	grew := false
	for _, entry := range found {
		words := compactWords(entry.words)
		if kept, ok := list[entry.id]; ok {
			if !bytes.Equal(compactWords(kept), words) {
				return fmt.Errorf("%w: status %q at %s is written otherwise on the world's list",
					ErrUnknownContent, entry.id, entry.where)
			}
			continue
		}
		list[entry.id] = words
		grew = true
	}
	if !grew {
		return nil
	}
	if err := r.sessions.SaveSession(ctx, &SessionData{ID: runWorldStatusesKey(world), Statuses: list}); err != nil {
		return fmt.Errorf("the world's statuses: %w", err)
	}
	return nil
}

// compactWords is words without insignificant space, so one block written
// twice compares equal; words that are not JSON are kept as they are.
func compactWords(words json.RawMessage) json.RawMessage {
	var out bytes.Buffer
	if err := json.Compact(&out, words); err != nil {
		return bytes.Clone(words)
	}
	return out.Bytes()
}

// worldStatusesOrRun is the host's world list ([Config.WorldStatuses]), or
// the interim one over the host's sessions when it has none
// ([RunWorldStatuses]): a site's statuses are its world's, so a session
// always has a list to gather them into.
func worldStatusesOrRun(cfg *Config) WorldStatusRepository {
	if cfg.WorldStatuses != nil {
		return cfg.WorldStatuses
	}
	if cfg.Sessions == nil {
		return nil
	}
	return RunWorldStatuses(cfg.Sessions)
}
