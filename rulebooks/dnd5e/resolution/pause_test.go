// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
)

// monsterCast is a cast holding one loaded wolf, for the door alone.
func monsterCast(t *testing.T) (*Participants, *monster.Monster) {
	t.Helper()
	wolf, err := monster.LoadFromData(context.Background(), monsters.NewWolf(wolfID).ToData(), events.NewEventBus())
	require.NoError(t, err)
	return &Participants{
		characters: map[string]*character.Character{},
		monsters:   map[string]*monster.Monster{wolfID: wolf},
		order:      []string{wolfID},
	}, wolf
}

// TestTheDoorChargesAMonsterThroughTheGate: a monster is charged as a
// character is, from its own sheet, all of a price or none. An action is paid;
// two reactions is refused whole, because the sheet holds one, and the
// reaction is still there; a free price is free.
func TestTheDoorChargesAMonsterThroughTheGate(t *testing.T) {
	for name, tc := range map[string]struct {
		profile *combat.SpendProfile
		paid    bool
	}{
		"an action":      {&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}, true},
		"two reactions":  {&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 2}}, false},
		"nothing at all": {nil, true},
	} {
		t.Run(name, func(t *testing.T) {
			cast, wolf := monsterCast(t)
			err := payAtTheDoor(context.Background(), &Cost{PayerID: wolfID, Profile: tc.profile}, cast)
			if tc.paid {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrCannotPay)
			}
			require.True(t, wolf.CanReact(), "no price here touches the reaction")
		})
	}
}

// TestASecondBillAgainstASpentMonsterIsRefused: the door charges a monster
// once. The second bill is the gate's refusal under ErrCannotPay, and the
// sheet is exactly what the first bill left.
func TestASecondBillAgainstASpentMonsterIsRefused(t *testing.T) {
	cast, wolf := monsterCast(t)
	require.NoError(t, payAtTheDoor(context.Background(), reactionCost(wolfID), cast))
	require.False(t, wolf.CanReact(), "the first bill spends the one reaction")
	before, err := json.Marshal(wolf.ToData())
	require.NoError(t, err)

	err = payAtTheDoor(context.Background(), reactionCost(wolfID), cast)
	require.ErrorIs(t, err, ErrCannotPay)
	after, err := json.Marshal(wolf.ToData())
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after), "the refused bill leaves the sheet unchanged")
}

// TestTheReactionPriceIsOneTable: one reaction and no resource pool — and
// the JSON a host stores carries the price and never a turn.
func TestTheReactionPriceIsOneTable(t *testing.T) {
	price := reactionCost(heroID)
	require.Equal(t, map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1}, price.Profile.Slots)
	require.Empty(t, price.Profile.Pools, "an offer's own count is its status's pool, never a resource")

	price.Turn = &Turn{Number: 3, Speed: 30}
	price.SpellTurn = "turn-3"
	raw, err := json.Marshal(price)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"payer_id":"hero"`)
	require.NotContains(t, string(raw), "turn", "a pause's price never refreshes a turn")
}
