// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// The tests' host world list. The world's list of statuses is the host's
// (Config.WorldStatuses, required), and so is every write to it: the
// session only reads it. A test is its own host, so it keeps one here, in
// memory, and does what a host does before a launch: it names the world
// and writes the site's statuses into the world's list (hostLaunch).
// Nothing in the product stores a list.

import (
	"context"
	"encoding/json"
	"maps"
	"reflect"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// memWorlds is a host's world list of statuses over a map, keyed by world.
type memWorlds struct {
	mu      sync.Mutex
	byWorld map[string]map[string]json.RawMessage
}

// newMemWorlds is an empty host list.
func newMemWorlds() *memWorlds {
	return &memWorlds{byWorld: map[string]map[string]json.RawMessage{}}
}

// GetWorldStatuses is world's list, a copy; empty when it has none.
func (w *memWorlds) GetWorldStatuses(_ context.Context, world string) (map[string]json.RawMessage, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := maps.Clone(w.byWorld[world])
	if out == nil {
		out = map[string]json.RawMessage{}
	}
	return out, nil
}

// put writes one entry into world's list, over any it had: an author's
// edit to the world's entry.
func (w *memWorlds) put(world, id string, words json.RawMessage) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.byWorld[world] == nil {
		w.byWorld[world] = map[string]json.RawMessage{}
	}
	w.byWorld[world][id] = words
}

// remove takes one entry off world's list.
func (w *memWorlds) remove(world, id string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.byWorld[world], id)
}

// listSite writes the statuses a site lists into world's list, as a host's
// site import does: an id the list lacks is added with the site's words,
// and an id it has is left as the world wrote it, so a site writing it
// otherwise is the launch's to refuse.
func (w *memWorlds) listSite(world string, statuses map[string]json.RawMessage) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.byWorld[world] == nil {
		w.byWorld[world] = map[string]json.RawMessage{}
	}
	for id, words := range statuses {
		if _, had := w.byWorld[world][id]; !had {
			w.byWorld[world][id] = words
		}
	}
}

// testWorlds is each test manager's host list, by manager.
var testWorlds sync.Map

// hostLists is the host list of each session store, by store: a manager
// built again over the same store (a reload, a restart) is the same host,
// and its world's list is the one it kept, as a host's own store would be.
var hostLists sync.Map

// newTestManager is session.NewManager as a test host wires it: a config with no
// world list is given the host list of its session store (a fresh one the
// first time), which hostLaunch writes into. A nil config, and every other
// missing piece, is NewManager's to refuse.
func newTestManager(cfg *session.Config) (*session.Manager, error) {
	if cfg != nil && cfg.WorldStatuses == nil {
		cfg.WorldStatuses = hostListOf(cfg.Sessions)
	}
	m, err := session.NewManager(cfg)
	if m != nil {
		if worlds, ok := cfg.WorldStatuses.(*memWorlds); ok {
			testWorlds.Store(m, worlds)
		}
	}
	return m, err
}

// hostListOf is the host list kept beside sessions; a fresh one for a nil
// store or one that cannot key a map.
func hostListOf(sessions session.SessionRepository) *memWorlds {
	if sessions == nil || !reflect.TypeOf(sessions).Comparable() {
		return newMemWorlds()
	}
	list, _ := hostLists.LoadOrStore(sessions, newMemWorlds())
	return list.(*memWorlds)
}

// worldsOf is the host list newTestManager gave m; nil when m's list is
// not one (a test's fixed or failing list).
func worldsOf(m *session.Manager) *memWorlds {
	worlds, ok := testWorlds.Load(m)
	if !ok {
		return nil
	}
	return worlds.(*memWorlds)
}

// hostLaunch launches as a host does: it names the world (the session's
// id, unless the test named one) and writes the site's statuses into that
// world's list first (memWorlds.listSite). The input is copied, never
// changed. A nil input is Launch's to refuse.
func hostLaunch(m *session.Manager, ctx context.Context, in *session.LaunchInput) (*session.LaunchOutput, error) {
	if in == nil {
		return m.Launch(ctx, nil)
	}
	launch := *in
	if launch.World == "" {
		launch.World = launch.Session
	}
	if worlds := worldsOf(m); worlds != nil && launch.Dungeon != nil {
		worlds.listSite(launch.World, launch.Dungeon.Statuses)
	}
	return m.Launch(ctx, &launch)
}
