// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

// a_looted_thing_reaches_everyone_test.go is rpg-project#1448's loot of a held
// thing at the session: when a loot moves a prop the fallen member held, the
// encounter writes the held beat with the looter as holder and `from` the body,
// to the loot's own witnesses, and this module folds it into a hold act. Before
// the encounter told it, the looter learned they held the key only by reading
// everything again. Played on the lieutenants' cloak scene (one critical blow,
// then Loot) with a holdable key added to the guard, never the castle.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
)

// guardWhoHoldsTheKey is the cloak site with a holdable brass key in the
// guard's hands from the first moment.
func guardWhoHoldsTheKey(t *testing.T) string {
	t.Helper()
	return cloakSite(t,
		"    items: []\n",
		"    items:\n      - id: brass-key\n        kind: prop\n        assetRef: dnd5e:props:dark-fortress:altar_01\n        label: Brass key\n        transform: {x: 0, y: 0, z: 6, rotationY: 0}\n",
		"    propDeclarations: {}\n",
		"    propDeclarations:\n      brass-key:\n        blocksMovement: false\n        blocksLineOfSight: false\n        footprint: {width: 0.3, depth: 0.3, offsetX: 0, offsetZ: 0}\n",
		"    doorBindings:\n      gate-wall-door: {}\n",
		"    propBindings:\n      brass-key:\n        holdable: true\n    doorBindings:\n      gate-wall-door: {}\n",
		"        equipment: [lieutenants-cloak]\n",
		"        equipment: [lieutenants-cloak]\n        holds: [brass-key]\n",
	)
}

// lastActID is the id of the newest act a member holds.
func lastActID(t *testing.T, mgr *session.Manager, member string) string {
	t.Helper()
	acts := actsOf(t, mgr, member, "").Acts
	require.NotEmpty(t, acts, "%s holds acts", member)
	return acts[len(acts)-1].ID
}

// actsAfterLoot are a member's acts since an id.
func actsAfterLoot(t *testing.T, mgr *session.Manager, member, after string) []session.Act {
	t.Helper()
	return actsOf(t, mgr, member, after).Acts
}

// lootedBy finds the loot act and the hold act among acts.
func lootedBy(acts []session.Act) (loot *session.LootAct, hold *session.HoldAct) {
	for _, act := range acts {
		switch body := act.Body.(type) {
		case session.LootAct:
			b := body
			loot = &b
		case session.HoldAct:
			b := body
			hold = &b
		}
	}
	return loot, hold
}

// 1. The looter and a witness each receive the hold act: the looter, the key,
// from the guard.
func TestALooterAndAWitnessReceiveTheHoldActOfALootedKey(t *testing.T) {
	s := newCloakScene(t, guardWhoHoldsTheKey(t), "alice", "bob")
	held := map[string]string{"alice": lastActID(t, s.mgr, "alice"), "bob": lastActID(t, s.mgr, "bob")}

	_, err := s.loot("alice")
	require.NoError(t, err)

	for _, member := range []string{"alice", "bob"} {
		loot, hold := lootedBy(actsAfterLoot(t, s.mgr, member, held[member]))
		require.NotNil(t, loot, "%s receives the loot act (the positive)", member)
		require.Equal(t, "alice", loot.By.ID)
		require.Equal(t, session.Party{Kind: session.PartyMember, ID: "guard"}, loot.From, "%s: from the body", member)
		require.NotNil(t, hold, "%s receives a hold act", member)
		require.Equal(t, session.Party{Kind: session.PartyMember, ID: "alice"}, hold.By, "%s: the looter holds it", member)
		require.Equal(t, session.Party{Kind: session.PartyProp, ID: "brass-key"}, hold.Prop, "%s: the key", member)
		require.Equal(t, session.Party{Kind: session.PartyMember, ID: "guard"}, hold.From, "%s: from the guard", member)
	}
}

// 2. The looter's holdings, as the module reads them, list the key; the other
// member's do not.
func TestTheLootersHoldingsListTheKeyAndTheOtherMembersDoNot(t *testing.T) {
	s := newCloakScene(t, guardWhoHoldsTheKey(t), "alice", "bob")
	holding := func(member string) []string {
		out, err := s.mgr.Knowledge(context.Background(), &session.KnowledgeInput{
			Session: "sess", Member: member, Player: "player-" + member,
		})
		require.NoError(t, err)
		return out.Holding
	}
	require.Empty(t, holding("alice"), "before the loot she holds nothing")
	_, err := s.loot("alice")
	require.NoError(t, err)

	require.Equal(t, []string{"brass-key"}, holding("alice"), "the looter's holdings list the key")
	require.Empty(t, holding("bob"), "the other member's do not")
}

// 3. A loot of a body that held no thing gives no hold act, beside the loot's
// own act, which it does give.
func TestALootOfABodyHoldingNothingGivesNoHoldAct(t *testing.T) {
	s := newCloakScene(t, cloakSite(t), "alice", "bob")
	bob := lastActID(t, s.mgr, "bob")

	_, err := s.loot("alice")
	require.NoError(t, err)

	loot, hold := lootedBy(actsAfterLoot(t, s.mgr, "bob", bob))
	require.NotNil(t, loot, "the loot's own act is given to the witness (the positive)")
	require.Nil(t, hold, "and no hold act: the body held no thing")
}
