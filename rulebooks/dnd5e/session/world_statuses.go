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
	"slices"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/features"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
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
// A THING'S STATUS IS THE WORLD'S. A thing that gives a status the author
// wrote ([combatActions.StatusGiving.Defined]) gives the world's entry by
// its own id, so its holder reads it from the world's list, whoever holds
// the thing now.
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

// ErrWorldStatusClash is a thing brought into a run whose status is written
// otherwise than the status of that name already in the run's world list
// (the interim list, [RunWorldStatuses]). Its sentence names the thing and
// the status.
var ErrWorldStatusClash = errors.New("a thing's status is written otherwise than the one of that name in this world")

// WorldStatusClashError is [ErrWorldStatusClash]'s detail: the thing and
// its status, as a player reads them.
type WorldStatusClashError struct {
	// Thing is the clashing thing's name, as the player reads it.
	Thing string
	// Status is the status's id as the thing names it.
	Status string
}

// Error is the sentence a player is shown.
func (e *WorldStatusClashError) Error() string {
	return fmt.Sprintf("%s gives %q, and this world already has a status of that name that works otherwise; "+
		"it cannot be brought here", e.Thing, e.Status)
}

// Unwrap exposes the sentinel.
func (e *WorldStatusClashError) Unwrap() error { return ErrWorldStatusClash }

// worldEntry is one author's block found in a thing: the status's world id,
// its words, and the thing it was found in (for a clash's sentence).
type worldEntry struct {
	id    string
	words json.RawMessage
	thing string
}

// worldGatherer is the interim list's own door ([RunWorldStatuses]): it
// gathers the author's blocks the session finds in play. A host's real
// list does not have it, and then nothing is gathered.
type worldGatherer interface {
	// gatherWorldStatuses adds found to world's list. An entry whose id the
	// list has with other words refuses the whole gathering, naming it
	// ([WorldStatusClashError]); nothing is written then.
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

// siteItemsAuthored is every status block the site's custom items give, in
// item id order, each at `items.<item>`: the site's things are the world's.
// An item that does not compile gives none here; the content check refuses
// it, naming it ([CheckContent]).
func siteItemsAuthored(dungeon *dungeonspec.Compiled) []status.Authored {
	items := siteItemGrants(dungeon)
	var out []status.Authored
	for _, id := range slices.Sorted(maps.Keys(items)) {
		grant := items[id]
		if _, rulebook := grant.Ref(); rulebook {
			continue
		}
		compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: grant.Item})
		if err != nil {
			continue
		}
		for _, entry := range worldEntriesOf(compiled.Description) {
			out = append(out, status.Authored{ID: entry.id, Status: entry.words, At: "items." + id})
		}
	}
	return out
}

// worldEntriesOfAuthored is authored as the interim list gathers it: each
// block under its own id, the place it is written naming it in a clash.
func worldEntriesOfAuthored(authored []status.Authored) []worldEntry {
	out := make([]worldEntry, 0, len(authored))
	for _, a := range authored {
		out = append(out, worldEntry{id: a.ID, words: bytes.Clone(a.Status), thing: a.At})
	}
	return out
}

// worldEntriesOfSheet is every author's block the things on a character's
// sheet give: a thing carried in from another run brings its status.
func worldEntriesOfSheet(sheet *character.Data) []worldEntry {
	if sheet == nil {
		return nil
	}
	var out []worldEntry
	for _, row := range sheet.Inventory {
		if row.Authored != nil {
			out = append(out, worldEntriesOf(row.Authored.Description)...)
		}
	}
	return out
}

// worldEntriesOf is every author's block a thing's grants give, in grant
// name order. A grant whose values cannot be read gives none here: the
// sheet's own load refuses it.
func worldEntriesOf(description magicitems.Description) []worldEntry {
	statusAbility := *refs.Actions.Status()
	var out []worldEntry
	for _, name := range slices.Sorted(maps.Keys(description.Grants)) {
		grant := description.Grants[name]
		if grant.Ability != statusAbility {
			continue
		}
		var params features.StatusParameters
		if err := json.Unmarshal(grant.Parameters, &params); err != nil {
			continue
		}
		if params.ID == "" || len(bytes.TrimSpace(params.Defined)) == 0 {
			continue
		}
		out = append(out, worldEntry{id: params.ID, words: bytes.Clone(params.Defined), thing: description.Name})
	}
	return out
}

// RunWorldStatuses is the toolkit's interim [WorldStatusRepository], until
// the host has a world list of its own: it is kept in the host's session
// repository under a key of its own ([runWorldStatusesKey]), never inside a
// session's [SessionData], and it GATHERS the author's blocks the session
// finds in play: every status block the site writes (a line's, a state's,
// a table game's, a custom item's, [siteAuthored]), at Launch, and every
// status the things on a joining character's sheet give, at Launch and at
// Join. Each is kept under its own id. A launch with no world id plays in
// a world of its own, keyed by the session's id ([LaunchInput.World]); it
// is also the list a host with none of its own is given
// ([Config.WorldStatuses]).
//
// What it falls short of: a list gathered per run does not hear an author's
// edit to a site's thing until a run is launched afresh; two things of one
// status id with different blocks cannot share a run, the second refused
// where it is brought in ([WorldStatusClashError]); and a status whose
// thing never enters a run (held from an earlier one) is not on that run's
// list.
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
// refuse the gathering, naming the thing.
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
				return &WorldStatusClashError{Thing: entry.thing, Status: entry.id}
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
