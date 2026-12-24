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
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	combatActions "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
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
// to it reaches running games. The world's ids start with
// [status.WorldPrefix], which no rulebook or site id may, so the three never
// meet.
//
// The session's part is the seam and nothing else: it reads the world id
// saved on the session ([SessionData.World]), asks the host's
// [WorldStatusRepository] once per verb, and hands the author's words to the
// root as [status.GameInput].World. It compiles nothing and decides nothing.
//
// A THING'S STATUS IS THE WORLD'S. A thing that gives a status the author
// wrote ([combatActions.StatusGiving.Defined]) gives the world's entry
// under the world id ([worldStatusID]) when the verb's game has it
// ([worldGivingOf]), so its holder holds the world's id and reads it from
// the world's list, whoever holds the thing now.

// WorldStatusRepository is the host's world list of statuses, key-value:
// one get, by world id, of the whole list as the author wrote it.
//
// Optional ([Config.WorldStatuses]): nil, or an empty world id on the
// session, is an empty list. A host may cache it as it likes; the session
// asks once per verb. [RunWorldStatuses] is the toolkit's interim one.
type WorldStatusRepository interface {
	// GetWorldStatuses returns the world's statuses by id, each in the
	// author's words (the words [status.CompileStatus] reads). Every id
	// starts with [status.WorldPrefix]. A world with no list returns an
	// empty map and no error.
	GetWorldStatuses(ctx context.Context, world string) (map[string]json.RawMessage, error)
}

// worldStatusID is the world's id of a thing's status: the author's id
// under [status.WorldPrefix]. The interim list mints it from the giving's
// id ([RunWorldStatuses]); the real one mints it when an entry is added.
func worldStatusID(id string) string {
	return status.WorldPrefix + id
}

// worldGivingOf is the giving a thing's status takes in game: the world's
// entry for an author's block, under its world id, when game has that id; the giving as written otherwise (no game, a
// rulebook giving, a world list without it), which keeps the legacy road.
func worldGivingOf(game *status.Game, giving *combatActions.StatusGiving) *combatActions.StatusGiving {
	if game == nil || giving == nil || giving.Rulebook() {
		return giving
	}
	id := worldStatusID(giving.ID)
	if !game.Has(id) {
		return giving
	}
	// The block rides along unread: the world's entry is what is given and
	// read ([status.Game.Has] answers it first), and the description's own
	// check reads a giving with no block as a rulebook status's.
	out := giving.Clone()
	out.ID = id
	return &out
}

// worldDefinitionOf is definition with its status giving put in game's
// world ([worldGivingOf]); definition itself when nothing changes.
func worldDefinitionOf(game *status.Game, definition *combatActions.Definition) *combatActions.Definition {
	giving := statusGivingOf(definition)
	world := worldGivingOf(game, giving)
	if world == giving {
		return definition
	}
	out := definition.Clone()
	out.Effect.Status = world
	return &out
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
	// Status is the status's id as the thing names it, without the world's
	// prefix.
	Status string
}

// Error is the sentence a player is shown.
func (e *WorldStatusClashError) Error() string {
	return fmt.Sprintf("%s gives %q, and this world already has a status of that name that works otherwise; "+
		"it cannot be brought here", e.Thing, e.Status)
}

// Unwrap exposes the sentinel.
func (e *WorldStatusClashError) Unwrap() error { return ErrWorldStatusClash }

// ErrWorldStatusGone refuses a verb whose acting member holds a status of
// the world's list that the list no longer has (rpg-project#1932: an
// author's entry edited away while the game runs). Its sentence names the
// status. What should become of such a status is the operator's call; until
// it is made, its holder's verbs refuse and say why.
var ErrWorldStatusGone = errors.New("a status held is gone from this world's list")

// WorldStatusGoneError is [ErrWorldStatusGone]'s detail: the member and the
// status, as the player reads them.
type WorldStatusGoneError struct {
	// Member is the acting member who holds it.
	Member string
	// Status is the status's id without the world's prefix: its title went
	// with its entry.
	Status string
}

// Error is the sentence the acting member is shown.
func (e *WorldStatusGoneError) Error() string {
	return fmt.Sprintf("You hold %q, which this world no longer has; you cannot act until it is put back.", e.Status)
}

// Unwrap exposes the sentinel.
func (e *WorldStatusGoneError) Unwrap() error { return ErrWorldStatusGone }

// goneWorldStatus is the first of saved that is a world status game does
// not have ([status.IsWorldID], [status.Game.Has]); "" when none is, or
// there is no game.
func goneWorldStatus(game *status.Game, saved []status.Data) string {
	if game == nil {
		return ""
	}
	for _, d := range saved {
		if status.IsWorldID(d.ID) && !game.Has(d.ID) {
			return d.ID
		}
	}
	return ""
}

// refuseGoneWorldStatus refuses a verb actor acts in when the actor holds a
// world status the verb's game does not have ([WorldStatusGoneError]),
// before anything is asked or written. The actor's saved statuses are read
// from the session's stat blocks for a creature, else from the character
// repository; no game (statuses not live) and [anyWaitingRoll] refuse
// nothing.
//
// Errors: the refusal; the game cannot be built; the sheet cannot be read.
func (m *Manager) refuseGoneWorldStatus(ctx context.Context, scope *writeScope, actor string) error {
	if actor == anyWaitingRoll {
		return nil
	}
	game, err := scope.game()
	if err != nil || game == nil {
		return err
	}
	saved, err := m.savedStatusesOf(ctx, scope, actor)
	if err != nil {
		return err
	}
	if gone := goneWorldStatus(game, saved); gone != "" {
		return &WorldStatusGoneError{Member: actor, Status: strings.TrimPrefix(gone, status.WorldPrefix)}
	}
	return nil
}

// savedStatusesOf is the statuses member holds as saved: its stat block's
// in the session for a creature, its character sheet's otherwise. A member
// with no sheet holds none here; the verb refuses it in its own words.
func (m *Manager) savedStatusesOf(ctx context.Context, scope *writeScope, member string) ([]status.Data, error) {
	if sheet, found := npcSheet(scope.data, member); found {
		return sheet.Statuses, nil
	}
	record, err := m.sheetsFor(scope).load(ctx, "actor", member)
	if errors.Is(err, ErrNoCharacter) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return record.Statuses, nil
}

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

// worldEntriesOfSite is every author's block the site's custom items give,
// in item id order: the site's things are the world's.
func worldEntriesOfSite(dungeon *dungeonspec.Compiled) []worldEntry {
	if dungeon == nil {
		return nil
	}
	items := siteItemGrants(dungeon)
	var out []worldEntry
	for _, id := range slices.Sorted(maps.Keys(items)) {
		grant := items[id]
		if _, rulebook := grant.Ref(); rulebook {
			continue
		}
		compiled, err := magicitems.Compile(&magicitems.CompileInput{ID: id, Authored: grant.Item})
		if err != nil {
			// The content check refuses it, naming it ([CheckContent]).
			continue
		}
		out = append(out, worldEntriesOf(compiled.Description)...)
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
		out = append(out, worldEntry{id: worldStatusID(params.ID), words: bytes.Clone(params.Defined), thing: description.Name})
	}
	return out
}

// RunWorldStatuses is the toolkit's interim [WorldStatusRepository], until
// the host has a world list of its own: it is kept in the host's session
// repository under a key of its own ([runWorldStatusesKey]), never inside a
// session's [SessionData], and it GATHERS the author's blocks the session
// finds in play: every status the site's custom items give, at Launch, and
// every status the things on a joining character's sheet give, at Launch
// and at Join. Each is kept under the world id the giving's id makes
// ([status.WorldPrefix]). Until the host has world ids it passes the
// session's own id as [LaunchInput.World].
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
				return &WorldStatusClashError{Thing: entry.thing, Status: strings.TrimPrefix(entry.id, status.WorldPrefix)}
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
