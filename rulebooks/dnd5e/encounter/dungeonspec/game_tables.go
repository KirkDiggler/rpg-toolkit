// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package dungeonspec

import (
	"fmt"
	"slices"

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
}

// GameTableSpec is one table a site declares under root `gameTables:`.
type GameTableSpec struct {
	ID    string         `yaml:"id" json:"id"`
	Name  string         `yaml:"name" json:"name"`
	Game  string         `yaml:"game" json:"game"`
	Pay   string         `yaml:"pay" json:"pay"`
	Stake string         `yaml:"stake" json:"stake"`
	Seats []GameSeatSpec `yaml:"seats" json:"seats"`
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
}

// CompiledGameTable is one authored table: a game, a stake, and the creatures seated at it.
type CompiledGameTable struct {
	ID    string              `json:"id"`
	Name  string              `json:"name"`
	Game  CompiledGame        `json:"game"`  // the named game, folded in: the engine holds no game name to look up
	Pay   string              `json:"pay"`   // "pot"
	Stake string              `json:"stake"` // coins as the author wrote them ("2 sp"); the host reads the unit
	Seats []CompiledTableSeat `json:"seats"`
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
			}
			if encounter.CoinsRefusal(seat.Purse) != "" {
				add(sp+".purse", `the purse is not an amount of coins: write an amount of coins, as "2 sp"`)
			}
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
			},
			Pay:   t.Pay,
			Stake: t.Stake,
			Seats: seats,
		})
	}

	return out
}
