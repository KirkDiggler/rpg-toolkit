// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
)

// The Dodger seam at its own door: what a cornered compelled walker's Dodge
// costs and leaves, on either kind of sheet. The runs through the verbs are
// run_and_corner_test.go; these pin the character's half, which no shipped
// compulsion reaches in a run today (no player is turned), and the
// capability's wiring on every path that binds one.

func (f *npcPaysFixture) dodge(id string) error {
	return (strikerSeam{m: f.mgr, scope: f.scope}).Dodge(context.Background(), f.scope.enc, encounter.MemberID(id))
}

func dodgingIn(saved []status.Data) int {
	count := 0
	for _, d := range saved {
		if d.ID == refs.Statuses.Dodging().ID {
			count++
		}
	}
	return count
}

// TestAMonstersDodgeSpendsItsActionAndHoldsDodging: monster.CostOfDodge is
// one action, paid from the stored sheet, and the rulebook's dodging is held.
// The seam tells nothing: the stayed beat is the composition's.
func TestAMonstersDodgeSpendsItsActionAndHoldsDodging(t *testing.T) {
	f := newNPCPaysFixture(t, "skel-1", refs.Monsters.Skeleton().String())
	before := f.storyLen(t)

	require.NoError(t, f.dodge("skel-1"))

	requireSlots(t, f.sheet(t, "skel-1"), 0, 1, 1)
	reads, err := f.mgr.heldIn(context.Background(), f.scope.data, "skel-1")
	require.NoError(t, err)
	require.Equal(t, 1, dodgingIn(reads.Saved))
	require.Equal(t, before, f.storyLen(t), "the seam tells nothing")
}

// TestACharactersDodgeSpendsHerActionAndHoldsDodging: a character's Dodge is
// her own, charged from her sheet by resolution's player arm.
func TestACharactersDodgeSpendsHerActionAndHoldsDodging(t *testing.T) {
	ctx := context.Background()
	f := newNPCPaysFixture(t, "skel-1", refs.Monsters.Skeleton().String())
	f.characters.byID["fighter"].ActionEconomy = &character.ActionEconomyData{
		TurnNumber: 1, ActionsRemaining: 1, BonusActionsRemaining: 1, ReactionsRemaining: 1, MovementRemaining: 30,
	}
	var err error
	f.scope, err = f.mgr.openForWrite(ctx, "sess")
	require.NoError(t, err)

	require.NoError(t, f.dodge("fighter"))

	fighter, err := f.mgr.sheetsFor(f.scope).load(ctx, "participant", "fighter")
	require.NoError(t, err)
	require.Equal(t, 0, fighter.ActionEconomy.ActionsRemaining, "her action is spent")
	require.Equal(t, 1, dodgingIn(fighter.Statuses), "she holds dodging")
}

// TestEveryWriteBindsTheDodger: setup, a load and a rebind all take their
// capabilities from writeCapabilities (capabilities.go; read.go's load;
// residency.go's Rebind), so one binding there is the Dodger on every path.
// A write without it would refuse every cornered Dodge in words and stand.
func TestEveryWriteBindsTheDodger(t *testing.T) {
	f := newNPCPaysFixture(t, "skel-1", refs.Monsters.Skeleton().String())
	caps := f.mgr.writeCapabilities(context.Background(), f.scope)
	require.NotNil(t, caps.Actors.Dodger)
}
