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
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter/dungeonspec"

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

// listWorld writes the host's own words for statuses into world's list: an
// id the list lacks is added, and an id it has is left as the world wrote
// it, as a host adding to its world does.
func (w *memWorlds) listWorld(world string, statuses map[string]json.RawMessage) {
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

// siteWorlds is the world's words each test site plays with, by the
// compiled site: a site names statuses and writes none of their words
// (rpg-project#1932), so a test states its world's words beside its site
// ([withWorld]) and hostLaunch writes them into the world's list, as a
// host's world already holds them.
var siteWorlds sync.Map

// withWorld is dungeon with the world's words it plays with: hostLaunch
// writes them into the launching world's list before the launch. Nil words
// add none. It returns dungeon, so a test can write it inline.
func withWorld(dungeon *dungeonspec.Compiled, words map[string]json.RawMessage) *dungeonspec.Compiled {
	if dungeon != nil && len(words) > 0 {
		siteWorlds.Store(dungeon, maps.Clone(words))
	}
	return dungeon
}

// worldText is the world's list a testdata site plays in, as its author
// writes it: `<site>.world.yaml` beside `<site>.yaml`, a root `statuses:`
// mapping each id to the status's words. A site with no such file plays in
// a world with an empty list (`statuses:` alone). It panics on a file it
// cannot read: a broken fixture, not a test's subject.
func worldText(sitePath string) string {
	raw, err := os.ReadFile(strings.TrimSuffix(sitePath, ".yaml") + ".world.yaml")
	if errors.Is(err, fs.ErrNotExist) {
		return "statuses:\n"
	}
	if err != nil {
		panic(fmt.Sprintf("the world's list beside %s: %v", sitePath, err))
	}
	return string(raw)
}

// worldWords is the world's list a world text writes ([worldText]), id to
// the status's words as the host stores them (JSON); nil for none. It
// panics on text that is no list: a broken fixture.
func worldWords(text string) map[string]json.RawMessage {
	var list struct {
		Statuses map[string]any `yaml:"statuses"`
	}
	if err := yaml.Unmarshal([]byte(text), &list); err != nil {
		panic(fmt.Sprintf("a world's list: %v", err))
	}
	if len(list.Statuses) == 0 {
		return nil
	}
	out := make(map[string]json.RawMessage, len(list.Statuses))
	for id, words := range list.Statuses {
		raw, err := json.Marshal(words)
		if err != nil {
			panic(fmt.Sprintf("a world's list: status %q: %v", id, err))
		}
		out[id] = raw
	}
	return out
}

// worldFile is the world's list beside a testdata site, as the host stores
// it ([worldText], [worldWords]).
func worldFile(sitePath string) map[string]json.RawMessage {
	return worldWords(worldText(sitePath))
}

// worldAt is the old text of a pair that edits a site's world's list
// rather than the site ([splitWorldPairs]): a site writes no status words
// (rpg-project#1932), so a test adding a status writes it into the world,
// `statuses:\n` replaced by `statuses:\n` and the status's words.
const worldAt = "statuses:\n"

// splitWorldPairs parts edit pairs (old, new) into those that edit the site
// and those that edit its world's list (old is [worldAt]), each in order.
func splitWorldPairs(pairs []string) (site, world []string) {
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i] == worldAt {
			world = append(world, pairs[i], pairs[i+1])
			continue
		}
		site = append(site, pairs[i], pairs[i+1])
	}
	return site, world
}

// editText is text after each pair (old, new) replaces old's first
// occurrence with new; a pair whose old text is not there fails the test.
func editText(t testing.TB, text string, pairs []string) string {
	t.Helper()
	for i := 0; i+1 < len(pairs); i += 2 {
		require.Contains(t, text, pairs[i], "the text being changed is there")
		text = strings.Replace(text, pairs[i], pairs[i+1], 1)
	}
	return text
}

// editSiteAndWorld is a testdata site's text and its world's list after
// pairs (old, new), each applied where old is written: a pair whose old is
// [worldAt] edits the world's list; any other edits the site when the site
// writes old, else the world's list (a status's words live there,
// rpg-project#1932). A pair whose old is written in both, or in neither,
// fails the test. The world is returned as the host stores it.
func editSiteAndWorld(t testing.TB, sitePath string, pairs []string) (string, map[string]json.RawMessage) {
	t.Helper()
	raw, err := os.ReadFile(sitePath)
	require.NoError(t, err)
	site, world := string(raw), worldText(sitePath)
	for i := 0; i+1 < len(pairs); i += 2 {
		old, repl := pairs[i], pairs[i+1]
		inSite, inWorld := strings.Contains(site, old), strings.Contains(world, old)
		switch {
		case old == worldAt || (inWorld && !inSite):
			require.Contains(t, world, old, "the world's list has the text being changed")
			world = strings.Replace(world, old, repl, 1)
		case inSite && !inWorld:
			site = strings.Replace(site, old, repl, 1)
		default:
			require.Failf(t, "the text being changed", "%q is written in the site %t and its world's list %t: once, in one", old, inSite, inWorld)
		}
	}
	return site, worldWords(world)
}

// siteWorld is the world's list a testdata site plays in after the pairs
// among pairs that edit it ([worldAt]), as the host stores it.
func siteWorld(t testing.TB, sitePath string, pairs ...string) map[string]json.RawMessage {
	t.Helper()
	_, world := splitWorldPairs(pairs)
	return worldWords(editText(t, worldText(sitePath), world))
}

// worldWordsOf is the world's words withWorld stated for dungeon; nil for
// none.
func worldWordsOf(dungeon *dungeonspec.Compiled) map[string]json.RawMessage {
	words, ok := siteWorlds.Load(dungeon)
	if !ok {
		return nil
	}
	return words.(map[string]json.RawMessage)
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
// id, unless the test named one) and writes the world's words the test
// stated beside the site ([withWorld]) into that world's list first. The input is copied, never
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
		worlds.listWorld(launch.World, worldWordsOf(launch.Dungeon))
	}
	return m.Launch(ctx, &launch)
}
