// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func TestCannotActMakesTheSavedMonsterLedgerRefuseAnAction(t *testing.T) {
	sheet := &Data{ID: "guard"}
	ledger := &sheetLedger{sheet: sheet}
	price := &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
	require.True(t, combat.CanPay(ledger, price), "the saved sheet can pay before holding the status")
	holdCannotAct(t, sheet)
	require.False(t, combat.CanPay(ledger, price), "the saved sheet cannot pay while held")
	require.Nil(t, sheet.Economy, "reading the offer did not create an account")
}

func TestCannotActMakesTheSavedMonsterLedgerRefuseABankedStrike(t *testing.T) {
	sheet := &Data{ID: "guard", Economy: combat.NewActionEconomy()}
	attack := &combat.SpendProfile{
		Slots:  map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1},
		Grants: map[combat.CapacityType]int{combat.CapacityAttack: 1},
	}
	require.NoError(t, combat.Pay(sheet.Economy, attack))
	ledger := &sheetLedger{sheet: sheet}
	strike := &combat.SpendProfile{Capacity: map[combat.CapacityType]int{combat.CapacityAttack: 1}}
	require.True(t, combat.CanPay(ledger, strike), "the saved sheet can pay the strike before holding the status")
	holdCannotAct(t, sheet)
	require.False(t, combat.CanPay(ledger, strike), "the saved sheet cannot offer the banked strike while held")
}

// holdCannotAct gives the saved sheet a site's status that says it cannot
// act, read over that site's game.
func holdCannotAct(t *testing.T, sheet *Data) {
	t.Helper()
	game, err := status.RulebookGame().WithWorld(map[string]json.RawMessage{
		"only-act": json.RawMessage(`{"name":"Only act","changes":[{"cannot":["act"]}],"maintenance":[{"ends_on":"rest"}],"again":"refused"}`),
	})
	require.NoError(t, err)
	given, err := game.Give(&status.GiveInput{ID: "only-act", With: map[string]any{status.GiverHole: "test-ring"}})
	require.NoError(t, err)
	given.Status.Link = "hold-act"
	held, err := status.ToData(given.Status)
	require.NoError(t, err)
	sheet.Statuses = append(sheet.Statuses, held)
	sheet.ReadStatusesIn(game)
}

// A saved sheet still holding a condition blob, which no load reads, is
// refused: it cannot act until the blob is gone.
func TestASavedConditionBlobMakesTheSavedMonsterLedgerRefuse(t *testing.T) {
	sheet := &Data{ID: "guard"}
	ledger := &sheetLedger{sheet: sheet}
	price := &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
	require.True(t, combat.CanPay(ledger, price), "control: the saved sheet can pay")
	sheet.Conditions = []json.RawMessage{json.RawMessage(`{"ref":{"module":"dnd5e","type":"conditions","id":"stunned"}}`)}
	require.False(t, combat.CanPay(ledger, price), "the saved sheet holding a condition blob cannot pay")
}
