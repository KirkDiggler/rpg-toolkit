// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"encoding/json"
	"fmt"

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

	// Builtin and Gives are the two words of the placeholder that stood in until a
	// game could be written (rpg-project#1658): refused by name, saying to write
	// the game ([retiredGameWords]).
	Builtin yaml.Node `yaml:"builtin,omitempty" json:"-"`
	Gives   yaml.Node `yaml:"gives,omitempty" json:"-"`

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

	// Words are the game's own names for the table's things, by thing: the pot, the
	// hand, the button and the turn (rpg-project#1716). Carried as written.
	Words map[string]WordForms `yaml:"words,omitempty" json:"words,omitempty"`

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
	// Stake is what each player pays to open a hand, coins as written, and
	// Payout is how the table pays out: `pot`, the winners share the pot. Each is
	// read as a node so a key that is PRESENT is known even when its value is
	// empty: a table whose game names no pot refuses either key, whatever it holds.
	Stake  yaml.Node      `yaml:"stake,omitempty" json:"-"`
	Payout yaml.Node      `yaml:"payout,omitempty" json:"-"`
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

// written is a scalar key's text: empty for a key written with no value or null.
func written(n yaml.Node) string {
	if n.Kind != yaml.ScalarNode || n.ShortTag() == "!!null" {
		return ""
	}

	return n.Value
}

// GameSeatSpec is one creature seated at an authored table.
type GameSeatSpec struct {
	NPC   string `yaml:"npc" json:"npc"`
	Purse string `yaml:"purse" json:"purse"`
}

// CompiledGame is one authored game, as written, in keys ([CompiledWrittenGame]).
type CompiledGame struct {
	ID   string `json:"id"`
	Name string `json:"name"`

	// Written is the game as its author wrote it, in keys.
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
		// A table whose game names no pot (no `open` step, no `settle` step)
		// charges no stake, pays nothing out and needs no guard.
		game, known := s.Games[t.Game]
		potless := known && !namesPot(game.Steps)
		if potless {
			if t.Payout.Kind != 0 {
				add(p+".payout", fmt.Sprintf("game %q names no pot (it has no `open` step and no `settle` step), so nothing is paid out: leave `payout:` out", t.Game))
			}
			if t.Stake.Kind != 0 {
				add(p+".stake", fmt.Sprintf("game %q names no pot (it has no `open` step and no `settle` step), so no stake is charged: leave `stake:` out", t.Game))
			}
		} else {
			if t.Pay.Kind == 0 && written(t.Payout) != "pot" {
				add(p+".payout", fmt.Sprintf("%q is not how a table pays: write `payout: pot`, the winners share the pot", written(t.Payout)))
			}
			if encounter.CoinsRefusal(written(t.Stake)) != "" {
				add(p+".stake", `the stake is not an amount of coins: write an amount of coins, as "2 sp"`)
			}
		}
		if t.Sharing != "" && t.Sharing != sharingOwn {
			add(p+".sharing", fmt.Sprintf("%q is not how a table shares what a seat learns: write `sharing: own` to keep it with its seat, or leave it out", t.Sharing))
		}
		if len(t.Seats) == 0 && !potless {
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
	writtenGameValues(p, game, statusIDs, add)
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
				ID: t.Game, Name: spec.Name, Written: writtenGameOf(spec, statuses),
			},
			Payout:  written(t.Payout),
			Stake:   written(t.Stake),
			Seats:   seats,
			Sharing: t.Sharing,

			CaughtTopic: t.CaughtTopic,
		})
	}

	return out
}
