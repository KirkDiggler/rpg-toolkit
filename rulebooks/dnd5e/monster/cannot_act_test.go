// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/conditions"
	dndevents "github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

func TestCannotActMakesTheSavedMonsterLedgerRefuseAnAction(t *testing.T) {
	sheet := &Data{ID: "guard"}
	ledger := &sheetLedger{sheet: sheet}
	price := &combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}
	require.True(t, combat.CanPay(ledger, price), "the saved sheet can pay before holding the status")
	sheet.Conditions = []json.RawMessage{savedCannotActCondition(t, sheet.ID)}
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
	sheet.Conditions = []json.RawMessage{savedCannotActCondition(t, sheet.ID)}
	require.False(t, combat.CanPay(ledger, strike), "the saved sheet cannot offer the banked strike while held")
}

func savedCannotActCondition(t *testing.T, id string) json.RawMessage {
	t.Helper()
	compiled, err := status.Compile(&status.CompileInput{ID: "only-act", AllowUnreleased: true,
		Status: json.RawMessage(`{"name":"Only act","changes":[{"cannot":["act"]}],"maintenance":[{"ends_on":"rest"}],"again":"ignored"}`),
	})
	require.NoError(t, err)
	defs, err := conditions.CompileDefinitions(&conditions.CompileDefinitionsInput{Data: compiled.Library})
	require.NoError(t, err)
	origin := dndevents.ConditionOrigin{Ref: core.Ref{Module: "example", Type: "items", ID: "ring"}, EntityID: "test-ring"}
	bound, err := conditions.BindDefinition(&conditions.BindDefinitionInput{
		Definitions: defs.Definitions, DefinitionID: "only-act", UserID: id, RecipientID: id,
		ApplicationID: "hold-act", Origin: origin,
	})
	require.NoError(t, err)
	prepared, err := conditions.PrepareApplication(&conditions.PrepareApplicationInput{
		ID: "hold-act", CoordinatorID: bound.CoordinatorID, Spec: bound.Spec, Origin: origin,
		Existing: []conditions.ParticipantConditions{{MemberID: id}},
	})
	require.NoError(t, err)
	// Read the compiled condition's saved output, not a live application or bus.
	recipient, err := conditions.CreateRecipient(&conditions.CreateRecipientInput{Prepared: prepared, SpecIndex: 0})
	require.NoError(t, err)
	held, err := recipient.Condition.ToJSON()
	require.NoError(t, err)
	return held
}
