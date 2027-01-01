// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects"
	"github.com/KirkDiggler/rpg-toolkit/mechanics/effects/pools"
)

// Game is a game's statuses: the rulebook's and a world's list, joined by
// id. There are no site statuses (rpg-project#1932): what a site writes is
// listed in the site and owned by the world.
// Build one with [NewGame]; check it whole with [Game.Check]; give a status
// from it with [Game.Give]; load a saved one with [Game.Load]. A Game is
// never changed once built, so it is safe to share: the one thing that
// grows is its world list's compiled entries, under a lock.
//
// The rulebook's statuses are Go values in this module and are never saved
// with a game, so a fix to one reaches every game. Every status is kept as
// the JSON [Decode] reads, holes and all, and is filled and read again at
// each giving. A world's list is handed in by the host on every verb and
// never saved: its entries are the author's words, each compiled the first
// time the game is asked for it ([Game.WithWorld]), so an edit to the list
// reaches every game. An id the rulebook does not have is the world's: one
// name is one status, and an entry whose name the rulebook has is left
// out ([InertClash]).
type Game struct {
	written map[string]*template
	// read is statuses of written already read for [Game.Check], by id:
	// the rulebook's, read once ([rulebookGame]). Never changed once built.
	read map[string]written
	// hostRead is [hostReads] for the rulebook statuses the game was built
	// with, by id. Never changed once built.
	hostRead map[string][]string
	// world is the world's list, compiled as it is asked for; nil when the
	// game has none.
	world *world
}

// GameInput is what a game's statuses are built from.
type GameInput struct {
	// Rulebook is the rulebook's statuses, written as Go values. Each one's
	// Name is its id. A Go value can hold a hole only in a text field, such
	// as an [Apply]'s Link written "$link"; a resource sized by the giving
	// writes pools.Resource{From: "turns"}.
	Rulebook []Status
	// World is a world's list of statuses by id, in the author's words (the
	// words [CompileStatus] reads), handed in by the host on every verb and
	// never saved with a game. See [Game.WithWorld].
	World map[string]json.RawMessage
}

// NewGame joins the rulebook's statuses and a world's list by id. It fails
// on a nil input, on a rulebook status with no Name or a Name two of them
// share, on a rulebook status whose Name [CheckID] refuses, on one called
// [TurnCost] or [PoolCost], on a rulebook status [Encode] refuses, and on what
// [Game.WithWorld] refuses of the world's list. A world entry whose id is
// the rulebook's is left out, not refused ([Game.WithWorld]). It does not
// check the statuses: see [Game.Check].
//
// A status that is the rulebook's as [RulebookGame] has it, written the
// same, shares what that game read of it rather than reading it again, so
// a game built per verb costs what joining the list costs.
func NewGame(in *GameInput) (*Game, error) {
	return newGame(in, rulebookGame().written)
}

// newGame is [NewGame], sharing what shared has read of a status written
// the same; [rulebookGame] builds with none.
func newGame(in *GameInput, shared map[string]*template) (*Game, error) {
	if in == nil {
		return nil, errors.New("status: a game needs an input")
	}
	g := &Game{written: make(map[string]*template, len(in.Rulebook))}
	for i, st := range in.Rulebook {
		switch {
		case st.Name == "":
			return nil, fmt.Errorf("status: rulebook status %d has no name", i)
		case st.Name == TurnCost:
			return nil, fmt.Errorf("status: %q is the turn's economy, not a status", TurnCost)
		case st.Name == PoolCost:
			return nil, fmt.Errorf("status: %q is the payer's pools, not a status", PoolCost)
		case g.written[st.Name] != nil:
			return nil, fmt.Errorf("status: two rulebook statuses are called %q", st.Name)
		}
		if err := CheckID(st.Name); err != nil {
			return nil, fmt.Errorf("status: rulebook %w", err)
		}
		text, err := encode(st, beside{refused: refusedWords[st.Name], told: untoldStatuses[st.Name]})
		if err != nil {
			return nil, fmt.Errorf("status: rulebook status %q: %w", st.Name, err)
		}
		if t, ok := shared[st.Name]; ok && bytes.Equal(t.text, text) {
			g.written[st.Name] = t
		} else {
			g.written[st.Name] = templateOf(st.Name, text)
		}
		if keys, ok := hostReads[st.Name]; ok {
			if g.hostRead == nil {
				g.hostRead = map[string][]string{}
			}
			g.hostRead[st.Name] = keys
		}
	}
	return g.WithWorld(in.World)
}

// GiveInput is one giving of a status.
type GiveInput struct {
	// ID is the status's id in the game.
	ID string
	// With fills the status's holes, by name without the "$".
	With map[string]any
}

// GiveOutput is a status given.
type GiveOutput struct {
	// Status is the status with its holes filled, its Name set to its id
	// and its Given set to With. Its Link is the caller's to set.
	Status Status
}

// Give fills the holes of the status called in.ID from in.With, reads it,
// and sizes each resource written with From by the number of that name in
// in.With (see [GivenNumbers]). It fails on a nil input, on an id the game
// does not have, on a hole or a resource's From that With leaves empty, on
// whatever [Decode] refuses once the holes are filled (such as a word given
// where a number goes), and on a key of With the status has no use for;
// each error but the first two starts with the id. Every refusal is one of
// two to errors.Is: [ErrNothingGiven] when the giving left out something
// only a giving supplies (a status seen on another creature), and
// [ErrCannotRead] otherwise; each keeps its own words.
//
// A key of With is used when it fills a hole, sizes a resource (From), or
// names a number an effect reads (a Do's AmountFrom, DCFrom and the rest,
// or a Change's From), since a number given is read over the event's
// ([FillFor]). Any other key is refused: a key silently ignored is how a
// typo ("save_dcc") hides. [GiverHole] is the one key every giving may
// carry whether or not the status reads it: the courier puts the giver on
// every giving, it is what the given event names as the giver (a recast by
// the same caster), and [View] shows it. [FromHole], what the status came
// from, is the other: any giving may carry it, and one that is not an
// [Origin]'s text ([ParseOrigin]) is refused.
//
// A status may also be given values no effect reads and a host does
// ([hostReads]): the rulebook concentrating's spell ref and name. Each is required, a
// non-empty text, and refused by name when missing.
func (g *Game) Give(in *GiveInput) (*GiveOutput, error) {
	out, err := g.give(in)
	if err != nil && !errors.Is(err, ErrNothingGiven) {
		return nil, also{err, ErrCannotRead}
	}
	return out, err
}

// ReadsLink reports whether the status called id reads the link it is given
// under: whether its text, as written, names the hole "$link" anywhere (a
// when, an ending's step, a giving's With). The answer is the text's own
// holes, found by the walk a giving fills them with, never a giving tried
// to see what it refuses: a giving may carry "link" whether or not the
// text reads it, so a trial would always answer yes.
//
// A caller giving a status under a link fills [LinkHole] when this says
// true and leaves it out otherwise. It fails on an id the game does not
// have (errors.Is [ErrNotInGame]), and on a status whose text cannot be
// read.
func (g *Game) ReadsLink(id string) (bool, error) {
	t, ok, err := g.lookup(id)
	switch {
	case err != nil:
		return false, err
	case !ok:
		return false, errNotOnTheList{id: id}
	case t.holesErr != nil:
		return false, fmt.Errorf("%s: %w", id, t.holesErr)
	}
	return t.holes[LinkHole], nil
}

// give is [Game.Give] before its refusals are sorted.
func (g *Game) give(in *GiveInput) (*GiveOutput, error) {
	if in == nil {
		return nil, errors.New("status: a giving needs an input")
	}
	t, ok, err := g.lookup(in.ID)
	switch {
	case err != nil:
		return nil, err
	case !ok:
		return nil, errNotOnTheList{id: in.ID}
	}
	for _, key := range g.hostRead[in.ID] {
		if v, _ := in.With[key].(string); v == "" {
			return nil, also{fmt.Errorf("%s: given no %q, a text a host reads from it", in.ID, key), ErrNothingGiven}
		}
	}
	if t.keys[PlaceHole] {
		if v, _ := in.With[PlaceHole].(string); strings.TrimSpace(v) == "" {
			return nil, also{fmt.Errorf("%s: sets its holder down where its giving says, and this giving names no place", in.ID), ErrNothingGiven}
		}
	}
	for _, name := range t.whoms {
		if _, ok := in.With[name]; !ok {
			// Said as the status was written: "given leader" in an
			// author's words, "$leader" in a shape's.
			written := "$" + name
			if t.authored {
				written = "given " + name
			}
			return nil, also{fmt.Errorf("%s: is compelled by %q, and this giving gives no %s", in.ID, written, name), ErrNothingGiven}
		}
	}
	if _, _, err := fromOf(in.With); err != nil {
		return nil, fmt.Errorf("%s: %w", in.ID, err)
	}
	st, err := give(t, in.With, g.hostRead[in.ID]...)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", in.ID, err)
	}
	st.Name, st.Given = in.ID, in.With
	st.Title = typedTitle(st)
	if t.quiet {
		// The copy carries its own quietness ([TellingOf]), as it carries its
		// title. give made the copy its own marks, so writing them is safe.
		if st.Marks == nil {
			st.Marks = map[string]bool{}
		}
		st.Marks[toldNeverMark] = true
	}
	return &GiveOutput{Status: st}, nil
}

// give fills t's holes from with and decodes it. read are the keys of
// with a host reads ([hostReads]), which no hole names. A status with no
// holes is decoded once, when the game gets it ([templateOf]): its giving
// shares what it says and copies only what is the copy's own. One with
// holes has with's values written over them in place ([cutsFill]) and is
// decoded; filling the text read as a tree is left for what that cannot
// do, and for every refusal, so each is worded as it always was.
func give(t *template, with map[string]any, read ...string) (Status, error) {
	var st Status
	decoded := false
	switch {
	case t.plain != nil:
		st, decoded = copyStatus(*t.plain), true
	case t.cuts != nil:
		// A refusal is left to the tree below, which words it as it
		// always has.
		if out, ok := cutsFill(t.text, t.cuts, with); ok {
			var err error
			st, err = Decode(t.name, out)
			decoded = err == nil
		}
	}
	if !decoded {
		var tree any
		if err := json.Unmarshal(t.text, &tree); err != nil {
			return Status{}, fmt.Errorf("decode status: %w", err)
		}
		filled, err := fillHoles(tree, with)
		if err != nil {
			return Status{}, err
		}
		out, err := json.Marshal(filled)
		if err != nil {
			return Status{}, err
		}
		if st, err = Decode(t.name, out); err != nil {
			return Status{}, err
		}
	}
	if err := t.unused(with, read...); err != nil {
		return Status{}, err
	}
	numbers := GivenNumbers(Status{Given: with})
	for _, name := range slices.Sorted(maps.Keys(st.Resources)) {
		r := st.Resources[name]
		if r.From == "" {
			continue
		}
		n, ok := numbers[r.From]
		if !ok {
			err := fmt.Errorf("resource %q is sized by %q, and nothing whole was given for it", name, r.From)
			if _, given := with[r.From]; !given {
				err = also{err, ErrNothingGiven}
			}
			return Status{}, err
		}
		st.Resources[name] = pools.Resource{Max: n, Have: n}
	}
	for _, effect := range st.Effects {
		for _, d := range effect.Do {
			for _, name := range numbersRead(d) {
				if _, ok := numbers[name]; givenOnly[name] && !ok {
					err := fmt.Errorf("effect %q reads %q, which only its giving supplies, and the giving does not carry it", effect.Name, name)
					if _, given := with[name]; !given {
						err = also{err, ErrNothingGiven}
					}
					return Status{}, err
				}
			}
		}
	}
	return st, st.Check()
}

// Data is a held status as it is saved: not what it is, which the game
// knows, but which one it is and where it has got to.
type Data struct {
	// ID is the status's id in the game.
	ID string `json:"id"`
	// Link is the link it was given under.
	Link string `json:"link,omitempty"`
	// With is what filled its holes.
	With map[string]any `json:"with,omitempty"`
	// Have is what each of its resources has left, by name.
	Have map[string]int `json:"have,omitempty"`
	// Marks is what it remembers, by the name of the effect or ending:
	// once-per effects used ("once <effect>") and endings put off ("kept
	// <ending>"); and, for a copy of a status no player is told of, that
	// word ([TellingOf]), kept so an inert load, whose entry may be gone,
	// stays quiet as its Title keeps its name.
	Marks []string `json:"marks,omitempty"`
	// Title is the name the status was shown under when it was last saved,
	// kept for the one reader with no other: an inert load ([Game.Load]),
	// whose entry may be gone from the world's list, so a player still reads
	// a name and never the id. It is the name LAST SAVED, not the name last
	// shown: a world owner who renames a status still playing and deletes
	// it before its holder is saved again leaves the old name here. One
	// word, not a snapshot: a status that plays is read live and its title
	// is the live one, whatever is saved here. Empty for a rulebook status
	// shown under the title the rulebook gives its copy (typed or not: the
	// rulebook is code, so its title goes with its id and what it was given
	// with), for one titled by its id (a player is shown that id in words
	// anyway, [TitleOf]), and in
	// a save written before titles were kept. Every copy of a saved status is
	// made by [Data.Clone], so no sheet drops it.
	Title string `json:"title,omitempty"`
}

// ToData is st as it is saved: its id, its link, what filled its holes,
// what each of its resources has left, its marks, sorted, and the title it
// is shown under unless that is its id or, for a copy the rulebook plays,
// the title the rulebook gives it ([Data.Title]). It fails on
// a status with no Name, which did not come from a game and so cannot be
// found again.
func ToData(st Status) (Data, error) {
	if st.Name == "" {
		return Data{}, errors.New("a status with no name cannot be saved")
	}
	out := Data{ID: st.Name, Link: st.Link, With: st.Given}
	// An inert copy is shown only by its saved title, so it keeps it even
	// when it reads like the rulebook's: omitted once, it would show as its
	// id from then on.
	_, isInert := InertOf(st)
	if st.Title != st.Name && (isInert || st.Title != rulebookTitleOf(st)) {
		out.Title = st.Title
	}
	for name, r := range st.Resources {
		if out.Have == nil {
			out.Have = map[string]int{}
		}
		out.Have[name] = r.Have
	}
	for _, mark := range slices.Sorted(maps.Keys(st.Marks)) {
		if st.Marks[mark] {
			out.Marks = append(out.Marks, mark)
		}
	}
	return out, nil
}

// LoadInput is a saved status to load.
type LoadInput struct {
	// Saved is the status as [ToData] saved it.
	Saved Data
}

// LoadOutput is a status loaded.
type LoadOutput struct {
	// Status is the status given again, with its link, pool counts and
	// marks as they were saved.
	Status Status
}

// Load gives the saved status from g again and puts its link, pool counts
// and marks back. Marks are keyed by name, so they hold when an effect has
// moved in the definition. It fails on a nil input, and, for a rulebook
// status, on whatever [Game.Give] refuses, on a saved resource the status
// no longer declares, and on a count outside 0 to its Max.
//
// A world's list is edited while games run, so nothing a held world
// status can meet on load may fail its holder's load: one creature's stale
// status must never refuse every verb that loads her. Every id the
// rulebook does not have is the world's, and loads INERT instead
// ([InertOf], [Inert]) when its entry is not on the list ([InertGone]),
// is there and does not compile ([InertBroken]), or compiles but no
// longer fits what it was saved with ([InertChanged]: anything this load
// or [Game.Give] refuses of the saved data). A held copy of a world entry
// whose name the rulebook has since taken loads as the rulebook's status
// when it fits it, and inert ([InertClash]) when it does not.
//
// An inert status is titled by the name it was shown under ([Data.Title]),
// its id when the save kept none; a changed one, whose entry compiles, by
// the entry's name as it now is.
//
// So an id that is neither the rulebook's nor on the list loads inert as
// gone, a rulebook typo or a renamed rulebook status included: quiet, not
// loud. What keeps that from hiding a bug is [Game.Unknown], which a host
// or a test asks of what it holds.
func (g *Game) Load(in *LoadInput) (*LoadOutput, error) {
	if in == nil {
		return nil, errors.New("status: a load needs an input")
	}
	saved := in.Saved
	if _, rulebook := g.written[saved.ID]; rulebook {
		out, err := g.load(saved)
		if err != nil && g.world != nil && g.world.clashed[saved.ID] {
			return &LoadOutput{Status: inert(saved, InertClash)}, nil
		}
		return out, err
	}
	_, ok, err := g.lookup(saved.ID)
	switch {
	case err != nil:
		return &LoadOutput{Status: inert(saved, InertBroken)}, nil
	case !ok:
		return &LoadOutput{Status: inert(saved, InertGone)}, nil
	}
	out, err := g.load(saved)
	if err != nil {
		// Its entry is on the list and compiles: its name is read live, as
		// a status's is, not the one saved.
		changed := inert(saved, InertChanged)
		if said, sayErr := g.SayGiven(saved.ID); sayErr == nil {
			changed.Title = said.Name
		}
		return &LoadOutput{Status: changed}, nil
	}
	return out, nil
}

// load is [Game.Load] of saved, every refusal an error.
func (g *Game) load(saved Data) (*LoadOutput, error) {
	given, err := g.Give(&GiveInput{ID: saved.ID, With: saved.With})
	if err != nil {
		return nil, err
	}
	out := given.Status
	out.Link = saved.Link
	for _, mark := range saved.Marks {
		if mark == toldNeverMark {
			// The giving wrote what the entry says now ([TellingOf]).
			continue
		}
		if out.Marks == nil {
			out.Marks = map[string]bool{}
		}
		out.Marks[mark] = true
	}
	for _, name := range slices.Sorted(maps.Keys(saved.Have)) {
		r, ok := out.Resources[name]
		if !ok {
			return nil, fmt.Errorf("%s: saved resource %q is not declared", saved.ID, name)
		}
		r.Have = saved.Have[name]
		out.Resources[name] = r
	}
	if err := out.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", saved.ID, err)
	}
	return &LoadOutput{Status: out}, nil
}

// hole finds the "$name" holes in a status as it is written.
var hole = regexp.MustCompile(`"\$(\w+)"`)

// written is a status as it sits in a game, holes and all: just enough of
// it to check what it says about the other statuses.
type written struct {
	// Told is what the status declares of being told ([Game.Quiet]).
	Told          Telling        `json:"told"`
	Resources     map[string]any `json:"resources"`
	EndsWhenEmpty []string       `json:"ends_when_empty"`
	Ends          []struct {
		On     []string         `json:"on"`
		When   []map[string]any `json:"when"`
		Unless []string         `json:"unless"`
	} `json:"ends"`
	Effects []struct {
		On    []string         `json:"on"`
		From  string           `json:"from"`
		When  []map[string]any `json:"when"`
		Drain map[string]any   `json:"drain"`
		Fill  map[string]any   `json:"fill"`
		Do    []map[string]any `json:"do"`
	} `json:"effects"`
}

// Check checks the game's statuses as a whole. It returns every problem it
// finds, each starting with the id of the status it is in, in order of id,
// and nothing when the set is sound.
//
// For each status it reports what [Decode] refuses (which includes
// [effects.Status.Check]). A status with holes is read with each hole
// standing in: a resource's max or start that is a hole stands in as 1,
// and every other hole as nothing, so what is reported is the shape, and
// the values are checked when it is given.
//
// For each effect it refuses a kind on an event that can never deliver it:
// an answer with one home on any other event (base only on armor_class,
// cannot only on can, use only on weapon, crit_range only on attack,
// leave_at only on damaged or the result of a step, compelled only on sheet, become only on sheet, resistance,
// immunity and vulnerability only on damaged, reroll only on damage, and a
// show with does or drawn only on appearance); a step on a question (armor
// class, sheet, speed, ability_score, max_hit_points, initiative, can,
// appearance, weapon, and damaged, asked per damage component), which is
// asked and never heard, so its steps are never carried out; a drain or
// fill on a question, and an ending on or unless a question, for the same
// reason (each on damaged points at hurt); and an answer on ends, which
// nobody asks.
//
// Across statuses it finds: a "from", an "apply" or an "end" that names a
// status the game does not have; a drain, fill or when under "from" that
// names a resource the other status does not have; an "apply" whose "with"
// leaves one of the given status's holes empty (other than "$giver", see
// [GiverHole]) or fills one it does not have; an "offer", "save" or "roll"
// whose answer no effect or ending of the same status hears; an "offer"
// with no "label" or no "says", the words a player is shown; and an
// "offer" whose cost names a status or a resource that is not there (a
// cost on [TurnCost] needs no status, and may name only its four
// resources; a cost on [PoolCost] needs no status and names any pool key,
// and is refused when an amount is not a whole number above zero); and an
// "offer" that costs one of its own ends_when_empty resources, since paying
// the last of it ends the status before it hears the yes (Held.Pay ends it).
//
// A game with a world's list ([Game.WithWorld]) checks every entry on it
// too, each compiled with what it writes beside it: an entry that does not
// compile is a problem in the compiler's words, and an entry that compiles
// is checked by the same rules, against the rulebook and the whole list
// (an asked status no status defines, [TargetHolds], is refused here as
// [CheckWorld] refuses it).
func (g *Game) Check() []error {
	ids := slices.Sorted(maps.Keys(g.written))
	var problems []error
	if g.world != nil {
		for _, id := range slices.Sorted(maps.Keys(g.world.words)) {
			// The entry first, then the records it compiled to.
			for _, at := range g.world.ids(id) {
				if _, _, err := g.lookup(at); err != nil {
					problems = append(problems, err)
					continue
				}
				if !slices.Contains(ids, at) {
					ids = append(ids, at)
				}
			}
		}
		slices.Sort(ids)
	}
	return append(problems, g.check(ids)...)
}

// check is [Game.Check] of the statuses called ids alone, read against
// every status the game has.
func (g *Game) check(ids []string) []error {
	return g.checkAsking(ids, true)
}

// checkAsking is [Game.check], refusing a when that asks the target holds
// a status g does not have ([TargetHolds]) only when holds is true: a
// status is compiled against the rulebook alone ([CompileStatus]), and the
// world status it may ask about is checked where the whole list is read
// ([CheckWorld], [CheckAuthored], [Game.Check]).
func (g *Game) checkAsking(ids []string, holds bool) []error {
	all := map[string]written{}
	var problems []error
	// textOf is a status as the game has it written, a world entry
	// compiled and read into all the first time it is named.
	textOf := func(id string) (*template, bool) {
		t, ok, err := g.lookup(id)
		if !ok || err != nil {
			return nil, false
		}
		if _, read := all[id]; !read {
			var w written
			_ = json.Unmarshal(t.text, &w)
			all[id] = w
		}
		return t, true
	}
	for _, id := range ids {
		textOf(id)
	}
	for id, t := range g.written {
		if w, ok := g.read[id]; ok {
			all[id] = w
			continue
		}
		var w written
		if err := json.Unmarshal(t.text, &w); err != nil && slices.Contains(ids, id) {
			problems = append(problems, fmt.Errorf("%s: %w", id, err))
		}
		all[id] = w
	}
	for _, id := range ids {
		bad := func(format string, args ...any) {
			problems = append(problems, fmt.Errorf("%s: "+format, append([]any{id}, args...)...))
		}
		var text json.RawMessage
		if t, ok := textOf(id); ok {
			text = t.text
		}
		if err := checkShape(id, text); err != nil {
			bad("%w", err)
		}
		w := all[id]
		for _, problem := range onQuestions(w) {
			bad("%s", problem)
		}
		for _, problem := range onBystanders(w) {
			bad("%s", problem)
		}
		if holds {
			for _, asked := range asksOf(w) {
				if _, ok := textOf(asked); !ok {
					bad("asks whether the target holds %q, which the game does not have", asked)
				}
			}
		}
		for i, effect := range w.Effects {
			if effect.From != "" {
				textOf(effect.From)
				other, ok := all[effect.From]
				if !ok {
					bad("effect %d works from %q, which the game does not have", i, effect.From)
					continue
				}
				pool := other.Resources
				for _, when := range effect.When {
					for _, fact := range slices.Sorted(maps.Keys(when)) {
						_, own := w.Resources[fact]
						_, theirs := pool[fact]
						if !knownFacet(effects.Facet(fact)) && !own && !theirs {
							bad("effect %d: unknown fact %q", i, fact)
						}
					}
				}
				for _, change := range []map[string]any{effect.Drain, effect.Fill} {
					for _, resource := range slices.Sorted(maps.Keys(change)) {
						if _, ok := pool[resource]; !ok {
							bad("effect %d uses %q, which %q does not have", i, resource, effect.From)
						}
					}
				}
			}
			for _, problem := range kindsOnSubjects(effect.On, effect.Do) {
				bad("effect %d: %s", i, problem)
			}
			for _, do := range effect.Do {
				target, _ := do["status"].(string)
				switch do["kind"] {
				case "apply":
					t, ok := textOf(target)
					if !ok {
						bad("effect %d applies %q, which the game does not have", i, target)
						continue
					}
					with, _ := do["with"].(map[string]any)
					if by, _ := do["with_by"].(map[string]any); len(by) > 0 {
						with = maps.Clone(with)
						if with == nil {
							with = map[string]any{}
						}
						for _, key := range slices.Sorted(maps.Keys(by)) {
							if _, twice := with[key]; twice {
								bad("effect %d applies %q and writes %q in both with and with_by", i, target, key)
							}
							with[key] = by[key]
						}
					}
					wants := map[string]bool{}
					for _, m := range hole.FindAllSubmatch(t.text, -1) {
						wants[string(m[1])] = true
					}
					for _, r := range all[target].Resources {
						if r, ok := r.(map[string]any); ok {
							if from, ok := r["from"].(string); ok && from != "" {
								wants[from] = true
							}
						}
					}
					for _, key := range g.hostRead[target] {
						wants[key] = true
					}
					delete(wants, GiverHole)
					for _, h := range slices.Sorted(maps.Keys(wants)) {
						if _, ok := with[h]; !ok {
							bad("effect %d applies %q and leaves its $%s empty", i, target, h)
						}
					}
					if err := t.unused(with, g.hostRead[target]...); err != nil {
						bad("effect %d applies %q: %v", i, target, err)
					}
				case "end":
					if _, ok := textOf(target); !ok && target != "" && !strings.HasPrefix(target, "$") {
						bad("effect %d ends %q, which the game does not have", i, target)
					}
				case "save":
					if !w.hears(SaveResult, do["for"], "", "") {
						bad("effect %d asks for a save for %q, and nothing here hears the result", i, do["for"])
					}
				case "roll":
					if !w.hears(RollResult, do["for"], "", "") {
						bad("effect %d asks for a roll for %q, and nothing here hears the result", i, do["for"])
					}
				case "offer":
					for _, words := range []string{"label", "says"} {
						if said, _ := do[words].(string); said == "" {
							bad("effect %d offers %q with no %s: a player is shown the offer's words, never its for", i, do["for"], words)
						}
					}
					if !w.hears(Choice, do["for"], FacetChoice, Yes) {
						bad("effect %d offers %q, and nothing here hears a yes", i, do["for"])
						continue
					}
					costs, _ := do["costs"].(map[string]any)
					for _, from := range slices.Sorted(maps.Keys(costs)) {
						if from == PoolCost {
							amounts, _ := costs[from].(map[string]any)
							for _, key := range slices.Sorted(maps.Keys(amounts)) {
								if n, whole := wholeNumber(amounts[key]); !whole || n <= 0 {
									bad("effect %d offers %q for %v of the payer's pool %q; a pool cost is a whole number above zero", i, do["for"], amounts[key], key)
								}
							}
							continue
						}
						if from == TurnCost {
							amounts, _ := costs[from].(map[string]any)
							for _, resource := range slices.Sorted(maps.Keys(amounts)) {
								if !turnResources[resource] {
									bad("effect %d offers %q for the turn's %q, which a turn does not have", i, do["for"], resource)
								}
							}
							continue
						}
						textOf(from)
						other, ok := all[from]
						if !ok {
							bad("effect %d offers %q at a cost from %q, which the game does not have", i, do["for"], from)
							continue
						}
						amounts, _ := costs[from].(map[string]any)
						for _, resource := range slices.Sorted(maps.Keys(amounts)) {
							if _, ok := other.Resources[resource]; !ok {
								bad("effect %d offers %q for %q, which %q does not have", i, do["for"], resource, from)
							}
							if from == id && slices.Contains(other.EndsWhenEmpty, resource) {
								bad("effect %d offers %q for %q, which can empty it and end it before it hears the yes; drain %q on the choice instead",
									i, do["for"], resource, resource)
							}
						}
					}
				}
			}
		}
	}
	return problems
}

// wholeNumber is v, a number as a status's text reads back (a float64),
// when it is whole; whole is false for anything else.
func wholeNumber(v any) (n int, whole bool) {
	f, ok := v.(float64)
	if !ok || f != math.Trunc(f) {
		return 0, false
	}
	return int(f), true
}

// checkShape is what Decode refuses in text, with each hole standing in:
// a resource's max or start that is a hole as 1, a relocate's place that
// is a hole as its own name ([Decode] refuses a relocate to no place),
// every other hole as nothing.
func checkShape(name string, text []byte) error {
	var tree any
	if err := json.Unmarshal(text, &tree); err != nil {
		return err
	}
	var kept []func() // what writes a kept hole back after the walk
	if top, ok := tree.(map[string]any); ok {
		resources, _ := top["resources"].(map[string]any)
		for _, r := range resources {
			r, _ := r.(map[string]any)
			for _, key := range []string{"max", "start"} {
				if v, ok := r[key].(string); ok && strings.HasPrefix(v, "$") {
					r[key] = 1
				}
			}
		}
		effects, _ := top["effects"].([]any)
		for _, e := range effects {
			e, _ := e.(map[string]any)
			dos, _ := e["do"].([]any)
			for _, d := range dos {
				d, _ := d.(map[string]any)
				if v, ok := d["to"].(string); ok && d["kind"] == "relocate" && strings.HasPrefix(v, "$") {
					d["to"] = strings.TrimPrefix(v, "$")
				}
				if d["kind"] == "compelled" {
					kept = append(kept, standInCompelled(d))
				}
			}
		}
	}
	tree, err := walkHoles(tree, func(string) (any, bool) { return nil, true })
	if err != nil {
		return err
	}
	for _, keep := range kept {
		keep()
	}
	stood, err := json.Marshal(tree)
	if err != nil {
		return err
	}
	_, err = Decode(name, stood)
	return err
}

// standInCompelled writes a compulsion's holes as stand-ins a giving could
// fill, so the check judges what is written rather than an empty hole:
// whom stands as named ("$giver" is someone); a direction stands as
// toward, so a pace or a cornered written beside a direction hole is not
// read as having no direction; a pace stands as walk and a cornered as
// stand, so a hole counts as said. A word hole is kept as written: it
// returns what writes the hole back once every other hole is walked to
// nothing, so [Compelled.Check] passes it as open and, when it answers
// nobody, names the hole the author wrote ("compelled to $word by
// nobody"), never a stand-in. The giving's fill is checked again.
func standInCompelled(d map[string]any) (keep func()) {
	keep = func() {}
	if word, _ := d["word"].(string); strings.HasPrefix(word, "$") {
		keep = func() { d["word"] = word }
	}
	standIns := map[string]string{"by": "-", "direction": string(CompelToward),
		"pace": string(PaceWalk), "cornered": string(CorneredStand)}
	for key, standIn := range standIns {
		v, ok := d[key].(string)
		if !ok || !strings.HasPrefix(v, "$") {
			continue
		}
		if standIn == "-" {
			standIn = strings.TrimPrefix(v, "$")
		}
		d[key] = standIn
	}
	return keep
}

// hears reports whether an effect or an ending of w is on the event on,
// with a when whose "for" allows what and, if fact is given, whose fact
// allows value.
func (w written) hears(on effects.Subject, what any, fact effects.Facet, value effects.Value) bool {
	allows := func(when map[string]any, key string, want any) bool {
		values, _ := when[key].([]any)
		return slices.Contains(values, want)
	}
	matches := func(ons []string, whens []map[string]any) bool {
		if !slices.Contains(ons, string(on)) {
			return false
		}
		return slices.ContainsFunc(whens, func(when map[string]any) bool {
			return allows(when, string(FacetFor), what) && (fact == "" || allows(when, string(fact), string(value)))
		})
	}
	for _, ending := range w.Ends {
		if matches(ending.On, ending.When) {
			return true
		}
	}
	for _, effect := range w.Effects {
		if matches(effect.On, effect.When) {
			return true
		}
	}
	return false
}

// homes is each answer kind that is asked on a few events only, and those
// events. A leave_at may also come back from the result of a step that
// damaged asked for (undead fortitude's save).
var homes = map[string][]effects.Subject{
	"base": {ArmorClass}, "scale": {Speed, HitDice}, "cannot": {Can}, "use": {Wield}, "crit_range": {Attack},
	"leave_at": {Damaged, DroppedToZero, SaveResult, RollResult, Choice}, "compelled": {Sheet},
	"resistance": {Damaged}, "immunity": {Damaged}, "vulnerability": {Damaged}, "reroll": {Damage},
	"obscures": {Sight}, "sees_through": {Sight},
}

// questions are the events that are only ever asked, never heard: a step
// on one is never carried out.
var questions = wordSet(ArmorClass, Sheet, Speed, AbilityScore, MaxHitPoints, HitDice, Initiative, Can, Appearance, Wield, Damaged, Sight)

// onQuestions is what is wrong with an effect or ending of w that is meant
// to happen on a question, which is asked and never heard: a drain or fill
// there never happens, an ending on it or unless it never comes up, and a
// strict question narrowed by a fact it is never asked with ([askedWith])
// can never be answered.
func onQuestions(w written) []string {
	var problems []string
	instead := func(subject effects.Subject) string {
		if subject == Damaged {
			return fmt.Sprintf("; use %q", Hurt)
		}
		return ""
	}
	for i, effect := range w.Effects {
		for _, word := range effect.On {
			subject := effects.Subject(word)
			row, strict := askedWith[subject]
			if !strict {
				continue
			}
			given := row.facets
			for _, when := range effect.When {
				if !sheetAsked(subject, when) {
					continue
				}
				for _, fact := range slices.Sorted(maps.Keys(when)) {
					// A word that is no event's fact is a resource's (its
					// own, or the status it works from), answered by the
					// status itself.
					if slices.Contains(given, effects.Facet(fact)) || !knownFacet(effects.Facet(fact)) {
						continue
					}
					problems = append(problems, fmt.Sprintf(
						"effect %d narrows %q by %q, which it is never asked with; %s", i, subject, fact, askedWithWords(subject)))
				}
			}
		}
	}
	for i, effect := range w.Effects {
		if !slices.Contains(effect.On, string(Speed)) {
			continue
		}
		for _, do := range effect.Do {
			if do["kind"] != "bonus" {
				continue
			}
			for _, word := range []string{"dice", "die_from", "type"} {
				if _, ok := do[word]; ok {
					problems = append(problems, fmt.Sprintf("effect %d answers %q with a bonus's %q, and a speed is feet, never dice or a damage type", i, Speed, word))
				}
			}
		}
	}
	for i, effect := range w.Effects {
		if len(effect.Drain) == 0 && len(effect.Fill) == 0 {
			continue
		}
		for _, word := range effect.On {
			if subject := effects.Subject(word); questions[subject] {
				problems = append(problems, fmt.Sprintf("effect %d changes its resources on %q, a question that changes nothing%s", i, subject, instead(subject)))
			}
		}
	}
	for i, ending := range w.Ends {
		for _, word := range slices.Concat(ending.On, ending.Unless) {
			if subject := effects.Subject(word); questions[subject] {
				problems = append(problems, fmt.Sprintf("ending %d is on %q, a question that is never heard%s", i, subject, instead(subject)))
			}
		}
	}
	return problems
}

// kindsOnSubjects is what is wrong with dos written on the events on: an
// answer away from its one home, a step on a question, an answer on ends.
func kindsOnSubjects(on []string, dos []map[string]any) []string {
	var problems []string
	for _, do := range dos {
		kind, _ := do["kind"].(string)
		answer := answersQuestions(kind)
		home, homed := homes[kind]
		if kind == "show" {
			does, _ := do["does"].(string)
			drawn, _ := do["drawn"].(string)
			answer = does != "" || drawn != ""
			home, homed = []effects.Subject{Appearance}, answer
		}
		// A step, and an answer read only where an event is heard, are both
		// refused on a question, each in its own words.
		notAsked := fmt.Sprintf("a %s is a step", kind)
		hears := "carries out none"
		if heardOnly(kind) {
			notAsked = fmt.Sprintf("a %s is read only where an event is heard", kind)
			hears = "hears none"
		}
		for _, word := range on {
			subject := effects.Subject(word)
			switch {
			case homed && !slices.Contains(home, subject):
				what := "a " + kind
				if kind == "show" {
					what = "a show with does or drawn"
				}
				quoted := make([]string, len(home))
				for i, h := range home {
					quoted[i] = strconv.Quote(string(h))
				}
				problems = append(problems, fmt.Sprintf("%s answers only %s, not %q", what, strings.Join(quoted, " or "), subject))
			case !answer && subject == Damaged:
				problems = append(problems, fmt.Sprintf("%s, and %q is asked per damage component and %s; fire it on %q", notAsked, subject, hears, Hurt))
			case !answer && questions[subject]:
				problems = append(problems, fmt.Sprintf("%s, and %q is a question that %s", notAsked, subject, hears))
			case answer && subject == effects.Ends:
				problems = append(problems, fmt.Sprintf("a %s is an answer, and %q asks nothing", kind, subject))
			}
		}
	}
	return problems
}

// numbersRead is the names of the numbers d reads through [Fill].
func numbersRead(d Do) []string {
	steps := func(s *Steps) string {
		if s == nil {
			return ""
		}
		return s.Number
	}
	var names []string
	switch d := d.(type) {
	case Bonus:
		names = []string{d.AmountFrom, d.DieFrom, steps(d.By)}
	case AskSave:
		names = []string{d.DCFrom}
	case DealDamage:
		names = []string{d.AmountFrom}
	case Count:
		names = []string{d.RoundsFrom}
	case Heal:
		names = []string{d.AmountFrom}
	case CritRange:
		names = []string{d.FromNumber}
	case Apply:
		for _, key := range slices.Sorted(maps.Keys(d.WithBy)) {
			names = append(names, d.WithBy[key].Number)
		}
	case SeesThrough:
		names = []string{d.FeetFrom}
	case Use:
		names = []string{steps(d.DiceBy), steps(d.DiceAtLeastBy)}
	}
	return slices.DeleteFunc(names, func(n string) bool { return n == "" })
}

// RulebookGame is the game of [Rulebook]'s statuses alone, built and read
// once (they are Go values that never change while the program runs) and
// shared: join a world's list to it with [Game.WithWorld], which is
// [NewGame] with the rulebook's work already done. It panics only if the
// rulebook itself does not build, which its tests rule out.
func RulebookGame() *Game { return rulebookGame() }

// rulebookTitleOf is the title the rulebook gives st's copy: the rulebook
// status's own title, typed by what this copy was given with ([typedTitle]:
// "Poison Immunity", not "Damage Immunity"). A held status shown under it
// saves no title ([Data.Title]). Empty when st's id is not a rulebook
// status's.
func rulebookTitleOf(st Status) string {
	title, ok := rulebookTitles()[st.Name]
	if !ok {
		return ""
	}
	copied := st
	copied.Title = title
	return typedTitle(copied)
}

// rulebookTitles is each rulebook status's own title, by id: a held status
// shown under it saves no title ([Data.Title]).
var rulebookTitles = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	for _, st := range Rulebook() {
		out[st.Name] = st.Title
	}
	return out
})

var rulebookGame = sync.OnceValue(func() *Game {
	g, err := newGame(&GameInput{Rulebook: Rulebook()}, nil)
	if err != nil {
		panic(fmt.Sprintf("status: the rulebook does not build: %v", err)) // a test of Rulebook() fails first
	}
	g.read = map[string]written{}
	for id, t := range g.written {
		var w written
		if err := json.Unmarshal(t.text, &w); err != nil {
			panic(fmt.Sprintf("status: rulebook status %q does not read: %v", id, err))
		}
		g.read[id] = w
	}
	return g
})

// Has is whether the game defines a status by that id: the rulebook's or
// the world's list's (its own id, its kept record, its group's
// status), a world entry compiled to answer. A world entry whose words do
// not compile is had, so a giving of it is made and fails loudly
// ([ErrBroken]) rather than reading as nothing to give; what it would
// compile to beside itself (its kept record, its marker) is not known and
// is not had. A host asks it before [Game.Give] rather than reading Give's
// error.
func (g *Game) Has(id string) bool {
	_, ok, _ := g.lookup(id)
	return ok
}

// Unknown is every id in saved that g has no status for, neither the
// rulebook's nor on its world's list, in order, each once; nil when g has
// them all. [Game.Load] loads such an id inert as gone, so a rulebook typo
// or a renamed rulebook status would go quiet: a host or a test asks this
// of what it holds to keep that loud.
func (g *Game) Unknown(saved []Data) []string {
	var out []string
	for _, d := range saved {
		if !g.Has(d.ID) && !slices.Contains(out, d.ID) {
			out = append(out, d.ID)
		}
	}
	return out
}

// WithShapes is a new game: g's statuses with shapes beside them, by id,
// written in the rules' own shape (the JSON [Decode] reads, holes and all)
// rather than an author's words: for code that writes a status no
// author's words can say, a test of a kind or a rulebook status in the
// making. Authored content never comes this way: there are no site
// statuses (rpg-project#1932), and what an author writes is the world's
// list ([Game.WithWorld]). Nothing joined here is saved with a game. It
// refuses an empty id or text, [TurnCost], [PoolCost], an id [CheckID] refuses and an
// id g already has. g's world list, if any, comes too, compiled afresh
// from the list as it was handed in: an entry that clashed with the
// rulebook still clashes ([InertClash]), and one whose id a shape here
// takes clashes with it. g is left as it was.
func (g *Game) WithShapes(shapes map[string]json.RawMessage) (*Game, error) {
	return g.withShapes(shapes)
}

// withShapes is [Game.WithShapes]: also what [CompileStatus] compiles,
// joined to be checked against the rulebook.
func (g *Game) withShapes(shapes map[string]json.RawMessage) (*Game, error) {
	out := &Game{written: maps.Clone(g.written), read: g.read, hostRead: g.hostRead}
	for _, id := range slices.Sorted(maps.Keys(shapes)) {
		switch {
		case id == "":
			return nil, errors.New("status: a status has no id")
		case id == TurnCost:
			return nil, fmt.Errorf("status: %q is the turn's economy, not a status", TurnCost)
		case id == PoolCost:
			return nil, fmt.Errorf("status: %q is the payer's pools, not a status", PoolCost)
		case len(shapes[id]) == 0:
			return nil, fmt.Errorf("status: status %q is empty", id)
		case out.written[id] != nil:
			return nil, fmt.Errorf("status: status %q has the name of a rulebook status", id)
		}
		if err := CheckID(id); err != nil {
			return nil, fmt.Errorf("status: %w", err)
		}
		out.written[id] = templateOf(id, slices.Clone(shapes[id]))
	}
	if g.world != nil {
		return out.WithWorld(g.world.handed)
	}
	return out, nil
}

// unused refuses a key of with that the status written as t has no use
// for: one not in [withKeys] and not one of read, the keys a host reads
// ([hostReads]). [Game.Give] and [Game.Check]'s rule for an [Apply]'s With
// both use it, so the two cannot differ.
func (t *template) unused(with map[string]any, read ...string) error {
	if t.keysErr != nil {
		return t.keysErr
	}
	for _, key := range slices.Sorted(maps.Keys(with)) {
		if !t.keys[key] && !slices.Contains(read, key) {
			return fmt.Errorf("given %q, which the status has no hole, resource or number for", key)
		}
	}
	return nil
}

// numberKeys are the fields of a step, as written, that name a number the
// step reads.
var numberKeys = []string{"amount_from", "die_from", "dc_from", "rounds_from", "from_number", "feet_from"}

// withKeys is every key a giving of the status written as text may carry:
// a hole's name, a resource's From, a number an effect's step reads (its
// *_from fields and the Number of its steps tables, an apply's with_by's
// among them), a number a change
// drains or fills by, and [GiverHole], [LinkHole] and [FromHole], which
// every giving may carry. It reads the text as written, holes unfilled, so a game's
// check and a giving read it alike.
func withKeys(text []byte) (map[string]bool, error) {
	used := map[string]bool{GiverHole: true, LinkHole: true, FromHole: true}
	for _, m := range hole.FindAllSubmatch(text, -1) {
		used[string(m[1])] = true
	}
	var w struct {
		Resources map[string]struct {
			From string `json:"from"`
		} `json:"resources"`
		Effects []struct {
			Drain map[string]any   `json:"drain"`
			Fill  map[string]any   `json:"fill"`
			Do    []map[string]any `json:"do"`
		} `json:"effects"`
	}
	if err := json.Unmarshal(text, &w); err != nil {
		return nil, fmt.Errorf("decode status: %w", err)
	}
	name := func(v any) {
		switch v := v.(type) {
		case string:
			used[v] = true
		case []any:
			for _, x := range v {
				if x, ok := x.(string); ok {
					used[x] = true
				}
			}
		}
	}
	for _, r := range w.Resources {
		used[r.From] = true
	}
	for _, effect := range w.Effects {
		for _, change := range []map[string]any{effect.Drain, effect.Fill} {
			for _, amount := range change {
				if a, ok := amount.(string); ok && a != "all" {
					used[a] = true
				}
			}
		}
		for _, do := range effect.Do {
			for _, key := range numberKeys {
				name(do[key])
			}
			for _, key := range []string{"by", "dice_by", "dice_at_least_by"} {
				if steps, ok := do[key].(map[string]any); ok {
					name(steps["number"])
				}
			}
			if by, ok := do["with_by"].(map[string]any); ok {
				for _, steps := range by {
					if steps, ok := steps.(map[string]any); ok {
						name(steps["number"])
					}
				}
			}
		}
	}
	delete(used, "")
	return used, nil
}

// asksOf is every id w's whens ask the target holds ([HoldsAsked]), in
// order, each once.
func asksOf(w written) []string {
	asks := map[string]bool{}
	note := func(whens []map[string]any) {
		for _, when := range whens {
			for fact := range when {
				if id, ok := HoldsAsked(effects.Facet(fact)); ok {
					asks[id] = true
				}
			}
		}
	}
	for _, e := range w.Effects {
		note(e.When)
	}
	for _, e := range w.Ends {
		note(e.When)
	}
	return slices.Sorted(maps.Keys(asks))
}
