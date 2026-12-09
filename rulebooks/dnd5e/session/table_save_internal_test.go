// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package session

// table_save_internal_test.go is the table's check seam answering a saving
// throw (rpg-project#1647, S19e): a seat's save through resolution.RollSave,
// for a character and for a guard, on the session's dice alone, for a total.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/abilities"
	"github.com/KirkDiggler/rpg-toolkit/rulebooks/dnd5e/tableplay"
)

// saveTotal is a seat's save total for a d20 face, and the dice it spent.
func saveTotal(t *testing.T, member, ability string, face int) (*tableplay.Score, int) {
	t.Helper()
	checker, dice, _ := checkerScene(t)
	dice.rolls = []int{face}
	score, err := checker.RollSave(context.Background(), &tableplay.SaveAsk{Member: member, Ability: ability})
	require.NoError(t, err)

	return score, dice.next
}

func TestTheTableCheckerRollsASave(t *testing.T) {
	score, spent := saveTotal(t, "alice", "constitution", 10)
	require.Equal(t, 12, score.Total, "10 on the die plus Constitution 14 (+2), no proficiency (placeholder fixture)")
	require.Equal(t, 1, spent, "one d20, from the session's dice")
	require.NotEmpty(t, score.Roll, "the working is kept as the table keeps a skill roll's")

	wis, _ := saveTotal(t, "alice", "wisdom", 10)
	require.Equal(t, 11, wis.Total, "positive first: the ability asked is the ability read (Wisdom 12, +1)")
	short, _ := saveTotal(t, "alice", "con", 10)
	require.Equal(t, 12, short.Total, "the rulebook's short word reads the same")
}

func TestTheTableCheckerRollsAGuardsSaveThroughHisStatBlock(t *testing.T) {
	_, _, data := checkerScene(t)
	guard, ok := npcSheet(data, "ogre")
	require.True(t, ok)
	dexterity := guard.AbilityScores[abilities.DEX]
	require.GreaterOrEqual(t, dexterity, 10, "the stat block has a Dexterity this test can halve plainly")
	score, spent := saveTotal(t, "ogre", "dexterity", 10)
	require.Equal(t, 10+(dexterity-10)/2, score.Total, "a guard's save is his stat block's modifier on the die (no proficiency)")
	require.Equal(t, 1, spent)
}

func TestTheTableCheckerRefusesAnAbilityThatIsNoAbilityBeforeAnyDie(t *testing.T) {
	checker, dice, _ := checkerScene(t)
	dice.rolls = []int{10}
	_, err := checker.RollSave(context.Background(), &tableplay.SaveAsk{Member: "alice", Ability: "charm"})
	require.ErrorIs(t, err, ErrInvalidSession)
	require.ErrorContains(t, err, "not a rulebook ability", "refused for its reason, on a fresh request")
	require.Equal(t, 0, dice.next, "no die was spent")

	score, err := checker.RollSave(context.Background(), &tableplay.SaveAsk{Member: "alice", Ability: "constitution"})
	require.NoError(t, err, "positive first: the same checker rolls a real ability")
	require.Equal(t, 12, score.Total)
}
