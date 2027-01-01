// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// checkWorldID refuses an id no entry on a world's list may have: one
// [CheckID] refuses, [TurnCost], [PoolCost], a kept record's ([KeptSuffix]), a place's
// marker's ([TouchedSuffix]) or a group's ([GroupPrefix]), which the
// compiler writes beside an entry (law 16). A world id is otherwise any id: a game's statuses are the
// rulebook's and the world's, and an id the rulebook does not have is the
// world's (rpg-project#1932).
func checkWorldID(id string) error {
	if err := CheckID(id); err != nil {
		return fmt.Errorf("status: world %w", err)
	}
	_, kept := KeptStatusOf(id)
	_, touched := TouchedStatusOf(id)
	_, group := GroupOf(id)
	if id == TurnCost || id == PoolCost || kept || touched || group {
		return fmt.Errorf("status: world status %q has a name the rules reserve: %q, %q, a %q or %q ending or a %q start", id, TurnCost, PoolCost, KeptSuffix, TouchedSuffix, GroupPrefix)
	}
	return nil
}

// world is a game's world list: the author's words by id, each compiled
// ([CompileStatus]) the first time anything asks for it, and kept for the
// game's life. A game is shared within one verb, so the cache is locked.
type world struct {
	// handed is the list as it was handed in, clashing entries and all,
	// so a game built from this one ([Game.WithShapes]) lists it again
	// and keeps what clashed.
	handed map[string]json.RawMessage
	// words is the list the game plays: handed less what clashed.
	words map[string]json.RawMessage

	mu sync.Mutex
	// compiled is every status compiled so far, by id: a world status, its
	// kept record ([KeptSuffix]), its marker ([TouchedSuffix]) and its
	// group's status ([GroupPrefix]).
	compiled map[string]*template
	// refused is each world status that did not compile, and why.
	refused map[string]error
	// clashed is each entry left out because the rulebook has a status of
	// its id ([InertClash]).
	clashed map[string]bool
}

// WithWorld is a new game: g's statuses with world's list beside them, by
// id, as the author wrote them. Nothing is compiled here: each entry is
// compiled the first time a giving, a load, [Game.Has] or a check asks for
// it ([CompileStatus], so a world status says any of the four agains and
// carries its kept record and its group). It fails on an id a world entry
// may not have ([CheckID], the reserved names), on an entry with no words,
// and on a game that already has a world list. g is left as it was.
//
// An entry whose id the rulebook has is LEFT OUT, not refused: a toolkit
// release that adds a rulebook status of a world entry's name must not
// stop every game in that world. The rulebook's status is the name's;
// a held copy that does not fit it loads inert ([InertClash]) until the
// author renames the entry. [CheckWorld] and [CheckAuthored] refuse the
// clash when an entry is written.
func (g *Game) WithWorld(words map[string]json.RawMessage) (*Game, error) {
	if g.world != nil {
		return nil, errors.New("status: the game already has a world's list")
	}
	out := &Game{written: g.written, read: g.read, hostRead: g.hostRead}
	if len(words) == 0 {
		return out, nil
	}
	w := &world{handed: maps.Clone(words), words: make(map[string]json.RawMessage, len(words)), compiled: map[string]*template{},
		refused: map[string]error{}, clashed: map[string]bool{}}
	for _, id := range slices.Sorted(maps.Keys(words)) {
		if err := checkWorldID(id); err != nil {
			return nil, err
		}
		if len(words[id]) == 0 {
			return nil, fmt.Errorf("status: world status %q is empty", id)
		}
		if _, rulebook := g.written[id]; rulebook {
			w.clashed[id] = true
			continue
		}
		w.words[id] = slices.Clone(words[id])
	}
	out.world = w
	return out, nil
}

// lookup is the status id as the game has it, written: the rulebook's,
// else the world's, compiled the first time it is asked for.
// ok is whether the game has it at all; err is a world status that does
// not compile (or compiles to something the game cannot hold), which a
// giving of it reports.
func (g *Game) lookup(id string) (*template, bool, error) {
	if t, ok := g.written[id]; ok {
		return t, true, nil
	}
	if g.world == nil {
		return nil, false, nil
	}
	return g.world.lookup(g, id)
}

func (w *world) lookup(g *Game, id string) (*template, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if t, ok := w.compiled[id]; ok {
		return t, true, nil
	}
	base := id
	if kept, ok := KeptStatusOf(id); ok {
		base = kept
	} else if place, ok := TouchedStatusOf(id); ok {
		base = place
	}
	if _, ok := w.words[base]; ok {
		if err := w.compile(g, base); err != nil {
			// The entry is on the list and does not compile: it is had,
			// and a giving or a read of it reports why. What it would
			// compile to beside itself (its kept record, its marker) is
			// not known, so neither is had.
			return nil, id == base, err
		}
		t, ok := w.compiled[id]
		return t, ok, nil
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
			if t, ok := w.compiled[id]; ok {
				return t, true, nil
			}
		}
	}
	return nil, false, nil
}

// compile compiles the world status id and keeps what it writes: itself,
// its kept record, its group's status, its marker ([TouchedSuffix]). A group's status the game already
// has (the rulebook's, another world status's) must be the same text; anything
// else it writes must be its own. Called with w.mu held.
func (w *world) compile(g *Game, id string) error {
	if err := w.refused[id]; err != nil {
		return err
	}
	out, err := CompileStatus(&CompileInput{ID: id, Status: w.words[id]})
	if err != nil {
		w.refused[id] = also{fmt.Errorf("world status %q: %w", id, err), ErrBroken}
		return w.refused[id]
	}
	for _, at := range slices.Sorted(maps.Keys(out.Statuses)) {
		text := out.Statuses[at]
		_, isGroup := GroupOf(at)
		kept, isKept := KeptStatusOf(at)
		switch {
		case at == id, isKept && kept == id, at == id+TouchedSuffix:
		case isGroup:
			if have, ok := g.written[at]; ok && !bytes.Equal(have.text, text) {
				w.refused[id] = also{fmt.Errorf("world status %q writes group status %q, which the game has written otherwise", id, at), ErrBroken}
				return w.refused[id]
			}
			if have, ok := w.compiled[at]; ok && !bytes.Equal(have.text, text) {
				w.refused[id] = also{fmt.Errorf("world status %q writes group status %q, which another world status has written otherwise", id, at), ErrBroken}
				return w.refused[id]
			}
		default:
			w.refused[id] = also{fmt.Errorf("world status %q writes %q, which is not its own", id, at), ErrBroken}
			return w.refused[id]
		}
	}
	for at, text := range out.Statuses {
		if _, ok := g.written[at]; !ok {
			t := templateOf(at, text)
			t.authored = true
			w.compiled[at] = t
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
		kept, isKept := KeptStatusOf(at)
		place, isTouched := TouchedStatusOf(at)
		if (isKept && kept == id) || (isTouched && place == id) {
			out = append(out, at)
		}
	}
	return out
}

// CheckWorld checks the one entry id of a world's list, words, against the
// rulebook and the rest of the list, for an authoring host (the studio,
// the api) to call when an entry is written, as [Game.Check] is called for
// a site: its id must be one a world entry may have and not the
// rulebook's (whose name it would lose, [Game.WithWorld]); its words must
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
	if RulebookGame().Has(id) {
		return []error{fmt.Errorf("status: world status %q has the name of a rulebook status", id)}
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

// Authored is one status block a site writes: a line's or a state's
// grant, a table game's giving. The site
// lists it; the world owns it (rpg-project#1932). At is where it is
// written (a site path), named in every refusal.
type Authored struct {
	ID     string
	Status json.RawMessage
	At     string
}

// CheckAuthored checks the blocks a site writes, together, against the
// rulebook and the world's list (nil when there is none): the one check
// a host's content check and its launch share, so the two cannot differ.
// It refuses, each naming the status and where it is written:
//
//   - an id a world entry may not have, and an id the rulebook has (the
//     entry would lose its name to the rulebook's, [Game.WithWorld]);
//   - one name written two ways in the site, naming both places (the same
//     words written twice are one entry), and a name the world's list
//     already writes otherwise;
//   - an entry that does not compile ([CompileStatus]);
//   - what [Game.Check]'s rules refuse of what each compiles to, read in
//     one game of the rulebook, the world's list and the site's blocks (an
//     "apply" naming a status none of them has, a hole left empty, a save
//     or roll nothing hears).
//
// Words are compared as JSON values, so spacing and key order do not make
// two writings. It returns every problem; none is a pass.
func CheckAuthored(world map[string]json.RawMessage, authored []Authored) []error {
	var problems []error
	first := map[string]Authored{}
	var ids []string
	for _, a := range authored {
		if err := checkWorldID(a.ID); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", a.At, err))
			continue
		}
		if RulebookGame().Has(a.ID) {
			problems = append(problems, fmt.Errorf("%s: status %q has the name of a rulebook status", a.At, a.ID))
			continue
		}
		if was, ok := first[a.ID]; ok {
			if !sameWords(was.Status, a.Status) {
				problems = append(problems, fmt.Errorf("status %q is written two ways: at %s and at %s", a.ID, was.At, a.At))
			}
			continue
		}
		if listed, ok := world[a.ID]; ok && !sameWords(listed, a.Status) {
			problems = append(problems, fmt.Errorf("%s: status %q is written otherwise on the world's list", a.At, a.ID))
			continue
		}
		first[a.ID] = a
		ids = append(ids, a.ID)
	}
	words := maps.Clone(world)
	if words == nil {
		words = map[string]json.RawMessage{}
	}
	for id, a := range first {
		words[id] = a.Status
	}
	g, err := RulebookGame().WithWorld(words)
	if err != nil {
		return append(problems, err)
	}
	for _, id := range ids {
		at := first[id].At
		if _, _, err := g.lookup(id); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", at, err))
			continue
		}
		written := g.world.ids(id)
		var bad bool
		for _, other := range written[1:] {
			if _, _, err := g.lookup(other); err != nil {
				problems = append(problems, fmt.Errorf("%s: %w", at, err))
				bad = true
			}
		}
		if bad {
			continue
		}
		for _, problem := range g.check(written) {
			problems = append(problems, fmt.Errorf("%s: %w", at, problem))
		}
	}
	return problems
}

// sameWords is whether a and b are the same JSON value.
func sameWords(a, b json.RawMessage) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return bytes.Equal(a, b)
	}
	return reflect.DeepEqual(x, y)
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
	// InertClash is a world status whose name the rulebook has taken since
	// it was given (a toolkit release added a status of that name), and
	// that does not fit the rulebook's: the rulebook's status is the
	// name's ([Game.WithWorld]), and this copy plays again only if the
	// author's renamed entry is given anew.
	InertClash InertReason = "clash"
)

// inertDetails is each reason's words, the inert status's Detail.
var inertDetails = map[InertReason]string{
	InertGone:    "gone from the world's list",
	InertChanged: "changed on the world's list since it was given: what it holds no longer fits",
	InertBroken:  "its entry on the world's list does not compile",
	InertClash:   "the rulebook now has a status of this name",
}

// inert is saved as an inert status, for why: titled by the name it was
// last saved under ([Data.Title]; its id for a save that kept none), its Detail
// why's words, with no effect and no ending, so it answers nothing, hears
// nothing and never ends of itself; its link, what it was given with, its
// marks and what each resource had left kept as they were saved, so
// [ToData] saves it unchanged (but for a changed one's title, read live from
// the entry, which is saved as the entry now names it: its holder's sheet
// is written once after a rename) and it plays again, as it was, once its
// entry is there, compiles and fits it. While the entry is gone a giving
// of it is refused ([ErrNotInGame]); while it does not compile a giving is
// refused with the compiler's words; while it has changed, a giving is a
// giving of the entry as it now is, beside or in place of the inert copy
// as the entry's again says (a "refused" entry counts the inert copy as
// held).
func inert(saved Data, why InertReason) Status {
	st := Status{Name: saved.ID, Title: cmp.Or(saved.Title, saved.ID), Detail: inertDetails[why], Link: saved.Link, Given: saved.With, Again: effects.Ignore}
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
//
// It reads the reason from st's Detail, the words the inert load writes
// there, because the leaf's Status has no field to carry it. A status with
// an effect or an ending is never inert whatever its Detail says. A mark
// (no effects, no endings) whose Detail is a reason's exact words would
// read as inert; no author can write a detail and no rulebook status
// carries those words, and a field for the reason is the leaf's to add.
func InertOf(st Status) (InertReason, bool) {
	if len(st.Effects) > 0 || len(st.Ends) > 0 {
		return "", false
	}
	for why, detail := range inertDetails {
		if st.Detail == detail {
			return why, true
		}
	}
	return "", false
}

// InertStatus is one held status loaded inert: its id, why, and what the
// copy carries of being told ([TellingOf]), which a host hands
// [Game.EndedWords] with Why as it ends one: a copy of a status no player
// is told of is never told of, its entry gone or not.
type InertStatus struct {
	ID   string
	Why  InertReason
	Told Telling
}

// Inert is every status in held loaded inert ([InertOf]), in order: the
// list a host reads after [Game.LoadHeld] to end them and tell of them,
// or to leave them until their entries play again. Nil when none is.
func Inert(held Held) []InertStatus {
	var out []InertStatus
	for _, st := range held {
		if why, ok := InertOf(st); ok {
			out = append(out, InertStatus{ID: st.Name, Why: why, Told: TellingOf(st)})
		}
	}
	return out
}
