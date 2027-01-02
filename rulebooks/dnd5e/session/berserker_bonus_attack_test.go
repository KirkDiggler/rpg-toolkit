// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session_test

import (
	"context"
	"testing"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/character"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/combat"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/refs"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/session"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/shared"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/status"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/weapons"
	"github.com/stretchr/testify/require"
)

// berserker_bonus_attack_test.go is the bonus melee attack frenzied banks at
// a later turn's start, as a row of the Attack verb (rpg-project#2017): the
// capacity the sheet holds is the row, by the one way a granted attack
// capacity is offered, never by anything named Frenzy.
//
// THE TURN'S SEED. A grant heard at a turn's start survives into that turn's
// payment only when the host seeds the turn through the boundary's combat
// turns (combatTurnsOf, BoundaryInput.CombatTurns): unseeded, the turn's
// economy is rebuilt over the bank. These tests fail if the seed is dropped.

// bonusAttackRows is alice's attack rows that spend the bonus melee attack a
// held status banked, by the capacity's own price.
func bonusAttackRows(t *testing.T, scene *activationEventScene) []session.Declaration {
	t.Helper()
	out, err := scene.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	var rows []session.Declaration
	for _, d := range out.Declarations {
		if d.Verb == session.VerbAttack && d.Slot == session.SlotBonus {
			rows = append(rows, d)
		}
	}
	return rows
}

// TestNoBonusAttackRowOnTheFrenzyTurnAndOneOnTheNext: frenzied banks its
// attack at a later turn's start, so the frenzy turn has no bonus attack
// row and her next turn has one.
func TestNoBonusAttackRowOnTheFrenzyTurnAndOneOnTheNext(t *testing.T) {
	scene := berserkerScene(t)
	frenzy(t, scene)
	require.Empty(t, bonusAttackRows(t, scene), "nothing is banked on the turn she frenzied")

	roundBackToAlice(t, scene)
	rows := bonusAttackRows(t, scene)
	require.Len(t, rows, 1, "her next turn has the bonus melee attack")
	require.True(t, rows[0].Available)
}

// TestTheBonusAttackSpendsTheBonusActionAndWhatWasBanked: using the row
// spends her bonus action and the banked attack. Her Strength is 10 here,
// so the swing misses and the skeleton (and so the fight) stands to read
// what was spent.
func TestTheBonusAttackSpendsTheBonusActionAndWhatWasBanked(t *testing.T) {
	weak := berserkerAtThree(t, "alice")
	weak.AbilityScores[abilities.STR] = 10
	scene := newActivationEventScene(t, weak, armedFighter("bob"))
	frenzy(t, scene)
	roundBackToAlice(t, scene)
	rows := bonusAttackRows(t, scene)
	require.Len(t, rows, 1, "her next turn has the bonus melee attack")
	row := rows[0]
	require.NotEmpty(t, row.Candidates, "the skeleton beside her is in reach")

	out, err := scene.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", DeclarationID: row.ID, Target: row.Candidates[0].Member,
	})
	require.NoError(t, err)
	require.False(t, out.Hit, "the fixture's swing misses, so the fight goes on")

	stored := storedSheet(t, scene.characters, "alice")
	require.NotNil(t, stored.ActionEconomy, "still in the fight")
	require.Zero(t, stored.ActionEconomy.BonusActionsRemaining, "the bonus action is spent")
	require.Zero(t, stored.ActionEconomy.Granted[character.GrantedActionKey(combat.CapacityBonusMeleeAttack)], "the banked attack is spent")
	require.Empty(t, bonusAttackRows(t, scene), "and the banked attack with it")
}

// TestAFrenziedTwoWeaponFighterSeesBothRows: the bonus melee attack is its
// own row beside the off-hand attack, never instead of it. Two shortswords;
// Strength 10, so her main swing misses and the fight stands.
func TestAFrenziedTwoWeaponFighterSeesBothRows(t *testing.T) {
	twin := berserkerAtThree(t, "alice")
	twin.AbilityScores[abilities.STR] = 10
	twin.Inventory = []character.InventoryItemData{
		{Type: shared.EquipmentTypeWeapon, ID: string(weapons.Shortsword), Quantity: 2},
	}
	twin.EquipmentSlots = character.EquipmentSlots{
		character.SlotMainHand: string(weapons.Shortsword),
		character.SlotOffHand:  string(weapons.Shortsword),
	}
	scene := newActivationEventScene(t, twin, armedFighter("bob"))
	frenzy(t, scene)
	roundBackToAlice(t, scene)

	out, err := scene.mgr.Afford(context.Background(), &session.AffordInput{Session: "sess", Member: "alice"})
	require.NoError(t, err)
	var main session.Declaration
	for _, d := range out.Declarations {
		if d.Verb == session.VerbAttack && d.Slot == session.SlotAction {
			main = d
		}
	}
	require.NotEmpty(t, main.ID, "her main swing is offered")
	swing, err := scene.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", DeclarationID: main.ID, Target: "skeleton",
	})
	require.NoError(t, err)
	require.False(t, swing.Hit, "the fixture's swing misses, so the fight goes on")

	rows := bonusAttackRows(t, scene)
	require.Len(t, rows, 2, "the off-hand attack and the bonus melee attack, both")
	require.NotEqual(t, rows[0].ID, rows[1].ID)
}

// TestTheFightEndingTellsExhaustion: her bonus attack drops the last foe, the
// fight's end ends her rage, frenzied ends with it, and the exhaustion it
// gives is told to her and held.
func TestTheFightEndingTellsExhaustion(t *testing.T) {
	scene := berserkerScene(t)
	frenzy(t, scene)
	roundBackToAlice(t, scene)
	rows := bonusAttackRows(t, scene)
	require.Len(t, rows, 1)
	hit, err := scene.mgr.Attack(context.Background(), &session.AttackInput{
		Session: "sess", Attacker: "alice", DeclarationID: rows[0].ID, Target: "skeleton",
	})
	require.NoError(t, err)
	require.True(t, hit.Hit, "the fixture's raging greataxe drops the skeleton")

	require.False(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Raging().ID)), "the fight's end ends the rage")
	require.True(t, berserkerHolds(t, scene, "alice", string(refs.Statuses.Exhaustion().ID)), "she is exhausted")
	exhaustion := status.RefOf(string(refs.Statuses.Exhaustion().ID)).String()
	n := 0
	for _, r := range givenTold(t, scene, "alice") {
		if r.Ref == exhaustion {
			n++
		}
	}
	require.Equal(t, 1, n, "the exhaustion is told to her, once")
}
