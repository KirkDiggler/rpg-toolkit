// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package monster_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rpgerr"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

const rageAndSecondWindLets = `[` +
	`{"use":"rage","with":{"damage_bonus":2},"uses":{"max":2,"refills":{"on":["long rest"]}}},` +
	`{"use":"second wind","with":{"level":1},"uses":{"max":1,"refills":{"on":["short rest","long rest"]}}}]`

// ragingCreature loads a creature with Rage and Second Wind and puts the
// raging status on it the way the door does: given from the description, then
// held on the creature.
func ragingCreature(t *testing.T) *monster.Monster {
	t.Helper()
	ctx := context.Background()
	in := humanOver(rageAndSecondWindLets)
	made, err := monster.FromTemplate(&in)
	require.NoError(t, err)
	bus := events.NewEventBus()
	creature, err := monster.LoadFromData(ctx, made.ToData(), bus)
	require.NoError(t, err)

	granted, err := creature.GrantedAbility(&monster.GrantedAbilityInput{Grant: "rage"})
	require.NoError(t, err, "not raging: the description")
	giving := granted.Definition.Effect.Status
	require.NotNil(t, giving)
	out, err := status.RulebookGame().Give(&status.GiveInput{ID: giving.ID, With: giving.With})
	require.NoError(t, err)
	held, err := status.ToData(out.Status)
	require.NoError(t, err)
	creature.AddStatus(held)
	_, raging := status.Find(creature.Statuses(), "raging")
	require.True(t, raging)
	return creature
}

// Test 6: a creature, live.
func TestARagingCreatureIsRefusedItsRageAgain(t *testing.T) {
	creature := ragingCreature(t)

	_, err := creature.GrantedAbility(&monster.GrantedAbilityInput{Grant: "rage"})
	require.Error(t, err)
	assert.Equal(t, "already raging", err.Error())
	assert.Equal(t, rpgerr.CodeConflictingState, rpgerr.GetCode(err))

	wind, err := creature.GrantedAbility(&monster.GrantedAbilityInput{Grant: "second-wind"})
	require.NoError(t, err)
	assert.Equal(t, "Second Wind", wind.Definition.Name)
}

// Test 7: a creature's stored sheet.
func TestAStoredRagingSheetListsRageRefusedAndStillPayable(t *testing.T) {
	creature := ragingCreature(t)
	byGrant := func(sheet *monster.Data) map[string]monster.Ability {
		out := map[string]monster.Ability{}
		for _, a := range abilitiesOf(t, sheet) {
			out[a.Grant] = a
		}
		return out
	}

	raging := byGrant(creature.ToData())
	require.Len(t, raging, 2)
	assert.True(t, raging["rage"].Payable, "Payable is the gate's answer about the price, unchanged")
	assert.Equal(t, "already raging", raging["rage"].Refused)
	assert.True(t, raging["second-wind"].Payable)
	assert.Empty(t, raging["second-wind"].Refused)
	require.Error(t, raging["rage"].Err, "the refusal keeps its error beside its text")
	assert.Equal(t, raging["rage"].Refused, raging["rage"].Err.Error())
	assert.Equal(t, rpgerr.CodeConflictingState, rpgerr.GetCode(raging["rage"].Err))
	assert.False(t, errors.Is(raging["rage"].Err, status.ErrNotInGame), "a refusal is not a status the game lacks")
	assert.NoError(t, raging["second-wind"].Err)

	in := humanOver(rageAndSecondWindLets)
	made, err := monster.FromTemplate(&in)
	require.NoError(t, err)
	calm := byGrant(made.ToData())
	assert.Empty(t, calm["rage"].Refused)
	assert.Empty(t, calm["second-wind"].Refused)
	assert.True(t, calm["rage"].Payable)
}
