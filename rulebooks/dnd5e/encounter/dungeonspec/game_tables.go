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

// GameSpec is one game a site declares under root `games:`, keyed by id.
//
// CARRIED UNREAD. What a face is worth and which end of the scale wins are the
// rulebook's to read; this package judges the shape of what is written and
// what agrees with what, and nothing of what it means (written_game.go).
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

	// THE OLD WORDS (rpg-project#1680): a game is written in keys only, so each
	// of these is read as a bare node whose PRESENCE is refused by name, empty or
	// not ([retiredGameWords]); a file never carries one. A node is the one field
	// that still knows a key written with no value.
	Dice            yaml.Node `yaml:"dice,omitempty" json:"-"`
	Sides           yaml.Node `yaml:"sides,omitempty" json:"-"`
	KeepAtLeast     yaml.Node `yaml:"keepAtLeast,omitempty" json:"-"`
	FaceScores      yaml.Node `yaml:"faceScores,omitempty" json:"-"`
	Wins            yaml.Node `yaml:"wins,omitempty" json:"-"`
	Slots           yaml.Node `yaml:"slots,omitempty" json:"-"`
	RollBeatSeconds yaml.Node `yaml:"rollBeatSeconds,omitempty" json:"-"`
	Cheats          yaml.Node `yaml:"cheats,omitempty" json:"-"`

	// Ways is the retired `ways:` of a game: the KEY'S PRESENCE is refused by
	// name, empty or not ([waysAreRetired]), so a file never carries it. A node
	// is the one field that still knows a key written with no value.
	Ways yaml.Node `yaml:"ways,omitempty" json:"-"`
}

// sharingOwn is the one word a table's `sharing:` takes; it is the party
// dial's own word ([encounter.SharingOwn]).
const sharingOwn = string(encounter.SharingOwn)

// GameTableSpec is one table a site declares under root `gameTables:`.
type GameTableSpec struct {
	ID    string `yaml:"id" json:"id"`
	Name  string `yaml:"name" json:"name"`
	Game  string `yaml:"game" json:"game"`
	Stake string `yaml:"stake" json:"stake"`

	// Payout is how the table pays out: `pot`, the winners share the pot.
	Payout string         `yaml:"payout" json:"payout"`
	Seats  []GameSeatSpec `yaml:"seats" json:"seats"`

	// Pay and Cheats are the old words of a table, refused by name when
	// present ([retiredTableWords]): `pay` is now `payout`, and a table plays its
	// game as written, with no list of cheats it allows (rpg-project#1680).
	Pay    yaml.Node `yaml:"pay,omitempty" json:"-"`
	Cheats yaml.Node `yaml:"cheats,omitempty" json:"-"`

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

// CompiledGame is one authored game, as written: a game in keys
// ([CompiledWrittenGame]), or a built-in game by its word. A built-in game
// carries its word and the status it gives, and nothing written. Builtin and
// Gives are placeholders of ours ([GameSpec.Builtin]).
type CompiledGame struct {
	// Builtin is the toolkit's game this one is, left out for a written game.
	Builtin string `json:"builtin,omitempty"`
	// Gives is the status its failed drink gives, left out when it gives none.
	Gives *CompiledGives `json:"gives,omitempty"`

	ID   string `json:"id"`
	Name string `json:"name"`

	// Written is the game as its author wrote it, in keys, left out for a
	// built-in game.
	Written *CompiledWrittenGame `json:"written,omitempty"`
}

// CompiledGameTable is one authored table: a game, a stake, and the creatures seated at it.
type CompiledGameTable struct {
	ID     string              `json:"id"`
	Name   string              `json:"name"`
	Game   CompiledGame        `json:"game"`   // the named game, folded in: the engine holds no game name to look up
	Payout string              `json:"payout"` // "pot"
	Stake  string              `json:"stake"`  // coins as the author wrote them ("2 sp"); the host reads the unit
	Seats  []CompiledTableSeat `json:"seats"`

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
		retiredTableWords(p, t, add)
		if t.Pay.Kind == 0 && t.Payout != "pot" {
			add(p+".payout", fmt.Sprintf("%q is not how a table pays: write `payout: pot`, the winners share the pot", t.Payout))
		}
		if encounter.CoinsRefusal(t.Stake) != "" {
			add(p+".stake", `the stake is not an amount of coins: write an amount of coins, as "2 sp"`)
		}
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

// gameValues judges one authored game.
func gameValues(id string, game GameSpec, statusIDs map[string]bool, add errSink) {
	p := "games." + id
	retiredGameWords(p, game, add)
	if game.Ways.Kind != 0 {
		add(p+".ways", waysAreRetired)
	}
	if game.Name == "" {
		add(p+".name", "a game needs a name: the words a player sees")
	}
	if game.Builtin != "" || game.Gives != "" {
		builtinValues(p, game, statusIDs, add)
	}
	if game.Builtin == "" {
		writtenGameValues(p, game, statusIDs, add)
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
				ID: t.Game, Name: spec.Name, Builtin: spec.Builtin,
				Gives: gameGivesOf(spec.Gives, statuses), Written: writtenGameOf(spec, statuses),
			},
			Payout:  t.Payout,
			Stake:   t.Stake,
			Seats:   seats,
			Sharing: t.Sharing,

			CaughtTopic: t.CaughtTopic,
		})
	}

	return out
}

// builtinGames are the words `builtin:` takes. PLACEHOLDERS OF OURS
// (rpg-project#1658); the session pins that the toolkit knows each
// (tableplay.BuiltinGames), because this package imports no rulebook.
var builtinGames = []string{"drinking-contest", "liars-toast"}

// builtinValues judges `builtin:` and `gives:` of one game: a word the toolkit
// ships, no written key beside it, and a status this site declares.
func builtinValues(p string, game GameSpec, statusIDs map[string]bool, add errSink) {
	if game.Builtin == "" {
		add(p+".gives", "`gives` is the status a built-in game gives: write it beside `builtin:`, or leave it out")

		return
	}
	if !slices.Contains(builtinGames, game.Builtin) {
		add(p+".builtin", fmt.Sprintf("%q is not a built-in game: the built-in games are %s", game.Builtin, strings.Join(builtinGames, ", ")))
	}
	for _, key := range writtenKeysOf(game) {
		add(p+"."+key, fmt.Sprintf("`%s` is a written game's key, and this game is `builtin: %s`: a built-in game brings its own rules", key, game.Builtin))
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
