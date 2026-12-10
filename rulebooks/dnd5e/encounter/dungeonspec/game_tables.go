// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"
	"slices"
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
	Name string `yaml:"name" json:"name"`

	// Builtin names a game the toolkit ships, in place of a dice game written
	// here, and Gives the status of this site its failed drink gives. BOTH KEYS
	// AND EVERY WORD A BUILT-IN GAME IS NAMED BY ARE PLACEHOLDERS OF OURS
	// (rpg-project#1658), not the author's spelling
	// (ideas/base-game/spelling.md is open): they stand in so a contest can be
	// played before an author can write a game, and are removed then. With
	// Builtin, every dice key is refused by name; Gives must name a status this
	// site declares and counts as that status's use, so no line need give it.
	Builtin string `yaml:"builtin,omitempty" json:"builtin,omitempty"`
	Gives   string `yaml:"gives,omitempty" json:"gives,omitempty"`

	// THE WRITTEN GAME (rpg-project#1680, ruling 39): the keys an author writes
	// a game in. See written_game.go.
	Pieces           map[string]PieceSpec     `yaml:"pieces,omitempty" json:"pieces,omitempty"`
	Places           map[string]GamePlaceSpec `yaml:"places,omitempty" json:"places,omitempty"`
	EachPlayerStarts []GameStartSpec          `yaml:"eachPlayerStarts,omitempty" json:"eachPlayerStarts,omitempty"`
	Scores           map[string]ScoreSpec     `yaml:"scores,omitempty" json:"scores,omitempty"`
	Steps            []StepSpec               `yaml:"steps,omitempty" json:"steps,omitempty"`
	Moves            map[string]MoveSpec      `yaml:"moves,omitempty" json:"moves,omitempty"`
	On               []OnSpec                 `yaml:"on,omitempty" json:"on,omitempty"`
	Winner           *WinnerSpec              `yaml:"winner,omitempty" json:"winner,omitempty"`
	Tie              string                   `yaml:"tie,omitempty" json:"tie,omitempty"`
	ShowBeatSeconds  int                      `yaml:"showBeatSeconds,omitempty" json:"showBeatSeconds,omitempty"`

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

	// Ways is the retired `ways:` of a game: the KEY'S PRESENCE is refused by
	// name, empty or not ([waysAreRetired]), so a file never carries it. A node
	// is the one field that still knows a key written with no value.
	Ways yaml.Node `yaml:"ways,omitempty" json:"-"`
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
	ID    string `yaml:"id" json:"id"`
	Name  string `yaml:"name" json:"name"`
	Game  string `yaml:"game" json:"game"`
	Pay   string `yaml:"pay" json:"pay"`
	Stake string `yaml:"stake" json:"stake"`

	// Payout is how the table pays out: `pot`, the winners share the pot.
	Payout string         `yaml:"payout,omitempty" json:"payout,omitempty"`
	Seats  []GameSeatSpec `yaml:"seats" json:"seats"`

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

// CompiledGives is the status a built-in game's failed drink gives: the id and
// the site's block for it, canonical JSON in the author's words, carried unread.
// The host saves it with the run ([encounter.SetupInput.GameStatuses]) so the
// one walk that finds a row's status finds it. Placeholder, with the key that
// writes it ([GameSpec.Gives]).
type CompiledGives struct {
	ID     string          `json:"id"`
	Status json.RawMessage `json:"status"`
}

// CompiledGame is one authored game, as written: a dice game, or a built-in
// game by its word. A built-in game carries its word and the status it gives,
// and no dice. Builtin and Gives are placeholders of ours ([GameSpec.Builtin]).
type CompiledGame struct {
	// Builtin is the toolkit's game this one is, left out for a dice game.
	Builtin string `json:"builtin,omitempty"`
	// Gives is the status its failed drink gives, left out when it gives none.
	Gives *CompiledGives `json:"gives,omitempty"`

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

	// Written is the game as its author wrote it in keys, left out for a game
	// that writes none ([CompiledWrittenGame]).
	Written *CompiledWrittenGame `json:"written,omitempty"`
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

	// Payout is the table's `payout:`, left out when the table still writes `pay:`.
	Payout string `json:"payout,omitempty"`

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
		gameValues(id, s.Games[id], g.statusIDs, add)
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
		switch {
		case t.Payout != "" && t.Payout != "pot":
			add(p+".payout", fmt.Sprintf("%q is not how a table pays: write `payout: pot`, the winners share the pot", t.Payout))
		case t.Payout == "" && t.Pay != "pot":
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
func gameValues(id string, game GameSpec, statusIDs map[string]bool, add errSink) {
	p := "games." + id
	if game.Builtin != "" || game.Gives != "" {
		builtinValues(p, game, statusIDs, add)
		if game.Builtin != "" {
			if game.Ways.Kind != 0 {
				add(p+".ways", waysAreRetired)
			}
			if game.Name == "" {
				add(p+".name", "a game needs a name: the words a player sees")
			}

			return
		}
	}
	if game.Ways.Kind != 0 {
		add(p+".ways", waysAreRetired)
	}
	if game.Name == "" {
		add(p+".name", "a game needs a name: the words a player sees")
	}
	if game.isWritten() {
		return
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
	if game.RollBeatSeconds < 0 {
		add(p+".rollBeatSeconds", "rollBeatSeconds is how many seconds a roll stays under the cup, zero or more: write `rollBeatSeconds: 3`")
	}
}

// gameTablesOf compiles the authored tables, nil for none. Each table folds
// its named game in, so the engine holds no game name to look up, and each
// seat reads its member id off the minted placement it names: one place
// answers "which member is this placement" ([mintMemberIDs]).
//
// The slices are copied, [templatesOf]'s reason: a caller holding the compile
// cannot reach back into the spec.
func gameTablesOf(games map[string]GameSpec, tables []GameTableSpec, monsters []MonsterPlacement, statuses map[string]json.RawMessage) []CompiledGameTable {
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
				Cheats: compiledCheats(spec.Cheats), Builtin: spec.Builtin, Gives: gameGivesOf(spec.Gives, statuses),
				Written: writtenGameOf(spec, statuses),
			},
			Pay:     t.Pay,
			Payout:  t.Payout,
			Stake:   t.Stake,
			Seats:   seats,
			Cheats:  slices.Clone(t.Cheats),
			Sharing: t.Sharing,

			CaughtTopic: t.CaughtTopic,
		})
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

// builtinGames are the words `builtin:` takes. PLACEHOLDERS OF OURS
// (rpg-project#1658); the session pins that the toolkit knows each
// (tableplay.BuiltinGames), because this package imports no rulebook.
var builtinGames = []string{"drinking-contest", "liars-toast"}

// builtinValues judges `builtin:` and `gives:` of one game: a word the toolkit
// ships, no dice key beside it, and a status this site declares.
func builtinValues(p string, game GameSpec, statusIDs map[string]bool, add errSink) {
	if game.Builtin == "" {
		add(p+".gives", "`gives` is the status a built-in game gives: write it beside `builtin:`, or leave it out")

		return
	}
	if !slices.Contains(builtinGames, game.Builtin) {
		add(p+".builtin", fmt.Sprintf("%q is not a built-in game: the built-in games are %s", game.Builtin, strings.Join(builtinGames, ", ")))
	}
	beside := func(key string) {
		add(p+"."+key, fmt.Sprintf("`%s` is a dice game's key, and this game is `builtin: %s`: a built-in game brings its own rules", key, game.Builtin))
	}
	if game.Dice != 0 {
		beside("dice")
	}
	if game.Sides != 0 {
		beside("sides")
	}
	if game.KeepAtLeast != 0 {
		beside("keepAtLeast")
	}
	if len(game.FaceScores) != 0 {
		beside("faceScores")
	}
	if game.Wins != "" {
		beside("wins")
	}
	if len(game.Slots) != 0 {
		beside("slots")
	}
	if game.RollBeatSeconds != 0 {
		beside("rollBeatSeconds")
	}
	if len(game.Cheats) != 0 {
		beside("cheats")
	}
	if game.Gives != "" && !statusIDs[game.Gives] {
		add(p+".gives", fmt.Sprintf("%q is not a status of this site: %s", game.Gives, declaredStatusList(statusIDs)))
	}
}

// gameGivesOf is the status a built-in game gives, with the site's block for it, nil
// when it gives none. The block is copied, so a caller cannot reach the compile.
func gameGivesOf(id string, statuses map[string]json.RawMessage) *CompiledGives {
	if id == "" {
		return nil
	}

	return &CompiledGives{ID: id, Status: slices.Clone(statuses[id])}
}
