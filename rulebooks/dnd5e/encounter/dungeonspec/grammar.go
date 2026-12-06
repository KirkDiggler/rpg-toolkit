// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/KirkDiggler/rpg-toolkit/core"
	"github.com/KirkDiggler/rpg-toolkit/mind/behavior"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/tools/spatial"
)

// grammar.go is THE ONE GAMEPLAY GRAMMAR, UNDER EITHER GEOMETRY
// (rpg-project#484). The factions, dispositions, answer tables, tempers and
// actions an author writes are judged by the functions here whichever dialect
// drew the room they are in — the v2 document's offset cells and painted
// floor, or the single room's axial hexes.
//
// # Why it is a value and not a receiver on the validator
//
// Every check here used to be a method on [validation], whose receiver is
// built from a v2 [Spec], and the single-room dialect reached them by BUILDING
// A FAKE ONE: a Spec carrying the declared sides and one synthetic PlaceSpec
// per authored monster, each with its cell left at [0,0], plus a string field
// on the validator that stopped the cell rules from ever asking about it. A
// fake owner is the mechanism standing in for the ownership question, and the
// question has one answer: the DIALECT owns cells. The grammar owns none.
//
// So the grammar reads no document at all. It takes exactly two things from
// the dialect that called it:
//
//   - [members], the cast it may name — who exists, what each one is, and
//     which side it is on. A faction's `mind:`, a `{ down: … }` predicate, the
//     faction-of-one rule and an orders block naming nobody are all questions
//     about that index and nothing else.
//   - [cells], the frame a cell or route selector resolves in. The v2
//     dialect looks an offset pair up in the floor it validated; the single
//     room looks an axial `{ q, r }` up in its walkable hexes. Each refuses
//     the other's spelling in one sentence.
//
// A validator that needs a THIRD input from the dialect is a design change,
// not another parameter (rpg-project#484, R1).
//
// # Paths are the contract
//
// Every function takes the path prefix of the thing it is judging, and each
// dialect passes its own: `place[3]` and `factions[0]` in the v2 document,
// `room.room.monsters[3]` and `room.room.monsterBindings.goblin-1` in the
// single room. The World Builder draws each refusal on the field it names, so
// a path that moved would put a refusal on the wrong form row — which is why
// the path is an argument here rather than something rewritten afterwards.
//
// The faction half of the grammar lives in factions.go; this file holds the
// value, the two inputs, and the orders half.

// member is what the grammar reads off one thing a dialect placed: who it is,
// what it is, and which side it is on.
//
// NOTHING GEOMETRIC, deliberately. Where the thing stands, and whether it can
// stand there, is the dialect's own question, asked in the dialect's own
// frame and refused in the dialect's own coordinates.
type member struct {
	// id is the stable name the author gave it, or "" when they gave none.
	id string

	// ref is what it is, as authored — carried for the refusals that name it.
	ref string

	// faction is the side AS AUTHORED: "" means the reserved `monsters`, and
	// [member.side] is the resolved answer.
	faction string
}

// side is the faction this member is on: the one it named, or the reserved
// `monsters`.
func (m member) side() string { return sideOf(m.faction) }

// isMonster reports whether this member is a creature rather than a prop.
//
// A MALFORMED REF IS NOT ONE, and is not reported here: the dialect that read
// the ref has already refused it by name, and asking again would report a
// second defect for the one mistake.
func (m member) isMonster() bool {
	kind, _ := refKind(m.ref)

	return kind == typeMonsters
}

// sideOf is the faction a creature is on, as authored — empty means the
// reserved `monsters`, which a faction block may declare and give orders to
// like any other.
func sideOf(faction string) string {
	if faction == "" {
		return encounter.FactionMonsters
	}

	return faction
}

// members is the cast a dialect placed, in authored order, with every
// declared id indexed to its place in it.
//
// THE INDEX KEEPS THE FIRST of a repeated id, which is the rule the v2
// placement loop reports a duplicate against: the refusal names the line that
// keeps the name, and everything downstream resolves that id to that one
// thing.
type members struct {
	all  []member
	byID map[string]int
}

// newMembers indexes one dialect's cast.
func newMembers(all []member) members {
	byID := make(map[string]int, len(all))
	for i, m := range all {
		if m.id == "" {
			continue
		}
		if _, taken := byID[m.id]; taken {
			continue
		}
		byID[m.id] = i
	}

	return members{all: all, byID: byID}
}

// indexOf is the position an id names, and whether anything was declared
// under it.
func (m members) indexOf(id string) (int, bool) {
	i, ok := m.byID[id]

	return i, ok
}

// at is the member an id names, and whether anything was declared under it.
func (m members) at(id string) (member, bool) {
	i, ok := m.byID[id]
	if !ok {
		return member{}, false
	}

	return m.all[i], true
}

// authoredCell is one cell a selector names, in whichever spelling the author
// wrote: an offset pair (the v2 frame) or an axial `{ q, r }` (the single
// room's). Exactly one is set. Which spelling is LEGAL is the dialect's
// answer, never the grammar's ([cells]).
//
// facing and wait are what a route's waypoint states for its pause, or ""
// and 0 — only a waypoint carries them (rpg-project#624).
type authoredCell struct {
	offset *[2]int
	hex    *RoomCell
	facing string
	wait   int
}

// selectorCell is the one cell a selector names, and whether it names one.
func selectorCell(sel *SelectorSpec) (authoredCell, bool) {
	switch {
	case sel.AtHex != nil:
		return authoredCell{hex: sel.AtHex}, true
	case sel.At != nil:
		return authoredCell{offset: sel.At}, true
	default:
		return authoredCell{}, false
	}
}

// selectorRoute is the route a selector names, each waypoint in its authored
// spelling. A route that mixes the two spellings is refused whole by the
// dialect for the spelling that is not its own, so the order the two halves
// come back in here never reaches an author.
func selectorRoute(sel *SelectorSpec) []authoredCell {
	out := make([]authoredCell, 0, len(sel.Path)+len(sel.PathHex))
	for i := range sel.Path {
		out = append(out, authoredCell{offset: &sel.Path[i]})
	}
	for i := range sel.PathHex {
		waypoint := authoredCell{hex: &sel.PathHex[i]}
		if i < len(sel.PathHexFacing) {
			waypoint.facing = sel.PathHexFacing[i]
		}
		if i < len(sel.PathHexWait) {
			waypoint.wait = sel.PathHexWait[i]
		}
		out = append(out, waypoint)
	}

	return out
}

// cellAnswer is what a dialect says about the cell a selector named.
type cellAnswer struct {
	// framed is whether the authored cell is spelt in this dialect's frame
	// at all. When it is false the refusal is the WHOLE defect and the word
	// carrying the cell is never judged: the spelling is the mistake, and
	// two messages for one mistake sends an author looking for a second
	// problem.
	framed bool

	// refusal is why the cell is not somewhere to walk to, or "" when it is.
	refusal string

	// routeRefusal is the dialect's sentence for a `path` with a waypoint
	// spelt in the other dialect's frame — said once for the route rather
	// than once per waypoint. Empty when framed.
	routeRefusal string

	// cell is the dungeon-absolute cell the authored one names, when framed:
	// what a route's legs are drawn between.
	cell spatial.Position
}

// cells is the dialect's frame: what an authored cell inside a selector
// means, whether a creature can be sent there, and how a cell the engine
// computed is written back in the author's own coordinates.
//
// THE GRAMMAR OWNS NO CELLS (rpg-project#484, R2). The v2 dialect resolves an
// offset pair through the orientation its document declares and looks it up
// in the floor its regions painted ([floorCells]). The single room declares
// no orientation; its frame is the axial `{ q, r }` its walkable hexes are
// written in, and a cell must be one of them ([singleRoomCells];
// rpg-project#605). Each refuses the other's spelling, so the same authored
// bytes never name two different cells in the two dialects.
//
// The route rules — a leg off the floor, two legs sharing a cell — are the
// grammar's ([grammar.routeLegs]), asked through [cells.onFloor] and spoken
// through [cells.spell], so both dialects keep them in one statement.
type cells interface {
	cellAt(at authoredCell) cellAnswer
	onFloor(cell spatial.Position) bool
	spell(cell spatial.Position) string
}

// floorCells is the v2 dialect's frame: the orientation the document declared,
// and the owned floor its regions painted.
type floorCells struct {
	orientation encounter.Orientation
	owner       map[spatial.Position]int
}

// The v2 dialect's refusals of the single room's spelling. A v2 file that
// writes `{ q, r }` used to fail at decode in the parser's words; it decodes
// now, because the decoder cannot tell the dialects apart, and this is the
// dialect saying which spelling is its own.
const (
	v2AxialCell = "at names a cell of this document in its orientation, written [col, row]: " +
		"{ q, r } is the single-room dialect's axial cell"
	v2AxialRoute = "path names a route of this document's cells, each written [col, row]: " +
		"{ q, r } is the single-room dialect's axial cell"
)

// cellAt resolves an authored pair against that floor, refusing a cell nobody
// could walk to in the author's own coordinates.
func (f floorCells) cellAt(at authoredCell) cellAnswer {
	if at.offset == nil {
		return cellAnswer{refusal: v2AxialCell, routeRefusal: v2AxialRoute}
	}
	cell := encounter.HexCellAt(f.orientation, at.offset[0], at.offset[1])
	if !f.onFloor(cell) {
		return cellAnswer{framed: true, cell: cell,
			refusal: fmt.Sprintf("this walks to %s, which is not floor", f.spell(cell))}
	}

	return cellAnswer{framed: true, cell: cell}
}

// onFloor reports whether a region painted the cell.
func (f floorCells) onFloor(cell spatial.Position) bool {
	_, ok := f.owner[cell]

	return ok
}

// forms is how a v2 author spells a cell and a route, for a refusal's hint.
func (floorCells) forms() cellForms {
	return cellForms{cell: "[col, row]", route: "[[col, row], …]"}
}

// spell writes a cell as the v2 author did: an offset pair.
func (f floorCells) spell(cell spatial.Position) string {
	col, row := encounter.OffsetOf(f.orientation, cell)

	return fmt.Sprintf("[%d,%d]", col, row)
}

// grammarInput is what a dialect hands the grammar: where defects go, the
// site scope it read, the cast it placed, and the frame it draws cells in.
type grammarInput struct {
	// Add is where a defect goes. Each dialect passes its own sink, so every
	// refusal lands in the list its author is shown, in the order it was
	// found.
	Add errSink

	// Factions and Dispositions are the site scope as the dialect read it —
	// the same two shapes in both, by construction ([FactionSpec],
	// [DispositionSpec]).
	Factions     []FactionSpec
	Dispositions []DispositionSpec

	// Tables is the site's root answer tables, by id (rpg-toolkit#1897). The
	// grammar needs them to judge a NAME — a faction's `table:` and a
	// binding's — and judging a name is all it does with them: the tables
	// themselves are judged by [siteGrammar]'s own loop, once each.
	Tables map[string]TableSpec

	// Members is the cast; Cells is the frame.
	Members members
	Cells   cells

	// Doors is every door id this document declares, as its author wrote
	// it: what a state's `post: { door }` may name (rpg-project#852).
	Doors map[string]bool

	// Picked is every table key a creature's states pick ([picksIn],
	// rpg-project#766 S4): a key a table may carry beside `time`, judged as
	// `time` is.
	Picked map[string]bool

	// Facts is every fact id this document can set: what its rows teach and
	// what its records reveal (rpg-project#670, #684 L3). A `fact` pattern
	// in a `when` that matches none of them is a condition that can never
	// hold, and is refused. [factsIn] builds it.
	Facts map[string]bool

	// Bundled says the dialect resolved `use:` rows against its `bundles:`
	// ([resolveBundles]) before this grammar runs, and reported every name
	// it could not. A dialect with no `bundles:` leaves it false, and a
	// `use:` row there is refused here.
	Bundled bool

	// LineTopics is every topic a line's success or failure row gives
	// (rpg-project#929, #932): with the interactions' outcomes, what a
	// `noted` requirement may name.
	LineTopics map[string]bool

	// Values is every value each topic the document gives is given with
	// (rpg-project#1007): what a `noted` that asks a value may ask. A dialect
	// that does not read the document's gives leaves it nil, and judges no
	// value.
	Values topicValues
}

// topics is every topic a line's success or failure row gives.
func (g *grammar) topics() map[string]bool {
	out := map[string]bool{}
	for topic := range g.lineTopics {
		out[topic] = true
	}
	return out
}

// grants reports whether any line's row gives topic.
func (g *grammar) grants(topic string) bool {
	return g.lineTopics[topic]
}

// grammar judges one document's gameplay vocabulary, reporting every defect
// at the path the dialect named it by.
type grammar struct {
	add errSink

	// tables is what a `table:` name may resolve to.
	tables map[string]TableSpec

	declaredFactions     []FactionSpec
	declaredDispositions []DispositionSpec

	members members
	cells   cells

	// factionIDs is every declared faction id to the index that declared it
	// — built by factions(), read by placeFaction(), dispositions() and
	// whatever else asks whether a side exists. factionMembers is every
	// faction, declared or reserved, to the members in it — built by
	// placeFaction(), read by minds() and dispositions() for the
	// faction-of-one rule. mindValid is every faction whose declared mind
	// passed minds(). dispositionAt is every normalized pair to the
	// disposition that speaks for it (rpg-project#375).
	// regionIDs and intelIDs are what a row's `relocate:` and `tells:` may
	// name (rpg-project#958), set by a dialect that knows them before the
	// lines are judged; nil leaves the engine's own construction to refuse a
	// name it does not have.
	regionIDs map[string]bool
	intelIDs  map[string]bool
	// statusIDs is what a row's `apply_status:` may name (rpg-project#1024):
	// the site's declared statuses. Nil is none declared, and every
	// `apply_status:` is refused — a status the site does not carry cannot
	// be given.
	statusIDs map[string]bool
	// wayNames is every way name the site's games define (rpg-project#1562):
	// what a `play:` may name besides the built-ins, before a creature's own
	// game is known. Nil is none.
	wayNames map[string]bool
	// itemIDs is what a row's `give: { item: }` may name (rpg-project#1451):
	// the site's declared custom items. Nil is none declared.
	itemIDs map[string]bool

	// propIDs is every prop the site places, by id, each with whether it is
	// holdable (rpg-project#1492): what a lock's `key:` may name, when it is.
	propIDs map[string]bool

	factionIDs     map[string]int
	factionMembers map[string][]int
	mindValid      map[string]bool
	dispositionAt  map[[2]string]int

	// facts and bundled are [grammarInput.Facts] and [grammarInput.Bundled].
	facts   map[string]bool
	bundled bool

	// picked is [grammarInput.Picked].
	picked map[string]bool

	// doors is [grammarInput.Doors].
	doors map[string]bool

	// lineTopics is [grammarInput.LineTopics].
	lineTopics map[string]bool

	// values is [grammarInput.Values].
	values topicValues
}

// newGrammar builds the grammar one dialect's document is judged by.
func newGrammar(in grammarInput) *grammar {
	return &grammar{
		add:                  in.Add,
		declaredFactions:     in.Factions,
		declaredDispositions: in.Dispositions,
		members:              in.Members,
		cells:                in.Cells,
		tables:               in.Tables,
		facts:                in.Facts,
		bundled:              in.Bundled,
		picked:               in.Picked,
		doors:                in.Doors,
		lineTopics:           in.LineTopics,
		values:               in.Values,
	}
}

// fail reports one defect at its path, in the words the author reads.
func (g *grammar) fail(path, format string, args ...any) {
	g.add(path, fmt.Sprintf(format, args...))
}

// placeOn validates an answer table an author wrote — a creature's own
// ([PlaceSpec.On], [RoomMonsterBinding.On]) or the one its faction hands it
// ([FactionSpec.On], rpg-project#458).
//
// THE KEY IS THE TRIGGER, and only `time` is accepted. The four social keys
// that retired to options (rpg-project#569 R2) are refused naming where they
// went; a word the design NAMES and has not built is refused by name in the
// entry's own decoder ([laterWords]); a key nobody designed is refused here,
// listing what there is. Either way the author finds out on the form instead
// of at the table.
//
// Refusals per entry, each its own sentence:
//
//   - a weight below 1, which is a row that can never fire;
//   - two outcome words in one entry, so ordering never has to be guessed;
//   - an entry with no word and nothing to say, which is a row written for no
//     reason;
//   - an empty `fact:`, which says the world learns something and not what;
//   - a word under a key it is not legal on: `flee` answers a social verdict,
//     `hold`/`attack`/`toward`/`away` are what a creature does with time, and
//     a `when` is a time word because a social key IS the condition; `fact`
//     is legal under both (rpg-project#569 R6: on `time` it is an alarm,
//     taught to whoever hears the speaker);
//   - `at:` or `path:` on anything but `toward`, because walking away from a
//     fixed cell is a direction rather than a flight and nothing has paid for
//     one, and a route is walked;
//   - `sound` on `attack`, because a sound cannot be struck, and `sound` on a
//     row with no `heard` condition — mind/behavior's own refusals, asked of
//     the compiled row ([grammar.entryShape]);
//   - `actor` in an entry whose `when` names no deed, because there is no
//     actor otherwise;
//   - an `at:` cell the dialect cannot send anybody to: not floor in a dialect
//     that has a frame, and not nameable at all in one that has none;
//   - a trigger key with no entries at all, which is a table that cannot be
//     rolled.
//
// WHAT IS NOT CHECKED IS THE FACT'S MEMBERSHIP. The dungeon ALLOWS a fact
// nothing else mentions (R8, pre-release: show the cost) — a `fact` that no
// disposition waits for is a cost, not a defect, and it joins the run's
// mintable facts so a world blob may name it.
func (g *grammar) placeOn(path string, on map[string][]AnswerSpec) {
	for _, key := range sortedKeys(on) {
		at := fmt.Sprintf("%s.on.%s", path, key)
		if encounter.IsRetiredTableKey(encounter.AnswerKey(key)) {
			g.fail(at, "%s", retiredTableKey(key))
			continue
		}
		if !knownTableKey(key) && !g.picked[key] {
			g.fail(at, "%q is not a trigger this build rolls: they are %s",
				key, strings.Join(tableKeyWords(), ", "))
			continue
		}
		entries := on[key]
		if len(entries) == 0 {
			g.fail(at, "this names a trigger and lists nothing that happens on it")
			continue
		}
		for j, entry := range entries {
			g.answerEntry(fmt.Sprintf("%s[%d]", at, j), key, entry)
		}
	}
}

// retiredTableKey is the sentence one of the four retired social keys is
// refused with, naming where it went (rpg-project#569 R2) — [knowsRefusal]'s
// courtesy, for a key this build once understood.
func retiredTableKey(key string) string {
	return fmt.Sprintf("`%s` is no longer a table key: author an option", key)
}

// The sentences an option is refused with (rpg-project#569). Constant, because
// the World Builder draws each on a form row and a second spelling of any is
// the drift one grammar exists to prevent.
const (
	errOptionNoID           = "the option has no id"
	errOptionNoSay          = "the option does not say what the character says"
	errOptionNoDeed         = "the option does not say what the character says, or what they do"
	errOptionSaysAndDoes    = "an option is said or done, not both: write `say` or `do`"
	errOptionDoneToCreature = "something done is done to a thing: a creature is spoken to, so its option says"
	errOptionDoneLoudly     = "something done is seen, not heard: it has no loudness"
	errOptionSeenSaid       = "`seen` is what a witness sees done: it goes beside `do`, not `say`"
	errOptionNoCheck        = "this option needs at least one way to make its check — an ability and a DC"
	errOptionPlainFails     = "this line rolls no check, so it cannot be missed — write `check` to give it a failure, or omit `failure`"
	errOptionPropFlees      = "a prop cannot run: `flee` is a creature's answer"
	errOptionsEmpty         = "`options` lists nothing — omit it, or write a line it can be spoken to with"
)

// options validates the lines an author wrote on a creature or a prop
// ([OptionSpec], rpg-project#569), at `<path>.options[i]`.
//
// An empty list is refused whole ([errOptionsEmpty]). Refusals per option,
// each its own sentence: no id; an id already used on
// this binding; no line; a check written empty, or an approach that
// rolls nothing or has nothing to beat ([grammar.approaches], the lock's own
// grammar); a `requires` that is none of its forms; a `carries`
// naming a prop this dungeon does not place, or one nobody can pick up; a
// verdict written and left empty; and every row by the table's own grammar
// ([grammar.answerEntry]) under the verdict's key — so `fact`, `flee` and a
// line are legal, a time word and a `when` are not.
//
// props is the dialect's placed props, id to whether somebody can pick it up
// — the universe a `carries` may name. isProp says the options are a prop's,
// whose rows may not `flee`.
func (g *grammar) options(path string, options []OptionSpec, props map[string]bool, isProp bool) {
	// AN EMPTY LIST IS REFUSED, NOT READ AS ABSENT — a verdict's own rule
	// one key up. `options` is a layered key (rpg-project#718): absent means
	// the layer below speaks, so a member that writes `options: []` would
	// silently speak its faction's lines, the zero value lying.
	if options != nil && len(options) == 0 {
		g.fail(path+".options", "%s", errOptionsEmpty)

		return
	}
	seen := map[string]int{}
	for i, o := range options {
		p := fmt.Sprintf("%s.options[%d]", path, i)
		// A `use:` LEFT HERE was never expanded: a single-room site expands
		// every one it can before this grammar runs ([resolveConversations]),
		// so only a dialect that declares no conversations reaches this.
		if o.useWritten {
			g.fail(p+".use", "%s", errUseOutsideSite)
			continue
		}
		switch prev, dup := seen[o.ID]; {
		case o.ID == "":
			g.fail(p+".id", "%s", errOptionNoID)
		case dup:
			g.fail(p+".id", "option %q is already declared at options[%d]", o.ID, prev)
		default:
			seen[o.ID] = i
		}
		// SAID OR DONE (rpg-project#959): one kind per option; something done
		// is a thing's, silent, and alone carries what a witness sees.
		switch {
		case o.Say == "" && o.Do == "" && isProp:
			g.fail(p+".say", "%s", errOptionNoDeed)
		case o.Say == "" && o.Do == "":
			g.fail(p+".say", "%s", errOptionNoSay)
		case o.Say != "" && o.Do != "":
			g.fail(p+".do", "%s", errOptionSaysAndDoes)
		case o.Do != "" && !isProp:
			g.fail(p+".do", "%s", errOptionDoneToCreature)
		case o.Do != "" && o.Loudness != "":
			g.fail(p+".loudness", "%s", errOptionDoneLoudly)
		}
		if o.Seen != "" && o.Do == "" {
			g.fail(p+".seen", "%s", errOptionSeenSaid)
		}
		// ABSENT `check` IS A PLAIN LINE (rpg-project#785 R5): free on both
		// clocks, never missed. Written empty is refused — the zero value
		// must not lie about which of the two the author meant.
		g.loudness(p, o.Loudness)
		if o.Check != nil {
			g.approaches(p+".check", errOptionNoCheck, o.Check, false)
		} else if o.Failure != nil {
			g.fail(p+"."+string(encounter.AnswerFailure), "%s", errOptionPlainFails)
		}
		g.optionRequirements(p+".requires", o.Requires, props, isProp)
		g.lineHandOvers(p, o)
		for _, verdict := range []struct {
			key  string
			rows []AnswerSpec
		}{{string(encounter.AnswerSuccess), o.Success}, {string(encounter.AnswerFailure), o.Failure}} {
			if verdict.rows == nil {
				continue
			}
			at := p + "." + verdict.key
			if len(verdict.rows) == 0 {
				g.fail(at, "`%s` lists nothing — omit it, or write what is answered", verdict.key)
				continue
			}

			for j, row := range verdict.rows {
				rowAt := fmt.Sprintf("%s[%d]", at, j)
				g.answerEntry(rowAt, verdict.key, row)
				if isProp && row.Flee != nil {
					g.fail(rowAt+".flee", "%s", errOptionPropFlees)
				}
				g.rowGive(rowAt+".give", verdict.key, o, row, isProp, props)
				g.rowTake(rowAt+".take", o, row, props, isProp)
				g.rowPassage(rowAt, row, isProp)
			}
		}
	}
}

// lineHandOvers refuses a line that takes a prop from the speaker and gives
// the same prop from the creature (rpg-project#1496): it requires both to hold
// it, and a thing has one holder, so nobody could ever be offered the line. The
// refusal lands on the take, where the author wrote the second half.
func (g *grammar) lineHandOvers(p string, o OptionSpec) {
	given := map[string]bool{}
	for _, rows := range [][]AnswerSpec{o.Success, o.Failure} {
		for _, row := range rows {
			if row.Give != nil {
				for _, note := range row.Give.Notes {
					if note.Prop != "" {
						given[note.Prop] = true
					}
				}
			}
		}
	}
	if len(given) == 0 {
		return
	}
	for _, verdict := range []struct {
		key  string
		rows []AnswerSpec
	}{{string(encounter.AnswerSuccess), o.Success}, {string(encounter.AnswerFailure), o.Failure}} {
		for j, row := range verdict.rows {
			if row.Take == nil {
				continue
			}
			for n, entry := range row.Take.Notes {
				if entry.Prop == "" || !given[entry.Prop] {
					continue
				}
				at := fmt.Sprintf("%s.%s[%d].take", p, verdict.key, j)
				if row.Take.listed {
					at = fmt.Sprintf("%s[%d]", at, n)
				}
				g.fail(at, "this line takes %q from the speaker and requires the creature to hold it: nobody could ever be offered it", entry.Prop)
			}
		}
	}
}

// optionRequirements judges every predicate of one option's `requires`
// (rpg-project#922), each at its own path: `requires` for a list of one —
// which is what a single mapping reads as — and `requires[i]` for a longer
// list.
func (g *grammar) optionRequirements(path string, requires RequiresSpec, props map[string]bool, isProp bool) {
	for i := range requires {
		at := path
		if len(requires) > 1 {
			at = fmt.Sprintf("%s[%d]", path, i)
		}
		g.optionRequires(at, &requires[i], props, isProp)
	}
}

// optionRequires judges one item of an option's `requires`: the SPEAKER's
// own read — a fact, or carrying a placed prop somebody can pick up (R9) —
// what the creature spoken to has noted about the speaker (`noted`, a topic
// something in the document gives) — or the RUN's interaction state, judged
// per run and not per speaker
// (rpg-project#922, #916 R2), or a `not` of one; nothing else. Every item
// of the list must hold ([grammar.optionRequirements]).
func (g *grammar) optionRequires(path string, p *PredicateSpec, props map[string]bool, isProp bool) {
	if p.Form() == predicateNot {
		// THE SPEAKER'S READ, NEGATED (rpg-project#719, D3): withheld from
		// whoever knows the fact or carries the prop, offered to whoever
		// does not. Its inner is any requirement but another `not`.
		switch inner := p.Not; inner.Form() {
		case predicateNot:
			g.fail(path+".not", "%s", notOfNot)
		case "":
			g.fail(path+".not", "this predicate says nothing — %s", optionRequiresForms)
		default:
			g.optionRequires(path+".not", inner, props, isProp)
		}
		return
	}
	switch form := p.Form(); form {
	case "", predicateFact:
	case predicateNoted:
		// `noted` ASKS WHAT SOMEONE HAS IN MIND, `carries` WHAT IS IN HAND
		// (rpg-project#1005): a prop's id under `noted` is pointed at
		// `carries`, and a topic named like a prop is refused for the doubt.
		_, placed := props[p.Noted]
		given := g.grants(p.Noted)
		// A PROP'S ID FIRST, even on a prop's own line: the word the author
		// needs is `carries`, not that a prop notes nothing.
		switch {
		case placed && given:
			g.fail(path+".noted", "%s", notedAmbiguous(p.Noted))
		case placed:
			g.fail(path+".noted", "%s", notedNamesProp(p.Noted))
		case isProp:
			g.fail(path+".noted", "%s", errNotedOnProp)
		case !given:
			g.fail(path+".noted", "%s", topicNeverGiven(p.Noted))
		case p.NotedAbout != "" && !notedAboutAllowed(p.NotedAbout):
			g.fail(path+".noted.about", "%s", notedAboutRefusal(p.NotedAbout))
		case p.NotedAbout == encounter.WhoAnyone && p.NotedAs != "":
			g.fail(path+".noted.about", "%s", errAnyoneTakesNoValue)
		case p.NotedAs != "" && g.values != nil && !g.values.givesAs(p.Noted, p.NotedAs):
			g.fail(path+".noted", "%s", errNothingGivesValue("this line", p.Noted, p.NotedAs))
		}
	case predicateCarries:
		holdable, placed := props[p.Carries]
		switch {
		case !placed:
			g.fail(path+".carries", "%q is not a prop in this dungeon, so nobody can carry it", p.Carries)
		case !holdable:
			g.fail(path+".carries", "%q is a prop nobody can pick up, so nobody can carry it", p.Carries)
		}
	case predicateRetiredHolds:
		_, placed := props[p.RetiredHolds]
		g.fail(path+".holds", "%s", holdsRetired(p.RetiredHolds, placed, g.grants(p.RetiredHolds)))
	case predicateHas:
		// THE SAME CHECKS A GIVE MAKES (rpg-project#1451): an item is one this
		// site declares; a sum has the shape the encounter checks, and the unit
		// is the host's to know.
		if p.Has.Coins != "" {
			if refusal := encounter.CoinsRefusal(p.Has.Coins); refusal != "" {
				g.fail(path+".has.coins", "%s", refusal)
			}
		} else if !g.itemIDs[p.Has.Item] {
			g.fail(path+".has.item", "has names the item %q, and no custom item in this site has that id (%s)",
				p.Has.Item, declaredItemList(g.itemIDs))
		}
	default:
		g.fail(path, "%s, and `%s` is none of them", optionRequiresForms, form)
	}
}

// optionRequiresForms is the sentence naming what an option may require.
const optionRequiresForms = "an option requires one or a list of { fact: <id> }, { carries: <prop id> }, " +
	"{ noted: <topic> }, { has: { item: <id> } }, { has: { coins: 5 gp } }, or { not: } one of them"

// errAnyoneTakesNoValue is the sentence a `noted` about anyone that also asks
// a value is refused with (rpg-project#989): the machine's `noted.anyone:`
// takes no value either, and no line needs one yet.
const errAnyoneTakesNoValue = "`about: anyone` takes no `as`: a note about anyone is asked by its topic alone, " +
	"as the machine's `noted.anyone:` is; drop the `as`, or ask about the speaker"

// errPassAboutAnyone and errPassAboutSpeaker are the sentences a pass's
// `noted` is refused with when it says `about` (rpg-project#989): a pass
// judges the walker.
const (
	errPassAboutAnyone = "a pass judges the walker, so it asks what the holder has noted about the walker " +
		"and takes no `about: anyone`: leave `about` out"
	errPassAboutSpeaker = "a pass has no speaker, it judges the walker: leave `about` out"
)

// notedAboutAllowed is whether a line's `noted` may say this `about`: the
// who-words the table allows in a line's `requires`
// ([encounter.WhoInRequires]), not a second list.
func notedAboutAllowed(word string) bool {
	_, ok := encounter.WhoWordAt(encounter.WhoInRequires, word)

	return ok
}

// notedAboutRefusal is the sentence an `about` no line's `noted` takes is
// refused with, listing the words the table allows.
func notedAboutRefusal(word string) string {
	var words []string
	for _, w := range encounter.WhoWordsIn(encounter.WhoInRequires) {
		words = append(words, "`"+w+"`")
	}

	return fmt.Sprintf("a noted's `about` says whom the note is about: %s, not %q", strings.Join(words, " or "), word)
}

// errNotedOnProp is the sentence a `noted` requirement on a prop's line is
// refused with: a prop is never the one spoken to that notes anything.
const errNotedOnProp = "a prop notes nothing about anybody, so a line said to one cannot ask what it has noted"

// errGiveOnProp is the sentence a `give` on a prop's line's row is refused
// with, for [errNotedOnProp]'s reason.
const errGiveOnProp = "a prop notes nothing about anybody, so a line said to one cannot give it a topic"

// notedNamesProp is the sentence a `noted` naming a prop of the site and no
// topic is refused with (rpg-project#1005).
func notedNamesProp(id string) string {
	return fmt.Sprintf("`noted` asks what the creature spoken to has noted about the speaker, and %q is a prop: "+
		"a speaker carrying it is `carries: %s`", id, id)
}

// notedAmbiguous is the sentence a `noted` naming an id that is both a prop of
// the site and a topic something gives is refused with (rpg-project#1005).
func notedAmbiguous(id string) string {
	return fmt.Sprintf("%q is both a prop and a topic something gives, so `noted: %s` leaves a reader unsure which "+
		"is meant (a prop carried is `carries: %s`): give the topic a name no prop has", id, id, id)
}

// holdsRetired is the sentence a `holds` still written in a predicate is
// refused with (rpg-project#1005): the key once meant carrying a prop, and
// briefly what someone had in mind. It names the word for what the id is —
// a prop this site places, a topic something gives — and both when it is
// neither or both.
func holdsRetired(id string, prop, topic bool) string {
	switch {
	case prop && !topic:
		return fmt.Sprintf("`holds` is retired here: a prop the speaker carries is `carries: %s`", id)
	case topic && !prop:
		return fmt.Sprintf("`holds` is retired here: a topic the one spoken to has noted is `noted: %s`", id)
	}
	return "`holds` is retired here: a prop the speaker carries is `carries: <prop>`; " +
		"a topic the one spoken to has noted is `noted: <topic>`"
}

// topicNeverGiven is the sentence a `noted` naming a topic nothing in the
// document gives is refused with.
func topicNeverGiven(id string) string {
	return fmt.Sprintf("%q is a topic no line's row and no routine's state gives, "+
		"so nobody could ever have noted it about anyone", id)
}

// rowGive judges a line's row's `give:` (rpg-project#929, #1005): legal on
// a creature's success or failure row (rpg-project#932: a failure row is a
// checked line's, since a plain line is refused one) — a prop holds nothing
// about anybody — in the words an outcome uses. `heard_by` is legal on any
// line: whoever caught its words notes it too (rpg-project#1381).
func (g *grammar) rowGive(at, key string, _ OptionSpec, row AnswerSpec, isProp bool, props map[string]bool) {
	if row.Give == nil {
		return
	}
	// A PROP HOLDS NOTHING ABOUT ANYBODY, so a note is refused on its row; an
	// item or coins is handed to the speaker, and a prop's option may give them
	// (rpg-project#1451).
	if isProp {
		noted := false
		for _, note := range row.Give.Notes {
			noted = noted || !givesAThing(&note)
		}
		if noted {
			g.fail(at, "%s", errGiveOnProp)
			return
		}
	}
	// A LIST OF NOTES (rpg-project#1417): each is judged by the rules a single
	// give is, at the path of the note; a list that names no note, or names one
	// twice, is refused, since a word the compiler accepts must do something.
	if row.Give.listed && len(row.Give.Notes) == 0 {
		g.fail(at, "%s", errEmptyGiveList)
		return
	}
	for n, note := range row.Give.Notes {
		noteAt := at
		if row.Give.listed {
			noteAt = fmt.Sprintf("%s[%d]", at, n)
		}
		fail := func(path, message string) { g.fail(path, "%s", message) }
		if isProp && note.Prop != "" {
			// A THING CANNOT HAND A THING OVER (rpg-project#1496): a prop holds
			// nothing, so its own line gives no prop.
			g.fail(noteAt, "%s", errPropHandsNothing)
			continue
		}
		if givesAThing(&note) {
			thingGivingOf(noteAt, &note, g.itemIDs, nil, props, fail)
		} else {
			givingOf(noteAt, &note, true, fail)
		}
		for earlier := range n {
			if sameNote(row.Give.Notes[earlier], note) {
				g.fail(noteAt, "this note is the one written at give[%d]: the second would only replace the first", earlier)
				break
			}
		}
	}
}

// errEmptyGiveList is the sentence a row's `give: []` is refused with.
const errEmptyGiveList = "a give lists at least one note: write `give: { topic: ... }` or a list of them"

// sameNote is whether two gives would write the same note: the same topic,
// held by the same one, about the same ones. The second would only replace
// the first.
func sameNote(a, b GiveSpec) bool {
	return a.Topic == b.Topic && a.Item == b.Item && a.Coins == b.Coins && a.To == b.To && a.About == b.About
}

// applyStatus judges a row's `apply_status:` (rpg-project#990), at its own
// path: the short form refused with what to write; `status` a status of this
// site; `to` a who-word of `apply_status.to`, and on a thing's line only
// `speaker` — a thing has nobody spoken to, so nobody it could see; and no
// other key.
func (g *grammar) applyStatus(at string, a ApplyStatusSpec, isProp bool) {
	if a.short != "" {
		g.fail(at, "apply_status names who receives it: write apply_status: { status: %s, to: speaker }", a.short)
		return
	}
	for _, key := range a.others {
		g.fail(at+"."+key, "apply_status takes `status`, `to` and `until`, not `%s`", key)
	}
	if a.Until != nil {
		g.until(at+".until", a.Until)
	}
	for _, key := range a.notWords {
		g.fail(at+"."+key, "apply_status's `%s` is one word, not a list or a mapping", key)
	}
	if len(a.notWords) > 0 {
		return
	}
	switch {
	case a.Status == "":
		g.fail(at+".status", "apply_status names the status given: write `status: <id>` (%s)", declaredStatusList(g.statusIDs))
	case !g.statusIDs[a.Status]:
		g.fail(at+".status", "%q is not a status of this site: %s", a.Status, declaredStatusList(g.statusIDs))
	}
	words := encounter.WhoWordsIn(encounter.WhoInApplyStatusTo)
	if _, ok := encounter.WhoWordAt(encounter.WhoInApplyStatusTo, a.To); !ok {
		said := make([]string, 0, len(words))
		for _, w := range words {
			wd, _ := encounter.WhoWordAt(encounter.WhoInApplyStatusTo, w)
			said = append(said, fmt.Sprintf("`%s`, %s", w, wd.Label))
		}
		lead := "apply_status names who receives it"
		if a.To != "" {
			lead = fmt.Sprintf("%q is not who can receive a status", a.To)
		}
		g.fail(at+".to", "%s: write `to:` as %s", lead, strings.Join(said, ", or "))
		return
	}
	if isProp && a.To != string(encounter.RecognitionSpeaker) {
		g.fail(at+".to", "on a thing's line nobody is spoken to, so nobody receives it but the speaker: "+
			"only `to: %s` can be used here", encounter.RecognitionSpeaker)
	}
}

// until judges an `apply_status.until:` (rpg-project#1080), each fault at the
// author's path with one sentence. The rounds sentence is the engine's own
// ([encounter.StatusUntilRefusal]), so both say the same thing.
func (g *grammar) until(at string, u *StatusUntilSpec) {
	untilDefects(at, u, g.add)
}

// untilDefects is the ONE judge of an `until:` that ends a status given
// (rpg-project#1080): a line's `apply_status.until` and a thing's
// `give.until` (rpg-project#1551) are both judged here, so the same mistake
// is told the same sentence wherever it is written.
func untilDefects(at string, u *StatusUntilSpec, add errSink) {
	switch {
	case u.notMapping:
		add(at, "until is a mapping: write until: { rounds: 3 }")
		return
	case u.empty:
		add(at, "until says when the status ends: write until: { rounds: <n> }, or leave until out")
		return
	}
	for _, key := range u.others {
		add(at+"."+key, fmt.Sprintf("until takes `rounds`, not `%s`: a status given for a time ends after a number of rounds of world time", key))
	}
	switch {
	case u.notNumber:
		add(at+".rounds", encounter.StatusUntilRefusal(0))
	case len(u.others) == 0:
		if why := encounter.StatusUntilRefusal(u.Rounds); why != "" {
			add(at+".rounds", why)
		}
	}
}

// rowPassage judges a line's row `tells:` and `relocate:` (rpg-project#958):
// one grant per row, a relocate's words written and rounds zero or more, and
// what each names declared on this site — when the dialect told the grammar
// its regions and intel records ([grammar.regionIDs], [grammar.intelIDs]).
func (g *grammar) rowPassage(at string, row AnswerSpec, isProp bool) {
	grants := 0
	for _, set := range []bool{row.Give != nil, row.Tells != "", row.Relocate != nil, row.ApplyStatus != nil} {
		if set {
			grants++
		}
	}
	if grants > 1 {
		g.fail(at, "a row grants one thing: `give`, `tells`, `relocate` or `apply_status`, not two")
		return
	}
	if row.ApplyStatus != nil {
		g.applyStatus(at+".apply_status", *row.ApplyStatus, isProp)
	}
	if row.Tells != "" && g.intelIDs != nil && !g.intelIDs[row.Tells] {
		g.fail(at+".tells", "%q is not an intel record of this site", row.Tells)
	}
	r := row.Relocate
	if r == nil {
		return
	}
	switch {
	case r.To == "":
		g.fail(at+".relocate.to", "a relocate names the region its speaker is set down in")
	case g.regionIDs != nil && !g.regionIDs[r.To]:
		g.fail(at+".relocate.to", "%q is not a region of this site", r.To)
	}
	if r.Words == "" {
		g.fail(at+".relocate.words", "a relocate tells the speaker what happens: write its words")
	}
	if r.Rounds < 0 {
		g.fail(at+".relocate.rounds", "a relocate's rounds are zero or more")
	}
}

// loudness refuses a `loudness` word the engine does not know, at its path
// (rpg-project#933, R10). Omitted is speak, and is not written for the author.
func (g *grammar) loudness(at, word string) {
	if word == "" {
		return
	}
	for _, l := range encounter.Loudnesses {
		if string(l) == word {
			return
		}
	}
	g.fail(at+".loudness", "%q is not a loudness: write %s, or omit it for speak", word, loudnessList())
}

// loudnessList is the encounter's one loudness order ([encounter.LoudnessOrder])
// as a refusal says it: "whisper, speak, shout or scream".
func loudnessList() string {
	words := encounter.LoudnessOrder()
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}

// answerEntry validates one row of one trigger's table.
func (g *grammar) answerEntry(at string, key string, entry AnswerSpec) {
	// A TABLE ROW GRANTS NOTHING (rpg-project#929): `give` is a line's,
	// judged by [grammar.rowGive] on an option's verdicts.
	if entry.Give != nil && key != string(encounter.AnswerSuccess) && key != string(encounter.AnswerFailure) {
		g.fail(at+".give", "give is only on a line's success or failure row: a table row grants nothing")
	}
	if entry.Take != nil && key != string(encounter.AnswerSuccess) && key != string(encounter.AnswerFailure) {
		g.fail(at+".take", "take is only on a line's success or failure row: a table row grants nothing")
	}
	if key != string(encounter.AnswerSuccess) && key != string(encounter.AnswerFailure) {
		if entry.Tells != "" {
			g.fail(at+".tells", "tells is only on a line's success or failure row: a table row grants nothing")
		}
		if entry.Relocate != nil {
			g.fail(at+".relocate", "relocate is only on a line's success or failure row: a table row grants nothing")
		}
		if entry.ApplyStatus != nil {
			g.fail(at+".apply_status", "apply_status is only on a line's success or failure row: a table row grants nothing")
		}
	}
	// `activate` IS ONE WORD (rpg-project#1131). Its shape (a string) was
	// judged at decode; an empty or blank one is judged here, where a row's
	// own shape is, and before a `use:` row is set aside. Whether the word is
	// an ability is the host's content check, never this module's (C1).
	if entry.Activate != nil && strings.TrimSpace(*entry.Activate) == "" {
		g.fail(at+".activate", "%s (line %d)", errActivateShape, entry.Line)

		return
	}
	// `play` IS ONE WORD, a way this build knows (rpg-project#1560). The shape
	// was judged at decode; a blank word, or one that is not a way, is judged
	// here, at its own path, before a `use:` row is set aside.
	if entry.Play != nil {
		way := strings.TrimSpace(*entry.Play)
		if way == "" {
			g.fail(at+".play", "%s (line %d)", errPlayShape, entry.Line)

			return
		}
		// A TABLE IS SHARED BY CREATURES AT DIFFERENT GAMES, so here a name is
		// legal when ANY game of the site defines it; which game a creature
		// sits at is judged per creature ([seatedWayValues]).
		if !slices.Contains(BuiltInWays, way) && !g.wayNames[way] {
			g.fail(at+".play", "%q is not a way of playing: they are %s (line %d)",
				way, strings.Join(append(slices.Clone(BuiltInWays), sortedKeys(g.wayNames)...), ", "), entry.Line)

			return
		}
	}
	g.loudness(at, entry.Loudness)
	if entry.Weight != nil && *entry.Weight < 1 {
		g.fail(at+".weight", "a weight of %d can never be rolled: omit it for 1, or give it a share",
			*entry.Weight)
	}

	// A GROUP ROW IS ITS OWN SHAPE (rpg-project#670): no word of its own,
	// and its rows judged one by one beneath it.
	if entry.Use != nil {
		g.groupEntry(at, key, entry)

		return
	}
	if entry.With != nil {
		g.fail(at+".with", "%s (line %d)", errWithWithoutUse, entry.Line)
	}
	if entry.As != nil {
		g.fail(at+".as", "%s (line %d)", errAsWithoutUse, entry.Line)
	}

	// An empty `fact:` is its own sentence rather than a missing word: the
	// author wrote the key, so they meant to teach something. Reported
	// INSTEAD of the no-word refusal below, not beside it — two defects for
	// one mistake sends an author looking for a second problem.
	if entry.Fact != nil && *entry.Fact == "" {
		g.fail(at+".fact", "this says the world learns something and does not say what")

		return
	}
	// A ROW TEACHES ONE FACT, BY NAME (rpg-project#684 L2): a pattern is a
	// value of a `when` kind, matching names already authored, and a fact
	// the world learns has to be one.
	if entry.Fact != nil {
		if _, pattern := patternOf(*entry.Fact); pattern {
			g.fail(at+".fact", "a row teaches one fact by its name, and %s is a pattern: a pattern only "+
				"matches facts, in a `when` (line %d)", *entry.Fact, entry.Line)

			return
		}
	}
	g.whenPatterns(at, entry.When)
	g.whenWho(at, entry.When)
	g.whenStatuses(at, entry.When)
	g.whenNumbers(at, key, entry.When)

	words := entryWords(entry)
	switch {
	case len(words) > 1:
		g.fail(at, "an entry does one thing: `%s` in the same entry is %d (line %d)",
			strings.Join(words, "` and `"), len(words), entry.Line)

		return
	// A line's row that reveals or relocates does something
	// (rpg-project#958), with or without words.
	case len(words) == 0 && entry.Say == "" && entry.Tells == "" && entry.Relocate == nil && entry.ApplyStatus == nil:
		g.fail(at, "this entry does nothing and says nothing (line %d)", entry.Line)

		return
	}

	g.wordLegality(at, key, words, entry)
	g.moveShape(at, entry)
	g.entrySelector(at, key, entry)
	g.entryShape(at, entry)
}

// groupEntry judges a `use:` row (rpg-project#670): it carries no word, no
// `search`, no `say` and no `fact` of its own; its `as` and its own `when`
// are judged as a group's; and every row the bundle gave it is judged under
// the same key, at `<at>.rows[j]`, as any row is.
//
// THE NAME AND THE PARAMETERS WERE JUDGED ALREADY ([resolveBundles]), at the
// same paths, so a group the resolver could not fill is not judged again
// here: one mistake, one defect.
func (g *grammar) groupEntry(at, key string, entry AnswerSpec) {
	if !g.bundled {
		g.fail(at+".use", "`use: %s` names a bundle, and only a version 4 document declares `bundles:` "+
			"(line %d)", *entry.Use, entry.Line)

		return
	}
	if len(entry.When) > 0 && verdictKey(key) {
		g.fail(at+".when",
			"`%s` is already the condition — a `when` under it asks when a thing that just happened happened (line %d)",
			key, entry.When[0].Line)
	}
	g.whenPatterns(at, entry.When)
	g.whenWho(at, entry.When)
	g.whenStatuses(at, entry.When)
	g.whenNumbers(at, key, entry.When)
	if entry.Rows == nil {
		return
	}
	g.entryShape(at, entry)
	for j, row := range entry.Rows {
		g.answerEntry(fmt.Sprintf("%s.rows[%d]", at, j), key, row)
	}
}

// whenPatterns refuses a `fact` pattern, anywhere in a row's `when` (a
// `not` included), that matches no fact this document can set
// (rpg-project#684 L3). A `heard` pattern was judged at decode, against the
// sounds a file can make. Whether a pattern compiles is mind/behavior's
// sentence ([grammar.entryShape]); one that does not is not judged here.
func (g *grammar) whenPatterns(at string, list WhenListSpec) {
	for i := range list {
		for w := &list[i]; w != nil; w = w.Not {
			pattern, ok := patternOf(w.Fact)
			if !ok {
				continue
			}
			if pattern == "" {
				g.fail(at+".when", "`fact: //` is a pattern between empty slashes, and names no fact (line %d)",
					w.Line)
				continue
			}
			if _, err := regexp.Compile(pattern); err != nil {
				continue
			}
			if !g.factMatches(nameOf(w.Fact)) {
				g.fail(at+".when", "`fact` %s matches no fact this file sets (line %d)", w.Fact, w.Line)
			}
		}
	}
}

// whenStatuses refuses a `status: <id>`, anywhere in a row's `when` (a `not`
// included), that names a status this site does not declare under
// `statuses:` (rpg-project#1561): a creature can never hold it, so the row
// could never be a candidate. The refusal lists the ids that exist. A blank
// id was refused at decode.
func (g *grammar) whenStatuses(at string, list WhenListSpec) {
	for i := range list {
		for w := &list[i]; w != nil; w = w.Not {
			if w.Status == "" || g.statusIDs[w.Status] {
				continue
			}
			g.fail(at+".when", "`status: %s` is not a status of this site: %s (line %d)",
				w.Status, declaredStatusList(g.statusIDs), w.Line)
		}
	}
}

// whenNumbers refuses a `number: { name }`, anywhere in a row's `when` (a
// `not` included), under the `table` key, whose name is not one the table
// hands ([TableNumbers], rpg-project#1569): a misspelt name is never handed,
// so the row could never be true. Case-exact; the refusal lists the names.
// Rows under any other key are not judged: nothing hands them numbers yet, and
// a `number:` row there compiles and is never true. A blank name was refused
// at decode.
func (g *grammar) whenNumbers(at, key string, list WhenListSpec) {
	if key == string(encounter.AnswerMove) {
		g.moveNumbers(at, list)

		return
	}
	if key != string(encounter.AnswerTable) {
		return
	}
	for i := range list {
		for w := &list[i]; w != nil; w = w.Not {
			if w.Number == nil || w.Number.Name == "" || slices.Contains(TableNumbers, w.Number.Name) {
				continue
			}
			g.fail(at+".when", "`number: %s` is not a number a table hands: they are %s (line %d)",
				w.Number.Name, strings.Join(TableNumbers, ", "), w.Line)
		}
	}
}

// whenWho refuses a `fell: { who }`, anywhere in a row's `when` (a `not`
// included), that does not name a monster placed in this file
// (rpg-project#716): `who` is the one whose fall the row waits on, and only a
// monster can be down. `who` on any other deed was refused at decode.
func (g *grammar) whenWho(at string, list WhenListSpec) {
	for i := range list {
		for w := &list[i]; w != nil; w = w.Not {
			if w.Who == "" {
				continue
			}
			m, ok := g.members.at(w.Who)
			if !ok {
				g.fail(at+".when", "`%s: { who: %s }`: %q is not a placement in this dungeon (line %d)",
					w.Deed, w.Who, w.Who, w.Line)
				continue
			}
			if !m.isMonster() {
				g.fail(at+".when", "`%s: { who: %s }`: %q is a prop, and only a monster can fall (line %d)",
					w.Deed, w.Who, w.Who, w.Line)
			}
		}
	}
}

// factMatches reports whether a pattern matches a fact this document sets.
func (g *grammar) factMatches(name behavior.Name) bool {
	for id := range g.facts {
		if name.Matches(id) {
			return true
		}
	}

	return false
}

// entryShape asks mind/behavior the questions it owns about this row — a
// `path` only on `toward`, `sound` never on `attack` and only on a row that
// listens with `heard`, one target per selector, one condition per `when`
// entry — and reports its sentence at the entry's path.
//
// ONE STATEMENT OF EACH RULE. The composition's own door asks the same
// [behavior.Answer.Validate] ([encounter] validateEntry), so the form and the
// table cannot come to disagree about what a row may say; this file adds only
// what a dialect knows that the evaluator cannot — key legality, the frame a
// cell is drawn in, and the sealed word lists. The sentinel's wording is
// trimmed off: it names a Go package, and the form shows an author a sentence.
func (g *grammar) entryShape(at string, entry AnswerSpec) {
	compiled := answerOf(entry, encounter.HexesArePointyTop())
	if entry.Use != nil {
		// A GROUP IS ASKED AS WRITTEN: any word the `use:` row carries is
		// compiled beside its rows, so mind/behavior refuses the group that
		// carries one in its own sentence. Its rows are judged one by one at
		// their own paths ([grammar.groupEntry]), so here each stands in as a
		// bare hold: an inner row's fault is reported once, at the row.
		written := entry
		written.Use = nil
		compiled = answerOf(written, encounter.HexesArePointyTop())
		compiled.Rows = make([]encounter.Answer, len(entry.Rows))
		for i := range compiled.Rows {
			compiled.Rows[i] = encounter.Answer{Weight: 1, Hold: true}
		}
		if entry.As != nil {
			compiled.As = *entry.As
		}
		compiled.From = entry.From
	}
	err := compiled.Validate()
	if err == nil {
		return
	}
	sentence := err.Error()
	for _, sentinel := range []error{
		behavior.ErrBadSelector, behavior.ErrBadWhen, behavior.ErrBadSearch, behavior.ErrBadGroup, behavior.ErrBadActivity,
	} {
		sentence = strings.TrimSuffix(sentence, ": "+sentinel.Error())
	}
	g.fail(at, "%s (line %d)", sentence, entry.Line)
}

// wordLegality refuses a word, or a `when`, under a key it is not legal on.
// The key is `time` for a table's row and `success` or `failure` for an
// option's — a verdict, where `fact` and `flee` are legal and the four time
// words and a `when` are not. `fact` is legal under `time` too
// (rpg-project#569 R6).
func (g *grammar) wordLegality(at, key string, words []string, entry AnswerSpec) {
	time := !verdictKey(key)
	asked := key == string(encounter.AnswerTable)
	moves := key == string(encounter.AnswerMove)
	if moves && entry.Say != "" {
		g.fail(at+".say", "a table move says no line (line %d)", entry.Line)
	}
	if asked && entry.Say != "" {
		g.fail(at+".say", "the `%s` key asks how a seat plays and takes only `play`, not a line (line %d)", key, entry.Line)
	}
	for _, word := range words {
		if moves && word != "move" {
			g.fail(at+"."+word, "a list a `%s` or `%s` step picks asks what a seat does and takes only a move (`keep`, `turn`, `watch`), not `%s` (line %d)",
				encounter.TableBeatDealt, encounter.TableBeatRolled, word, entry.Line)

			continue
		}
		if word == "move" && !moves {
			g.fail(at, "`keep`, `turn` and `watch` are a table move, and only a list a `%s` or `%s` step picks holds one (line %d)",
				encounter.TableBeatDealt, encounter.TableBeatRolled, entry.Line)

			continue
		}
		if asked && word != "play" {
			g.fail(at+"."+word, "the `%s` key asks how a seat plays and takes only `play`, not `%s` (line %d)",
				key, word, entry.Line)

			continue
		}
		switch word {
		case "play":
			if !asked {
				g.fail(at+".play",
					"`play` names a way of playing a game, and only the `%s` key asks for one (line %d)",
					encounter.AnswerTable, entry.Line)
			}
		case "fact":
		case "flee":
			if time {
				g.fail(at+"."+word,
					"`%s` answers a social verdict, and `time` is not one (line %d)", word, entry.Line)
			}
		default:
			if !time {
				g.fail(at+"."+word,
					"`%s` is what a creature does with time, and `%s` is an outcome (line %d)",
					word, key, entry.Line)
			}
		}
	}
	if len(entry.When) > 0 && !time {
		g.fail(at+".when",
			"`%s` is already the condition — a `when` under it asks when a thing that just happened happened (line %d)",
			key, entry.When[0].Line)
	}
}

// entrySelector refuses a selector that names a cell where only a member can
// stand, an `actor` with no deed to have been the actor of, and a cell the
// dialect cannot send anybody to.
//
// THE FRAME COMES FIRST, and a cell spelt in the other dialect's frame is the
// whole answer: the authored cell is refused outright and the word carrying
// it is never judged, because the spelling is the mistake. A cell spelt in
// this dialect's frame judges the word next — a cell is somewhere to walk
// toward, never something to attack — and only then asks whether that cell
// is floor.
func (g *grammar) entrySelector(at, _ string, entry AnswerSpec) {
	word, sel := entrySelectorOf(entry)
	if sel == nil {
		return
	}
	if route := selectorRoute(sel); len(route) > 0 {
		g.entryRoute(at, word, route)

		return
	}
	if cell, ok := selectorCell(sel); ok {
		answer := g.cells.cellAt(cell)
		if !answer.framed {
			g.fail(at+"."+word+".at", "%s", answer.refusal)

			return
		}
		if !walksTo(word) {
			g.fail(at+"."+word,
				"a cell is somewhere to walk toward, and `%s` acts on a creature (line %d)", word, sel.Line)

			return
		}
		if answer.refusal != "" {
			g.fail(at+"."+word+".at", "%s", answer.refusal)
		}

		return
	}
	if sel.Word == string(encounter.SelectorActor) && entry.When.deed() == nil {
		g.fail(at+"."+word,
			"`actor` is the actor of the deed this entry's `when` names, and this entry names no deed (line %d)",
			sel.Line)
	}
}

// entryRoute refuses a `path` the dialect cannot walk: a waypoint spelt in
// the other dialect's frame, or one that is not floor — the frame and floor
// questions [grammar.entrySelector] asks of an `at`, asked of every waypoint.
// A route on a word that does not walk one is mind/behavior's refusal
// ([grammar.entryShape]), so its waypoints are not judged as well: one
// mistake, one defect.
func (g *grammar) entryRoute(at, word string, route []authoredCell) {
	path := at + "." + word + ".path"
	answers := make([]cellAnswer, 0, len(route))
	for _, waypoint := range route {
		answer := g.cells.cellAt(waypoint)
		if !answer.framed {
			g.fail(path, "%s", answer.routeRefusal)

			return
		}
		answers = append(answers, answer)
	}
	if !walksTo(word) {
		return
	}
	floorDefect := false
	cells := make([]spatial.Position, 0, len(answers))
	for i, answer := range answers {
		if answer.refusal != "" {
			g.fail(fmt.Sprintf("%s[%d]", path, i), "%s", answer.refusal)
			floorDefect = true
		}
		cells = append(cells, answer.cell)
		// A WAYPOINT'S FACING IS A PLACEMENT'S WORD (rpg-project#624), refused
		// in the placement's sentence, so an author meets one vocabulary.
		if word := route[i].facing; word != "" && !facings[word] {
			g.fail(fmt.Sprintf("%s[%d].facing", path, i),
				"%q is not a compass direction: a facing is one of n|ne|e|se|s|sw|w|nw", word)
		} else if word != "" && route[i].wait == 0 {
			// NO WAIT, NO PAUSE (lead ruling on rpg-toolkit#2087): the
			// facing is the stand's, so it is refused alone.
			g.fail(fmt.Sprintf("%s[%d].facing", path, i),
				"a facing is taken while standing; give the waypoint a wait")
		}
		if wait := route[i].wait; wait < 0 {
			g.fail(fmt.Sprintf("%s[%d].wait", path, i),
				"a wait is how many rounds the walker stands here, and %d is negative", wait)
		}
	}
	if floorDefect {
		return
	}
	g.routeLegs(path, cells)
}

// routeLegs asks the two questions a route's LEGS raise, once its waypoints
// are floor (rpg-project#569 R7): does a leg cross off the floor, and does the
// route retrace itself. A leg is the hex line the creature walks between two
// waypoints ([encounter.RetracedCell]'s legs), so a wall of void across that
// line is a patrol that would stop dead there, and two legs sharing a cell is
// a creature on both. Both are named in the author's own coordinates, through
// the dialect's [cells.spell], and asked of the dialect's own floor — the
// rules live here, below either dialect, so they are the same in both.
func (g *grammar) routeLegs(path string, cells []spatial.Position) {
	for i := range cells {
		for _, cell := range encounter.LegLine(cells[i], cells[(i+1)%len(cells)]) {
			if !g.cells.onFloor(cell) {
				g.fail(path, "leg %d of this route walks through %s, which is not floor: "+
					"move a waypoint so the line between them stays on the floor", i+1, g.cells.spell(cell))

				return
			}
		}
	}
	if cell, retraced := encounter.RetracedCell(cells); retraced {
		g.fail(path, "this route retraces itself at %s: a patrol walks a loop — "+
			"add a waypoint so no leg crosses another", g.cells.spell(cell))
	}
}

// walksTo reports whether a row word walks to a place — a cell or a route —
// rather than acting on a creature: `toward`, and `dash`, which is a run
// toward (rpg-project#671, R17).
func walksTo(word string) bool {
	return word == "toward" || word == "dash"
}

// entryWords is the outcome words this entry carries, in the order the design
// lists them.
func entryWords(entry AnswerSpec) []string {
	var out []string
	if entry.Fact != nil {
		out = append(out, "fact")
	}
	if entry.Flee != nil {
		out = append(out, "flee")
	}
	if entry.Hold != nil {
		out = append(out, "hold")
	}
	if entry.Attack != nil {
		out = append(out, "attack")
	}
	if entry.Toward != nil {
		out = append(out, "toward")
	}
	if entry.Dash != nil {
		out = append(out, "dash")
	}
	if entry.Activate != nil {
		out = append(out, "activate")
	}
	if entry.Play != nil {
		out = append(out, "play")
	}
	// KEEP, TURN AND WATCH ARE THE PARTS OF ONE WORD, `move`: a row that turns
	// and keeps does one thing.
	if entry.Keep != nil || entry.Turn != nil || entry.Watch != nil {
		out = append(out, "move")
	}
	if entry.Away != nil {
		out = append(out, "away")
	}
	if entry.Search != nil {
		out = append(out, "search")
	}

	return out
}

// entrySelectorOf is the entry's selector and the word carrying it.
func entrySelectorOf(entry AnswerSpec) (string, *SelectorSpec) {
	switch {
	case entry.Attack != nil:
		return "attack", entry.Attack
	case entry.Toward != nil:
		return "toward", entry.Toward
	case entry.Dash != nil:
		return "dash", entry.Dash
	case entry.Away != nil:
		return "away", entry.Away
	default:
		return "", nil
	}
}

// The two sentences a door's authored checks are refused empty with. Constant
// and shared, because a lock nobody can pick means the same thing to an author
// whichever dialect drew the room — and a second spelling of either is exactly
// the drift one grammar exists to prevent (rpg-project#484).
const (
	errLockNoWayThrough     = "this locked door needs at least one way through it — an ability and a DC"
	errConcealedNoWayToFind = "this concealed door needs at least one way to find it — an ability and a DC"
)

// approaches validates one authored check: at least one approach, each naming
// the ability it rolls and a DC of at least 1.
//
// THE EMPTY-CHECK SENTENCE IS THE CALLER'S, worded for the form-filler at the
// door, since "the check has no approaches" means one thing on a lock and
// another on a concealment; every per-approach refusal names the field that is
// missing at the row that misses it.
//
// ONE CHECK GRAMMAR, UNDER EITHER GEOMETRY. A v2 door is a position on a wall
// and a single-room door is a footprint, and the lock on them is the same lock
// — so this moved here from [validation] when the second dialect grew one
// (rpg-project#485, R2), rather than being written a second time beside the
// second door.
func (g *grammar) approaches(path, none string, check CheckSpec, keyAllowed bool) {
	if len(check) == 0 {
		g.fail(path, "%s", none)

		return
	}
	seenKeys := map[string]int{}
	for j, a := range check {
		ap := fmt.Sprintf("%s[%d]", path, j)
		// A KEY WAY (rpg-project#1476) is a way through a lock with no roll: it
		// names an item of the site and nothing a roll needs.
		if a.Key != "" {
			g.keyWay(ap, a, j, keyAllowed, seenKeys)

			continue
		}
		if a.Ability == "" {
			g.fail(ap+".ability", "the approach does not say which ability it rolls")
		}
		if a.DC < 1 {
			g.fail(ap+".dc", "an approach with dc %d has nothing to beat", a.DC)
		}
	}
}

// errKeyOnALockOnly is the refusal of a key way anywhere but a door's lock.
const errKeyOnALockOnly = "a key is a way through a door's lock only: a line's check and a concealment's checks take rolls"

// keyWay judges one key way of a list at its path: only a lock lists one, it
// names an item the site declares, it names no roll, and an item is one way
// through a lock once.
func (g *grammar) keyWay(at string, a ApproachSpec, index int, keyAllowed bool, seen map[string]int) {
	if !keyAllowed {
		g.fail(at+".key", "%s", errKeyOnALockOnly)

		return
	}
	for _, word := range []struct {
		key     string
		written bool
	}{{"ability", a.Ability != ""}, {"tool", a.Tool != ""}, {"dc", a.DC != 0}} {
		if word.written {
			g.fail(at+"."+word.key, "a key way has no `%s`: holding the key opens the door, with no roll", word.key)
		}
	}
	// A KEY IS A THING HELD (rpg-project#1492): a holdable prop of this site,
	// never a custom item, which is taken into the inventory.
	if holdable, placed := g.propIDs[a.Key]; !placed || !holdable {
		g.fail(at+".key", "%s", g.notAKey(a.Key))
	}
	if first, twice := seen[a.Key]; twice {
		g.fail(at+".key", "the key %q is already a way through this lock, at [%d]", a.Key, first)

		return
	}
	seen[a.Key] = index
}

// doorState validates the state half of an authored door — the keys a v2
// [DoorSpec] and a single-room [RoomDoorBinding] share, at whichever path the
// dialect names them by.
//
// WHAT IT DOES NOT ASK IS WHERE THE DOOR IS. A position on a wall and a
// footprint are the two geometries (encounter.DoorInput), and each dialect
// refuses its own in its own coordinates — the grammar owns no geometry for
// the reason it owns no cells.
func (g *grammar) doorState(path string, locked, concealed CheckSpec) {
	if locked != nil {
		g.approaches(path+".locked", errLockNoWayThrough, locked, true)
	}
	if concealed != nil {
		g.approaches(path+".concealed", errConcealedNoWayToFind, concealed, false)
	}
}

// doorOpenedNoFact is the refusal for an `opened` that does not say what the
// door teaches (rpg-project#569 R12) — the key missing, or written empty.
const doorOpenedNoFact = "opening this door teaches a fact, and this does not say which: " +
	"write the fact's id, like `fact: cells-opened`"

// doorOpened judges a door's `opened` (rpg-project#569 R12) in either
// dialect, at the door's own path: present means it names a fact. A fact id
// is declared by mention ([PredicateSpec.Fact]) — there is no id grammar
// beyond being written, the same rule `reveals: { fact }` and an answer row's
// `fact` keep — so the one refusal is a fact that is not there.
func (g *grammar) doorOpened(path string, opened *OpenedSpec) {
	if opened == nil {
		return
	}
	if opened.Fact == "" {
		g.fail(path+".opened.fact", "%s", doorOpenedNoFact)
	}
}

// placeTemper refuses a temperament this build does not ship. The decoder
// already refuses an unknown word inside a [TemperSpec]; a creature's own
// `temper` is a plain word in either dialect, so this is where it is checked.
func (g *grammar) placeTemper(path, temper string) {
	if temper == "" {
		return
	}
	if !encounter.ValidTemperWord(temper) {
		g.fail(path+".temper", "%q is not a temperament this build ships: they are %s",
			temper, strings.Join(encounter.TemperWords, ", "))
	}
}

// factionOrders validates every declared faction's inherited `on:` block — the
// same refusals a creature's own earns, at the layer above (design §1,
// layer 2), and at `factions[i]` in either dialect.
func (g *grammar) factionOrders() {
	for i, fa := range g.declaredFactions {
		g.placeOn(fmt.Sprintf("factions[%d]", i), fa.On)
		g.placeStates(fmt.Sprintf("factions[%d]", i), fa.States, fa.ID)
	}
}

// factionOptions validates every declared faction's lines ([FactionSpec.Options],
// rpg-project#718) by the one option grammar a creature's own lines get, at
// `factions[i].options[j]` in either dialect: ids unique WITHIN the faction,
// a check with a way through, a `requires` of a fact or a holding of one of
// props, and both verdicts' rows by the table's own grammar.
//
// A creature's lines, never a prop's: a faction's members are monsters, so a
// `flee` row is legal here exactly as it is on a binding.
func (g *grammar) factionOptions(props map[string]bool) {
	for i, fa := range g.declaredFactions {
		g.options(fmt.Sprintf("factions[%d]", i), fa.Options, props, false)
	}
}

// verdictKey reports whether a key is an option's verdict (`success`,
// `failure`), where a creature's time words are not legal. Every other key a
// row reaches here under is `time` or a key a state picks, and is time.
func verdictKey(key string) bool {
	return slices.Contains(encounter.OptionKeys, encounter.AnswerKey(key))
}

// knownTableKey reports whether a key is one the composition rolls.
func knownTableKey(key string) bool {
	for _, known := range encounter.TableKeys {
		if key == string(known) {
			return true
		}
	}

	return false
}

// tableKeyWords is every trigger key as a string, for a refusal that lists
// what there is.
func tableKeyWords() []string {
	out := make([]string, 0, len(encounter.TableKeys))
	for _, k := range encounter.TableKeys {
		out = append(out, string(k))
	}

	return out
}

// sortedKeys orders a map's keys so a file with two bad `on:` entries reports
// them in the same order every run — a validator whose defect list depends on
// Go's map iteration is one no transcript can compare (C8).
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)

	return out
}

// # What the room is for: the way out, the ending, and the binding
//
// The three root keys below are the last of the v2 root to reach the
// single-room dialect (rpg-project#488, slice 1), and they reach it as these
// functions rather than as a second spelling. `exits:`, `endings:` and
// `scenarios:` mean the same thing in both documents and are authored under
// the same paths, so every sentence an author reads about one is written
// here once. What a dialect keeps for itself is named at each function, and
// there is exactly one such thing: the frame an exit's cell is in.

// exitIDs is one document's ways out, indexed as they are read: every
// declared id to the position that declared it. It is also the universe a
// scenario binding may name an exit from.
type exitIDs map[string]int

// declare judges one authored way out's id and indexes it — the two things an
// exit must get right WHATEVER FRAME ITS CELL IS IN ([ExitSpec.ID],
// [RoomExit.ID]): it has an id, and no exit before it had that id. A binding
// that named an ambiguous exit would have no answer.
//
// THE CELL IS THE DIALECT'S OWN, and is deliberately not asked about here.
// v2 resolves an absolute [col,row] against the floor its regions painted;
// the single room puts axial {q, r} through the same standability its
// `partyStart` goes through (rpg-project#488 R2). One answer per frame, at
// the exit's own path, in words about what that frame has under the cell.
//
// Called from inside each dialect's own walk rather than over the whole list,
// so an author reads one exit's defects together instead of every id followed
// by every cell.
func (x exitIDs) declare(g *grammar, index int, id string) {
	p := fmt.Sprintf("exits[%d].id", index)
	switch prev, dup := x[id]; {
	case id == "":
		g.fail(p, "the exit has no id")
	case dup:
		g.fail(p, "exit %q is already declared at exits[%d]", id, prev)
	default:
		x[id] = index
	}
}

// endings judges the authored ways a run can end (rpg-project#375, R10): an
// id, no two alike, and a predicate that is one and can hold — "an ending
// nobody can reach" refused in the file's own path exactly as the run refuses
// it at construction ([encounter.ErrNoEnding]).
//
// NOTHING HERE IS A DIALECT'S OWN. An ending names no cell and needs no
// frame, so `endings:` is [EndingSpec] verbatim in either document and these
// are its refusals in both.
//
// RUN AFTER THE DISPOSITIONS, in both: a `{ stance }` is judged against the
// whole stance table, and a `{ down }` names a placement.
func (g *grammar) endings(endings []EndingSpec, exits exitIDs) {
	at := map[string]int{}
	for i, e := range endings {
		p := fmt.Sprintf("endings[%d]", i)
		switch prev, dup := at[e.ID]; {
		case e.ID == "":
			g.fail(p+".id", "the ending has no id")
		case dup:
			g.fail(p+".id", "ending %q is already declared at endings[%d]", e.ID, prev)
		default:
			at[e.ID] = i
		}
		if e.Outcome != "" && e.Outcome != string(encounter.ResultSuccess) && e.Outcome != string(encounter.ResultFailure) {
			g.fail(p+".outcome", "`outcome: %s`: an ending's outcome is success or failure", e.Outcome)
		}
		if e.When == nil {
			g.fail(p+".when", "the ending does not say when it fires — %s, or { left: <exit id> }", predicateForms)
			continue
		}
		left, leftAt := e.When, p+".when"
		if left.Form() == predicateNot && left.Not.Form() == predicateLeft {
			// `when: { not: { left: gate } }` (rpg-project#719): the last
			// one out by any other door — a leave ending like the bare one.
			left, leftAt = left.Not, leftAt+".not"
		}
		if left.Form() != predicateLeft {
			if e.If != nil {
				g.fail(p+".if", "only an ending that waits for the party to leave, `when: { left: <exit id> }`, has an `if`")
			}
			g.predicate(p+".when", e.When, nil)
			continue
		}
		// THE RUN ENDS AT THE DOOR (rpg-project#716): the last one out by a
		// declared exit, success or failure as the `if` says.
		if _, ok := exits[left.Left]; !ok {
			g.fail(leftAt+".left", "%q is not a way out this dungeon declares — add it under `exits:`", left.Left)
		} else if left != e.When && len(exits) == 1 {
			g.fail(leftAt+".left", "%q is the only way out, so nobody can leave by any other and nothing can fire this",
				left.Left)
		}
		if e.Outcome == "" {
			g.fail(p+".outcome", "an ending on leaving says what leaving means: `outcome: success` or `outcome: failure`")
		}
		if e.If != nil {
			g.endingIf(p+".if", e.If)
		}
	}
}

// endingIf judges a leave ending's `if`: a `{ down }` on a monster placed
// here, a `{ fact }`, or a `{ stance }` between two factions that exist. A
// state read when the party leaves, so a stance the pair holds from the start
// is a fine answer, unlike an `until` waiting for one.
func (g *grammar) endingIf(path string, p *PredicateSpec) {
	if p.Form() == predicateNot {
		// A STATE READ, NEGATED (rpg-project#719): any inner an `if` may
		// be, never another `not`.
		if p.Not.Form() == predicateNot {
			g.fail(path+".not", "%s", notOfNot)
			return
		}
		g.endingIf(path+".not", p.Not)
		return
	}
	switch form := p.Form(); form {
	case predicateDown, predicateFact:
		g.predicate(path, p, nil)
	case predicateStance:
		g.stanceShape(path+".stance", p.Stance)
	default:
		g.fail(path, "an ending's `if` is { down: <placement id> }, { fact: <id> } or "+
			"{ stance: { between: [a, b], is: hostile|neutral|allied } }, or { not: } one of them, "+
			"and `%s` is none of them", form)
	}
}

// scenarios judges the scenario bindings, and judges EXACTLY ONE THING about
// them: that every binding's value names something this document declares
// (design law C1, ruled 2026-09-01 — "the dungeon spec stores
// {scenario_id, bindings} as pure references").
//
// WHAT IS DELIBERATELY NOT CHECKED HERE, and where it is checked instead:
// whether the scenario id is one that exists, which keys it wants, which are
// required, and whether the thing a key names is the right KIND of thing — a
// prop where a prop is wanted, an exit where an exit is wanted, and holdable
// when the scenario is about carrying something out. Every one of those is a
// fact about a SCENARIO, and a scenario is content this package may not
// resolve. They are the scenario package's own refusals, made at its
// `New(cfg, compiled)` in form-filler words, where the author is looking at
// the form that asked the question.
//
// So the refusal here is about the FILE: a binding that names nothing is a
// dangling reference whatever scenario reads it, and this package is the one
// layer that can see the whole file at once.
//
// `names` IS THE DIALECT'S UNIVERSE, and it is the only thing that differs
// between the two. v2 places props and creatures in one `place:` list, so a
// placement id covers both; the single room places creatures under `monsters:`
// and declares its props under `propDeclarations`, so it offers the two
// separately. Exits and factions are named the same way in each.
//
// Enumeration is sorted by scenario id and then by field key, because a Go
// map range is not, and a refusal list whose order changes between runs is
// one nobody can diff (C8).
func (g *grammar) scenarios(scenarios map[string]map[string]string, names func(string) bool) {
	for _, id := range sortedKeys(scenarios) {
		bindings := scenarios[id]
		for _, k := range sortedKeys(bindings) {
			named := bindings[k]
			p := fmt.Sprintf("scenarios.%s.%s", id, k)
			switch {
			case named == "":
				g.fail(p, "scenario %q binds %s to nothing", id, k)
			case !names(named):
				g.fail(p, "scenario %q binds %s to %q, and nothing in this dungeon has that id", id, k, named)
			}
		}
	}
}

// placeActions validates the weapons an author armed a monster with
// (rpg-project#448, [PlaceSpec.Actions]).
//
// SHAPE AND VOCABULARY, NOT MEMBERSHIP. Each entry must be a well-formed
// `dnd5e:weapons:<id>` — which is as far as this module can see. The weapons
// catalog lives in the rulebook root, which this module does not import and
// is not about to start importing for a string check; the session resolves
// the id at spawn and refuses the file's boot when the catalog does not have
// it (design §5, "fail closed at author time, not turn time" — boot IS author
// time for a shipped file).
//
// A DUPLICATE IS ALLOWED AND MEANS SOMETHING. `[scimitar, scimitar]` lists
// the same weapon twice, which is a pointless loadout rather than a malformed
// one, and refusing it would be this compiler having an opinion about play.
func (g *grammar) placeActions(path string, actions []string) {
	g.placeActionAugment(path, "actions", actions)
}

// placeActionAugment applies the shared weapon-reference grammar to one
// authored action list, retaining its exact field path for a refusal.
func (g *grammar) placeActionAugment(path, key string, actions []string) {
	for j, ref := range actions {
		at := fmt.Sprintf("%s.%s[%d]", path, key, j)

		parsed, err := core.ParseString(ref)
		if err != nil {
			g.fail(at, "%q is not a ref: %v", ref, err)
			continue
		}
		if parsed.Module != moduleDND5e || parsed.Type != typeWeapons {
			g.fail(at, "%q is not a weapon: an action names a weapon as %s:%s:<id>",
				ref, moduleDND5e, typeWeapons)
		}
	}
}

// notAKey is the sentence a key way is refused with when it does not name a
// holdable prop (rpg-project#1492): what it named, and what the author can do.
func (g *grammar) notAKey(id string) string {
	var holdable []string
	for prop, can := range g.propIDs {
		if can {
			holdable = append(holdable, prop)
		}
	}
	sort.Strings(holdable)
	which := "the site binds no holdable prop"
	if len(holdable) > 0 {
		which = "the holdable props are " + strings.Join(holdable, ", ")
	}
	_, placed := g.propIDs[id]
	switch {
	case g.itemIDs[id]:
		return fmt.Sprintf("a key is a thing held, and %q is a custom item, which is taken into the inventory: "+
			"bind a placed prop holdable: true and name that (%s)", id, which)
	case placed:
		return fmt.Sprintf("a key is a thing held, and the prop %q is not holdable: "+
			"bind it holdable: true, or name a holdable prop (%s)", id, which)
	}

	return fmt.Sprintf("a key is a thing held, and no prop in this site has the id %q: "+
		"place a prop and bind it holdable: true (%s)", id, which)
}
