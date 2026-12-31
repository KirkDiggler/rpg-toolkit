// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/core"
	coreResources "github.com/KirkDiggler/rpg-toolkit/core/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/magicitems"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/resources"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// off_a_turn_test.go plays "off a turn an ability that needs one is not
// offered, and nothing can be spent on it" (rpg-project#1131, slice
// rpg-project#1301). The rules say which abilities need a turn
// (features.RefuseOffATurn); only the session knows the member is on the world
// clock, where a sheet is lent one round of economy and so looks like a turn
// to the rules. Each test is on the world clock (newSurgeScene with inFight
// false), asserted through Afford's row and Manager.Activate.

const onlyInAFight = "only in a fight"

// surgeRing is a cloak that lets its wearer use Action Surge for a charge, the
// shape action_surge_wearer_test.go plays from a site.
func surgeRing(t *testing.T, id string) magicitems.Data {
	t.Helper()
	item, err := magicitems.New(id, magicitems.Description{
		Ref:   core.Ref{Module: "site", Type: "items", ID: "cloak-of-surge"},
		Name:  "Cloak of surge",
		Slots: []string{"cloak"},
		Pools: map[string]magicitems.Pool{
			"charges": {Maximum: 1, RestoreOn: []coreResources.ResetType{coreResources.ResetLongRest}},
		},
		Grants: map[string]magicitems.Grant{
			"action-surge": {Ability: *refs.Features.ActionSurge(), Pool: "charges", Uses: 1},
		},
	}, magicitems.Stamp{Site: "site", Item: "cloak-of-surge", Version: "v1"})
	require.NoError(t, err)
	return item
}

// rowFor is the member's own activate row for a ref and an option (empty
// for a row that is not an option), found by what names it rather than by
// how many rows there are.
func rowFor(t *testing.T, s *surgeScene, ref, option string) session.Declaration {
	t.Helper()
	panel, err := s.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, session.ClockWorld, panel.Clock, "precondition: off a turn")
	for _, d := range panel.Declarations {
		if d.Verb == session.VerbActivate && d.Ability != nil && d.Ability.Ref == ref && d.Ability.Option == option {
			return d
		}
	}
	t.Fatalf("no row for %s option %q", ref, option)
	return session.Declaration{}
}

// requireOnlyInAFight is the shared assertion: the row is there, unavailable
// for the one reason, and the door refuses it with nothing changed.
func requireOnlyInAFight(t *testing.T, s *surgeScene, ref, option string) session.Declaration {
	t.Helper()
	row := rowFor(t, s, ref, option)
	require.False(t, row.Available, "off a turn the row is not offered")
	require.NotNil(t, row.Why)
	require.Equal(t, session.ShortfallUnavailable, row.Why.Reason)
	require.Equal(t, onlyInAFight, row.Why.Text)

	before := s.stored()
	out, err := s.activate(row.ID)
	require.Nil(t, out)
	require.ErrorIs(t, err, session.ErrStaleDeclaration)
	require.Equal(t, before, s.stored(), "nothing is spent and nothing is kept")
	require.Nil(t, s.stored().ActionEconomy, "no economy is kept")
	require.Nil(t, ragingStatusOf(t, s.mgr, "alice"), "she does not rage")
	return row
}

// Test 1. A ring's Rage, off a turn.
func TestARingsRageOffATurnIsOnlyInAFight(t *testing.T) {
	alice := wear(t, armedFighter("alice"), map[character.InventorySlot]magicitems.Data{
		character.SlotCloak: rageCloak(t, "cloak-1"),
	})
	s := newSurgeScene(t, alice, false)
	require.Equal(t, 2, itemLeft(s.stored(), "cloak-1"))

	row := requireOnlyInAFight(t, s, refs.Features.Rage().String(), "")
	require.Equal(t, rageCloakRowName, row.Ability.Name)
	require.Equal(t, &session.AbilityGiver{ItemID: "cloak-1", ItemName: rageCloakName, Grant: "rage"}, row.Ability.Giver)
	require.Equal(t, 2, itemLeft(s.stored(), "cloak-1"), "the charge is what it was")
}

// Test 2. A barbarian's own Rage, off a turn.
func TestABarbariansRageOffATurnIsOnlyInAFight(t *testing.T) {
	s := newSurgeScene(t, ragingBarbarian("alice", 2), false)
	requireOnlyInAFight(t, s, refs.Features.Rage().String(), "")
	require.Equal(t, 2, s.stored().Resources[resources.RageCharges].Current, "her rage uses are what they were")
}

// Test 3. The fighter's own Action Surge, off a turn.
func TestTheFightersActionSurgeOffATurnIsOnlyInAFight(t *testing.T) {
	s := newSurgeScene(t, levelTwoFighter(t), false)
	requireOnlyInAFight(t, s, surgeRef, "")
	require.Equal(t, 1, s.surgePool().Current, "her use is what it was")
}

// Test 4. An item's Action Surge, off a turn (rpg-toolkit#2626).
func TestAnItemsActionSurgeOffATurnIsOnlyInAFight(t *testing.T) {
	alice := wear(t, armedFighter("alice"), map[character.InventorySlot]magicitems.Data{
		character.SlotCloak: surgeRing(t, "cloak-2"),
	})
	s := newSurgeScene(t, alice, false)
	require.Equal(t, 1, itemLeft(s.stored(), "cloak-2"))
	row := requireOnlyInAFight(t, s, surgeRef, "")
	require.NotNil(t, row.Ability.Giver)
	require.Equal(t, 1, itemLeft(s.stored(), "cloak-2"), "the charge is what it was")
}

// Test 5. With the count also empty, needing a turn is still the reason.
func TestASpentRingsRageOffATurnStillSaysOnlyInAFight(t *testing.T) {
	alice := wear(t, armedFighter("alice"), map[character.InventorySlot]magicitems.Data{
		character.SlotCloak: rageCloak(t, "cloak-1"),
	})
	for _, item := range heldAuthored(alice) {
		item.Left["charges"] = 0
	}
	s := newSurgeScene(t, alice, false)
	require.Zero(t, itemLeft(s.stored(), "cloak-1"), "precondition: the charge is spent")
	row := requireOnlyInAFight(t, s, refs.Features.Rage().String(), "")
	require.Equal(t, onlyInAFight, row.Why.Text)
}

// Test 8. A fight ends and the row follows the clock. The fight is ended by
// Dissolve, the verb this package already has for it: the ring's Rage is
// usable in the fight and reads "only in a fight" after it.
func TestARingsRageFollowsTheClockWhenTheFightEnds(t *testing.T) {
	f := newRageFight(t)
	require.True(t, f.row().Available, "in the fight it is offered")

	_, err := f.mgr.Dissolve(context.Background(), &session.DissolveInput{
		Session: "sess", Member: "alice", Cause: session.ByDecision(),
	})
	require.NoError(t, err)
	turn, err := f.mgr.Turn(context.Background(), &session.TurnInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	require.Equal(t, session.ClockWorld, turn.Clock, "the fight is over")

	row := f.row()
	require.False(t, row.Available)
	require.NotNil(t, row.Why)
	require.Equal(t, onlyInAFight, row.Why.Text)
	require.Equal(t, 2, itemLeft(f.stored(), f.cloak), "and the charge is what it was")
}
