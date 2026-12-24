// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// WorldPrefix begins every id on a world's list of statuses and no other:
// a site's or a rulebook's id may not start with it, a world's must
// (rpg-project#1932). A world's list grows while games run, so a clash
// between a site's id and a world's could appear after launch; the prefix
// makes one impossible rather than checked. A status's id names its ref
// ([RefOf]), whose id parts are joined by ":", so a world id is a ref id
// of two parts ("world:feasted"); a "." cannot name a ref.
const WorldPrefix = "world:"

// IsWorldID is whether id names a status on a world's list ([WorldPrefix]),
// or a world status's kept record ([KeptSuffix]).
func IsWorldID(id string) bool {
	return strings.HasPrefix(id, WorldPrefix)
}

// checkWorldID refuses a world id without [WorldPrefix], with nothing
// after it, or that [CheckID] refuses.
func checkWorldID(id string) error {
	name, ok := strings.CutPrefix(id, WorldPrefix)
	if !ok || name == "" {
		return fmt.Errorf("status: world status %q does not start with %q and a name: every id on a world's list does", id, WorldPrefix)
	}
	if err := CheckID(id); err != nil {
		return fmt.Errorf("status: world %w", err)
	}
	return nil
}

// notWorldID refuses a rulebook's or a site's id that starts with
// [WorldPrefix]; what says whose it is.
func notWorldID(what, id string) error {
	if IsWorldID(id) {
		return fmt.Errorf("status: %s status %q starts with %q, which only a world's list may use", what, id, WorldPrefix)
	}
	return nil
}

// world is a game's world list: the author's words by id, each compiled
// ([CompileStatus]) the first time anything asks for it, and kept for the
// game's life. A game is shared within one verb, so the cache is locked.
type world struct {
	words map[string]json.RawMessage

	mu sync.Mutex
	// compiled is every status compiled so far, by id: a world status, its
	// kept record ([KeptSuffix]) and its group's status ([GroupPrefix]).
	compiled map[string]json.RawMessage
	// refused is each world status that did not compile, and why.
	refused map[string]error
}

// WithWorld is a new game: g's statuses with world's list beside them, by
// id, as the author wrote them. Nothing is compiled here: each entry is
// compiled the first time a giving, a load, [Game.Has] or a check asks for
// it ([CompileStatus], so a world status says any of the four agains and
// carries its kept record and its group as a site's does). It fails on an
// id that is not a world id ([WorldPrefix], [CheckID]), on an entry with no
// words, and on a game that already has a world list. g is left as it was.
func (g *Game) WithWorld(words map[string]json.RawMessage) (*Game, error) {
	if g.world != nil {
		return nil, errors.New("status: the game already has a world's list")
	}
	out := &Game{written: g.written, read: g.read, hostRead: g.hostRead}
	if len(words) == 0 {
		return out, nil
	}
	w := &world{words: make(map[string]json.RawMessage, len(words)), compiled: map[string]json.RawMessage{}, refused: map[string]error{}}
	for _, id := range slices.Sorted(maps.Keys(words)) {
		if err := checkWorldID(id); err != nil {
			return nil, err
		}
		if len(words[id]) == 0 {
			return nil, fmt.Errorf("status: world status %q is empty", id)
		}
		w.words[id] = slices.Clone(words[id])
	}
	out.world = w
	return out, nil
}

// lookup is the status id as the game has it, written: the rulebook's or
// the site's, else the world's, compiled the first time it is asked for.
// ok is whether the game has it at all; err is a world status that does
// not compile (or compiles to something the game cannot hold), which a
// giving of it reports.
func (g *Game) lookup(id string) (json.RawMessage, bool, error) {
	if text, ok := g.written[id]; ok {
		return text, true, nil
	}
	if g.world == nil {
		return nil, false, nil
	}
	return g.world.lookup(g, id)
}

func (w *world) lookup(g *Game, id string) (json.RawMessage, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if text, ok := w.compiled[id]; ok {
		return text, true, nil
	}
	base := id
	if kept, ok := KeptStatusOf(id); ok {
		base = kept
	}
	if _, ok := w.words[base]; ok {
		if err := w.compile(g, base); err != nil {
			return nil, true, err
		}
		text, ok := w.compiled[id]
		return text, ok, nil
	}
	if _, ok := GroupOf(id); ok {
		// A group's status is named by its group, not by the world status
		// that writes it: compile the rest until one has written it.
		for _, other := range slices.Sorted(maps.Keys(w.words)) {
			if _, done := w.compiled[other]; done || w.refused[other] != nil {
				continue
			}
			if err := w.compile(g, other); err != nil {
				continue
			}
			if text, ok := w.compiled[id]; ok {
				return text, true, nil
			}
		}
	}
	return nil, false, nil
}

// compile compiles the world status id and keeps what it writes: itself,
// its kept record, its group's status. A group's status the game already
// has (a site's, another world status's) must be the same text; anything
// else it writes must be its own. Called with w.mu held.
func (w *world) compile(g *Game, id string) error {
	if err := w.refused[id]; err != nil {
		return err
	}
	out, err := CompileStatus(&CompileInput{ID: id, Status: w.words[id]})
	if err != nil {
		w.refused[id] = fmt.Errorf("world status %q: %w", id, err)
		return w.refused[id]
	}
	for _, at := range slices.Sorted(maps.Keys(out.Site)) {
		text := out.Site[at]
		_, isGroup := GroupOf(at)
		kept, isKept := KeptStatusOf(at)
		switch {
		case at == id, isKept && kept == id:
		case isGroup:
			if have, ok := g.written[at]; ok && !bytes.Equal(have, text) {
				w.refused[id] = fmt.Errorf("world status %q writes group status %q, which the game has written otherwise", id, at)
				return w.refused[id]
			}
			if have, ok := w.compiled[at]; ok && !bytes.Equal(have, text) {
				w.refused[id] = fmt.Errorf("world status %q writes group status %q, which another world status has written otherwise", id, at)
				return w.refused[id]
			}
		default:
			w.refused[id] = fmt.Errorf("world status %q writes %q, which is not its own", id, at)
			return w.refused[id]
		}
	}
	for at, text := range out.Site {
		if _, ok := g.written[at]; !ok {
			w.compiled[at] = text
		}
	}
	return nil
}

// ids is every status the world status id compiles to, it first; nil when
// it does not compile.
func (w *world) ids(id string) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := []string{id}
	for _, at := range slices.Sorted(maps.Keys(w.compiled)) {
		if kept, ok := KeptStatusOf(at); ok && kept == id {
			out = append(out, at)
		}
	}
	return out
}

// CheckWorld checks the one entry id of a world's list, words, against the
// rulebook and the rest of the list, for an authoring host (the studio,
// the api) to call when an entry is written, as [Game.Check] is called for
// a site: its id must be a world id ([WorldPrefix]); its words must
// compile ([CompileStatus]); and what it compiles to must pass
// [Game.Check]'s rules, read against the rulebook and the world's list (an
// "apply" naming a status neither has, a hole left empty, a save or roll
// nothing hears). An entry it names is compiled to be read, not checked:
// each entry is checked when it is written. A play never checks the list
// (statuses are checked where they are written, never per verb). It
// returns every problem, each naming the status; none is a pass.
func CheckWorld(words map[string]json.RawMessage, id string) []error {
	if err := checkWorldID(id); err != nil {
		return []error{err}
	}
	if _, ok := words[id]; !ok {
		return []error{fmt.Errorf("status: the world's list has no %q", id)}
	}
	g, err := RulebookGame().WithWorld(words)
	if err != nil {
		return []error{err}
	}
	if _, _, err := g.lookup(id); err != nil {
		return []error{err}
	}
	ids := g.world.ids(id)
	for _, at := range ids[1:] {
		if _, _, err := g.lookup(at); err != nil {
			return []error{err}
		}
	}
	return g.check(ids)
}

// InertReason is why a held world status loaded inert ([Game.Load]): a
// world's list is edited while games run, so nothing a held world status
// can meet on load may fail its holder's load. Each reason is shown in the
// status's Detail ([InertOf], [View]'s Inert).
type InertReason string

const (
	// InertGone is a world status whose entry is not on the list: it plays
	// again when its entry returns.
	InertGone InertReason = "gone"
	// InertChanged is a world status whose entry is on the list and
	// compiles, but no longer fits what the status was saved with (a count
	// for a resource it no longer declares, a hole it no longer has or a
	// key it no longer reads, a value of the wrong kind, a count out of
	// bounds): it plays again when an edit fits it.
	InertChanged InertReason = "changed"
	// InertBroken is a world status whose entry is on the list and does
	// not compile: it plays again when the entry is mended. A giving of
	// such an entry is refused at the giving.
	InertBroken InertReason = "broken"
)

// inertDetails is each reason's words, the inert status's Detail.
var inertDetails = map[InertReason]string{
	InertGone:    "gone from the world's list",
	InertChanged: "changed on the world's list since it was given: what it holds no longer fits",
	InertBroken:  "its entry on the world's list does not compile",
}

// inert is saved as an inert status, for why: titled by its id, its Detail
// why's words, with no effect and no ending, so it answers nothing, hears
// nothing and never ends of itself; its link, what it was given with, its
// marks and what each resource had left kept as they were saved, so
// [ToData] saves it unchanged and it plays again, as it was, once its
// entry is there, compiles and fits it. While the entry is gone a giving
// of it is refused ([ErrNotInGame]); while it does not compile a giving is
// refused with the compiler's words; while it has changed, a giving is a
// giving of the entry as it now is, beside or in place of the inert copy
// as the entry's again says (a "refused" entry counts the inert copy as
// held).
func inert(saved Data, why InertReason) Status {
	st := Status{Name: saved.ID, Title: saved.ID, Detail: inertDetails[why], Link: saved.Link, Given: saved.With, Again: effects.Ignore}
	for _, name := range slices.Sorted(maps.Keys(saved.Have)) {
		if st.Resources == nil {
			st.Resources = pools.Pool{}
		}
		have := saved.Have[name]
		st.Resources[name] = pools.Resource{Max: have, Have: have}
	}
	for _, mark := range saved.Marks {
		if st.Marks == nil {
			st.Marks = map[string]bool{}
		}
		st.Marks[mark] = true
	}
	return st
}

// InertOf is why st, a held status, was loaded inert, and whether it was:
// false for every status that plays. A reader shows an inert one as what
// its reason says, never as a working status; whether it then ends, and
// is told, or waits for its entry is the host's.
func InertOf(st Status) (InertReason, bool) {
	if !IsWorldID(st.Name) || len(st.Effects) > 0 || len(st.Ends) > 0 {
		return "", false
	}
	for why, detail := range inertDetails {
		if st.Detail == detail {
			return why, true
		}
	}
	return "", false
}

// InertStatus is one held status loaded inert: its id and why.
type InertStatus struct {
	ID  string
	Why InertReason
}

// Inert is every status in held loaded inert ([InertOf]), in order: the
// list a host reads after [Game.LoadHeld] to end them and tell of them,
// or to leave them until their entries play again. Nil when none is.
func Inert(held Held) []InertStatus {
	var out []InertStatus
	for _, st := range held {
		if why, ok := InertOf(st); ok {
			out = append(out, InertStatus{ID: st.Name, Why: why})
		}
	}
	return out
}
