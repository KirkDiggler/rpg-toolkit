// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package character

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat/actions"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// useRageFromItsDescription stands in for the resolver's effect machine
// (rulebooks/dnd5e/resolution/effect.go), which this module cannot import. It
// does what the door does, in the door's order, and reads everything from the
// DESCRIPTION: it asks the sheet for Rage's description (a refusal is returned,
// nothing given or paid), gives the status first from
// definition.Effect.Status under the rulebook, pays definition.Cost at the
// gate with the character as the ledger (a sheet that has no turn yet pays its
// bonus action from a fresh turn's one, see [freshTurnLedger]), and only then
// holds the status on its user, as the courier does. It returns the first
// refusal.
func useRageFromItsDescription(_ context.Context, t *testing.T, c *Character, _ events.EventBus) error {
	t.Helper()
	definition, ok, err := c.AbilityDefinition(*refs.Features.Rage())
	if err != nil {
		return err
	}
	require.True(t, ok, "the sheet carries Rage's description")
	require.NotNil(t, definition.Effect, "the description says what Rage puts on its user")
	require.Nil(t, definition.Effect.Condition, "Rage gives no condition")
	given := giveStatus(t, definition.Effect.Status)
	var ledger combat.Ledger = c
	if !c.InCombat() {
		ledger = &freshTurnLedger{Character: c, bonus: 1}
	}
	if err := combat.Pay(ledger, definition.Cost); err != nil {
		return err
	}
	c.SetStatuses(append(c.Statuses(), given))
	return nil
}

// giveStatus gives the status a description names under the rulebook and
// returns it as it is held.
func giveStatus(t *testing.T, giving *actions.StatusGiving) status.Data {
	t.Helper()
	require.NotNil(t, giving, "the description gives a status")
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: giving.ID, With: giving.With})
	require.NoError(t, err)
	held, err := status.ToData(out.Status)
	require.NoError(t, err)
	return held
}

// freshTurnLedger is the account a sheet with no turn pays from: a fresh
// turn's one bonus action, and the character's own pools. A sheet in a turn
// pays from its own economy instead.
type freshTurnLedger struct {
	*Character
	bonus int
}

func (l *freshTurnLedger) InCombat() bool { return true }

func (l *freshTurnLedger) SlotsLeft(slot coreCombat.ActionType) int {
	if slot == coreCombat.ActionBonus {
		return l.bonus
	}
	return 0
}

func (l *freshTurnLedger) SpendSlots(slot coreCombat.ActionType, n int) {
	if slot == coreCombat.ActionBonus {
		l.bonus -= n
	}
}
