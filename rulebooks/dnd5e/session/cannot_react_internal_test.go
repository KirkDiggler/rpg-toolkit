// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// TestAReactionAHolderCannotTakeGreysWithWhatTakesIt: a turned creature
// keeps its reaction on the sheet, but the rulebook's turned takes reacting
// (resolution refuses the price with ErrCannotReact, rpg-toolkit#3311). A
// reaction's row is greyed with the hold's name, "greyed with a note", never
// as "action cannot be paid for". A price spending no reaction is not
// greyed for it.
func TestAReactionAHolderCannotTakeGreysWithWhatTakesIt(t *testing.T) {
	record := dwarfRecordForReact("alice")
	record.Statuses = append(record.Statuses, status.Data{ID: "turned", With: map[string]any{status.GiverHole: "cleric"}})
	game := status.RulebookGame()
	sheet, err := character.Load(context.Background(), record)
	require.NoError(t, err)
	require.Equal(t, 1, sheet.SlotsLeft(coreCombat.ActionReaction), "precondition: the reaction is still on the sheet")

	why := shortfallForPay(sheet, &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1}}, game)
	require.Equal(t, ShortfallHeld, why.Reason)
	require.Equal(t, "You are Turned; you cannot react.", why.Text)

	short := shortfallForPay(sheet, &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionBonus: 2}}, game)
	require.NotEqual(t, ShortfallHeld, short.Reason, "a price with no reaction is short of its own slot")
}

// dwarfRecordForReact is a level-1 fighter with a turn's economy.
func dwarfRecordForReact(id string) *character.Data {
	record := dwarfCharacterRecord(id, 10)
	record.ActionEconomy = &character.ActionEconomyData{ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1}
	return record
}
