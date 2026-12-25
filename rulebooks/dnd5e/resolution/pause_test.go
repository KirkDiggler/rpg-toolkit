// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	coreCombat "github.com/KirkDiggler/rpg-toolkit/core/combat"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/events"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/monster/monsters"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
)

// postRollPause is a live post-roll pause: the inspired hero's swing, stopped
// on its own die.
func postRollPause(t *testing.T) Pause {
	t.Helper()
	out, err := heroSwings(t, inspiredHero(t), &actionRoller{singles: []int{11}})
	require.NoError(t, err)
	require.NotNil(t, out.Posed)
	return *out.Posed
}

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
// a reaction and a pool point is refused whole, because a monster has no pool,
// and the reaction is still there; two reactions is refused, because the
// sheet holds one; a free price is free.
func TestTheDoorChargesAMonsterThroughTheGate(t *testing.T) {
	for name, tc := range map[string]struct {
		profile *combat.SpendProfile
		paid    bool
	}{
		"an action":                   {&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionStandard: 1}}, true},
		"a reaction and a pool point": {reactionCost(wolfID, resources.WardingFlare).Profile, false},
		"two reactions":               {&combat.SpendProfile{Slots: map[coreCombat.ActionType]int{coreCombat.ActionReaction: 2}}, false},
		"nothing at all":              {nil, true},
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
	require.NoError(t, payAtTheDoor(context.Background(), reactionCost(wolfID, ""), cast))
	require.False(t, wolf.CanReact(), "the first bill spends the one reaction")
	before, err := json.Marshal(wolf.ToData())
	require.NoError(t, err)

	err = payAtTheDoor(context.Background(), reactionCost(wolfID, ""), cast)
	require.ErrorIs(t, err, ErrCannotPay)
	after, err := json.Marshal(wolf.ToData())
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after), "the refused bill leaves the sheet unchanged")
}

// TestTheReactionPriceIsOneTable: one reaction, plus one point of the offer's
// pool when it names one — and the JSON a host stores carries the price and
// never a turn.
func TestTheReactionPriceIsOneTable(t *testing.T) {
	bare := reactionCost(heroID, "")
	require.Equal(t, map[coreCombat.ActionType]int{coreCombat.ActionReaction: 1}, bare.Profile.Slots)
	require.Empty(t, bare.Profile.Pools)

	pooled := reactionCost(heroID, resources.WardingFlare)
	require.Equal(t, map[coreResources.ResourceKey]int{resources.WardingFlare: 1}, pooled.Profile.Pools)

	pooled.Turn = &Turn{Number: 3, Speed: 30}
	pooled.SpellTurn = "turn-3"
	raw, err := json.Marshal(pooled)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"payer_id":"hero"`)
	require.NotContains(t, string(raw), "turn", "a pause's price never refreshes a turn")
}
