// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monstertraits"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// THE ONE LOADER OF A SHEET FOR PLAY. Every read of a live character or
// monster this package makes in play goes through playCharacter,
// playMonster, playMonsterRecord or playMonsterData, and each hands the
// sheet the verb's game
// ([character.Character.ReadStatusesIn], [monster.Monster.ReadStatusesIn],
// [monster.Data.ReadStatusesIn]), so the sheet answers what it cannot do,
// its slots, its capacity and its maximum hit points from its statuses over
// the game this session plays, never over a game it was not given. The game
// is the verb's (nil while statuses are not live, [Manager.statusesGame]),
// and the sheet carries it at runtime only: it is never saved.
//
// TestPlayLoadsGoThroughTheOneLoader holds the package to it: a direct load
// anywhere else in the package is a failing test, outside the reads that are
// not play (a level-up, the next level's preview, a concealment's check of
// the record).

// playCharacter loads data as a live character reading its statuses over
// game. Errors: those of [character.Load].
func playCharacter(ctx context.Context, data *character.Data, game *status.Game) (*character.Character, error) {
	sheet, err := character.Load(ctx, data)
	if err != nil {
		return nil, err
	}
	sheet.ReadStatusesIn(game)
	return sheet, nil
}

// loadMonsterForSheet is the monster load [playMonster] makes, held in a
// variable so a test can count the loads a verb pays
// (MonsterSheetLoadsForTest). It reconstitutes the record with its carried
// conditions prepared on it, bus-free ([monstertraits.LoadMonster]).
var loadMonsterForSheet = monstertraits.LoadMonster

// playMonster loads data as a live monster, its carried conditions
// prepared, reading its statuses over game. Errors: those of
// [monstertraits.LoadMonster].
func playMonster(ctx context.Context, data *monster.Data, game *status.Game) (*monster.Monster, error) {
	sheet, err := loadMonsterForSheet(ctx, data)
	if err != nil {
		return nil, err
	}
	sheet.ReadStatusesIn(game)
	return sheet, nil
}

// playMonsterRecord loads data as a live monster as [monster.Load] does, its
// carried conditions not prepared (a read that wants only the stat block's
// own numbers), reading its statuses over game. Errors: those of
// [monster.Load].
func playMonsterRecord(ctx context.Context, data *monster.Data, game *status.Game) (*monster.Monster, error) {
	sheet, err := monster.Load(ctx, data)
	if err != nil {
		return nil, err
	}
	sheet.ReadStatusesIn(game)
	return sheet, nil
}

// playMonsterData is a saved monster sheet read in play without a load (its
// slots, its capacity, its abilities): a copy of data reading its statuses
// over game. data itself is not changed.
func playMonsterData(data *monster.Data, game *status.Game) *monster.Data {
	sheet := *data
	sheet.ReadStatusesIn(game)
	return &sheet
}

// playCharacter is [playCharacter] over the verb's own game
// ([writeScope.game]). Errors: the game's, then those of [character.Load].
func (s *writeScope) playCharacter(ctx context.Context, data *character.Data) (*character.Character, error) {
	game, err := s.game()
	if err != nil {
		return nil, err
	}
	return playCharacter(ctx, data, game)
}
