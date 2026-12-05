// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
)

// GameSpec is one dice game a site declares under root `games:`, keyed by id.
//
// CARRIED UNREAD. What a face scores and which end of the scale wins are the
// rulebook's to read (design law C1); this package judges the shape of the
// numbers and nothing of what they mean.
type GameSpec struct {
	Name        string   `yaml:"name" json:"name"`
	Dice        int      `yaml:"dice" json:"dice"`
	Sides       int      `yaml:"sides" json:"sides"`
	KeepAtLeast int      `yaml:"keepAtLeast" json:"keepAtLeast"`
	FaceScores  []int    `yaml:"faceScores" json:"faceScores"`
	Wins        string   `yaml:"wins" json:"wins"`
	Slots       []string `yaml:"slots,omitempty" json:"slots,omitempty"`

	// RollBeatSeconds is how long a roll stays under the cup before it is
	// shown, in seconds, as the author writes it (rpg-project#1523). Carried
	// unread, like every number here; nothing is written for the author, and
	// left out it is zero.
	RollBeatSeconds int `yaml:"rollBeatSeconds,omitempty" json:"rollBeatSeconds,omitempty"`

	// Cheats are the ways a seat may cheat at this game, each by name. The
	// game defines them; a table lists which of them it allows
	// (rpg-project#1524). Carried; what a cheat does to a game is the
	// composition's.
	Cheats []CheatSpec `yaml:"cheats,omitempty" json:"cheats,omitempty"`

	// Ways are the ways of playing this game defines beside the built-in ones,
	// each under the author's own name (rpg-project#1562): a guard's `play:`
	// may name them. Carried; what a way keeps is the rulebook's.
	Ways map[string]WaySpec `yaml:"ways,omitempty" json:"ways,omitempty"`
}

// WaySpec is one way of playing a game defines: a keep rule, and exactly one
// of its two spellings. `keep` names a built-in rule (best-two, careful,
// reckless); `keepFaces` lists the author's own faces, and the guard keeps
// every die showing one of them. The casing follows this dialect's own
// (`keepAtLeast`, `faceScores`, `usesPerHand`).
type WaySpec struct {
	Keep      string `yaml:"keep,omitempty" json:"keep,omitempty"`
	KeepFaces []int  `yaml:"keepFaces,omitempty" json:"keepFaces,omitempty"`

	// Watch is when a guard playing this way watches the hand (rpg-project#1562,
	// part 2): `always`, or `{ potAtLeast: "4 sp" }`. Left out, the way never
	// watches.
	Watch *WatchSpec `yaml:"watch,omitempty" json:"watch,omitempty"`

	// Turn is whether a guard playing this way turns a die under his cup: the
	// one word `worst` turns his worst-scoring die to the best-scoring face.
	// Left out, the way never turns. It needs a game that defines a cheat of
	// kind `turn`; a TABLE that does not allow the cheat simply never lets
	// the guard turn, as it does not let a player.
	Turn string `yaml:"turn,omitempty" json:"turn,omitempty"`
}

// WatchSpec is when a way watches: the word `always`, or a mapping with the
// pot, in coins written as a stake is ("4 sp"). It reads itself by hand
// because the word and the mapping are two spellings of one key; each is the
// ONE way to write its thing, so the mapping takes only `potAtLeast`. An empty
// mapping, a word other than `always` and a pot that is not coins are carried
// to be refused at the way's own path ([wayWatchValues]).
type WatchSpec struct {
	Always     bool   `yaml:"-" json:"always,omitempty"`
	PotAtLeast string `yaml:"potAtLeast,omitempty" json:"potAtLeast,omitempty"`

	// Word is a bare word that was written in place of `always`, kept only so
	// the refusal can quote it.
	Word string `yaml:"-" json:"-"`
}

// UnmarshalYAML reads `watch: always` or `watch: { potAtLeast: "4 sp" }`.
func (w *WatchSpec) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		if value.Value == "always" {
			w.Always = true
		} else {
			w.Word = value.Value
		}

		return nil
	case yaml.MappingNode:
		for i := 0; i < len(value.Content); i += 2 {
			switch key := value.Content[i].Value; key {
			case "potAtLeast":
			default:
				return fmt.Errorf("line %d: field %s not found in type dungeonspec.WatchSpec", value.Content[i].Line, key)
			}
		}
		var obj struct {
			PotAtLeast string `yaml:"potAtLeast"`
		}
		if err := value.Decode(&obj); err != nil {
			return err
		}
		w.PotAtLeast = obj.PotAtLeast

		return nil
	}

	return fmt.Errorf("line %d: a watch is `always` or { potAtLeast: \"4 sp\" }", value.Line)
}

// CheatSpec is one cheat a game defines: its name, what it does, and the skill
// it rolls. Left out, the skill is Sleight of Hand.
type CheatSpec struct {
	Name  string `yaml:"name" json:"name"`
	Kind  string `yaml:"kind" json:"kind"`
	Skill string `yaml:"skill,omitempty" json:"skill,omitempty"`

	// UsesPerHand is the most times one seat may use this cheat in one hand
	// (rpg-project#1530). Zero or left out is no limit; the author writes the
	// number, and its unit is in the name. Carried; the rulebook enforces it.
	UsesPerHand int `yaml:"usesPerHand,omitempty" json:"usesPerHand,omitempty"`
}

// cheatKindTurn is the one thing a cheat does in v1: turn one die after it is
// rolled.
const cheatKindTurn = "turn"

// defaultCheatSkill is the skill a cheat rolls when the author names none.
const defaultCheatSkill = "sleight-of-hand"

// sharingOwn is the one word a table's `sharing:` takes; it is the party
// dial's own word ([encounter.SharingOwn]).
const sharingOwn = string(encounter.SharingOwn)

// skillKeys are the rulebook's skill ids, written out rather than imported:
// the rulebook's skills package is content, and this package does not import
// content for a string check (as [abilityKeys]).
var skillKeys = map[string]bool{
	"acrobatics": true, "animal-handling": true, "arcana": true, "athletics": true,
	"deception": true, "history": true, "insight": true, "intimidation": true,
	"investigation": true, "medicine": true, "nature": true, "perception": true,
	"performance": true, "persuasion": true, "religion": true, "sleight-of-hand": true,
	"stealth": true, "survival": true,
}

// GameTableSpec is one table a site declares under root `gameTables:`.
type GameTableSpec struct {
	ID    string         `yaml:"id" json:"id"`
	Name  string         `yaml:"name" json:"name"`
	Game  string         `yaml:"game" json:"game"`
	Pay   string         `yaml:"pay" json:"pay"`
	Stake string         `yaml:"stake" json:"stake"`
	Seats []GameSeatSpec `yaml:"seats" json:"seats"`

	// Cheats are the names of the game's cheats this table allows. Left out,
	// none is allowed (rpg-project#1524).
	Cheats []string `yaml:"cheats,omitempty" json:"cheats,omitempty"`

	// Sharing is empty, or "own": a seat's own learning, which a table keeps
	// out of the party's shared view (rpg-project#1524, ruling 14).
	Sharing string `yaml:"sharing,omitempty" json:"sharing,omitempty"`

	// CaughtTopic is the topic every seat whose score beat a cheat comes to
	// hold about the turner, by sight (rpg-project#1527). Left out, no note is
	// left. It counts as a topic the site gives, so `on: topic:<word>`
	// compiles. Carried; what anyone does with the note is the author's.
	CaughtTopic string `yaml:"caughtTopic,omitempty" json:"caughtTopic,omitempty"`
}

// GameSeatSpec is one creature seated at an authored table.
type GameSeatSpec struct {
	NPC   string `yaml:"npc" json:"npc"`
	Purse string `yaml:"purse" json:"purse"`
}

// CompiledGame is one authored dice game, as written.
type CompiledGame struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Dice        int      `json:"dice"`
	Sides       int      `json:"sides"`
	KeepAtLeast int      `json:"keepAtLeast"`
	FaceScores  []int    `json:"faceScores"`
	Wins        string   `json:"wins"` // "low" | "high"
	Slots       []string `json:"slots,omitempty"`

	// RollBeatSeconds is the author's beat, in seconds, left out when empty.
	RollBeatSeconds int `json:"rollBeatSeconds,omitempty"`

	// Cheats are the game's cheats, each with its skill filled in, left out
	// when the game defines none.
	Cheats []CompiledCheat `json:"cheats,omitempty"`

	// Ways are the game's authored ways of playing, by name, left out when it
	// defines none: the shape the session maps onto the rulebook's own.
	Ways map[string]CompiledWay `json:"ways,omitempty"`
}

// CompiledWay is one authored way: a built-in keep rule by name, or the faces
// to keep. Exactly one is set.
type CompiledWay struct {
	Keep      string `json:"keep,omitempty"`
	KeepFaces []int  `json:"keepFaces,omitempty"`

	// Watch is when the way watches, left out when it never does: the shape
	// that maps one to one onto the rulebook's own.
	Watch *CompiledWatch `json:"watch,omitempty"`

	// Turn is the word of how the way turns a die, left out when it never does.
	Turn string `json:"turn,omitempty"`
}

// CompiledWatch is when a way watches: every hand, or when the pot at the
// guard's decision is at least PotAtLeast, coins as the author wrote them
// ("4 sp"), as a table's stake is carried; the host reads the unit and turns
// it into copper at launch. Exactly one is set.
type CompiledWatch struct {
	Always     bool   `json:"always,omitempty"`
	PotAtLeast string `json:"potAtLeast,omitempty"`
}

// CompiledCheat is one cheat a game defines: a name, what it does (`turn`),
// and the skill it rolls, never empty.
type CompiledCheat struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Skill string `json:"skill"`

	// UsesPerHand is the cheat's limit per hand, left out when there is none.
	UsesPerHand int `json:"usesPerHand,omitempty"`
}

// CompiledGameTable is one authored table: a game, a stake, and the creatures seated at it.
type CompiledGameTable struct {
	ID    string              `json:"id"`
	Name  string              `json:"name"`
	Game  CompiledGame        `json:"game"`  // the named game, folded in: the engine holds no game name to look up
	Pay   string              `json:"pay"`   // "pot"
	Stake string              `json:"stake"` // coins as the author wrote them ("2 sp"); the host reads the unit
	Seats []CompiledTableSeat `json:"seats"`

	// Cheats are the names of the game's cheats this table allows, left out
	// when it allows none.
	Cheats []string `json:"cheats,omitempty"`

	// Sharing is "own" or left out.
	Sharing string `json:"sharing,omitempty"`

	// CaughtTopic is the table's caught topic, left out when none is written.
	CaughtTopic string `json:"caughtTopic,omitempty"`
}

// CompiledTableSeat is one creature seated at a compiled table.
type CompiledTableSeat struct {
	Member string `json:"member"` // the member id the placed creature joins the run with
	Purse  string `json:"purse"`  // coins as written
}

// gameTableValues judges the root `games:` and `gameTables:` of a site.
//
// RUN AFTER THE CAST IS INDEXED: a seat names a member, so the judge waits
// for the placements. Each defect is said once; a refusal that depends on a
// number being sane is skipped when that number is not.
func gameTableValues(s *SingleRoomSpec, g *grammar, add errSink) {
	for _, id := range sortedKeys(s.Games) {
		gameValues(id, s.Games[id], add)
	}

	tableAt := map[string]int{}
	type seatAt struct{ table, seat int }
	seated := map[string]seatAt{}
	seatedAt := map[string]string{}
	for i, t := range s.GameTables {
		p := fmt.Sprintf("gameTables[%d]", i)
		switch prev, dup := tableAt[t.ID]; {
		case t.ID == "":
			add(p+".id", "the table has no id")
		case dup:
			add(p+".id", fmt.Sprintf("table %q is already declared at gameTables[%d]", t.ID, prev))
		default:
			tableAt[t.ID] = i
		}
		if t.Name == "" {
			add(p+".name", "a table needs a name: the words a player sees")
		}
		if _, ok := s.Games[t.Game]; !ok {
			add(p+".game", fmt.Sprintf("%q is not a game this site declares — add it under `games:`", t.Game))
		}
		if t.Pay != "pot" {
			add(p+".pay", fmt.Sprintf("%q is not how a table pays: write `pay: pot`, the winners share the pot", t.Pay))
		}
		if encounter.CoinsRefusal(t.Stake) != "" {
			add(p+".stake", `the stake is not an amount of coins: write an amount of coins, as "2 sp"`)
		}
		tableCheatValues(p, t, s.Games[t.Game], add)
		if t.Sharing != "" && t.Sharing != sharingOwn {
			add(p+".sharing", fmt.Sprintf("%q is not how a table shares what a seat learns: write `sharing: own` to keep it with its seat, or leave it out", t.Sharing))
		}
		if len(t.Seats) == 0 {
			add(p+".seats", "a table seats at least one creature: write `seats:` with an `npc:` each")
		}
		for j, seat := range t.Seats {
			sp := fmt.Sprintf("%s.seats[%d]", p, j)
			if _, ok := g.members.indexOf(seat.NPC); !ok {
				add(sp+".npc", fmt.Sprintf("table %q seats %q, and no placement in this dungeon has that id", t.ID, seat.NPC))
			} else if prev, dup := seated[seat.NPC]; dup {
				add(sp+".npc", fmt.Sprintf("%q already sits at gameTables[%d].seats[%d]: a creature sits in one seat",
					seat.NPC, prev.table, prev.seat))
			} else {
				seated[seat.NPC] = seatAt{table: i, seat: j}
				seatedAt[seat.NPC] = t.Game
			}
			if encounter.CoinsRefusal(seat.Purse) != "" {
				add(sp+".purse", `the purse is not an amount of coins: write an amount of coins, as "2 sp"`)
			}
		}
	}
	seatedWayValues(s, g, seatedAt, add)
}

// tableCheatValues judges the cheats a table lists: each must be one its game
// defines. A game the table does not name is the table's own defect, said
// elsewhere, so nothing is said here for it.
func tableCheatValues(p string, t GameTableSpec, game GameSpec, add errSink) {
	defined := make(map[string]bool, len(game.Cheats))
	for _, c := range game.Cheats {
		defined[c.Name] = true
	}
	for i, name := range t.Cheats {
		if !defined[name] {
			add(fmt.Sprintf("%s.cheats[%d]", p, i), fmt.Sprintf("table %q allows %q, and game %q defines no cheat of that name", t.ID, name, t.Game))
		}
	}
}

// gameValues judges one authored game's numbers.
func gameValues(id string, game GameSpec, add errSink) {
	p := "games." + id
	if game.Name == "" {
		add(p+".name", "a game needs a name: the words a player sees")
	}
	if game.Dice < 1 {
		add(p+".dice", "a game rolls at least one die: write `dice: 5`")
	}
	if game.Sides < 2 {
		add(p+".sides", "a die has at least two sides: write `sides: 6`")
	}
	if game.Dice >= 1 && (game.KeepAtLeast < 1 || game.KeepAtLeast > game.Dice) {
		add(p+".keepAtLeast", fmt.Sprintf("keepAtLeast is how many dice a seat keeps from each roll, from 1 to the game's %d dice", game.Dice))
	}
	if game.Sides >= 2 && len(game.FaceScores) != game.Sides {
		add(p+".faceScores", fmt.Sprintf("faceScores gives one score to each side, face 1 first: %d sides, %d scores", game.Sides, len(game.FaceScores)))
	}
	if game.Wins != "low" && game.Wins != "high" {
		add(p+".wins", fmt.Sprintf("%q is not how a game is won: write `wins: low` or `wins: high`", game.Wins))
	}
	if game.Dice >= 1 && len(game.Slots) != 0 && len(game.Slots) != game.Dice {
		add(p+".slots", fmt.Sprintf("slots names one word for each die: %d dice, %d slots", game.Dice, len(game.Slots)))
	}
	seenCheat := map[string]int{}
	for i, c := range game.Cheats {
		cp := fmt.Sprintf("%s.cheats[%d]", p, i)
		switch prev, dup := seenCheat[c.Name]; {
		case c.Name == "":
			add(cp+".name", "a cheat needs a name: the words the table lists it by")
		case dup:
			add(cp+".name", fmt.Sprintf("cheat %q is already defined at %s.cheats[%d]", c.Name, p, prev))
		default:
			seenCheat[c.Name] = i
		}
		if c.Kind != cheatKindTurn {
			add(cp+".kind", fmt.Sprintf("%q is not what a cheat does: write `kind: turn`, turn one die after it is rolled", c.Kind))
		}
		if c.UsesPerHand < 0 {
			add(cp+".usesPerHand", "usesPerHand is the most times a seat may use this cheat in one hand, zero or more; zero or left out is no limit: write `usesPerHand: 2`")
		}
		if c.Skill != "" && !skillKeys[c.Skill] {
			add(cp+".skill", fmt.Sprintf("%q is not a skill: a cheat rolls one of the rulebook's skills, like sleight-of-hand", c.Skill))
		}
	}
	wayValues(p, game, add)
	if game.RollBeatSeconds < 0 {
		add(p+".rollBeatSeconds", "rollBeatSeconds is how many seconds a roll stays under the cup, zero or more: write `rollBeatSeconds: 3`")
	}
}

// wayValues judges the ways one game defines: a name that is blank or a
// built-in's, a rule that is neither or both, a rule that is not a built-in,
// and faces that are empty, repeated or not faces of the game's die.
func wayValues(p string, game GameSpec, add errSink) {
	for _, name := range sortedKeys(game.Ways) {
		w := game.Ways[name]
		wp := p + ".ways." + name
		if name != "" {
			wayWatchValues(wp, name, w.Watch, add)
			wayTurnValues(wp, name, strings.TrimPrefix(p, "games."), game, w.Turn, add)
		}
		switch {
		case name == "":
			add(p+".ways", "a way needs a name: the word a guard's `play:` names it by")
			continue
		case slices.Contains(BuiltInWays, name):
			add(wp, fmt.Sprintf("%q is a built-in way and exists without a definition: give your way a name of its own", name))
			continue
		case w.Keep != "" && w.KeepFaces != nil:
			add(wp, fmt.Sprintf("way %q names both `keep` and `keepFaces`: write one", name))
			continue
		case w.Keep == "" && w.KeepFaces == nil:
			add(wp, fmt.Sprintf("way %q keeps nothing: write `keep:` (one of %s) or `keepFaces:`", name, strings.Join(BuiltInWays, ", ")))
			continue
		case w.Keep != "" && !slices.Contains(BuiltInWays, w.Keep):
			add(wp+".keep", fmt.Sprintf("%q is not a keep rule: they are %s", w.Keep, strings.Join(BuiltInWays, ", ")))
			continue
		case w.KeepFaces != nil && len(w.KeepFaces) == 0:
			add(wp+".keepFaces", fmt.Sprintf("way %q lists no faces: list at least one, or write `keep:`", name))
			continue
		}
		for i, face := range w.KeepFaces {
			switch {
			case game.Sides >= 2 && (face < 1 || face > game.Sides):
				add(fmt.Sprintf("%s.keepFaces[%d]", wp, i), fmt.Sprintf("%d is not a face of the die: they are 1 to %d", face, game.Sides))
			case slices.Contains(w.KeepFaces[:i], face):
				add(fmt.Sprintf("%s.keepFaces[%d]", wp, i), fmt.Sprintf("face %d is listed twice", face))
			}
		}
	}
}

// WayTurnWords are the words a way's `turn` may be: the one way there is to
// turn a die. The refusal lists them from here.
var WayTurnWords = []string{"worst"}

// wayTurnValues judges one way's turn: a word there is, on a game that defines
// a cheat to turn with. A table that does not allow the cheat is not judged
// here: that guard never turns, the table's choice, as it is for a player.
func wayTurnValues(wp, name, gameID string, game GameSpec, turn string, add errSink) {
	switch {
	case turn == "":
	case !slices.Contains(WayTurnWords, turn):
		add(wp+".turn", fmt.Sprintf("way %q turns %q, which is not a way to turn: they are %s", name, turn, strings.Join(WayTurnWords, ", ")))
	case !slices.ContainsFunc(game.Cheats, func(c CheatSpec) bool { return c.Kind == cheatKindTurn }):
		add(wp+".turn", fmt.Sprintf("way %q turns a die, and game %q defines no cheat of kind %q to turn with: add one under the game's `cheats:`", name, gameID, cheatKindTurn))
	}
}

// wayWatchValues judges one way's watch: the way watches in one form or none.
// The reasons are the rulebook's own, in the file's words.
func wayWatchValues(wp, name string, w *WatchSpec, add errSink) {
	switch {
	case w == nil:
	case w.Word != "":
		add(wp+".watch", fmt.Sprintf("%q is not a way of watching: write `watch: always` or `watch: { potAtLeast: \"4 sp\" }`", w.Word))
	case w.Always:
	case w.PotAtLeast == "":
		add(wp+".watch", fmt.Sprintf("way %q has a watch that says nothing: write `watch: always` or `watch: { potAtLeast: \"4 sp\" }`", name))
	default:
		if encounter.CoinsRefusal(w.PotAtLeast) != "" {
			add(wp+".watch.potAtLeast", `the pot is not an amount of coins: write an amount of coins, as "4 sp"`)
		}
	}
}

// compiledWatch is the watch as written, nil for none.
func compiledWatch(w *WatchSpec) *CompiledWatch {
	if w == nil {
		return nil
	}
	if w.Always {
		return &CompiledWatch{Always: true}
	}

	return &CompiledWatch{PotAtLeast: strings.TrimSpace(w.PotAtLeast)}
}

// gameWayNames is every way name any game of the site defines, sorted: what a
// shared table's `play:` may name before a creature's own game is known.
func gameWayNames(games map[string]GameSpec) []string {
	seen := map[string]bool{}
	for _, game := range games {
		for name := range game.Ways {
			seen[name] = true
		}
	}

	return sortedKeys(seen)
}

// playWordsOf is every `play:` a creature's tables name, with where it is
// written: the rows of the `table` key of each definition its bindings use,
// groups and bundle rows included.
func playWordsOf(s *SingleRoomSpec, member string) []playWord {
	// A creature with NO binding entry is judged too: its zero binding has no
	// faction, [sideOf] reads that as monsters, and the compiler binds the
	// monsters faction's behaviors to it.
	// THE BEHAVIORS THE COMPILER WILL GIVE THE CREATURE, not only the ones its
	// binding lists: a binding with none gets its faction's, resolved by the
	// one function [roomBehaviorInput] binds from (rpg-project#1562).
	uses := behaviorSourceOf(s, member).Uses
	if uses == nil {
		return nil
	}
	var out []playWord
	for _, use := range *uses {
		def, ok := s.BehaviorDefinitions[use.Use]
		if !ok {
			continue
		}
		var walk func(path string, rows []AnswerSpec)
		walk = func(path string, rows []AnswerSpec) {
			for i, row := range rows {
				rp := fmt.Sprintf("%s[%d]", path, i)
				if row.Play != nil {
					out = append(out, playWord{path: rp + ".play", word: strings.TrimSpace(*row.Play)})
				}
				walk(rp+".rows", row.Rows)
			}
		}
		walk("behaviorDefinitions."+use.Use+".table.table", def.table["table"])
		// EVERY LIST A STATE NAMES for the table's ask is a list his `play:` rows
		// live in, each judged against the game he sits at as the table's is.
		for _, sp := range statePlaysOf(def) {
			walk("behaviorDefinitions."+use.Use+".table."+sp.list, def.table[sp.list])
		}
	}

	return out
}

type playWord struct{ path, word string }

// seatedWayValues judges every creature's `play:` words against the game it
// sits at. A creature sits in at most one seat (refused above), so it has at
// most one game: it may name a built-in or a way that game defines. A
// creature seated nowhere may name only built-ins. A shared definition used
// by creatures at different games is judged once per creature, each against
// its own.
func seatedWayValues(s *SingleRoomSpec, g *grammar, seatedAt map[string]string, add errSink) {
	for _, m := range g.members.all {
		words := playWordsOf(s, m.id)
		if len(words) == 0 {
			continue
		}
		allowed := slices.Clone(BuiltInWays)
		where := fmt.Sprintf("creature %q, which sits at no table, so it may name only the built-in ways", m.id)
		if gameID, seated := seatedAt[m.id]; seated {
			allowed = append(allowed, sortedKeys(s.Games[gameID].Ways)...)
			where = fmt.Sprintf("creature %q, which sits at a table of game %q", m.id, gameID)
		}
		sort.Strings(allowed)
		for _, w := range words {
			if w.word != "" && !slices.Contains(allowed, w.word) {
				add(w.path, fmt.Sprintf("%q is not a way for %s: they are %s", w.word, where, strings.Join(allowed, ", ")))
			}
		}
	}
}

// gameTablesOf compiles the authored tables, nil for none. Each table folds
// its named game in, so the engine holds no game name to look up, and each
// seat reads its member id off the minted placement it names: one place
// answers "which member is this placement" ([mintMemberIDs]).
//
// The slices are copied, [templatesOf]'s reason: a caller holding the compile
// cannot reach back into the spec.
func gameTablesOf(games map[string]GameSpec, tables []GameTableSpec, monsters []MonsterPlacement) []CompiledGameTable {
	if len(tables) == 0 {
		return nil
	}
	memberOf := make(map[string]string, len(monsters))
	for _, m := range monsters {
		if m.ID != "" {
			memberOf[m.ID] = m.MemberID
		}
	}
	out := make([]CompiledGameTable, 0, len(tables))
	for _, t := range tables {
		spec := games[t.Game]
		seats := make([]CompiledTableSeat, 0, len(t.Seats))
		for _, seat := range t.Seats {
			seats = append(seats, CompiledTableSeat{Member: memberOf[seat.NPC], Purse: seat.Purse})
		}
		out = append(out, CompiledGameTable{
			ID:   t.ID,
			Name: t.Name,
			Game: CompiledGame{
				ID: t.Game, Name: spec.Name, Dice: spec.Dice, Sides: spec.Sides,
				KeepAtLeast: spec.KeepAtLeast, FaceScores: slices.Clone(spec.FaceScores),
				Wins: spec.Wins, Slots: slices.Clone(spec.Slots), RollBeatSeconds: spec.RollBeatSeconds,
				Cheats: compiledCheats(spec.Cheats), Ways: compiledWays(spec.Ways),
			},
			Pay:     t.Pay,
			Stake:   t.Stake,
			Seats:   seats,
			Cheats:  slices.Clone(t.Cheats),
			Sharing: t.Sharing,

			CaughtTopic: t.CaughtTopic,
		})
	}

	return out
}

// compiledWays copies a game's ways, nil for none.
func compiledWays(ways map[string]WaySpec) map[string]CompiledWay {
	if len(ways) == 0 {
		return nil
	}
	out := make(map[string]CompiledWay, len(ways))
	for name, w := range ways {
		out[name] = CompiledWay{Keep: w.Keep, KeepFaces: slices.Clone(w.KeepFaces), Watch: compiledWatch(w.Watch), Turn: w.Turn}
	}

	return out
}

// compiledCheats copies a game's cheats, each with its skill filled in, nil
// for none.
func compiledCheats(cheats []CheatSpec) []CompiledCheat {
	if len(cheats) == 0 {
		return nil
	}
	out := make([]CompiledCheat, 0, len(cheats))
	for _, c := range cheats {
		skill := c.Skill
		if skill == "" {
			skill = defaultCheatSkill
		}
		out = append(out, CompiledCheat{Name: c.Name, Kind: c.Kind, Skill: skill, UsesPerHand: c.UsesPerHand})
	}

	return out
}
