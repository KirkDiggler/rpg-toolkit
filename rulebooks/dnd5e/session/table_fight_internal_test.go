// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_fight_internal_test.go is BASE GAME S17 (rpg-project#1617, ruling 32
// on rpg-project#851): a fight that includes a creature seated at a table
// calls the hand off, and no hand is dealt while one is in a fight. The run is
// the sight hall: the table's two guards and alice and bob on the left, behind
// a wall of pillars; carol in the far corner, with a drifter of no garrison
// beside her who sits at no table.

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/encounter"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// fightHall is the sight hall with a drifter beside carol, in the far corner.
func newFightHall(t *testing.T) *sightHall {
	t.Helper()

	drifter := monsterAt("drifter", refs.Monsters.Goblin().String(), 7, 0)
	drifter.Faction = "drifters"

	return newSightHallWith(t, 1, drifter)
}

// strike has the attacker strike the target through the session's own verbs.
func (h *sightHall) strike(attacker, target string) error {
	h.t.Helper()
	out, err := h.mgr.Afford(context.Background(), &AffordInput{Session: "sess", Member: attacker})
	require.NoError(h.t, err)
	for _, declaration := range out.Declarations {
		if declaration.Verb == VerbAttack {
			_, err = h.mgr.Attack(context.Background(), &AttackInput{
				Session: "sess", Attacker: attacker, Target: target, DeclarationID: declaration.ID,
			})

			return err
		}
	}
	require.FailNow(h.t, "no attack was offered", attacker)

	return nil
}

// world is the run's encounter, as a read loads it.
func (h *sightHall) world() *encounter.Encounter {
	h.t.Helper()
	enc, err := h.mgr.LoadWorldForTest(context.Background(), "sess")
	require.NoError(h.t, err)

	return enc
}

// sitting is the stored hall table.
func (h *sightHall) sitting() tableplay.SittingData { return h.sess.byID["sess"].Tables[0] }

// inAFight is whether the encounter has the member on a turn clock.
func (h *sightHall) inAFight(member string) bool {
	h.t.Helper()
	got, err := h.world().ClockOf(&encounter.ClockOfInput{Member: encounter.MemberID(member)})
	require.NoError(h.t, err)

	return got.Kind == encounter.ClockTurn
}

func TestASeatedCreatureInAFightIsSeen(t *testing.T) {
	h := newFightHall(t)
	h.move("alice", TableMoveSit)
	h.move("bob", TableMoveSit)
	require.NoError(t, h.strike("alice", "guard-1"), "alice strikes a guard of the table: a fight forms")
	require.True(t, h.inAFight("alice"), "precondition: she is in a fight")
	require.True(t, h.inAFight("guard-1"), "precondition: so is he")

	seen, err := seatedInAFight(h.world(), h.sitting())
	require.NoError(t, err)
	require.Contains(t, seen, "alice", "a seated player in a fight is seen")
	require.Contains(t, seen, "guard-1", "a seated guard in a fight is seen")
	for _, member := range []string{"alice", "bob", "guard-1", "guard-2"} {
		require.Equal(t, h.inAFight(member), slices.Contains(seen, member),
			"%s is seen exactly when the encounter has him on a turn clock", member)
	}
	require.NotContains(t, seen, "carol", "carol sits nowhere")
	require.NotContains(t, seen, "drifter", "and neither does the drifter beside her")
}

func TestAFightElsewhereIsNotSeen(t *testing.T) {
	h := newFightHall(t)
	h.move("alice", TableMoveSit)
	h.move("bob", TableMoveSit)
	require.NoError(t, h.strike("carol", "drifter"), "carol strikes the drifter beside her: a fight forms in the corner")
	require.True(t, h.inAFight("carol"), "precondition, positive first: the fight is real")
	require.True(t, h.inAFight("drifter"))
	require.False(t, h.inAFight("alice"), "precondition: she cannot see it")

	seen, err := seatedInAFight(h.world(), h.sitting())
	require.NoError(t, err)
	require.Empty(t, seen, "nobody seated at the table is in it")
}

// A FIGHT ELSEWHERE LEAVES THE HAND ALONE: positive first, the same strike by
// a seat's neighbour is shown to call a hand off in the tests beside this one;
// here the fight forms in the far corner among creatures who sit at no table,
// and the hand goes on exactly as it was.
func TestAFightElsewhereLeavesTheHandAlone(t *testing.T) {
	h := newFightHall(t)
	h.move("alice", TableMoveSit)
	h.move("bob", TableMoveSit)
	_, err := h.ask("alice", "hall-table", TableMoveDeal)
	require.NoError(t, err, "a hand is dealt")
	before := h.sitting()
	view, err := tableplay.ViewOf(before, readHost())
	require.NoError(t, err)
	require.NotNil(t, view.Hand, "precondition: a hand is open")
	stepsBefore := len(h.steps("alice"))
	walletsBefore := h.wallets()

	require.NoError(t, h.strike("carol", "drifter"))
	require.True(t, h.inAFight("carol"), "precondition, positive first: a fight really formed")

	after := h.sitting()
	require.Equal(t, jsonOf(t, before), jsonOf(t, after), "the table is exactly as it was")
	require.Len(t, h.steps("alice"), stepsBefore, "nobody was told anything of the table")
	require.Equal(t, walletsBefore, h.wallets(), "and no coin moved")
	require.NotContains(t, h.kinds("alice"), tableplay.StepCalledOff)
}

// jsonOf is a value's JSON, for comparing whole stored tables.
func jsonOf(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)

	return string(raw)
}

// wallets is every player's coin, as the character store holds it.
func (h *sightHall) wallets() map[string]int {
	h.t.Helper()
	out := map[string]int{}
	for id, sheet := range h.chars.byID {
		out[id] = sheet.Wallet.Copper
	}

	return out
}
